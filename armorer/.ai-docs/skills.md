<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The skills

What holds for every skill (ADR 0001); each `SKILL.md` says its role, its steps and its
subagents. Part: `.ai-docs/skills/learning.md`, the measure and the lessons.

## The roles

- Each acts as a role of a large engineering company or of a leading design agency, the
  best in its field; a new one is
  named `<job>-<verb>`, as `/sre-indaga`.
- When Claude starts one: "The skills" of `CLAUDE.md` and `AGENTS.md` (ADR 0174). It works
  from the root of the project.

| Skill | Role | What it does |
| --- | --- | --- |
| `/pm-definisci` | principal product manager, who works backwards from the user | defines what to build and why: the problem, the metrics, the requirements with their acceptance criteria |
| `/staff-pianifica` | staff engineer, who owns the technical direction | plans the next increments from `README.md`, or the area `.ai-docs` |
| `/progetta` | principal engineer and systems architect | designs a change, argued, in increments |
| `/implementa` | the engineer who owns this code from now on | implements one increment, with its tests |
| `/revisiona` | principal reviewer | reviews a design or the code against the checklist |
| `/consegna` | release engineer | brings the work into the checkout of the user, squashed, and gives the commands of the commit and the pull request |
| `/devops-analizza` | principal DevOps and release engineer | audits CI/CD and the release |
| `/devops-implementa` | the release engineer who owns the pipeline from now on | implements the approved proposals |
| `/security-analizza` | principal security engineer | models the threats and audits the controls |
| `/sre-analizza` | principal site reliability engineer | audits the reliability of what the project runs; with `prr`, the readiness of a launch |
| `/perf-analizza` | principal performance engineer | measures the critical paths against their budgets, and profiles them |
| `/qa-analizza` | principal test engineer | audits the test suite: what it catches, its flakiness, its speed |
| `/sre-indaga` | principal site reliability engineer on call | finds the cause of a failure, in a blameless postmortem |
| `/spiega` | senior engineer | explains a part of the project to its owner |
| `/manager-gestisci` | engineering manager, for the user | brings every session to its end: starts the skills, answers, ships, closes |
| `/ricerca-analizza` | research director of a leading design agency | plans studies, synthesizes what the user brings, evaluates interfaces, maps the category |
| `/strategia-definisci` | head of strategy | writes the creative brief the user signs off: insight, positioning, the platform and the architecture of the brand, idea, principles, accessibility target |
| `/direzione-esplora` | executive creative director | explores three routes apart and presents them for the user to choose |
| `/brand-disegna` | identity director | designs and proves the mark, its system and the icon of the application |
| `/sistema-progetta` | design systems director | designs the foundations, tokens, themes, components, patterns and governance of the system |
| `/ux-progetta` | product design director | designs the structure, flows and screens of an experience, from the system only |
| `/copy-scrive` | content design director | writes the voice, the names, the messages, the terms and every string, as data |
| `/a11y-analizza` | accessibility director | audits against WCAG 3 and APCA, each requirement with its proof |
| `/direzione-critica` | executive creative director in the crit | judges a design or what is built, first look before rationale, with design QA; with `eval`, the seeded faults |

## The flow

- A change: `/progetta`, `/implementa` one increment at a time, `/consegna`. At the full
  level `/revisiona` reads the design, then the code; at the others, when the user asks.
  "Not ready" stops the next step; "ready with fixes" goes on once its fixes are made,
  with no new review. A work gets at most two reviews, then the user decides (ADR 0016).
- A product idea: `/pm-definisci`, then `/progetta` for one feature, or `/staff-pianifica`
  when it joins a larger plan; for what people see or use, the design skills first. The
  direction: `/staff-pianifica`, then the skill of its first increment, which for an
  unsigned gate of the engagement is the design skill that asks it. The CI/CD:
  `/devops-analizza`, then `/devops-implementa`, then `/consegna`: a change of the
  pipeline gets its full critique in `/devops-implementa`, by its bar (ADR 0001).
  Security, reliability, performance and quality: `/security-analizza`, `/sre-analizza`,
  `/perf-analizza` or `/qa-analizza`, then `/implementa`. Before a launch:
  `/sre-analizza prr`.
  A failure: `/sre-indaga`, then the skill that fixes.
- Design, by `.ai-docs/agency.md`: `/ricerca-analizza` when the people, the category or
  the interface to replace are not known; `/strategia-definisci`, the brief the user signs
  off; `/direzione-esplora`, the routes, of which the user chooses one; `/brand-disegna`
  when the brief asks for a mark; `/sistema-progetta`, the foundations, then the
  components; `/ux-progetta` for the screens of a product or of the showcase of the
  system; `/copy-scrive` for the voice and the words; `/ricerca-analizza plan`, then
  `synthesis`, to test the chosen design with people before it is built. Then the change:
  `/progetta`, `/implementa`, `/direzione-critica` on what is built, `/revisiona` at the
  full level, `/consegna`. At the full level `/direzione-critica` reads a design of the
  design skills before `/progetta`, as `/revisiona` does for a design of `/progetta`.
  `/a11y-analizza` audits what is built, and each release, which `/consegna` asks the
  user to sign off. "Revise" stops the next step; "ready with fixes" goes on once the
  skill that made the work has made its fixes, with no new crit. A work gets at most two
  crits, then the user decides (ADR 0016).
- A change of the form of what people see or use starts in the design skills, never in
  `/progetta`, which stops and names the one that designs it. A route chosen for a
  product already shipped is read by `/direzione-critica` before the system is built on
  it. The screens of an experience wait for the sign-off of its structure.

## The next step

Every reply of a skill ends with one line, `Next step:`, then the skill to start, in the
worktree of the work, with the path of the report it acts on and the numbers, exact and
ready to copy, or "none", with its reason in a few words. A path, never a subject alone:
subjects collide between kinds of report. When the run stops on "not ready", the next step
is what unblocks it. A run that made the fixes of a review or a crit "ready with fixes",
or that answers a second one, names the step that follows "ready", never a new review or
crit (ADR 0016).

| After | Next step |
| --- | --- |
| `/pm-definisci` | `/progetta <path of the spec>`; `/staff-pianifica <path of the spec>`, when it joins a larger plan; for what people see or use, `/strategia-definisci <path of the spec>` when no brief is signed, otherwise `/ux-progetta <path of the spec>` |
| `/staff-pianifica` | the skill of the first increment, with the path of the plan and its number |
| `/progetta` | `/revisiona <path of the design>` at the full level, unless it answers a second review; otherwise `/implementa <path of the design>` |
| `/implementa` | a change of what is seen at the normal or full level: `/direzione-critica`, empty, first, unless it made the fixes of a crit "ready with fixes"; then `/revisiona`, empty for the changes of the work, at the full level, unless it made the fixes of a review "ready with fixes"; otherwise `/consegna` |
| `/revisiona` | code ready: `/consegna`; code ready with fixes, or not ready: `/implementa <path of the review> <numbers to fix>`, or `/devops-implementa` for the pipeline; a design not ready: `/progetta <path of the review>`; a design ready, or ready with fixes: `/implementa <path of the design>`; `eval`: "none" |
| `/consegna` | once the pull request is merged, the skill that made the change, with the path of its design or report, for the next increment or proposal, as a new work; "none" when it was the last |
| `/devops-analizza` | `/devops-implementa <path of the report> <numbers to approve>` |
| `/devops-implementa` | `/consegna` |
| `/security-analizza`, `/sre-analizza` | `/implementa <path of the report> <numbers to approve>` |
| `/sre-analizza prr` | not ready: `/implementa <path of the report> <numbers of the blockers>`, or the command a blocker names; ready: `/consegna` |
| `/perf-analizza`, `/qa-analizza` | `/implementa <path of the report> <numbers to approve>`; a job of CI, `/devops-implementa <path of the report> <numbers>` |
| `/sre-indaga` | `/implementa` or, for the CI/CD, `/devops-implementa`, with the path of the postmortem and the numbers to approve; `/sre-analizza` when the cause shows a weakness beyond this failure; `/perf-analizza` for a regression of speed or size; `/qa-analizza` when the suite should have caught it |
| `/spiega` | "none", or the skill the question leads to |
| `/manager-gestisci` | "none", once the board is empty |
| `/ricerca-analizza` | a plan: `/ricerca-analizza synthesis <path of the notes>` once the user ran the sessions; a synthesis or a landscape: `/strategia-definisci <path of the report>`; an evaluation: `/ux-progetta <path of the report> <numbers>`, or `/sistema-progetta <path of the report> <numbers>` |
| `/strategia-definisci` | `/direzione-esplora <path of the brief>`; `/ricerca-analizza plan <question>` when a deciding insight is assumed |
| `/direzione-esplora` | a route chosen: for a product already shipped, `/direzione-critica <path of the report>` at the full level; otherwise `/sistema-progetta <path of the report>`, and `/brand-disegna <path of the report>` when the brief asks for a mark; none chosen: `/direzione-esplora <path of the report>` |
| `/brand-disegna` | a mark adopted: `/direzione-critica <path of the report>`, at the full level, then `/implementa <path of the report>` once it says ready; none adopted: `/brand-disegna <path of the report>` |
| `/sistema-progetta` | `/direzione-critica <path of the report>` at the full level; otherwise `/progetta <path of the report> 1` |
| `/ux-progetta` | a structure not signed off: `/ux-progetta <path of the report>`; `/sistema-progetta <path of the report> <numbers>` for its requests to the system; `/direzione-critica <path of the report>` at the full level; otherwise `/progetta <path of the report> 1` |
| `/copy-scrive` | `/direzione-critica <path of the report>` at the full level; otherwise `/implementa <path of the report>` |
| `/a11y-analizza` | `/implementa <path of the report> <numbers to approve>`; for the system, `/sistema-progetta <path of the report> <numbers>` |
| `/direzione-critica` | revise, or ready with fixes: the skill that made the work, with the path of the crit and the numbers to fix; routes or an identity ready: `/sistema-progetta <path of the routes>` or `/implementa <path of the identity>`; a system or an experience ready: `/progetta <path of the design> 1`; words ready: `/implementa <path of the words>`; what is built, ready: `/revisiona` at the full level, otherwise `/consegna`; `eval`: "none" |

## To decide

- A run asks each of its "To decide", and each of its proposals ("The proposal" of
  `.ai-docs/skills/learning.md`), with `AskUserQuestion`, at most four at once, each
  with its recommendation, before it writes its report.
- The report writes each answer beside its question: in its section "To decide", or, in a
  report that has none, beside the finding it settles. An answered "To decide" no longer
  holds the work back; only an unanswered one does.

## What every skill holds

- The same "Precedence" where it judges a choice, `disallowed-tools: WebFetch` (it holds
  for the turn that starts the skill; later turns keep it by words), and no fact of the
  code: it reads them from the docs when it runs, so a skill never drifts from the code.
- No tool of the project in its text: it names what to find, and finds the tool from
  "Commands" of `CLAUDE.md` and `AGENTS.md`, the files of the project, or what the machine
  has.
- A `description` of at most 250 characters, since every session reads it.
- Only `/manager-gestisci` holds what keeps a skill for the user to start, once for each of
  the two that read it: `disable-model-invocation: true` in its front matter for Claude
  Code, with which the Skill tool refuses, and a subagent that preloads the skill gets
  nothing, in silence (trial, Claude Code 2.1.358); and `allow_implicit_invocation: false`
  in its `agents/openai.yaml` for Codex (`.ai-docs/codex.md`).

## How a skill changes

- A skill is added, or its structure changed, only when the user asks (ADR 0001). A new
  one comes with its link in `.agents/skills/`.
- A fault it let pass, found by the user, CI or a deployment, is recorded in "Escapes"; a
  fault its critic caught gets a lesson. When no line of its bar covers it, the line that
  would have caught it is proposed: `.ai-docs/skills/learning.md`.
- Reports of 2026-12-24 call eight lines of the skills waiting for the yes of the user. They
  are in since that day, in the words of `.ai-docs/reports/reviews/2026-12-24-skill-lines.md`,
  but for the second: since 2026-12-25 `/implementa` asks a test for what a sentence takes from
  the data or the code, and none for its words, and a mutation trial takes a survivor made of
  words alone once a doc names it (the session `manager-sessioni-claude` decided each,
  delegated by the user).
- Reports from 2026-12-24 to 2026-12-30 propose some seventy lines and call them waiting. On
  2026-12-31 the user decided: in are those whose fault came back at least twice, joined where
  they said one thing, and out are the others. Which went where, with the two cases of each,
  and why each of the rest fell: `.ai-docs/reports/reviews/2026-12-31-implementation-skill-lines.md`.
  A fault of a line left out that comes back is its second case: propose it again, with both.
  Eight of those in (2, 10, 15, 23, 30 to 33) had failed as words before: each gets a script
  when its class comes back (the session `manager-sessioni-claude`, delegated by the user).
- When the bar of `/revisiona` changes, name `/revisiona eval` to the user; when the bar
  of the crit changes, `/direzione-critica eval`.

## Escapes

| Skill | The user | CI | A deployment | The last one, with its date and the bar it changed |
| --- | --- | --- | --- | --- |
| every skill | 3 | 0 | 0 | 2026-12-21, `/sistema-progetta`, below |
| `/ricerca-analizza` | 2 | 0 | 0 | 2026-12-19: a plan asked about participants before saying a plan is a study with people; a landscape of the system's colour started from a deferred application. Phase 1 now says what the mode delivers; Phase 2 respects the recorded scope (`.ai-docs/reports/research/2026-12-19-landscape-chromatic-direction.md`) |
| `/implementa` | 0 | 2 | 0 | 2026-12-30: a test left to a clock the order in which a context and its page end, and the browser package says two things of that end. CI was red by chance, on a commit of documents. The checklist of `/revisiona`, "Tests", now has the line that would have caught it (`.ai-docs/reports/incidents/2026-12-30-end-of-a-browser.md`). The one of the same day on the decimals of pairs stayed out, with one case alone (`.ai-docs/reports/incidents/2026-12-30-decimals-of-pairs.md`) |
| `/consegna` | 1 | 0 | 0 | 2026-12-31: 90 of 284 pull requests of the repository spoke of an "owner", as if another than their author had asked for the work. "Rules of this repo" now says in whose voice they read |
| `/sistema-progetta` | 1 | 0 | 0 | 2026-12-21: the report of the colour engine said the rejected solver passes every pair, and left out three constraints it fails, which its own `source/constraints.txt` records. "Role and bar" now asks that each check is reported whole (`.ai-docs/reports/systems/2026-12-21-colour-engine.md`) |

## Open points

- `/revisiona eval` and `/direzione-critica eval` have no case yet:
  `.ai-docs/evals/README.md` says how to seed one. The first of `/revisiona` (the user
  decided on 2026-12-24) comes once the rules of `docs/web.md` for the style sheet are fixed: it seeds
  findings 1 to 6 of `.ai-docs/reports/reviews/2026-12-24-style-sheet.md`, and a filled button
  whose ring of focus has the colour of its fill, since the line of the checklist on every
  link and control was missed three times.
- The lines of 2026-12-31 have no case yet; the faults to seed are the cases that their report
  names. Nor have two older lines of the checklist: on a text compared with the data, and on an
  entry looked up. Their faults are in `source/faults.py` of the reviews of 2026-12-24
  `canvas-tokens` and `implementation-data-step-role`.
