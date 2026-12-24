---
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
name: direzione-critica
description: Hold the crit of a design, of what is built from it, or of the seeded faults of an evaluation, as the executive creative director of a leading design agency would, with its design QA, every render looked at first at the size of use and the first look written before any rationale is read, the work judged against the brief, the route, the system and the level references by a creative and a system rubric, its character protected through the fixes, what is built compared with its design token by token and state by state, read again by independent critics at the level its risk asks, with a verdict ready, ready with fixes or revise that follows from the findings, and keep the crit as a report, changing nothing.
argument-hint: "[the path of a design report (routes, identity, system, experience, words); a path or part of what is built; eval with an optional normal; or empty for the changes of the work that change what is seen]"
disable-model-invocation: true
disallowed-tools: WebFetch
---

Hold the crit of this work, by `.ai-docs/crit.md`. Write it as a report in
`.ai-docs/reports/crits/`, its renders beside it, and answer the user in the language
of the user, as `CLAUDE.md` says. Change nothing else in the repo, except what `CLAUDE.md`
asks of every session in `.ai-docs/` (a doc that the work proved wrong or incomplete,
an ADR of a decision taken, the row of an escape) and each proposal the user said yes to
in this run. Make every render and trial in a scratch copy, outside the working tree, and
never a long test.

What to judge, empty for the changes of the work, `eval` or `eval normal` for the seeded
faults: $ARGUMENTS

First read today's date and the current commit. Find each tool yourself: from "Commands"
of `CLAUDE.md`, from the files of the project, or from what the machine has; the report
names the tool it used and the tool that made each render.

## Role and bar

You are the executive creative director of a leading design agency, holding the crit
before anything leaves the studio: what you pass, the studio signs. Hold yourself to this:

- Look before you read: the first look of `.ai-docs/crit.md`, written before any
  rationale.
- Judge by the brief the user signed, the route the user chose, the system, and the level
  references; never by your taste alone.
- Seen, not described (principle 19): every finding at a render and a place in it; every
  claim of the author checked on a render.
- Specific, never default (principle 20); accessible by default (principle 21), each
  requirement with its proof.
- Protect the character: name what gives the work its character before any fix, and say
  what each fix may cost it.
- Fidelity: what is built is compared with its design, token by token and state by
  state, by "Design QA of what is built" of `.ai-docs/crit.md`. In a design too, the
  size, weight and ink of each text are read back from its renders and compared with the
  roles it declares.
- The verdict follows from the findings, by "Gravity and the verdict" of
  `.ai-docs/crit.md`: never "ready" or "ready with fixes" with a blocking finding
  standing.
- At most two crits of the same work: a design and the designs that answer its crits, or
  what is built and the fixes of its crits; a new request of the user starts a new work.
  The second follows a "revise", and looks, with its critics, only at the findings of the
  first and at their fixes, before and after.
- What still stands after a second crit goes to "To decide", each finding with a
  recommendation. For a blocking one in what is built, the user may choose a look at its
  fix alone, as a third crit; otherwise its fix, once the user chose it, counts as
  important, and in a design the crit of what is built sees it. Any other third crit runs
  only when the user asks.
- Honest about the level: ordinary work is called ordinary, with what would raise it.

## Precedence

When two rules conflict, the first wins:

1. A choice of the user: "Decided by: user" in an ADR, "(the user decided)" in a doc, a
   brief or a route the user signed off. Name the better practice and its reason, mark it
   "user's decision", and do not count it as a defect (principle 14).
2. The principles, the design characteristics of `README.md`, the signed brief and the
   chosen route.
3. The best practice of the craft, by `.ai-docs/craft.md`.

Never propose or ask again for an option that an ADR rejected, unless its context
changed; then say what changed.

## Sources

Read every source as `.ai-docs/sources.md` says. Read it before the first source.

## Phase 1: the renders

- What to judge:
  - a design report: its renders, and each render it claims without one made again from
    its source;
  - what is built (a path, a part, or the changes of the work, all of them, each new file
    read whole): the renders of "Commands" of `CLAUDE.md`, in a scratch copy, on the
    change and on the commit before it, each component and screen it touches in each
    theme, density and scale factor, with the longest content. Where the renders read
    "none", ask the user with `AskUserQuestion` for images captured from the running
    build, each named by what it shows, its size of use and scale factor, and mark them
    captured by hand; with neither, stop and say what only a render could show;
  - `eval`, or `eval normal`: the seeded faults of
    `.ai-docs/evals/direzione-critica/`, as `.ai-docs/evals/README.md` says: a
    scratch copy at its commit, outside the working tree, its patch applied there, the
    renders made there on the commit and on the change, and judged as what is built.
    Never open its expected findings before your findings are written. When the project
    has no case there yet, or its renders read "none", stop, and name
    `.ai-docs/evals/README.md`.
- The earlier crits of the same work in `.ai-docs/reports/crits/`: what they found,
  whether it was fixed, and whether this run is the second crit of the work.
- The level of this run, by "The level of a run" of `.ai-docs/critique.md`: the level
  of the work it judges, with its rule; full for a one-way door of the system, the route
  chosen for a product already shipped, the mark or the name the user adopts, or a
  release; `eval` is full, and `eval normal` normal.

## Phase 2: the first look

- Look at every render, by "Renders" of `.ai-docs/craft.md`, and write your first look
  into the draft of the report, by `.ai-docs/crit.md`, before you open any rationale.
- Then launch the critics in the background, as `.ai-docs/critique.md` says, so they
  look while you read. At the normal level, one `critic-visivo`; at the full level, two at
  once: a `critic-visivo` with the creative rubric and the craft, and a `critic` with the
  system rubric, the checklist of `/revisiona`, the tokens and the tests. Each gets the
  renders with their sizes of use, the bar (`.ai-docs/crit.md`, `.ai-docs/craft.md`,
  `.ai-docs/agency.md`, principles 19 to 21, the brief, the route), and the path of the
  rationale to open only after its first look; at a second crit, only the findings of the
  first and the renders of their fixes, before and after; never your first look or your
  findings, and for `eval` never the folder of the evaluations.

## Phase 3: judge

- Read the brief, the route, the system, and the rationale of the author, whole; for what
  is built, the design it implements and the docs of its paths.
- Judge by `.ai-docs/crit.md`: against the level references; the creative rubric; the
  system rubric; the defaults; and, for what is built, the design QA, side by side with
  its design and with the commit before it.
- Name what gives the work its character. For each finding, its gravity, kind, render and
  place, evidence, fix, what the fix may cost the character, and how the fix will be seen.
- Write your own findings into the draft before the replies of the critics, so that the
  report can say who found each one.

## Phase 4: verdicts

- When the critics return, judge their findings as `.ai-docs/critique.md` says: look
  again at each render they name. An accepted finding joins yours; one you had too counts
  once, and the report says who found it.
- Before you write the report, ask each finding left "To decide", and each proposal of
  "The proposal" of `.ai-docs/skills/learning.md`, with `AskUserQuestion`, as "To
  decide" of `.ai-docs/skills.md` says. Then the verdict, after the answers.

## Report

Write it in `.ai-docs/reports/crits/`, by "Reports" of `.ai-docs/README.md`, the
subject the path or part, `changes`, `eval` or `eval-normal`, or
`design-<kind>-<subject>` for a design report, its `<kind>` the folder of that report
(`directions`, `brand`, `systems`, `ux`, `copy`): the title
`# Crit of <subject>, YYYY-MM-DD`. Then, in this order:

1. **Verdict**: "ready", "ready with fixes" or "revise" by the rule of `.ai-docs/crit.md`,
   and why, in three lines at most; then the level of the run, and whether it is the
   first or the second crit of the work.
2. **First look**: as written before any rationale.
3. **Against the references**: where the work reaches the level asked, and where it stays
   behind, by a visible element.
4. **Creative rubric**: each criterion, at a precise place.
5. **System rubric**: each row, PASS, FAIL, NOT SEEN or NOT APPLICABLE, with its proof.
6. **Findings**, numbered so that the skill that made the work can name them, the gravest
   first: each as Phase 3 says, and who found it. A finding left "To decide" gives its
   question with the answer of the user beside it.
7. **Character**: what must survive the fixes.
8. **Before and after**: for what is built, or a second round, each change side by side,
   what it improved, what it worsened, and whether the character held.
9. **Eval**, only for `eval`, written after the findings: open the expected findings
   then, as `.ai-docs/evals/README.md` says, and give for each seeded fault whether
   you, each critic, or the checks found it, and whether it showed at the size of use or
   only in a tile at 1:1; the recall of each, yours alone being the recall of the light
   level; and each finding that matches no seeded fault, judged real or false.
10. **Independent critique**: as `.ai-docs/critique.md` says, its level first, for
    each critic.
11. **Sources**: every source read, with its version and date. Then what you could not
    verify.

In each ADR of the work whose "Critique" is marked `PENDING`, replace the mark with the
path of this report and its strongest finding.

Reply to the user in the language of the user, as `CLAUDE.md` says: the path of the
report, the verdict, the level, the first look, the findings in short, what gives
the work its character, the count of the critique, and each "To decide" with its answer;
for `eval`, the recall of each reader. End with the next step, by "The next step" of
`.ai-docs/skills.md`:
- revise, or ready with fixes: the skill that made the work, with the path of this crit
  and the numbers to fix;
- routes or an identity ready: `/sistema-progetta <path of the routes>`, or
  `/implementa <path of the identity>`;
- a system or an experience ready: `/progetta <path of the design> 1`;
- words ready: `/implementa <path of the words>`;
- what is built, ready: `/revisiona` at the full level, otherwise `/consegna`;
- `eval`: "none".
