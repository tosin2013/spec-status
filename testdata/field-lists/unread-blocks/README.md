# unread-blocks: hand count

`SS_FIELD_CONTENT_UNREAD` (warning) is expected at exactly these lines of `.specify/memory/roadmap.md`:

| Line | Item and field | Block |
|---|---|---|
| 13 | 001 Description | paragraph after a blank line (lines 13–14) |
| 18 | 001 Outcome | second paragraph of a list item |
| 24 | 002 Description | quote (lines 24–25, one block) |
| 27 | 002 Outcome | fence at two columns (lines 27–29) |
| 33 | 002 Scope (in) | fence under a nested item at six columns (lines 33–35) |
| 42 | 003 Description | indented code after a blank line |
| 45 | 003 Outcome | table (lines 45–47) |
| 50 | 003 Scope (in) | HTML `<details>` block (lines 50–52) |
| 59 | 004 Outcome | quote; the field has no other text, so its value is `null` |
| 62 | 004 Scope (in) | a bare `-` marker |

Not reported: the HTML comment at line 57 (004 Description).
