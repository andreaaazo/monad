<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of the slides, the sheets and the covers of a result, 2026-12-26

- Skill: /revisiona
- Commits: `435c750f`, `2dc527e4` and `7f66c871`, over `19e5e7d8`, on the branch `feat/write-the-words-of-a-canvas`.
- Report of the author: `.ai-docs/reports/reviews/2026-12-26-implementation-result-canvas.md`, read after my own look at the code.

Words used here: a *canvas* is a slide, a sheet of A4 or the cover of a link. A *form* is one way to write a piece, the fullest first. The *phrases* are the three of `words`, for a canvas, and `phrase`, for a page. A *thing* is one of the two that a result compares. The *general test* is `FuzzEveryWordIsTrue`, which reads 8,000 random results at each run; the *listed cases* are those of `internal/result/testdata/`. A *fault* is a change planted in a scratch copy, which a test should see.

## Verdict

**Ready with fixes.** No finding blocks: nothing calls this code yet, and what the data itself writes is right in every case tried. Seven findings are important: five let a false or an unsaid thing on a canvas or in a title, one refuses honest phrases with no way out, one is a test that only luck makes red. Nine are minor.

Level full, named by the user. First review of this work.

## Findings

"Reproduced" means printed in a scratch copy, from my own data: two programs build one image, make in 38, 39 and 41 s and cargo in 25, 24 and 26, so cargo is the faster. All the results are in `2026-12-26-result-canvas/source/cases.py`, and what the code says of them in `cases.txt`. To run them again, from `armorer/` of a scratch copy at `7f66c871`, where `<folder>` is that `source/`:

`mkdir cmd/try && cp <folder>/try.go.txt cmd/try/main.go && go build -o try ./cmd/try && python3 -I <folder>/cases.py | ./try`

1. **A phrase can name one of the two things, and a cover then says the contrary of the data** (`internal/result/words.go:317-329`, `checkPhrases()`).
   - `whole` "{word} time with make": the cover says "36% / less time with make, s: / cargo: 25, make: 39". make is the slower one. "{word} time that make takes" gives "36% / less time that make takes", and "{word} time to build without cargo" gives "36% / less time to build without cargo", where cargo wins.
   - A slide says "36% less / time to build without cargo with cargo than with make: 25 s, not 39.", and a page "in the time that make takes: 25 s with cargo, 39 with make".
   - The title has rules for this: which thing it may name, and never "without" one, since "what is done without one is done by the other" (`README.md`). The phrases of the canvases came with this change and have no such rule, and no doc says so. `README.md` asks to read each phrase with both its words, and "less time with make" passes that reading.
   - Fix, tried in `source/names.diff`: the reader refuses a phrase that holds a name of a thing, its short or its said, and says "write what was measured without the names of the things: the reading says both". The four false texts are refused. No phrase of the listed cases, of the examples and of the results found is lost: 75 different ones, none with a name. What turns red are the random results, whose hand-written rules do not know this one, and the row "four things", which is now refused earlier.
   - The schema cannot see it, so it joins the list of `README.md`, with its rows of `refused.jsonl` and its check in the general test. Not a line in `README.md` alone: a person who wrote the phrase has already read it. Its cost is a thing called by a common noun of its own phrase, as "read": who writes it gives the phrase another word.
   - Important. Reproduced. Found by me and by critic A (A2, for "without").

2. **A slide and a sheet do not say what a line is made of** (`internal/result/spoken.go:176-189`, `each()`).
   - With the `basis` "the median of 5 builds in a row" the page says it, and the slide says "Each line is a build, from the lowest; each value is the median of the 3." A line is there the median of five builds. Under the heading "How it was measured" the sheet says the same.
   - `.ai-docs/topics/design/data/contract.md` says that a slide and a sheet "say all: … what a line and a value are". The design had left the question to this piece: it "say[s] there whether it has room". Neither the docs nor the report of the author say it. `README.md` does not tell the writer either, and `Check()` refuses a slide where the words were added by hand.
   - The signed slides leave it out too, so no row of the 45 shows it, and no listed canvas has a `basis`.
   - Asked: do they say it? **Decided: yes, in the words of the page; the cover leaves it to its page, and `README.md` says so** (question 1 of "To decide"). Fix, tried in `source/basis.diff`: `each()` ends with the sentence of the page, `based()`. The label is then, as it is printed: "Each line is a build, from the lowest; each value is the median of the 3. Each build is the median of 5 builds in a row."
   - Two tests turn red with it, and have to learn it: the general test, and row 9 of the signed ones, whose slide says now "… Each run is the median of 3 moves." and joins `signed.differs.jsonl` with its reason. It needs a listed canvas with a `basis` too.
   - Important. Reproduced. Found by me and by both critics (A1, B1).

3. **A title that follows the rule of `README.md` can still say the contrary of the data, by a word that compares** (`internal/result/title.go:102-117` and `:151-157`).
   - "Compared with cargo, the image is built [slower|faster]" is printed "Compared with cargo, the image is built faster", of the faster cargo. So are "Unlike cargo, the image is built faster", "Before cargo, the image was built faster" and "Without a network, or cargo, the image is built faster": `checkWithout()` stops at the first comma.
   - `README.md` says that before the two words a title names "only the thing that is compared with the first": all four do. "Than" is refused there, and these words do its work. The list of what passes unseen ("far from", "by a factor of ten", "much", "in every run") does not name them.
   - The honest ones have a way out: "The image is built [slower|faster] compared with make" is refused with "name cargo before the two words, and only make after them".
   - Asked: close them, or name them in `README.md`? **Decided: close them** (question 2). Fix, not tried: the rule that refuses the name of a thing after "than" holds after "compared with", "compared to", "unlike" and "versus" too, and "without" reads on past a comma that "or" or "and" follows, so that "Without a network, cargo builds…" still passes. "Before cargo" has honest uses, so `README.md` names it among what a person reads. With rows of `refused.jsonl`, and the honest neighbour of each in `taken.jsonl`.
   - Important. Reproduced. Found by critic A (A3, and A4 for the comma).

4. **A unit that multiplies says a false amount** (`internal/result/words.go:536-562`, `checkUnit()`).
   - Unit "times", from 3 to 6: "3 times more / space on the disk with cargo than with make: 6 times, not 3", and on the cover "3 / more times the size of the source". It is twice as much. The unit "x" gives "3 x more" (critic B).
   - "times" is refused in a phrase and in a title for this very reason, and the unit stands right beside "more". A size against its source, or a playback speed, is a natural use, and no doc names it.
   - Asked: refuse it, or name it in `README.md`? **Decided: refuse it** (question 3): times, x, × and what ends in fold are no unit, and the refusal says what to write in its place, with an example, as "write the size in its unit, as MiB, or as a share, in %". No unit of the cases, of the examples and of the results found is lost.
   - Important. Reproduced. Found by critic B (B2).

5. **"fails to" and "stops being" are closed in one form alone** (`internal/result/words.go:38-41`, `denying`).
   - "Builds with cargo fail to end [slower|faster]" is printed "Builds with cargo fail to end faster", of the faster one. So are "Builds with cargo stop being faster" and "cargo failed to be faster". Neither `README.md` nor ADR 0152 says that the other forms pass.
   - Asked: close them, or name them? **Decided: close them** (question 5): fail, fails and failed before "to", and stop, stops and stopped before "being", in the reader, in the schema, in `README.md`, in ADR 0152 and in the list of the test.
   - Important. Reproduced. Found by critic B (B3).

6. **An honest phrase is refused with no word on how to write it** (`internal/result/words.go:323`; `internal/result/title.go:84-97`).
   - "in the time to start with no network" and "in the time to read a file, not in cache" are refused with "say what was measured, with no word that denies or multiplies, and no amount". "Without a network" passes. The refusal of a title says so; that of a phrase does not.
   - "times" and "fold" refuse words that neither deny nor multiply: "response times", "build times", "scaffold", "unfold". A title is told to "leave it out" and to say "without", which helps with neither. For a unit of time "response times" is the most likely of all. ADR 0152 lists the honest titles that it loses, and none of these.
   - Asked: change the words of the refusal, or let the words pass? **Decided: the list stays, and the refusal and `README.md` say what to write** (question 4): "time" in the singular, "without" in place of "no" in a phrase too, and another word for one that ends in fold.
   - Important: the third of the things that this review was asked to weigh. Reproduced. Found by me, by critic A (A5) and by critic B (B4, as minor).

7. **Only luck sees a slide that says "49 s, not 49"** (`internal/result/spoken.go:333`).
   - Two levels can be written alike and differ: 49.41 and 48.9. The code is right, "49 s with both". With `first == second` made true of equal levels alone, a slide says "49 s, not 49", and every listed case is green.
   - The general test sees it when a random result has the case: 21 runs of 22 in the trials of this review, none of one in that of critic B. A red would fall on another pull request, at random. The published results hold such levels.
   - Fix: a row of `canvases.jsonl` with runs 48, 49.41, 50 and 47, 48.9, 51. In `source/faults.txt` the fault is green on the listed cases; it must be red there.
   - Important: a missing test. Reproduced. Found by critic B (B5).

8. **A phrase can end with a full stop, or hold two spaces** (`internal/result/words.go`, `wordAlone`, and `ending`, which reads the basis, a `long` and `missing` alone). "36% less / time to read a file. with cargo than with make: 25 s, not 39.", and on the cover "less time to read a file., s:"; "{word}  time" is printed "less  time". Fix: the reader and the schema refuse both, as they do for the basis, with a row each. Minor: a false sign, and not a false fact. Reproduced. Found by critic A (A8).

9. **The unit can be said twice, or never** (`internal/result/spoken.go`, `labels()`; `internal/result/words.go:536-562`, `checkUnit()`).
   - `difference` "{word} {unit} at rest" with `whole` "{word} wakeups at rest", unit "wakeups": "19 wakeups more / wakeups at rest with cargo than with make". Of a unit that starts with per, critic A printed "60 / more reads per second: / … / Per second, median of 3 runs, VM".
   - Unit "in", inches: the preposition of "{word} rain in a day" is taken for it, and the cover says "57% / less rain in a day: / cargo: 21, make: 49" with no unit anywhere.
   - Fix: a cover does not add the unit that its claim already has; and `README.md`, at "each of the three phrases says the unit", says that a unit which is also a common word needs `{unit}`, and that `whole` leaves the unit out where `difference` has its place. Not a refusal of the second: `found.jsonl` holds one such result, and twice is not false.
   - Minor: no study counts in inches, and twice is not false. Reproduced. Found by me; the case of "per second" by critic A (A9a).

10. **The verb and the ways of `words` are not held to its two words** (`internal/result/words.go:485` and `:581-588`). `there are` with slower and faster: "Not clear / if there are faster to copy a disk with cargo than with make". `short` and `long` of MiB: "57% less / memory at rest with cargo than with make: 21 MiB, not 49. No build of make is as short." The contract refuses "time" of MiB, and not this. Fix: one line in `README.md`: read `verb` and `ways` with the two words and the unit, as each phrase. Not a closed rule: it would refuse 6 of the 45 results tried with the signed code, whose packets, fragments and shares are "short", and 4 of those found; `README.md` allows it, and no published result does it. Minor. Reproduced. Found by me.

11. **The refusal of a title with two honest names tells what the title already does** (`internal/result/title.go:105-108`). Of "disko without LUKS2" and "disko with LUKS2", "disko with LUKS2 is [slower|faster] than disko without LUKS2" is refused with "say it by its name of the thing that the difference is of". The way out, "name the thing by its said or its short, with no such word in it", is in `renamed()`, and the check of the names returns before it. Fix: `renamed()` first, and a row. Minor: `README.md` gives the way out. Reproduced. Found by critic A (A6).

12. **`Check()` of a piece with words more names none of them** (`internal/result/canvas.go`). A slide that begins "And no doubt: No run…" is refused with "write one of its forms to the letter, spaces too" alone, where a word that is gone is named. `check_test.go`, "a word more", holds it so. Fix: "it adds …" beside "it leaves out …". Minor. Verified on that test. Found by critic A (A9b).

13. **No doc says who writes the address of the data on a cover** (`.ai-docs/code/internal/result/words.md`). `.ai-docs/topics/design/composition.md:45-46` says that a method that is left out "leaves its address", and the last forms of a cover leave out the statistic and the runs. The forms have no address, and `Check()` would refuse one written among them. Fix: one line, that the address belongs to who draws the piece, as in the signed cover. Minor. Verified. Found by critic A (A7).

14. **The comment of the package stops at the piece before** (`internal/result/contract.go:5-7`): "writes the title, the sentence and the foot of a page, and the words of an image", with no slide, sheet or cover. Fix: name them. Minor, as the last review judged a comment that is out of line. Verified. Found by me.

15. **The forms of a cover grow with the square of the conditions** (`internal/result/spoken.go`, `cuts()` and `labels()`). With 1,000 conditions the words of one result take 0.6 s, with 3,000 3.2 s, and the schema has no maximum. Fix: a line in the doc of the path, with these times. Not a maximum in the schema: it would close the contract for a result that nobody writes. Minor: a result is a file of this repository, and none has more than a few. Reproduced. Found by critic B (B6).

16. **Two small rules can be loosened with every test green** (`source/faults.txt`). One space alone in "fails to", "stops being", "instead of" and "a third", where the list takes any number; and `renamed()` without its check that the title says the name, so that a title with "no" is told to rename a thing that it never names. Fix: one row of `refused.jsonl` for each. Minor. Reproduced. Found by critic B (B7).

## To decide

Asked in one message to `manager-sessioni-claude`, who answers for the user by delegation, on 2026-12-26. Each answer is the one recommended.

| # | Question | Decided |
| --- | --- | --- |
| 1 | Finding 2: does a slide or a sheet say what a line is made of? | yes, in the words of the page; the cover leaves it to its page, and `README.md` says so |
| 2 | Finding 3: are the titles that compare with another word than "than" closed? | yes: "compared with", "compared to", "unlike", "versus", and "without" past "or" and "and"; "before" is for a person to read |
| 3 | Finding 4: is a unit that multiplies refused? | yes: times, x, × and what ends in fold; the refusal says what to write in place of the unit, with an example |
| 4 | Finding 6: do honest words pass, or does the refusal say more? | the list stays, and the refusal and `README.md` say what to write |
| 5 | Finding 5: do the other forms of "fails to" and "stops being" join the list? | yes: fail, failed, stop and stopped |

The session agreed on finding 1 too: the reader refuses the names. It asked for findings 1 and 3 to be written in the open point on the title that the data puts together, with the false texts as they are printed, so that who designs it starts there: `.ai-docs/code/results.md`, "Open points", in this commit.

**For the user, before 1.0.0:** one row more for the table of the words, "The words for the user to confirm" of the report of the author.

| | Signed | New | Why |
| --- | --- | --- | --- |
| 52 | "Each line is a run, from the lowest; each value is the median of its runs, 4 and 3.", of a result whose `basis` is "the median of 3 moves" | "Each line is a run, from the lowest; each value is the median of its runs, 3 with two and 4 with one. **Each run is the median of 3 moves.**" | a line was not a run alone, and nothing on the slide said so. The names beside the numbers are row 39 |

No line of a skill is proposed: the lines that the lessons name were there.

## Doors

- The code is a two-way door: nothing calls it, it keeps no state, and a revert takes it back.
- **The closed list and the rules of the phrases are part of the contract, and become one-way at 1.0.0:** then a word less is a minor version, and a word or a rule more a major one. ADR 0152 says so, and the changelog has the line. Findings 1, 3, 4, 5 and 8 close the contract further, so they cost least now; the others change no rule of it.
- The new words of a slide, a sheet and a cover wait for the yes of the user before 1.0.0, in one table: "The words for the user to confirm" of the report of the author. Finding 2 adds row 52, above.
- The title that the data puts together stays to be decided before 1.0.0, and is not opened again here. Findings 1 and 3 are new evidence for it: what turns their false texts round is the name of a thing and where it stands, never a word of the list.

## Since the last review

This is the first review of this work. The last one of the same path is `.ai-docs/reports/reviews/2026-12-26-result-piece.md`.

- Its finding 13, a name that the two words split: named in `README.md` now, beside "Read the title with each of the two words".
- Its open points on the four false titles, "not", "Without monados", "ten times", "hardly": closed by `435c750f`. I tried each again with my own data, and each is refused with a way out.
- "no page without a foot goes out without saying what its numbers are": closed by `2dc527e4`. A missing result, one run, one run of each and three things, tried with my own data, all say it.
- "monados saves [more|less] time" still says the contrary of the runs, and stands in "Open points" of `.ai-docs/code/results.md`.

**Right as it is, tried with my own data:** the sign, the size and the word of a slide and of a cover for a time, a rate, a count, a share and a unit per second; a level of none on either side; more than 100%; a `least`; runs that mix, and runs that differ in number, each with its name; two conditions and a `when`; a cover with nothing that says how it was measured, three things, one run and a missing result, each refused by name with where to go instead.

## Checks

- `cmp AGENTS.md CLAUDE.md`, `git diff --check` and `task --dir .. check`: exit 0 on `7f66c871`, and again on the files of this commit. Of these `git diff --check` was run without the two diffs, whose lines of context start with a space, as in any diff.
- `task test:unit`: exit 0 on `7f66c871`. This review changes `.ai-docs/` alone.
- `source/faults.py.txt` plants the faults of findings 7 and 16; `source/faults.txt` is what it said. Critic B planted 63, of which 56 are seen; the seven others are in findings 7 and 16, but for one that `.ai-docs/code/internal/result/unheld.md` names already.
- `names.diff` and `basis.diff` apply to `7f66c871` with `git apply`, from the root of the repository. They are trials of the code alone, and not the fix: the tests, the schema, `README.md`, the changelog and the docs are to be written with them.
- `main`, fetched on 2026-12-26 at `c9df5593`: no change of `armorer/` since the work left it at `0723db3d`, so no decision there ends this work.

## Independent critique

- Level: full, because the user named it.
- Critic: `.claude/agents/critic.md`, two at once, each with one half of the checklist.
- Count A: 9 findings: 9 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 161,962 tokens and 3.2 minutes.
- Count B: 7 findings: 7 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 202,063 tokens and 16.1 minutes.
- Both were stopped by a usage limit before they had read anything, and resumed.
- Reply A arrived before my findings were in the draft. My search had already found 1, 2, 6, 9, 10 and 14, with their output. Reply B arrived after the draft held all of mine.

### Brief

Whole in `2026-12-26-result-canvas/critique.md`, "Brief A" and "Brief B".

### Reply

Whole in the same file, "Reply A" and "Reply B".

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted: finding 2, by the answer 1 | printed again, with a `basis` of my own | `held:` `.ai-docs/topics/design/data/contract.md`, "A slide and a sheet say all: … what a line and a value are" |
| A2 | Accepted: finding 1, wider: any name of a thing, not after "without" alone | printed again; `source/names.diff` tried on every listed case | `held:` `.claude/skills/implementa/SKILL.md`, "Replace each with a near one too, narrower and wider". The class came back from the critique of the author, row A2: a hole closed in one text and open in the text beside it. The next rung, a test: the names join the texts that `TestEachTextRefusesTheWordsThatTheDataSays` tries in each place |
| A3 | Accepted: finding 3, by the answer 2 | the three titles printed again with my own things | `held:` the same line of the same skill: "than" was closed, and not its neighbours |
| A4 | Accepted: finding 3 | printed again | |
| A5 | Accepted: finding 6, by the answer 4 | five phrases and two titles printed again | `held:` ADR 0152, "The refusal names the word, and says how to write the title again": a phrase was left out |
| A6 | Accepted: finding 11 | printed again | |
| A7 | Accepted: finding 13 | the docs searched for the address | |
| A8 | Accepted: finding 8 | printed again | |
| A9 | Accepted: findings 9 and 12 | the first printed again with a count; the second read in `check_test.go` | |
| B1 | Accepted: finding 2, by the answer 1 | as A1 | as A1 |
| B2 | Accepted: finding 4, by the answer 3 | printed again with "times" | `held:` `.claude/skills/implementa/SKILL.md`, "give each check one input of the size, place and kind it meets in real use": the word was closed where a person types it, and not where the data puts it |
| B3 | Accepted: finding 5, by the answer 5 | three titles printed again | `held:` the same skill, "Replace each with a near one too": the same class as A3 |
| B4 | Accepted: finding 6. Minor for the critic, important here: the user named it among the three things that count most | as A5 | |
| B5 | Accepted: finding 7 | the fault planted by my script: green on the listed cases, red in 21 runs of 22 of the general test | `held:` the same skill, "stand on both sides of each limit": the row to add is its next rung |
| B6 | Accepted: finding 15 | 1,000 and 3,000 conditions timed again | |
| B7 | Accepted: finding 16 | five of its faults planted again, all green | |

### Rebuttal

None: nothing was rejected.

## Sources

Read on 2026-12-26:

- The diff `19e5e7d8..7f66c871`, whole, with each new file; the reviewed code beside it, in `internal/result/` and `results/`; `.ai-docs/code/internal/result.md` and `.ai-docs/code/results.md` with their parts; `.ai-docs/topics/design/data.md` with its parts; the design `.ai-docs/reports/designs/2026-12-24-result-contract-2.md`, its piece 9 and its limits; ADRs 0073, 0075, 0100, 0114, 0115, 0116, 0118 and 0152.
- `CLAUDE.md`, `README.md`, `CHANGELOG.md`, `results/result.schema.json`, `.ai-docs/principles.md`, `.ai-docs/critique.md`, `.ai-docs/skills/learning.md`, `.claude/skills/revisiona/checklist.md`, `.claude/skills/implementa/SKILL.md`; the report of the author with its `critique.md`, and the review of the piece before.
- *Personal Brand → Main*, through the Figma MCP, read only and known by the ids of its pages: Strategic Foundations `596:198`, Visual Alignment `596:3077` and the cards of Color Specification `579:1150`. Nothing there touches the words, and "Evidence Over Decoration" asks what this review asks. The page Typography, the type specimens and the old frame were not opened.
- Tools: Go 1.27.5, `task` and Python 3, from the machine. No option of a dependency joins: nothing was read for one.

Not verified:

- How the words look, and which form fits: nothing draws a canvas yet.
- The fixes of findings 3 to 16: none was tried, but for the row of finding 7, whose words the code already prints.
- What the 147 faults of the author say once the code of a fix changes: who applies it runs that `faults.py` again.
