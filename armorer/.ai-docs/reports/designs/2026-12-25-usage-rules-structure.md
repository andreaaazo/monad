<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of the structure of the usage rules, 2026-12-25

- Skill: /progetta, increment 1 of `.ai-docs/reports/plans/2026-12-25-usage-rules.md`. Commit read: `4eef26f0`.

Words used here. A *role* is a named colour, as `color.text.primary`; a *token* any named value of the data. A
*description* is the sentence a token, or a member of the contract of a result, carries in the data. A *home* is the
one place where a rule is written. A *seeded fault* is an error put in on purpose, to see which test fails.

## Summary

- **A rule on one named thing lives in the description of that thing. A rule that joins several lives in one page of
  `armorer/docs/`.** The README sends you to the page of what you make.
- Level: normal. Every choice is a two-way door until 1.0.0, and no package is published.

```text
armorer/
  README.md                  what Armorer is; choose the view; "you make → read"
  docs/slide.md web.md program.md        a page for each thing you make; later cover.md, sheet.md
  docs/colour.md results.md              a page for each subject; later type.md, motion.md, icons.md, space.md
  docs/slide.html slide.png              the example to copy, and its render
  tokens/*.json  results/result.schema.json    the values, each with its description
  tokens/generated/roles.md              every role with its description and its colours, generated
```

In the folder beside this file: `draft/docs/slide.md`, a real page; `slide.png`, its example; `draft/README.md`, the door.

## Goals

The problem, in the words of the user: almost all of the design system stands in `.ai-docs/`, which is for the AI and
not part of the project; what is missing is where to write "the rules on how to apply" it, "where to put what, when to
do this".

| Goal | How to tell |
| --- | --- |
| Each rule has one home, outside | `source/homes.py`: one home is **assigned** to each of the 271 rules, 267 outside and 4 inside, since these bind who builds Armorer. A repeat word for word fails a test; one in new words is seen by a person, who reads the pages against `source/homes.psv` |
| Who works reaches the rule it needs in few steps | the table of the readers, below |
| Fewer wrong choices than today | the measure, below |
| Two texts cannot part | 30 seeded faults: 24 fail a test, 6 do not and are named. What holds each kind of rule: choice 3 |
| The user sees it before anything moves | drafts only; nothing outside `.ai-docs/` changed |

Asked during the run: may each form be tried three times, past the limit of three subagents? The manager session: no,
that limit is the user's; choose the form on other grounds, and say what the measure does not prove.

**The request, part by part.** "Outside `.ai-docs/`" and "one home for each rule" hold. The proof of the form by the
count of wrong choices does **not** hold with one run for each: see the measure. "Not necessarily `docs/`": the name
is that of `monados/docs/` in the same repository (principle 13), and it is a two-way door.

### Who reads, and in how many steps

| Reader | Finds first | Then | Files, words for a slide with a result |
| --- | --- | --- | --- |
| A person on GitHub | `armorer/README.md`, shown under the folder | the row "a slide with a result" → `docs/slide.md` → `results.md`, `colour.md` | 4 files, 2,512 words; 3,958 once every increment is in. A web page 3 and 3,174; a program 3 and 1,442 |
| An agent in another project, with the package alone | the same README, in the package | the same relative links | the same: the zip of the Go module holds `docs/` (tried) |
| A program | the tokens, the views, the contract | the description beside each value | none of the pages: they are for who composes |

Today the same reader has a README of 5,868 words, and no page on a slide. Counted by `source/words.py`.

### The measure

Two agents that knew nothing of Armorer each made again three works of the inventory, one on each form: W1, a page
with a result; W2, an interface; S1, a slide with a result. I judged them, row by row, in `source/judged.psv`.

| | Form A, rules in the data | Form C, rules in pages |
| --- | --- | --- |
| Of the 12 wrong choices of today: gone | 9 | 9 |
| not tried: both chose a result of 63%, so "from a hundred in its unit" (D17) was only read | 1 | 1 |
| back: a table for two values (D13), the sign of the error (I8) | 2 | 2 |
| New wrong choices | 6, five on the slide | 1 |

On the slide, the case of this increment: 9 wrong today, 0 of them back in either form, 5 new in A and none in C.

- **What it suggests strongly: taking the rules outside works.** Nine of twelve go in both forms, and the two that
  come back break rules that no draft holds yet: increments 2 and 6 write them.
- **What it does not say: which form is better.** One run for each form, judged by who wrote the drafts. C had a
  finished slide to copy, and its agent copied it, down to a sentence; A had none, since data cannot hold one, and its
  conversion lost the table of the text styles. The 6 against 1 measures that too.
- The agents had the runs of the disks, which the trial of the inventory had not: it may explain D7. The corrected
  drafts were not tried again, and one text and a platform were tried by no agent.
- An earlier count of this report, 4 against 3, was wrong: it left out four breaks of A. The critic found two.

## Non-goals

- **No public site.** The form allows one later: GitHub Pages can publish any folder through a workflow.
- **No rule changes.** Clashes 1 to 3 and 6 of the plan stay; a sentence in the README settles clash 7.
- **Space and shape** come last: the user is revising them. A component has no page: there is none yet.

## Choices

Drivers, in this order, for each choice: **one home** (principle 9); **a test that holds it** (4, 11); **steps to the
rule** (the design characteristic "the reader needs to find the result"); **cost to change it** (17, 10).

### 1. Where a rule lives

| | One home | A test that holds it | Steps, for the slide | Cost to change |
| --- | --- | --- | --- | --- |
| Today: `.ai-docs/`, README, descriptions | no: the README repeats 25 descriptions (measured), most rules are inside | names and links of the README | no route to a slide | - |
| A. All in the data | yes, but the 193 rules that join several things go in the description of a group, and which group is a guess (inferred) | values and names; no picture, table or example fits (the format: a description is plain text) | README, then a generated text of 8,610 words (tried) | high: 193 rules out of JSON strings |
| B. One text | yes, but the 74 rules of one thing stay in descriptions, as the format wants: two places all the same | the same as C | 1 file, 9,815 words at the end (computed) | low: cut it at its headings |
| **C. By kind of rule** | yes: 74 in descriptions, 193 in pages and README | 24 of 30 faults (tried) | 4 files, 3,958 words at the end (computed as B) | low: a page is Markdown |
| D. A web platform | yes | its own tests, to write | 1 address | high: a site, an address, a tool to keep |

- **Why C wins.** Against A, on the test: only a page holds a table and an example that a test reads, and on the cost
  to change. Against B it ties on the first two drivers and wins on the third, by 2.5 times fewer words for who reads
  a file whole. It also gives each increment a file of its own to write and to review.
- **What it loses on:** two places, and one must know which: choice 2. A slide needs three pages.
- **The strongest case for B:** with an index and headings, who jumps reaches the same section in as many steps. One
  file has no wrong page to open, no links to break between increments, and no two texts that disagree: the critic
  found such a pair in these drafts. Three of the four small systems of the research keep one text, though it puts
  Armorer past the longest of them. What decides is who reads a file whole, as an agent does. In a test of Atlassian
  one file reached 30% of what its system says and a server 80%, with the most tokens: a vendor's, on a far larger
  system, "not conclusive" in its words. **It is a close call, and cheap to turn round:** B is C with its pages
  joined.
- **Rejected.** A, on the test: it would win if programs were the main readers. B, on the steps: it would win if the
  whole text were little more than what one work needs. D, on the cost: with readers outside, whom a repository does
  not serve.
- **Risk:** the pages go stale while `.ai-docs/` moves on. Mitigation: To decide 2. Proof: none, a hope until then.
  **Confirmation:** the tests of choice 2 and 3. **Critique:** the count against B compared two stages; now one.

### 2. How who writes knows where a rule goes, and how a test sees it

**The question to ask: does it say when to take this one thing, or what to take in its place? Its description. Does it
say how two things stand together, or where one stands on what you make? A page.** So "ink up to 36 px; above,
`color.text.display`" is of `color.text.primary`, and "the violet is never a text, a link or a state" is of
`colour.md`. "Four times as wide between the levels" joins the tie and the step: it is of `slide.md`, and the
description of `mark.tie` loses it. A description may name one other token, the one to take beside it or in its place:
of 97, one names more, `type.label`, which increment 3 corrects.

| The mistake | The test that sees it |
| --- | --- |
| A rule in both places, or in two pages | `TestARuleStandsInOnePlace`: no seven words in a row stand twice. Against the descriptions, at six it flagged chance phrases, and at seven the 25 hits were repeats. Between two pages it also stopped four chance phrases, which I reworded |
| A rule on one token, in a page | `TestAPageOnASubjectJoinsTokens`: a sentence of a subject page never names one token alone |
| A rule that joins tokens, in a description | `TestADescriptionSpeaksOfItsOwnToken`: a description never names two others |
| Any of these, in new words and without the name of a token | **none**. A person reads the page against the rows of `homes.psv` |

**The last row is the weak point, and it happened here.** The test found two repeats in my own drafts. The critic,
reading, found six rules said twice in new words, with every test green. I then read all 90 rules of this increment
against the drafts: two more were said twice and two, C14 and C38, were nowhere. All are corrected but one on type,
which waits for increment 3. So each increment is read the same way, rule by rule, and its pull request says so. The
repeats of today that stay in the README wait for their increment: 24 word for word, which the test counts, and the
paragraphs on space, motion, type and the contract.

Options: a register of the homes shipped with the pages (rejected: a second text to keep, principle 10); a line in the
guide and no test (rejected: the 25 repeats of today came that way). Risk: a true sentence is stopped; mitigation: a
link. Confirmation: the three tests, and the reading.

### 3. What holds rule, value and example together

| What a page says | Held by |
| --- | --- |
| the name of a token | it exists in the data |
| a value in a table, sums and multiples too | computed again from the token: 20 values of `slide.md` |
| the sizes in `slide.html` | equal to the tokens of a slide: 14 |
| the runs, the two values, the number of the claim and the colours of the slide | equal to the result on `results.md` |
| an example of a result and the claim it gives | read by Armorer's own reader; the claim must be the one written |
| *Refused* | an example beside it that the reader must refuse |
| a link, and the way from the README to each page | it is there |
| `slide.png` | **nothing yet**: 1c renders `slide.html` in the test with the pinned browser and compares. The bytes were equal twice on this machine; in CI it is to be seen |
| **every other sentence** | **nothing: a word turned round, "slower" for "faster", or a value given to the wrong part passes** |

**How many rules stay only words.** By what the inventory says holds each (`source/homes.py`):

| | Held by a test | Only its value is held | Refused by the reader of a result | Only words |
| --- | --- | --- | --- | --- |
| The 90 rules of this increment | 41 | 18 | 0 | 31 |
| All 271 | 73 | 49 | 22 | 127 |

"Held" is about Armorer: its roles keep the rule. **On the work of who uses it only the 22 are checked**, and what the
style sheet does by itself. The README says so for pages and descriptions together, and so do each page and
`roles.md`. A test for a rule in words would copy the sentence, and fail at each rewording.

Options: values written by hand with no test (rejected: 17 tests read today's README for this very reason); values
generated into the pages (rejected: a program never patches the text of a file, principle 12, and a page would become
a template). `roles.md` is generated since it is wholly a copy of the data. Confirmation: `source/faults.py`.

### 4. What happens to each text of today

| Text | Stays | Moves |
| --- | --- | --- |
| `README.md`, 558 lines → 280 → about 90 | what Armorer is, the characteristics, the view, the door to the pages | colour and web to `docs/` in 1; "A result as data" in 2; the foundations with their subject; "Proposed first trial" and "What comes next" leave if the user agrees (the plan, To decide 3) |
| `CHANGELOG.md` | whole: what changed, never how to use it | the lines that name the README name the page |
| descriptions | whole; they are a home | they lose what joins tokens: `mark.tie` in 1c, `type.label` in 3 |
| `AGENTS.md`, `CLAUDE.md` | for who builds Armorer; no usage rule | the Map gains `docs/` |
| `.ai-docs/topics/` | reasons, rejected options, open points | a rule that got out leaves a pointer to its home |

Confirmation: `TestARuleStandsInOnePlace`, but for `.ai-docs/`, which no test of the code may name: review alone.

## Conflicts

- **One home against few steps:** a slide needs three pages. One home wins; the pages link to each other.

## Pre-mortem

1. *New rules went on being written inside, and the pages aged.* The likeliest. Changed: To decide 2 proposes the line
   that every session reads.
2. *A rule is said twice in new words, and the two part.* It happened in the drafts. Changed: the reading, by rule.
3. *The seven words annoyed, and the test was taken off.* Changed: links do not count, and it names both places.

## Doors and blast radius

| Choice | Door | Until |
| --- | --- | --- |
| The names of the pages and their headings | two-way | someone links to them from outside: from 1.0.0 a moved page leaves a pointer |
| `roles.md` beside the views | two-way | 1.0.0 |
| A public address, a platform | one-way; **not opened here** | the user wants it |
| The internal notes in the package | two-way **until the first tag**: a published version of a Go module stays for ever | increment 0 |

If it is wrong, only the docs and the tests stop: no product reads Armorer yet. `task test:unit` says it.

## Surface

None: no service, permission, key or dependency. The generator writes one more file in a folder it already writes.

## Data and code

One deployment. The sentences on one thing are data, the pages are text.

## Tests

All are unit tests, on the machine of the user and in CI, under a second in all: the seven of choice 3 and the three
of choice 2, in `armorer/docs/`, and those of `internal/roles`. `source/code.diff` holds them as tried. With the
README cut, 17 tests of `tokens/` fail because they read what moved, and 2 of `cmd/generate` because they list the
files. Each is pointed at the page that now holds the text; none is dropped.

## Plan

Lines are added plus removed, from the drafts; those of 2 to 7 are inferred from 44 words a rule.

| # | What | Files | Lines |
| --- | --- | --- | --- |
| 0 | The internal notes stay out of the package: a `go.mod` in their folder. The zip goes from 173 to 3.3 MB (tried) | one file | 5 |
| 1a | Colour and the program; the list of the roles; the ADR of the structure | `docs/colour.md`, `docs/program.md`, "Use it" of the README, `internal/roles/`, `cmd/generate/`, `scripts/generate`, `roles.md`, `docs/docs_test.go` (names, links, index) | about 780 |
| 1b | The web page leaves the README | `docs/web.md`, `README.md`, the tests of `tokens/` that read it | about 700 |
| 1c | The slide with a result, and one home | `docs/results.md`, `slide.md`, `slide.html`, `slide.png`, `docs/home_test.go`, the tests of values, example and render, `mark.tie` | about 850 |
| 2 | Results whole, cover, sheet; "A result as data" leaves the README | `docs/results.md`, `cover.md`, `sheet.md`, the contract | about 700 |
| 3 | Type | `docs/type.md`, `type.label` | about 350 |
| 4 | The README without its old plan: a proposal, which the user sees before a line goes | `README.md` | about 100 |
| 5 | Motion | `docs/motion.md`, the README | about 300 |
| 6 | Icons: waits for the files of the signs | `docs/icons.md` | about 250 |
| 7 | **Space and shape, last** | `docs/space.md`, `web.md`, the README | about 350 |

Each ships alone and is reverted alone. Each also rewrites the docs of its paths in `.ai-docs/`, leaves the pointer in
`topics/`, and adds its line to the changelog. 1a also touches the Map of `CLAUDE.md` and `AGENTS.md`. Until 1b the
links of 1a go to the README, and until 1c no page names `results.md`. Built alone in a scratch copy, 1a and 1b pass
the tests of names, links and homes; the web page before colour was red.

## Rollout

A merge to `main` is the release: no package, no site. Old and new never stand together, since each text moves in one
commit. After each: open `armorer/` on GitHub and follow the row of what you make to its page. Back: revert it.

## To decide

Asked on 2026-12-25 to the session `manager-sessioni-claude`, to which the user delegated the decisions of that day.

| # | Question | Recommended | Answer |
| --- | --- | --- | --- |
| 1 | Is this the structure: `armorer/docs/` with a page for what you make and one for each subject, and the rule of one thing in its description? | yes. If you would rather have one text, B is as easy to start from these drafts | **Yes, this structure** (decided by the manager session, on the user's delegation). A two-way door: the user can still change it on seeing it |
| 2 | Two lines of rules, below | yes to both, with 1a: without them new rules go on being written inside | **Open: they wait for the yes of the user in person.** Until then the manager session puts the rule in the prompt of each increment |
| 3 | The trial that would tell the forms apart: nine new runs, three for each form, and a judge who knows neither. About 2.1 million tokens for the runs, at the 231,000 of each run here, more for the judge, and half an hour, inferred. It needs the user to lift the limit of three subagents | not now: only a gap of several mistakes would show, and turning C into B is cheap | **Not now** (the manager session, on the same delegation). It stays an open point, with its cost |

The lines of question 2, word for word:

- `CLAUDE.md` and `AGENTS.md`, in "`.ai-docs/` is Claude's": "A rule on how to use Armorer has one home, outside: the
  description of the one thing it is about, or the page of `docs/` that joins several. The increment that ships it
  writes it there, and leaves in `.ai-docs/` its reason, the rejected options and a pointer."
- `/implementa`, the line on a sentence that tells a reader what to do: "in `README.md` or in a schema" becomes "in
  `README.md`, in `docs/` or in a description", and "A rule written in two places is whole in both" becomes "A rule is
  written in one place, and the others link to it".

## Independent critique

- Level: normal, because every door is two-way until 1.0.0.
- Critic: `.claude/agents/critic.md`.
- Count: 10 findings: 10 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 176,048 tokens, 3 minutes.
- Trials: the two of "The measure": 230,689 and 232,197 tokens. With the critic they are the three subagents of a run.

Brief, reply and verdicts are in `critique.md`, in the folder beside. The strongest objection: "one home" was not true
of the drafts, with every test green. It ended in corrected drafts, a reading rule by rule, and a goal that says so.

## Sources

- The request, the plan and its inventory (`4eef26f0`); the research `2026-12-25-landscape-usage-rules.md`, in the
  worktree of its session, for the four forms and the numbers of Atlassian.
- The Figma file of the brand, read on 2026-12-25: its colour cards have the form "Meaning, used for, not used for".
- The signed slides of `.ai-docs/reports/systems/2026-12-24-composition-of-media-3/`; `topics/design/data.md` and
  `composition.md`; the Design Tokens format 2025.10 (`882ebd67`); `github/docs`, on 2026-12-25; `x/mod` v0.43.0.

**Not verified, or found on the way:**

- How a person finds a rule: nobody tried. The space between a claim
  and its drawing: its token is gone, and the revision of the space must give one.
- The signed slides set the source and who signs in the secondary ink at weight 400; its description asks for 500, and
  names "axis titles" and "ticks", which no signed drawing has. The draft uses the primary ink. Increment 2 settles it.
- Whether a check of the repository objects to a second `go.mod`: increment 0 tries it.
