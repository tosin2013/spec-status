package status

import (
	"path/filepath"
	"strings"
	"testing"
)

// Feature 015, FR-005 and US1 scenario 4: report paths use '/' on every
// platform, including Windows, also when --roadmap is given as an absolute
// path in the platform's own form.
func TestReportPathsUseSlashes(t *testing.T) {
	root, err := filepath.Abs("../../testdata/example-roadmap")
	if err != nil {
		t.Fatal(err)
	}
	for _, opt := range []Option{
		{Root: root, CWD: "."},
		{Root: root, CWD: ".", Roadmap: filepath.Join(root, ".specify", "memory", "roadmap.md")},
	} {
		js := string(JSON(Evaluate(opt)))
		if strings.Contains(js, `\\`) {
			t.Fatalf("report JSON contains a backslash (roadmap %q): %s", opt.Roadmap, js)
		}
		if !strings.Contains(js, `".specify/memory/roadmap.md"`) {
			t.Fatalf("roadmap path not reported as .specify/memory/roadmap.md: %s", js)
		}
	}
}
