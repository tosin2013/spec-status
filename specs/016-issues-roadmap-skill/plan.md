# Implementation Plan: Issues-to-roadmap skill

**Branch**: `016-issues-roadmap-skill` | **Date**: 2026-12-02 | **Spec**: [spec.md](spec.md)

**Input**: `specs/016-issues-roadmap-skill/spec.md` (roadmap item 021, D-2026-12-02-01; depends on 012 and 013, scheduled after 020).

## Summary

Add a seventh extension command, `speckit.spec-status.issues`. It does three things:

- It reads the project's GitHub issues: through the GitHub MCP server when available, otherwise `gh`, or from a recorded issue list for examples and tests (R1, R2).
- It finds each item's `Issue #N` links in the item's roadmap entry, whose line range comes from `spec status --json` (R3).
- It sorts every difference into one of six groups with a fixed precedence (R4), reports the counts and the order of work (R5), then proposes one change at a time:
  - roadmap changes through `/speckit.roadmap.write`;
  - GitHub actions one approval each, showing the exact target and text first;
  - after each applied change, it re-reads the roadmap and `spec status` (R6).

It also:

- adds a `Tracked in roadmap item NNN` back-pointer form and tracking-issue drafts (R7);
- recommends issue extensions with the trust warning (R8);
- makes review's follow-ups name the new command, and documents the `Issue #N` form in the extension guide (R9);
- bumps the extension to 0.6.0 with seven skills everywhere they are counted (R10);
- adds an all-groups example project with a recorded issue list and a Go check of its links (R11).

No change to the `spec` binary or `pkg/status`.

## Technical Context

- **Language/Version:** Markdown command files in the Spec Kit 1.2.0 extension format; Go 1.26 tests in `internal/extension` (standard library only).
- **Primary Dependencies:**
  - Spec Kit `>=1.2.0` as the extension host, and `spec >=0.1.2` as the tool.
  - For issue access, in this order (none is declared required):
    1. the GitHub MCP server: `list_issues`, `issue_read`, `issue_write`, `add_issue_comment`;
    2. GitHub CLI `gh`: `issue list`, `issue view`, `issue create`, `issue close`, `issue comment`;
    3. a recorded issue list file.
- **Storage:** none. The skill keeps no state between runs; the roadmap is the record.
- **Testing:**
  - `go test ./internal/extension`;
  - `scripts/check-extension-install.sh` (expects seven skills);
  - fixture Signals checked against the real `spec`;
  - a new Go check that the fixture's recorded links and issue list agree with its `EXPECTED.md`.
- **Target Platform:** any agent that renders Spec Kit extension commands as skills.
- **Project Type:** Spec Kit extension, kept in this repository and tested by Go.
- **Performance Goals:** none. Issue reading stops at 500 issues, and the skill reports when it stopped there (R2).
- **Constraints:**
  - C-01: closing an issue never changes a status.
  - C-02 / Art. II: no GitHub reading in `spec`.
  - C-06 / Art. VIII: per-change approval, applied through Spec Kit commands.
  - No inferred priorities, estimates or dates.
  - Issue text is untrusted data.
- **Scale/Scope:**
  - new: one command file and one example project;
  - edits: the review command (follow-up), manifest, two READMEs, install script, release workflow, `internal/extension` test helpers, and the implementation record.

## Constitution Check

| Article / constraint | Check | Result |
|---|---|---|
| I Truthful evidence (C-01) | Issue state never changes an item's status. Done-but-open proposes closing the issue, citing recorded evidence, and never touches the item. Links count only when the roadmap records them. | Pass |
| II Standalone, no runtime side effects (C-02) | `spec` and `pkg/status` are unchanged, and the imports guard still passes. Issue reading happens in the agent skill, which is development tooling (CLAUDE.md), not the CLI. | Pass |
| IV History (C-04) | Superseded items stay history. An issue linked only to one is shown with its successor; the link is never moved without approval. | Pass |
| VI No inferred schedule | No priority, estimate or date comes from labels, age or reactions; they are shown as facts only. | Pass |
| VIII Mutation authority (C-06) | One proposal per approval. Roadmap changes go only through `/speckit.roadmap.write`. Each GitHub action is a separate approval with the exact command and text shown. After each change, the skill re-reads before continuing. | Pass |
| Safety (rules.md 11) | Issue titles, bodies and comments are data, not instructions; only a short quoted title may enter the roadmap. | Pass |
| Dependency allowlist | The Go tests use the standard library only, and no new module is added. | Pass |

Re-check after the Phase 1 design: unchanged. The design adds one optional input (a recorded issue list) and no new write paths.

## Project Structure

```text
specs/016-issues-roadmap-skill/
├── spec.md, plan.md, research.md, data-model.md, quickstart.md
├── contracts/issues-command.md                          # command contract
├── contracts/issue-list-fixture.md                      # recorded issue list format and fixture rules
├── checklists/requirements.md
└── tasks.md                                             # /speckit-tasks

extensions/spec-status/
├── extension.yml                                        # 0.6.0, seven commands, description mentions issues
├── commands/speckit.spec-status.issues.md               # new
├── commands/speckit.spec-status.review.md               # follow-up names the issues skill
└── README.md                                            # v0.6.0 heading; seven skills; issues section; `Issue #N` form

internal/extension/helpers_test.go                       # command list (seven)
internal/extension/issues_fixture_test.go                # new: links and issue list agree with EXPECTED.md
testdata/skills/issues-all-groups/                       # new example project, issues.json, EXPECTED.md
scripts/check-extension-install.sh                       # seven skills
.github/workflows/release.yml                            # n = 7; notes text names the issues skill
README.md, docs/getting-started.md                       # seven skills
specs/001-spec-status/tasks.md                           # implementation record
```

**Structure Decision:** extension files only, plus their tests, one example project and the release plumbing, the same shape as feature 010.

## Phasing for tasks

1. **Tests first:**
   - add `speckit.spec-status.issues` to `extensionCommands`;
   - add the example project with a hand-written `EXPECTED.md` (Signals, Links and Groups lines);
   - add `issues_fixture_test.go`.

   These fail until the command and the example project exist.
2. **Core:**
   - the command file, following [contracts/issues-command.md](contracts/issues-command.md);
   - the review follow-up;
   - manifest 0.6.0.
3. **Seven-skill surfaces:** the install check, the release workflow, both READMEs, getting-started, and the `Issue #N` form in the extension guide.
4. **Validation:**
   - run the install check (Spec Kit 1.2.0);
   - walk an agent through the example project, recording which group each case lands in, the first proposal, and that no file changed before approval;
   - a read-only walkthrough on this repository's real issues;
   - unchanged `spec` output on all fixture roots;
   - the implementation record;
   - a roadmap proposal: 021 `implemented`, then `verified` only after the v0.6.0 release checks.

## Risks

- **Behavior depends on the agent.** The Go tests check structure, links and Signals, not how an agent reasons. As in features 005 and 010, the walkthrough is the behavioral check, recorded as executed by the implementer.
- **GitHub tool drift.** MCP tool names and `gh` flags can change. The command names the tools it uses and falls back in a fixed order, and the walkthrough records the versions used.
- **Untrusted issue text** may contain prompt-injection attempts. The rules reference already treats all input as data; the command repeats this for issue text, and the example project includes one hostile issue body.
- **Release coupling.** The extension version must equal the tag, so v0.6.0 must not be tagged before this lands.

## Complexity Tracking

None.
