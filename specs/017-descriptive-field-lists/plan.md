# Implementation Plan: Nested lists in descriptive fields

**Branch**: `017-descriptive-field-lists` | **Date**: 2026-12-04 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/017-descriptive-field-lists/spec.md` (roadmap 022, Issue #95, D-2026-12-04-01)

## Summary

The roadmap reader collects a descriptive field's value (`Description`, `Outcome`, `Scope (in)`/`Scope`) as "the field line plus wrapped continuation text", and stops collecting at the first nested list item or block. This feature replaces that rule for the three descriptive fields only: a small body state follows the field until the next unindented line, heading, break or item. It adds nested list items as value lines (marker kept, two spaces per nesting level, wrapped text joined with spaces). It records a warning line for every other visible nested block (paragraph after a blank line, quote, fence, indented code, table, HTML block), and HTML comments are skipped silently.

The body state only builds the value and records warnings. Every line still goes through the existing checks afterwards, so nothing that is fatal today stops being fatal, and nothing new becomes fatal. `Depends on`, `Spec dir` and `superseded-by` keep the existing `pending` path unchanged. A new diagnostic, `SS_FIELD_CONTENT_UNREAD` (warning), is emitted in `analyze.go` from line numbers stored on the raw item, the same way `SS_FIELD_PLACEHOLDER` is.

## Technical Context

**Language/Version**: Go (module `github.com/tosin2013/spec-status`), `CGO_ENABLED=0`

**Primary Dependencies**: standard library only in `internal/status` (unchanged)

**Storage**: N/A (read-only CLI)

**Testing**: `go test ./...`; new hand-written fixtures under `testdata/field-lists/` with expected values written by hand in `internal/status/field_lists_test.go`; byte-identical baseline comparison of every existing fixture root

**Target Platform**: all released platforms (linux/darwin amd64+arm64, windows amd64+arm64); parsing is platform-independent

**Project Type**: CLI plus Go library (`pkg/status`)

**Performance Goals**: no measurable change; one pass over the lines, as today

**Constraints**: constitution Art. I–VI; no schema change; existing outputs byte-identical (FR-010)

**Scale/Scope**: one parser change (`internal/status/parse.go`), one diagnostic emission (`analyze.go`), docs and contracts, fixtures and tests; extension version 0.6.1

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Article | Check | Result |
|---|---|---|
| I Truthful evidence | Values hold only what the file says; content not read is named by a warning instead of dropped silently | PASS (improves) |
| II Standalone, side-effect-free | No new imports, I/O, network or subprocess; `imports_test.go` unchanged | PASS |
| III Narrow, safe input | No new accepted item or field shape; every existing fatal rule still runs on every line; nesting limit unchanged | PASS |
| IV History is not completion | No change to statuses, supersession or dependencies | PASS |
| V–VI Compatibility | Schema 1.0 unchanged; default exit code unchanged (warning < `error`); existing fixture output byte-identical | PASS |
| VII–VIII Distribution and mutation | Patch release through the existing workflow; no write-back | PASS |

Post-design re-check: PASS. The design (research R1–R5) adds no fatal path and no dependency.

## Project Structure

### Documentation (this feature)

```text
specs/017-descriptive-field-lists/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   └── descriptive-values.md
├── checklists/requirements.md
└── tasks.md             # /speckit-tasks
```

### Source Code (repository root)

```text
internal/status/
├── parse.go             # descriptive body state; Unread lines on rawItem
├── analyze.go           # emit SS_FIELD_CONTENT_UNREAD
├── model.go             # (if needed) rawItem field
└── field_lists_test.go  # new: hand-written expectations
testdata/field-lists/    # new fixture roots (one per case group)
specs/001-spec-status/
├── roadmap-format.md    # grammar: descriptive values with nested lists
├── diagnostics.md       # new code
└── tasks.md             # implementation record row
docs/limits.md           # what is and is not read under descriptive fields
extensions/spec-status/{extension.yml,README.md}   # 0.6.1
```

**Structure Decision**: single Go module, existing layout; the change stays inside `internal/status`, so `pkg/status` gets it through the shared report.

## Complexity Tracking

No constitution violations.
