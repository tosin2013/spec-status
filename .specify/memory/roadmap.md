<!--
SYNC IMPACT REPORT
==================
Version change: 1.10.0 → 1.10.1
Bump rationale: PATCH — status transition and notes.

Changes this revision:
  - 022 status: planned → verified (feature 017; spec PR #97,
    implementation PR #98; v0.6.1 published 2026-12-04, release run
    47372069753; post-release checks passed; owner approval 2026-12-04);
    Spec dir added; notes record the extra reported blocks, the review
    history and the one-space sibling limit (debrief F2–F4).

Specs affected: 017-descriptive-field-lists
Open questions added/resolved: none

Previous revision (1.10.0, 2026-12-04):
Version change: 1.9.3 → 1.10.0
Bump rationale: MINOR — new planned spec and a new decision.

Changes this revision:
  - Added 022 — Nested lists in descriptive fields (planned; Issue #95;
    decision D-2026-12-04-01, owner approval 2026-12-04).

Specs affected: none yet (feature 017 to follow)
Open questions added/resolved: none

Previous revision (1.9.3, 2026-12-04):
Version change: 1.9.2 → 1.9.3
Bump rationale: PATCH — status transition.

Changes this revision:
  - 021 status: implemented → verified (feature 016; v0.6.0 published
    2026-12-02, release run 46975380937; post-release checks passed; owner
    approval 2026-12-04).

Specs affected: 016-issues-roadmap-skill
Open questions added/resolved: none

Previous revision (1.9.2, 2026-12-02):
Version change: 1.9.1 → 1.9.2
Bump rationale: PATCH — status transition and wording clarifications.

Changes this revision:
  - 021 status: planned → implemented (feature 016; spec PR #92,
    implementation PR #93, merged 2026-12-02; owner approval 2026-12-02);
    Spec dir added; the "items citing closed issues" group clarified;
    notes record the issue sources, the bare `#N` rule, Scope (out) records
    (debrief F1) and opt-in `track` (F5). Not verified: v0.6.0 tagged,
    release not yet published.

Specs affected: 016-issues-roadmap-skill
Open questions added/resolved: none

Previous revision (1.9.1, 2026-12-02):
Version change: 1.9.0 → 1.9.1
Bump rationale: PATCH — status transition.

Changes this revision:
  - 020 status: planned → verified (feature 015; spec PR #89,
    implementation PR #90; v0.5.0 published 2026-12-02, release run
    46913970726; post-release checks; owner approval 2026-12-02);
    Spec dir added. 021, sequenced after 020, is no longer waiting on it.

Specs affected: 015-windows-support
Open questions added/resolved: none

Previous revision (1.9.0, 2026-12-02):
Version change: 1.8.1 → 1.9.0
Bump rationale: MINOR — one new planned spec and one decision.

Changes this revision:
  - 021 Issues-to-roadmap skill added, planned (D-2026-12-02-01; after 020):
    two-way issue/roadmap reconciliation with `Issue #N` links in item notes

Specs affected: none yet
Open questions added/resolved: none

Previous revision (1.8.1, 2026-11-25):
Version change: 1.8.0 → 1.8.1
Bump rationale: PATCH — status transition.

Changes this revision:
  - 019 status: planned → verified (feature 014; spec PR #84,
    implementation PR #85; v0.4.1 published 2026-11-24, release run
    45421265401; post-release checks; owner approval 2026-11-25);
    Spec dir added. 020 is no longer blocked by 019.

Specs affected: 014-more-release-platforms
Open questions added/resolved: none

Previous revision (1.8.0, 2026-11-24):
Version change: 1.7.4 → 1.8.0
Bump rationale: MINOR — two new planned specs.

Changes this revision:
  - 019 Release archives for linux/arm64 and darwin/amd64 added, planned
    (issue #82, D-2026-11-24-01; targets v0.4.1)
  - 020 Windows support (amd64, arm64) added, planned (D-2026-11-24-01;
    targets v0.5.0)

Specs affected: none yet
Open questions added/resolved: none

Previous revision (1.7.4, 2026-11-22):
Version change: 1.7.3 → 1.7.4
Bump rationale: PATCH — status transitions.

Changes this revision:
  - 017 status: implemented → verified (v0.4.0 published 2026-11-22; release
    run 45041977827; post-release checks; owner approval 2026-11-22)
  - 018 status: implemented → verified (same evidence, including a scratch
    module on pkg/status@v0.4.0; 017 verified first, C-07)
  - 010 status: implemented → verified (same release evidence)

Specs affected: 011-phase-task-counts, 012-public-go-package,
  013-upstream-drift-workflow
Open questions added/resolved: none

Previous revision (1.7.3, 2026-11-22):
Version change: 1.7.2 → 1.7.3
Bump rationale: PATCH — status transition.

Changes this revision:
  - 010 status: planned → implemented (feature 013; spec PR #74,
    implementation PR #75, review fixes PR #76; first CI run 44982112510);
    Spec dir added

Specs affected: 013-upstream-drift-workflow
Open questions added/resolved: none

Previous revision (1.7.2, 2026-11-21):
Version change: 1.7.1 → 1.7.2
Bump rationale: PATCH — status transition.

Changes this revision:
  - 018 status: planned → implemented (feature 012; spec PR #71,
    implementation PR #72); Spec dir added

Specs affected: 012-public-go-package
Open questions added/resolved: none

Previous revision (1.7.1, 2026-11-21):
Version change: 1.7.0 → 1.7.1
Bump rationale: PATCH — status transition.

Changes this revision:
  - 017 status: planned → implemented (feature 011; spec PR #68,
    implementation PR #69); Spec dir added

Specs affected: 011-phase-task-counts
Open questions added/resolved: none

Previous revision (1.7.0, 2026-11-21):
Version change: 1.6.9 → 1.7.0
Bump rationale: MINOR — two new planned specs (017, 018); also status
transitions.

Changes this revision:
  - 008, 011, 015, 016 status: implemented → verified (v0.3.0 published
    2026-11-15; release run 43665689370; post-release checks; owner approval
    2026-11-21)
  - 013 status: implemented → verified (same evidence; 014 verified in 1.6.9)
  - 017 Per-phase task counts added, planned (issue #66, D-2026-11-21-01)
  - 018 Public Go package added, planned (issue #65, D-2026-11-21-01)

Specs affected: 006-two-mode-inventory, 008-field-forms-and-fixes,
  009-readme-sample-test, 010-close-gap-skill
Open questions added/resolved: none

Previous revision (1.6.9, 2026-11-21):
Version change: 1.6.8 → 1.6.9
Bump rationale: PATCH — status transition.

Changes this revision:
  - 014 status: implemented → verified (v0.3.0 published 2026-11-15; release
    run 43665689370; post-release checks; owner approval 2026-11-21)

Specs affected: 007-status-tasks-diagnostics
Open questions added/resolved: none

Previous revision (1.6.8, 2026-11-15):
Version change: 1.6.7 → 1.6.8
Bump rationale: PATCH — status transitions.

Changes this revision:
  - 011 status: specced → implemented (feature 009 merged in PR #61)
  - 013 status: specced → implemented (feature 010 merged in PR #62)

Specs affected: 009-readme-sample-test, 010-close-gap-skill
Open questions added/resolved: none

Previous revision (1.6.7, 2026-11-15):
Version change: 1.6.6 → 1.6.7
Bump rationale: PATCH — status transitions.

Changes this revision:
  - 011 status: planned → specced (specs/009-readme-sample-test)
  - 013 status: planned → specced (specs/010-close-gap-skill)

Specs affected: 009-readme-sample-test, 010-close-gap-skill
Open questions added/resolved: none

Previous revision (1.6.6, 2026-11-15):
Version change: 1.6.5 → 1.6.6
Bump rationale: PATCH — status transitions.

Changes this revision:
  - 015 status: specced → implemented (feature 008 merged in PR #58)
  - 016 status: specced → implemented (feature 008 merged in PR #58)

Specs affected: 008-field-forms-and-fixes
Open questions added/resolved: none

Previous revision (1.6.5, 2026-11-14):
Version change: 1.6.4 → 1.6.5
Bump rationale: PATCH — status transitions.

Changes this revision:
  - 015 status: planned → specced (specs/008-field-forms-and-fixes)
  - 016 status: planned → specced (specs/008-field-forms-and-fixes)

Specs affected: 008-field-forms-and-fixes
Open questions added/resolved: none

Previous revision (1.6.4, 2026-11-14):
Version change: 1.6.3 → 1.6.4
Bump rationale: PATCH — status transition.

Changes this revision:
  - 014 status: specced → implemented (feature 007 merged in PRs #54 and #55)

Specs affected: 007-status-tasks-diagnostics
Open questions added/resolved: none

Previous revision (1.6.3, 2026-11-14):
Version change: 1.6.2 → 1.6.3
Bump rationale: PATCH — status transition.

Changes this revision:
  - 014 status: planned → specced (specs/007-status-tasks-diagnostics)

Specs affected: 007-status-tasks-diagnostics
Open questions added/resolved: none

Previous revision (1.6.2, 2026-11-14):
Version change: 1.6.1 → 1.6.2
Bump rationale: PATCH — status transition and wording.

Changes this revision:
  - 008 status: specced → implemented (feature 006 merged in PRs #50 and #51;
    constitution Art. II amendment D-2026-11-14-02 in PR #52); notes updated

Specs affected: 006-two-mode-inventory
Open questions added/resolved: none

Previous revision (1.6.1, 2026-11-14):
Version change: 1.6.0 → 1.6.1
Bump rationale: PATCH — status transition.

Changes this revision:
  - 008 status: planned → specced (specs/006-two-mode-inventory)

Specs affected: 006-two-mode-inventory
Open questions added/resolved: none

Previous revision (1.6.0, 2026-11-14):
Version change: 1.5.3 → 1.6.0
Bump rationale: MINOR — new items.

Changes this revision:
  - New items 013 (close-gap skill), 014 (status/tasks consistency
    diagnostics), 015 (real-world field forms), 016 (small defect fixes),
    all planned for v0.3.0 (D-2026-11-14-01)
  - 011 notes: ships in v0.3.0

Specs affected: none yet
Open questions added/resolved: none

Previous revision (1.5.3, 2026-11-12):
Version change: 1.5.2 → 1.5.3
Bump rationale: PATCH — status transition and wording.

Changes this revision:
  - 008 status: needs-info → planned (Q6 resolved, D-2026-11-12-08; targets v0.3.0)

Specs affected: none yet
Open questions added/resolved: Q6 resolved

Previous revision (1.5.2, 2026-11-12):
Version change: 1.5.1 → 1.5.2
Bump rationale: PATCH — status transition.

Changes this revision:
  - 012 status: implemented → verified (v0.2.0 published; archive install checked)

Specs affected: 005-agent-skills
Open questions added/resolved: none

Previous revision (1.5.1, 2026-11-12):
Version change: 1.5.0 → 1.5.1
Bump rationale: PATCH — status transition.

Changes this revision:
  - 012 status: specced → implemented (feature 005)

Specs affected: 005-agent-skills
Open questions added/resolved: none

Previous revision (1.5.0, 2026-11-12):
Version change: 1.4.7 → 1.5.0
Bump rationale: MINOR — new item 012.

Changes this revision:
  - Added 012 Agent skills extension (specced, specs/005-agent-skills, v0.2.0,
    D-2026-11-12-04)

Specs affected: none yet
Open questions added/resolved: none

Previous revision (1.4.7, 2026-11-12):
Version change: 1.4.6 → 1.4.7
Bump rationale: PATCH — status transition.

Changes this revision:
  - 004 status: implemented → verified (v0.1.2 published; post-publish checks)

Specs affected: 004-release-engineering
Open questions added/resolved: none

Previous revision (1.4.6, 2026-11-12):
Version change: 1.4.5 → 1.4.6
Bump rationale: PATCH — wording.

Changes this revision:
  - 004 notes: first release is v0.1.2; v0.1.1 drafted, not published (D-2026-11-12-03)

Specs affected: 004-release-engineering
Open questions added/resolved: none

Previous revision (1.4.5, 2026-11-12):
Version change: 1.4.4 → 1.4.5
Bump rationale: PATCH — wording.

Changes this revision:
  - 004 notes: v0.1.0 withdrawn, first release is v0.1.1, protections (D-2026-11-12-02)

Specs affected: 004-release-engineering
Open questions added/resolved: none

Previous revision (1.4.4, 2026-11-12):
Version change: 1.4.3 → 1.4.4
Bump rationale: PATCH — status transition.

Changes this revision:
  - 004 status: specced → implemented (PR #33; v0.1.0-rc.1 run passed)

Specs affected: 004-release-engineering
Open questions added/resolved: none

Previous revision (1.4.3, 2026-11-12):
Version change: 1.4.2 → 1.4.3
Bump rationale: PATCH — status transition and wording (roadmap sync 2026-11-12).

Changes this revision:
  - 009 status: implemented → verified (D-2026-11-12-01)
  - Q3, Q4 marked resolved (D-2026-11-11-02, D-2026-11-11-03)
  - Q5 deferred past v0.1.0 (D-2026-11-12-01)

Specs affected: 003-dependency-updates
Open questions added/resolved: Q3, Q4 resolved; Q5 deferred

Previous revision (1.4.2, 2026-11-11):
Version change: 1.4.1 → 1.4.2
Bump rationale: PATCH — status transition.

Changes this revision:
  - 009 status: specced → implemented (PR #29; CI runs and seeded-fault
    runs recorded in specs/001-spec-status/tasks.md)

Specs affected: 003-dependency-updates
Open questions added/resolved: none

Previous revision (1.4.1, 2026-11-11):
Version change: 1.4.0 → 1.4.1
Bump rationale: PATCH — status transition and wording.

Changes this revision:
  - 004 status: needs-info → specced (specs/004-release-engineering, D-2026-11-11-06);
    outcome now "first tagged release (v0.1.0)"; scope rewritten

Specs affected: 004-release-engineering (new)
Open questions added/resolved: none

Previous revision (1.4.0, 2026-11-11):
Version change: 1.3.9 → 1.4.0
Bump rationale: MINOR — new items 009, 010, 011.

Changes this revision:
  - Added 009 Dependency update automation (specced, specs/003-dependency-updates)
  - Added 010 Upstream drift automation and 011 README sample test (planned;
    deferred from feature 003)
  - 004: depends on 009; notes updated for the DC-07/DC-08 decisions

Specs affected: 003-dependency-updates (new)
Open questions added/resolved: none

Previous revision (1.3.9, 2026-11-11):
Version change: 1.3.8 → 1.3.9
Bump rationale: PATCH — status transition.

Changes this revision:
  - 002 status: needs-info → verified (D-2026-11-11-02, D-2026-11-11-03;
    contracts reconciled); Spec dir specs/001-spec-status added (C-07)

Specs affected: 001
Open questions added/resolved: none

Previous revision (1.3.8, 2026-11-11):
Version change: 1.3.7 → 1.3.8
Bump rationale: PATCH — wording: 002 notes record D-2026-11-11-02.

Changes this revision:
  - 002 notes: DC-01–DC-08 decisions recorded; status unchanged until the
    contracts are reconciled

Specs affected: none
Open questions added/resolved: none

Previous revision (1.3.7, 2026-11-11):
Version change: 1.3.6 → 1.3.7
Bump rationale: PATCH — status transition.

Changes this revision:
  - 003 status: planned → verified (D-2026-11-11-01); Spec dir added; the portfolio
    roadmap moved to Scope (out)

Specs affected: 001
Open questions added/resolved: none

Previous revision (1.3.6, 2026-11-11):
Version change: 1.3.5 → 1.3.6
Bump rationale: PATCH — wording: 007 notes and Governed by (debrief F3).

Changes this revision:
  - 007 Governed by adds C-10; notes record that reviews 8–9, C-10 and the
    T026 rounds were classified under 007

Specs affected: none
Open questions added/resolved: none

Previous revision (1.3.5, 2026-11-09):
Version change: 1.3.4 → 1.3.5
Bump rationale: PATCH — wording: 003 notes record the 2026-11-09 recount.

Changes this revision:
  - 003 notes: recount of roadmap 1.3.4 and the upstream fixture; 1.3.4
    snapshot added as a conformance fixture; status unchanged

Specs affected: none
Open questions added/resolved: none

Previous revision (1.3.4, 2026-11-08):
Version change: 1.3.3 → 1.3.4
Bump rationale: PATCH — status transitions.

Changes this revision:
  - 001 status: implemented → verified (D-2026-11-08-05; three T026 review
    rounds and their fixes; residual risk in README Limits)
  - 007 status: implemented → verified (T026 complete)

Specs affected: 001, 007
Open questions added/resolved: none

Previous revision (1.3.3, 2026-11-08):
Version change: 1.3.2 → 1.3.3
Bump rationale: PATCH — wording: C-10 notes the closed field body
(D-2026-11-08-04).

Specs affected: 001
Open questions added/resolved: none

Previous revision (1.3.2, 2026-11-08):
Version change: 1.3.1 → 1.3.2
Bump rationale: PATCH — wording: C-08 notes its amendment D-2026-11-08-03.

Changes this revision:
  - C-08: rule (b) means any block layout; markup-encoded labels are a README
    limit (D-2026-11-08-03, after the T026 review)

Specs affected: 001, 007
Open questions added/resolved: none

Previous revision (1.3.1, 2026-11-08):
Version change: 1.3.0 → 1.3.1
Bump rationale: PATCH — status transition only.

Changes this revision:
  - 007 status: in-progress → implemented (owner, 2026-11-08, after the
    post-implementation debrief; all tasks done except review-only T026)

Specs affected: 007
Open questions added/resolved: none

Previous revision (1.3.0, 2026-11-08):
Version change: 1.2.0 → 1.3.0
Bump rationale: MINOR — new spec 008 (two-mode roadmap and inventory) and new
decisions C-09 (D-2026-11-08-01) and C-10 (D-2026-11-08-02).

Changes this revision:
  - Added spec 008 — Two-mode roadmap and feature inventory (needs-info)
  - Decisions recorded: C-09 (two-mode direction), C-10 (line-level label rule)
  - 001 now also governed by C-10
  - Open question added: Q6 (two-mode open choices)

Specs affected: 001, 008
Open questions added/resolved: Q6 added

Previous revision (1.2.0, 2026-11-07):
Version change: 1.1.0 → 1.2.0
Bump rationale: MINOR — new planned spec 007 (upstream-format conformance)
and new decision C-08 (acceptance bar D-2026-11-07-09).

Changes this revision:
  - Added spec 007 — Upstream-format conformance (in-progress)
  - Decision recorded: C-08 (D-2026-11-07-09 replaces D-2026-11-07-06)

Specs affected: 007
Open questions added/resolved: none

Previous revision (1.1.0, 2026-11-07):
Version change: 1.0.0 → 1.1.0
Bump rationale: MINOR — new decision C-07 (DC-03 approved) and DC-08 dogfood
inputs recorded; Q1 and Q2 resolved. No status transitions.

Changes this revision:
  - Decision recorded: C-07 (D-2026-11-07-03, DC-03 as built)
  - 002 notes: DC-03 approved; DC-08 dogfood inputs approved (D-2026-11-07-08)
  - 003 notes: hand-count parity observed on both approved inputs
  - Open questions resolved: Q1 (dogfood inputs), Q2 (stage matrix/blocked policy)

Specs affected: 002, 003
Open questions added/resolved: Q1, Q2 resolved

Previous revision (1.0.0, 2026-11-07): initial ratification.
Changes in 1.0.0:
  - Added spec 001 — Read-only spec status core (implemented)
  - Added spec 002 — Contract approval DC-01–DC-08 (needs-info)
  - Added spec 003 — Real-roadmap dogfood (planned)
  - Added spec 004 — Release engineering (needs-info)
  - Added spec 005 — Phase-two write-back (deferred)
  - Added spec 006 — Deferred products (deferred)
  - Decisions recorded: C-01 … C-06 from constitution Articles I–VIII

Specs affected: 001, 002, 003, 004, 005, 006
Open questions added/resolved: Q1–Q5 added

Notes: Harvested from .specify/memory/constitution.md, specs/001-spec-status/
(spec, decisions, tasks, acceptance, build-release, phase2) and README.md, then
confirmed by the owner on 2026-11-07. Statuses are recorded labels; this roadmap
does not claim independent verification. Depends-on lists use bare IDs so that
`spec status` reads them without annotation.
-->

# Spec Status — Spec Roadmap

Living, non-binding map of the specs planned for Spec Status. It is **not a
commitment to order or scope** — it captures the decisions, outcomes, and
constraints already recorded in the constitution and feature documents so they
are not lost before the spec that needs them is written. Specs are scoped and
clarified when they are actually started.
Foundations: the project [constitution](constitution.md) and the feature
documents under `specs/001-spec-status/`.

Status legend (lifecycle): **undecided** · **needs-info** · **planned** ·
**specced** · **in-progress** · **implemented** · **verified** · **deferred** ·
**abandoned**.

---

## Vision & End States

- A developer, reviewer, planner, calling LLM, or CI job gets a deterministic,
  read-only reading of a Spec Kit roadmap — recorded statuses, checkbox progress,
  dependency blockers, supersession history, and broken references — as text or
  versioned JSON from one result.
- The report never claims more than the files show: recorded `verified` is a
  label, not a review; exit 0 is "below threshold", not "done".
- An eventual released binary runs without Go, root, AI, network, or the roadmap
  extension, on platforms that real runners have proven.

## Constraints & Decisions

- **C-01 — Truthful evidence (Art. I):** report recorded state and mechanical
  inconsistencies only; keep checked tasks, recorded implemented, and recorded
  verified separate; state denominators and skipped inputs.
- **C-02 — Deterministic, standalone, side-effect-free (Art. II):** one result
  feeds text and JSON; no network, subprocess, Git, AI, credentials, or writes at
  runtime; `CGO_ENABLED=0`. Parsing and confined reads use the standard library.
  Owner-approved dependency exceptions: Cobra (commands/flags) and Lip Gloss
  (human text only).
- **C-03 — Narrow, safe input (Art. III):** a pinned heading/bullet dialect, root
  confinement, symlink and sensitive-name rejection, bounded work; unsupported
  item-like input fails visibly.
- **C-04 — History cannot become completion (Art. IV):** superseded items stay in
  history; every dependency on a superseded item requires human review and is
  never redirected.
- **C-05 — Compatibility (Art. V–VI):** `--json`, raw `superseded_by`, default
  threshold `error`, exits 0/1/2; no inferred quarters in v1.
- **C-06 — Evidence-gated distribution and mutation (Art. VII–VIII):** no support,
  signing, or provenance claims without verified evidence; any future write-back
  needs explicit per-mutation approval and is never part of the v1 core.
- **C-07 — Dependency and stage policy (DC-03, approved 2026-11-07):** a
  dependency is satisfied only by a recorded `verified` target; specced needs a
  spec link and spec.md, in-progress and later also need plan.md and tasks.md;
  human review of a superseded dependency is a warning; blocked and review
  counts cover active rows once each. Decision D-2026-11-07-03 in
  `specs/001-spec-status/decisions.md`.
- **C-08 — Upstream-pinned acceptance bar (D-2026-11-07-09, 2026-11-07):**
  supported input is what pinned github/spec-kit v1.2.0 and
  srobroek/speckit-roadmap v0.1.0 templates produce; a blocking defect is a
  wrong result on those shapes or a silently misread `Depends on`, `Spec dir`,
  or `superseded-by`; other exotic Markdown fails visibly or is a README
  limit. Replaces D-2026-11-07-06. Amended by D-2026-11-08-03 (2026-11-08):
  rule (b) covers any block layout; labels encoded with markup are a README
  limit.
- **C-09 — Two-mode direction (D-2026-11-08-01, 2026-11-08):** supported
  roadmaps are a finite set of versioned templates; missing, empty,
  unrecognized, and malformed roadmaps stay distinct; a roadmap-free feature
  inventory is a separate explicit mode and never a silent fallback;
  requirements checklists are excluded. Direction only; recorded in
  `specs/001-spec-status/two-mode-direction.md`.
- **C-10 — Line-level label rule (D-2026-11-08-02, 2026-11-08):** a visible
  roadmap line containing a `Depends on`, `Spec dir`, or `superseded-by` label
  with a colon must be an accepted field line under an item, otherwise the
  report is fatal. Closed field body (D-2026-11-08-04): an indented line under
  such a field joins its value or is fatal.

## Planned Specs

### Core

### 001 — Read-only spec status core [status: verified]

- **Description:** The development `spec status` CLI: roadmap and tasks parsing,
  supersession and dependency analysis, text and schema 1.0 JSON, exits 0/1/2,
  Lip Gloss summary panel, human-text filters, and `--explain`.
- **Outcome:** Any supported roadmap produces the same report in text and JSON,
  with no runtime side effects, and fails visibly on unsupported input.
- **Scope (in):** FS-01–FS-06 as implemented under PROFILE-R1 reversible
  defaults; speckit-roadmap bold field labels (owner-approved DC-01 refinement).
- **Scope (out):** release artifacts, write-back, inferred quarters, dashboards.
- **Depends on:** none
- **Governed by:** C-01, C-02, C-03, C-04, C-05, C-10
- **Spec dir:** specs/001-spec-status
- **Notes:** Recorded verified on 2026-11-08 by owner decision D-2026-11-08-05:
  three independent T026 review rounds by separate AI agent sessions, every
  blocking finding fixed, no round with zero findings; residual risk in README
  Limits. Not a human review or an upstream certification. PROFILE-R1 choices remain reversible until 002 lands.

### 002 — Contract approval DC-01–DC-08 [status: verified]

- **Description:** Gate 0 (TASK-01–06): owner decisions on grammar, metrics,
  CLI/JSON, safety, limits, platforms, and dogfood inputs that PROFILE-R1
  currently assumes.
- **Outcome:** Each DC item is approved, amended, or explicitly rejected, and the
  contracts, fixtures, and traceability are reconciled with those decisions.
- **Scope (in):** DC-01 through DC-08 in `specs/001-spec-status/decisions.md`.
- **Scope (out):** implementing changes the decisions require (tracked per spec).
- **Depends on:** none
- **Governed by:** C-01, C-03, C-05
- **Spec dir:** specs/001-spec-status
- **Notes:** Approved on 2026-11-07: one DC-01 refinement (speckit-roadmap field
  spelling), all of DC-03 (C-07), and the DC-08 dogfood inputs. Approved on
  2026-11-11 (D-2026-11-11-02): the rest of DC-01, DC-02, DC-04–DC-06 as built;
  DC-07 linux/amd64 and darwin/arm64 with checksum-only archives; DC-08
  Apache-2.0, GitHub private vulnerability reporting, latest release only.
  DC-08 hosting on 2026-11-11 (D-2026-11-11-03): GitHub only, no mirror;
  CONTRIBUTING.md and CODE_OF_CONDUCT.md added. Contracts reconciled with
  these decisions in PR #25. Recorded verified on 2026-11-11: every DC item
  is decided and the contracts match; the toolchain, runners and release
  workflow belong to 004.

### 008 — Two-mode roadmap and feature inventory [status: verified]

- **Description:** TASK-24–26: distinguish an empty supported roadmap from an
  unrecognized file, and add a separate, explicit inventory of feature folders
  for repositories without a roadmap.
- **Outcome:** An unrecognized roadmap is never reported as an empty supported
  one, and a repository without a roadmap can list its features, file
  presence, and task checkbox counts without any silent fallback.
- **Scope (in):** Contracts for the chosen command, version identification,
  folder and checkbox rules, inventory schema and exits; then the two modes
  with tests for missing, empty, unrecognized, and malformed roadmaps.
- **Scope (out):** Inferring priority, dependencies, or lifecycle from
  folders; counting requirements checklists; network or upstream lookups.
- **Depends on:** 001
- **Governed by:** C-01, C-02, C-08, C-09
- **Spec dir:** specs/006-two-mode-inventory
- **Notes:** Q6 resolved on 2026-11-12 (D-2026-11-12-08): `spec inventory` command;
  missing roadmap stays exit 2 and suggests inventory; recognition by item
  headings or `## Planned Specs`, otherwise fatal SS_ROADMAP_UNRECOGNIZED;
  Spec Kit feature-folder names; existing checkbox rules; separate inventory
  JSON schema 1.0. Targets v0.3.0. Specced on 2026-11-14 (feature 006).
  Implemented on 2026-11-14 (PRs #50, #51; implementation record in
  specs/001-spec-status/tasks.md); constitution Art. II amended the same day
  (D-2026-11-14-02, PR #52). Not verified until the v0.3.0 release checks.
  Verified on 2026-11-21 with owner approval: v0.3.0 published 2026-11-15
  (release run 43665689370) and its post-release checks passed (latest
  lookup, README install, `go install @latest`, extension zip with six
  skills).

### 014 — Status/tasks consistency diagnostics [status: verified]

- **Description:** Mechanical findings when an item's recorded status
  disagrees with its tasks: `implemented` or `verified` with unchecked tasks or
  no readable tasks file; every task checked while the status is still before
  `implemented`.
- **Outcome:** CI and the human report see the same status/tasks mismatches the
  reconcile skill finds, and `--fail-on` can act on them.
- **Scope (in):** codes, severities and rules; JSON (additive, schema 1.0),
  human text, diagnostics contract, extension `reference/output.md`.
- **Scope (out):** inferring or proposing a status; judging whether an item is
  verified.
- **Depends on:** 001
- **Governed by:** C-01, C-05, C-07
- **Spec dir:** specs/007-status-tasks-diagnostics
- **Notes:** Owner choice of 2026-11-14 (D-2026-11-14-01). Targets v0.3.0.
  Specced on 2026-11-14 (feature 007): SS_STATUS_AHEAD_OF_TASKS (warning) and
  SS_TASKS_DONE_STATUS_EARLY (info), active items with a read tasks file only.
  Implemented on 2026-11-14 (PRs #54, #55; implementation record in
  specs/001-spec-status/tasks.md). Not verified until the v0.3.0 release
  checks.
  Verified on 2026-11-21 with owner approval: v0.3.0 published 2026-11-15
  (release run 43665689370) and its post-release checks passed (latest
  lookup, README install, `go install @latest`, extension zip).

### 015 — Real-world field forms [status: verified]

- **Description:** Accept two forms real speckit-roadmap files contain:
  the bold, capitalized, spaced "Superseded by" label read as `superseded-by`, and a
  template placeholder left in a field (`_set once the spec exists_`) read as
  not set yet.
- **Outcome:** Two README over-strictness limits are removed without any field
  being silently misread.
- **Scope (in):** the exact accepted forms, grammar and README Limits updates,
  conformance fixtures.
- **Scope (out):** other label spellings or markup listed in README Limits.
- **Depends on:** 001, 007
- **Governed by:** C-03, C-08, C-10
- **Spec dir:** specs/008-field-forms-and-fixes
- **Notes:** Owner choice of 2026-11-14 (D-2026-11-14-01). Targets v0.3.0.
  Specced on 2026-11-14 with 016 (feature 008): the two "Superseded by"
  spellings; bracketed or single-emphasis placeholders in Spec dir and
  Depends on as not set, with SS_FIELD_PLACEHOLDER (info), never dropping a
  real ID.
  Implemented on 2026-11-15 (PR #58, spec in #57; implementation record in
  specs/001-spec-status/tasks.md). Not verified until the v0.3.0 release
  checks.
  Verified on 2026-11-21 with owner approval: v0.3.0 published 2026-11-15
  (release run 43665689370) and its post-release checks passed (latest
  lookup, README install, `go install @latest`, extension zip with six
  skills).

### 016 — Small defect fixes [status: verified]

- **Description:** Open non-blocking defects from README Limits: duplicate ID
  in one `Depends on` list; human text missing status counts, invalid
  supersession and shared-tasks attribution; `--json=false` with an invalid
  flag; empty `--root` or `--roadmap`; `fail_on` in invocation-error JSON.
- **Outcome:** Each listed defect is fixed, tested, and removed from README
  Limits.
- **Scope (in):** the five defects above.
- **Scope (out):** the other open defects and over-strictness entries.
- **Depends on:** 001
- **Governed by:** C-01, C-05
- **Spec dir:** specs/008-field-forms-and-fixes
- **Notes:** Owner choice of 2026-11-14 (D-2026-11-14-01). Targets v0.3.0.
  Specced on 2026-11-14 with 015 (feature 008): SS_DEPENDENCY_DUPLICATE
  (warning), human-text status counts, invalid supersession and shared-tasks
  attribution, --json=false, empty --root/--roadmap, fail_on in error JSON.
  Implemented on 2026-11-15 (PR #58, spec in #57; implementation record in
  specs/001-spec-status/tasks.md). Not verified until the v0.3.0 release
  checks.
  Verified on 2026-11-21 with owner approval: v0.3.0 published 2026-11-15
  (release run 43665689370) and its post-release checks passed (latest
  lookup, README install, `go install @latest`, extension zip with six
  skills).

### 017 — Per-phase task counts [status: verified]

- **Description:** Each item's `tasks` object in `spec status --json` gains a
  `phases` array: the level-2 `## Phase …` sections of its tasks.md, with
  heading, line, user-story number, checked and total.
- **Outcome:** A consumer such as specfoundry can gate and grade one phase of
  an item from `spec status` JSON alone, without parsing tasks.md.
- **Scope (in):** phase grammar (level-2 `Phase` headings, fences and comments
  ignored), null vs empty rules, JSON (additive, schema 1.0), JSON contract,
  fixtures for the Spec Kit tasks layout.
- **Scope (out):** human-text phase output; inferring status from phases.
- **Depends on:** 001, 014
- **Governed by:** C-01, C-05
- **Spec dir:** specs/011-phase-task-counts
- **Notes:** Issue #66. Owner choice of 2026-11-21 (D-2026-11-21-01). Targets
  v0.4.0. Specced on 2026-11-21 (feature 011, PR #68): `[]` for a read file
  without phases, `null` when unread; level-1/2 headings end a phase; setext
  headings are a listed limit. Implemented on 2026-11-21 (PR #69;
  implementation record in specs/001-spec-status/tasks.md). The Doomer review
  did not complete (review_failed twice). Not verified until the v0.4.0
  release checks.
  Verified on 2026-11-22 with owner approval: v0.4.0 published 2026-11-22
  (release run 45041977827) and its post-release checks passed (latest
  lookup, README install, `go install @latest`, extension zip with six
  skills, and a scratch module on pkg/status@v0.4.0 matching the binary in
  10/10 comparisons).

### 018 — Public Go package [status: verified]

- **Description:** A public package, `github.com/tosin2013/spec-status/pkg/status`,
  that evaluates a project exactly as `spec status --json` does and returns the
  schema 1.0 report as Go types.
- **Outcome:** Go tools such as specfoundry's gate use the same logic
  in-process, with no binary to install and no drift from the CLI.
- **Scope (in):** `Load`, report types, exit-code helper, exact `--json` bytes
  from shared code, a CLI/library byte-identity test, import guardrails,
  library docs.
- **Scope (out):** an inventory API; a stable (1.0) Go API promise; any write,
  network or AI path.
- **Depends on:** 001, 017
- **Governed by:** C-02, C-05
- **Spec dir:** specs/012-public-go-package
- **Notes:** Issue #65. Owner choice of 2026-11-21 (D-2026-11-21-01): the Go
  API is experimental until 1.0; report fields follow schema 1.0. Targets
  v0.4.0. Specced on 2026-11-21 (feature 012, PR #71): shared types in
  internal/schema, aliases in pkg/status, fatal problems in the report.
  Implemented on 2026-11-21 (PR #72; implementation record in
  specs/001-spec-status/tasks.md); human text moved to internal/human so the
  library links only the standard library and this module (research R8).
  The Doomer review did not complete (review_failed). Not verified until the
  v0.4.0 release checks, including a scratch module built against
  pkg/status@v0.4.0.
  Verified on 2026-11-22 with owner approval: v0.4.0 published 2026-11-22
  (release run 45041977827) and its post-release checks passed (latest
  lookup, README install, `go install @latest`, extension zip with six
  skills, and a scratch module on pkg/status@v0.4.0 matching the binary in
  10/10 comparisons).
  017 recorded verified the same day, so C-07 holds.

### Evidence and distribution

### 003 — Real-roadmap dogfood [status: verified]

- **Description:** TASK-16 / AC-24: run `spec status` on approved real Spec Kit
  roadmaps and compare against a hand count.
- **Outcome:** Hand-count parity on at least two owner-approved roadmaps, with any
  disagreement recorded as a finding rather than adjusted away.
- **Scope (in):** this repository's own roadmap; the speckit-roadmap upstream
  fixture.
- **Scope (out):** certifying upstream compatibility; a portfolio roadmap (may
  be added later under DC-08).
- **Depends on:** 001
- **Governed by:** C-01
- **Spec dir:** specs/001-spec-status
- **Notes:** Inputs approved under D-2026-11-07-08: this repository's roadmap and
  the speckit-roadmap v0.1.0 roadmap in `testdata/speckit-roadmap-upstream`. On
  2026-11-07 the implementer observed hand-count parity on both (recorded in
  `specs/001-spec-status/tasks.md`). Not an independent review. On 2026-11-09
  the implementer recounted this repository's roadmap at 1.3.4 (8 items, 6
  active, 2/6 verified, 1 blocker, 30/30 tasks in 2 files) and the upstream
  fixture; both match. Roadmap 1.3.4 is now a hand-counted conformance fixture
  (`testdata/conformance/this-repo-1.3.4`). The owner confirmed it done on
  2026-11-11 ({D}); counts are the implementer's, not an independent
  review. Links `specs/001-spec-status`, where TASK-16 and AC-24 live.

### 009 — Dependency update automation [status: verified]

- **Description:** Dependabot for Go modules and workflow components (security
  fixes on advisory, one weekly grouped minor/patch proposal, majors separate),
  a pull-request and main check (tests on linux/amd64 and darwin/arm64, go vet,
  govulncheck), a merge rule under the dependency allowlist, and a SECURITY.md
  dependency section.
- **Outcome:** Every pull request is tested before merge, vulnerable dependencies
  are reported and fix proposals arrive tested, and automated updates cannot
  add third-party modules without a recorded owner decision.
- **Scope (in):** update configuration, test check, merge rule (D-2026-11-11-04),
  SECURITY.md, CONTRIBUTING.md, README and build-release.md wording.
- **Scope (out):** release, tag and publication workflows; toolchain selection;
  signing; automatic merging.
- **Depends on:** 002
- **Governed by:** C-01, C-06
- **Spec dir:** specs/003-dependency-updates
- **Notes:** Owner choices of 2026-11-11. Dependabot alerts and automatic
  security fixes were enabled in repository settings the same day. No change
  to the `spec` binary. Implemented in PR #29 (Go 1.26 minimum,
  D-2026-11-11-05; CodeQL configured). All CI checks pass, and seeded faults
  failed exactly the expected jobs (implementation record in
  `specs/001-spec-status/tasks.md`). Recorded verified on 2026-11-12 (D-2026-11-12-01):
  Dependabot's first real proposal (PR #31) passed CI and the merge rule with
  no new modules. Branch protection was offered and remains an owner setting.
  CI runs are CI evidence, not an independent review.

### 004 — Release engineering [status: verified]

- **Description:** TASK-17–21: support matrix, pinned toolchain,
  test-before-publish tag workflow, archives and checksums, runtime smoke on each
  advertised target, install/upgrade docs, owner-approved release candidate.
- **Outcome:** A first tagged release (v0.1.0) published by the owner from a
  tested release candidate, with smoke-test evidence for every advertised
  platform.
- **Scope (in):** tag-triggered draft-release workflow, archives and checksums,
  per-platform smoke tests, build-identity labeling (release, module and
  development builds), README install section, release checklist.
- **Scope (out):** signing or provenance; package managers; Windows and
  linux/arm64 archives; automatic publishing.
- **Depends on:** 002, 003, 009
- **Governed by:** C-06
- **Spec dir:** specs/004-release-engineering
- **Notes:** DC-07 and DC-08 are decided (D-2026-11-11-02, D-2026-11-11-03):
  linux/amd64 and darwin/arm64, checksum-only archives, Apache-2.0. Minimum Go
  1.26 (D-2026-11-11-05). Release flow, v0.1.0 and channels chosen on
  2026-11-11 (D-2026-11-11-06). Implemented in PR #33. Release candidate
  v0.1.0-rc.1 (2026-11-12, https://github.com/tosin2013/spec-status/actions/runs/43157383315) passed every job, with
  smoke tests on both platforms; the draft has 3 assets with verified checksums.
  v0.1.0 was published directly by the Cursor integration at the owner's
  request, outside the workflow, then withdrawn (D-2026-11-12-02). The first release is
  v0.1.2; the v0.1.1 tag was drafted but not published (D-2026-11-12-03). Release
  protections are enabled. v0.1.2 published 2026-11-12; recorded verified the
  same day after clean installs on both platforms, the go install and
  retraction checks (implementation record in specs/001-spec-status/tasks.md).

### 007 — Upstream-format conformance [status: verified]

- **Description:** Define supported input as the shapes produced by pinned
  upstream templates, with hand-counted conformance fixtures, a drift check
  for upstream changes, and the acceptance bar D-2026-11-07-09.
- **Outcome:** Counts on upstream-shaped roadmaps and tasks files are proven
  by fixtures, supported versions are published, upstream changes are adopted
  deliberately, and 001 can be judged against a finite bar.
- **Scope (in):** Pins, shape inventory, conformance fixtures, drift check,
  reclassification of review findings, README support statement.
- **Scope (out):** Runtime network access or upstream lookups; release work.
- **Depends on:** 001
- **Governed by:** C-01, C-02, C-03, C-08, C-10
- **Spec dir:** specs/002-upstream-format-conformance
- **Notes:** Created with /speckit-specify, /speckit-plan, and /speckit-tasks;
  implementation approved by the owner on 2026-11-07. Recorded implemented
  on 2026-11-08; recorded verified the same day when T026 completed under
  D-2026-11-08-05. Reviews 8 and 9, the line-level label rule (C-10), and the
  three T026 rounds changed 001's parser but were classified in this
  feature's `reclassification.md`. Roadmap 1.3.4 is a hand-counted fixture
  (`testdata/conformance/this-repo-1.3.4`).

### 010 — Upstream drift automation [status: verified]

- **Description:** A scheduled workflow that fetches the latest spec-kit and
  speckit-roadmap templates and runs the conformance drift check (`TestDrift`)
  against the pins.
- **Outcome:** An upstream template change is noticed within a week, so the
  pin moves deliberately (007's intent), not by surprise.
- **Scope (in):** schedule, which releases to fetch, how a drift is reported.
- **Scope (out):** moving pins automatically; runtime network access.
- **Depends on:** 007, 009
- **Governed by:** C-02, C-08
- **Spec dir:** specs/013-upstream-drift-workflow
- **Notes:** Deferred from feature 003 by the owner on 2026-11-11. Needs its own
  spec; reporting by issue would need write permission. Chosen for v0.4.0
  (D-2026-11-21-01). Specced on 2026-11-21 (feature 013, PR #74): weekly and
  manual, read-only, a failed run is the alert, pins listed once in
  testdata/upstream/pins.json. Implemented on 2026-11-21 (PR #75; review
  fixes in PR #76; implementation record in specs/001-spec-status/tasks.md).
  First CI run 44982112510 succeeded: spec-kit v1.4.3 and speckit-roadmap
  v0.1.1 show no unresolved change against the pins; no pin moved. The Doomer
  review did not complete; a local code review of PR #75 found the issues
  fixed in #76. Not verified until the v0.4.0 release checks.
  Verified on 2026-11-22 with owner approval: v0.4.0 published 2026-11-22
  (release run 45041977827) and its post-release checks passed (latest
  lookup, README install, `go install @latest`, extension zip with six
  skills, and a scratch module on pkg/status@v0.4.0 matching the binary in
  10/10 comparisons).
  First CI run 44982112510 and the weekly schedule are active.

### 011 — README sample test [status: verified]

- **Description:** A Go test that compares the README's example output with
  `spec status` on `testdata/example-roadmap`.
- **Outcome:** The README sample cannot drift from real output unnoticed.
- **Scope (in):** the human-text and JSON samples in README.md.
- **Scope (out):** other documentation checks.
- **Depends on:** 001
- **Governed by:** C-01
- **Spec dir:** specs/009-readme-sample-test
- **Notes:** Deferred from feature 003 by the owner on 2026-11-11. Ships in
  v0.3.0 (D-2026-11-14-01). Specced on 2026-11-15 (feature 009): every README
  output sample labeled with its command and checked byte for byte; the
  stale --human-review --explain sample is corrected. Implemented on
  2026-11-15 (PR #61, spec in #60). Not verified until the v0.3.0 release
  checks.
  Verified on 2026-11-21 with owner approval: v0.3.0 published 2026-11-15
  (release run 43665689370) and its post-release checks passed (latest
  lookup, README install, `go install @latest`, extension zip with six
  skills).

### 012 — Agent skills extension [status: verified]

- **Description:** A Spec Kit extension (`spec-status`) whose commands render as
  agent skills: review, explain, reconcile, unblock, verify-readiness. They read
  `spec status` output, link to each other and to the Spec Kit and roadmap
  commands, and help when recorded statuses disagree with tasks or evidence.
  Review has role views: pm, developer, qa, architect. Roles may recommend
  installed partner extensions (arch-governance, Assure, Bug Triage), never
  required.
- **Outcome:** An agent turns `spec status` output into correct next actions,
  including reconciling status/task mismatches, without the CLI gaining any AI
  or write path.
- **Scope (in):** extension manifest and five commands, a shared output
  reference checked against the contracts, mismatch fixtures, a release asset
  for installation.
- **Scope (out):** `spec companion`; changes to the `spec` binary; edits that
  bypass Spec Kit commands or per-change approval.
- **Depends on:** 001, 004
- **Governed by:** C-01, C-06
- **Spec dir:** specs/005-agent-skills
- **Notes:** Owner choices of 2026-11-12 (D-2026-11-12-04). Targets v0.2.0.
  Specced the same day. Role views (D-2026-11-12-05) and partner
  extensions (D-2026-11-12-06; arch-governance replaced adrkit, D-2026-11-12-07)
  added the same day. Implemented on 2026-11-12 (feature 005; implementation
  record in specs/001-spec-status/tasks.md). v0.2.0 published 2026-11-12;
  recorded verified the same day after installing from the release archive.
  Submitted to the Spec Kit community catalog (github/spec-kit#5413).

### 013 — Close-gap skill [status: verified]

- **Description:** A sixth extension command, `speckit.spec-status.close-gap`,
  that works through items whose recorded status lags their evidence (for
  example a low recorded-verified percentage), one item and one proposed
  change at a time; plus a verification-gap section in `review` for the `pm`
  role.
- **Outcome:** A project with few recorded-verified items gets an ordered,
  evidence-cited path to close the gap, without any status recorded on the
  agent's say-so.
- **Scope (in):** the command, roles and reference updates, fixtures, install
  check for six skills.
- **Scope (out):** changes to the `spec` binary; applying changes without
  per-change approval or outside Spec Kit commands.
- **Depends on:** 012, 014
- **Governed by:** C-01, C-06
- **Spec dir:** specs/010-close-gap-skill
- **Notes:** Owner choice of 2026-11-14 (D-2026-11-14-01). Targets v0.3.0 with
  extension version 0.3.0.
  Specced on 2026-11-15 (feature 010): read-only gap breakdown by cause,
  then one approved change at a time; verification-gap section for pm.
  Implemented on 2026-11-15 (PR #62, spec in #60): extension 0.3.0 with six
  skills. Not verified until 014 is recorded verified (C-07) and the v0.3.0
  release checks pass.
  Verified on 2026-11-21 with owner approval: v0.3.0 published 2026-11-15
  (release run 43665689370) and its post-release checks passed (latest
  lookup, README install, `go install @latest`, extension zip with six
  skills); 014 recorded verified the same day, so C-07 holds.

### 019 — Release archives for linux/arm64 and darwin/amd64 [status: verified]

- **Description:** Two more release archives, `linux/arm64` and `darwin/amd64`,
  built `CGO_ENABLED=0`, covered by the checksums file, and each smoke-tested
  on a native runner (`ubuntu-24.04-arm`, `macos-15-intel`); pull-request CI
  runs the full test suite on both.
- **Outcome:** Arm64 Linux images (for example Chalkeus's tools image) and
  Intel Mac users get a verified `spec` binary instead of building from source.
- **Scope (in):** release build loop, smoke matrix and notes, CI test matrix,
  install docs and agent-prompt platform mapping, release-engineering contracts.
- **Scope (out):** Windows (020); any CLI, JSON or library change.
- **Depends on:** 004
- **Governed by:** C-06
- **Spec dir:** specs/014-more-release-platforms
- **Notes:** Issue #82. Owner choice of 2026-11-24 (D-2026-11-24-01). Targets
  v0.4.1, a patch release.
  Implemented on 2026-11-24 as feature 014 (spec PR #84, implementation PR
  #85): four release archives, each smoke-tested on its own native runner, and
  CI on the same four runners. No CLI, JSON or library change.
  Verified on 2026-11-25 with owner approval: v0.4.1 published 2026-11-24
  (release run 45421265401) with four passing smoke jobs, each `spec version`
  showing its own `target:`; post-release checks passed (latest lookup, all
  checksums, README install, linux/arm64 binary in an aarch64 container,
  `go install @latest`, extension zip with six skills). The darwin/amd64
  binary was not run on the development Mac (no Rosetta); its native evidence
  is the `macos-15-intel` CI leg and smoke job. Issue #82 closed.

### 020 — Windows support (amd64, arm64) [status: verified]

- **Description:** `spec` and `pkg/status` on Windows: a Windows implementation
  of the root-confined, no-follow reads in `internal/safeio` (reparse points and
  junctions rejected, alternate data streams, reserved device names and other
  Windows path forms refused), the full test suite on `windows-latest` and
  `windows-11-arm`, and `.zip` release archives with `spec.exe`, each
  smoke-tested natively.
- **Outcome:** Windows users get the same read-only report, with the same safety
  guarantees, as on Linux and macOS.
- **Scope (in):** safeio Windows open and path rules, CLI terminal and width
  behavior on Windows, test portability (skips for Unix-only tests, LF line
  endings for fixtures), CI and release jobs, PowerShell install docs.
- **Scope (out):** a Windows installer or package manager (006); signing.
- **Depends on:** 001, 019
- **Governed by:** C-02, C-03, C-06
- **Spec dir:** specs/015-windows-support
- **Notes:** Owner choice of 2026-11-24 (D-2026-11-24-01). Targets v0.5.0, a
  minor release. ~~Today a Windows build compiles but every read returns
  CodeUnsupported (`internal/safeio/open_other.go`).~~ (Resolved by feature
  015.)
  Implemented on 2026-12-02 as feature 015 (spec PR #89, implementation PR
  #90): `internal/safeio/open_windows.go` refuses every reparse point, uses
  volume serial and file index as identity, and holds the parent handle chain
  without delete sharing during a read; Windows path hazards (`:`, reserved
  device names, trailing dot or space, 8.3 short names) are refused on every
  platform, a pre-1.0 behavior change; Windows CI legs on `windows-latest` and
  `windows-11-arm`; `.zip` archives with `spec.exe`. Linux and macOS output is
  byte-identical to v0.4.1 on all 43 fixture roots.
  Verified on 2026-12-02 with owner approval: v0.5.0 published 2026-12-02
  (release run 46913970726) with six passing archive smoke jobs; the Windows
  jobs (143579127718, 143579127785) showed `target: windows/amd64` and
  `target: windows/arm64`, release build at the tagged commit. Post-release
  checks passed (latest lookup 0.5.0, README install release build,
  `go install @latest` v0.5.0 module build, extension 0.5.0 from the release
  URL with six skills). No Windows machine was used outside CI; the native
  evidence is the CI legs and smoke jobs.

### 021 — Issues-to-roadmap skill [status: verified]

- **Description:** A seventh extension command, `speckit.spec-status.issues`,
  that reconciles a project's GitHub issues with the roadmap in both
  directions so the roadmap can be rebalanced against current work. The skill
  (never the `spec` binary) reads issues through the GitHub MCP server's
  `list_issues` when available, else `gh issue list`.
  - **Link record:** an issue is linked to an item only when the item's notes
    name it in the form `Issue #N`; the roadmap is the authoritative record.
    A back-pointer on the issue (a comment, or a tracking issue's body line
    "Tracked in roadmap item NNN") is optional, written only with approval,
    and counts only as a suggestion until the roadmap records the link. A
    title resemblance is at most a suggested match, confirmed by the owner.
  - **Issues → roadmap:** reports issues no item links (outside the roadmap);
    open issues whose item is recorded `verified`; ~~items citing closed
    issues;~~ active items not recorded `verified` that cite a closed or
    missing issue (clarified 2026-12-02, debrief F3); open issues whose item is `deferred` or `abandoned`; and issues
    whose item is blocked (from `spec status`). Each gets one proposed
    resolution: add an item and link the issue, link it to an existing item,
    record it under an item's Scope (out) with a closing comment, close with
    release evidence, revive or retire an item, or record a dependency.
  - **Roadmap → issues:** active items with no linked issue, limited to the
    statuses the owner chooses (for example `planned`, `in-progress`), may get
    a tracking issue built from the entry, whose number is then recorded in
    the item's notes. Opening an issue is outward-facing: one approval each.
  - **Rebalancing:** order still comes from the roadmap's dependencies and
    statuses. Issues add facts beside an item (linked open issues, labels,
    age), never a priority score or date; any reordering is a proposed change
    through `/speckit.roadmap.write`. On disagreement the roadmap stands until
    the owner changes it; closing an issue never makes an item `implemented`
    or `verified`.
  - **Extensions:** when asked, recommends issue extensions: first-party
    (`github`, `bug`) named as such, and community ones found with
    `specify extension search` (the user's configured catalog), flagged as not
    code-reviewed by Spec Kit maintainers.
- **Outcome:** Every open issue is either linked to a roadmap item or
  explicitly out of scope, every active item can be traced to its issue, and
  the roadmap is brought back in line with current work one approved change
  at a time; a reconciled issue is not reported again.
- **Scope (in):** the command; the `Issue #N` reference form, documented for
  roadmap notes; both directions, the reconciliation groups and their
  resolutions; optional back-pointers and tracking issues with per-change
  approval; extension recommendations with the trust warning; partner
  detection from `.specify/extensions/.registry`; example projects using
  recorded issue lists; install check for seven skills.
- **Scope (out):** any network access or GitHub reading in the `spec` binary or
  `pkg/status` (C-02); opening, closing, commenting on, editing or labeling
  issues, or installing extensions, without per-change approval; creating
  issues from tasks (the first-party `github` extension's `taskstoissues`, a
  separate tool); issue trackers other than GitHub; priorities, estimates or
  dates inferred from issues (no inferred quarters).
- **Depends on:** 012, 013
- **Governed by:** C-01, C-06
- **Spec dir:** specs/016-issues-roadmap-skill
- **Notes:** Owner choices of 2026-12-02 (D-2026-12-02-01). Targets a release
  after 020 (v0.5.x or v0.6.0) with extension version to match. The official
  `github` extension is independent: 021 neither requires it nor suggests its
  `taskstoissues` step.
  Implemented on 2026-12-02 as feature 016 (spec PR #92, implementation PR
  #93): seventh extension command `speckit.spec-status.issues`, extension
  0.6.0. Issue sources: the GitHub MCP server, else `gh`, or a recorded list
  (`from <file>`, which never contacts GitHub). A bare `#N` is ignored
  (roadmaps use it for pull requests); `issue #N` in another case is only a
  possible link. `Issue #N` under an item's Scope (out) is an out-of-scope
  record, not a link, so a ruled-out issue is not reported again (debrief F1,
  `specs/016-issues-roadmap-skill/roadmap-reviews/debrief-20261202-211943.md`,
  fixed in #93). The no-issue direction is opt-in with `track <statuses>`
  (default none; debrief F5). No change to `spec` or `pkg/status`: all
  fixture output byte-identical. v0.6.0 tagged; release run 46975380937
  passed. Not verified until v0.6.0 is published and its post-release checks
  pass.
  Verified on 2026-12-04: v0.6.0 published 2026-12-02 (release run
  46975380937); post-release checks passed (latest-release lookup, checksums,
  release build at the tagged commit, `go install …@latest`, extension
  installed from the release URL with seven skills). Owner approval
  2026-12-04.

### 022 — Nested lists in descriptive fields [status: verified]

- **Description:** `Description`, `Outcome` and `Scope (in)` values written as
  a nested bullet list are read into the field's value instead of being
  dropped silently. Today a field with no text on its line followed by a
  nested list comes back `null`, and a field with text on its line keeps only
  that text, with no diagnostic in either case.
- **Outcome:** Every nested list under a descriptive field reaches the JSON
  and library value, and any other nested content that is not read is named
  by a diagnostic; no descriptive text is lost silently.
- **Scope (in):** tight and loose nested lists (any supported depth, `-`,
  `*`, `+` or ordered markers) under `Description`, `Outcome` and
  `Scope (in)`: one line per bullet, joined with newlines, markers kept, two
  spaces per extra nesting level, wrapped text within a bullet joined with
  spaces, text on the field line first; a new warning diagnostic at the line
  of any other nested block (paragraph after a blank line, quote, fence,
  table, HTML) under those fields, whose content is not read; grammar,
  diagnostics contract and docs updated; hand-counted fixtures for both
  shapes; release as a patch.
- **Scope (out):** reading paragraphs, quotes, tables or code under a field as
  value text; any change to `Depends on`, `Spec dir` or `superseded-by`
  (lists there stay fatal); new JSON fields or a schema version change;
  descriptive extension fields (`Scope (out)`, `Notes`, `Governed by`,
  `Addresses`), which are not reported as values.
- **Depends on:** 001
- **Governed by:** C-01, C-03, C-05, C-08
- **Spec dir:** specs/017-descriptive-field-lists
- **Notes:** Reported in Issue #95 (2026-12-04): on one real roadmap 15 of 23
  issue-skill tracking drafts had an empty Outcome or Scope (in). This
  repository's own entry 021 loses its Description sub-bullets. Owner choices
  of 2026-12-04 (D-2026-12-04-01): keep list lines with newlines; warn on,
  and do not read, other nested blocks. No conformance `expected.json` uses
  the affected shape. Targets v0.6.1.
  Implemented as feature 017 (spec PR #97, implementation PR #98, merged
  2026-12-04; Issue #95 closed by #98). Besides the listed blocks, an empty
  list marker, a thematic break or setext underline inside a nested item, and
  visible text after a comment's `-->` are also reported; as in CommonMark, an
  ordered marker other than 1, or an empty marker, directly after text
  continues the text (debrief F2). Two local `/code-review` rounds found and
  fixed 6 and 8 cases, each with a regression test; each round found new
  contrived layouts, so further ones may exist. Doomer review returned no
  findings (service: `agent_assessment_required`, `full_review_disabled`). A
  bullet indented one space after a field is a sibling of the field, not
  nested, and is ignored as before; listed in `docs/limits.md` (debrief F4).
  Verified on 2026-12-04: v0.6.1 published (release run 47372069753);
  post-release checks passed (latest-release lookup, checksum, release build at
  054b828, `go install …@latest`, extension 0.6.1 with seven skills, Issue
  #95's example correct on the release binary). Owner approval 2026-12-04.
  Debrief: `specs/017-descriptive-field-lists/roadmap-reviews/debrief-20261204-162000.md`.

### Future

### 005 — Phase-two write-back [status: deferred]

- **Description:** TASK-22: optional extension-mediated mutation of roadmap
  statuses, with per-ID, per-change, per-path owner approval and persisted reread.
- **Outcome:** _to be defined_
- **Scope (in):** _to be defined_
- **Depends on:** 002
- **Governed by:** C-06
- **Notes:** Needs separate scope approval and a stable core contract;
  `specs/001-spec-status/phase2.md` records the boundary.

### 006 — Deferred products [status: deferred]

- **Description:** TASK-23: dashboards, trends, notifications, digests,
  multi-repo aggregation, package-manager channels.
- **Outcome:** _to be defined_
- **Scope (in):** _to be defined_
- **Depends on:** none
- **Governed by:** C-02
- **Notes:** Listed so the ideas are not lost; listing them is not a commitment.

## Open Questions

- ~~**Q1 —** Which roadmaps besides this one are approved dogfood inputs
  (DC-08)?~~ Resolved 2026-11-07: this repository and speckit-roadmap v0.1.0.
- ~~**Q2 —** Which lifecycle-file matrix and blocked-count policy should be
  ratified (DC-03)?~~ Resolved 2026-11-07: see C-07.
- ~~**Q3 —** Initial targets: linux/amd64 + darwin/arm64 only, and on which
  runners (DC-07)?~~ Resolved 2026-11-11 (D-2026-11-11-02): linux/amd64 and
  darwin/arm64, each advertised after a real runner proves it.
- ~~**Q4 —** License, security disclosure route, and support window (DC-08 /
  004).~~ Resolved 2026-11-11 (D-2026-11-11-02, D-2026-11-11-03): Apache-2.0,
  GitHub private vulnerability reporting, latest release only.
- **Q5 —** Should the speckit-roadmap annotated dependency style
  (`003-brief (verified)`) gain any further support, or stay a visible
  SS_DEPENDENCY_MALFORMED finding? Deferred past v0.1.0 on 2026-11-12 (D-2026-11-12-01);
  the visible finding stays.

- ~~**Q6 —** For 008: command names and flags, default mode, how a template
  version is identified, feature-folder and checkbox rules, inventory JSON
  schema and exit codes, and whether it ships in v1.~~ Resolved 2026-11-12 (D-2026-11-12-08).

## Cross-Cutting Notes

- This roadmap is read by this repository's own `spec status`; keep `Depends on`
  lists as bare three-digit IDs.
- Grouping headings (`### Core`) are allowed; item headings must keep the
  `### NNN — Title [status: token]` shape.

---

**Version**: 1.10.1 | **Ratified**: 2026-11-07 | **Last Amended**: 2026-12-04
