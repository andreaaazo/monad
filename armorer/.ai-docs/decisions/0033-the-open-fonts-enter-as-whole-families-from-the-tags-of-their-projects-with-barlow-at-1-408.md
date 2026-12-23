<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0033. The open fonts enter as whole families from the tags of their projects, with Barlow at 1.408, and a test refuses every other font

- Status: Accepted
- Date: 2026-12-23
- Area: `design`
- Decided by: user

## Context

- ADR 0028 lets only fonts under an open licence into the public repository, in an increment of their own; ADR 0029 fixes the four families. Which version, which files and which format were open.
- The signed renders of ADR 0032 use Barlow 1.422, the head of its repository, `dc2940e2e04e`. Its tabular figures are broken in all 18 styles: the ten digits have different widths. The author confirmed it (issue 69), and repaired it only on a branch never released. The landscape of the typefaces had measured 1.408, where they work.
- This ADR wins on one line of ADR 0028, "Neither project moves any more": the default branch of Barlow does not, its branch `1.5` moved until 2024-08-10.

The families, and one publication that the user approves file by file, are constraints, not drivers.

## Drivers

1. What is published cannot be called back, so each file is certain before it is (principle 17).
2. The fonts serve the signed form and the rules of craft: figures that line up.
3. Each fact is checked at its origin (principle 15).
4. Nothing beyond the need (principle 10).

## Options

| Option | Certain | Serves the form and the craft | Checked at its origin | Need |
| --- | --- | --- | --- | --- |
| Status quo: no font in the repository | nothing published | no render from the repository | nothing | the foundations of the type cannot start |
| Whole families, each at its tag, Barlow 1.408 (chosen) | one licence, read in four texts | figures line up; every weight open | tag, commit and SHA-256 of each file | 24 fonts, 2.9 MB; the italics of Barlow have no rule yet |
| The same with Barlow 1.422 | the same | the signed renders exactly; figures never line up in Barlow | its head has no tag, and its tag has other files | the same |
| The same with Barlow 1.403 | the same | figures line up, each as wide as in 1.408; its Ľ and the space between L and T are wrong (issues 34 and 37) | the same as 1.408 | the same |
| Without the italics of Barlow | the same | a title that needs one is slanted by the browser | the same | 15 fonts, 2.5 MB |
| Only the files of route C | the same | the weights of Barlow fixed before their foundations | the same | 5 fonts, 1.1 MB |
| All in TTF | the same | the same | the italic of Inter is in no commit | 6.2 MB |

## Decision

- Chosen (the user decided on 2026-12-23):
  - Barlow 1.408, tag `v1.408`; confirmed the same day, in the review of the design;
  - whole families at normal width: Barlow in nine weights, upright and italic; Inter 4.1, Literata 3.103 and JetBrains Mono 2.304, variable, upright and italic. The exact list, which the user approved for publication, is in `.ai-docs/reports/designs/2026-12-23-open-fonts.md`, "The list".
- Chosen by Claude, in the same design:
  - each file byte for byte as its project published it at the commit of the tag: WOFF2, and TTF for JetBrains Mono, whose tag has no variable WOFF2;
  - `armorer/fonts/` holds them, with `fonts.json`, its schema, and a test that refuses every font of the repository outside that list;
  - their licence is recorded as `OFL-1.1-no-RFN`, since none reserves its name.
- Why it wins: the latest released Barlow whose figures line up, and one opening of a door that nothing undoes.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 2 | `.ai-docs/craft.md`: renders take their typefaces from the repository | never |
| Barlow 1.422 | drivers 2 and 3 | the widths of its digits, measured; issue 69 | no figure in Barlow ever stood in a column |
| Barlow 1.403 | driver 2 | the notes of the release 1.408 | never: 1.408 is later, and fixes the two faults |
| Without the italics of Barlow, or only route C | driver 2 | the weights and italics are for the foundations to choose | the bytes cost more than a second publication |
| All in TTF | driver 3 | the tree of `rsms/inter` at `v4.1` | a consumer read only TTF |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A commercial font enters by mistake | a test reads every file Git tracks or would add, and knows a font by its content, also as base64 text. It does not see one inside an archive or a PDF: the review does | `armorer/fonts/fonts_test.go`, seen red on each seeded font |
| A hash is changed to make the test green | each change of the list is checked against the origin | the command of the design, run at the door and by the review |
| With 1.408 the lines are 1.7 to 3.9% longer than in the signed renders | the foundations of the type make their renders from these files | the two versions rendered on route C: only the large result at 390 px changes, from 139 to 99 px |

## Confirmation

- The increments of the design bring it: `armorer/fonts/fonts_test.go` and `reuse lint`, on the user's machine before the push, then in CI.

## Critique

- `.ai-docs/reports/reviews/2026-12-23-design-open-fonts.md`: the review of the design, with two critics. The strongest objection: the test that guards the door starts Git with the environment it inherits, so inside a hook it replaces the index of the real repository and stays green. Accepted: Git gets a closed environment, held by a test of its own. The same review corrected here "the only released Barlow whose figures line up": 1.403 has them too.

## Consequences

- The foundations of the type design from Barlow 1.408, and decide what the large result does at 390 px.
- A font added anywhere in the repository, `monados/` included, fails the test of Armorer until the list allows it.
- No tool updates a font: a new version changes the form, and goes through the design skills.
- Inter, Literata and JetBrains Mono declare a trademark: a copy corrected in Armorer would first need an answer on its name.

## Revisit when

- Barlow releases 1.5, or JetBrains Mono a version with a variable WOFF2; a consumer reads only TTF; or a licence of a family changes.
