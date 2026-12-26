<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0141. A rule of use has one home, outside: the description of its one thing, or the page that joins several

- Status: Accepted
- Date: 2026-12-25
- Area: `docs/`
- Decided by: the manager session on the user's delegation; a two-way door, which the user can still change on seeing it

## Context

- Armorer had 271 rules of use. Of these, 104 stood in `.ai-docs/` alone, which its reader does not have, and 45 more only in part outside. `README.md` repeated 25 descriptions word for word (`.ai-docs/reports/plans/2026-12-25-usage-rules.md`).
- The reader is a person or an agent who has the package and nothing else.
- The analysis, its drafts and their trials: `.ai-docs/reports/designs/2026-12-25-usage-rules-structure.md`.

## Drivers

1. One home, from principle 9: two texts of one rule part from each other.
2. A test that holds what a sentence takes from the data, from principles 4 and 11.
3. Few steps to the rule, from the design characteristic "the reader needs to find the result".
4. The cost to change it, from principles 10 and 17.

## Options

| Option | One home | A test that holds it | Steps, for a slide | Cost to change |
| --- | --- | --- | --- | --- |
| Status quo: `.ai-docs/`, `README.md`, descriptions | no: 25 repeats, measured | names and links of `README.md` | no way to a slide | - |
| A. All in the data | yes, but the 193 rules that join several things go in a group that one must guess | names and values; no table and no example fits a description | a text of 8,610 words, tried | high: 193 rules in strings of JSON |
| B. One text | yes, but the 74 rules of one thing stay in descriptions | as C | 1 file of 9,815 words, computed | low |
| C. By kind of rule (chosen) | yes: 74 in descriptions, 193 in pages and `README.md` | 24 of 30 seeded faults | 4 files, 3,958 words, computed | low |
| D. A web platform | yes | its own, to write | 1 address | high: a site and a tool to keep |

## Decision

- **A rule on one thing stands in its description.** It says when to take that thing, or what to take in its place.
- **A rule that joins several stands in a page of `docs/`,** or in `README.md` when it leads to the pages. A page is for what one makes, or for one subject.
- **Any other place links to it.** `.ai-docs/` keeps the reason, the rejected options and a pointer.
- `tokens/generated/roles.md` is a copy of the descriptions of the roles of colour, generated, so it is no second home.
- Why it wins: B ties on the first two drivers, and C gives who reads a file whole 2.5 times fewer words. It loses on having two kinds of home, so one must know which. One question tells them apart: is the rule about one token, one style or one member? Then its description. It was close, and B is C with its pages joined.
- Details: `.ai-docs/code/docs.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | the 25 repeats | never |
| A | driver 2 | the draft generated from the data | programs were the main readers |
| B | driver 3 | the words of each, counted | the whole were little more than what one work needs |
| D | driver 4 | the study of the platforms, in the plan | readers outside had no repository |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A rule is said twice, in new words | each increment is read rule by rule against the list of homes | none, a hope: it happened in the drafts, and again in this increment |
| New rules go on being written inside | two lines proposed for `CLAUDE.md` and `/implementa`, which wait for the user | none, a hope |
| A page names a token that is gone | the names, the links and the values are read from the data | `docs/docs_test.go`, on seeded faults |

## Confirmation

- `docs/docs_test.go`: each name is a token, each link is there, `README.md` leads to each page. The same words in two homes: a test that comes with increment 1c. Whether a rule stands in the right home: none, a review reads it.

## Critique

- `.ai-docs/reports/reviews/2026-12-25-implementation-usage-rules-colour.md`, findings 6 and 9.

## Consequences

- `README.md` loses its sections to the pages, one increment at a time.
- The name of a page or of a heading may change until 1.0.0; from then a moved page leaves a pointer.

## Revisit when

- Readers outside have no repository, or the pages for one work are nearly the whole.
