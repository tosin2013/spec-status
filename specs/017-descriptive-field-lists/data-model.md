# Data model: Nested lists in descriptive fields

## Descriptive value (`items[].description`, `.outcome`, `.scope` in JSON; `Item.Description` etc. in `pkg/status`)

- **Type:** a string or `null`; unchanged.
- **Form:** one or more lines joined by `\n`:
  1. the field-line text, with wrapped continuation lines joined by single spaces (omitted if empty);
  2. one line per nested list item, in document order: `"  "` × level, then the marker as written, a space, and the item text with its wrapped continuation joined by single spaces.
- **Validation:**
  - Lines are trimmed at both ends before the indentation prefix is added.
  - The value has no leading or trailing newline.
  - An empty value is `null`.

## Raw item addition (internal)

- **`Unread []int`:** roadmap lines where a nested block under one of the item's descriptive fields starts and is not read. Emitted as `SS_FIELD_CONTENT_UNREAD`, one diagnostic per line.

## Diagnostic `SS_FIELD_CONTENT_UNREAD`

| Field | Value |
|---|---|
| severity | `warning` |
| source.path | the roadmap path |
| source.line | the block's first line |
| item | the item's ID |
| message | `Content nested under a Description, Outcome, or Scope field is not read into its value.` |
