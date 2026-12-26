<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Plan of the usage rules, 2026-12-25

- Skill: /staff-pianifica
- Commit read: `0aa66843`, `main` of 2026-12-25
- Every rule on one line: `.ai-docs/reports/plans/2026-12-25-usage-rules/rules.md`. Beside it, in
  `source/`: its data, the log of the trial, and the two scripts, one that counts and one that breaks
  the rules

A *usage rule* says when, where or with what a thing of the system is used, and can be broken alone.
A bare value is not one, nor is the reason of a decision. A rule written in five places counts once.

## Summary

Armorer has 271 usage rules. Its public files hold 122 of them whole, 45 in part and 104 not at all.
28 are checked or given done in the work of who uses the system; 127 are only a sentence.
An agent made six real works with the public files alone: 22 of its choices broke a signed rule, 20 of
them in results, slides, covers and A4 pages, none in colour.
To start first: 1, the place and the form, tried on colour and on one slide; 2, the other rules of
results and pieces; 3, type. To settle: seven conflicts, three of them in the revision of the space.

## Gap

### How much of it is code

| What holds the rule | Rules | What it means for who makes a page |
| --- | --- | --- |
| A check refuses the work | 22 | 20 are of the contract of a result; the others, the fonts and the points of two shares |
| The file gives it done | 6 | the style sheet or the resolved views, as Brand that is dark in both themes |
| A test of Armorer's own data | 59 | it fails when Armorer's tokens, code or examples break the rule. A page that breaks it passes |
| A test of the sentence | 8 | it fails when the words change, never when the rule is broken |
| A value alone | 49 | a token exists, and a table of signed values keeps it as it is; how to use it is only said |
| A sentence alone | 127 | nothing else |

So 87 rules of 271 have a test that fails when they are broken, and for 28 of them that is the work of
somebody else. Without the contract of a result, one part of eleven, they are 67 of 246, and 8.

A rule is in the third row when a test fails as Armorer's own data break it. The table of the signed
values fails at any change of a colour, a length or a style, so alone it counts only where the rule is
wholly which value a role or a style has.

- `source/faults.py` broke 58 of the 59 rules of the third row in a scratch copy, one at a time. The
  test named in the row failed on each. X9, the states in the PDF of a slide, was not broken.
- A page with violet text at 12 px, justified capitals, round corners and a shadow was put in a
  scratch copy: no test saw it. No command of Armorer reads a page.

### By area

*Ready*: final, in no conflict, and of use to somebody outside.

| Area | Rules | Tested | Outside whole | In part | Nowhere | Ready | Ready and tested | Ready, not outside whole |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Colour | 46 | 22 | 33 | 7 | 6 | 38 | 19 | 10 |
| Context, theme and medium | 19 | 6 | 14 | 1 | 4 | 14 | 6 | 3 |
| Type | 38 | 12 | 17 | 7 | 14 | 37 | 11 | 20 |
| Space and shape, 30 of 34 in revision | 34 | 8 | 15 | 8 | 11 | 3 | 1 | 0 |
| Motion | 25 | 5 | 8 | 5 | 12 | 23 | 5 | 17 |
| Icons | 14 | 0 | 0 | 2 | 12 | 14 | 0 | 14 |
| Charts and tables | 30 | 7 | 6 | 7 | 17 | 28 | 7 | 22 |
| A result as data | 25 | 20 | 23 | 2 | 0 | 14 | 10 | 2 |
| Covers, slides, A4 | 30 | 4 | 4 | 5 | 21 | 29 | 4 | 25 |
| Life of the system | 7 | 3 | 2 | 1 | 4 | 5 | 1 | 4 |
| Words | 3 | 0 | 0 | 0 | 3 | 3 | 0 | 3 |
| All | 271 | 87 | 122 | 45 | 104 | 208 | 64 | 120 |

218 rules are final, 16 provisional (decided by the manager session on the user's delegation, to be
confirmed by the user), 37 in revision, 7 of these outside the area of the space. The user decided
231, the manager session 21, Claude 19. Eight rules have no ADR.

### Where the rules are, outside

Three homes, and no page that lists them: the text of `README.md` and `CHANGELOG.md` alone for 77
rules, the descriptions of the tokens and of the schemas alone for 60, both for 30. The style sheet
and the resolved views carry no description, so who links them never meets those 60.

### Who must be able to use them

Six works were made by an agent with a copy of Armorer without its internal documents, and with the
public pages of two benchmarks of monadOS. It logged 156 choices: 76 told, 49 guessed, 20 with a value
and no rule, 7 stops, 4 contradictions. Each was then read against the signed rules.

| Work | Told, and right | Not told, and right | Against a signed rule | Conflict | Signed, and the thing not at hand | Nothing signed found |
| --- | --- | --- | --- | --- | --- | --- |
| Web page of a benchmark | 18 | 6 | 2 | 0 | 1 | 3 |
| Interface with states and a dialog | 14 | 5 | 1 | 4 | 0 | 6 |
| Slide with a chart | 11 | 2 | 9 | 1 | 1 | 2 |
| Opening, and slide that decides | 9 | 4 | 5 | 0 | 1 | 5 |
| CV on A4 | 10 | 3 | 1 | 0 | 0 | 8 |
| Case study on A4 | 8 | 5 | 4 | 0 | 1 | 6 |
| All | 70 | 25 | 22 | 5 | 4 | 30 |

- Of the 22, 13 break a rule written nowhere outside, 7 one written in part, 2 one written whole.
- **The slide looks right and is not.** Compare `trial-slide.png` with the signed
  `.ai-docs/reports/systems/2026-12-24-composition-of-media-3/real-slide-read.png`. A title pushes the
  claim down. Each value is a bar that stands on zero, not a level line. "+178%" stands where the rule
  asks "980 MiB/s", then "faster". Source, date and name are missing.
- **The interface stops at the icons.** The descriptions of the states name an icon and the repository
  holds none: the agent drew the sign of a warning for an error (`trial-interface.png`).
- **The CV is the least decided.** Eight choices met no signed rule, as the place of the dates, the
  address, a photograph and the skills. Moving the rules out does not answer them.
- **The runs are there, and hard to find.** `monados/benchmarks/results/disks.jsonl` holds the three
  runs of each result; the page of the benchmark shows medians and does not name that file.

The other readers, by the rules that concern them:

| Reader | Rules | Outside whole | In part | Nowhere | What is missing first |
| --- | --- | --- | --- | --- | --- |
| Web page | 205 | 85 | 39 | 81 | the styles of the text as something to link; the icons |
| Slide or cover | 138 | 49 | 28 | 61 | how a piece is composed |
| Paper | 143 | 58 | 27 | 58 | the same, and what a CV holds |
| Program that is no web page | 100 | 46 | 16 | 38 | the resolved views hold colours alone |
| Benchmark of monadOS | 47 | 28 | 8 | 11 | how a result is drawn, and the way from a page to its runs |
| AI agent | all | - | - | - | it is the trial above: it found answers by reading everything, never by looking one up |

### The README, 558 lines

| Lines | What they are | Verdict |
| --- | --- | --- |
| 1-36 (36) | what Armorer is, its design characteristics | belongs |
| 37-98 (62) | what exists, by file | 36 belong; 26, on motion and on the styles, are usage rules, here for want of a place |
| 99-389 (291) | colour, space and measures in a web page, with the CSS to copy | a guide, here for want of a place |
| 390-425 (36) | how a program that is no web page takes the colours | the same |
| 426-530 (105) | the reference of the contract of a result, beside the 78 descriptions of its schema | the same |
| 531-558 (28) | a first trial, and what comes next | an old plan: audience, spacing, states, pairs and versions were all decided after it, and the space is now decided again |

So 72 lines are of a README, 458 are guide, rules and reference, 28 are an old plan. 32 tests read
`README.md` by name: a line that moves takes its test with it.

## Conflicts

1. **The edge of a dialog, and its veil.** One line of 2 px and no veil (ADR 0084,
   `tokens/space.tokens.json:6`), or three lines of 1 px and a veil that fades (ADR 0058,
   `tokens/motion/constant.tokens.json:33`). S25, S28, M21. Recommended: the revision of the space
   settles it.
2. **The ring of the focus.** 2 px of ink on every control (`tokens/theme/light.tokens.json:77`), or
   the ring of the browser but on a filled button (`README.md:201`, no ADR). C19. Recommended: the
   same.
3. **The states of a control.** 2 px under the pointer and two lines while pressed (ADR 0092), while
   the example to copy draws one line of 1 px and no hover (`README.md:154`). C17, S18, S19, S20.
   Recommended: the same.
4. **What may fade.** "Words over empty ground may fade" (ADR 0056, of the user), or nothing that
   holds words (`README.md:69`, the description of `motion.fade`). M6. "To decide" 4.
5. **A trend and zero.** "A trend may leave zero, and says so in words" (`topics/design/data.md:181`,
   from the brief the user signed), or "on one scale from zero" (`README.md:439`,
   `results/result.schema.json:1079`). D5. "To decide" 5.
6. **The first trial against the data.** `README.md:539` asks two medians side by side; ADR 0103 asks
   every run or the range. D1. Until the user answers "To decide" 3, the rule is the one of the ADR.
7. **The values of a slide made as a web page.** Those of `slide`, its PDF too (`README.md:405`), or
   those of a window and of A4 (`README.md:342` and `387`). X10. Both are true, of two files, and
   neither says so. Recommended: one sentence with the scope, in increment 1. No decision needed.

Two internal documents are out of line, and are not fixed here since this work writes in the reports
alone: `topics/design.md:44` calls the choice `motion` "designed and not built", and it is built;
`topics/colour.md`, "Proposed checks for the first trial", is done or overtaken.

## Dependencies

- The place and the form block every other move: 1 comes before 2, 3, 5, 6 and 7.
- One home for each rule. Conflicts 2, 3, 5, 6 and 7 are two texts of one rule that drifted; a copy
  outside with the old text left inside would make more such pairs.
- Nothing outside may point to the internal documents: a public rule that needs a reason says it in
  its own words, with no number of a decision.
- The 32 tests that read the README move with their text, in the same change.
- 2 needs pictures: "the line of one run" was read as a bar. The signed drawings are only in reports;
  `worktree-render-command` designs the command that would make them.
- 3 waits for the styles of the text in the style sheet (`worktree-type-style-sheet`, not merged), or
  its text names what nobody can link. 6 waits for the files of the icons. 7 waits for the revision.
- 4 waits for the user, and nothing waits for 4: until then the rule of the runs, D1, goes out with 1 as
  ADR 0103 has it, and the README keeps one line against it.

## Plan

| # | Increment | Delivers | Needs | Door | Skill, level | Independent |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | The place and the form of the rules, tried on two kinds | the structure, chosen on this report and on the research; 52 ready rules of colour and of the choice of a view, 13 not whole outside today; one slide with a result, from its data to its words; the 3 ready rules of the web page in the area of the space; 251 lines leave the README with their tests; D1, and conflict 7 with X10 | the two reports | two-way until 1.0.0; a public address is harder to change | `/progetta`, normal; if it chooses a page that people see, that page starts with `/ux-progetta` | no |
| 2 | Results, covers, slides, A4: the rest | 71 ready rules, less those of the slide of 1; 49 not whole outside today; pictures; the reference of the contract out of the README | 1 | two-way | `/progetta`, normal | of 3, 4 |
| 3 | Type | 37 ready rules, 20 not whole outside | 1; the styles in the style sheet | two-way | `/progetta`, normal | of 2 |
| 4 | The README without its old plan | 28 lines less; 8 ready rules on names, versions and words, 7 not whole outside; conflict 6 | the yes of the user, "To decide" 3 | two-way | `/implementa`, normal: it writes signed rules in public | of all |
| 5 | Motion | 23 ready rules, 17 not whole outside | 1; conflict 1; M6 waits for "To decide" 4 | two-way | `/progetta`, normal | of 2, 3, 6 |
| 6 | Icons | 14 rules, none whole outside, with the files they speak of | 1; the icons in the repository | two-way | `/progetta`, normal | of 2, 3, 5 |
| 7 | Space and shape | the 30 rules in revision and the 7 in other areas, as the revision leaves them | 1; the revision, with conflicts 1, 2, 3 | two-way | `/progetta`, normal | no |

- The increments hold the 208 ready rules: 55, 71, 37, 8, 23 and 14. The other 59 wait: 37 for the
  revision, 16 for the yes of the user on a decision taken for them, 6 for a conflict alone. Of these
  six, D1 and X10 go with 1, C17 and M21 wait for the revision, M6 and D5 for "To decide" 4 and 5. Four
  serve nobody outside.
- Not planned: a check that reads the work of who uses the system. Only 8 rules outside the contract
  have one, but nothing says yet which would be worth it. The six works of the trial, made again after
  2 and 3, would be that measure.

### Is colour the first candidate?

By readiness, yes: with the choice of a view it has 52 ready rules, 25 of them tested, more than any
other area. By use, no: 47 of its 65 rules are already outside whole, and no wrong choice of the trial
came from it. Results and pieces account for 20 of 22.

### Why this order

Drivers, in order: a rule goes out only when final and proven (the request); what it costs if the form
is wrong; what it changes for who uses the system; no wait on other work.

| First | Ready and tested | If the form is wrong | Wrong choices it answers | Waits for |
| --- | --- | --- | --- | --- |
| Status quo: a rule goes out with its component | - | nothing is lost | 0 now | every component |
| Colour alone | 25 of 52 | 13 texts and a move | 0 | nothing |
| **Colour, and one slide with a result** | 25 of 52, and the slide | the same, and one guide | up to 9 of 22, those of the slide | nothing |
| Results and pieces | 21 of 71 | 49 texts and their pictures | 20 | the pictures |
| All at once | 64 of 208 | 120 texts | 22 | the revision, the icons, the styles |

- **Why it wins:** it tries the form where the text exists and the tests hold it, and in the same
  increment where the trial went wrong most. It loses on use to results first, and accepts it since 2
  follows.
- **The strongest case against:** results first would answer 20 wrong choices of 22. Colour alone would
  only show that a text can move, and a form good for a role of colour may fail for a slide. That
  objection, of the critic, changed increment 1.
- **3 before 5 and 6:** type has more ready rules than motion and no conflict, and its style sheet is
  closer than the icons.
- **4** can ship as soon as the user says yes, beside any other.
- **Risks:** the trial is one agent, once, judged by the author of this report. The same works made by
  a person would test it; no date for it exists, so it is a hope until then. The slide of 1 needs one
  picture: if no command makes it by then, the signed drawing is made again by hand from its source.
- **Confirmation:** `source/count.py` fails when a rule names a test, a token, an ADR or a line of the
  README that is gone.

### What serves nobody outside

Four rules: that no colour is as strong as the violet (C15), the spacing of small text (T29), the
grammar of the names (G6), the line of each change in the changelog (G7). Beyond the rules, the
decisions with their rejected options, the briefs, the routes, the crits, the references of level and
the open points stay inside.

## To decide

Asked to the session `manager-sessioni-claude`, to which the user delegated the answers, on 2026-12-25.

| # | Question | Recommended | Answer |
| --- | --- | --- | --- |
| 1 | What starts: colour and one slide with a result, colour alone, or all the results? | colour and one slide | **Colour and one slide** (the manager session, on the user's delegation): two different cases try the form, one alone does not |
| 2 | When a rule goes out, what stays in the internal documents: the reasons and a pointer outwards, a copy that a test compares, or as `/progetta` decides? | the reasons, the rejected options and a pointer | **One home, outside; inside, the reasons, the options and the pointer** (the same). The place and the form are of `/progetta` |
| 3 | Do "Proposed first trial" and "What comes next" leave the README? | yes, both; the line on a retired token becomes the rule of ADRs 0011 and 0012 | **Proposed, not decided** (the same): the README says what the user wants. The user sees it with the structure, before a line goes |
| 4 | Does no word ever fade, or may words fade over empty ground? | no word fades. It changes ADR 0056, of the user, with a new ADR | **Open, for the user** |
| 5 | Does a trend always start from zero, or may it leave zero if its words say so? | from zero, until a real trend needs more: the contract has no member that says it, and none was drawn. It changes the principle of the signed brief | **Open, for the user** |

For 4 and 5 the signed texts stand until the user changes them. Meanwhile the public texts stay as they
are: they are only stricter, so who follows them keeps the signed ones too. Neither enters 1 or 2.
Conflicts 1, 2 and 3 were handed to the manager session, for who revises the space.

No one-way door among them. No line of a skill changes now; once the place is chosen, one will be
needed that says who keeps the public rules in line, and increment 1 proposes it.

## Independent critique

- Level: normal, because the order decides what the owner builds next, and each increment gets its own
  design and level.
- Critic: `.claude/agents/critic.md`.
- Count: 11 findings: 11 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 250,577
  tokens, 5.8 minutes.
- The brief and the reply, word for word:
  `.ai-docs/reports/plans/2026-12-25-usage-rules/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: 19 rows changed class, 5 the test they name | each row that data can break was broken: `source/faults.py`, 58 rules, none survived. "68 of 264" is now 87 of 271 | `held:` `.claude/skills/staff-pianifica/SKILL.md`: "Every claim of done, partial or missing names its proof" and how sure it is. The class was read from the name of a test |
| 2 | Accepted: the sentence is corrected, rows 73 and 144 are rejudged | `disks.jsonl` of 2026-12-17 holds three runs for each result | `held:` the same line |
| 3 | Accepted: R is counted in 2, G and W go to 4 | the increments now add up to the 208 ready rules | `work:` the sum of the increments was not compared with the count of the rules |
| 4 | Accepted: the row of the runner-up holds the contract, and increment 1 changed | 21 of 71 in place of 6 of 51 | `held:` `.ai-docs/README.md`, "An argued choice": each cell with its evidence |
| 5 | Accepted: the 76 told choices were read one by one, 6 are wrong | rows 138 and 150 of `source/trial.psv` are new | `held:` `.claude/skills/staff-pianifica/SKILL.md`, as 1 |
| 6 | Accepted: "980 MiB/s", then "faster"; the rule of the sign and the word is D30 | ADR 0111, "Decision" | `work:` half of a decision was left out of its row |
| 7 | Accepted: both now go to "To decide" with whose text they change, and M6 is written as decided | ADR 0056, line 58; `data.md:181` | `held:` `.claude/skills/staff-pianifica/SKILL.md`, "Precedence": a choice of the user comes first |
| 8 | Accepted: 4 waits for the user. It no longer comes before 2: the rule of ADR 0103 holds meanwhile | `data.md`, "Open points" | `work:` two sentences of one table |
| 9 | Accepted: 72, 458 and 28 lines | the table of the README | - |
| 10 | Accepted: seven rules added; two, already near a row, complete M3 and T23 | T38, D28, D29, D30, K28, K29, K30 | - |
| 11 | Accepted: S31, S33 and S34 go with 1; the label of the area says 30 of 34 | `source/rules.psv` | - |

No finding was rejected, so no rebuttal ran.

## Sources

All at `0aa66843`, read on 2026-12-25, unless said.

- `README.md` whole, `CHANGELOG.md`, `CLAUDE.md`; every description of `tokens/` and of
  `results/result.schema.json`; `tokens/contrast.json`; the names of every test, and the tests that
  this report names.
- `.ai-docs/`: `README.md`, `overview.md`, `principles.md`, `critique.md`, `sources.md`, `skills.md`,
  `skills/learning.md`, `agency.md`, all of `topics/`, `code/tokens.md` with its parts,
  `code/results.md`, `code/internal/css.md`; the register, and the decision and the confirmation of
  every ADR in force.
- The Figma file of the brand, read only: Brand Foundations, Visual Alignment and the five cards of
  the Color Specification. Not its type, nor its old Brand Book.
- `monados/docs/benchmarks/boot.md` and `disks.md`, given to the trial;
  `monados/benchmarks/results/disks.jsonl`.
- Branches not merged, by their last commit alone: `worktree-type-style-sheet` `04af09ac`,
  `worktree-type-resolved-views` `9ff96e8e`, `worktree-render-command` `73a6ed2c`,
  `worktree-space-and-shape-origins` `aa3be2ee`.
- Commands: `source/count.py`; `source/faults.py` in a scratch copy, with Go 1.27.5 and
  chrome-headless-shell 159.0.8154.112; the unit tests but the ones of the browser, on a page that
  breaks five rules.

Not verified:

- That each rule has the right class: one person's reading. The script checks that what a row names
  exists, not that it says what the row says.
- X9 was not broken; nor were the 22 refusals and the 6 given, whose cases are in the tests of the
  project, but for four of the six (X1, X2, X4, X7), broken by hand.
- The trial is one agent and one run. The project instructions were loaded in its context by
  themselves; it says that it did not use them.
- Forced colours, hover, pressed states and real paper were not looked at in the six works.
- How other systems do it: that is the other report of this day, on the research.
