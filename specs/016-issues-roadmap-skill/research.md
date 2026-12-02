# Research: Issues-to-roadmap skill

## R1 Where issues come from

- **Decision:** use the first source that works, in this order:
  1. **Recorded list:** when `$ARGUMENTS` names one (`from <path>`), use it and never contact GitHub. Used for examples, tests and demonstrations.
  2. **GitHub MCP server:** if its tools are available, use `list_issues` with `state: OPEN`, following the `after` cursor; `issue_read` (`method: get`) for each closed issue an item names.
  3. **GitHub CLI:** `gh issue list --state open --limit 500 --json number,title,state,labels,createdAt,updatedAt,url,body`, plus `gh issue view N --json number,title,state,stateReason,closedAt,url` for each closed issue an item names.

  If none works, say which sources were tried, and do only the roadmap-only part (items with no issue; see FR edge case "no issue access").
- **Rationale:** D-2026-12-02-01 (2) names the MCP server first and `gh` second. A recorded list lets tests and examples run with no network (FR-012) and gives a way to run without credentials.
- **Alternatives considered:**
  - Reading issues in `spec`: rejected (Art. II, C-02).
  - `search_issues` or GraphQL directly: extra syntax with no gain.
  - Reading all closed issues: rejected, because closed issues no item names are irrelevant (spec Assumptions).

## R2 Repository and completeness

- **Decision:**
  - **Repository:** taken from `gh repo view --json nameWithOwner` or the `origin` remote URL. With no GitHub remote, or several candidates, the skill asks; it never guesses.
  - **Pull requests are excluded.** Both sources already return issues only; a recorded list entry with `isPullRequest: true` or a `/pull/` URL is dropped and counted.
  - **Completeness:** the skill stops after 500 open issues. If it read 500, it says the list may be incomplete and which issues it read (by number range), never presenting it as complete.
- **Rationale:** spec edge cases ("several remotes", "many issues", "pull requests"); honesty about partial data (Art. I).
- **Alternatives considered:** no limit (unbounded tokens); a smaller limit such as 100 (too small for active projects).

## R3 Finding links in the roadmap

- **Decision:**
  - **Where an item's entry is:** `spec status --json` gives each item's `source.path` and `source.line`. The entry runs from that line to the line before the next item heading in document order, or to the next `##` or `###` heading, whichever comes first. Reading the roadmap file is allowed: the output names it (rules.md item 1).
  - **What counts as a link:** the literal `Issue #N` (capital I, `#`, digits, word boundary) anywhere in the entry except its Scope (out) field. Several links per item and several items per issue are allowed.
  - **Out-of-scope records:** an `Issue #N` inside the entry's Scope (out) field (through its indented continuation lines) records that the issue is deliberately not the item's work. It is not a link. Added after the post-implementation debrief (F1, `roadmap-reviews/debrief-20261202-211943.md`): counting it as a link brought a ruled-out issue back on every run, for example as "cites a closed issue" once it was closed as not planned.
  - **What is reported but not followed:**
    - `owner/repo#N`, and `Issue #N` lines that name another repository: reported as unresolved links;
    - `issue #N` or `issues #N` in any other case (for example lowercase): reported as possible links the owner may want to rewrite in the `Issue #N` form.
    - A bare `#N` is ignored. Changed during implementation (T028): this repository's roadmap uses bare `#N` only for pull requests (`spec PR #84`, `PRs #54 and #55`), so treating it as a possible link flooded the report with pull request numbers.
- **Rationale:** D-2026-12-02-01 (1a) makes the roadmap authoritative and fixes the form. One strict form keeps links unambiguous and greppable. The roadmap already uses it (item 019: "Issue #82.").
- **Alternatives considered:**
  - a new `Issues:` field: rejected, because it changes the roadmap grammar and the `spec` parser (FR-013);
  - matching by title: rejected by the decision.

## R4 Groups and precedence

- **Decision:** the spec's six groups, with "cites a closed issue" widened to include missing and unresolved references.

  **Issue side.** Each open issue is placed by the first rule that matches:

  | # | Group | Rule |
  |---|---|---|
  | 0 | recorded out of scope | no item links it, and some item's Scope (out) records it: counted, not listed |
  | 1 | outside the roadmap | no item links it or records it out of scope |
  | 2 | done but open | every item naming it is recorded `verified` |
  | 3 | open on a parked or historical item | every item naming it is `deferred`, `abandoned` or superseded (the successor is shown for superseded items) |
  | 4 | waiting on a blocker | some active item naming it has a dependency whose state is not `satisfied` |
  | - | linked | otherwise: counted, not listed |

  **Item side.** Each active, non-superseded item is placed by the first rule that matches:

  | # | Group | Rule |
  |---|---|---|
  | 5 | cites a closed or missing issue | the item is not recorded `verified`, and some issue it links (not an out-of-scope record) is closed, does not exist, or is unresolved (R3) |
  | 6 | no issue | the item names no issue, and its status is one the user chose for tracking issues (none by default) |

  A verified item citing a closed issue is normal and is not reported.

  **Suggestions** (never links, R7):
  - for issues in group 1: an item named by a back-pointer, or an item whose title shares most significant words with the issue title;
  - for any item: a possible link (R3).
- **Rationale:** each open issue lands in exactly one place (FR-003); the rules use only the record and `spec status` facts.
- **Alternatives considered:**
  - Letting an issue appear in several groups: rejected, because the counts would double up.
  - Scoring matches: rejected (no inferred priorities).

## R5 Report and order of work

- **Decision:**
  - **The report shows:**
    - counts: issues read (open, plus closed ones named by items), pull requests dropped, linked, and per group;
    - each group's entries: issue number and title (a short quote, sanitized), item ID with `path:line` of its heading, the fact that places it there, and any suggestion.
  - **Order of work:** groups 1, 2, 5, 3, 4, then 6. Within a group, issues in ascending number order and items in roadmap order.
  - **When the user asked only for the report**, the skill stops after it.
- **Rationale:** outside-the-roadmap issues are the largest source of drift (spec Assumptions). Done-but-open issues are quick to close and reduce noise. Group 5 fixes the record. Groups 3 and 4 need decisions. The optional group 6 comes last.
- **Alternatives considered:** item order across all groups (mixes kinds of decision).

## R6 Proposals and how they are applied

- **Decision:**
  - **One proposal at a time.** Each shows: the entry, its evidence, the exact change, and how it is applied. Then the skill waits for a yes to that proposal.
  - **Roadmap changes** always go through `/speckit.roadmap.write`:
    - add an item at `planned`, with notes naming `Issue #N`;
    - add `Issue #N` to an existing item's notes;
    - record the issue under an item's Scope (out);
    - change a status (revive or retire), or add a dependency;
    - rewrite a possible link in the `Issue #N` form.

    If the roadmap extension is missing, the skill shows the exact manual edit instead (rules.md).
  - **GitHub actions** are each their own proposal: close, comment on, open, label or edit an issue. The skill shows the exact MCP call or `gh` command and the full text, and runs it only after a yes. A resolution that needs both a roadmap change and a GitHub action is two proposals, roadmap first (for example: record under Scope (out), then close with a comment).
  - **After any applied change**, the skill re-reads the roadmap (and runs `spec status --json` after a roadmap change, or re-reads that issue after a GitHub action), reports **confirmed** or **not confirmed**, and only then proposes the next change.
  - **"No" or "skip"** moves on, and nothing is recorded. **"Stop"**, or no answer, ends the run with a summary.
- **Rationale:** FR-004, FR-005, C-06, and the approval protocol in rules.md.
- **Alternatives considered:**
  - Batching several links into one roadmap write: rejected (one approval per change).
  - Closing issues automatically when their item is verified: rejected (outward-facing action).

## R7 Back-pointers and tracking issues

- **Decision:**
  - **Back-pointer form:** the line `Tracked in roadmap item NNN`, in an issue body or comment.
    - A back-pointer is shown as a suggestion for issues in group 1 and is never counted as a link.
    - Writing one (a comment on an issue the roadmap already links) is an optional proposal, offered only after the roadmap link is applied.
  - **Tracking-issue drafts:**
    - title: `<item title>`;
    - body: the item's description, outcome and scope (in) quoted from the entry, then `Tracked in roadmap item NNN`;
    - no labels, assignees, milestones, priorities, estimates or dates.

    Opening the issue is one proposal. Recording `Issue #N` in the item's notes is the next, separate proposal.
  - **Statuses for tracking issues:** chosen by the user (`$ARGUMENTS`: `track planned,in-progress`), none by default; only known statuses of active items are accepted.
- **Rationale:** D-2026-12-02-01 (1a) and roadmap 021 Scope (in).
- **Alternatives considered:**
  - Labels as the link: rejected, because the roadmap is authoritative.
  - Auto-opening issues for every item: rejected (outward-facing, per-change approval).

## R8 Extension recommendations

- **Decision:** only when the user asks.
  - Name the first-party `github` and `bug` extensions as first-party. Do not suggest `taskstoissues` as part of this workflow (D-2026-12-02-01 (4)).
  - Run `specify extension search issue` (and `github`) against the user's configured catalogs. Show community results with the catalog's warning that community extensions are not code-reviewed by Spec Kit maintainers, and suggest reviewing the source before installing.
  - Install nothing without approval, and then only with `specify extension add`.
  - If a recommended extension is already installed (`.specify/extensions/.registry`), say so instead.
- **Rationale:** D-2026-12-02-01 (3).
- **Alternatives considered:** a fixed partner row in `roles.md`. Rejected: catalog contents change, and roles partners are per-role reading aids, not issue tooling.

## R9 Discoverability and documentation

- **Decision:**
  - Review's follow-ups name `/speckit.spec-status.issues` (the test `TestEveryCommandIsReachableFromReview` requires it). Roles are unchanged: no role leads with issues, because the review sections come from `spec status` only, and issues are not in that output.
  - The extension guide gains an "Issues" section: the `Issue #N` form, the back-pointer form, the groups, and the approval rules.
- **Rationale:** FR-001, FR-010. Keeps role views to `spec` facts (D-2026-11-12-05).
- **Alternatives considered:** a new `issues` review section. Rejected: it would require review to read GitHub.

## R10 Version and seven-skill surfaces

- **Decision:**
  - The extension goes to 0.6.0, tagged as `spec` v0.6.0. The release workflow requires the extension version to equal the tag; the binary output is unchanged. The tool requirement stays `spec >=0.1.2`.
  - Seven skills are counted in: the manifest, the install check, the release extension check (`n = 7`) and its notes text, the extension README (heading, "seven skills", repository-tests sentence), the root README, and `docs/getting-started.md`.
  - The manifest description adds "reconcile GitHub issues with the roadmap".
  - The test named `TestManifestDeclaresExactlyTheFiveCommands` keeps its name (history); its comment notes that the list now has seven commands.
- **Rationale:** FR-011 and spec Assumptions.
- **Alternatives considered:** 0.5.1. Rejected: a new command is a minor change.

## R11 Example project and its test

- **Decision:**
  - **Example project:** `testdata/skills/issues-all-groups/`:
    - a roadmap with items covering every group (R4);
    - `specs/` where statuses need them;
    - `issues.json`, a recorded list in the `gh issue list --json` shape plus `isPullRequest`, with one pull request entry, one closed issue named by an item, and one issue whose body carries a hostile instruction;
    - `EXPECTED.md`.
  - **`EXPECTED.md`** keeps the standard Signals line (checked by the existing test), plus:
    - `- Links:` — the `Issue #N` references found per item;
    - `- Groups:` — the hand-counted placement of every case;
    - `- Expected order of work:`, `- Expected proposal:` and `- Must not:` lines.
  - **New test `issues_fixture_test.go`:**
    - extracts `Issue #N` per item using the item line ranges from `status.Evaluate`, and compares them with the Links line;
    - checks that `issues.json` parses and that every issue number in the Groups line exists in it;
    - checks that the command file documents the `from <path>` input.

    It does not re-derive the groups (that is the agent's job). The Groups line stays hand-counted, like every `expected.json`.
- **Rationale:** FR-012 (no network) and the project rule that expectations are hand counts, never generated.
- **Alternatives considered:** a Go implementation of the grouping. Rejected: it would duplicate the skill's logic in test code and invite generating expectations from it.
