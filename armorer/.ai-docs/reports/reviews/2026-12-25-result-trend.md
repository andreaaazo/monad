<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of the trend of a result, 2026-12-25

- Skill: /revisiona
- Commit: `730c5b37` in the worktree `.claude/worktrees/result-contract`, over piece 4. The corrected commit stands on `f6d40f44`, piece 4 in the default branch, which was at `a76a48c7` at the end.
- Reviews: `.ai-docs/reports/reviews/2026-12-25-implementation-result-trend.md`, piece 4b, the second half of increment 4 of `.ai-docs/reports/designs/2026-12-24-result-contract-2.md`.
- Answers: given by the session manager-sessioni-claude, to which the user delegated the decisions.

The author of the work and of this review are the same session: what is independent here is the three critics, new, who had none of the talk before. The fixes were made in this run, as asked, inside the commit of the piece, "add the trend of a result", so the commit above is no longer the one that ships.

## Verdict

- **Ready, as the commit stands now.** No finding stands without its fix. As it was read it was "ready with fixes": seven findings were important, none blocking; and three more in the fixes themselves, read by a third critic.
- What was weak is what the contract takes: a false statement could pass in four ways. Three are refused now. The fourth, that the first series claimed changes most, needs the verdict of a trend: it gets a piece of its own, and until then a trend is read and never shown.
- Level: full, because the schema is a published interface. It is the first review of this code.

## Findings

"Tried" means in a scratch copy. The numbers of lines are those of the reviewed commit.

1. **The one example of a trend claims what its years do not say** (`results/testdata/examples.json:145`).
   - It says that both series change, and September most. Of its eight years, 1984 to 1991, neither change holds, and March changes more: 0.47 million km² against 0.34. The reading that the user signed refuses it: "March changes as much as September, which is said to change most".
   - Whoever writes the verdict of a trend would have found the example refused, and with it each case made from it.
   - Fix: one year of six, 1981 to 2023, from the same signed data. The signed reading gives "Arctic sea ice shrank most in September", and both hold.
   - The years were not chosen for the result. On the whole signed series, 48 years, the same claim holds with ten values at an end and with three; and so it does on the five other samples of that step, from 1979, 1980, 1982, 1983 and 1984. The `basis` of the example says the step, "one month of each sixth year", and `.ai-docs/code/results.md` the rest.
   - `better`, "less", was made up too, for one pair of words. The doc says so now.
   - Important. Reproduced. Found by critic A.

2. **A trend can claim a change though its two ends mix** (`checkClaims`; `rule` of a trend; `taken.jsonl`, "a trend whose ends lie a least apart").
   - A rule with `apart` false and a `least` was taken, and a case of mine held it as right. ADR 0112, decided by the user, says that a trend holds when no value of its start mixes with those of its end, and that a least is asked beside that. Tried: 1, 9, 1 at one end and 9, 1, 9 at the other pass.
   - Fix: a trend with `claims` asks for `apart` true, in the schema and in the reader. With no claims the rule stays free. Every signed trend has it.
   - Important. Reproduced. Found by critic B.

3. **A trend can ask its ends more values than it has** (`trend.go:46`).
   - `ends` 999 on eight marks was taken. `README.md` said that nobody checks it. It is a count, and needs no verdict.
   - Fix: the reader refuses it, for each series claimed and, with `most`, for every other. It says how many to write, or what to leave out where a series has fewer than six values.
   - Important: the reading that the user signed refuses it. Reproduced. Found by the author; the user had asked about it.

4. **A title can say "most" where nobody claims it** (`README.md:467`; `taken.jsonl:120`).
   - "Arctic sea ice [grew|shrank] most in September" was taken with `most` false, and a case held it as right. The signed reading compares the other series only where `most` is true, so not even the verdict would have caught it. Tried on that reading: March from 16 to 15 and June from 12 to 6 give "The ice shrank most in March".
   - Fix: refused in the title that holds, on both sides, unless `most` is true. No word enters the closed lists of ADR 0118.
   - Important. Reproduced. Found by critic A.

5. **The title can speak of a series that did not change** (`README.md:428`; `claimed` in the schema).
   - Of two series claimed, the signed reading gives the title the way of the first that holds, whatever the title names. Tried on it: September mixed, March up by one, and the title says "The ice grew most in September". No doc told the author which series the title speaks of.
   - Fix: `README.md` and the schema say that it speaks of the first series claimed. What piece 5b must do is in its row of `.ai-docs/code/results.md`: where the first does not hold, the title is `unclear`.
   - Important, as a doc outside `.ai-docs/`. Reproduced. Found by critic A.

6. **Ten faults that no test sees** (`refused.jsonl`; `agree_test.go:250`).
   - The last marks, the third claim, a name claimed twice with another between, a name in other letters, a second series with too few values, a figure of the source or of the basis in a title, `ends` a hair over three, and a yes among the names of a claim: each could be let in with every test green. A pattern of `apartRules` hid the last.
   - Fix: ten cases, and the pattern names the values it excuses. `source/faults.py` now also reads each loop to its first item alone, to its first two and to its last: six more of the 63 were not seen, in the checks of the texts, and have five cases. So do names compared in any case: two of three change nothing, since the names of the series are already told apart in any case.
   - Important, by the letter of the scale. Reproduced. Found by critic B, the six by the author.

7. **The schema says of a title what is true of two things alone** (`result.schema.json:983`, `holds` and `unclear`; `.ai-docs/topics/design/data.md:107`).
   - "Before the two words it names only the thing that the difference is of, and after them only the first thing": in a trend there is no first thing. `unclear` was "when it does not hold", and in a trend that claims nothing it is the title always shown. `README.md` had been mended, and these left.
   - Fix: the three say what each is of.
   - Important, as a doc outside `.ai-docs/`. Verified. Found by critic A.

8. **The refusal of `ends` shows a number that nobody wrote** (`trend.go:52`).
   - Of 3.0000000000000000001 it said that `ends` has "3" and asked for a whole number, 3 or more.
   - Fix: it shows the number as it was written, and a case holds it.
   - Minor. Reproduced. Found by critic B.

9. **Honest words of time are refused in the title, and nobody says what to write** (`README.md:421`).
   - "After 24 hours, monados holds [more|less] memory" is refused of MiB, and so is "over time".
   - Fix: `README.md` gives the way out, "after a day". To take a word because a mark holds it would open the list that ADR 0118 closed, and the schema cannot see the marks.
   - Minor. Reproduced. Found by critic A.

10. **A title may set the last values beside any mark** (`README.md:454`).
    - "Larger than in 2004" passes where 2004 is a peak between the two ends, and is false.
    - Fix: `README.md` and the schema say to name no mark between the two ends. No check reads it.
    - Minor. Reproduced. Found by critic A.

11. **Four sentences out of line with a trend.** Minor. Verified. Found by critic A.
    - The runs "in the order they were measured": in a trend, in the order of its marks. Mended.
    - `README.md` did not say that a mark has `full` and may have `mark`. Mended.
    - With no `claims`, a phrase, a rule and a statistic do nothing. `README.md` says so.
    - `.ai-docs/topics/design/data.md` lets a trend leave zero, in words, and the contract says "from zero", as the signed drawings do. Kept: an open point of `.ai-docs/code/results.md`, for who draws the first trend.

12. **The text for the pull request counts two things that nobody checks, and `README.md` counted three** (the report of the implementation, "Rollout"). They are two now: that the marks stand in order, and that the first series claimed changes most. The pull request says those. Minor. Verified. Found by both critics.

13. **"Most" is taken of one series alone, compared with nothing** (the corrected commit: `trend.go`, `claimed` in the schema).
    - March alone with `most` true, and "most in March" in the title, passed on both sides, and the verdict of 5b would have found no other series to refuse it for. A case said "most in September" over a result of March alone.
    - Fix: `most` asks for two series, on both sides, as a title that compares asks for two things.
    - Important. Reproduced. Found by critic C.

14. **The title that is not clear did not say of which series it speaks** (the corrected commit: `unclear`; the example `ice`).
    - Where the first series claimed does not hold and the next does, the title is `unclear`. The one of the example said "No change of the Arctic sea ice is clear", false where March's change is.
    - Fix: the schema and `README.md` say that `unclear` too speaks of the first series claimed alone, and the example says "in September".
    - Important, as a doc outside `.ai-docs/`. Reproduced. Found by critic C.

15. **What the doc asks of piece 5b could be left undone with its cases green, and pieces 7 to 9 would have told a trend as two things** (`.ai-docs/code/results.md`, "The lines of each piece").
    - No case named there had a first series that mixes and a next one that holds, and a trend with no claims was left out. And the order to refuse a trend in the sentence and the canvases stood in the row of 5b, which goes when 5b ships.
    - Fix: the signed `thin` with March first and no `most`, tried on the draft: March misses the 10%, September holds. The trends with no claims. And each of 7, 8 and 9 has the order in its own row.
    - Important. Verified. Found by critic C, in two findings.

16. **Three refusals led to a worse text** (the corrected commit). Minor. Reproduced. Found by critic C.
    - A first claim left out, as told, gave the title to the next series: the refusal says now that the title speaks of the first.
    - `ends` was told to shrink for a series that nobody claims: it offers to leave `most` out too.
    - "Set most to true in claims" invited a false claim: it says now of which claims the word is. A name that holds the word cannot stand in such a title without the claim, and `README.md` says so.

17. **Two docs kept "most" out of the whole title, and two comments were broken** (`.ai-docs/topics/design/data.md`, `.ai-docs/code/results.md`; `trend.go`, `text_test.go`). `unclear` may say it: a signed title does. Mended. Minor. Verified. Found by critic C.

### Who notices a false trend

- **Today, nobody but the person who reads it, and only of one claim:** that the first series changes most. `ice` with March first and `most` true is read. The other false trend, an `ends` that its series cannot fill, is refused since this review.
- **It cannot be shown.** All that will write or draw a result, the sentence, the title, the canvases, starts from the verdict, and the verdict of piece 5 refuses a trend by name. `README.md` says that a trend is read and never shown until then.
- **It goes in a piece of its own, 5b, right after 5.** Tried over the draft of 5: a draft of 70 lines, `source/5b-trend-verdict.diff`, gives the levels, the verdicts and the ways of the signed reading on its three trends, `ice`, `thin` and `drift`, and refuses `ice` with March first. With its place in the judgment and its tests it is about 200 lines to read.
- Not in 5, whose 920 lines would pass 1,000. Not with the drawing of a trend, the increment 7 of the foundations: until then a false trend would be read by every piece between.
- It is an open point of `.ai-docs/code/results.md`, and what it must take is in "The lines of each piece".

- Question: where the count of `ends` goes, (a) here or (b) with the verdict; where the verdict of a trend goes, (a) a piece of its own after 5, (b) in 5, (c) with the increment 7 of the foundations; "most" in a title, (a) refused on both sides or (b) a line of `README.md`; `apart` false, (a) refused or (b) left free.
- Answer: (a) for each, decided by `manager-sessioni-claude` on the user's delegation, 2026-12-25; the last follows ADR 0112, which is the user's. On the example it set a condition, met in finding 1: the claim must hold on the whole signed series, and the example says that it is a sample, and its step.

### The faults that no test sees

The implementation left 62. Of these, 41 are words: 17 descriptions, 13 names of a refusal, 11 parts of its advice. Five repeat a rule that stands elsewhere: the type of the two texts of a mark, which `line` asks already, and `kind`, or the type of the record, which the top of the schema asks. For the other 16 a test must not fail, since nothing that a person can write tells the fault from the right code:

| Fault | Why no test must fail |
| --- | --- |
| the empty `default` of a `switch` taken out (`trend.go`) | it does nothing; the linter asks for it |
| -2 in place of -1 in `strconv.FormatFloat` (`trend.go`) | Go reads any negative number as "as many digits as it needs". The line is gone, with finding 8 |
| outcomes, pairs, answers: a rule that asks something | they have no `rule` |
| outcomes, pairs, answers: better and worse | they have no title that `holds` |
| outcomes: one name twice | it has one thing |
| pairs, answers: a title that compares nothing; the words of a title | they have no title |
| answers: the unit; time and speed; the figures | they have no unit, no phrase, no title |

- Such a fault lifts from one kind a rule about a member that the kind does not have. The member itself is refused by name before any other rule is read, and `refused.jsonl` has a case of each: "a rule of pairs", "a title of answers" and the like. A test that fell on the fault would ask what the rule says of something that cannot stand there.
- It was tried, not only argued. The reader with each of the 16 faults gave the same answer as the right one, word for word, to 12,228 inputs: every case, every example with each broken value, and each example with every member of the others. A seventeenth, "better and worse" lifted from the trend, which has that title, was planted as a check of the trial: it differs on two.
- One thing did change from run to run: Go picks "cannot" or "unable to" once for each process, in the error of a wrong type (`encoding/json/v2/errors.go:355`). No test compares that word.

**On the corrected commit** the script of this review planted 862, ten of them in two places at once: 852 alone, made from the lines of the piece, and the new kinds of finding 6. 124 do not build, the tests see 665, and 73 pass (`source/faults.txt`):

- 51 are words: 20 descriptions, 13 names of a refusal, 18 parts of its advice, each with letters added at its end. A test holds what the advice names, not each letter.
- 5 repeat a rule that stands elsewhere, the same as above.
- 17 change nothing: the `default` and the 14 rules on a member that a kind does not have, as above, and the two names compared in any case of finding 6.

The rounds in between found six holes in the cases of the corrections, closed here. The word "most" in the title of the example hid three: a case that takes the claims away was refused for that word and not for its own rule. The others: `most` that is a word and not a yes or a no, "Most" at the start of a title, and which advice goes with a series that nobody claims.

### Lines to read

| | As read | Now | Why |
| --- | --- | --- | --- |
| Piece 4b | 559 | 740 | the three rules, on both sides or in the reader, and their tests |

### Proposals

Both go to the one work on the skills, where the user is asked: the manager keeps the list. Nothing in the skills changed here.

| Proposal | Why |
| --- | --- |
| P5, in `.claude/skills/implementa/SKILL.md`, "Write and prove": "An example that claims something is given to the reading that the user signed, and its claim holds there." | finding 1 |
| P6, the same section: "The script of the faults also cuts each loop short, to its first item, to its first two and to its last, and lets each comparison of names pass in any case." | finding 6 |

## Doors

None is one-way today. The members and the rules of the schema become one at 1.0.0, with the plan of ADR 0118. The three new rules close: what they refuse can be let in later as a minor version, while closed after 1.0.0 it would be a major one. The user's yes on what a session decided is due before that, an open point of `.ai-docs/topics/design/data.md`, which now names the word "most" too.

Blast radius: this repository. No program calls the reader and nothing draws a result. The piece goes back with a revert.

## Since the last review

First review of the trend. `.ai-docs/reports/reviews/2026-12-25-result-words-and-kinds.md` read the four kinds before it; its fixes stand. Two of its classes came back:

- its 4, a false title that no doc admits: findings 4 and 5. One is a rule now, where words had failed;
- its 5, a member that enters with every test green: finding 6, by another way. The script looked at members and not at the ends of a list.

## Checks

- **The fast checks and the unit tests** on the corrected commit, over the default branch: green.
- **The schema in three languages,** on every case, every example and every member of an example with each broken value, 11,970: Go and Ajv 8.20.0 never differ. Python differs on one, as before: a unit that starts with a figure of another script, which it refuses as the reader does.
- **The advice of each new refusal, obeyed step by step** until the result was taken: seven paths, at most three steps, and no circle.
- **The drafts of the next pieces:** all six apply over the corrected piece as they are. With all of them laid, one test fails, on the five signed answers that row 9 of "The lines of each piece" names, as before this review.
- **What the default branch gained** since the piece was cut: #329, the words of this contract; #322, of monados; #328, the measures of a result, in `tokens/`; #332, piece 4, as it was reviewed; and #331, which touches monados alone. ADR 0132, which came with it, is about who draws, and touches nothing here. The piece meets it in the first lines of `.ai-docs/topics/design/data.md`, which now count three parts built.

## Independent critique

- Level: full, because the schema is a published interface.
- Critic: `.claude/agents/critic.md`, three times: A with the first half of the checklist, B with the second, on the piece as it was; C, on the first fixes and their three new rules, as the session that decides asked.
- Count A: 7 findings: 7 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 170,545 tokens, 5.3 minutes.
- Count B: 4 findings: 4 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 188,376 tokens, 7.2 minutes.
- Count C: 9 findings: 9 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 157,456 tokens, 3.4 minutes.
- Author: finding 3, asked by the user, and the six cut loops of finding 6; after C, the six holes that its rounds of faults found, above. The reply of A came before the author's own findings were in the draft; that of B after the notes on finding 3 and on the verdict.
- The briefs and the replies, word for word: `.ai-docs/reports/reviews/2026-12-25-result-trend/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted: finding 1 | the example given to the signed `result.mjs`; the whole series and the six samples | `bar:` P5 |
| A2 | Accepted: finding 7 | read | `held:` `.claude/skills/implementa/SKILL.md`, "A rule written in two places is whole in both" |
| A3 | Accepted: finding 5 | its script rerun | `held:` `.claude/skills/revisiona/checklist.md`, "A limit that a design accepts, and that whoever uses the system can meet, is written in the doc they read". The rung above words is the row of piece 5b |
| A4 | Accepted: finding 4, as a rule and not as a line of `README.md` | its script rerun | the same line; the rung above is taken here, a refusal with its cases |
| A5 | Accepted: finding 9 | rerun | |
| A6 | Accepted: finding 10 | rerun | |
| A7 | Accepted: finding 11 | read | |
| B1 | Accepted: finding 2 | rerun; ADR 0112, "Decision" | `held:` `.claude/skills/implementa/SKILL.md`, "Read … the ADRs in force of each path you will touch" |
| B2 | Accepted: finding 6 | each of the ten planted again: seen now | `held:` `.claude/skills/implementa/SKILL.md`, "A check that reads a list gets the faulty item first and not only last"; the rung above: P6 |
| B3 | Accepted: finding 8 | rerun | |
| B4 | Accepted: finding 12 | read | |
| C1 | Accepted: finding 13 | rerun | `work:` the word has no meaning of one series, and the rule was new |
| C2 | Accepted: finding 14 | rerun | `held:` `.claude/skills/implementa/SKILL.md`, "A rule written in two places is whole in both" |
| C3 | Accepted: finding 15 | computed again on the draft of 5b | `held:` `.claude/skills/progetta/SKILL.md`, "For each value and condition the design writes, name the test that fails when it is changed or deleted" |
| C4 | Accepted: finding 15 | read; "trend" searched in the drafts of 7, 8 and 9: nothing | `work:` a row of that table goes when its piece ships |
| C5 | Accepted: finding 16 | rerun | |
| C6 | Accepted: finding 16 | rerun | |
| C7 | Accepted: finding 16 | rerun | |
| C8 | Accepted: finding 17 | read | |
| C9 | Accepted: finding 17 | read | |

### Rebuttal

None: no finding was rejected.

## Sources

Read on 2026-12-25.

- The commit, whole; the report of the implementation; the review of the kinds before; the design, "Plan" and "Non-goals", and its draft of piece 5; ADRs 0112, 0118 and 0119; `.ai-docs/principles.md`, `.ai-docs/critique.md` and the checklist.
- The reading that the user signed, `source/src/result.mjs` and `cases.json` of `.ai-docs/reports/systems/2026-12-24-data-foundations-3/`, run on Node.js 26.15.1.
- Go 1.27.5: `go doc math/big.Rat.FloatPrec` and `strconv.FormatFloat`, and `encoding/json/v2/errors.go`. `github.com/google/jsonschema-go` v0.4.4, by what it did.
- Ajv 8.20.0 and `jsonschema` of Python 4.19.2, run.

Not verified: validators of other languages, such as Java, .NET or Rust; the JSON service of VS Code on this schema; how a person takes the new refusals. The Figma file was not read: this work takes nothing from it, and the session that decides said that this contract does not need it.
