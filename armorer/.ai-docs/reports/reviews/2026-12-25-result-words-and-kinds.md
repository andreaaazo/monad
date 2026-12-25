<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of the words and the kinds of a result, 2026-12-25

- Skill: /revisiona
- Commit: `af0f5f1a` and `cdf08866` in the worktree `.claude/worktrees/result-contract`, on `68d898e4`. The default branch was at `1d644d06` at the end.
- Reviews: `.ai-docs/reports/reviews/2026-12-25-implementation-result-words.md` and `.ai-docs/reports/reviews/2026-12-25-implementation-result-kinds.md`, increments 3 and 4 of `.ai-docs/reports/designs/2026-12-24-result-contract-2.md`.
- Answers: given by the session manager-sessioni-claude, to which the user delegated the decisions.

One review reads both pieces, as asked. The author of the work and of this review are the same session: what is independent here is the two critics, new, who had none of the talk before. The fixes were made in this run, as asked, each inside the commit of its piece, so the two commits above are no longer the ones that ship: those have the same titles, "hold the words of a result to its unit" (*piece 3*) and "add three more kinds of a result" (*piece 4*).

## Verdict

- **Ready, as the two commits stand now.** No finding stands without its fix. As they were read they were "ready with fixes": six findings are important, none is blocking.
- What was weak is again what a person meets first: a validator that refuses the schema, and advice that leads to a bad text. The rules of each kind and of each unit, and the agreement of the two sides, held.
- Level: full, because the schema is a published interface. It is the first review of this code.

## Findings

"Tried" means in a scratch copy of the reviewed commits. The numbers of lines are theirs. A *place* is what the data fills in a text: `{word}`, `{unit}`, or the two words of a title in brackets.

1. **Ajv 8, as it comes, refuses the whole schema** (piece 3: `results/result.schema.json`, `things`, `then`, `words`).
   - One record had `difference` in `properties` and a pattern that matches it in `patternProperties`. Ajv 8.20.0, the validator that a product in JavaScript most likely has, stops there: "property difference matches pattern … (use allowMatchingProperties)". It takes the schema of the default branch. `README.md` and `.ai-docs/code/results.md` said that Ajv 8 takes this one: that was tried on pieces 1 and 2 alone.
   - Fix: the two rules stand in two branches. `TestNoMemberMatchesAPatternBesideIt` holds it in Go, since no test runs JavaScript. `README.md` says too that Ajv 8 with `strict: true` refuses the schema, as it did before.
   - Important. Reproduced. Found by the author.

2. **A place that nothing fills is taken, and would be printed as it is** (piece 3: `words.go:275`, `title.unclear`, `phrase`; piece 4: the advice of `words.go:293`).
   - `unclear` took "monados boots [slower|faster]", and `phrase` and a condition took "{word}". The drafts of 7 and 8 print those texts raw. Piece 4 led a person there: of one thing, `holds` is refused with "write unclear in its place", and the same title moved there passed. ADR 0118 closed the contract also because a misspelt place "is printed".
   - Fix: a bracket or a brace is refused, on both sides, in `unclear`, `phrase`, the conditions, `when` and the basis; a brace in `holds`; a bracket in the three phrases of `words`. The advice says "with no bracket", and two cases hold those words. A name and a measure keep theirs: nothing beside them is filled.
   - Important. Reproduced. Found by both critics.

3. **The refusal of a missing unit leads to "less ms time", or round in a circle** (piece 3: `words.go:440`).
   - Whoever forgets `{unit}` in `difference` was told, three times, to type the unit in a phrase, and ended with "{word} ms time to read a block", taken. Of a unit as "seconds per file", typed it was refused as a word of time, and left out it was asked for.
   - Fix: "write {unit} after {word} in difference, or the unit in it as a word". It is the way out of both. A case holds it.
   - Important. Reproduced. Found by both critics.

4. **`README.md` does not say that a title can still be false** (piece 3: "A result as data").
   - "disko default takes [more|less] time than monados" and "monados saves [more|less] time" are taken, and say the contrary of the runs. The first is an open point of `.ai-docs/code/results.md`, for piece 8; who writes a title was told neither which thing it may name, nor that nothing checks it.
   - Fix: `README.md` says both, and asks to read a title with each of its two words. The verb is an open point of the doc now.
   - Important, as a doc outside `.ai-docs/`. Reproduced. Found by critic A.

5. **Five members can enter the schema with every test green** (piece 4: `testdata/refused.jsonl`).
   - "The words of pairs", "of an outcome" and "of answers" had a value that no kind takes, so the schema refused them for that alone: with `words` let into those records nothing failed. The same for an answer beside the runs of a thing, and for a reason beside an answer: each case left the thing without what it must hold. An editor would then take what the reader refuses.
   - Fix: a value that `words` takes, and two cases where the thing is whole. `source/members.py` lets each member of another record in, 24 of them: 5 were not seen, now none. `.ai-docs/code/results.md`, "To add a kind", says how such a case is written.
   - Important. Reproduced. Three found by critic B, two by the author with the script.

6. **Four rules of the reader can be lost with every test green** (piece 3: `words.go:57`, `:168`, `:172`, `:504`).
   - The curly apostrophe; the figure of the long form of a condition, and of a short or a said name, in a title; "per" before what is no time, as "per file".
   - Fix: five cases.
   - Important, by the letter of the scale. Reproduced. Found by critic B.

7. **A figure of the unit is refused in a phrase** (piece 3: `words.go:146`).
   - Of the unit "per 1000 requests", "1000" was refused as a figure of nobody, and the unit was asked for when it was left out.
   - Fix: the figures of the unit count as those of the measure do. A case, and `README.md`.
   - Minor. Reproduced. Found by critic A.

8. **A refused pair does not name the unit that decides** (piece 3: `checkTitle`).
   - Of "sec", "[slower|faster]" was refused as if its words were the wrong way round. The contract does not know "sec".
   - Fix: "write, of sec, one of …", as the refusals beside it do.
   - Minor. Reproduced. Found by critic A.

9. **The descriptions leave out the words of time and of speed** (piece 3: `phrase`, `words`, `holds`).
   - An editor shows the description and says only that a `not` failed. `README.md` had the rule.
   - Fix: the three say it, and `words` says that no word compares or counts.
   - Minor. Verified. Found by the author.

10. **Nothing says what `better` means of a yes or a no** (piece 4: `answers`).
    - Fix: `more` where a yes is the good answer, `less` where a no is. In the description and in `README.md`.
    - Minor. Verified. Found by the author.

11. **The reader takes two letters that the schema refuses** (piece 3: `words.go:320`).
    - In a pair, the sign of the kelvin was read as a k, and a capital I with a dot as an i. The docs said that the reader is never the one that takes more.
    - Fix: the capitals of A to Z alone. Two cases. A third difference had no name: digits of 2.00000000000000000001, which the schema rounds; it is a case marked `alone` now.
    - Minor. Reproduced. Found by critic B.

12. **The unit is found inside `{word}`, or glued to it** (piece 3: `words.go:439`).
    - The unit "word" was found in the place itself. Of the unit "s", "{word}s to set a clock" was taken, and reads "lesss".
    - Fix: the place holds no unit, and joins what touches it. Two cases.
    - Minor. Reproduced. The first half found by critic B, the second by the author.

13. **A unit with an apostrophe can never be typed, and two signs that look the same are two** (piece 3: `words.go:439`).
    - "points d'accès" was refused in the phrase that held it. So was "μs", with the Greek letter, of the unit "µs", with the sign of micro, and the advice looked like what stood there.
    - Fix: the text and the unit are read in the same way. Three cases.
    - Minor. Reproduced. The first found by critic B, the second by the author.

14. **Many figures keep the reader busy for seconds** (piece 3: `refuseFigures`).
    - 40,000 in the measure and as many in the phrase took 2.1 s, by the square.
    - Fix: a set. No test holds the time, as `.ai-docs/code/internal/result.md` says of the others.
    - Minor: no program calls the reader yet. Reproduced. Found by the author and critic B.

15. **A time per time counts as a rate** (piece 3: `rate`).
    - Of "min per month" of silence, "[faster|slower]" is taken, and a higher value is not faster.
    - Kept: ADR 0118 reads any unit over a time as a rate, and no published result has such a unit. `README.md` sends it to a share, in %, and it is an open point of the doc.
    - Minor. Reproduced. Found by critic A.

16. **A letter can touch a place** (piece 3: the pattern of `difference`).
    - "{word}{unit}" is taken by both sides, and reads "lessms".
    - Kept: it is an open point of `.ai-docs/code/results.md`, for piece 9, the first that shows it. It can be refused until 1.0.0.
    - Minor. Reproduced. Found by the author.

17. **Two comments broken by the formatter** (both: `text_test.go`). Written again on shorter lines. Minor. Verified. Found by the author.

### Lines to read

| Commit | As read | Now | Why |
| --- | --- | --- | --- |
| Piece 3 | 1,071 | 1,173 | the fixes of 1, 2 and 3 and their tests |
| Piece 4 | 725 | 727 | |

- Question: piece 3 grows past the 1,071 lines accepted before. (a) One pull request; (b) one more, between 3 and 4, with the fixes alone; (c) the minor ones left out.
- Answer: (a), decided by `manager-sessioni-claude` on the user's delegation, 2026-12-25, with 1,177 as the ceiling. The reason, for the text of the pull request: "Cut in two, the default branch would hold, for one pull request, a schema that Ajv 8 refuses."

### Proposals

Both go, word for word, to the one work on the skills, in place of the two of the first review of this contract.

| Proposal | Why | Answer |
| --- | --- | --- |
| P1, in `.claude/skills/implementa/SKILL.md`, "Write and prove": "What a refusal tells to write is obeyed on the text that was refused, never on a clean one, step by step until a text is taken; then that text is read." | findings 2 and 3: the author had tried the advice of `holds` with an `unclear` written anew, which passes | accepted. Decided by `manager-sessioni-claude` on the user's delegation, 2026-12-25 |
| P2, in `.claude/skills/revisiona/checklist.md`, "Design system": "A schema that others read is compiled by a validator of another language, as its readers have it by default, each time the schema changes." | finding 1: tried on pieces 1 and 2, never again on 3 | the same |

## Doors

None is one-way today. The names and the closed lists of the schema become one at 1.0.0, with the plan of ADR 0118. What the fixes close now, a bracket in a phrase, can open later as a minor version; closed after 1.0.0 it would be a major one. The yes of the user on the closed rules is due before that, an open point of `.ai-docs/topics/design/data.md`.

Blast radius: this repository. No program calls the reader and nothing draws a result. Each piece goes back with a revert, the last first.

## Since the last review

`.ai-docs/reports/reviews/2026-12-25-result-contract.md` read pieces 1 and 2. Its fixes stand. Four of its findings came back in new places, which is why its two proposals are written again:

- its 2, a validator that refuses the schema: finding 1;
- its 4, advice that is refused in its turn: findings 2 and 3, where the advice is taken and the text is bad;
- its 11, a small file that takes seconds: finding 14;
- its 12, a letter that one side alone reads as another: finding 11.

## Checks

- **The fast checks and the unit tests,** on each of the two commits alone, over the default branch: green.
- **The schema in three languages,** on every case, every example and every member of an example with each broken value: 6,903 for piece 3 and 9,657 for piece 4. Go and Ajv 8.20.0 never differ. Python differs on one: its `\d` takes the figures of every script, so it refuses a unit that starts with one, as the reader does. In an empty folder, after `npm install --ignore-scripts ajv@8.20.0`, with the path of the schema: `node -e 'new (require("ajv"))().compile(JSON.parse(require("fs").readFileSync(process.argv[1])))' <schema>`.
- **Each fix undone alone,** 20: each is seen (`source/undone.py`). At the first round one passed, the advice "with no bracket" of finding 2: its two cases ask for those words now.
- **The faults of piece 3,** by its own script, on every line that the review changed: 196, 164 seen, 18 that do not build, 14 not seen (`source/faults.txt`). The 14 are nine descriptions, the words of three refusals, and two that change nothing, named in `.ai-docs/code/internal/result.md`, "What no test holds".
- **The faults of piece 4,** by its own script, again on the whole piece: 540, 460 seen, 41 that do not build, 39 not seen, the same as before. It ran before the second half of finding 12 and the last two cases of finding 2, which change one character of the reader and no line of the schema.
- **The drafts of the next pieces.** The trend no longer applied, and is drawn again: `source/4b-trend.diff`, which comes with piece 4, 455 lines to read as before. The six of the design apply over it as they are. With all of them laid, `TestNoMemberMatchesAPatternBesideIt` passes and Ajv 8 takes the schema. One test fails: five of the signed answers of piece 9 copy the words of the refusal of finding 3. They are named in the row 9 of `.ai-docs/code/results.md`, "The lines of each piece".
- **What the default branch gained** since `68d898e4`: three commits of monados, and `1d644d06`, "generate the ten families", in `armorer/`. No decision there touches this work. Each piece meets it in one place, `CHANGELOG.md`, where two entries that stand side by side changed: keep the entry of the result from the piece, and those of the colours from the default branch. Each piece merged so in a copy passes every Go test but two, `TestBrowserKeepsTheRulesOfTheReadmeInForcedColors` and `TestBrowserGivesTheSignedColorsInEveryCombination`: they did not run, since mise does not trust a copied folder, and fail in the same way on a copy of the default branch alone. They read the tokens, which neither piece touches; the verify of `/consegna` runs them on the true merge.

## Independent critique

- Level: full, because the schema is a published interface.
- Critic: `.claude/agents/critic.md`, twice: A with the first half of the checklist, B with the second.
- Count A: 6 findings: 6 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 187,494 tokens, 4.0 minutes.
- Count B: 8 findings: 8 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 195,595 tokens, 7.3 minutes.
- Author: 6 notes, written before the first reply arrived: findings 1, 9, 10, 14, 17 and the second half of 13. After the replies came two of the five members of finding 5, by the script, and the second half of 12 with 16, by the faults.
- The briefs and the replies, word for word: `.ai-docs/reports/reviews/2026-12-25-result-words-and-kinds/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted: finding 2 | rerun, each of its inputs | `bar:` P1 |
| A2 | Accepted: finding 4 | rerun; `README.md` searched | `held:` `.claude/skills/revisiona/checklist.md`, "A limit that a design accepts, and that whoever uses the system can meet, is written in the doc they read" |
| A3 | Accepted: finding 3 | rerun, its four steps | `bar:` P1 |
| A4 | Accepted: finding 7 | rerun | |
| A5 | Accepted: finding 8 | rerun | |
| A6 | Accepted, kept as a limit: finding 15 | rerun; ADR 0118, "any unit over or per one of those times" | |
| B1 | Accepted: finding 2 | as A1 | `bar:` P1 |
| B2 | Accepted: finding 5 | rerun, with every member and not `words` alone | `held:` `.claude/skills/progetta/SKILL.md`, "Each example a test refuses differs from an accepted one in one part alone" |
| B3 | Accepted: finding 6 | rerun, each of the four on the new code: seen | `held:` `.claude/skills/implementa/SKILL.md`, "Replace each with a near one too, narrower and wider" |
| B4 | Accepted: finding 11 | rerun | |
| B5 | Accepted: finding 3 | rerun | |
| B6 | Accepted: finding 12 | rerun | |
| B7 | Accepted: finding 14 | rerun | |
| B8 | Accepted: finding 13 | rerun | |

### Rebuttal

None: no finding was rejected.

## Sources

Read on 2026-12-25.

- The two commits, whole; the two reports of the implementation; the review of pieces 1 and 2; the design, "Plan" and "Tests"; ADR 0118; `.ai-docs/principles.md`, `.ai-docs/critique.md` and the checklist.
- Go 1.27.5 and `github.com/google/jsonschema-go` v0.4.4, by what they did.
- Ajv 8.20.0 on Node.js 26.15.1: run, and `lib/vocabularies/applicator/patternProperties.ts`, "allowMatchingProperties". `jsonschema` of Python 4.19.2, run.

Not verified: validators of other languages, such as Java, .NET or Rust; the JSON service of VS Code on this schema, which the last review tried on the one before. The Figma file was not read: this work takes nothing from it, and the session that decides said that this review does not need it.
