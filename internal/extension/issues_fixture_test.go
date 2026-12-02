package extension

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/tosin2013/spec-status/internal/status"
)

// Feature 016 (contracts/issue-list-fixture.md): for every skill fixture
// whose EXPECTED.md has a "- Links:" line, the hand-written links must equal
// the `Issue #N` references in each item's roadmap entry, and every issue the
// "- Groups:" line names must exist in the recorded issues.json (except
// clauses starting with "missing"). The groups themselves stay hand-counted;
// this test never derives them.

var (
	linksLineRE  = regexp.MustCompile(`(?m)^- Links:\s*(.+)$`)
	groupsLineRE = regexp.MustCompile(`(?m)^- Groups:\s*(.+)$`)
	issueRefRE   = regexp.MustCompile(`\bIssue #(\d+)\b`)
	hashNumRE    = regexp.MustCompile(`#(\d+)\b`)
	headingRE    = regexp.MustCompile(`^#{2,3} `)
)

type recordedIssue struct {
	Number        int    `json:"number"`
	Title         string `json:"title"`
	State         string `json:"state"`
	URL           string `json:"url"`
	IsPullRequest bool   `json:"isPullRequest"`
}

func TestIssueFixturesLinksAndRecordedList(t *testing.T) {
	cases, _ := filepath.Glob(filepath.Join(repoRoot, "testdata", "skills", "*", "EXPECTED.md"))
	ran := 0
	for _, exp := range cases {
		text := readFile(t, exp)
		lm := linksLineRE.FindStringSubmatch(text)
		if lm == nil {
			continue
		}
		ran++
		dir := filepath.Dir(exp)
		t.Run(filepath.Base(dir), func(t *testing.T) {
			abs, err := filepath.Abs(dir)
			if err != nil {
				t.Fatal(err)
			}
			rep := status.Evaluate(status.Option{Root: abs, CWD: abs, FailOn: "none"})
			if rep.Outcome != "report" {
				t.Fatalf("outcome %s", rep.Outcome)
			}
			if got, want := roadmapLinks(t, abs, rep), parseLinks(lm[1]); got != want {
				t.Errorf("Issue #N links in the roadmap:\n got  %s\n want %s", got, want)
			}

			raw, err := os.ReadFile(filepath.Join(dir, "issues.json"))
			if err != nil {
				t.Fatal(err)
			}
			var issues []recordedIssue
			if err := json.Unmarshal(raw, &issues); err != nil {
				t.Fatalf("issues.json: %v", err)
			}
			known := map[string]bool{}
			for _, is := range issues {
				if is.Number <= 0 || (is.State != "OPEN" && is.State != "CLOSED") || is.URL == "" {
					t.Errorf("issues.json entry %+v: number, state OPEN/CLOSED and url are required", is)
				}
				if !strings.HasPrefix(is.URL, "https://github.com/example/project/") {
					t.Errorf("issues.json #%d uses a non-placeholder URL %q", is.Number, is.URL)
				}
				known[strconv.Itoa(is.Number)] = true
			}
			gm := groupsLineRE.FindStringSubmatch(text)
			if gm == nil {
				t.Fatal("EXPECTED.md has a Links line but no '- Groups:' line")
			}
			for _, clause := range strings.Split(gm[1], ";") {
				clause = strings.TrimSpace(clause)
				if clause == "" || strings.HasPrefix(clause, "missing") {
					continue
				}
				for _, m := range hashNumRE.FindAllStringSubmatch(clause, -1) {
					if !known[m[1]] {
						t.Errorf("Groups clause %q names #%s, which is not in issues.json", clause, m[1])
					}
				}
			}
		})
	}
	if ran > 0 && !strings.Contains(readFile(t, extPath("commands", "speckit.spec-status.issues.md")), "from <") {
		t.Error("the issues command does not document the `from <path>` recorded-list input")
	}
}

// roadmapLinks returns "ID #a, #b; ID #c" for items whose entry (from the
// item heading to the next item heading or ##/### heading) names issues.
func roadmapLinks(t *testing.T, root string, rep status.Report) string {
	t.Helper()
	cache := map[string][]string{}
	starts := map[string][]int{}
	for _, it := range rep.Items {
		starts[it.Path] = append(starts[it.Path], it.Line)
	}
	var parts []string
	for _, it := range rep.Items {
		lines, ok := cache[it.Path]
		if !ok {
			raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(it.Path)))
			if err != nil {
				t.Fatal(err)
			}
			lines = strings.Split(string(raw), "\n")
			cache[it.Path] = lines
		}
		end := len(lines)
		for _, s := range starts[it.Path] {
			if s > it.Line && s-1 < end {
				end = s - 1
			}
		}
		var nums []string
		for i := it.Line; i < end; i++ { // lines[i] is line i+1; skip the heading itself
			if headingRE.MatchString(lines[i]) {
				break
			}
			for _, m := range issueRefRE.FindAllStringSubmatch(lines[i], -1) {
				nums = append(nums, "#"+m[1])
			}
		}
		if len(nums) > 0 {
			parts = append(parts, it.ID+" "+strings.Join(nums, ", "))
		}
	}
	return strings.Join(parts, "; ")
}

func parseLinks(s string) string {
	var parts []string
	for _, c := range strings.Split(s, ";") {
		if c = strings.TrimSpace(c); c != "" {
			parts = append(parts, c)
		}
	}
	return strings.Join(parts, "; ")
}
