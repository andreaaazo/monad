<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0161. The gap inside a control is `space.within-control`, and no member of a result repeats its parent

- Status: Accepted. Its names are confirmed, 2026-12-31, by the manager session on the user's delegation (ADR 0172)
- Date: 2026-12-30
- Area: `design`
- Decided by: the manager session, on the user's delegation of 2026-12-30; the user confirms the names before 1.0.0

## Context

- From 1.0.0 a published name is a one-way door (ADR 0011). `.ai-docs/reports/reviews/2026-12-30-published-names.md`, findings 7 and 11, read every name as who has the package alone does, and found four that say something else or nothing.
- `space.within-small` says a size in a family that says a use. Beside `space.within` it reads as the tight one of two, and `docs/space.md` forbids to choose a gap by how airy a page should look.
- In a result, `words.words` and the `mark` of one of the `marks` repeat the name of what holds them, and a mark has `full` and `mark` where a condition and `when` have `long` and `short` for the same two forms.
- **This ADR wins on the names alone of two others,** whose values, uses and rules hold: `space.within-small` in ADRs 0150 and 0143, and `words` for the two words of a direction in ADR 0118. ADR 0116, of the user, names the group `words` and nothing in it, and stays whole.

## Drivers

1. Who has the package alone takes the right name by reading it (principle 3, and the reader of the review).
2. A name changes for free only until 1.0.0 (principle 17), and nobody uses the package yet.
3. One pattern for one thing (principle 13).

## Options

For the distance:

| Option | Read right | One pattern | Cost |
| --- | --- | --- | --- |
| Status quo: `space.within-small` | no: a size, beside four uses | no | none |
| **`space.within-control`** (chosen) | yes: within a control, as `within` is within a thing | yes: what stands on the other side, as `next`, `group`, `part` | one name |
| `space.control` | no: read as the gap between two controls, and two buttons would stand 7 px apart | yes | one name |

For a result:

| Option | Read right | One pattern | Cost |
| --- | --- | --- | --- |
| Status quo: `words.words`, `full` and `mark` | no: `words` inside `words`, a `mark` inside a mark | no: two pairs of names for a long and a short form | none |
| **`words.direction`, `long` and `short`** (chosen) | yes | yes | three names |
| `words.direction` alone | in part | no | one name |

## Decision

- Chosen: `space.within-control`, `--space-within-control` in the style sheet; in a result `words.direction`, and `long` and `short` in each of the `marks`. No old name stays beside them: nothing is released, and no program reads them.
- The description of the distance says where it ends: "From the edge of a control to its words, take space.within".
- **Same name, other rule:** the `long` of a condition ends a sentence and has no full stop, while that of a mark ends none and may have one, as "Dec.". The reader knows them apart by their place.
- Why it wins: it meets the three drivers. It loses only on its cost, which is a revert until 1.0.0.
- Details: `.ai-docs/topics/design/space.md`, `.ai-docs/code/results.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | drivers 1 and 3 | findings 7 and 11 of the review | the names were released |
| `space.control` | driver 1 | critic B of the review proposed it, then withdrew it | the family named what stands on this side of the gap |
| `words.direction` alone | driver 3 | a mark keeps its own pair | a mark had a form that a condition has not |
| `positions` for `marks`, `split` for `outcomes` | driver 1 | a value stands at a mark and is no position; who has a yes and a no is sent to `answers` by the description of `outcomes` | none seen |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A rule tied to the name `long` follows it to a mark | the rule asks for the place | `TestSchemaAndReaderAgreeOnEveryBrokenMember`, which failed on it, and the case "a mark that ends with a full stop" of `testdata/taken.jsonl` |
| An old name stays somewhere | the grammar of the names refuses `space.within-small`, the changelog test wants it under "Removed", and both the schema and the reader refuse a member that they do not know | `TestRoleNamesFollowTheGrammar`, `TestNewestReleaseSaysWhichNamesStand` |

## Confirmation

- The tests above, and `TestTheDistanceOfAControlSendsToTheOneOfItsEdge` for the sentence of the description.

## Critique

- `.ai-docs/reports/reviews/2026-12-30-names-before-one.md`, by two critics with an empty context, one for each half of the checklist. Neither found a fault in the four names of this ADR.
- Its strongest finding is on a class renamed in the same change: `.claim`, in the page to copy of `docs/web.md`, was also the row of the claim in the slide, the cover and the sheet. It is now `.claim-box`, and `TestThePagesToCopyShareNoClassOfTheirOwn` holds that no two pages share one.
- The runner-up, `words.direction` alone, was argued again: it costs one name in place of three, and gives `long` one rule on its full stop. It still loses on driver 3.

## Consequences

- A result written before this change is refused at its old member, "leave it out": the refusal does not say the new name, and the changelog does. No program of ours keeps one outside the repository.

## Revisit when

- The user reads the table of the names before 1.0.0, and changes one.
