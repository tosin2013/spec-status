package safeio

import "testing"

// Feature 015, FR-003: path components that Windows would not open as named
// are refused on every platform, so one project gives one report everywhere.
func TestNormalizeRelWindowsHazards(t *testing.T) {
	refused := []string{
		// alternate data streams and drive letters
		"specs/001/tasks.md:hidden", "c:x", "a/b:c/d",
		// reserved device names, any case, with or without an extension
		"CON", "con", "nul.md", "specs/AUX/tasks.md", "com1.txt", "COM0", "LPT9.log",
		"COM¹", "lpt³.md", "PRN", "con .txt",
		// trailing dot or space
		"specs.", "specs/001/tasks.md.", "tasks.md ", "specs /x",
		// 8.3 short-name aliases
		"SPECS~1", "specs/SECRET~1.JSO", "x~12",
	}
	for _, rel := range refused {
		if got, err := NormalizeRel(rel); err == nil || err.Error() != CodeUnsafe {
			t.Errorf("NormalizeRel(%q) = %q, %v; want %s", rel, got, err, CodeUnsafe)
		}
	}
	accepted := []string{
		"console.md", "nullable/tasks.md", "com10.md", "lpt.md", "a~b.md", "notes~.md",
		"CONTRIBUTING.md", "specs/001-con/tasks.md", "specs/001-x/tasks.md", ".specify/memory/roadmap.md",
		"file.t~1",
	}
	for _, rel := range accepted {
		if got, err := NormalizeRel(rel); err != nil || got != rel {
			t.Errorf("NormalizeRel(%q) = %q, %v; want it unchanged", rel, got, err)
		}
	}
}

// A hazard is refused before the sensitive-name check, so an 8.3 alias of a
// sensitive file is never opened under its short name.
func TestShortNameAliasIsRefusedBeforeOpen(t *testing.T) {
	fs, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{"SECRET~1.JSO", "specs/CREDEN~1/x.md"} {
		if _, err := fs.ReadRel(rel); err == nil || err.Error() != CodeUnsafe {
			t.Errorf("ReadRel(%q) err=%v, want %s", rel, err, CodeUnsafe)
		}
	}
}
