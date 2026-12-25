<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of design-result-contract, 2026-12-24

- Skill: /revisiona
- Commit: `d5c15481` in the worktree `.claude/worktrees/result-contract`; the default branch read at `8fc753fb`.
- Reviews: `.ai-docs/reports/designs/2026-12-24-result-contract.md` with its `source/`, ADRs 0118 and 0119, and the changes of the same commit to `.ai-docs/topics/design/data.md`.
- **The author of the design and the reviewer are the same session.** So the judgment rests on two critics with an empty context. They were given the design, the drafts and the bar, never the author's findings nor the list of faults already tried. Every finding of theirs is here, with the answer beside it; none was rejected.

## Verdict

- **Not ready.** Two findings are blocking: the image of a README names no system and its check accepts it, and a false sentence still passes the closed lists.
- The verdicts, the exact numbers and the reading of the published results hold. What is weak is the gate, what the tests see, and what the schema says to who writes a result.
- Level: full, as the design: a published interface, one-way from 1.0.0. This is the first review of the work.

## Findings

Gravity by the "Scale of gravity" of the checklist. Words used here:

- A *result* is all that a study says of one measure, as data. A *run* is one measurement. A *level* is the median or the mean of the runs of one thing.
- The *schema* is `results/result.schema.json`, the only part a product can read. The *reader* is `Read`, in Go, which refuses a broken result by name.
- A *piece* is what is met alone: a page, a slide, a sheet, a cover, the image of a README. The *gate* is `Check`, which refuses a piece whose words are not those of the reading.
- The *signed reading* is the JavaScript of the foundations the user signed, `.ai-docs/reports/systems/2026-12-24-data-foundations-3/source/src/result.mjs`.
- *The draft* is the code of the four diffs of the design. A line of code is one of the draft.

`source/fixes.diff`, beside this report, holds a fix for findings 1 to 11, tried. It goes on the four diffs, with `git apply`, at `6e7612f1`. All tests pass with it. `source/seeds.py` undoes each fix and makes again each change that critic B says no test sees: 28 seeds, 25 seen, and the other three change no word (`source/seeds.txt`). It is a draft, as they are.

1. **The image of a README names nobody, and the gate accepts it** (`canvas.go:114`, `images`).
   - "Wait for the card after a silence, median: −63.8 ms" is said of three systems and names one, the first. ADRs 0114 and 0116 ask each piece to name its things, "the image of a README too". The signed gate refuses the same words: `it leaves out the name "disko default", the name "monados"`.
   - The image of the design is only its head and its foot: the names were in the drawing, and nothing says that the drawing must have them.
   - Fix: the piece of an image has a row for each thing, its name and its value: "one 1,010", "two 1,291", or "two missing". The gate then asks for them.
   - Check: `TestPieces`, with two things, three things and one missing; `TestFalsePieces` without a name.
   - Blocking. Reproduced. Found by critic B.

2. **A false sentence passes the closed lists** (`read.go:289`, `Words.check`).
   - `words` less and more, with `ways` slow and fast, on a time: "34% less time to read a file with two than with one: 25 ms, not 38. No run of one is as slow." Every run of "one" is slower. ADR 0118 closed each list, and not the pair, and says that a piece is true "for the direction".
   - Fix: slow and fast go with slower and faster, and with nothing else. The 22 published sets already do.
   - Check: two cases of `TestReadRefuses`, and `TestAgree`.
   - Blocking for critic B, important for critic A. Reproduced. Found by both.

3. **The schema takes what the reader refuses, and the design says it does not** (design, lines 77 and 164; `agree_test.go`).
   - Taken by the schema and refused by the reader: a comparison word in a phrase or a condition, a backquote in a name, a run of 1e15 or 1e-13, a space at the edge of `title.holds`, slower where less is better. The design says that all differences are "rules between two members, which a schema cannot say". Nearly all of these are about one member.
   - A product can only read the schema, so it is refused by rules nobody told it. After 1.0.0, writing them in the schema is a major version. `TestAgree` is blind there: none of its values breaks one of these rules, and it stayed green with a schema that had them all.
   - Fix: each rule on one member is in the schema. `TestAgree` gets a value for each refusal of the reader, on both sides of each edge. What only two members can say goes in a description.
   - Check: `TestAgree` tries 9,542 inputs instead of 4,646. The 39 that differ are rules between two members, listed by path in the test.
   - Important. Reproduced. Found by both and by the author of the review.

4. **The tests do not see a wrong sentence past the first form, and nothing holds the comparison with the signed reading** (`canvas.go:287`, `canvas_test.go`, `false_test.go`; design, G5).
   - A second form of a cover that prints "disko 395 MiB/s, disko 395 MiB/s" passes every test. The tests compare the first of up to 28 forms, and the gate is asked about pieces the reading made itself.
   - Of 14 changes made one at a time, 13 passed every test, and three of those change no word. The others: that second form, in two places; the order of the forms; the count of two outcomes; the digits taken from a run; a gap as wide as its group; a wrong place in `difference`; `digits` 4 refused; the digits of a level of exactly 10, and of 0.1.
   - G5, "1,763 comparisons equal", is the whole case for Go against the signed JavaScript. Its program is not in the repository, and the plan then asks to split those very functions for the lint. "All the faults of the code are seen" was true of 86 faults the author chose.
   - Fix: `testdata/signed.jsonl`, 45 results with every form that the signed reading gives, made by `source/signed.mjs` and compared by a test; and a literal case for each of the others.
   - Check: `source/seeds.py`. On a wider list, 160 real results and 3,000 made at random by `source/random.mjs`, the only differences left are those of "What differs from the signed reading".
   - Important. Reproduced. Found by critic B.

5. **Results that the reader accepts stop the program** (`page.go:230`, `sayOne`; `page.go:246`, `sayOneRun`; `page.go:106`, `count`).
   - One thing alone with `missing`; three things where one has one run and another is missing; the foot of every result of kind `answers`. That is 52 of 3,000 random results, and 12 of the 160 real ones. No test has them: "missing" is tried with two things only.
   - Fix: what is missing is said first, "In the wait: no result with one: it crashed."; a foot of answers is empty.
   - Check: three cases of `TestSentences`, and `signed.jsonl`.
   - Important. Reproduced. Found by critic B and by the author of the review.

6. **Comparisons typed by hand still pass, and two things can share a name in a sentence** (`read.go:364`, `told`; `read.go:343`, `comparing`; `read.go:460`, `refuseRepeated`).
   - "the winner, monados" as a name, "monados is twice as fast" as a measure, "{word}, by 90%, to read a large file". Two things with the same `said` give "2 ms with the default, 1 with the default". `data.md` said that no comparison is typed by hand.
   - Fix: the measure, the names and `each` are read too; a figure in `words` must be in the measure; `said` is unique. The list gets fastest, slowest, greater, double and triple. "Best" and "worst" stay free, since "worst case" is the name of a published measure: a person reads them.
   - Check: seven cases of `TestReadRefuses`; the 105 published results pass.
   - Important. Reproduced. Found by both and by the author of the review.

7. **Two published results print the same words for different conditions** (`results/monados.json`, `conditions.memory`).
   - The tables with and without a swap disk both say "in a virtual machine" alone, and "RAM of the kernel tables" is in both: 27.44 against 27.64 MiB with it, 21.33 against 30.93 without.
   - Fix, decided: "with a swap disk" and "without a swap disk", "swap" and "no swap".
   - Check: `TestPublished` refuses two results with one measure and the same conditions. Red before, naming the two measures; green after.
   - Important. Reproduced. Found by critic A.

8. **The image of a README says "+8%" of a difference that does not hold** (`canvas.go:119`).
   - The page says "Not clear", and the signed row of a table "not clear, +8%". The image, met alone, is read as a claim (ADR 0103).
   - Fix, decided: "not clear, +8%", as the table.
   - Check: a case of `TestPieces`.
   - Important. Reproduced. Found by the author of the review.

9. **A cover does not say "0" where a level is written as zero** (`canvas.go:406`, `zeros`).
   - ADR 0114, by the user: "where a run stands on the zero and leaves no room, it says "0"". The draft says "lowest first" or nothing, as the signed reading does, and `TestPieces` holds that. Five published results have it, "Written by reading the game again"; their covers were already refused for their width, so nobody saw it.
   - Fix, decided: the ADR wins, "0".
   - Check: "zero, cover" of `TestPieces`.
   - Important. Reproduced. Found by the author of the review.

10. **A result says that two equal values differ** (`claim.go:28`, `sayHeld`).
    - With `digits` 0, runs of 1.2 and 1.4 print "17% more time to read a file with two than with one: 1 s with both." `ErrDigits` exists for this, and is asked only when the claim is in the unit.
    - Fix: it is asked first, for every claim. Check: a case of `TestVerdicts`.
    - Important. Reproduced. Found by critic B.

11. **A cover that cannot be made gives an empty list and no error** (`canvas.go:206`, `covers`).
    - Different numbers of runs, no condition and no `when`: 0 forms, and no refusal. ADR 0114 says "refused by name".
    - Fix: `ErrCanvas`. Check: a case of `TestPieces`.
    - Important. Reproduced. Found by critic B.

12. **Words of the request are left out, and nobody was asked** (design, lines 40 and 50).
    - The design says that none of the 38 measures has the phrase of a page. Eight have one in the signed `cases.json`, and one has its signed `basis`. The words of a row of a table, of its summary and for who listens to a screen (`outcome`, `tally` and `heard` of the signed reading) are not ported, and no line says so.
    - Fix, decided: the eight phrases enter now, and `TestPublished` counts the pages. `/copy-scrive` writes the other 30 before increment 4 of the foundations. `heard` goes with that increment, `outcome` and `tally` with increment 6, both written in "Non-goals".
    - The eight: "Large file, read"; "Large file, written"; "Programs, written"; "4 KiB read, median wait"; "Name looked up right after another"; "Wait for the card"; "Data that shrinks, 99 reads"; "Silence while moving", which has the `basis`.
    - Important. Verified. Found by both.

13. **The way back after 1.0.0 is not said in a way the schema can hold** (design, "Doors").
    - "The old name stays valid, marked": draft-07 has no `deprecated`, which came with 2019-09. A closed record with a required field does not take an old name by itself.
    - Fix, decided: `oneOf` takes the old name or the new one, never both, and the description of the old one starts with "Deprecated since". The dialect stays draft-07, as the other schemas. Tried with the validator of the project: each name alone passes, both or none are refused.
    - Check: ADR 0011's test that the alias resolves, in the first version that renames.
    - Important. Verified. Found by critic A.

14. **The plan does not say where the change of a signed state is told** (design, line 214; "Plan").
    - "Clock one hour ahead" is signed as "Not clear", and becomes a loss that holds. The design writes it in "To decide", and not among what the pull request says.
    - Fix: the pull request of the published results, increment 6, has these words in its text:

      > This changes a state the user signed. "Clock one hour ahead" was drawn "Not clear". It is a loss that holds: 5.14 s with monados, 0.31 s with NixOS, three runs each, and no run of one is near the other. The limit of 5 s that hid it is for two dates of one history, and never judges two systems (ADR 0119).

      Each increment also tells its own rows of "What differs from the signed reading", below.
    - Check: `/consegna` reads the text against the plan.
    - Important. Verified. Found by the session that coordinates.

15. **Two increments hold two ideas each** (design, "Plan").
    - No rule of Armorer sets a number of lines: searched in `CLAUDE.md`, the skills, `.ai-docs/` and `../CONTRIBUTING.md`. The rule is the checklist's: one idea, green and reverted alone. The first pull request holds the schema and the reader, the third the sentences of a page and those of a canvas.
    - Fix, decided: six pull requests, in the order of "The cut", below.
    - Important. Reproduced. Found by the session that coordinates.

16. **The lint is left to the end** (design, "Plan": "about 600 findings").
    - Fix: "The lint, from the first file", below.
    - Important. Reproduced. Found by the session that coordinates.

Minor:

17. **The confirmation of the user, due before 1.0.0, is in no place that a release reads.** Fixed in this commit: an open point of `data.md`. Verified. Critic A.
18. **A result cannot name its schema:** `$schema` is refused, while the other tables take one. The new design says why: today a result is made in a test from a table, and never is a file. When a product writes one, the member is a minor version. Reproduced. Critic A.
19. **A trend that asks 3,000 values at the ends of a series of two is accepted.** The signed reading refuses it with its verdict. The plan gives that refusal, and the one of `most`, to increment 7 of the foundations. Reproduced. Critic A.
20. **The copy of the network is no longer the last entry:** #269 added one. The increment of the published results copies the five entries again as its first step, and says their commits. Verified. The author of the review.

### The cut

Tried twice, on the drafts and with the fixes: each step was built and tested on the ones before it. Lines with the fixes; those of the drafts alone in brackets.

| # | What it brings, useful alone | Tests | Lines | Of them data or schema |
| --- | --- | --- | --- | --- |
| 1 | the schema: an editor checks a result written by hand | an example of each kind, and nothing more; each member described | 1,564 (1,288) | 1,446: schema 1,047, examples 399 |
| 2 | the reader: a broken result is refused by name | `TestReadRefuses`, `TestEachMemberLeftOut`, `TestAgree` | 1,001 (911) | none |
| 3 | the verdicts, exact | `TestVerdicts`, `TestLevels`, `TestLead` | 751 (739) | none |
| 4 | the sentence, the foot and the title of a page | `TestSentences`, `TestTitles`, `TestGroupsOfOutcomes` | 474 (466) | none |
| 5 | the pieces of an image and a canvas, and the gate | `TestPieces`, `TestFalsePieces`, `TestSaysWhatTheSignedReadingSays` | 795 (613) | 45, the signed sentences |
| 6 | the published results | `TestPublished`, `TestRegisterFollowsItsSchema` | 873 (858) | about 630 |

- Two neighbours under 1,000 lines would be joined, as the session asked before: none are.
- The schema is not cut further: a kind alone would leave the contract false for the others.
- It is less than it looks: `examples.json` moves to `results/testdata/`, where the first step reads it, and `says` lives beside the reader, which needs it. Both were found by the cut.

### The lint, from the first file

Measured on the drafts: about 600 findings. The formatter and the waivers that `internal/dtcg` already has leave 293, 56 of them in the code. 103 are long lines, and all but one are tables of cases inside a test. With its cache warm, the lint of the module takes 2 seconds.

Each increment, before its first function:

1. Writes the head of each file with the waivers of the module: in code, `maintidx` for checks in a line and `wrapcheck` where the error is already a refusal; in tests, `goconst`, `godoclint` and `maintidx`. No other waiver without its reason.
2. Puts the cases of a test in `testdata/`, one a line, and never in a table in Go. A file with no line fails the test. Tried on `TestSentences`: its file, with that test alone, went from 26 findings to none, and the 24 cases still pass and still fail.
3. Starts each test with `t.Parallel()`, one `t.Run` for each case, and one function that checks a case.
4. Names the members, the kinds and the values of the contract as constants in `contract.go`: 29 findings of the code are texts written twice.
5. Splits a check when it passes ten branches, as it is written: 13 findings.
6. Runs `tools/checks/scripts/go/lint armorer`, from the root of the monorepo, after the first file and after each one, and the fast checks at the end.

The draft is then the witness of the values, and never the text to paste: `signed.jsonl` tells when a function that was split says another word.

### What differs from the signed reading

The whole list, for the text of each pull request. Decided by the session `manager-sessioni-claude` on the user's delegation, unless another reason is named.

| What | Signed | Here | Why | In |
| --- | --- | --- | --- | --- |
| The state "Clock one hour ahead" | "Not clear" | a loss that holds, 5.14 s against 0.31 | a limit between two dates never judges two systems (ADR 0119) | 6 |
| Wi-Fi and sound | radios or card simulated | also "in a virtual machine" | the docs of the studies (ADR 0115) | 6 |
| The two tables of the memory | "in a virtual machine" | also with or without a swap disk | two results said the same | 6 |
| The unit of the disks | "pieces" | "fragments" | the word of the study | 6 |
| The image of what does not hold | "+8%" | "not clear, +8%" | the signed row of a table says it so | 5 |
| The image | head and foot, names in the drawing | the names and the values too | the gate can ask for them (ADR 0116) | 5 |
| The zero of a cover with a level written as zero | "lowest first", or nothing | "0" | ADR 0114, by the user | 5 |
| A cover with nothing that says how it was measured | no form, no error | refused | ADR 0114 | 5 |
| Two values written alike that differ | "17% more", "1 s with both" | refused | ADR 0111 | 3 |
| One thing alone that is missing | " GiB with one. Median of 0 runs." | "no result with one", and why | the sentence was broken | 4 |
| A difference of nothing | "0.000000 ms" | "0 ms" | the numbers are exact | 3 |
| Words, names and figures | free, but in a phrase | the closed lists and pairs, no comparison, no figure of its own | ADR 0118 | 2 |
| A backquote in a name; a number from 1e15 up, under 1e-12 or over 40 characters | taken | refused | backquotes mark a typed name; the memory | 2 |

## Doors

- **One-way from 1.0.0: the contract,** its names, kinds, closed values and limits, stricter by findings 2, 3 and 6. Its plan is now whole: closed today, since opening is a minor version and closing a major one; the way back of finding 13; no data to keep; `TestAgree` and `TestReadRefuses` before the release. Approved by the session on the user's delegation. **The confirmation of the user is still to come before 1.0.0.**
- Every other change is two-way: no reader, no release, no product.

## To decide

Asked together on 2026-12-24, answered by the session `manager-sessioni-claude` on the user's delegation.

| # | Question | Recommended | Answer |
| --- | --- | --- | --- |
| 1 | The two tables of the memory say with and without a swap disk? | yes | yes |
| 2 | The image says "not clear, +8%"? | yes, as the table | yes, listed among the differences from the signature |
| 3 | The zero of a cover: the ADR or the signed reading? | ADR 0114 | the ADR: it applies a decision of the user, so nothing changes in it |
| 4 | The words left out | the eight signed phrases now, the rest named with its increment | as recommended |
| 5 | Four pull requests, or six? | six | six, in the order tried |
| 6 | **One-way door:** the stricter rules, in the schema too, and the way back | yes | yes, **with the confirmation of the user still to come before 1.0.0** |

- `verb`, which the author had closed after the first answers, is agreed by the same session on the user's delegation. ADR 0118 says so.
- **A proposal for a skill, waiting for the yes of the user.** In "Tests" of `.claude/skills/revisiona/checklist.md`:

  > - A rewrite is held by a file of the answers of what it replaces, compared by a test; a comparison run once proves only the code of that day.

  It would have caught finding 4: the author compared 1,763 answers once, and nothing kept them.
- Kept as a rule of this contract, and not proposed for the checklist, since it serves only where a schema and a reader refuse the same input: the test that holds the two has, for each refusal of the reader, a value that only that refusal stops (finding 3).

## Since the last review

This design had none, and no earlier report reads these paths.

Since the design, on the default branch: the views of the colours landed, with ADR 0117 and changes to `overview.md`, `CLAUDE.md`, `AGENTS.md`, `README.md` and `CHANGELOG.md`, which the plan names. The register of the decisions conflicts there by its new lines: both stay. The new design starts from that branch.

## Checks

Not applicable: no code changed. On the scratch copy, with the four diffs and the fixes, the tests of the two packages pass.

## Independent critique

- Level: full, because the design adds a published interface and holds a one-way door.
- Critic: `.claude/agents/critic.md`, twice: A with the first half of the checklist, B with the second.
- Count A: 9 findings: 8 accepted, 0 rejected, 1 to decide, answered; 0 withdrawn. Cost: 226,050 tokens, 3.5 minutes.
- Count B: 11 findings: 10 accepted, 0 rejected, 1 to decide, answered; 0 withdrawn. Cost: 218,572 tokens, 6.4 minutes.
- Author: 10 notes, written before the first reply arrived. Findings 8 and 9 are the author's alone.
- The briefs and the replies, word for word: `.ai-docs/reports/reviews/2026-12-24-design-result-contract/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted: finding 3 | rerun, each input; a schema with the rules left `TestAgree` green | `work:` the rule kept for this contract, in "To decide" |
| A2 | To decide, answered: finding 7 | `../monados/docs/benchmarks/memory.md`, both tables; the new check names the two measures | `held:` `.claude/skills/sistema-progetta/SKILL.md`, "The condition a piece states is read in the doc that says how it was measured" |
| A3 | Accepted: finding 2 | rerun, the slide of the clock | `held:` `.claude/skills/progetta/SKILL.md`, "was tried with one case outside it" |
| A4 | Accepted: finding 6 | rerun, the four inputs | `held:` the same line |
| A5 | Accepted: finding 12 | `cases.json`, read by name | `held:` `.claude/skills/progetta/SKILL.md`, "each claim that nobody measured or saw something, by a search of the reports of its subject" |
| A6 | Accepted: finding 13 | the two texts, searched: 0 and 7 lines with "deprecated"; the rename, tried in both dialects | `held:` `.claude/skills/revisiona/checklist.md`, "a one-way door without what principle 17 asks for (its migration plan" |
| A7 | Accepted: finding 17 | `data.md`, searched | |
| A8 | Accepted: finding 18 | rerun | |
| A9 | Accepted: finding 19 | rerun | |
| B1 | Accepted: finding 1 | rerun, on the draft and on the signed gate | `held:` `.claude/skills/progetta/SKILL.md`, "names each case the old one gets right and the new one does not" |
| B2 | Accepted: finding 2 | as A3 | as A3 |
| B3 | Accepted: finding 4 | rerun, three changes green; with the fix, red | `bar:` the proposal |
| B4 | Accepted: finding 4 | rerun, five changes green; with the fix, red | `held:` `.claude/skills/revisiona/checklist.md`, "A fixture never gives the value that the fault would give" |
| B5 | Accepted: finding 10 | rerun; with the fix, refused | `held:` `.claude/skills/progetta/SKILL.md`, "For each value and condition the design writes, name the test that fails" |
| B6 | Accepted: finding 5 | rerun; 52 of 3,000 random results | `held:` `.claude/skills/progetta/SKILL.md`, "tried with each member left out, and with an empty and a partial input" |
| B7 | Accepted: finding 3 | as A1 | as A1 |
| B8 | Accepted: finding 4 | the folder of the design, listed | `bar:` the proposal |
| B9 | Accepted: finding 11 | rerun | `held:` `.ai-docs/principles.md`, "No silent fallback" |
| B10 | Accepted: finding 6 | rerun. "Best" stays free, for "worst case" | as A4 |
| B11 | To decide, answered: finding 12 | the exports of the signed reading. The design does say that the phrases are missing; it did not ask | as A5 |

The runner-up of both critics, and the answer:

- **The validator at run time** (A): it loses to ADR 0023, as A says, and only if the test holds the two together. Now it does.
- **The way from the words, `ways` derived from `words`** (A): it would close finding 2 by construction. It takes away a field the user signed, and low or short cannot be told from less. The pair is refused instead.
- **The signed JavaScript kept as a judge** (B): taken, as the frozen file of finding 4. It adds no runtime to the project.

No case of `.ai-docs/evals/` for the proposal: this review caught the fault.

### Rebuttal

None: no finding was rejected.

## Sources

All read on 2026-12-24.

- The design with its four diffs, ADRs 0011, 0023, 0103, 0106, 0111, 0114 to 0116, 0118 and 0119, `data.md`, at `d5c15481`.
- The foundations, with `result.mjs`, `cases.json` and `every.json` of their source; their second crit, for "0" at the zero.
- monados: `docs/benchmarks/memory.md`, and the history of the network at `a1cbcf6f`.
- JSON Schema: the validation texts of draft-07 (`draft-handrews-json-schema-validation-01`) and of 2019-09 (`-02`), from `json-schema.org`, by curl. `github.com/google/jsonschema-go` 0.4.4, in the module cache.
- `../tools/checks/config/go/golangci.yml`, `../CONTRIBUTING.md`, and the waivers of `internal/dtcg` and `internal/css`.
- Tools: Go 1.27.5 of `mise.toml`, Node for the signed reading, and the lint and format scripts of `../tools/checks/`.

Not verified:

- **The fast checks on the drafts and the fixes:** the lint stops them. The new design brings them clean, increment by increment.
- **The width of "not clear, +8%" and of the rows of an image:** the increments that draw measure it.
- **The way back on the whole schema:** it was tried on a small one, with one field renamed.
- The Figma file was not read again in this run: no finding is a choice of form taken from it.
