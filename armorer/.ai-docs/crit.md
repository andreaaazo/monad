<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The crit

How work that is seen is judged (ADR 0003): a route, an identity, a system, a screen,
and what is built from them. The independent critique of `.ai-docs/critique.md` holds
for its levels, briefs, verdicts and counts; this says what is judged, and how.

## The first look

- Before any rationale, look at each render at its size of use, then write three lines:
  what it says, to whom, and what makes it different. Only then read the brief, the
  route and the notes of the author, and compare.
- What the first look did not see, the work does not say: a meaning that needs its
  rationale to be found is a finding.
- A visual critic gets the renders and the bar, never the rationale of the author before
  its first look is written (`.claude/agents/critic-visivo.md`).

## The level references

- The brief names, for each medium the project designs (a component, a screen, a type
  specimen, a mark, an icon set, a page of documentation), images of ordinary, good and
  excellent work, seen and kept with their origin, and where the jump between them lies
  (`/strategia-definisci`). They are kept in the one folder that "Level references" of
  `.ai-docs/topics/design.md` names, so that each crit looks at the same images.
- Work is judged against them in the same conditions of use: where it reaches the level
  the brief asks, and where it stays behind, by a visible element. No defect is not the
  same as excellence.

## The creative rubric

| Criterion | The question |
| --- | --- |
| Idea | Is there an idea one can name and repeat, in line with the brief, or only a style? |
| Distinctiveness | Could it be taken for a competitor, or for a default of "Default design" below? |
| Specificity | The swap test: with another name, another product or another category, would it hold the same? Then it is not specific (principle 20). |
| Fit | Does it speak to its audience and its category, with the personality of the brand? |
| Simplicity | Does each element serve? What is left to remove? |
| Coherence | Do colour, type, space, shape, icons, motion and words come from the same idea? |
| Craft | Does it hold against the level references, at the size of use, by `.ai-docs/craft.md`? |

- One judgment per criterion, at a precise place of a render. No average: a grave weak
  point is not made up by good ones.

## The system rubric

| Criterion | The question |
| --- | --- |
| Fidelity | Does every value come from a token, and does what is built match its design, token by token and state by state? |
| Completeness | Is every state of each component designed and rendered, in each theme, density and scale factor? |
| Generativity | Can a new screen be made from the system with no new rule? A one-off on one screen is a gap of the system. |
| Accessibility | Does each requirement of principle 21 have its proof, at the lowest level that can show it? |
| Behaviour | Keyboard, pointer, focus order, reduced motion, the longest content, the smallest window, the largest text. |
| Words | Do the words follow the voice, the terms and the rules of `/copy-scrive`? |

- Each row is PASS, FAIL, NOT SEEN with what would show it, or NOT APPLICABLE.

## Default design

The forms that come without thought. They are suspect, not forbidden: each one used has
its reason from the brief, written beside it (principle 20).

- Type: the system face of the platform, or the most common neutral sans, as the voice
  of a brand; capitals with wide tracking to look expensive; one weight everywhere, or
  many weights with no hierarchy.
- Colour: a palette made by lightening and darkening in a space whose steps do not look
  even; one saturated accent on everything; a gradient standing in for an idea; pure greys
  unrelated to the brand.
- Components: the look the toolkit ships with, left as it is; every surface a rounded
  card with a soft shadow; a primary action that looks like a secondary one; a disabled
  control as the only feedback.
- Layout: everything centred; the same space everywhere; a hero and three columns of
  features.
- Icons: a stock set mixed with drawn icons; an icon where a word is clearer.
- Motion: one duration and one easing for everything; fade and scale on every element.
- Identity: a letter in a circle or a shield; a swoosh, an orbit, a spark; the bulb, the
  gear, the rocket or the brain of the category.
- Words: "modern, clean, minimal, premium" as a direction; a promise any product could
  make.

## Character

- Before a fix, name what gives the work its character, and keep it. Each fix says what it
  improves and what it may worsen; after it, both versions are shown side by side, with
  whether the character held.
- Rounds of critique that remove every irregularity and leave a harmless page are a fault
  as grave as a defect.

## Gravity and the verdict

- Blocking: unusable; essential content wrong; a requirement of principle 21 failed; a
  flash; a deceptive pattern; a form copied from a reference; a typeface, image, icon or
  sound without its licence (`.ai-docs/agency.md`, "What the agency never does"); a
  published token or component interface removed or renamed without its plan
  (principle 17).
- Important: a requirement of the brief failed; an idea weak or interchangeable; a defect
  visible in use; a state not designed; a value outside the tokens.
- Minor: a local defect that does not harm the use.
- Preference: another aesthetic choice with no violation shown; it never holds the work
  back.
- Each finding gives its gravity, its kind (concept, composition or execution), the render
  and the place, the evidence, the fix, and how the fix will be seen. Never a vague wish
  ("more premium"): the concrete form.
- The verdict is "ready", "ready with fixes" or "revise": "revise" while a blocking
  finding stands or a finding left "To decide" is unanswered; "ready with fixes" while an
  important finding stands, each with its fix and how the fix will be seen, which the
  skill that made the work makes with no new crit; "ready" otherwise. An important
  finding with no fix goes to "To decide"; one written as an open point of its doc with
  its reason, by the author or the user, never by the crit, no longer stands.

## Design QA of what is built

- What is built is rendered by the renders of "Commands" of `CLAUDE.md` and `AGENTS.md`,
  on the change and on the commit before it, each component and screen in each theme,
  density and scale factor, and compared side by side with its design.
- Each difference is a finding, or is named as meant, with its reason.
- The proofs of principle 21 are read where they run: the contrast tests on the tokens,
  the tests of the accessibility interface, the keyboard tests; a proof that is not
  automated says who checked it, how and when.

## The measure

- What the crit and its critics miss is measured on faults seeded where the answer is
  known (principle 18): `.ai-docs/evals/README.md`, run by `/direzione-critica eval`.

## Open points

- No case yet: until the first one, what the crit misses is not measured
  (`.ai-docs/evals/README.md`).
