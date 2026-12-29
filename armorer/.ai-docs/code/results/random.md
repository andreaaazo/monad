<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The random results of results/

A part of `.ai-docs/code/results.md`: results made at random, given to the schema and to the reader,
and the general test, which reads all that is written of them.

## Random results

`random_test.go` turns 96 bytes into a result: each choice takes one. `FuzzSchemaAndReaderAgree`
gives 8,000 of them to the schema and to the reader, and wants both to take each one or both to
refuse it. Nearly half are taken.

The reader refuses more, by the rules that draft-07 cannot say. `breaks()` of `given_test.go` works out
seven of them again, from the result alone: a name that nobody can tell from another, a phrase that
leaves its unit out, one that names a thing, a pair with a run too many, a series with a value too few, a
claim of what is not there, a title that says what is done without a thing. The reader must refuse a
result that breaks one, and no other that the schema takes. No random result breaks the other rules of
the reader alone, listed under "A case" of `.ai-docs/code/results.md`: one that does enters `found.jsonl`
only with its rule in `breaks()`.

- **They change at each run,** so that each run looks where none did. The design had chosen the
  same 8,000 for ever, since a red that comes and goes is worse than a fault found later; the user's
  delegate asked for others at each run on 2026-12-25, on two conditions, the next two points.
- **A red says what to do:** the result, the line that does all of them again, `RESULTS_START=<n> go
  test -run '^<the test>$' ./results`, and to try it on main, since the fault may be older than the
  change under test. The start is good for one version of `random_test.go`: a choice more there
  changes every result. The line is written as the test starts too: a fault that never ends stops it
  at the time limit, where nothing else is said.
- **What was found is tried for ever.** The fix of a fault adds the result that showed it to
  `testdata/found.jsonl`, whole, with a `name` that says what was wrong. Most of
  those there today come from faults planted by hand, ones that 8,000 results meet fewer than ten
  times, and a few from a red of this test: each was seen to stop the fault it is named after.
- **To look for longer,** by hand and never in a check: `go test -run '^$'
  -fuzz=FuzzSchemaAndReaderAgree -fuzztime=10m ./results`, which changes bytes as it learns, or the
  same test again and again with `-count=1`, or Go answers from its cache. What `-fuzz` finds it
  leaves in `testdata/fuzz/`, as bytes that mean another result at the next change of the generator:
  the result goes to `found.jsonl`, and the file away.
- **To add a rule, a word or a kind,** the generator types it, right and wrong: what it never types
  is never tried. A new unit of time or of rate has its line in `lasts()` or in `runs()` too, or a
  true phrase beside it is red. The test fails when no result reaches one of the kinds, or breaks one
  of those seven rules.
- It takes about a second, and the general test another.

## The general test

`FuzzEveryWordIsTrue` gives the random results to `Judge()`, and reads what comes back as a person
with the numbers at hand would. It works out each level, each difference and each verdict by itself,
with whole fractions, and never asks the reading what is true. `TestEveryWordIsTrueOfWhatWasFound`
does the same on `testdata/found.jsonl`. Five rules have no source but the code and its doc, and
the test has them by the same steps, so a mistake in one of them passes both: the order in which a
verdict leads; the digits of a share; the decimals that the least level needs (`fewest()`); the
first word that keeps its capital (`opens()`); and how far under the percent of the rule two written
levels may read, half of the last decimal of that percent, and of one decimal at least unless the
levels have four. Half of one per cent is let pass
only where a share is said and no decimals write two levels that reach the rule, which the test
tries by itself (`reached()`): it let it pass of every share before, as the code did, and saw
nothing.

| It reads | It wants |
| --- | --- |
| each verdict (`truth_test.go`) | the reason, the sign and the one that leads to be those of the runs; "most" said only where no other series changes as much, in the unit or in per cent |
| each claim and each short form (`scan_test.go`) | every character understood from the left: the sign, a number that rounds to the measured one, the unit in its own letters; a share where there is one that rounds under 100%, on its side of what the rule asks; what is too little told as the larger of the two that the rule asks, and less than it as it is said too |
| the levels (`levels_test.go`) | each to stand for the runs of the thing that it names; with each number of decimals from none to four, or to one more than the runs have: who rounds the two levels and subtracts them finds what is said, on its side of the rule; no two values that stand side by side, whether anything is claimed or not, to give a difference a tenth or more away from the measured one (ADR 0153), unless no decimals that the levels take by themselves do better; nothing measured is written as none; the two groups of an outcome stay apart |
| the two sentences of a page (`page_test.go`) | every character understood from the left, in the form that the data asks for; each level to be that of the thing it names; all its numbers, the runs of pairs and of an outcome too, with as many decimals, those typed where they are, which write nothing measured as none, set no two values side by side that give another difference and, where no difference of any thing is told, are no fewer than the least level needs and one more than those of the runs at most; the difference of the claim, or the miss, to be what who subtracts the two values of the sentence finds; the miss to be less than what the rule asks, worked out from the first value as it is written; "before rounding" where the two values give less than the percent of the rule, and only there, and two values that give the least of it always; a span of two values that are not written alike; each count of runs, each condition, reason and basis to be those of the result; a phrase that speaks of time or of speed beside a unit of it; the refusal of a kind with no sentence, and of no phrase; a first word that is a unit in its own letters |
| the title (`title_test.go`) | the one for how the result ends, as it was typed; its word to be true of values that rise or fall, by a list that the test has of the words for a time, for a rate and for what is better; the refusal of a title that is not there, and of one that names a thing the difference is not of, or compares with one before its two words, which the test finds by reading the names from the left, the longest first, each under its own name, and no other refusal; the refusal to send to the thing that leads |
| the foot of a page, and an image with its foot (`canvas_test.go`) | the zero in the unit, which way is better, the runs of each level, or none where the sentence says them, their order, and from which thing a step starts; of pairs, the least and the largest difference; each row to hold the name of its thing and its level; all the numbers of a piece to have as many decimals, held as those of a sentence are, and as many as the sentence of the same result; the claim to be of the measure, of the thing that leads where there are three, and to be what who subtracts the values of the rows finds, or to say which things have no result or one run; no name but those of the rows; a page to be its claim with its two sentences; the refusal of a kind that has none |
| a slide, a sheet and a cover (`slide_test.go`) | every form of each, and none twice; the word that the data chose to be true of values that rise or fall, by the list of the title, and with its way in the reason; a figure to be what who subtracts the two values of that form finds; the unit once, in the phrase or beside a value, and one that starts with per in the label of a cover where neither says it; what a run is made of, on a slide and on a sheet, where the study says it; the reason to be the one of the verdict, and what the rule asks worked out from the first value as it is written; "with both" of two values written alike, and only then; "before rounding" as in the sentence; each condition, `when` first, long on a slide and short on a cover; a cover to have four rows at most, and to say the median, the runs or a condition; the zero to give way to a level that is written as none; each refusal of a canvas |
| each list of numbers of runs, in any piece | one check, `ofNamed()` of `page_test.go`: the numbers in the order in which that piece names its things, or each with its name. A piece says in which order it names them, and nobody else reads such a list |
| the decimals that nobody asked for | to say what one of those numbers says, to be one more than those of the runs at most, and to give each share whole where that many can, by the rule of "A share has one decimal more" in `.ai-docs/code/internal/result/verdict.md`, which the test works out by itself |
| each refusal | to be right: no two groups, another series that changes as much, or decimals that do not say what is read with others: those typed, or each from the fewest that the least level needs, and in pairs the least difference, to one more than the runs have; to ask for the fewest that do, of all those that the judge takes: first those that give in the unit and in points the difference that was measured; and to have a way out: the test writes the digits that it asks for, or leaves them out and takes a smaller unit, a thousand times and then a million, and wants a verdict |

- **It fails when no random result reaches** a kind, one of the five verdicts or of the three
  refusals of `Judge()`, a share that needs its decimal, one of the forms of a sentence, one of its
  two refusals, a title that holds, one of the three refusals of a title, a foot, an image, the
  refusal of either, a slide, a sheet, a cover, one of the refusals of a canvas, or one of the parts that
  `parts()` and `told()` count, as a condition, a basis,
  "before rounding" or "not clear", and a drawing of two things and one of three whose runs differ. So
  a part that leaves the generator is seen, and not only the check that it fed. It fails too when it
  tried fewer results than were added, unless the run asked for some alone, by a name after a "/" or
  with `-fuzz`: a count that is lost does not turn the question off.
- **Every text has one full stop at the end of a sentence,** whatever ends it: two in a row are a
  fault of any text, and so is none. The full stops of a name are its own, as those of `../src` and
  of "make all...".
- **A check that stops looking is seen too, and so is a piece that nobody reads any more:**
  `false_test.go` gives `textsOf()`, by which the general test reads all, a slip that makes one part
  of a right text false, in a verdict, a sentence, a title, a foot, or the claim, a row or the foot of
  an image, a slide or a cover, and wants what is said of it. A right program alone never shows that.
  A check that reads a text gets its row there, and a new piece its name. What no slip of a text shows
  has a test of its own there: a claim that ends elsewhere, a cover with a row too many, a title that
  denies its two words, and a pair of words the wrong way round, which the contract refuses before.
- **To add a sort of text,** write what a person reads in it: a rule copied from the code is wrong
  with it.
