<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of the contract and the reader of a result, 2026-12-25

- Skill: /revisiona
- Commit: `2ec45164` and `0f1fa102` in the worktree `.claude/worktrees/result-contract`, on `457e62c7`; the default branch read at `bc0afe2f`.
- Reviews: `.ai-docs/reports/reviews/2026-12-25-implementation-result-contract.md` and `.ai-docs/reports/reviews/2026-12-25-implementation-result-reader.md`, increments 1 and 2 of `.ai-docs/reports/designs/2026-12-24-result-contract-2.md`.
- Answers: given by the session manager-sessioni-claude, to which the user delegated the decisions.

One review reads both pieces, by the decision on the cut in ten. The author of the work and of this review are the same session: what is independent here is the two critics. The fixes were made in this run, as asked, each inside the commit of its piece, so the two commits above are no longer the ones that ship: those have the same titles, "add the contract of a result" (*the contract*) and "refuse a broken result by name" (*the reader*).

## Verdict

- **Ready, as the two commits stand now.** No finding stands without its fix. As they were read they were not: finding 7 breaks a principle, and five more are important.
- What was weak is what a person meets first: words refused with no notice, honest names refused, advice that was refused in its turn. The shape itself, and the agreement of the two sides, held.
- Level: full, because the schema is a published interface. It is the first review of this code. The design had two.

## Findings

"Tried" means in a scratch copy of the reviewed commits. The numbers of lines are theirs.

1. **The words that a text refuses are told nowhere** (the contract: `README.md`, "A result as data"; the descriptions of the schema).
   - `README.md` named three, "faster", "twice" and "better than". The schema also refuses `half`, `all`, `every` and `most` in a condition, the phrase and the basis, and 24 words that compare in every text. "With all the cores of the processor", "with 4 GiB of memory or more" and "at double precision" are refused, and a validator says only that a `not` failed.
   - Fix: `README.md` lists every word, with a way to write the same thing; each description says which kind its text refuses. `TestReadmeListsTheWordsThatATextRefuses` compares the lists with the ones the tests try.
   - Important. Reproduced. Found by the author and critic A.

2. **A validator that does not read whole characters of Unicode refuses the schema** (the contract: `results/result.schema.json`, `line`).
   - The row of what nobody sees goes past U+FFFF. In JavaScript with no flag `u` the pattern is an error: Ajv 6.15.0 refuses the schema, and so does Ajv 8.20.0 with `unicodeRegExp` off. Ajv 8 as it comes, the JSON service of VS Code and `jsonschema` of Python take it.
   - Fix: `README.md`, the description of `line` and `.ai-docs/code/results.md` say it. The other way, those rows in the reader alone, would leave letters that nobody sees in each result that a product writes, since no product can call the reader.
   - Important. Reproduced. Found by the author and critic A.

3. **An accented letter ends a word, so honest names are refused** (both: the edges of `claims`, `judges` and `unit`; `words.go:24`).
   - "On the Allée server" is refused for "All", "Thané" for "Than", and `faster‑whisper` with the hyphen that does not break the line for "faster". ADR 0118 says "whole words".
   - Fix: the letters of Latin, Greek and Cyrillic and the two hyphens of print join a word, on both sides. Twelve cases hold the edges. The two sides were compared with each character of Unicode before, inside and after a word, in each of the four patterns: no difference.
   - Important. Reproduced. Found by the author and critic B.

4. **What a refusal tells to write is refused** (the reader: `read.go:72`, `read.go:91`).
   - A percent of -1 is told "write 0, or a number from 1e-12", and 0 is then refused. Digits of -1 get the same words, then "a whole number", then "from 0 to 4".
   - Fix: a number says that a run alone may be 0, and the digits give their own limits at once. Five cases hold the limits by `says`.
   - Important. Reproduced. Found by the author and critic B.

5. **The basis is never tried with the words** (both: `text_test.go`).
   - The test walks the texts of the example `memory`, which had no `basis`. A reader that lets "the faster of 3" pass there was green, against what ADR 0118 says of the test.
   - Fix: `memory` has a basis, and the test compares the places it tried with a list. With the basis taken out it fails. A number of places would not do: the checklist asks which they are.
   - Important. Reproduced. Found by critic B.

6. **The reader changes a decision that the contract has already shipped** (the reader: ADR 0118, "Confirmation"; `.ai-docs/code/results.md`, the row "each").
   - On the default branch only the status and the `Details:` line of an ADR change (`.ai-docs/README.md`, "Order"). The second pull request rewrote the "Confirmation" of 0118, and a row asked the next eight to do it for six more.
   - Fix: the reader leaves the ADR alone. The row sends the test that confirms to the doc of its path, and `Details:` there.
   - Minor. Verified. Found by critic A for the row, and by the author for the commit.

7. **Code that nothing reaches** (the reader: `contract.go:33`, `read.go:161`, `words.go:81`, `words.go:125`).
   - A constant and three conditions wait for the kinds that come with piece 4. The doc named them, and principle 5 allows no dead code all the same: the critique of the cut had the same finding on piece 7.
   - Fix: taken out. The draft of piece 4 has them, and panics without them, which shows where they belong.
   - Blocking by the letter of the scale, since it breaks a principle; nobody was hurt by it. Verified. Found by the author.

8. **An example does what ADR 0119 forbids** (the contract: `examples.json`, `clock`).
   - Its `least` of 5 is a limit between two dates, and the example compares two systems.
   - Fix: 1, and the doc says that it is made up: no study of monados sets one between two systems.
   - Minor. Verified. Found by critic A.

9. **A rate of a share is refused with false advice** (both: `unit`; `words.go`, `checkUnit`).
   - "%/h" is told to write "%", which says another thing.
   - Fix: the refusal and the description say that a share per hour has no unit yet. Opening it later is a minor version.
   - Minor. Reproduced. Found by critic A.

10. **The doc says that a refusal always has the measure before it** (the reader: `.ai-docs/code/internal/result.md`).
    - Until the types are read there is no measure to say: six of the eleven refusals can come without it.
    - Fix: the doc says so, and the row of piece 10 too, where one file holds many results.
    - Minor. Reproduced. Found by both critics.

11. **A small deep file keeps the reader busy for seconds** (the reader: `read.go:215`).
    - The place was built for each value. 210 KB of lists 5,000 deep took 14.4 s.
    - Fix: only a refusal asks for the place. The same shape with twice the values takes 2 ms. No test holds the time, and the doc says so.
    - Minor: no program calls the reader yet. Reproduced. Found by critic B.

12. **The long s of old print** (the reader: `words.go:24`).
    - `(?i)` of Go takes ſ for an s: "faſter" is refused by the reader alone, and the doc did not list it.
    - Fix: a case marked `alone`, and the line in both docs. The letters that join are now compared without that switch.
    - Minor. Reproduced. Found by the author and critic B.

13. **A refusal that points to the wrong place** (the reader: `read.go:261`).
    - A member called `things/0` was refused at `/things/0`, the first thing.
    - Fix: the name is written as a place asks, with a case. A name with a space at its end is still told to write words on one line, where "leave it out" is meant: the doc names it.
    - Minor. Reproduced. Found by critic B.

14. **Three characters that nobody sees pass, and some names that look the same** (both: `line`; the reader: `folded`).
    - U+FFF9 to U+FFFB. Of the other control and format characters of Unicode 16, those left are signs that show, of Arabic, Syriac, Kaithi and Egyptian.
    - Fix: the row ends at U+FFFB on both sides. Two forms of the Greek sigma, or a Korean syllable and its letters apart, stay two names: a line of the doc, as ADR 0118 leaves lookalikes to a person.
    - Minor. Reproduced. Found by critic B.

15. **One case that is taken hides all the cases after it** (the reader: `agree_test.go`, `refusal_test.go`).
    - Fix: the test says it and goes on.
    - Minor. Verified. Found by the author.

16. **A member counts as held by an example when another of the same name is** (the contract: `TestExamplesHoldEachMemberOfTheContract`).
    - Fix: named in "What no test holds".
    - Minor. Verified. Found by the author.

17. **A wrong type is told in the words of the decoder** (the reader: `unreadable`).
    - "Cannot unmarshal JSON string into Go []*result.Number" names a type of Go to who writes a result. The place and what to do stand beside it.
    - Left as it is, and named in the doc: the first program that shows it to a person says what it needs.
    - Minor. Reproduced. Found by the author and critic A.

### Lines to read

| Commit | As read | Now | Why |
| --- | --- | --- | --- |
| The contract | 999 | 1,022 | the comparison with `README.md` and the list of the places tried. Over the limit by 22: kept whole, by the answer of the session that decides |
| The reader | 991 | 986 | the dead code is gone |

### Proposals

Both go, word for word, to the one work on the skills, as the two of the design did (the session that decides, 2026-12-25).

| Proposal | Why | Answer |
| --- | --- | --- |
| In `.claude/skills/implementa/SKILL.md`, "Write and prove": "What a refusal tells to write is written once in its place, and is taken." | finding 4 | kept for the one work on the skills |
| In `.claude/skills/revisiona/checklist.md`, "Design system": "A schema that others read is compiled once by a validator of another language, as its readers have it by default." | finding 2 | kept for the one work on the skills |

## Doors

None is one-way today. The names and the closed lists of the schema become one at 1.0.0, with the plan of ADR 0118: `oneOf` with the old name for one major version. The yes of the user on its closed rules is due before that, an open point of `.ai-docs/topics/design/data.md`.

Blast radius: this repository. No program calls the reader and nothing draws a result. Each piece goes back with a revert, the last first.

## Since the last review

This code had none. Three findings of `.ai-docs/reports/reviews/2026-12-24-design-result-contract.md` can be checked on these two pieces:

- 3, the schema takes what the reader refuses: each difference is a case marked `alone`, and one was missing (finding 12).
- 13, the way back after 1.0.0: in ADR 0118.
- 18, a result cannot name its schema: said in `README.md`, with a case.

The others are on the words of a canvas, the verdicts and the sentences, which come with pieces 3 to 10.

## Checks

- **Fast checks and unit tests,** on the two commits laid over the default branch at `bc0afe2f`: green, each commit alone too.
- **The faults of the schema,** by the script of the first implementation, whose pattern of an edge was brought up to the new one: 584, 58 unseen (`source/contract-faults.txt`). They are the words of descriptions and what repeats another rule, as before. Each rule taken out alone is also the proof on the validator: a keyword that it stopped reading would be seen where the rule stands.
- **The faults of the reader:** 450, 21 do not build, 48 unseen, 52 before (`source/reader-faults.txt`). They are words, what cannot happen, the room of a list, and letters added where they change nothing. The script adds letters at the end of a text: a wrong limit of the digits or of a number is seen, a word more is not.
- **By hand:** a word out of the list of `README.md`, "most" out of the other, the basis out of `memory`, the words of the digits changed whole: four faults, four red.
- **The drafts of the next pieces.** The third and the fourth no longer applied. Redrawn here, `source/3-words.diff` and `source/4-kinds.diff`, with the new edges; the other six of the design apply over them as they are. With all ten laid, three tests ask for something, and each is a row of `.ai-docs/code/results.md`, "The lines of each piece".
- **What the default branch gained:** ten changes since `933f2e1e`. The audit of the tests and #298 ask that a test hold what a sentence takes from the data, both ways, and never a copy of its words: findings 1 and 5 follow it. No decision there ends this work.

## Independent critique

- Level: full, because the schema is a published interface.
- Critic: `.claude/agents/critic.md`, twice: A with the first half of the checklist, B with the second.
- Count A: 6 findings: 6 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 172,420 tokens, 3.7 minutes.
- Count B: 8 findings: 8 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 142,981 tokens, 6.1 minutes.
- Author: 9 notes, written before the first reply arrived, and one between the two (finding 6, the commit). Findings 7, 15 and 16 are the author's alone.
- The briefs and the replies, word for word: `.ai-docs/reports/reviews/2026-12-25-result-contract/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted: finding 2 | rerun, with Ajv 6.15.0 and 8.20.0 | `bar:` the second proposal |
| A2 | Accepted: finding 1 | rerun, with `jsonschema` of Python | `held:` `.claude/skills/revisiona/checklist.md`, "A limit that a design accepts, and that whoever uses the system can meet, is written in the doc they read" |
| A3 | Accepted: finding 8 | the medians, 5.23 and 0.3 | |
| A4 | Accepted: finding 9 | rerun | |
| A5 | Accepted: finding 6 | `.ai-docs/README.md`, "Order"; the history of the ADRs, where only `Details:` lines change | |
| A6 | Accepted: findings 10, 12 and 17 | rerun | |
| B1 | Accepted: finding 3 | rerun, on both sides | `held:` `.claude/skills/implementa/SKILL.md`, "give each check one input of the size, place and kind it meets in real use" |
| B2 | Accepted: finding 4 | rerun | `bar:` the first proposal |
| B3 | Accepted: finding 5 | the places printed, 12 with no `/basis`; with the basis taken out the new test fails | `held:` `.claude/skills/revisiona/checklist.md`, "A test that evaluates a configuration sees only the conditions its fixture meets" |
| B4 | Accepted: finding 11 | rerun: 14.4 s, then 2 ms | |
| B5 | Accepted: finding 12 | rerun | |
| B6 | Accepted: finding 13 | rerun, both parts | |
| B7 | Accepted: finding 10 | as A6 | |
| B8 | Accepted: finding 14 | rerun; each control and format character of Unicode 16 listed | |

### Rebuttal

None: no finding was rejected.

## Sources

Read on 2026-12-25.

- The two commits, whole; the design, its review, and the two reports of the implementation; ADRs 0110, 0116, 0118 and 0119; `.ai-docs/principles.md`, `.ai-docs/critique.md` and the checklist.
- The default branch at `bc0afe2f`: `.ai-docs/reports/quality/2026-12-25-armorer.md` and the change #298.
- Go 1.27.5: `encoding/json/v2`, `encoding/json/jsontext` and `regexp`, by what they did. `github.com/google/jsonschema-go` v0.4.4, the same.
- Node.js 26.15.1, Ajv 6.15.0 and 8.20.0, `jsonschema` of Python 4.19.2, run on the schema and the examples. `vscode-json-languageservice` 5.7.2, `lib/esm/utils/strings.js`, `extendedRegExp`: the flag `u` first, and none when that fails.
- The character data of Unicode 16.0, in Python.

Not verified: how the three characters of finding 14 look on a page, and validators of other languages, such as Java, .NET or Rust.
