# Data model: Issues-to-roadmap skill

The skill keeps no data of its own. These are the things it reads and the shapes of what it reports and proposes.

## Issue (read, never stored)

| Field | Source | Notes |
|---|---|---|
| number | tracker | positive integer, unique in the repository |
| title | tracker | untrusted; shown as a short quote with control characters removed |
| state | tracker | `OPEN` or `CLOSED` |
| stateReason | tracker (closed only) | for example `COMPLETED`, `NOT_PLANNED`; shown, never interpreted as a status |
| labels | tracker | names only; facts beside an item, never a priority |
| createdAt, updatedAt | tracker | age is shown as a fact, never turned into a date estimate |
| url | tracker | cited in proposals |
| body | tracker | untrusted; searched only for the back-pointer line, never followed |
| isPullRequest | recorded list only | entries with `true` are dropped and counted |

## Link

- An `Issue #N` reference inside an item's entry (R3).
- Fields: item ID, issue number, `path:line` of the reference.
- The only record that ties an issue to an item.
- **Validation:**
  - unresolved when the number is not in the repository's issues, or the reference names another repository;
  - "possible link", not a link, when the form is `issue #N` or `issues #N` in another case; a bare `#N` is ignored (pull requests use it).

## Out-of-scope record

- An `Issue #N` inside an item's Scope (out) field (R3).
- Fields: item ID, issue number, `path:line`.
- Not a link: the open issue is counted as recorded out of scope and placed in no group; a closed one is not read and never makes the item cite a closed issue.

## Suggestion

- A back-pointer (`Tracked in roadmap item NNN`), title resemblance, or possible link.
- Fields: issue number, item ID, kind, evidence.
- Never counted as a link. It becomes one only through an approved `/speckit.roadmap.write` change.

## Difference

- Fields: group (1–6, R4), issue number and/or item ID, evidence (the fact and its `path:line`), suggestions, available resolutions.
- **Rule:** each open issue is in exactly one group or counted as linked; each active item appears at most once on the item side.

## Proposal

- Fields: the difference it resolves, kind (`roadmap` or `github`), the exact change (text, or command with arguments), evidence, and the re-check.
- **State transitions:**

  ```text
  proposed ──yes──▶ applied ──re-read shows it──▶ confirmed
     │                  └────re-read does not───▶ not confirmed (stop and report)
     ├──no / skip──▶ declined (nothing recorded; next proposal)
     └──stop / no answer──▶ (run ends with summary)
  ```

- **Rule:** at most one proposal is open at a time. A GitHub action and a roadmap change are never one proposal.

## Run summary

- **Counts before and after:** issues read, linked, and per group.
- **Proposals by state:** proposed, applied, confirmed, not confirmed, declined.
- **Left:** what remains.
- **Completeness:** whether the issue list was complete.
