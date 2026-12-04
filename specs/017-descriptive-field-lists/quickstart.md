# Quickstart: validate nested lists in descriptive fields

## Prerequisites

- Go toolchain; build with `CGO_ENABLED=0 go build -o spec ./cmd/spec`.
- A baseline binary built from `main` before the change (`spec-base`).

## 1. Issue #95's minimal roadmap

```sh
./spec status --root testdata/field-lists/issue-95 --json | jq '.items[] | {id, outcome, scope}'
```

Expected (hand-written, SC-001):
- item 001: `outcome` = `"One line."`, `scope` = `"one line."`;
- item 002: `outcome` = `"- Part 1: a bullet.\n- Part 2: another bullet."`, `scope` = `"- first bullet;\n- second bullet."`;
- no `SS_FIELD_CONTENT_UNREAD`.

## 2. Unread blocks

```sh
./spec status --root testdata/field-lists/unread-blocks --json | jq '.diagnostics[] | select(.code=="SS_FIELD_CONTENT_UNREAD") | .source.line'
```

Expected: exactly the first line of each block listed in that fixture's README (SC-004). The exit code is 0 by default and 1 with `--fail-on warning`.

## 3. This repository

```sh
./spec status --json | jq -r '.items[] | select(.id=="021") | .description'
```

Expected: the lead text, then five `- **…:**` lines (SC-002).

## 4. Nothing else changed

For every fixture root (each directory under `testdata/` with a non-symlink `.specify`, and the repository root), compare `--json` and `--color=never` output and exit codes between `spec-base` and `spec`. They must be byte-identical, except for the new `testdata/field-lists/*` roots and the repository root (whose roadmap gains 022 and the 021 Description) (SC-003).

## 5. Full suite

```sh
CGO_ENABLED=0 go test ./...
```
