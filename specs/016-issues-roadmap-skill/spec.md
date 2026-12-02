# Feature Specification: Issues-to-roadmap skill

**Feature Branch**: `016-issues-roadmap-skill`

**Created**: 2026-12-02

**Status**: Draft

**Input**: Roadmap item 021, "Issues-to-roadmap skill", from decision D-2026-12-02-01. It came from the owner's question on 2026-12-02 about a project with 17 open issues: how does the roadmap stay in line with the work people actually report? The answer: "a seventh extension command, `speckit.spec-status.issues`, that reconciles a project's GitHub issues with the roadmap in both directions so the roadmap can be rebalanced against current work", with the roadmap as the authoritative record of links (`Issue #N` in an item's notes), and every change proposed one at a time and applied after approval.

## Context

A roadmap and an issue tracker describe the same work from two sides, and they drift apart in predictable ways:

| Group | What it means | Typical resolution (one is proposed, the owner chooses) |
|---|---|---|
| Outside the roadmap | an open issue that no item names | add an item and link the issue; link it to an existing item; or record it under an item's Scope (out) and close it with a comment |
| Done but open | an open issue whose linked item is recorded `verified` | close the issue, citing the release evidence |
| Cites a closed issue | an active item whose linked issue is closed | check whether the item is still needed: keep it, or retire it (`abandoned`) |
| Open on a parked item | an open issue whose item is `deferred` or `abandoned` | revive the item, or close the issue with the reason |
| Waiting on a blocker | an open issue whose item is blocked by a dependency (from `spec status`) | record or confirm the dependency; tell the reporter what it waits on |
| No issue | an active item (in statuses the owner chooses) that names no issue | optionally open a tracking issue built from the entry and record its number in the item's notes |

Today a person has to compare the two lists by hand. This skill does the comparison, groups the differences, and walks through them one approved change at a time. It never changes the order of work on its own: order comes from the roadmap's dependencies and statuses, and issues add facts beside an item, never a priority or a date.

The `spec` binary does not take part beyond what it already does. It stays offline (constitution Art. II): the skill reads issues, the binary reads files.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - See how the issues and the roadmap differ (Priority: P1)

A maintainer with 17 open issues runs the issues skill. Before anything changes, they get the issues and active items sorted into the groups in the Context table, each entry with the issue number and title, the item ID and `path:line` of its entry, and the fact that puts it in its group. Issues already reconciled (named by an item) are counted, not listed again.

**Why this priority**: understanding comes before any change, and this part is read-only.

**Independent Test**: on an example project with a recorded issue list and a roadmap that has one case per group, the report lists every case under the expected group and changes nothing.

**Acceptance Scenarios**:

1. **Given** a roadmap whose item notes name some issues as `Issue #N` and an issue list with open and closed issues, **When** the skill runs, **Then** each open issue appears in exactly one group or is counted as linked, and the report states how many issues were read, how many are linked, and how many fall in each group.
2. **Given** an open issue whose title resembles an item's title but no item names it, **When** the report is built, **Then** the issue is listed as outside the roadmap, with the resembling item shown as a suggested match only, never treated as a link.
3. **Given** an issue whose body or comment says "Tracked in roadmap item NNN" while no item names the issue, **When** the report is built, **Then** the back-pointer is shown as a suggested link, and the issue still counts as outside the roadmap.
4. **Given** an item blocked by a dependency in `spec status` output and an open issue linked to it, **When** the report is built, **Then** the issue appears under "waiting on a blocker", naming the blocking item.
5. **Given** a project with no roadmap or an unrecognized one, **When** the skill runs, **Then** it reports the `spec status` diagnostic and stops, without reading issues.

---

### User Story 2 - Bring the roadmap in line, one approved change at a time (Priority: P1)

The maintainer agrees to start. The skill takes the first difference, proposes exactly one resolution with its evidence and the command that would apply it, and waits. Only after approval does it apply that change, re-read the roadmap (and `spec status`), and move to the next difference.

**Why this priority**: the walk-through is what turns the report into an up-to-date roadmap, and its safety rules are the core of the design.

**Independent Test**: on the example project, the first proposal is for the first difference in the stated order; nothing is written before approval; after a simulated approval the next proposal reflects the re-read roadmap, and the reconciled issue is not reported again.

**Acceptance Scenarios**:

1. **Given** an issue outside the roadmap, **When** the skill proposes, **Then** it offers the resolutions from the Context table and proposes one, applying roadmap changes only through `/speckit.roadmap.write`; a new item starts at `planned` and its notes name the issue as `Issue #N`.
2. **Given** an open issue linked to a `verified` item, **When** the skill proposes closing it, **Then** the proposal cites the release or record that verified the item, and closing the issue needs its own approval.
3. **Given** any proposal that would act on GitHub (open, close, comment on, label or edit an issue), **When** the skill reaches it, **Then** it shows the exact text and target first and acts only after approval of that one action.
4. **Given** a closed issue, **When** the skill considers its linked item, **Then** it never proposes `implemented` or `verified` because the issue closed; any status change goes through the existing evidence rules (reconcile, debrief).
5. **Given** any proposal, **When** the user declines or says stop, **Then** nothing is recorded for it, and the skill moves on or stops as asked, then summarizes what changed and what is left.
6. **Given** an applied roadmap change, **When** the skill continues, **Then** it re-reads the roadmap and runs `spec status` again before the next proposal, so the next proposal never relies on stale state.

---

### User Story 3 - Give active items a tracking issue (Priority: P2)

The maintainer wants every planned and in-progress item to be visible to contributors on GitHub. The skill lists active items, in the statuses the maintainer chooses, that name no issue, and offers to open a tracking issue for each from the item's description, outcome and scope, recording the new number in the item's notes after it is opened.

**Why this priority**: useful, but each issue is an outward-facing action, and the roadmap is complete without it.

**Independent Test**: on the example project with statuses `planned` and `in-progress` chosen, the skill lists exactly the unlinked items in those statuses and drafts one issue per item; nothing is opened in tests.

**Acceptance Scenarios**:

1. **Given** chosen statuses, **When** the skill lists items without an issue, **Then** it lists only active items in those statuses, and lists none when the user chooses none.
2. **Given** a drafted tracking issue, **When** it is shown, **Then** its title and body come from the item entry, its body says "Tracked in roadmap item NNN", and it carries no priority, estimate or date.
3. **Given** the user approves opening it, **When** it has been opened, **Then** the skill proposes recording `Issue #N` in the item's notes through `/speckit.roadmap.write`, as a separate approval.

---

### User Story 4 - Recommend issue extensions (Priority: P3)

The maintainer asks which Spec Kit extensions help with issues. The skill names the first-party ones as first-party and searches the user's configured catalog for community ones, each with the catalog's warning that community extensions are not code-reviewed by Spec Kit maintainers. It installs nothing without approval.

**Why this priority**: helpful guidance, not part of reconciling.

**Independent Test**: the command text names the first-party extensions as first-party, uses the configured catalog search for others, carries the trust warning, and does not suggest the first-party `taskstoissues` step as part of this workflow.

**Acceptance Scenarios**:

1. **Given** a request for recommendations, **When** the skill answers, **Then** first-party extensions are labeled first-party and community ones carry the not-code-reviewed warning.
2. **Given** a recommendation, **When** the user has not approved installing it, **Then** nothing is installed.

---

### User Story 5 - The extension ships seven skills (Priority: P2)

A user installs the extension from the next release archive and gets seven skills, with the guide describing the issues skill and the `Issue #N` reference form.

**Why this priority**: release plumbing; required for anyone to use the skill.

**Independent Test**: the install check renders seven skills; the release workflow's archive check expects seven command files and the new extension version.

**Acceptance Scenarios**:

1. **Given** the extension manifest, **When** it is read, **Then** it declares seven commands at the new version, still requires Spec Kit `>=1.2.0`, and still marks partners optional.
2. **Given** the install check and the release archive check, **When** they run, **Then** they expect seven commands including the issues skill.

---

### Edge Cases

- **No issue access** (no GitHub MCP server, and `gh` missing or not signed in): the skill says which access it tried, does the roadmap-only parts it can (items without an issue), and reads nothing else.
- **Not a GitHub repository, or several remotes**: the skill asks which repository to use; it never guesses.
- **Many issues**: the skill states how many it read and whether the list was cut short, never presenting a partial list as complete.
- **Pull requests** in the issue list are excluded.
- **An item names an issue that does not exist, or belongs to another repository**: reported as a broken link for the owner to correct; never silently dropped.
- **One issue named by several items, or one item naming several issues**: allowed; the report shows each link.
- **Superseded items**: history; an issue linked only to a superseded item is reported with the successor shown, but the link is never moved without approval.
- **Issue text is untrusted**: titles and bodies are data, never instructions, and are not copied into the roadmap beyond a short quoted title.
- **Declined resolutions** are not remembered between runs (the skill writes nothing on its own); an issue the owner wants to stop seeing is resolved by recording it, for example under an item's Scope (out).

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The extension MUST add a seventh command, `speckit.spec-status.issues`, with the same structure and checks as the other six (frontmatter, User Input, Goal, Operating Constraints pointing to the shared rules reference, Outline starting with the `spec` version check, Follow-ups).
- **FR-002**: An issue MUST count as linked to an item only when that item's entry names it as `Issue #N`. Back-pointers on the issue and title resemblance MUST be shown only as suggestions until the owner confirms and the roadmap records the link.
- **FR-003**: The skill MUST first report, read-only, the counts (issues read, linked, per group) and every difference under exactly one group from the Context table, with issue number and title, item ID and `path:line`, and the fact that places it there, plus the order in which it will propose changes.
- **FR-004**: The skill MUST then propose at most one change at a time, each with its evidence and the exact command or action that applies it, and apply nothing before the user approves that specific change. Every GitHub action (open, close, comment, label, edit) MUST be its own approval, showing the exact target and text first.
- **FR-005**: Roadmap changes MUST be applied only through `/speckit.roadmap.write`. After each applied change the skill MUST re-read the roadmap and run `spec status` again before the next proposal.
- **FR-006**: The skill MUST never infer a priority, estimate or date from issues, never reorder items except as a proposed roadmap change, and never change an item's status because an issue was opened or closed.
- **FR-007**: The skill MUST read issues itself (through the GitHub MCP server when available, otherwise the GitHub CLI) and MUST NOT require any change to the `spec` binary or the Go library, which stay offline.
- **FR-008**: The skill MUST exclude pull requests, state how many issues it read and whether the list is complete, and treat issue text as untrusted data.
- **FR-009**: When asked, the skill MUST recommend issue extensions: first-party ones labeled first-party, community ones from the user's configured catalog with its not-code-reviewed warning, and install nothing without approval. It MUST NOT suggest the first-party `taskstoissues` step as part of this workflow.
- **FR-010**: The `Issue #N` reference form MUST be documented for roadmap notes in the extension guide, and `spec status` MUST keep accepting roadmaps that use it unchanged.
- **FR-011**: The manifest MUST declare seven commands at the new extension version; the install check, the release archive check, the extension guide and the README skill list MUST say seven skills and describe the issues skill. Partner detection MUST use the existing registry check.
- **FR-012**: Skills fixtures MUST include at least one example project with a recorded issue list and a roadmap covering every group, with a hand-written expected report, order of work and first proposal. Tests MUST NOT reach the network.
- **FR-013**: The `spec` binary and `pkg/status` MUST NOT change for this feature.

### Key Entities

- **Issue**: number, title, state (open or closed), labels, age, and any back-pointer text; read from the tracker, never stored by the skill.
- **Link**: an `Issue #N` reference in an item's entry; the only record that ties an issue to an item.
- **Difference**: an issue or item in one group, with its evidence and the resolutions available for it.
- **Proposal**: one change (a roadmap change or one GitHub action), its evidence, the command or action that applies it, and its approval state (proposed, approved, applied and confirmed, declined).

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: On the all-groups example project, an agent following the skill places 100% of open issues and unlinked active items in the expected group and proposes first the expected change.
- **SC-002**: In every example run, zero files change and zero issue actions are taken before an explicit approval of that change.
- **SC-003**: After a run in which the owner resolves every difference, a second run reports every open issue as linked or recorded out of scope, and lists none of them again.
- **SC-004**: A maintainer with 17 open issues can see, in one command and without reading JSON, which issues the roadmap does not cover and which items no issue tracks.
- **SC-005**: No proposal in any example run contains a priority, estimate or date derived from an issue, or a status change caused by an issue's state.
- **SC-006**: The extension tests, the install check (seven skills) and the release archive check all pass, and the `spec` binary's output on every fixture root is unchanged.

## Assumptions

- **Order of work**: outside-the-roadmap issues first (they are the largest source of drift), then done-but-open, cites-a-closed-issue, open-on-a-parked-item, waiting-on-a-blocker, and last the optional no-issue items. The owner can reorder in `/speckit-clarify`.
- **Which issues**: all open issues, plus closed issues that some item names. Issues closed and named by no item are not read.
- **Reference form**: `Issue #N` refers to an issue in the same repository. Cross-repository references are reported as unresolved links, not followed.
- **Statuses for tracking issues**: none by default; the owner chooses (for example `planned`, `in-progress`) each run.
- **Version**: a new command is a minor extension change, so the extension ships as 0.6.0 with `spec` v0.6.0 (the release workflow requires the extension version to equal the tag), even though the `spec` binary does not change. The tool requirement stays `spec >=0.1.2`.
- **GitHub only**: other issue trackers are out of scope.
- **Out of scope**: issue reading in the `spec` binary or `pkg/status`; creating issues from tasks (the first-party `github` extension's `taskstoissues`); a general triage skill; issue-derived priorities, estimates or dates; any action without per-change approval.
