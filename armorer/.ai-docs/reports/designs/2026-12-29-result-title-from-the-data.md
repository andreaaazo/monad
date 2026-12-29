<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of the title of a result, put together by the data, 2026-12-29

- Skill: `/progetta`
- Commit: `2481a2a8`, in the worktree `title-from-the-data`.
- Answers: the open point "To decide before 1.0.0: whether a title is put together by the data" of `.ai-docs/code/results.md`, which ADR 0152 left.

Words used here: the *contract* is `results/result.schema.json`, what a result may hold. The *reader* is `internal/result/`, which judges a result and writes its texts. `holds` and `unclear` are the two titles that a person types today, one for a difference that holds and one for any other end. `whole` is a phrase of `words`, what was measured as a slide says it: "{word} time to set the clock right". The *register* is `results/monados.json`, the words of each measure of monados.

## Summary

- **The title is the sentence that a slide says already, from the same parts:** "Less wait for the passphrase at boot with monados than with NixOS, VM". Nobody types a title any more, and `title` leaves the contract.
- **It ends with the conditions, in short.** Where no slide can be written, of one run, three things, an outcome or a trend, the title is the measure, as it is today of a result with no title.
- **54 texts by hand still end in a title, and any of them can lie:** 23 phrases, as "{word} time saved"; 24 conditions in short, as "not true" for "VM"; and 7 names. Each is written once in the register, and not once for a title. A person reads each once, all together, in one table that is generated, so a new one is seen in the diff. The closed list of words leaves the titles, and stays for the phrases.
- Two increments: the table, then the title. The draft of the title takes 633 lines out of the reader and the schema and adds 43 (`source/1-title.diff`).
- Level: normal, one critic, as it was asked. Nothing is published, no program asks for a title yet, and what is taken out can come back as an optional member: a two-way door.

## Goals

The problem: a person types a title, the data writes one of its two words, and a closed list of English words tries to stop what turns them round. Each reading of that list found another way (ADR 0152), and it never looked at `unclear`: of runs that mix, "cargo is faster than make" and "cargo wins" are printed today (`source/tries.txt`).

| Goal | Met when |
| --- | --- |
| G1. No title says what neither the data nor the register does | a typed title is refused by name; every word of a title that is not one of the 54 texts, or a measure, is written by the reader |
| G2. Two titles that say opposite things say why | no two published results have the same composed title, and each has its conditions |
| G3. What a person must still read is little, named, and seen when it changes | 54 texts, in one generated table |
| G4. Nothing that the user signed goes away without a row | the 13 signed titles stand beside the new ones, below and in a test |

**The parts of the request that do not hold whole:**

- "A false sentence cannot be written": it can, in the 54 texts. In `whole`, of 11 false or empty phrases tried, 7 are refused, and "{word} time saved", "{word} time far from needed", "{word} time by a factor of ten" and "{word} time, or so it seems" are printed. In a condition: "Less time to build an image with cargo than with make, not true" is printed, where today the same words after a typed title are refused.
- "In place of the list of forbidden words": the list leaves the titles, and stays for the phrases, where it costs no honest one of 99 (ADR 0152).

Asked, and answered by the session `manager-sessioni-claude`, delegated by the user, on 2026-12-29: "To decide", below.

## Non-goals

- **A title for three things, an outcome or a trend.** `words` says two things, and a trend has no canvas yet. The measure stands there: it claims nothing, so it is true. Each can come after 1.0.0, as words that a kind may have.
- **A closed form for `whole`.** It is on every slide, and signed: another design, if a false phrase is ever met.
- **A title on a slide or on a cover.** A cover never has a title that states a result (the user decided, ADR 0100), and the piece of a slide has no place for one: its claim and its sentence stand there, with the number (`slidesWith()` in `spoken.go`). The title is of a page.
- **Holding a page to its title.** `Check()` reads the claim and what proves it, and no program draws a page yet: the one that does takes `Title()`.

## Choices

Drivers, in order: **1.** a piece met alone is true (ADR 0103). **2.** The contract gets smaller, never one more list (ADR 0118: "the round on words is closed"; principle 10). **3.** What a person must read again is little. **4.** The title sounds as a person would write it.

### 1. What a title is made of

| Option | 1. True | 2. Smaller | 3. To read again | 4. How it sounds |
| --- | --- | --- | --- | --- |
| Status quo: typed, with a closed list | no: 10 of 10 false titles tried pass, and 5 of 6 `unclear` | no: the list grew at each reading | each title, with both words | best |
| The thing in a field of its own, a verb of a short list, the two words, a complement | the complement is free text: "in no time", "by a factor of ten" | no: the list stays, and one of verbs is added, with three fields | each complement | good: "monados writes the programs faster". It cannot say 38 of the 82 honest titles tried, or 29 with a complement first (ADR 0152) |
| **The sentence of a slide, from `words` (chosen)** | but for the 54 texts, which slides and covers print today | yes: 633 lines out, 43 in | 54 texts, once | fair: the slides are signed in this form |
| The measure and a word of its unit: "Programs, written: faster with monados than with disko" | yes, nothing is typed for it | yes | none | poor: "Clock one hour ahead, right after, median: more with monados" |
| The measure alone | yes | most of all | none | it says no result: a page of ten has ten labels |

- **Why it wins:** on drivers 2 and 3 over each typed form. On 1 it leaves the texts of the register, which slides and covers print today with the same words; a title typed for each result goes. It loses on 4 to a typed title: accepted, "no free text beats a better sound" (the delegated session).
- **The strongest case for the runner-up,** the measure alone: it cannot lie at all, and it is what all 154 published results have today, since none types a title. It loses because the page then opens with no result, and the sentence that says it is written, signed and held by the tests of the slides: it costs 20 lines. It closes every door at once, the conditions and the names too: if one of the 54 texts ever prints a false title, this is the way back, in one line.
- What would prove the choice wrong: a false phrase in the register, or a user who does not sign the sound of these titles.

### 2. What it says of its conditions

| Option | True alone | Length, of 126 titles |
| --- | --- | --- |
| None but `when` | no: of 23 measures 7 have opposite titles from a table to another, "Faster to write the programs with monados than with disko" and "Slower to write …", and 5 more claim in one what is not clear in another; 36 titles are said of 91 results | median 75 characters, 97 at most |
| **In short, at the end (chosen)** | yes: no title is said twice | median 92, 130 at most |
| Whole | yes | median 137, 232 at most |

- The conditions in short are those of a cover, "no AES, VM", already told apart by `TestPublishedResultsAreToldApart`.
- **No list reads the conditions** (decided by the session `manager-sessioni-claude`, for the user, on 2026-12-29). The list of ADR 0152 would stop "not true", "never", "hardly" and "tenfold" there, with "no" let pass for "no AES"; it would not stop "by a factor of ten" nor "or the contrary", and no list sees "bare metal" for "VM". "A list stops the words and not the lie, and ADR 0118 closed it." The table is what stands for it.
- **The longest, of 130 characters, in the real face** (`source/fit.py`): "Not clear if there are more synced writes of 4 KiB per second with monados than with plain NixOS, flush at no cost, large data, VM".

  | Where | Size | Lines, of the longest and of the median one |
  | --- | --- | --- |
  | a page, from margin to margin; in a column of 832 px | 30 px | 2 and 1; 3 and 2 |
  | a page of Product or Brand, the same two | 58 px | 3 and 2; 5 and 3 |
  | a phone of 390 px | 30 px | 6 and 4 |
  | a sheet of A4 | 27 px | 3 and 2 |
  | a slide, and a cover, which have no such title | 60 and 92 px | 2 and 2; 5 and 4, the whole cover |

  **Nothing gives way: it goes on to another line.** On a cover, where room is short, what the levels are gives way first, then the number of runs, and never a condition (`measured()` in `spoken.go`).

### 3. The names, and the order

- **The names are the short ones,** as on a slide: "disko" and not "the disko default". A page says the longer one in its sentence, below.
- **The word of the data comes first and the conditions last,** so titles in a list are told apart by what they say. "Not clear if" stands before them where nothing holds.

## What goes, what stays, what is lost

**What goes from the checks of today:** the two texts `holds` and `unclear`; the 12 pairs of words by unit, "at once" among them; the list of words that deny, for a title; "without", "compared with" and the comma that closes them; which thing a title names, and where; "most" in a title; its figures; `ErrTitle` and `ErrOther`. And `claims.most`, "the first series changes most", with its check and `ErrMost`: only a title said it, so nothing would print it (decided by the same session, the same day). It comes back with the words of a trend, as a minor version. `Title()` refuses nothing: it gives a text. With them go seven open points of `.ai-docs/code/results.md`: which series the title of a trend names, a title that names the wrong thing, one that names what is not there, a verb that turns the two words round, a name that they split, "at once", whose piece was next, and this choice.

**What a person can still write,** of what ends in a title. The table of the first increment has the first three:

| Text | How many | What holds it |
| --- | --- | --- |
| `whole` | 23 | starts with `{word}`, takes none of the list, names no thing |
| the conditions in short: of a table, of a `when`, of a measure | 15, 7 and 2 | no word that compares or counts |
| the names of the things | 7 | no word that compares |
| the measure, where there is no sentence | the name of a row, on every page today | no word that compares |

**What is lost,** which a typed title says and this one cannot:

- a subject, "the battery of monados runs out later"; the pairs grew and shrank, later and sooner, longer and shorter, larger and smaller, higher and lower, better and worse, and "at once";
- **two things that differ, in a result with no `words`:** the title is the measure, and does not say why, though a slide of the same result says "no words for a canvas: add it". No published result is so (`TestRegisterHasTheWordsOfEachResultAndNoMore`), and `README.md` says that a result with no `words` has the measure for a title;
- three things, a trend and an outcome: "After a silence, the card of `fast` answers at once";
- how a difference fails to hold, in words: "falls in two, and the date does not say which". The sentence of the page says it, "the runs mix".

**The 13 titles that the user signed, word for word.** They wait for the yes of the user before 1.0.0, with the others of `.ai-docs/reports/reviews/2026-12-26-implementation-result-published.md`. The numbers go on from its table. A pair in brackets is the one that the data chose from. The new ones have the words and the short names of the register, which the results of the drawings lack: with none, each would be its measure. **Rows 86, 88 and 90 become the same label,** for three studies of one measure; so do two measures of the memory, with a swap disk and without.

| # | Signed | New | Why |
| --- | --- | --- | --- |
| 78 | "On a simulated NVMe, monados writes the programs [faster\|slower]" | "Slower to write the programs with monados than with disko, desktop, VM" | put together by the data |
| 79 | "Reads of swapped memory, measured only once" | "Data that shrinks to a third, 99 reads of 100 under" | one run claims nothing: the measure |
| 80 | "Writing a large file, neither is clearly faster" | "Not clear if it is slower to write a large file with monados than with disko, desktop, VM" | put together by the data |
| 81 | "Signal Violet is as vivid as sRGB allows" | "Share of the largest chroma that sRGB shows" | three things of one value each: the measure |
| 82 | "Small reads of a simulated SSD come apart, by less than the rule asks" | "Not clear if there is less wait for a read of 4 KiB with monados than with disko, SATA, VM" | put together by the data |
| 83 | "A name looked up right after another takes as long, or nearly" | "Not clear if there is more time to find a name with monados than with NixOS, after another name, VM" | put together by the data |
| 84 | "After a silence, the card of `fast` answers [later\|at once]" | "Wait for the card after a silence, median" | three things: the measure |
| 85 | "Without AES in the processor, monados reads a large file [faster\|slower]" | "Faster to read a large file with monados than with disko, no AES, VM" | put together by the data |
| 86 | "With `fast`, the network goes silent for one of two times" | "Silence while moving to another access point" | an outcome claims nothing: the measure |
| 87 | "Each hue is most vivid at a lightness of its own" | "Largest chroma in sRGB" | a trend: the measure |
| 88 | "In ten days, no change of the silence holds" | "Silence while moving to another access point" | a trend: the measure |
| 89 | "Arctic sea ice [grew\|shrank] most in September" | "Extent of the Arctic sea ice" | a trend: the measure |
| 90 | "The silence of `fast` falls in two, and the date does not say which" | "Silence while moving to another access point" | a trend: the measure |

## Conflicts

- Truth against sound: truth wins, by driver 1.
- A title that says all against one that is short: the conditions win, since two opposite titles with none of them are the fault this work is for.

## Pre-mortem

1. **Somebody wants a better title, and types it on the page, where nothing checks it.** `README.md` says where words of one's own go, in the text under the title, and that `Title()` is the title.
2. **A false text enters the register,** "{word} time saved" or a wrong condition. The generated table changes, or `task check` is red; who reads the diff sees one row more, with both its words. This changed the plan: the table comes first.
3. **A study of three systems has ten labels for titles.** It is named in the non-goals, and opening it is a minor version.

## Doors and blast radius

- Two-way, until 1.0.0 and after it: `title` can come back as an optional member, a minor version. What cannot come back without a major one is what this takes away, a typed title in data that somebody has: nobody has any but the tests.
- Nothing is reached: no program calls `Title()`, and no published result types one. If it is wrong, the unit tests say so.

## Surface

None.

## Data and code

One deployment: none. The data keeps the words of each measure; the code has the order in which a title says them.

## Tests

All are unit tests, and run on the machine of the user.

| Test | What it holds |
| --- | --- |
| of the table, in `internal/register/` | each of the texts of a small register stands once, with both words of its phrase and where it is used; a text more is a row more; a register that cannot be read stops by name |
| `task check`, which runs `scripts/generate --check` | the table is in line with the register, byte for byte |
| rows of `internal/result/testdata/pieces.jsonl` | the title of a fall, a rise, runs that mix, too little, equal values, with "it is", "there is" and "there are"; of a result with no words, one run, a result missing, three things, no condition, a `when`; of an outcome, of pairs, of a trend, of answers |
| `FuzzEveryWordIsTrue`, `title_test.go` | reads each composed title from its own idea of the data, word by word, as it reads a slide; two false slips shown to it |
| `TestSchemaRefusesWhatLeavesTheContract`, `TestReaderRefusesByName` | one typed title of each kind that had one, and one `most`: "leave it out" |
| `TestSignedTitlesHaveTheirNewOnes` | `titles.jsonl` keeps the 13 signed texts, each beside its result and the title that the reader gives; the five that become sentences get there the `words` and the short names of the register |
| `TestPublishedResultsAreToldApart` | no two composed titles are the same |
| `TestPublishedResultsSayWhatIsListed` | the title of each measure, whole, in `says.json` |

Tried on the draft: 13 faults in `Title()`, 13 red, on nine cases; the verb of "not clear" was seen by none until a case had "there are". The 27 typed titles of the signed ones and of `found.jsonl` are refused by name. The dropped checks are held by that refusal: the 22 false titles of ADR 0152 are all typed ones. `most` out: the reader builds, and the title keeps its nine cases; the general test was not run without it.

## Plan

**1. The table of the texts,** `feat(armorer): list the words of the results that a person reads`:

1. `internal/register/`: reads `results/monados.json` and writes the table, as `internal/roles/` does the list of the roles: for each phrase its measure, the phrase, and how it reads with each word and where nothing holds; for each condition its short form, its long one and where it is; for each name the short one and the one of a page. Its form is in `source/texts.md`.
2. `cmd/generate` and `scripts/generate`: `results/generated/texts.md`, written by `task generate` and compared by `task check`. The script knows one folder today, `tokens/`: it gets the folder with each file.
3. Its tests; `README.md`, one line on where the texts are read; `.ai-docs/code/cmd.md`, a doc for `internal/register`, `.ai-docs/overview.md`, the maps of `CLAUDE.md` and `AGENTS.md`, `.ai-docs/code/results.md`, "The register of monados".

It is green alone: slides and covers print these texts today.

**2. The title,** `feat(armorer): write the title of a result from its data`:

1. `results/result.schema.json`: `title` out of the three kinds and of `definitions`, with the rules between members that name it, whole: a conditional left with nothing to say goes too. `most` out of `claims`. `denies`, `claimed` and the texts of `claims` say what they are for now.
2. `internal/result/`: `title.go` as in the draft; out of `words.go`, `contract.go`, `trend.go`, `ends.go` and `judge.go` what only a title used; `Title()` gives a text and no error.
3. The tests above; out of `refused.jsonl`, `taken.jsonl`, `found.jsonl`, `examples.json`, `pieces.jsonl` and `verdicts.jsonl` the titles and `most`, with each case that has no other point; `random_test.go` types none. To `titles.jsonl` the `words` and the short names of five results.
4. `README.md`: "`title`" goes, and `most` from `claims`; the list of words moves whole to `phrase`, which points there today; one bullet says what the title is, that a result with no `words` has its measure, and where one's own words go. `CHANGELOG.md`.
5. Docs: `.ai-docs/topics/design/data.md` and `data/contract.md`; `.ai-docs/code/internal/result.md` with `words.md`, `verdict.md` and `unheld.md`; `.ai-docs/code/results.md` with `random.md`, its seven open points and the line of the plan; the `Details:` of ADRs 0118 and 0152.
6. ADR 0156, written with this design: its "Confirmation" gets the names of the tests.

## Rollout

Each takes effect at the push, and changes nothing for anyone. After it, `task test:unit` from `armorer/`; red there is the signal to revert.

## To decide

Asked on 2026-12-29 of the session `manager-sessioni-claude`, which decides for the user:

| Question | Recommended | Answer |
| --- | --- | --- |
| What the title is made of: the sentence of a slide, or the thing, a verb and a complement | the sentence of a slide | the first: "no free text beats a better sound" |
| Its conditions: in short at the end, or `when` alone | in short | in short: "two opposite titles without their conditions are the exact fault this work is for"; what gives way is never the condition |
| After the critic: a list for the conditions in short, or none | none | none: "a list stops the words and not the lie"; and the texts are read together, in one generated table |
| After the critic: `most` goes with the title, or stays | it goes | it goes, with its check |
| The 13 signed titles: they go, or `unclear` stays | they go, each with its row | they go, word for word beside the new ones, and wait for the yes of the user before 1.0.0 |

## Independent critique

- Level: normal, one critic: a two-way door that reaches nothing.
- Critic: `.claude/agents/critic.md`.
- Count: 8 findings: 8 accepted, 0 rejected, 2 of them to decide and answered; 0 withdrawn, since nothing was rejected. 0 blocking, 5 important, 3 minor. Cost: 149,000 tokens, 4 minutes.

### Brief

Whole in `2026-12-29-result-title-from-the-data/critique.md`, "Brief".

### Reply

Whole in the same file, "Reply".

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| C1 | Accepted, important. The design said that one text can lie, and the conditions in short and the names end in the title too. They are counted and named, 54 in all; no list reads them, as was decided; and they are read together, in a table that is generated, the first increment | "To decide"; `source/texts.md` | work: the author listed them in one table, and wrote another number in the summary |
| C2 | Accepted, important. Two things that differ, with no `words`, have a label for a title, and it was not among what is lost. It is, and `README.md` will say so. `Title()` stays with no refusal: a page with its measure for a title is true | read | none |
| C3 | Accepted, important. The 13 signed results have no `words`, so the test could not give the new ones as the table has them. The plan adds them | the signed results, through the draft | work: the author tried them with the words of the register, and did not write so |
| C4 | Accepted, important. Nothing prints `most` once the title goes. It goes with it, as was decided | the draft builds without it, 161 lines less | held: principle 5, no dead code |
| C5 | Accepted, important. The title of a page of Product or Brand is 58 px, and only 30 was given. Both are in the table, with the script | `source/fit.py` | work: the author had measured it, and left it out |
| C6 | Accepted, minor, fixed in the draft: three conditionals of the schema and one of the trend had nothing left to say | `source/1-title.diff` | none |
| C7 | Accepted, minor. Three signed titles become one label, and the design says so beside their table | read | none |
| C8 | Accepted, minor. With `when` in short the median is 75 and the most 97: the author had counted it in full. ADR 0100 speaks of a cover alone; for a slide the design names the code | counted again | none |

The strongest objection, C1, is in ADR 0156, "Critique".

### Rebuttal

None: no finding was rejected.

## Sources

Read on 2026-12-29, at `2481a2a8`:

- `results/result.schema.json`, `results/monados.json`, `results/testdata/`; `internal/result/`; `README.md`, "A result as data".
- ADRs 0100, 0103, 0110, 0111, 0114 to 0118, 0152 and 0153; `.ai-docs/code/results.md`; `.ai-docs/topics/design/type.md` and `composition.md`; `.ai-docs/principles.md`; `.claude/skills/revisiona/checklist.md`.
- `source/two_ways.txt` of `.ai-docs/reports/reviews/2026-12-26-implementation-result-canvas/`, for the 82 honest titles.
- `scripts/generate`, `cmd/generate/` and `tokens/generated/roles.md`, for the form of a generated list.
- The widths: Barlow Medium of `fonts/barlow/`, at the sizes of `.ai-docs/topics/design/type.md`, "The roles", by `source/fit.py`, with fontTools 4.61.1 and Pillow 12.1.1.
- The Figma file, read whole that day for the work before: it has no rule on titles of results. "Use real data, code and measurements to support technical claims", and conviction "without exaggeration".

Not verified: how the titles look on a page, since no program draws one; and the full change of the tests, which the draft does not make.
