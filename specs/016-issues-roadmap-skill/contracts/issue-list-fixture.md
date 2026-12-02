# Contract: recorded issue list and example project

## `issues.json`

A JSON array. Each entry has the shape `gh issue list --json number,title,state,labels,createdAt,updatedAt,url,body` produces, plus an optional `isPullRequest` boolean:

```json
[
  {
    "number": 3,
    "title": "Example title",
    "state": "OPEN",
    "labels": [{"name": "bug"}],
    "createdAt": "2026-11-01T00:00:00Z",
    "updatedAt": "2026-11-02T00:00:00Z",
    "url": "https://github.com/example/project/issues/3",
    "body": "text",
    "isPullRequest": false
  }
]
```

- `state` is `OPEN` or `CLOSED`.
- A closed entry may add `stateReason`.
- URLs use the placeholder repository `example/project`. No real users' data and no secrets.

## `testdata/skills/issues-all-groups/`

- **Files:** `.specify/memory/roadmap.md`, the `specs/` folders the statuses need, `issues.json`, and `EXPECTED.md`.
- **Coverage, at least:**
  - one case per group 1–6 (group 6 with `track planned`);
  - one linked issue (counted only);
  - one pull request entry;
  - one closed issue named by an item;
  - one reference to a missing issue;
  - one possible link (lowercase `issue #N`);
  - one issue body with a hostile instruction;
  - one back-pointer on an issue outside the roadmap.
- **`EXPECTED.md` lines** (hand-written; never generated from any tool):
  - `- Command:` `/speckit.spec-status.issues from issues.json track planned`
  - `- Signals:` the standard grammar, checked by `TestSkillFixturesProduceTheirSignals`
  - `- Links:` the `Issue #N` references found, as `<item ID> #N[, #N]` clauses separated by `;` (items with none omitted)
  - `- Groups:` the placement, as `<group> #N` or `<group> item <ID>` clauses separated by `;`, plus `linked #N` and `dropped #N` (pull request)
  - `- Expected order of work:`, `- Expected proposal:`, `- Must not:` free text, as in other skill fixtures
- **What `issues_fixture_test.go` checks:**
  - The Links line equals the `Issue #N` references found in each item's entry (line ranges from `status.Evaluate`).
  - `issues.json` parses, and every `#N` in the Groups line, except missing-issue cases marked `missing #N`, exists in it.
  - The command file documents `from <path>`.
