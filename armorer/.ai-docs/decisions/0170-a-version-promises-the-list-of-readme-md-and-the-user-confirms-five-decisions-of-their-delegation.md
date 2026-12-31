<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0170. A version promises the list of `README.md`, and the user confirms five decisions taken on their delegation

- Status: Accepted. ADR 0172 adds to its list, and closes the exception and the three sentences that it left open
- Date: 2026-12-31
- Area: `design`
- Decided by: user, 2026-12-31

## Context

- ADR 0162 proposed what a version promises and left the yes to the user, since the list changes two decisions of theirs. ADRs 0118, 0131, 0133, 0135 and 0150 were taken by the manager session on the user's delegation, and each waited for the same yes before 1.0.0 (principle 17).
- **With this yes ADR 0162 wins on one line of ADR 0011 and on one of ADR 0038.** Of ADR 0011: "a rename, a removal or a change of meaning is a major version" is of what the list holds, and of nothing else. Of ADR 0038: of "a name, an attribute, a layer or a member of the JSON is a published interface from 1.0.0" the layers `armorer.theme` and `armorer.context` are left out. All the rest of both stays, also that the rename itself is a major version.

## Drivers

1. A product knows what it can lean on, and we what we may still change (principle 17).
2. The least to keep for ever (principle 10).

## Options

| Option | A product can lean on it | We can still change the rest |
| --- | --- | --- |
| Status quo: ADR 0011 to the letter, each name | yes | no: 168 primitives, and files of ours |
| **The short list, all else named as outside** (chosen) | yes | yes |
| The list with no address of a file | what a file holds, and not where it stands | yes |

## Decision

- **The list is in force** (the user decided, 2026-12-31): "What a version promises" of `README.md`, which alone holds it, in the words that the user confirmed: choice 6 of `.ai-docs/reports/designs/2026-12-30-what-a-version-promises.md`. Not a word more enters without their yes.
- **Three names are final from 1.0.0** (the user decided, 2026-12-31): `color.surface.page`, `color.text.primary` and `color.text.display`. No old name can stand beside them, so one of them changes only with a break, as the list says.
- **Confirmed as they stand** (the user decided, 2026-12-31):

  | ADR | What the yes closes | What it leaves open |
  | --- | --- | --- |
  | 0118 | the contract of a result: its closed lists of words, its names, its required fields | the new names of ADR 0161 inside it; the closed list of the phrases (ADR 0152); the words that each piece writes |
  | 0131 | equal series take a hue only beside their marker and their name, once a signed chart needs it | its three costs, signed with that chart |
  | 0133 | the thirteen classes, with `.type-nameplate` for `.type-name` (ADR 0169) and three for a claim; the address `fonts/fonts.css` and the families it defines; the names of the font files are not promised | what a claim asks of the box around it, one-way by that ADR too, is not in the list: sentence 2 below |
  | 0135 | the form of a style in the views: flat, its ink by name, its two units, the `rem` of 16 px, its face by the name inside its file | **its exception to ADR 0011, a question for the user:** it meets "the old one works until the major version after it" of the list, which gets the exception if they say yes; the version of that file |
  | 0150 | a label stands a quarter of a line from its field, which changes the half line of ADR 0083, the user's | the name `space.within-control` (ADR 0161) |

- Why it wins: on both drivers. It loses nothing before 1.0.0, when each of these can still change.
- Details: `README.md`, "What a version promises"; `.ai-docs/code/tokens/old-names.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 2 | finding 2 of `.ai-docs/reports/reviews/2026-12-30-published-names.md` | a product read the primitives |
| No address in the list | driver 1 | a page links a file by its address: `docs/web.md` | a package gave the files by name |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The list and the files part: a layer, an attribute or a choice more | the list is read against them, both ways | the tests `TestAVersion…` of `docs/promise_test.go`; `TestTheReadmeNamesTheRolesThatCannotChangeTheirName` of `cmd/generate/` |
| A change breaks what the list holds, with no major version | the person who makes a release reads the list | a hope: no version exists, and no test compares two |
| A thing with no token, as an attribute, a member of the views or an address, changes and its old name cannot be kept | the ways of `.ai-docs/code/tokens/old-names.md`, "What is no token" | a hope: two of each was not tried |

## Confirmation

- The tests above. The words of the list have none: a review reads them.

## Critique

- `.ai-docs/reports/reviews/2026-12-31-names-and-promise.md`: ready with fixes. Its strongest finding: the list says less than ADRs 0011, 0099 and 0133 (findings 1 and 2), which the user alone can close.

## Consequences

- What the list does not name is outside, by its last part: `fonts/fonts.json` too, and `tokens/extensions.schema.json`, whose members ADR 0123 calls a one-way door. That ADR still waits for the user, and so do 0117, 0120, 0122, 0124, 0125, 0126, 0134, 0152, 0153, 0156, 0161 and 0163.
- **Three sentences wait for the user, before 1.0.0,** word for word in `.ai-docs/reports/reviews/2026-12-31-names-and-promise.md`, "To decide":
  1. which version another meaning, a new name and another value ask for. ADRs 0011 and 0099 hold for us all the same; without the sentence the list says less than we do;
  2. what a claim asks of the box around it (ADR 0133). The same;
  3. that in the files of the tokens an old name gives the value alone (ADR 0162, "Consequences"). **Without it "works" says more than we do,** from the first old name on.

## Revisit when

- A package is published: its names for the files take the place of the addresses, or stand beside them.
- The user answers on the exception of ADR 0135, or on the three sentences.
