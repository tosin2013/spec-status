//go:build windows

package safeio

// Feature 015, US2 and FR-001/FR-002/FR-004: Windows-only checks of the read
// layer. Junctions are created with cmd's mklink /J, which needs no
// privilege; test code may run processes (the imports guard covers
// non-test code only).

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func mkJunction(t *testing.T, link, target string) {
	t.Helper()
	out, err := exec.Command("cmd", "/c", "mklink", "/J", link, target).CombinedOutput()
	if err != nil {
		t.Fatalf("mklink /J %s %s: %v: %s", link, target, err, out)
	}
}

func writeT(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// outsideWithSentinel returns a directory outside every root holding
// payload.md with a sentinel string that must never be read.
func outsideWithSentinel(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	writeT(t, filepath.Join(dir, "payload.md"), "OUTSIDE-SENTINEL\n")
	return dir
}

func wantCode(t *testing.T, what string, err error, code string) {
	t.Helper()
	if err == nil || err.Error() != code {
		t.Fatalf("%s: err=%v, want %s", what, err, code)
	}
}

func TestWindowsSymlinkFileIsRefused(t *testing.T) {
	root := t.TempDir()
	outside := outsideWithSentinel(t)
	if err := os.MkdirAll(filepath.Join(root, "specs"), 0o755); err != nil {
		t.Fatal(err)
	}
	symlinkOrSkip(t, filepath.Join(outside, "payload.md"), filepath.Join(root, "specs", "tasks.md"))
	fs, err := New(root)
	if err != nil {
		t.Fatal(err)
	}
	b, err := fs.ReadRel("specs/tasks.md")
	wantCode(t, "symlinked file", err, CodeUnsafe)
	if strings.Contains(string(b), "OUTSIDE-SENTINEL") {
		t.Fatal("read through a symlink")
	}
	_, err = fs.StatRel("specs/tasks.md")
	wantCode(t, "symlinked file stat", err, CodeUnsafe)
}

func TestWindowsJunctionTargetIsRefused(t *testing.T) {
	root := t.TempDir()
	outside := outsideWithSentinel(t)
	mkJunction(t, filepath.Join(root, "specs"), outside)
	fs, err := New(root)
	if err != nil {
		t.Fatal(err)
	}
	_, err = fs.ListDir("specs")
	wantCode(t, "junction listing", err, CodeUnsafe)
	_, err = fs.StatRel("specs")
	wantCode(t, "junction stat", err, CodeUnsafe)
}

func TestWindowsJunctionParentIsRefused(t *testing.T) {
	root := t.TempDir()
	outside := outsideWithSentinel(t)
	if err := os.MkdirAll(filepath.Join(root, "specs"), 0o755); err != nil {
		t.Fatal(err)
	}
	mkJunction(t, filepath.Join(root, "specs", "001-x"), outside)
	fs, err := New(root)
	if err != nil {
		t.Fatal(err)
	}
	b, err := fs.ReadRel("specs/001-x/payload.md")
	wantCode(t, "read under a junction", err, CodeUnsafe)
	if strings.Contains(string(b), "OUTSIDE-SENTINEL") {
		t.Fatal("read through a junction")
	}
	entries, err := fs.ListDir("specs")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Kind != KindSymlink {
		t.Fatalf("junction entry %+v, want one %s entry", entries, KindSymlink)
	}
}

func TestWindowsJunctionSpecifyIsNotAProject(t *testing.T) {
	root := t.TempDir()
	real := t.TempDir()
	writeT(t, filepath.Join(real, "memory", "roadmap.md"), "# Roadmap\n")
	mkJunction(t, filepath.Join(root, ".specify"), real)
	info, err := os.Lstat(filepath.Join(root, ".specify"))
	if err != nil {
		t.Fatal(err)
	}
	if !IsLink(info) {
		t.Fatalf("a .specify junction is not reported as a link (mode %v)", info.Mode())
	}
	fs, err := New(root)
	if err != nil {
		t.Fatal(err)
	}
	_, err = fs.ReadRel(".specify/memory/roadmap.md")
	wantCode(t, "roadmap under a .specify junction", err, CodeUnsafe)
}

func TestWindowsHardLinkAndCaseShareIdentity(t *testing.T) {
	root := t.TempDir()
	writeT(t, filepath.Join(root, "specs", "tasks.md"), "- [x] T001\n")
	if err := os.Link(filepath.Join(root, "specs", "tasks.md"), filepath.Join(root, "specs", "copy.md")); err != nil {
		t.Fatal(err)
	}
	fs, err := New(root)
	if err != nil {
		t.Fatal(err)
	}
	a, err := fs.StatRel("specs/tasks.md")
	if err != nil {
		t.Fatal(err)
	}
	b, err := fs.StatRel("specs/copy.md")
	if err != nil {
		t.Fatal(err)
	}
	c, err := fs.StatRel("SPECS/TASKS.md")
	if err != nil {
		t.Fatal(err)
	}
	if a.ID == "" || a.ID != b.ID || a.ID != c.ID {
		t.Fatalf("identities differ: %q %q %q", a.ID, b.ID, c.ID)
	}
	d, err := fs.StatRel("specs")
	if err != nil {
		t.Fatal(err)
	}
	if d.ID == a.ID {
		t.Fatal("a directory and a file share an identity")
	}
}

func TestWindowsSensitiveNamesAnyCase(t *testing.T) {
	root := t.TempDir()
	writeT(t, filepath.Join(root, ".ENV"), "TOKEN=x\n")
	writeT(t, filepath.Join(root, "Secrets.JSON"), "{}\n")
	fs, err := New(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{".ENV", ".env", "Secrets.JSON"} {
		_, err := fs.ReadRel(rel)
		wantCode(t, rel, err, CodeSensitive)
	}
	if fs.files != 0 {
		t.Fatalf("%d files counted; a sensitive file was read", fs.files)
	}
}

func TestWindowsChangedFileIsDetected(t *testing.T) {
	root := t.TempDir()
	writeT(t, filepath.Join(root, "notes.md"), "stable")
	fs, err := New(root)
	if err != nil {
		t.Fatal(err)
	}
	fs.SetAfterReadHook(func(p string) {
		f, err := os.OpenFile(p, os.O_WRONLY|os.O_APPEND, 0)
		if err != nil {
			t.Errorf("append: %v", err)
			return
		}
		f.WriteString("-grown")
		f.Close()
	})
	_, err = fs.ReadRel("notes.md")
	wantCode(t, "grown file", err, CodeChanged)
}

// R4: while a read holds the parent chain, no component can be renamed.
func TestWindowsHeldChainBlocksRename(t *testing.T) {
	root := t.TempDir()
	writeT(t, filepath.Join(root, "specs", "001-x", "tasks.md"), "- [ ] T001\n")
	fs, err := New(root)
	if err != nil {
		t.Fatal(err)
	}
	var renameErrs []error
	fs.SetAfterReadHook(func(string) {
		renameErrs = append(renameErrs,
			os.Rename(filepath.Join(root, "specs", "001-x"), filepath.Join(root, "specs", "001-moved")),
			os.Rename(filepath.Join(root, "specs"), filepath.Join(root, "specs-moved")),
		)
	})
	if _, err := fs.ReadRel("specs/001-x/tasks.md"); err != nil {
		t.Fatal(err)
	}
	for i, e := range renameErrs {
		if e == nil {
			t.Fatalf("rename %d succeeded while the chain was held", i)
		}
	}
	fs.SetAfterReadHook(nil)
	// Released afterwards: the same rename now works.
	if err := os.Rename(filepath.Join(root, "specs"), filepath.Join(root, "specs-moved")); err != nil {
		t.Fatalf("rename after release: %v", err)
	}
}

func TestWindowsListDirReadsHeldHandle(t *testing.T) {
	root := t.TempDir()
	writeT(t, filepath.Join(root, "specs", "b.md"), "b")
	writeT(t, filepath.Join(root, "specs", "a", "x.md"), "x")
	fs, err := New(root)
	if err != nil {
		t.Fatal(err)
	}
	got, err := fs.ListDir("specs")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Name != "a" || got[0].Kind != KindDir || got[1].Name != "b.md" || got[1].Kind != KindFile {
		t.Fatalf("listing %+v", got)
	}
	if got[0].ID == "" || got[1].ID == "" {
		t.Fatal("listing entries have no identity")
	}
}
