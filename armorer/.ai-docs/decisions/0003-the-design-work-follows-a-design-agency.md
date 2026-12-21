<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0003. The design work follows the roles of a design agency on the Double Diamond, is judged on renders by a crit and an independent visual critic, and holds to OKLCH, WCAG 3 and contrast by APCA

- Status: Accepted
- Date: <YYYY-MM-DD>
- Area: `design`
- Decided by: user

## Context

- The project designs what people see and use, and the harness of ADR 0001 holds its
  code. Its owner asked for the whole workflow of a leading design agency in the same
  structure, so that design is held to the bar the code is held to.
- It changes two lines of ADR 0001 and wins on them: "Each skill acts as a role of a large
  engineering company" holds the roles of a leading design agency too; and "at the full
  level the two critics of `/revisiona` read the work" holds for code, while work that is
  seen is read at the full level by the critics of `/direzione-critica`.

## Drivers

1. Measured, not assumed (principle 18): a quality of form is claimed only from what can
   be checked, a render or a test.
2. Fail loud (principle 11): the author never approves its own work.
3. Single source of truth (principle 9): every value of design lives in one place.
4. Essential only (principle 10): the roles the work needs, and no more.

Constraints of the user: ADR 0001 holds whole; colour in OKLCH; accessibility by WCAG 3,
with contrast by APCA, not by WCAG 2.2.

## Options

| Option | Checked on renders | Author never judges alone | One source of design | Essential |
| --- | --- | --- | --- | --- |
| Status quo: the code skills only, design decided inside `/progetta` | no bar of the code skills looks at form (sure) | the critic of code judges form with no rubric for it (sure) | values live where each change puts them (inferred) | nothing more to keep |
| One skill for all of design | when that skill asks (inferred) | one critic, with one rubric for strategy, identity, system, words and accessibility (inferred) | possible | one skill, one long bar |
| The roles of an agency on the Double Diamond, a crit, and a visual critic that looks before it reads | every claim at a render (principle 19) | a visual critic with an empty context, its first look before the rationale | tokens as data, the code generated from them | nine skills and three docs to keep |
| A lean layer: brief, system, experience and the crit, with routes, identity, research and words as modes of them | every claim at a render | the visual critic, as in the third option | tokens as data | four skills and three docs; fewer seams between them |

## Decision

- Chosen: the third option (the user decided: the user said yes to the nine roles
  proposed on 2026-12-19, and asked for them in a whole copy of the harness).
  - Nine roles, each a skill: `/ricerca-analizza`, `/strategia-definisci`,
    `/direzione-esplora`, `/brand-disegna`, `/sistema-progetta`, `/ux-progetta`,
    `/copy-scrive`, `/a11y-analizza` and `/direzione-critica`, in the engagement of
    `.ai-docs/agency.md`, before the change skills of ADR 0001.
  - Work that is seen is judged on renders by `.ai-docs/crit.md`, and its critic is
    `.claude/agents/critic-visivo.md`, which looks before it reads; principles 19 to 21
    bind it.
  - Colour in OKLCH; accessibility by WCAG 3 at a dated version the project pins; contrast
    by APCA at the version and level the project pins (`.ai-docs/craft.md`).
- Why it wins: it alone checks form on renders and has it judged by a reader that did not
  make it, with a rubric for each kind of work. It loses on essential, by nine skills and
  three docs; accepted by the user, who asked for the whole agency.
- Details: `.ai-docs/agency.md`, `.ai-docs/craft.md`, `.ai-docs/crit.md`,
  `.ai-docs/skills.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | checked on renders | no skill of ADR 0001 renders or judges form | the project showed nothing to people |
| One skill for all of design | the author never judges alone, by one rubric | strategy, identity, systems, words and accessibility are judged by different questions | the project had one kind of design work only |
| A lean layer | the request of the user | the user asked for every role of an agency; four skills would mix the bars of strategy, identity, research and words | a project showed that the roles of research, identity or words go unused |
| WCAG 2.2 and its contrast ratio | the constraint of the user | the user chose WCAG 3 and APCA | the user chose it |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The work comes out ordinary, at the average taste of a model | level references, the defaults held suspect, the swap test, each route chosen by the user (`.ai-docs/crit.md`) | a hope, until the crits and the escapes show otherwise; what the crit misses, `/direzione-critica eval` measures, once the project has a case |
| Routes explored by one model converge on one idea | three territories from different levers, explored apart (`.ai-docs/agency.md`) | the side-by-side comparison of each report, judged by the visual critic |
| A render differs from what ships on a platform | renders made by the project's own command, from its code, at each scale factor | the reference images, in CI |
| WCAG 3 is a Working Draft: nine of its values read "@@ ... to be determined", the measure of contrast among them ("@@[contrast measure to be determined]"), and its model of conformance is open (Working Draft of 10 September 2026 and Editor's Draft of 9 December 2026, read on 2026-12-19) | WCAG 3 pinned by its date; APCA by the choice of the user, not by the standard; each other open value set by the user with its source in `.ai-docs/topics/design.md`; requirements reported one by one, never a level of conformance | a hope; `/a11y-analizza` reads the pinned version at its origin |
| The licence of `apca-w3` covers web content only, forbids changes to its code but a port, asks each release to use its most recent version, gives Myndex Research an audit of a commercial integration, and revokes the use of a file removed from its repository (its `LICENSE.md`, read on 2026-12-19), so a project that is not web content may not be covered | the user checks the licence for the use of the project before it ships APCA, a "To decide" of `/strategia-definisci` and `/a11y-analizza` until then; where it does not cover the use, a written licence or another method, by an ADR of the user; where it does, the pin moved to each new release before a release of the project | none: a legal question, for the user |

## Confirmation

- In each project: the contrast of every pair computed from the tokens in a unit test, a
  reference image of each state in each theme, the generated tokens checked byte for
  byte, and the accessibility interface read in a test; they fail when the code leaves the
  system. The crit itself is held by words, and measured by `/direzione-critica eval` once
  the project has a case (`.ai-docs/evals/README.md`).

## Critique

- `PENDING`: no critic read this ADR in the project yet.

## Consequences

- Every design run renders its work and is judged on its renders; the harness keeps nine
  more skills, three more docs and a second critic.

## Revisit when

- WCAG 3 names its method of contrast; the licence of APCA changes; the user asks.
