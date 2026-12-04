# Research: Nested lists in descriptive fields

## R1 — Where the value is lost today

- **Finding:** in `parseRoadmap`, a field line sets `pending`. A following line with indentation > 0 that is not a list marker and does not start a block is joined to `pending.value` with a space. Any other line calls `apply()`, which stores the value and ends collection. A nested list marker ends it at once, and the list lines then fall through to the closed-body rule `width > 0 → continue`, which accepts and ignores them.
- **Consequence:** `- **Outcome:**` followed by `  - a` stores `""`, and `strPtr("")` gives JSON `null`. `- **Description:** text` followed by a list stores `text`. Neither case reports a diagnostic.
- **Fixtures:** a scan of every `testdata/**/*.md` found no descriptive field followed by a nested list or by any other nested block. The only affected input in the repository is `.specify/memory/roadmap.md` (entry 021's Description). So FR-010 (existing fixture output byte-identical) is reachable.

## R2 — Body state beside the existing checks, not instead of them

- **Decision:** descriptive fields stop using `pending`. A new `desc` state holds the value lines, a stack of open list items' content columns, the index of the line that paragraph text joins (or "unread"), a `blank` flag, and the warning lines. The state only changes the value. Every line still continues into the existing loop body, which keeps all its fatal checks: item-like lines, metric labels, indented headings, HTML blocks with fields inside, table item rows, the nesting limit, and the line-level label rule.
- **Rationale:** the closed item body and the many review rules (T026, reviews 2–12) are guarded by existing tests. If the new code consumed lines itself (`continue`), it would have to repeat those checks, and could miss one.
- **Alternatives rejected:** a second pass over each item's lines after parsing. It would duplicate the fence, comment and HTML tracking, which only the main loop knows.

## R3 — Line classification inside the body

The body opens at the field line and closes when one of these comes first: a non-blank visible line at column 0, the item being flushed (heading, thematic break, new item), or end of file. For each visible line, with `w` its indentation:

1. **Blank:** `blank = true`.
2. **The line after a closed fence or comment** (`prevBlockEnd`): treated as if a blank line came first.
3. **`<!--` start:** no value change, no warning (comments are not visible), and `blank = true` for the next line. Comments at three or fewer columns are tracked by the existing code. Deeper ones are skipped by the body state up to the line holding `-->`.
4. **List item**: a list marker, no `>` prefix, and `w ≥ 2`, the content column of `- `.
   - Pop the stack while `w` is less than the top item's content column; the stack depth is then the item's level.
   - If `w - c ≥ 4`, where `c` is the enclosing content column, the line is not an item. After a blank line it is indented code (rule 6). Otherwise it is paragraph text (rule 7).
   - Otherwise add the value line `"  "×level + marker + " " + text`, push its content column, make it the join target, and set `blank = false`.
5. **List marker at `w = 1`:** a sibling of the field bullet, not inside it. The body closes, as today.
6. **Other block start, relative to `c` (≤ 3 columns past it):**
   - a fence opener (`` ``` `` or `~~~`, three or more);
   - a `>` quote;
   - an HTML block start (types 1–7, as `htmlBlockStart`, `rawHTMLBlock` and `otherHTMLBlock` decide);
   - a table header (a `|` line followed by a delimiter row);
   - after a blank line, a paragraph, or anything indented four or more past `c` (indented code).

   Record one warning at this line and set the join target to "unread". Fences deeper than the existing three-column opener are skipped up to their closer by the body state. Shallower ones are tracked by the existing code.
7. **Paragraph text without a preceding blank:** join to the target with one space. This covers lazy continuation. When the target is "unread", the text is dropped, because it belongs to the block that was already warned about.

- **Value:** the field-line text (with its continuation), then the list lines, joined with `\n`, with empty leading parts dropped. Each part is trimmed. An empty result stays `""`, which is still `null` in JSON.
- **Why two spaces per level:** this matches the issue's expected form and the roadmap's own style. The marker is kept as written (`-`, `*`, `+`, `1.`, `2)`), so ordered lists stay ordered.

## R4 — The new diagnostic

- **Code:** `SS_FIELD_CONTENT_UNREAD`.
- **Severity:** `warning`.
- **Source:** roadmap path and the block's first line.
- **Message:** "Content nested under a Description, Outcome, or Scope field is not read into its value."
- **Emission:** in `analyze.go`, beside `SS_FIELD_PLACEHOLDER`, from `rawItem.Unread []int`. Ordering stays with `diagLess`.
- **Exit code:** under the default `--fail-on error`, a warning does not change the exit code. Under `--fail-on warning` it counts, like every other warning.
- **Alternatives rejected:**
  - `info` severity: the decision says "warning", and lost text matters to consumers.
  - Reusing `SS_ITEM_MALFORMED`: that code is fatal.

## R5 — Release and version

- **Version:** patch release v0.6.1. The extension version must equal the tag (`verify` job), so `extensions/spec-status/extension.yml` and its README heading move to 0.6.1.
- **Unchanged:** no skill text changes, and the schema stays 1.0.
- **Release notes:** "Fixed: nested lists under Description, Outcome and Scope (in) are read (Issue #95); new warning `SS_FIELD_CONTENT_UNREAD`."
