package status

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
)

// Feature 017 (roadmap 022, Issue #95, D-2026-12-04-01): nested lists in
// Description, Outcome and Scope (in) are read into the value; any other
// nested block is reported as SS_FIELD_CONTENT_UNREAD. Every expected value
// below is written by hand from the fixture files in testdata/field-lists/,
// never generated from spec output (specs/017-descriptive-field-lists,
// contracts/descriptive-values.md).

type fieldValues struct {
	Description *string `json:"description"`
	Outcome     *string `json:"outcome"`
	Scope       *string `json:"scope"`
}

func sp(s string) *string { return &s }

func fieldListsRoot(name string) string {
	return filepath.Join("..", "..", "testdata", "field-lists", name)
}

// jsonValues returns each item's three descriptive values as the JSON shows
// them (null for an unset value).
func jsonValues(t *testing.T, rep Report) map[string]fieldValues {
	t.Helper()
	var doc struct {
		Items []struct {
			ID string `json:"id"`
			fieldValues
		} `json:"items"`
	}
	if err := json.Unmarshal(JSON(rep), &doc); err != nil {
		t.Fatal(err)
	}
	out := map[string]fieldValues{}
	for _, it := range doc.Items {
		out[it.ID] = it.fieldValues
	}
	return out
}

func unreadLines(rep Report) []int {
	lines := []int{}
	for _, d := range rep.Diagnostics {
		if d.Code == "SS_FIELD_CONTENT_UNREAD" {
			if d.Severity != "warning" || d.Path != ".specify/memory/roadmap.md" {
				return []int{-1}
			}
			lines = append(lines, d.Line)
		}
	}
	sort.Ints(lines)
	return lines
}

func show(p *string) string {
	if p == nil {
		return "null"
	}
	b, _ := json.Marshal(*p)
	return string(b)
}

func checkValues(t *testing.T, got, want map[string]fieldValues) {
	t.Helper()
	for id, w := range want {
		g := got[id]
		for _, f := range []struct {
			name      string
			got, want *string
		}{{"description", g.Description, w.Description}, {"outcome", g.Outcome, w.Outcome}, {"scope", g.Scope, w.Scope}} {
			if show(f.got) != show(f.want) {
				t.Errorf("item %s %s:\n got  %s\n want %s", id, f.name, show(f.got), show(f.want))
			}
		}
	}
}

func TestFieldListsIssue95(t *testing.T) {
	rep := Evaluate(Option{Root: fieldListsRoot("issue-95"), FailOn: "none"})
	if rep.Fatal != nil {
		t.Fatalf("fatal %+v", rep.Fatal)
	}
	checkValues(t, jsonValues(t, rep), map[string]fieldValues{
		"001": {sp("One line."), sp("One line."), sp("one line.")},
		"002": {sp("Text on the field line."), sp("- Part 1: a bullet.\n- Part 2: another bullet."), sp("- first bullet;\n- second bullet.")},
	})
	if got := unreadLines(rep); len(got) != 0 {
		t.Errorf("SS_FIELD_CONTENT_UNREAD at %v, want none", got)
	}
}

func TestFieldListsForms(t *testing.T) {
	rep := Evaluate(Option{Root: fieldListsRoot("list-forms"), FailOn: "none"})
	if rep.Fatal != nil {
		t.Fatalf("fatal %+v", rep.Fatal)
	}
	checkValues(t, jsonValues(t, rep), map[string]fieldValues{
		"001": {
			sp("Lead.\n- **A:** one wrapped.\n- **B:** two."),
			sp("1. first\n  - nested\n2. second"),
			sp("* loose a\n* loose b"),
		},
		"002": {
			sp("Lead text that wraps.\n- item one lazy tail.\n- item two"),
			sp("- a\n  + b\n    1) c"),
			sp("Plain label.\n- only item"),
		},
		"003": {
			sp("- **Outcome:** this is list text, not a field."),
			sp("- after the comment"),
			nil, // Scope (out) and Notes are not values
		},
	})
	if got := unreadLines(rep); len(got) != 0 {
		t.Errorf("SS_FIELD_CONTENT_UNREAD at %v, want none", got)
	}
}

func TestFieldListsUnreadBlocks(t *testing.T) {
	root := fieldListsRoot("unread-blocks")
	rep := Evaluate(Option{Root: root})
	if rep.Fatal != nil {
		t.Fatalf("fatal %+v", rep.Fatal)
	}
	checkValues(t, jsonValues(t, rep), map[string]fieldValues{
		"001": {sp("Lead."), sp("- item\n- next item"), nil},
		"002": {sp("Lead."), nil, sp("- item\n  - nested\n- after")},
		"003": {sp("Lead."), sp("Lead."), sp("Lead.")},
		"004": {sp("Lead."), nil, sp("- item")},
	})
	// Hand count, from testdata/field-lists/unread-blocks/README.md.
	want := []int{13, 18, 24, 27, 33, 42, 45, 50, 59, 62}
	if got := unreadLines(rep); !reflect.DeepEqual(got, want) {
		t.Errorf("SS_FIELD_CONTENT_UNREAD lines %v, want %v", got, want)
	}
	if got := ExitCode(rep); got != 0 {
		t.Errorf("exit %d with the default --fail-on, want 0", got)
	}
	if got := ExitCode(Evaluate(Option{Root: root, FailOn: "warning"})); got != 1 {
		t.Errorf("exit %d with --fail-on warning, want 1", got)
	}
}

// inlineRoadmap writes one roadmap into a temporary project root.
func inlineRoadmap(t *testing.T, body string) Report {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, ".specify", "memory")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	doc := "# Spec Roadmap\n\n## Planned Specs\n\n" + body + "\n---\n\n**Version**: 1.0.0 | **Ratified**: 2026-01-01 | **Last Amended**: 2026-01-01\n"
	if err := os.WriteFile(filepath.Join(dir, "roadmap.md"), []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	return Evaluate(Option{Root: root, FailOn: "none"})
}

// FR-008, FR-009 and the edge cases: nothing that was fatal stops being
// fatal, and fields that are not values gain no diagnostic. Lines count from
// the inline roadmap: the item heading is line 5.
func TestFieldListsUnchangedRules(t *testing.T) {
	fatal := []struct {
		name, body, code string
		line             int
	}{
		{"list under Depends on", "### 001 — A [status: planned]\n\n- **Depends on:**\n  - 002\n", "SS_ITEM_MALFORMED", 8},
		{"list under Spec dir", "### 001 — A [status: planned]\n\n- **Spec dir:**\n  - specs/001-a\n", "SS_ITEM_MALFORMED", 8},
		{"list under superseded-by", "### 001 — A [status: planned]\n\n- **superseded-by:**\n  - 002\n", "SS_ITEM_MALFORMED", 8},
		{"item-like line under Description", "### 001 — A [status: planned]\n\n- **Description:**\n  - 003 — x\n", "SS_ITEM_MALFORMED", 8},
		{"metric label under Description", "### 001 — A [status: planned]\n\n- **Description:**\n  - Depends on: 001\n", "SS_ITEM_MALFORMED", 8},
	}
	for _, c := range fatal {
		t.Run(c.name, func(t *testing.T) {
			rep := inlineRoadmap(t, c.body)
			if rep.Fatal == nil || rep.Fatal.Code != c.code || rep.Fatal.Line != c.line {
				t.Fatalf("fatal %+v, want %s at line %d", rep.Fatal, c.code, c.line)
			}
		})
	}
	t.Run("nesting limit", func(t *testing.T) {
		body := "### 001 — A [status: planned]\n\n- **Description:**\n"
		indent := "  "
		for i := 0; i < maxNesting+2; i++ {
			body += indent + "- level\n"
			indent += "  "
		}
		rep := inlineRoadmap(t, body)
		if rep.Fatal == nil || rep.Fatal.Code != "SS_INPUT_LIMIT" {
			t.Fatalf("fatal %+v, want SS_INPUT_LIMIT", rep.Fatal)
		}
	})
	t.Run("lists under Scope (out) and Notes", func(t *testing.T) {
		rep := inlineRoadmap(t, "### 001 — A [status: planned]\n\n- **Scope (out):**\n  - x\n\n  para\n- **Notes:**\n  > quote\n")
		if rep.Fatal != nil {
			t.Fatalf("fatal %+v", rep.Fatal)
		}
		if got := unreadLines(rep); len(got) != 0 {
			t.Errorf("SS_FIELD_CONTENT_UNREAD at %v, want none", got)
		}
	})
}

// Review findings on PR #98 (local /code-review): each case once dropped
// visible text silently or lost an item's nesting. Inline roadmaps: the item
// heading is line 5 and the field line is line 7.
func TestFieldListsReviewCases(t *testing.T) {
	cases := []struct {
		name, fields string
		want         fieldValues
		unread       []int
	}{
		{"wrapped nested item keeps its indent",
			"- **Outcome:**\n  - a\n    - b\n      wrapped\n",
			fieldValues{nil, sp("- a\n  - b wrapped"), nil}, []int{}},
		{"unclosed deep fence ends with its item",
			"- **Description:**\n  - item\n    ```\n    code\n  - next\n",
			fieldValues{sp("- item\n- next"), nil, nil}, []int{9}},
		{"unclosed deep comment ends with its item",
			"- **Description:**\n  - item\n      <!-- x\n  - more item\n",
			fieldValues{sp("- item\n- more item"), nil, nil}, []int{}},
		{"indented code starting with a comment opener is code",
			"- **Description:** Lead.\n\n      <!-- visible code\n      more code\n  - item after\n",
			fieldValues{sp("Lead.\n- item after"), nil, nil}, []int{9}},
		{"table formed from continuation lines is reported",
			"- **Description:** a | b\n  --|--\n  c | d\n",
			fieldValues{sp("a | b"), nil, nil}, []int{8}},
		{"item opening with indented code is reported",
			"- **Description:**\n  -      code block\n",
			fieldValues{nil, nil, nil}, []int{8}},
		// Second review round.
		{"item with a pipe after a table is read",
			"- **Outcome:** Lead.\n\n  | a | b |\n  |---|---|\n  | 1 | 2 |\n  - item with a | pipe\n  - plain item\n",
			fieldValues{nil, sp("Lead.\n- item with a | pipe\n- plain item"), nil}, []int{9}},
		{"text after a deep one-line comment is reported",
			"- **Outcome:**\n  - item\n    <!-- c --> visible tail\n  - next\n",
			fieldValues{nil, sp("- item\n- next"), nil}, []int{9}},
		{"text after a deep comment's closing line is reported",
			"- **Outcome:**\n  - item\n    <!-- c\n    end --> visible tail\n  - next\n",
			fieldValues{nil, sp("- item\n- next"), nil}, []int{10}},
		{"deep HTML block content is not read",
			"- **Outcome:**\n  - item\n      <div>\n      - hidden\n      </div>\n  - next\n",
			fieldValues{nil, sp("- item\n- next"), nil}, []int{9}},
		{"deep thematic break is reported",
			"- **Outcome:**\n  - item\n    ***\n  - next\n",
			fieldValues{nil, sp("- item\n- next"), nil}, []int{9}},
		{"deep setext underline is reported",
			"- **Outcome:**\n  - item\n    ---\n  - next\n",
			fieldValues{nil, sp("- item\n- next"), nil}, []int{9}},
		{"indented code with a blank line is one block",
			"- **Outcome:** Lead.\n\n      code1\n\n      code2\n  - next\n",
			fieldValues{nil, sp("Lead.\n- next"), nil}, []int{9}},
		{"ordered marker other than 1 does not interrupt a paragraph",
			"- **Outcome:** We ship in\n  2026. Then more.\n",
			fieldValues{nil, sp("We ship in 2026. Then more."), nil}, []int{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rep := inlineRoadmap(t, "### 001 — A [status: planned]\n\n"+c.fields)
			if rep.Fatal != nil {
				t.Fatalf("fatal %+v", rep.Fatal)
			}
			checkValues(t, jsonValues(t, rep), map[string]fieldValues{"001": c.want})
			if got := unreadLines(rep); !reflect.DeepEqual(got, c.unread) {
				t.Errorf("SS_FIELD_CONTENT_UNREAD lines %v, want %v", got, c.unread)
			}
		})
	}
}
