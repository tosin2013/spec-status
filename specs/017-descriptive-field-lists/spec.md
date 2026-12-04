# Feature Specification: Nested lists in descriptive fields

**Feature Branch**: `017-descriptive-field-lists`

**Created**: 2026-12-04

**Status**: Draft

**Input**: Roadmap item 022, "Nested lists in descriptive fields", from Issue #95 and decision D-2026-12-04-01. The issue: "Item 002's `outcome` and `scope` are `null`, with no diagnostic … Only a field whose value is a nested bullet list is dropped." On one real roadmap, 15 of 23 tracking-issue drafts built by the issues skill had an empty Outcome or Scope (in).

## Context

The roadmap grammar (`specs/001-spec-status/roadmap-format.md`) already says "Descriptive fields keep their nested content" and "Nested non-reference bullets may be retained as descriptive text". The reader does not do that. Under `Description`, `Outcome`, `Scope (in)` or `Scope`, it reads the text on the field line and any wrapped continuation lines, then stops at the first nested list item or other block, and drops the rest without a diagnostic:

| Written as | Value today | Value after this feature |
|---|---|---|
| `- **Outcome:** One line.` | `One line.` | unchanged |
| `- **Outcome:** text that`<br>`  wraps onto a second line.` | `text that wraps onto a second line.` | unchanged |
| `- **Outcome:**`<br>`  - Part 1.`<br>`  - Part 2.` | `null` | `- Part 1.\n- Part 2.` |
| `- **Description:** Lead text.`<br>`  - **A:** one.`<br>`  - **B:** two.` | `Lead text.` | `Lead text.\n- **A:** one.\n- **B:** two.` |
| `- **Scope (in):** Lead.`<br><br>`  A second paragraph.` | `Lead.` | `Lead.`, plus a warning naming the paragraph's line |

This repository's own roadmap entry 021 is affected: its Description loses five sub-bullets.

The values reach users through `spec status --json` and the `pkg/status` library: agent skills (the issues skill's tracking-issue drafts, reviews) read them from there. Human text never shows them.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - A field written as a nested list keeps its text (Priority: P1)

A maintainer writes long Outcome and Scope (in) fields as nested bullet lists, as the speckit-roadmap extension's own entries do. When they or an agent read the roadmap through `spec status --json`, every bullet is in the field's value, in order, still recognizable as a list.

**Why this priority**: this is the reported defect; without it, tools built on the JSON produce empty or truncated text.

**Independent Test**: run `spec status --json` on the issue's minimal roadmap and compare item 002's `outcome` and `scope` with the hand-written expected strings.

**Acceptance Scenarios**:

1. **Given** a field with no text on its line followed by nested bullets, **When** the roadmap is read, **Then** the value is the bullets, one per line, each with its list marker, joined by newlines.
2. **Given** a field with text on its line followed by nested bullets, **When** the roadmap is read, **Then** the value is that text, then a newline, then the bullets as above.
3. **Given** a bullet whose text wraps onto indented continuation lines, **When** the roadmap is read, **Then** the wrapped lines join that bullet's line with single spaces, as wrapped field text does today.
4. **Given** a bullet with a nested sub-list, **When** the roadmap is read, **Then** each sub-bullet's line starts with two more spaces per level of nesting below the field's first level.
5. **Given** a loose list (blank lines between bullets, or between the field line and its first bullet), **When** the roadmap is read, **Then** the value is the same as for the tight list.
6. **Given** bullets written with `*`, `+` or ordered markers (`1.`, `2)`), **When** the roadmap is read, **Then** each line keeps the marker as written.

---

### User Story 2 - Content that is not read is named, not dropped silently (Priority: P2)

A maintainer puts a second paragraph, a quote, a code block, a table or an HTML block under a descriptive field. The reader does not take it into the value, but the report says so, at the line where that content starts, so nobody relies on a value that is missing part of what the roadmap shows.

**Why this priority**: the outcome of roadmap item 022 is "no descriptive text is lost silently"; lists cover the common case, this covers the rest.

**Independent Test**: on a fixture with one of each block under a descriptive field, the report has one warning per block at its first line, and each field's value holds only its field-line text and list lines.

**Acceptance Scenarios**:

1. **Given** a paragraph after a blank line, indented under a descriptive field or under one of its bullets, **When** the roadmap is read, **Then** the value leaves it out and a warning names that line.
2. **Given** a block quote, code fence, indented code, table or HTML block nested under a descriptive field, **When** the roadmap is read, **Then** the value leaves it out and a warning names its first line.
3. **Given** an HTML comment under a descriptive field, **When** the roadmap is read, **Then** nothing is reported: a comment is not visible content.
4. **Given** a roadmap with such a block, **When** `spec status` runs with the default `--fail-on error`, **Then** the exit code is unchanged; with `--fail-on warning`, the warning counts like any other warning.

---

### User Story 3 - Nothing else changes (Priority: P1)

A maintainer whose roadmap has no nested content under descriptive fields upgrades `spec` and sees exactly the same output as before.

**Why this priority**: compatibility (constitution Art. V–VI); the conformance fixtures are hand counts.

**Independent Test**: every existing fixture root gives byte-identical JSON and human text, and the same exit code, before and after the change, except fixtures added by this feature.

**Acceptance Scenarios**:

1. **Given** every existing fixture root, **When** the new build runs, **Then** its JSON, human text and exit code are byte-identical to the previous build's.
2. **Given** a list or other block nested under `Depends on`, `Spec dir` or `superseded-by`, **When** the roadmap is read, **Then** it is fatal exactly as today.
3. **Given** nested content under `Scope (out)`, `Notes`, `Governed by` or `Addresses`, **When** the roadmap is read, **Then** nothing changes: these fields are not reported as values, and no new warning is raised for them.

### Edge Cases

- A nested bullet that looks like a field (`  - **Outcome:** x` under Description) is list text, not a second field, as today.
- A nested line that looks like an item heading or a `Depends on` field is handled as today (fatal where it is fatal today).
- A line that continues a bullet without indentation (lazy continuation) joins that bullet, as renderers show it.
- Nesting deeper than the existing parser limit fails with the existing input-limit error.
- A list item with no text (`  -`) is not read and gets the warning: renderers disagree on whether it is an empty item, a setext underline or text (decided during implementation, T008).
- A field whose list is followed, after a blank line, by an unindented line: the field ends there, as today.
- Trailing spaces and tabs on each value line are trimmed; untrusted text is stored as written (sanitizing for terminals stays a human-text concern).
- A descriptive field with only an unread block and no line text or list stays `null`, with the warning.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: Under `Description`, `Outcome`, `Scope (in)` and `Scope`, nested list items MUST be read into the field's value.
- **FR-002**: The value MUST be: the field-line text with its wrapped continuation (if any), then one line per list item, joined with a single newline; no leading or trailing newline.
- **FR-003**: Each list item's line MUST be its marker as written, one space, and its text with wrapped continuation lines joined by single spaces.
- **FR-004**: An item nested N levels below the field's first list level MUST start with 2×N spaces.
- **FR-005**: Blank lines between items, or between the field line and the first item, MUST NOT change the value.
- **FR-006**: Any other block nested under such a field or its items (a paragraph after a blank line, a block quote, a fenced or indented code block, a table, an HTML block, an empty list marker) MUST be left out of the value and MUST produce one warning diagnostic at the block's first line. HTML comments MUST NOT produce it.
- **FR-007**: The new diagnostic MUST have a stable code documented in the diagnostics contract, severity `warning`, the roadmap path and line, and a message saying the content under the field was not read.
- **FR-008**: `Depends on`, `Spec dir` and `superseded-by` MUST keep their closed field body unchanged.
- **FR-009**: `Scope (out)`, `Notes`, `Governed by` and `Addresses` MUST behave as today.
- **FR-010**: For every existing fixture root, JSON output, human text and exit code MUST be byte-identical to the previous build.
- **FR-011**: The JSON schema version MUST stay 1.0, with no new or renamed fields; `pkg/status` MUST return the same values as the CLI.
- **FR-012**: The roadmap grammar, the diagnostics contract, the limits documentation and the implementation record MUST describe the new behavior.
- **FR-013**: Every new expected value in tests MUST be written by hand from the fixture, never generated from `spec` output.

### Key Entities

- **Descriptive value**: the text of `Description`, `Outcome` or `Scope`; one line, or several lines joined by newlines when the field has nested list items.
- **Unread-content diagnostic**: a warning naming the first line of a nested block whose content is not part of the value.

## Success Criteria *(mandatory)*

- **SC-001**: On the minimal roadmap in Issue #95, item 002's `outcome` and `scope` equal the issue's expected strings.
- **SC-002**: On this repository's roadmap, entry 021's description contains all five of its sub-bullets.
- **SC-003**: 100% of existing fixture roots give byte-identical output and the same exit code.
- **SC-004**: On a fixture with one of each unread block kind, each is named by exactly one warning, and no descriptive text in that fixture is missing from both the values and the warnings.

## Assumptions

- Roadmaps are written with the speckit-roadmap template or by hand in the existing dialect; the field label is a top-level bullet under the item heading.
- Readers of the JSON can handle newlines inside a string value; the schema already allows any string.
- Released as v0.6.1, a patch: a defect fix with no new flag, field or schema change. The new warning is additive and does not change the default exit code.
- The issues skill needs no change: it reads these values from the JSON, and they now hold the list.
