<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of the contract of a result, 2026-12-24

- Skill: /progetta
- Commit: `f6351cdd`, in the worktree `.claude/worktrees/result-contract`, which holds the default branch at `e673e84e`. The run went on into 2026-12-25.
- Answers: `.ai-docs/reports/reviews/2026-12-24-design-result-contract.md`, findings 1 to 20. It replaces `.ai-docs/reports/designs/2026-12-24-result-contract.md`, called "the first design" here.
- Designs: increment 3 of `.ai-docs/reports/systems/2026-12-24-data-foundations-3.md`, called "the foundations" here.
- Decisions: ADRs 0118 and 0119, brought up to this design in this run.

## Summary

- The proposal is the one of the first design: `results/result.schema.json` is the contract, `internal/result/` is its one reading in Go, and the 105 published results of monados pass through it. What changes is what a false sentence meets: stricter rules, and a test that makes random results, reads every sentence of each and compares it with the numbers. That test finds both blocking findings of the review by itself.
- Two new folders, `internal/result/` for the mechanism and `results/` for the data. No file of the module that exists changes, but for lines in shared docs.
- Ten pull requests, whose drafts are ready: each builds, passes its tests, has no finding of the lint and changes under 1,000 lines that a person reads. Level: full, because it adds a published interface, a one-way door from 1.0.0.

**The author of this design, of the first one and of the review are the same session.** So a critic with an empty context read this design in this run, four times, in the place of a second review. It says that nothing is left that blocks: the design is ready, and the next step is the first increment. After it the plan alone was cut again, from six pull requests to ten, which give the same files byte for byte ("Plan").

## Goals

Terms. A *result* is all that a study says of one measure, as data. A *run* is one execution of a measurement. A *level* stands for a group of runs: their median or their mean. A *verdict* says whether a difference holds, by the rule of the study. The *reading* is the code that turns a result into verdicts and words. A *piece* is what is met alone: a page, a slide, an A4 sheet, a cover, the image of a README. The *signed reading* is the JavaScript of the foundations that the user signed. The *general test* is `FuzzEveryWordIsTrue`: random results, each sentence read and compared with their numbers. A *seed* is the number that a random result is made from: the same seed makes the same result.

The problem: the signed contract lives in a report, in JavaScript that no check runs, and nothing on the default branch can refuse a false claim. The first design answered it, and its review found two sentences that were false and passed.

| Goal | Met when |
| --- | --- |
| G1. A result that leaves the contract is refused by name, by the schema and by the reader alike | `TestSchemaRefusesWhatLeavesTheContract`, `TestReaderRefusesByName`, `TestSchemaAndReaderAgreeOnEveryBrokenMember`, `FuzzReaderTakesOnlyWhatTheSchemaTakes` |
| G2. A verdict is exact at its limits: 9.9, 10 and 10.1%; 99.4, 99.5 and 100% (ADRs 0110, 0111) | `TestReadingSaysWhatIsListed`, `TestExactlyTenPercentHoldsAtEveryScale` |
| G3. Every sentence is true of its numbers, and a piece changed by hand is refused (ADRs 0114, 0116) | `FuzzEveryWordIsTrue`, `TestPieceChangedByHandIsRefused` |
| G4. Each published result is read, with its words and the conditions of its study (ADR 0115) | `TestPublishedResultsFollowTheContract`, `TestPublishedResultsSayWhatIsListed`, `TestRegisterFollowsItsSchema` |
| G5. The Go reading says what the signed one says, but where a listed reason says otherwise | `TestReadingSaysWhatTheSignedOneSays` |
| G6. The next false sentence is found by a test, not by a critic | the general test runs in each pull request from the sixth on; on the first design it finds both blocking findings (Choice 1) |
| G7. Each increment ships from a draft that is ready | the ten diffs build, pass and have no finding of the lint, one on the other |

The request, part by part:

| Part | Holds | What the design does |
| --- | --- | --- |
| Close the two blocking findings with a test that fails without the fix | yes | "The findings of the review", 1 and 2 |
| A general test, not the found cases alone | yes | Choice 1 |
| The forbidden words, "than" among them, whole and in any case, with a list of right texts | yes | ADR 0118; 65 right texts in `testdata/taken.jsonl` |
| Each signed title passes, word for word, and the report says where they come from and how many they are | yes | 13 titles, all in `source/src/cases.json` of the foundations, on 15 results; its `states.json` repeats one. `source/titles.py` counts them there and compares them with `testdata/titles.jsonl` |
| One more decimal, for all the values of a comparison, with a written limit | yes. No ADR of the user fixes how many digits a level shows: ADR 0111 fixes the claim, and asks that who subtracts finds it | Choice 4 |
| The longest line still fits in the image | yes | Choice 2 |
| The first pull request may pass a thousand lines | no more: after the critique the limit of the user came, 1,000 changed lines, tests included, with the cases counted apart | "Plan": the longest has 993 |

## Non-goals

- **Drawing.** No place, width or mark: increments 4 to 7 of the foundations.
- **The verdict and the words of a trend:** increment 7. Until then the reading refuses them by name.
- **The phrases of the pages.** Eight of the 38 measures with numbers have a signed one, and enter now. `/copy-scrive` writes the other 30 before increment 4 of the foundations; until then a page of theirs is refused by name.
- **The words for who listens to a screen** (`heard` of the signed reading): increment 4 of the foundations. **The words of a row of a table, its summary and its order** (`outcome`, `tally`, `leads`): increment 6 of the foundations.
- **Changing monados,** and a public Go package or a program: as the first design.
- **A result that names its schema.** `$schema` is refused in a result: today a result is made in a test from a table, and never is a file. When a product writes one, the member is a minor version.
- **More rules on words.** Decided by the session on the user's delegation: from here on, a new case that makes no sentence false goes among the limits below, not in the contract.

**Limits, each one tried:**

- A text that a person writes can say something false that no list holds: a condition ("on a real desktop"), a phrase about something else, a denial ("not"), a word such as "quickest".
- A title for when nothing holds (`unclear`) can compare: "neither is clearly faster" passes, and so would "both are faster".
- An honest phrase or title is refused when it says a word of time or of speed in another sense, or with a unit that the contract does not know: "error rate" of "%", "boot time" of MiB, "speed" of Mbps, "clock rate" of kHz. The refusal says "the contract knows no rate in Mbps". One more unit is a minor version.
- A title can speak of a thing by a name that its result does not hold: "The other takes [more|less] time", where no thing is called so. The data cannot say which one is meant.
- **The contract holds the two words of a title to the values, and not what stands around them.** They stand there once. A verb can turn them, "monados saves [more|less] time"; so can a noun that no list holds, "[more|less] of the evening" of a speed. A person reads the title. No rule is added for these (question 9).
- "At once" says how short the lower value is, and not only that it is lower. The user signed it for a card that answers in 0 ms; the contract takes it of any time.
- Two names can look alike in two alphabets, a Latin "o" and a Cyrillic one, or in a script whose marks stand apart from their letters. Those marks pass, because "हिन्दी" is an honest name.
- A share can hide under a name that no list holds, as "‰".
- **A canvas and an image do not say what a run is made of** (`basis`), as "the median of 3 moves": the page does. The signed reading does the same (finding 10 of the critique). No sentence is false; increments 4 to 6 of the foundations draw those pieces, and say there whether it has room.
- The page of three things names two of them: the first, and the one whose difference leads. The third is in the image, and in the drawing of the page. The signed page does the same.
- The copy of the published entries grows old (Choice 7).

## Choices

Drivers, in order of weight: 1. a piece met alone is true (ADR 0103); 2. a fault stops at the entrance and has a name (principle 11); 3. one source for each fact (principle 9); 4. essential only (principle 10); 5. the patterns that exist (principle 13). Go is the user's (ADR 0020): a constraint. The choices of the first design that no finding touched hold as it argues them: Go for the reading, the validator in the tests alone, backquotes for a typed value, one table for the words and conditions of monados.

### Choice 1: how a false sentence is found

| Option | Finds a fault nobody thought of | Essential |
| --- | --- | --- |
| Random results within the schema, each sentence read by a second reading of the data (chosen) | yes: seven real faults, below | about 2,260 lines of tests, no new tool: the fuzzing of Go 1.27.5, `testing.F` |
| More listed cases (status quo) | no: two rounds of critics each found new false sentences past the listed ones | the cheapest |
| The check of a piece alone, `Check` | no: it accepts what the reading writes, true or false | nothing |
| `testing/quick` | in part: its values are random in type, and nearly none is a result the reader takes | nothing new, and the package is frozen |

- **How it works.** 96 bytes from a fixed seed choose a result: kind, names, runs, unit, rule, words, titles, members left out. The test decodes the JSON again by itself and works out each level, difference and verdict with exact fractions. Then it reads each sentence from the left, word by word, against those numbers. It never asks the reading what is true, and never believes the words that the data types: "slow" must be the way the values went.
- **What each pull request runs:** 8,000 seeds, always the same. Both random tests, with the rest of `results/`, take 2 s, and up to 8 on a loaded machine. The test also fails when no random result reaches one of the kinds, verdicts or media.
- **A fault is done again by its seed:** `go test -run 'FuzzEveryWordIsTrue/seed#12' ./results`. **The long run:** `go test -run '^$' -fuzz=FuzzEveryWordIsTrue -fuzztime=10m ./results`, tried here for 15 s: 56,718 results, none false. Both go in `.ai-docs/code/results.md`.
- **Why it wins:** on driver 1, alone. It loses on driver 4: it is the largest test here.
- **What it finds.** The first two rows were counted with this test as it was before the critique, on 4,000 seeds, and it typed less:

| Code | Seeds with a fault | Among the faults |
| --- | --- | --- |
| The first design | 2,123 | 1,701 images that name nobody (finding 1); 48 sentences with a word the wrong way (finding 2); 414 stops of the program (finding 5) |
| The first design with the fixes of the review | 730 | the image of three that does not say whose difference it gives, 429; a share that its two values do not give, 541 |
| This design | 0 of 8,000, and 0 on 240,000 others | the longer run had one false alarm, on a true title whose name holds a space that does not break: the reader of the test reads it now |

- **It is blind in two ways, and the critique met both.** Its reader can hold a false sentence for true: it took "20 % less" for 20 points. And its generator can fail to type a case: it never wrote `[shorter|longer]`. So a fault planted in the code says nothing of the second. The generator types now:

  | What | Values |
  | --- | --- |
  | The two words of a title | half the time a right pair of its unit; else one of 13 pairs, the extreme ones too, either way round. One time in 16 the second word is that of another pair |
  | What stands around them | nothing in half of the results with a title, which always hold; else a second pair, for the other thing; each thing first, or after "than", "next to", "compared with", "with" or a space that does not break; "than" before the two words; a name that the result does not hold; a comparison or a bracket typed by hand |
  | The noun after them, and that of a phrase | the one of its unit, "time", "speed" or "part"; one time in eight, any of the 13 words of time and of speed |
  | A name | another's, in capitals, with a space at its end, two spaces, a space that does not break, a filler, a blank, a joiner, a tag, a mark of shorthand, an accent or a mark of voice that stands alone; an honest one with marks of its own, "हिन्दी"; a comparison; a figure at its end |
  | The unit | four of time, "hours" among them, two of a rate, and four that say neither, "%" and "Points" among them; and seven that are refused, one time in 16 |
  | The phrases | the unit typed, filled, missing, or as the end of a possessive |
  | The runs | 1 to 10, of 19 distances, equal or not in number, or missing |

- **Risk:** the test reads wrong, and accepts what is false. So 161 faults were planted in the last drafts, one at a time (`source/faults.json`, `source/faults.txt`). A test sees 160 of them. The general test sees 103, and 3 of these no other test sees:
  - **The 27 of the review:** 26 are seen. The one that is left, "stands equal", changes no word: it tells apart two values that are the same. "Reached" does not fail a test: the program never ends, and the time limit of the tests stops it.
  - **The 29 of the critic,** from its three readings: this test sees 29. For one of them its reader had to learn that "The file takes less time with NixOS" is false when it is monados that takes less.
  - **The 28 wrong pairs of a title,** each let in alone, for a time, a rate, or any other unit: this test sees them all, on 4 to 31 seeds each.
  - **The 32 forbidden words,** each taken out of the lists of the reader: all are seen, by the listed cases or by the broken members, since a word is no matter of data.
  - The other 45 break the verdicts, the digits and the forms.
  - **One more, found by the critic at the end, no test sees:** the names of a title looked for from the shortest. Increment 8 closes it ("Open points").
- **What would prove it wrong:** a false sentence found by a person in a result that the generator can make.

### Choice 2: how the image of a README names its things

| Option | True alone | Essential |
| --- | --- | --- |
| A row for each thing, "Fedora 42: 38"; of three, the claim names its own: "−63.8 ms with `fast`" (chosen) | yes | the rows are the text of the drawing |
| Rows of three fields, name, value and verdict, for every medium (`Plan`) | yes | a type that only a drawing needs; increment 4 of the foundations can split a row |
| The names in the drawing alone (status quo) | no: finding 1 | nothing |

- **It fits.** Measured with the Inter of the project at the size of the image: a published head takes two lines at most, 297 pixels of 304. The longest that could be made, the longest measure with the longest name, takes four lines of at most 297, and its widest word is 133. The method gives 238 pixels for a line of 237 in the signed render.
- **The colon** parts a name from its value, since "Fedora 42 38" reads as one name. The last colon of a row is always that one: no value holds any. So increment 4 of the foundations can split a row with no doubt. `Plan`'s rows with fields close the same fault, and stay the better choice if a drawing ever asks a third field.
- **A cover has it too,** by the answer of the session, so no name is refused for its last figure. It costs one cover of the 77: "monados: 577, disko: 324" of "VM image, read after that" on the SATA SSD. Measured with the font and the room of the signed covers, on every cover of the published results: `source/covers.py` gives four widths of the signed report to the pixel, and `source/covers.jsonl` keeps three of the covers. The five of 86,776 fragments lose their rows too, and had no room for their claim already. A sheet and a slide put no value beside a name. No piece has an alternative text yet: increment 4 writes it from these rows.
- **Its foot** says the median or the mean and the number of runs, where they differ too: "medians of 3 runs and of 4". The signed one left both out then (ADR 0116).
- **Confirmation:** the general test asks for each thing by name and value; `TestReadingSaysWhatIsListed` holds two, three and one missing, word for word; `TestPieceChangedByHandIsRefused` takes a name away.

### Choice 3: what words a result may type

ADR 0118 argues the closed lists, and holds each rule added here. What this design adds to it, each with the false sentence that passed before:

| Rule | What passed before |
| --- | --- |
| The names of one thing are never those of another | "34% less time to read a file with NixOS than with monados: 25 ms, not 38", with the two short names crossed |
| `unit` is read as the other texts are | "38 ms faster with monados, 25 with NixOS", with the unit "ms faster" |
| `unit` is no share under another name, starts with no figure, and a rate stands in `whole` | "−7%" of a measure in "% of the CPU", where the difference is of points; "50% more time to read large files with NixOS than with fast: 3, not 2", with no unit |
| No character that nobody sees | two names made of one, on two rows that look empty |
| The two words of a title are a pair of a closed list, the one for the higher value first, and the unit says which pairs: a time, a rate, or neither | "monados takes a longer time", where it takes 34% less, from `[shorter\|longer]`; "monados has the best speed", of three things, where the third is faster; "monados takes a longer time" of 1,291 MiB/s against 395; "the battery of monados runs out sooner", of 8 hours against 5 |
| A word of time stands only where the unit is a time, a word of speed only where it is a rate; `words` says slower and faster only of a rate, and `ways` never says short or long of one | "monados takes [more\|less] time", of MiB/s; "226% more time to read a large file", of the faster one |
| No other word of a title compares, but "than" | "monados wins, and reads a file slower" |
| A title has its two words once | "monados reads a file faster, and disko default faster", from `[faster\|slower]` typed twice: the data gives both the same word |
| Before the two words stands only the thing that the difference is of, and after them only the first one | "NixOS takes less time than monados", where it takes more; the same with "next to", "compared with", or a space that does not break; a title about `fast` over a difference of `saving` |
| Where the unit is "%", the difference has a place for its unit, and no phrase types a share | "20 % less load", of 40% and 20%, which is half |
| Two names that differ in a space are one, and each letter with its accent is one character | "with Più than with Più: 25 ms, not 38" |
| A title types no figure that the measure, a name or a condition does not hold | "disko default takes slower time, by 34% than monados", typed by hand |

- A miss on a measure in per cent is in points, and its rule says of what, "10% of 38%".
- Each refusal says the field, the word it found and what to write instead: `TestReaderRefusesByName` asks for all three. That of a pair prints the pairs of that unit, and says of the study: `"shorter" would be said of a higher Wait, and "longer" of a lower`.
- **Why a closed list of pairs, and not a longer list of known words:** a word that is not known passes the second, right or reversed, and the critique found one in a list that two rounds had made longer. The first makes the false sentence impossible. It costs a study its own pair until a minor version.
- **Why the unit turns the pair, and not `better`:** the first answer to question 7 turned it by `better`. The critic tried it on a speed: the true title was refused, and the refusal offered the false one. The unit is already in each result, so no field is added. A field for the nature of a measure can contradict the unit, and each study would owe it.
- **What an unknown unit gets:** the neutral pairs, and better and worse, which look at `better` alone. "fps" and "Hz" are unknown today; one more unit is a minor version.
- **The way to stop,** decided with question 9: if another class of false titles is found, no rule is added, and the contract shrinks. The third reading found one, the title with two pairs. The shorter list kept in reserve would have left it, since "more memory, and NixOS more" is false too. So a title has one pair, and the list stays (question 10). From here on, what prints nothing false is a limit.
- **The strongest case against:** each rule is one more way to refuse an honest study. So 65 right texts must pass, "Thanos", "faster-whisper" and "worst case" among them, with the 13 signed titles and all 105 published results. Opening a rule later is a minor version, closing it a major one.

### Choice 4: how many decimals the levels show

| Option | Who subtracts finds the claim (ADR 0111) | Essential |
| --- | --- | --- |
| One more decimal for all the levels of a comparison, until they give the share that is written; at most one more than the runs have; past it, a refusal by name (chosen) | yes, or refused | one loop with a limit |
| The digits of the signed reading (status quo) | no: "12% more… 12 ms, not 10" | nothing |
| One more decimal for the value that needs it | yes | two values of one comparison with different digits |

- The refusal names `digits` and what to write: "write 2". No published result is refused.
- **What it costs:** where both values have more decimals, a zero has them too: "0.000%" and no more "0%".
- **Confirmation:** four cases of `verdicts.jsonl`, on both sides of the limit. With the limit one higher, or one lower, `TestReadingSaysWhatIsListed` fails.

### Choice 5: what holds the schema and the reader together

| Option | Sees a rule on one side alone | Essential |
| --- | --- | --- |
| Three tests: 267 listed refusals, a case for each forbidden word, and 65 right texts, read by both; every member of eight examples broken in 37 ways; the 8,000 random results, where the reader takes nothing that the schema refuses (chosen) | yes, but for a rule no value reaches | the lists serve both sides |
| A table of the rules in the reader, each with its witness, and each keyword of the schema taken away in the suite (`Plan`) | yes | the keyword loop needs a list of the rules that repeat another, 47 of them |
| The values chosen by hand of the fixes of the review | yes, for those values | the same |

- The six rules where the two may differ are listed in the test by path, each a rule between two members; a rule of the list that nothing needs fails too.
- **Each rule of the schema was taken out, one at a time** (`source/rules_test.go`): of 375, `schema_test.go` sees 268. Of the other 107, `agree_test.go` sees 60, by its broken members. The last 47 repeat another rule, as `type` beside a pattern and `kind` in each kind. The trial found 13 rules that no case held, ten of them a member too many in an inner record: each has its case now. Four that only repeated another are gone.
- **Limit,** for the person who adds a rule: a rule on one side alone whose value nobody lists, as "a measure of at most 60 characters", passes all three.

### Choice 6: how the answers of the signed reading are kept

| Option | A change on purpose is seen | A change by mistake is seen |
| --- | --- | --- |
| 45 results with the signed answers, and a list of the answers that differ, each with its reason (chosen) | yes, and one that no longer differs fails | yes |
| The signed answers edited where they differ | no: the change is hidden | yes |
| Prose (status quo) | in a report | no |

- It enters with increment 9, when every answer exists, and not with the verdicts as `Plan` asked. Its reason was that functions would be split for the lint in between; these drafts are already split.
- Three things are changed in the rows, and not listed one by one:
  - the colon of a cover, which the test takes away before it compares;
  - the title of four made-up rows, whose `[up|down]` is no pair now and became `[more|less]`, in the answer too;
  - in 30 made-up rows, a word or a unit that did not go together, as "in the wait" of a speed or "slower" of milliseconds: "in the load", or a unit such as "B/s", in the answer too. No row of a published result is touched.
- On a wider list, run once here on the last drafts: "What differs from the signed reading".

### Choice 7: which entries the tests read

As the first design: a dated copy of the last entry of each study, because the live files would make a robot's pull request red for want of words. The copy is of the entries at `e673e84e`:

| Study | Entry of | Measured on commit | Results |
| --- | --- | --- | --- |
| audio | 2026-12-14 | `c1e4c3883542` | 4 |
| boot | 2026-12-14 | `dca72a4411ff` | 1 |
| disks | 2026-12-17 | `9bd173202ea6` | 72 |
| memory | 2026-12-19 | `0d22db9926dc` | 9 |
| network | 2026-12-24 | `241ad194160e` | 19 |

The network has two entries more than at the first design. Copying the last one changed five of the 18 listed sentences, and no verdict: the test named each.

## The findings of the review

| # | Finding | Answer | The test that fails without it |
| --- | --- | --- | --- |
| 1 | The image names nobody | Choice 2 | the general test, `TestReadingSaysWhatIsListed`, `TestPublishedResultsSayWhatIsListed` |
| 2 | A false sentence passes the closed lists | slow and fast go with slower and faster alone, in the schema and in the reader; names never cross (Choice 3) | the general test, `TestReaderRefusesByName`, `TestSchemaRefusesWhatLeavesTheContract` |
| 3 | The schema takes what the reader refuses | each rule on one member is in the schema; Choice 5 | `TestSchemaAndReaderAgreeOnEveryBrokenMember`, `FuzzReaderTakesOnlyWhatTheSchemaTakes` |
| 4 | No test sees a wrong sentence past the first form | the general test reads every form of every piece; Choice 6 | the 27 faults "review:" of `source/faults.txt` |
| 5 | Accepted results stop the program | what is missing is said first; a foot of answers is empty | the general test, `TestReadingSaysWhatIsListed` |
| 6 | Comparisons typed by hand pass | ADR 0118; Choice 3 | `TestReaderRefusesByName`, a case for each word |
| 7 | Two published results say the same | "with a swap disk", "swap"; "without a swap disk", "no swap" | `TestPublishedResultsAreToldApart` |
| 8 | "+8%" of a difference that does not hold | "not clear, +8%" | the general test, `TestReadingSaysWhatIsListed` |
| 9 | A cover does not say "0" | "0", by ADR 0114 | the same two |
| 10 | Two equal values differ | refused, or one more decimal (Choice 4) | `TestReadingSaysWhatIsListed` |
| 11 | A cover that cannot be made gives nothing | refused by name | `TestReadingSaysWhatTheSignedOneSays` |
| 12 | Words of the request left out | eight phrases and one `basis` enter; the rest is in "Non-goals" with its increment | `TestPublishedResultsSayWhatIsListed` counts 23 pages |
| 13 | The way back is not one the schema can hold | "Doors": `oneOf` | none until a version renames |
| 14 | Where the change of a signed state is told | in the text of the tenth pull request | `/consegna` reads the text against the plan |
| 15 | Two increments hold two ideas | ten | each built and tested on the ones before |
| 16 | The lint is left to the end | done: no finding on any of the ten | the lint |
| 17 | The confirmation of the user is in no place that a release reads | an open point of `.ai-docs/topics/design/data.md` | none: said there |
| 18 | A result cannot name its schema | "Non-goals", with its reason | `TestSchemaTakesAnExampleOfEachKindAndNothingMore`: no member more |
| 19 | A trend that asks 3,000 values of two is accepted | with the verdict of a trend, increment 7 of the foundations | none until then |
| 20 | The copy of the network is not the last entry | copied again here, and again as the first step of increment 10 | `TestPublishedResultsSayWhatIsListed` names each sentence that changes |

What the first design held, and where it is now:

| First design | Here |
| --- | --- |
| `TestReadRefuses` | `TestReaderRefusesByName`, with the field and what to write |
| `TestEachMemberLeftOut` | `TestSchemaAsksEachMemberThatIsNotFree`, and the broken members for the reader |
| `TestAgree` | `TestSchemaAndReaderAgreeOnEveryBrokenMember` |
| `TestEveryMemberIsDescribed` | `TestEveryPartOfTheContractIsDescribed` |
| `TestVerdicts`, `TestLevels`, `TestLead`, `TestSentences`, `TestTitles`, `TestGroupsOfOutcomes`, `TestPieces` | `TestReadingSaysWhatIsListed`: 70 rows of verdicts, 51 of sentences, 32 of pieces |
| `TestFalsePieces` | `TestPieceChangedByHandIsRefused`, 11 changes on each piece |
| `TestPublished` | the four tests of `monados_test.go` |
| The limit of 12 tries for the digits | gone: the loop ends at one decimal more than the runs (Choice 4) |

## Conflicts

- **True alone against as many honest texts as can be:** truth wins, and the list of right texts bounds what it costs.
- **One source against essential:** the reader repeats the schema. The name of each refusal wins, and three tests hold the two.
- **A long search against a quick check:** 8,000 fixed seeds in each pull request, and a longer search by hand. The quick check wins, because a red that comes and goes is worse than a fault found later.

## Pre-mortem

Six months later this was undone. The three likeliest reasons:

1. **The word lists refused an honest study, and somebody loosened them one case at a time.** It holds. Changed for it: the right texts are a file that a rule cannot break; each refusal says what to write instead; and no new rule enters for a case that makes no sentence false.
2. **The general test was hard to read, and the first change to a sentence deleted it.** It holds in part. Changed for it: it is cut by what it reads, one file for the verdicts, one for a page, one for the canvases, and each fault says the text, the place in it and the result, in one line that can be run again.
3. **Nothing called the reading, and the first increment that drew needed other words.** It holds, and this work cannot change it: its callers are increments 4 to 6 of the foundations. The names of the package are free to change until then: it is inside the module.

## Doors and blast radius

| Choice | Door | Why |
| --- | --- | --- |
| The names, kinds and required fields of `result.schema.json`; its closed values; what `rule`, `least`, `statistic`, `{word}` and `{unit}` mean; its path and dialect | **one-way from 1.0.0**; until then a line in the changelog | products write results by it |
| The Go package, the table of monados, the copied entries, the backquotes, the tests | two-way | inside the module |

- **Migration plan:** no product uses Armorer. After 1.0.0 a new value in a list, a new optional field or a new kind is a minor version. A rename, a removal, a new required field or a changed meaning is a major one. The old name stays valid for one major version: the schema takes the old name or the new one, never both, by `oneOf`, and the description of the old one starts with "Deprecated since". The dialect stays draft-07, which has no word for it.
- **Backup:** none needed, no data is kept.
- **Test before the release:** `TestReaderRefusesByName` and `TestSchemaRefusesWhatLeavesTheContract` hold each value. **The confirmation of the user is due before 1.0.0:** "To decide" lists what it covers.
- **Blast radius:** no deployment reads it. When it is wrong, the unit tests of `armorer/` stop the pull request.
- **A cover at risk,** for increment 5 of the foundations: "39% fewer fragments". Nobody measured its width.

## Surface

None on a system: nothing listens, runs or keeps data. The reader takes text from a file of the repository. A number of more than 40 characters, or with an exponent that would fill the memory (`1e400000`), is refused before it is computed: `TestReaderRefusesByName`.

## Data and code

One deployment: none reads it. The rule, the statistic, the words and the conditions are data, in `results/`; the code names no study, measure or system (principle 12).

## Tests

All are unit tests, run by `task test:unit` on the machine of the user and in CI. Nothing here is long: the long run of the general test is by hand, and no check asks for it.

| Test | Holds | Enters with |
| --- | --- | --- |
| `TestEveryPartOfTheContractIsDescribed` | each member has a description | 1 |
| `TestSchemaTakesAnExampleOfEachKindAndNothingMore`, `TestSchemaAsksEachMemberThatIsNotFree` | the five kinds; a member more in each record; each member left out | 1, and grows with 3 and 4 |
| `TestSchemaRefusesWhatLeavesTheContract`, `TestSchemaTakesWhatOnlyLooksLikeARefusal` | 267 refusals, each one edit away from a result that passes; 65 right texts | 1, with 98 and 30 of them; 216 and 59 with 3; all with 4 |
| `TestReaderRefusesByName`, `TestReaderTakesEachExampleAndNothingMore`, `TestReaderTakesWhatOnlyLooksLikeARefusal` | the same lists, with the name, the field and what to write | 2, and grows with 3 and 4 |
| `TestSchemaAndReaderAgreeOnEveryBrokenMember` | the two refuse the same | 2, and grows with 3 and 4 |
| `TestSchemaTakesEverySignedTitle`, `TestReaderTakesEverySignedTitle` | the 13 titles that the user signed, each in its own result; their number is written in the test | 3, with the 8 of results of things; all with 4 |
| `TestReadingSaysWhatIsListed`, `TestExactlyTenPercentHoldsAtEveryScale` | each answer, word for word, at each limit | 5, and grows with 7, 8 and 9 |
| `FuzzReaderTakesOnlyWhatTheSchemaTakes` | the two take the same random results | 6 |
| `FuzzEveryWordIsTrue` | each sentence is true | 6, and grows with 7, 8 and 9 |
| `TestReadingSaysWhatTheSignedOneSays` | the signed answers | 9 |
| `TestPieceChangedByHandIsRefused` | a piece changed by hand | 9 |
| the four of `monados_test.go`, `TestRegisterFollowsItsSchema`, `TestRegisterHasTheWordsOfEachResultAndNoMore` | the published results: 51 differences hold, 24 mix, 26 have one run, 4 are too little; 11 answers and 94 things; 77 covers, sheets and slides, 94 images, 23 pages | 10 |

Each limit that the design writes, and what fails when it moves by one (`source/faults.txt`):

| Limit | Fails |
| --- | --- |
| one more decimal than the runs | `TestReadingSaysWhatIsListed` |
| four digits asked; 40 characters of a number | `TestReaderRefusesByName` |
| three runs make a group; four rows of a cover; a unit of six letters in a claim | `TestReadingSaysWhatIsListed` |

```sh
python3 -I source/faults.py <armorer with the ten diffs> <an empty folder> <go>
```

## Plan

Ten pull requests, in this order; each is green on the ones before it, and they are reverted from the last. `source/<n>-<name>.diff` holds each, and `git apply` takes the ten from the root of the monorepo, on `f6351cdd` and on the default branch at `933f2e1e`. After each one, `go vet`, the tests of the two packages and the lint of the module pass.

`/implementa` applies the diff, runs it again, writes the docs of its row and the text of its pull request. It changes no value of a draft without saying why.

**Read** is what a person reads line by line: code, tests and the schema, which is written by hand, the lines taken away included. **Apart** are the data: cases, examples, expected answers and the published results. Nothing is generated. The docs of each row are in neither: they are written with it.

| # | Title | Brings | Tests | Read | Apart |
| --- | --- | --- | --- | --- | --- |
| 1 | `feat(armorer): add the contract of a result` | the shape of a result of things: `results/result.schema.json`, `schema_test.go`, `testdata/{examples.json,refused.jsonl,taken.jsonl}` | rows 1 to 3 | 838 | 330 |
| 2 | `feat(armorer): refuse a broken result by name` | the reader of that shape: `internal/result/{contract,read,refusal,words}.go`, `results/agree_test.go` | rows 4 and 5 | 842 | 0 |
| 3 | `feat(armorer): hold the words of a result to its unit` | the words of a canvas and the title, in the schema and in the reader; `testdata/titles.jsonl` | rows 1 to 6 | 985 | 201 |
| 4 | `feat(armorer): add the other four kinds of a result` | outcomes, pairs, answers and trend, in the schema and in the reader; `internal/result/trend.go` | rows 1 to 6 | 872 | 281 |
| 5 | `feat(armorer): judge the difference of a result` | `internal/result/{judge,digits,claim,number}.go`, `says_test.go`, `testdata/{bases.json,verdicts.jsonl}` | row 7 | 920 | 290 |
| 6 | `test(armorer): read the claims of random results` | the general test: `results/{random,truth,scan}_test.go` | rows 8 and 9 | 953 | 0 |
| 7 | `feat(armorer): write the sentence of a page` | `internal/result/{page,foot}.go`, `testdata/sentences.jsonl`, `results/{page,reason}_test.go` | rows 7 and 9: sentences | 943 | 28 |
| 8 | `feat(armorer): write the title, the foot and the image of a result` | the rest of `page.go` and `foot.go`, `internal/result/canvas.go`, `testdata/pieces.jsonl`, `results/canvas_test.go` | rows 7 and 9: titles, feet and images | 895 | 89 |
| 9 | `feat(armorer): write the canvases of a result` | `internal/result/spoken.go`, the check of a piece, `false_test.go`, `signed_test.go`, `testdata/{signed,signed.differs}.jsonl` | rows 7 and 9 to 11: every form | 993 | 76 |
| 10 | `feat(armorer): read the published results of monados` | `results/{monados.json,monados.schema.json,monados_test.go}`, `results/testdata/monados/` | the last row | 435 | 575 |

**The cut.** The first plan had six pull requests, of 1,034 to 2,661 lines. After the critique the session `manager-sessioni-claude` gave the limit of the user, on their delegation: at most 1,000 changed lines in a pull request, tests included; what is generated or only data is counted apart; code and tests are never parted; a piece that loses its sense when cut stays whole, with the reason; and no more pieces than needed.

- **None needed the exception.** The files hold 8,480 lines to read, so nine pull requests are the least there could be, and all of them full. Ten give each one idea.
- **The schema and its reader grow together,** by what a result can say: its shape, then its words, then its other kinds. The schema whole is 1,366 lines, and with its tests 1,838: cut by file it passes the limit. Cut this way each step has both sides, so `TestSchemaAndReaderAgreeOnEveryBrokenMember` holds each of them from the second on.
- **It is the plan alone that changed.** The ten end in the files that the six ended in, byte for byte. So what the critic found and what `source/faults.txt` says stand. No reader with an empty context has read the new cut.
- **What a pull request holds on its own.** Each of the 161 planted faults was tried at the first pull request that has its code: 146 are seen there. Of the other 15, 14 are seen by a later one, and one never, since it changes no word:

| Code of | Faults | Seen there | Seen later |
| --- | --- | --- | --- |
| 2 | 45 | 37 | seven values of the lists of words with 3 and 4, whose cases are titles and phrases; "digits of 4 refused" with 5 |
| 3 | 53 | 52 | the pair "later\|at once" for a unit that is neither a time nor a rate, with 8 |
| 4 | 2 | 2 | |
| 5 | 26 | 21 | a miss of a share, with 6; two outcomes that touch, pairs written as none and "one step more of a level", with 7; "stands equal", never |
| 7 | 6 | 5 | an empty count, with 8 |
| 8, 9 | 29 | 29 | |

- **What waits between two of them.** Until 3, a phrase may hold a figure, or a time over a unit that is none. Until 6, the listed cases alone hold a verdict. Nothing reads the contract before increment 4 of the foundations, so neither reaches anyone.

Each JSON file has its `.license` beside it. The first step of increment 10 copies the last entry of each study again; the test names each sentence that changed, and the numbers of its text are written again.

The docs. None of the shipped files names `.ai-docs/`, an ADR or a report:

| With | Doc | Becomes |
| --- | --- | --- |
| 1 | `.ai-docs/code/results.md` | new, from `.ai-docs/templates/module.md`: the lists, how to add a refusal and a right text, what no test holds |
| 1 | `.ai-docs/overview.md` | the row of `results/`; "the data lives in `tokens/`" and in `results/` |
| 1 | `CLAUDE.md` and `AGENTS.md` | the map gets `results/`, and with 2 `internal/result/`; 176 lines today, of 200 |
| 1 | `CHANGELOG.md` | its first sentence covers the contract of a result too; "Added" names the schema. With 4 it names the five kinds |
| 1 | `README.md` | where the schema is, for who writes a result, and its limits: three things; with 3 the closed words, with 4 the four series |
| 2 | `.ai-docs/code/internal/result.md`, `.ai-docs/overview.md` | new, from the same template, and its row; each later increment adds its part |
| 3 | `.ai-docs/code/results.md` | the two rules where the two may differ, and with 4 the other four; what a title can name (finding 23) |
| 4 | `.ai-docs/topics/design/data.md` | "The contract" points to the schema, now whole |
| 6 | `.ai-docs/code/results.md` | the random results and the general test: what it reads, how to run it long, how to do a seed again |
| 10 | `.ai-docs/code/results.md` | the table of monados, and when to copy the entries again |

The text of each pull request, beside what its diff does. The rows it tells are those of "What differs from the signed reading".

- **1.** "This is the first of four that bring the contract: the shape of a result of things. Its words and its title come with the third, the other kinds with the fourth. Of its lines, 838 are the schema and its tests, and 330 are cases. Nothing reads it yet but its tests."
- **2.** Rows 1 and 2.
- **3.** Rows 1, 3 and 4. "From here a phrase holds no figure, and no word of a time or of a speed that is not of its unit: the two before let them pass."
- **4.** "The contract is whole."
- **5.** Rows 5 and 6. "The listed cases hold each verdict here. The general test, which reads the claims of random results, is the next one: together they are over 1,800 lines."
- **6.** "Tests alone: they hold the code of the one before."
- **7.** Rows 7 and 8.
- **8.** Rows 9 to 11, 14 and 16.
- **9.** Rows 12 to 15. "The signed covers had no colon between a name and its value."
- **10.** Rows 17 to 20, and, word for word:

  > This changes a state the user signed. "Clock one hour ahead" was drawn "Not clear". It is a loss that holds: 5.14 s with monados, 0.31 s with NixOS, three runs each, and no run of one is near the other. The limit of 5 s that hid it is for two dates of one history, and never judges two systems (ADR 0119).

  Then: "Those are the numbers of the entry that was drawn. The last entry says the same: 5.10 s against 0.28."

### Open points

Found by the last reading of the critic. Neither prints anything false in the drafts; each is closed by the increment that brings its file.

| Finding | With | What to do |
| --- | --- | --- |
| 22 | 8 | a row of `sentences.jsonl` with the things "disko default with LUKS2" and "disko default", whose title names the first; `subject` of `page_test.go` looks for the longest name first; then the order of `namedIn` turned round makes both tests fail |
| 23 | 3 | in `taken.jsonl`, "[More\|Less] time goes by with monados" becomes a title that names its thing before the two words; `.ai-docs/code/results.md` says that a title which starts with its two words can name only the first thing |

### What differs from the signed reading

| # | What | Signed | Here | Why | In |
| --- | --- | --- | --- | --- | --- |
| 1 | Words, names, units and figures | free, but in a phrase | the closed lists, no comparison, no figure of its own | ADR 0118 | 2, 3 |
| 2 | A backquote in a name; a number from 1e15 up, under 1e-12 or over 40 characters | taken | refused | backquotes mark a typed name; the memory | 2 |
| 3 | A rate that a slide leaves out | "11 waits for a card" | refused, and says to write "per second" | the slide was false | 3 |
| 4 | A title that compares, or judges, outside its two words, that has its two words twice, whose two words are no pair of its unit, or whose words of time or of speed are not of its unit | taken | refused; the 13 signed titles pass | Choice 3 | 3 |
| 5 | Two values that do not give the share between them | "12% more… 12 ms, not 10" | one more decimal, or refused | ADR 0111 | 5 |
| 6 | A difference of nothing | "0.000000 ms" | "0 ms" | the numbers are exact | 5 |
| 7 | One thing alone that is missing | " GiB with one. Median of 0 runs." | "no result with one", and why | the sentence was broken | 7 |
| 8 | A share of a measure in per cent | "the difference is 10% or more" | "10% of 91%" | a share of what | 7 |
| 9 | A title about a thing that the difference is not of | "the card of `fast`…" over a difference of `saving` | refused | the title was false; the test result of the foundations is wrong, and not the rule | 8 |
| 10 | The image | head and foot, names in the drawing | the names and the values too, and whose the difference is, of three | ADR 0116 | 8 |
| 11 | The image of what does not hold | "+8%" | "not clear, +8%" | the signed row of a table says it so | 8 |
| 12 | The zero of a cover with a level written as zero | "lowest first", or nothing | "0" | ADR 0114, by the user | 9 |
| 13 | A cover with nothing that says how it was measured | no form | refused by name | ADR 0114 | 9 |
| 14 | A name and its value on one row | "monados 25" | "monados: 25" | Choice 2 | 8, 9 |
| 15 | A difference of shares on a canvas | "20 % less" | "20 points less" | ADR 0111, by the user | 9 |
| 16 | The foot of an image whose things have another number of runs | neither the median nor the runs | "medians of 3 runs and of 4" | ADR 0116, by the user | 8 |
| 17 | The state "Clock one hour ahead" | "Not clear" | a loss that holds | ADR 0119 | 10 |
| 18 | Wi-Fi and sound | radios or card simulated | also "in a virtual machine" | ADR 0115 | 10 |
| 19 | The two tables of the memory | "in a virtual machine" | also with or without a swap disk | two results said the same | 10 |
| 20 | The unit of the disks | "pieces" | "fragments" | the word of the study | 10 |

The two readings were run side by side on the last drafts, on 160 results made from the published ones and on 3,000 random ones, with the colon of row 14 taken away. Every difference has its row above:

- **160 results:** eight answers differ. Six are the zero of a cover (row 12), one is a title (9), and one a phrase that says "speed" of a share (4).
- **3,000 results:** 1,216 answers differ. 332 results are refused for a rate left out of the slide (3), 71 for "slower" said of a share (4) and 10 for their digits (5). Of the others, 343 are the zero of a cover (12), 96 the points of a canvas (15), and 364 are "0" for "0.000000" (6), what is missing (7) or a share of what (8).
- **These random results were made before the unit turned the words,** and typed "waits" of a speed and "slower" of milliseconds. Before the comparison each got a word or a unit that go together, in the signed answer too, by one program for all.

## Rollout

- **How it reaches its users:** by the merge. No release, no deployment, no product.
- **Old and new together:** nothing reads the contract until increment 4 of the foundations.
- **The check of the owner,** in `armorer/`: `task test:unit`.
- **The signal to go back:** that check red on the default branch. The way back is a revert, from the last of the ten.

## To decide

Asked in six sets, answered by the session `manager-sessioni-claude` on the user's delegation. The first set is in the review; the last three came from the critique.

| # | Question | Recommended | Answer |
| --- | --- | --- | --- |
| 1 | **One-way door:** the stricter rules on names, units and titles, with a list of right texts, and what to write in each refusal | yes | yes, **and the user confirms it before 1.0.0** |
| 2 | The image of three says whose difference it gives | yes, if its longest line still fits | yes; it fits (Choice 2) |
| 3 | One more decimal, for all the values of a comparison, with a limit | yes | yes |
| 4 | **One-way door:** the units "percent", "% of the CPU", a figure at the start, a rate left out of the slide | refused | refused, **confirmed by the user before 1.0.0** |
| 5 | **One-way door:** in a title, no comparing word outside its two, and first the thing that the difference is of | yes, and the test result is corrected, not the rule | yes, **confirmed by the user before 1.0.0** |
| 6 | **One-way door:** "best", "highest", "lowest", "worst" in a title | allowed, with a note | refused in titles and free in the names of measures: allowing them later is a minor version, the contrary a major one. **Confirmed by the user before 1.0.0** |
| 7 | **One-way door:** the two words of a title: a closed list of pairs, a longer list of known words, or a limit | the closed list | the closed list, with "at once" and "later", which a signed title has, turned by what is better (question 9 changed that); the refusal prints the pairs and says of what each word would be said; a test holds each signed title. **Confirmed by the user before 1.0.0** |
| 8 | "Fedora 42 38" on an image: a colon in each row, or refuse a name that ends in a figure | the colon | the colon, wherever a name and its value stand on one row: the cover too |
| 9 | **One-way door:** what turns the two words of a title: the unit, a new field for the nature of the measure, or a limit | the unit | the unit, with no new field; the general test holds the speed, the battery and a unit that the contract does not know; and the way to stop, above. **Confirmed by the user before 1.0.0** |

| 10 | **One-way door:** a title with two pairs of words: one pair for each title, one pair and a shorter list, or a limit | one pair for each title | one pair, and the list stays as the unit decides it. The refusal says what to do: a second comparison is another title, or a sentence in the text. **Confirmed by the user before 1.0.0** |

- Two rules that the author added, a figure of its own in a title and a title about another thing, were approved by the same session, with the same confirmation. Two parts are stricter than the answers, by the author, and named here: a word of time or of speed is refused even where the measure says it (question 9 let it pass), and after its two words a title names only the first thing, whatever joins them (question 5 asked it of "than").
- **After the critique the same session accepted the design,** the two stricter parts with it, and asked to cut the plan again by the limit of the user ("Plan").
- **What the user confirms before 1.0.0:** the closed rules of ADR 0118, all of them, and the way back by `oneOf`.
- **Two proposals for the checklist of `/revisiona`, still waiting for the yes of the user,** and not written there:
  - of the review: "A rewrite is held by a file of the answers of what it replaces, compared by a test; a comparison run once proves only the code of that day.";
  - of the critique: "A random test proves only what its generator can type: each case found by hand is typed by the generator too, and the test fails when its rule is taken away."
- The other proposal of this work, on a limit between two dates, is in `.claude/skills/sistema-progetta/SKILL.md` by #273.

## Independent design

`Plan` designed the same correction on its own. It could not write files, so it ported the reading to Python and tried its faults there.

It reproduced twelve faults on the drafts with the fixes of the review. Eleven are closed, each with its cases:

| Its faults | Here |
| --- | --- |
| crossed names; a comparison in the unit; a swapped title; words in another case, and "than"; a cover with no unit; names that nobody sees; a forged count, "million runs" | Choice 3 |
| the image of three | Choice 2 |
| the share and its values | Choice 4 |
| what only the reader refuses: `digits` written 2.0, a carriage return, a space that does not break | 2.0 is taken by both, the rest is refused by both |
| the frozen test that skipped comparisons | Choice 6: every field of every row |
| the page of three that leaves one out | **not closed:** a limit, in "Non-goals"; no sentence is false, and the signed page does the same |

| Where it differs | Here | Why |
| --- | --- | --- |
| Rows of a piece with fields | rows of text | Choice 2 |
| `anyOf` of the pairs in the schema | `if` and `else` | both take the same; the refusal of an editor names the list |
| A table of rules, and the keyword loop in the suite | three tests, and the loop as a trial | Choice 5 |
| `each` from a closed list | a list of words that count, refused | a study calls its runs "packets" or "moves" |
| The signed answers with the verdicts | with 9, when every answer exists | Choice 6 |

## Independent critique

- Level: full, because it adds a published interface, a one-way door from 1.0.0.
- Critic: `.claude/agents/critic.md`, in the place of a second review: the author and the reviewer of the first design are this same session.
- Count: 23 findings in four readings, three blocking: 23 accepted, 0 rejected, 0 to decide. Cost: 172,000 tokens and 7 minutes for the first reading, 5 minutes for the second, 3 for the third and 4 for the fourth; 363,000 tokens reported after the fourth, which seem to count the four together.
- Plan: "Independent design" above. It found the crossed names, the unit that compares, the hidden characters and the decimals before the first draft of this report, and moved the frozen answers into a test.

- Not read by it: the cut of the plan in ten, made after its last reading.

**It said "not ready" twice, then "nothing left blocks the design", and at the end "nothing is left that blocks": the design is ready.** Each brief and each reply is word for word in `2026-12-24-result-contract-2/critique.md`.

### Verdicts

**First reading.** Each case was made again on the drafts it read, then refused or said right by the corrected ones. "Seeds" are those of the 8,000 on which the general test fails when the fix alone is taken away (`source/faults.txt`, "critic:").

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1, blocking | Accepted. A canvas says "20 points less"; with the unit "%", `difference` holds `{unit}` and no phrase types a share | 40% against 20% said "20 % less" on a slide and "less % of the CPU" on a cover. 206 seeds; two rows of `pieces.jsonl` | `held:` ADR 0111, "A share is said in points" |
| 2, blocking | Accepted. The two words of a title are a closed list of pairs (questions 7 and 9) | `[shorter\|longer]` printed "longer" of the shorter time. 9 seeds; `refused.jsonl` holds each pair reversed | `bar:` a random test proves only what its generator can type: each case found by hand is typed by the generator too, and the test fails when its rule is taken away |
| 3 | Accepted, by the same list | `[worst\|best]` printed "monados has the best speed" of three things. 16 seeds | `held:` ADR 0118, in a title "no 'best', 'highest', 'lowest' or 'worst'" |
| 4 | Accepted. After "than" the thing that the difference is of is refused | "NixOS takes less time than monados". 75 seeds; a row of `sentences.jsonl` | `bar:` the same as 2 |
| 5 | Accepted. The foot of an image says the median or the mean, and each number of runs | 2 runs against 3 said neither. 86 seeds; five rows of `pieces.jsonl` | `held:` ADR 0116, "refuses every piece… that leaves out one of its words" |
| 6 | Accepted for the characters that nobody sees, the spaces and the accents; a letter that looks the same in two alphabets is a limit | the seven names it typed are in `refused.jsonl`. 19 to 41 seeds for each | `bar:` the same as 2 |
| 7 | Accepted. A colon parts a name from its value, on a cover too (question 8) | "Fedora 42 38". 1,836 seeds on an image, 263 on a cover | `work:` the signed drawing parts the two by place, and a row of text cannot |
| 8 | Accepted. A case for each forbidden word | each of the 32 words taken out of the lists of the reader makes a test fail; six had no case of their own after the first correction, and have one | `held:` ADR 0118, "a case for each closed value" |
| 9, minor | Accepted | the unit "s" in "the file's head". 5 seeds; a row of `refused.jsonl` | |
| 10, minor | Accepted, as a limit: no sentence is false, and the signed canvases do the same | "Non-goals", "Limits" | |

- **What it says of the general test is the most useful line:** the planted faults changed the code and never the generator. So the generator types now each case that it found, and the design lists what it can type (Choice 1).
- **Its runner-up,** rows with fields, is weighed again in Choice 2.

**Second reading,** of the corrections at `96249131`. It found the first blocking finding closed, and the second closed for a time and not for a speed.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 11, blocking | Accepted. The unit turns the pair (question 9) | 1,291 MiB/s against 395: "a shorter time" was refused, and "a longer time" offered. A pair let in for a rate: 4 to 9 seeds | `bar:` a list of words is closed only when the fact that makes each word true is in the data that the rule reads |
| 12 | Accepted, by the same rule | 8 hours against 5, more is better: "runs out sooner". Two rows of `sentences.jsonl`; a pair let in for a time: 7 to 12 seeds | the same |
| 13 | Accepted. Each wrong pair is a fault of its own, for each kind of unit, and the general test sees all 28 by itself. Half of its results now hold for sure, and little but the title changes in them; the seeds went from 4,000 to 8,000 | `source/faults.txt`, "a pair let in" | `bar:` the one of finding 2: it was written there, and not done for each pair |
| 14 | Accepted. After the two words stands only the first thing, whatever joins the two, and names are compared with their spaces folded | six rows of `sentences.jsonl`, "next to" and "compared with" among them. 75 seeds | `work:` a rule on one word, "than", is read past by the next word |
| 15, minor | Accepted. `faults.py` counts the seeds itself, and refuses to start on drafts that fail with no fault; the numbers here are from `faults.txt` | the numbers of the first table are the new ones | |
| 16, minor | Accepted. "More", "less" and "fewer" have their case | three rows of `refused.jsonl` | |
| 17, minor | Accepted: the sentence of Choice 1 says how many the general test sees, and how many no other test does | Choice 1, "Risk" | |
| 18, minor | Accepted for the two Japanese marks of voice, the marks of shorthand and the note with no head; the marks of other scripts are honest letters, and pass | "Limits"; ADR 0118 says which marks | |
| 19, minor | Accepted: "pct" and "％" are refused | two rows of `refused.jsonl`; "‰" is a limit | |

- **Its runner-up,** the nature of the measure taken from `ways`, is the same thought: a result with a title has often no `words`, so no `ways`, and always a unit.

**Third reading,** of the corrections at `eb7e81a9`: "nothing left blocks the design, but settle finding 20 before the first pull request, because the schema decides it". It found 11 to 19 closed, ran nine faults again and got the seeds of `source/faults.txt`.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 20 | Accepted. A title has its two words once (question 10) | "monados reads a file faster, and disko default faster". 35 seeds; two rows of `refused.jsonl` | `bar:` the same as 2: no random title had two pairs |
| 21, minor | Accepted as a limit, and the refusal says "the contract knows no rate in Mbps", and no more "Mbps is no rate" | "Limits"; a row of `refused.jsonl` holds the words | |

- **It made one claim of this design stronger:** it ran the signed reading itself on the 45 rows of `signed.jsonl`, 30 of them with other words, and it says "45 results, 0 different". So those answers are still the signed ones.
- **Its runner-up,** one pair for each title with the shorter list, is question 10.

**Fourth reading,** of the correction at `cded14e3`: "20 is closed, I found no new false sentence that the data makes, and nothing is left that blocks". It turned off the rule on places and ran 48,000 seeds with the old reader of the test and with the new one: both flag the same 1,410 titles.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 22, minor | Accepted, as an open point of increment 4, now 8 | no test holds the order in which `namedIn` looks for the names of a title, the longest first. The code is right; with the order turned round every test stays green, and a title could name the wrong thing | |
| 23, minor | Accepted, as an open point of increment 1, now 3 | "[More\|Less] time goes by with monados" is among the right texts, and as the title of a difference of monados it is refused | |

- **Its runner-up,** the shorter list of pairs, it gives up itself: "Keeping the list is the better choice".

## Sources

Read on 2026-12-24 and 25:

- The review, with its `source/`; the first design, with its `source/`; the foundations, with their `source/`; ADRs 0020, 0023, 0103, 0110 to 0116, 0118 and 0119.
- `internal/dtcg`, `tokens/schema_test.go`, the scripts and the configuration of the lint in `../tools/checks/`, at `f6351cdd`.
- Go 1.27.5, in its installed source: `testing/fuzz.go`, `testing/quick` ("The testing/quick package is frozen and is not accepting new features"), `encoding/json/v2`, `math/big`, `math/rand/v2` (ChaCha8), `regexp`.
- `github.com/google/jsonschema-go` 0.4.4, in the module cache; JSON Schema draft-07.
- monados, at `e673e84e`: `benchmarks/results/*.jsonl` and `claude_docs/code/benchmarks.md`.
- The Inter of the project, `fonts/inter/InterVariable.woff2`, for the widths of Choice 2.

Not verified:

- **The width of any sentence on a canvas.** The forms come in order, the fullest first; what fits is for the increments that draw.
- **That a person who reads the general test finds it clear.**
- **The long run past 15 seconds** of the native search. The 240,000 other seeds ran in twelve parts of 20,000.
