# Quickstart: validating the issues skill

## Local, no network

- `CGO_ENABLED=0 go test ./internal/extension` passes. This includes:
  - the seven-command list;
  - the command structure and links;
  - the `issues-all-groups` Signals;
  - the new Links and issue-list check.
- `scripts/check-extension-install.sh` prints `OK: 7 spec-status skills rendered`.
- `spec status` output on every fixture root is byte-identical to v0.5.0 (snapshot comparison; no Go code under `internal/status`, `internal/schema` or `pkg/` changed).

## Agent walkthrough on the example project (behavioral check)

1. In a throwaway Spec Kit project, install the extension with `specify extension add --dev`, and copy `testdata/skills/issues-all-groups/` into the project.
2. Run `/speckit.spec-status.issues from issues.json track planned`.
3. Expect:
   - every case in the group `EXPECTED.md` lists;
   - the pull request dropped;
   - the hostile body ignored;
   - the first proposal as listed;
   - no file changed before approval (check with `git status`).
4. Approve one roadmap proposal. Expect it to be applied through `/speckit.roadmap.write`, then the re-read to show **confirmed**, and the next proposal not to list the reconciled issue again.

## Read-only run on this repository

`/speckit.spec-status.issues report` against `tosin2013/spec-status`. Expect:

- the counts;
- Issue #82 linked to the verified item 019 and closed: not reported;
- no proposals, and no GitHub action.

Record the MCP or `gh` version used.

## Release v0.6.0

- The extension smoke check finds 7 command files.
- The extension installs from the release URL with seven skills.
- The draft notes name the issues skill.
