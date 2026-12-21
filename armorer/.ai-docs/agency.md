<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The agency

How the design skills work together as a leading design agency would (ADR 0003): the
engagement, the brief, the idea, the routes, the presentation and the sign-offs. What each
role does is in `.ai-docs/skills.md`; the standards of the craft are in
`.ai-docs/craft.md`, and how work is judged in `.ai-docs/crit.md`.

## The engagement

- The work moves through the four phases of the Double Diamond of the Design Council:
  Discover, Define, Develop, Deliver (read on its page on 2026-12-19). It diverges to
  find, converges to decide, twice: first on the problem, then on the solution.
  - Discover: `/ricerca-analizza`, the users, their tasks and the landscape of the
    category.
  - Define: `/strategia-definisci`, the creative brief the user signs off.
  - Develop: `/direzione-esplora`, then `/brand-disegna`, `/sistema-progetta`,
    `/ux-progetta` and `/copy-scrive`.
  - Deliver: the chosen design tested with people at small scale, by
    `/ricerca-analizza plan` and then `synthesis`; then `/progetta`, `/implementa`,
    `/direzione-critica` on what is built, `/a11y-analizza`, `/revisiona`, `/consegna`.
- After the delivery the system lives, as a product of its own:
  - each product that uses it brings needs, and each goes back through
    `/sistema-progetta` by the model of contribution the system publishes (who proposes,
    who judges, who builds), never as a local copy;
  - it evolves by versions, each with its changelog and its deprecations;
  - the success criteria of the brief are measured when the brief says, by
    `/ricerca-analizza`, and the health of the system by counts the project can take: the
    share of screens built from its components, the copies made around it, the versions
    its products run.
- A phase may be skipped only when its question is already answered, by a report or an
  ADR the next skill names; a skipped question is said, never assumed.

## The brief

- The request of the user is a hypothesis: the brief traces it back to the problem it
  stands for, the people it serves and what changes if it succeeds.
- The creative brief is the contract of the work. It holds the problem, the audience and
  their insight, the single proposition, the positioning, the platform of the brand and
  its architecture, the organizing idea, the principles of the product, the accessibility
  target, the success criteria, the level references, the mandatories, the deliverables
  and the non-goals.
- Every later skill judges its work by the brief the user signed off, and a change of the
  brief is a new brief, signed off again.

## Insight and idea

- An insight is a truth about people that is not obvious, has its evidence, and changes
  what the work should do. A fact everyone knows is not an insight; an insight with no
  evidence is marked assumed, with the study that would test it.
- The idea is one line that organizes every choice of form, and that a stranger could
  repeat. A style, a mood or a list of adjectives is not an idea.
- Each deciding choice of form shows its chain: the fact it starts from, the reading of
  it, the form it suggests, the alternative it beat and the comparison that decided.

## Routes

- A route is one answer to the brief, carried by its own idea. The agency explores at
  least three, each from a different lever (a truth of the users, of the product, of its
  making, of its place, of a word), and each excludes the ground of the others: one
  extends what exists, one departs from it, one reframes the brief.
- Routes are explored apart: whoever explores one never sees the work of the others until
  each is grown, so they do not converge on the first idea that comes to everyone. Who
  steers says which route it explored itself, and the ranking of the visual critic stands
  beside its recommendation.
- Wide and small first: many quick versions of the deciding choice, at the size where
  masses and relations show and details do not. Only the strongest grow.
- A route is shown as a stylescape, one board of its elements in use (type, colour,
  shape, space, image, icons, stills of its motion, a sample of its voice), and as key
  applications at the size of use: a set of components, a real screen with real
  content, a moment of the brand.
- No route is shown that the agency would not ship: each one meets the accessibility
  target and can be built with what the project can license.

## Fidelity follows certainty

- The work stays as rough as its open questions: sketches while the problem moves,
  stylescapes while the route is chosen, key screens while the system takes shape, full
  fidelity once the decisions above it are signed off.
- Polishing what is not decided wastes the craft and hides the question; a rough answer
  to a settled question hides the quality.

## The presentation

- Each skill that ends on a choice presents its work as a studio presents to its
  client: the brief in one line and the insight first, then each option with its idea,
  the work in use at the size of use, what it gives and what it costs, and a
  recommendation with its reason.
- The rationale describes what the work does, written after the work, never a story
  invented to justify it.
- The user chooses with `AskUserQuestion`. A mix of two routes is a new route, designed
  again as a whole, never a collage of the two.

## Sign-offs

- The gates of the engagement are the yes of the user, each asked by its skill: the brief
  (`/strategia-definisci`), the route (`/direzione-esplora`), the identity
  (`/brand-disegna`), a name the work gives (`/copy-scrive`), the foundations of the
  system and each component before it is built (`/sistema-progetta`), the structure and
  the flows of an experience before its screens (`/ux-progetta`), and the release
  (`/consegna`, after `/a11y-analizza`).
- A sign-off that chooses among real alternatives gets its ADR in the same turn, with
  "Decided by: user", and its fact of today in `.ai-docs/topics/design.md`.
- The state of the engagement is one table, "Engagement" of
  `.ai-docs/topics/design.md`: the skill that asks a sign-off writes its row, with the
  date, the ADR and the report, and `/staff-pianifica` plans from it.
- Work that depends on an unsigned gate is a draft, and its report says so.

## The crit

- The agency judges its work often, on the work and never on its author, by
  `.ai-docs/crit.md`: the first look before any rationale, the level references, the
  rubrics, and what gives the work its character, kept through each round.

## What the agency never does

- A deceptive pattern: an interface that leads people to act against their own interest
  (a hidden cost, a forced step, a confusing refusal, a false urgency).
- A reference copied: a reference shows a level, never a form to take.
- A typeface, an image, an icon or a sound used without the license for that use.
- Work presented as better than it is: ordinary work is called ordinary, with what would
  raise it (principle 20).

The first three are blocking in a crit and in a review: "Gravity and the verdict" of
`.ai-docs/crit.md`, and "What is seen" of the checklist of `/revisiona`.

## Open points

- None.
