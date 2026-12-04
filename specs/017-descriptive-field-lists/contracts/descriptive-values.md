# Contract: descriptive values with nested content

This extends `specs/001-spec-status/roadmap-format.md` (grammar) and `specs/001-spec-status/diagnostics.md` (codes). Every example is hand-written; the expected values are part of the contract.

## Read into the value

| Roadmap lines | JSON value |
|---|---|
| `- **Outcome:**`<br>`  - Part 1: a bullet.`<br>`  - Part 2: another bullet.` | `"- Part 1: a bullet.\n- Part 2: another bullet."` |
| `- **Scope (in):**`<br>`  - first bullet;`<br>`  - second bullet.` | `"- first bullet;\n- second bullet."` |
| `- **Description:** Lead.`<br>`  - **A:** one`<br>`    wrapped.`<br>`  - **B:** two.` | `"Lead.\n- **A:** one wrapped.\n- **B:** two."` |
| `- **Outcome:**`<br>`  1. first`<br>`     - nested`<br>`  2. second` | `"1. first\n  - nested\n2. second"` |
| `- **Outcome:**`<br><br>`  * loose a`<br><br>`  * loose b` | `"* loose a\n* loose b"` |

## Not read, with `SS_FIELD_CONTENT_UNREAD` (warning) at the given line

| Nested block (line N is its first line) | Value keeps |
|---|---|
| a paragraph after a blank line, under the field or under an item | everything before it |
| `> quote` | everything else |
| a fenced code block | everything else |
| indented code (after a blank line, four or more columns past the enclosing content) | everything else |
| a table (header and delimiter rows) | everything else |
| an HTML block | everything else |
| an empty list marker (`  -`) | everything else |
| a thematic break or setext underline inside a nested item | everything else |
| visible text after a comment's `-->` | everything else |

An ordered marker other than `1`, or an empty marker, directly after text at or inside that text's column is wrapped text, not a list item, as in CommonMark (`- **Outcome:** We ship in` / `  2026. Then more.` gives `"We ship in 2026. Then more."`).

An HTML comment (`<!-- … -->`) is not reported and is not read.

## Unchanged

- **Metric fields:** a list or block under `Depends on`, `Spec dir` or `superseded-by` is fatal, as today.
- **Other descriptive fields:** `Scope (out)`, `Notes`, `Governed by` and `Addresses` are not values, and nothing new is reported for them.
- **Item-like lines and metric labels:** nested inside a descriptive field, they are fatal exactly as today.
- **Field-line text and wrapped prose:** read exactly as today.
