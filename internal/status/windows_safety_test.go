//go:build windows

package status

// Feature 015, US2: on Windows a directory junction is refused exactly as a
// symbolic link is on Unix (compare TestInventorySymlinksAreNotFollowed).

import (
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

func TestInventoryJunctionsAreNotFollowed(t *testing.T) {
	dir := invProject(t)
	outside := t.TempDir()
	writeFile(t, filepath.Join(outside, "tasks.md"), "- [x] T001 outside\n")
	writeFile(t, filepath.Join(dir, "specs", "001-real", "spec.md"), "# Real\n")
	mkJunction(t, filepath.Join(dir, "specs", "002-linked"), outside)
	rep := EvaluateInventory(InventoryOption{Root: dir})
	linked := folderNamed(t, rep, "002-linked")
	if !linked.Skipped || linked.Feature || linked.Tasks != nil || !hasInvDiag(rep, "SS_PATH_UNSAFE", "specs/002-linked") {
		t.Fatalf("junction folder: %+v diags %+v", linked, rep.Diagnostics)
	}
}

func TestStatusTasksUnderJunctionAreRefused(t *testing.T) {
	dir := t.TempDir()
	outside := t.TempDir()
	writeFile(t, filepath.Join(outside, "spec.md"), "# Outside\n")
	writeFile(t, filepath.Join(outside, "tasks.md"), "- [x] T001 OUTSIDE-SENTINEL\n")
	writeFile(t, filepath.Join(dir, ".specify", "memory", "roadmap.md"),
		"### 001 — Linked [status: planned]\n\n- Spec dir: specs/001-linked\n")
	writeFile(t, filepath.Join(dir, "specs", ".keep"), "")
	mkJunction(t, filepath.Join(dir, "specs", "001-linked"), outside)
	rep := Evaluate(Option{Root: dir, CWD: dir})
	if rep.Outcome != "report" {
		t.Fatalf("outcome %s: %+v", rep.Outcome, rep.Fatal)
	}
	js := string(JSON(rep))
	if strings.Contains(js, "OUTSIDE-SENTINEL") || strings.Contains(js, `"checked":1`) {
		t.Fatalf("content under a junction was read: %s", js)
	}
	if !strings.Contains(js, `"SS_PATH_UNSAFE"`) {
		t.Fatalf("no SS_PATH_UNSAFE diagnostic: %s", js)
	}
}

func TestStatusRoadmapJunctionIsFatal(t *testing.T) {
	dir := t.TempDir()
	real := t.TempDir()
	writeFile(t, filepath.Join(real, "roadmap.md"), "### 001 — X [status: planned]\n")
	writeFile(t, filepath.Join(dir, ".specify", ".keep"), "")
	mkJunction(t, filepath.Join(dir, ".specify", "memory"), real)
	rep := Evaluate(Option{Root: dir, CWD: dir})
	if rep.Outcome != "fatal" {
		t.Fatalf("roadmap under a junction: outcome %s", rep.Outcome)
	}
}
