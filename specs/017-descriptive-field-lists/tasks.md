# Tasks: Nested lists in descriptive fields

**Input**: `specs/017-descriptive-field-lists/` (spec, plan, research, data-model, contracts/descriptive-values.md, quickstart)

**Tests**: required. FR-013 asks for hand-written expectations, and FR-010 for a byte-identical baseline.

## Phase 1: Setup

- [X] T001 Record the baseline:
  - build `spec` from `main` into `<scratch>/spec-base`;
  - for every fixture root (each directory under `testdata/` with a non-symlink `.specify`, plus the repository root), save the `--json` and `--color=never` output and the exit code into `<scratch>/baseline/`.

  T016 uses this baseline.

## Phase 2: Foundational

- [X] T002 Add `Unread []int` to the raw item in `internal/status/parse.go`. In `internal/status/analyze.go`, emit one `SS_FIELD_CONTENT_UNREAD` per line:
  - severity `warning`;
  - roadmap path and line, and the item ID;
  - message `Content nested under a Description, Outcome, or Scope field is not read into its value.`

  Emit it beside `SS_FIELD_PLACEHOLDER`, and keep the `diagLess` ordering.
- [X] T003 Document `SS_FIELD_CONTENT_UNREAD` in `specs/001-spec-status/diagnostics.md`, citing "warning, report", D-2026-12-04-01 and feature 017.

## Phase 3: User Story 1 — a field written as a nested list keeps its text (P1)

**Goal**: list items under `Description`, `Outcome`, `Scope (in)` and `Scope` reach the value (FR-001 to FR-005).

**Independent test**: `testdata/field-lists/issue-95` gives the issue's expected strings.

- [X] T004 [P] [US1] Create the hand-written fixture roots:
  - `testdata/field-lists/issue-95/.specify/memory/roadmap.md`: the issue's minimal roadmap, verbatim;
  - `testdata/field-lists/list-forms/.specify/memory/roadmap.md`, with one item per row of the "Read into the value" table in `contracts/descriptive-values.md`, plus:
    - lazy continuation;
    - an empty item (`  -`);
    - a nested item that looks like a field (`  - **Outcome:** x` under Description);
    - a list after a single-line HTML comment.
- [X] T005 [US1] Write `internal/status/field_lists_test.go`. For each item in both fixtures, assert the `description`, `outcome` and `scope` strings, written by hand from the fixture (never from `spec` output), and assert that no `SS_FIELD_CONTENT_UNREAD` is reported. Run it and confirm it fails before T006.
- [X] T006 [US1] Implement the descriptive body state in `internal/status/parse.go`, following research R2 and R3:
  - descriptive fields stop using `pending`, and metric fields keep it;
  - the state is closed by a column-0 visible line, by `flush()`, and at end of file;
  - it never `continue`s past the existing checks, except for deeper fences and comments, which it skips itself;
  - value lines are built from `"  "`×level, the marker as written, and the text;
  - paragraph text joins the current target with one space.
- [X] T007 [US1] Make T005 pass, then run `CGO_ENABLED=0 go test ./internal/status ./pkg/status ./internal/conformance`.

## Phase 4: User Story 2 — content not read is named (P2)

**Goal**: FR-006 and FR-007.

**Independent test**: `testdata/field-lists/unread-blocks` gives exactly one warning per block, at its first line.

- [X] T008 [P] [US2] Create `testdata/field-lists/unread-blocks/.specify/memory/roadmap.md` with one item per block kind:
  - a paragraph after a blank line, both under the field and under a list item;
  - a quote;
  - a fence at two columns and a fence under a nested item at six columns;
  - indented code after a blank line;
  - a table;
  - an HTML `<details>` block;
  - an HTML comment, which must not be reported;
  - a field with only an unread block, whose value is `null`.

  Add a `README.md` listing each expected warning line, counted by hand.
- [X] T009 [US2] Extend `internal/status/field_lists_test.go` for `unread-blocks`:
  - the exact set of `SS_FIELD_CONTENT_UNREAD` lines and the value of each item, both from the README;
  - exit code 0 with the default `--fail-on`, and 1 with `--fail-on warning`, through `status.ExitCode`.
- [X] T010 [US2] Complete the block classification in `internal/status/parse.go` (R3 rules 2, 3 and 6) until T009 passes.

## Phase 5: User Story 3 — nothing else changes (P1)

**Goal**: FR-008 to FR-011.

- [X] T011 [P] [US3] Add cases to `internal/status/field_lists_test.go`. Each is an inline roadmap, so it needs no new fixture root:
  - a list under `Depends on`, `Spec dir` and `superseded-by` is still fatal with the same code and line;
  - nested lists under `Scope (out)` and `Notes` add no diagnostic;
  - an item-like line (`  - 003 — x`) and a metric label (`  - Depends on: 001`) nested under `Description` are still fatal at the same line;
  - nesting beyond the limit is still `SS_INPUT_LIMIT`.
- [X] T012 [US3] Check that `pkg/status` returns the new values. `pkg/status/status_test.go` already compares library and CLI bytes on every fixture root, so make sure the new `testdata/field-lists/*` roots are covered by that walk.

## Phase 6: Polish

- [X] T013 [P] Update `specs/001-spec-status/roadmap-format.md`, adding a feature 017 paragraph:
  - what is read under descriptive fields;
  - the value form;
  - which blocks are warned;
  - that metric fields are unchanged.
- [X] T014 [P] Update `docs/limits.md`, which currently lists descriptive-field behavior:
  - nested lists are read;
  - other nested blocks are warned, not read.

  Update the README limits line if it mentions this.
- [X] T015 [P] Bump the version for the patch release: `extensions/spec-status/extension.yml` and its `README.md` heading to `0.6.1`. Any other place the release check requires it is covered by `TestDocsInstallCommandsAreNotPinned` and the `verify` job.
- [X] T016 Compare with the T001 baseline. Every fixture root must be byte-identical (FR-010, SC-003). The only expected differences are:
  - the new `testdata/field-lists/*` roots;
  - the repository root, whose `--json` gains the 021 Description list and roadmap 022.

  Check SC-002 on the repository root.
- [X] T017 Run `CGO_ENABLED=0 go test ./...`, `go vet ./...`, `gofmt -l .` and `actionlint`. `TestReadmeSamples` must pass; update any README or docs sample whose real output changed.
- [X] T018 Add the implementation record row in `specs/001-spec-status/tasks.md`, as "Implemented; not yet released or verified", with the tests run and the baseline result.

## Dependencies

- T001 comes before everything else.
- T002 and T003 come before US1 and US2.
- US1, in the order T004 → T005 → T006 → T007, comes before US2: T010 builds on T006's state.
- US3's T011 can be written after T002, and passes once T006 and T010 are in.
- The Polish phase comes after all stories. T016 needs T001.

## Parallel opportunities

- T004 with T008, which are fixtures only.
- T013, T014 and T015, which touch different files.

## Implementation strategy

- **MVP:** US1 fixes Issue #95 by itself.
- **Same release:** US2 and US3 ship with it in v0.6.1.

## Implementation notes

- **T001:** baseline of 301 files from 43 roots: `--json`, `--color=never`, `--explain` and `inventory --json`, each with its exit code.
- **T006/T010:** the fixtures exposed two gaps, both fixed:
  - the second line of a quote was reported as a new block, so lines after an unread block now continue it until a blank line or a list item;
  - an empty marker was joined as text, so it is now warned (spec edge case updated).
- **T005:** the three value tests fail against `main`'s parser and pass after the change. The unchanged-rules test passes on both, as intended.
- **T016:** every baseline file is byte-identical except:
  - the repository root's `--json`, whose only change is entry 021's Description gaining its five sub-bullets (SC-002);
  - the three new `testdata/field-lists/*` roots (21 new files).
- **Review:** a local `/code-review` (medium) of PR #98 found six parser defects and one docs nit, each reproduced. All are fixed, with a hand-written regression case each in `TestFieldListsReviewCases`; all six fail on the previous commit. The defects:
  - a wrapped nested item lost its indentation;
  - an unclosed fence or comment deeper than three columns swallowed later items: it now ends when its list item ends, as renderers do;
  - indented code starting with `<!--` was taken for a comment;
  - a table formed from continuation lines silently dropped its rows: it is now reported at the delimiter row;
  - an item opening with indented code (marker plus five or more spaces) was read as text: it is now reported.

  The docs nit: the `docs/limits.md` bullet was placed inside a nested list. Doomer was tried first: the upload succeeded, but the service returned no findings (`agent_assessment_required`, `full_review_disabled`).
- **Second review:** a second local `/code-review` (medium) found eight more cases (six bugs and two nits), plus a README gap. All are fixed, with a regression case each; all eight fail on the previous commit. The cases:
  - a list item containing `|` after a table was dropped;
  - text after a deep comment's `-->` was dropped silently (one-line and multi-line forms);
  - list lines inside an HTML block deeper than five columns were read;
  - a deep thematic break or setext underline was joined as text;
  - indented code with a blank line inside was reported twice;
  - an ordered marker other than 1 directly after text split the text.

  The README gap: the README diagnostic table lacked the new code, and now has it.
- **T017:** `TestOutputReferenceCodesMatchDiagnosticsContract` required the new code in `extensions/spec-status/reference/output.md` too; added. `go test ./...`, `go vet`, gofmt and actionlint are clean.
