<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The words that internal/result writes

A part of `.ai-docs/code/internal/result.md`: the sentence, the title and the foot of a page, an image,
a slide, a sheet and a cover. It is `page.go`, `title.go`, `foot.go`, `canvas.go` and `spoken.go`.

## How the sentence is written

- **What leads decides its form.** Two groups of an outcome, and pairs, each have their own. Of
  things: a difference that is judged, on `Lead`; else, where a thing has no runs, what is there and
  why the rest is not; else one run, for which nothing is claimed; else one thing alone.
- **After a claim it goes on, and by itself it starts:** "in the speed to read a file: …" follows
  "+896 MiB/s", so only the forms with no claim have a capital. Where the unit was too long for the
  claim the sentence opens with it, "fragments in the load: …" (`left`).
- **The later thing comes first,** since the difference is of it, but for three things that nothing
  tells apart, which stand in the order of the data. Of three, a judged sentence says the two of
  `Lead` alone: what the third did is for the table or the chart beside it.
- **The unit stands beside the first value, and "%" beside each,** since "91" alone reads as no
  share. The difference of two shares is in points, that of a pair too, and one of them is a point
  (`apart()`). A thing that a person types is in backquotes.
- **A miss says what the rule asks in the words that it is told in:** "7%, and the rule asks 10%";
  in points or in the unit, "10% of 91%" and "150% of 10 ms", since a percent alone cannot be
  compared with them. Two levels that are equal are said to be so: from none to none, "0 ms, and the
  rule asks 10%" would ask a tenth of nothing.
- **`SentenceAlone()` adds the rule that was met,** each part that the study asks for. The percent
  says of what where the first level is none, or is a share itself, and "before rounding" where the
  two levels give less than it as they are written, and only there: 66.7 and 73.3, or 20.1 and
  18.1%, 2.0 points where a tenth is 2.01. Of a `least` it is never said: levels that give less than
  that are refused.
- **No page without a foot goes out without saying what its numbers are** (`made()`). Where nothing is
  judged `SentenceAlone()` says it too: "38 s with NixOS default. Median of 3 runs. No result with
  monados: …", "25 s with monados, 38 with NixOS default. Medians of one run and of 3. Only one run of
  monados, so nothing is claimed.", and "One run of each, so nothing is claimed." before a `basis`,
  which over a foot stands alone (asked by the session `manager-sessioni-claude`, delegated by the user,
  2026-12-26).
- **"One run of each" only where each has one:** else it names those that have one, "Only one run of
  one" and "Only one run each of one and two". A result with a `basis` says that in place of "One
  run of each", as the signed ones do, and never of the other.
- **A trend and the answers are refused by name,** `ErrSentence`: a yes or a no is a row of a table,
  and the words of a trend come with its drawing. With no `phrase`, `ErrPhrase`. What is not judged
  is never said to hold: `reason()` says "Nothing is claimed." of it, though no result gets there
  today.
- **A sentence has one full stop** (`closed()`): a name may end with its own, as "Acme Inc.", and so
  may a unit, "in.", and a noun, "reqs.", and what follows starts after that one. A name in
  backquotes gets another, since the backquote stands between. A condition, a reason and a basis
  cannot end with one: the contract refuses it.
- **A span of one value is that value:** "each 5 ms", and not "from 5 to 5 ms", of a group of an
  outcome and of pairs, by the values as they are written.
- **A first word that has a capital, or that is a unit, keeps its letters** (`opens()`): "mW drawn at
  rest" is not "MW", nor "ms spent waiting" "Ms": a unit never changes its letters (decided by the
  session `manager-sessioni-claude`, delegated by the user, 2026-12-25). A unit is the one of the
  result, whatever it is, "packets" too, or the sign of any time, since a phrase in hours may start
  with "min". A letter or a figure after it makes it another word: "standing still" of a result in
  s takes its capital. The two signs of micro are one here too: "μm" typed with the other one would
  open as "Μm", which reads as a million metres. The first word ends at any space, so "in" and
  "NixOS" with one that does not break start as "In NixOS". The conditions that open a sentence,
  under an image, follow the same rule.
- **The numbers of runs follow the names:** "6.0 ms with two, 1.5 with one. Medians of 3 runs and of
  2" says that `two` has three. The signed reading gave them the other way round. **Two lists in two
  orders are never read side by side:** the numbers of runs are said where the names are, or each has
  its name. So of two things whose runs differ, and of which nothing is judged, the sentence says them
  and the foot does not; and of three, whose foot stands under a sentence that names two in the other
  order, the foot names each: "medians of 3 runs with the NixOS default, 2 with `fast` and 4 with slow"
  (the session `manager-sessioni-claude`, delegated by the user, asked for one check of every piece,
  2026-12-26).
- **What else was chosen where the signed words were false or missing:** "reaches", where they said
  "passes", which two equal runs do not do while they mix; the level that a percent is a part of;
  the two levels that are equal; who has one run, of three; a miss that is no longer rounded by
  itself, "+4.9 s" from 0.30 to 5.23, which is 4.93.

## How the title, the foot and the image are written

- **Nobody types the title:** `Title()` puts together the sentence of a slide (`speak()`, `fill()`), from
  the word of the difference to the two short names, and each condition in short, that of a `when` first
  (`limits()`); "Not clear if" and the verb stand before it where nothing holds. Its first letter is a
  capital, by the rule of any text (`opens()`). So a title says nothing that the slides and the covers do
  not (ADR 0156).
- **Where no slide can be written the title is the measure,** with its conditions but not the `when`,
  which only a sentence has. `Title()` does not say why: `Pieces(Slide)` does, as "no words for a canvas:
  add it". Nothing is refused, since a label claims nothing. The measure of a yes or a no may be a
  statement that an answer denies, so that title ends with "?".
- **The foot says what the drawing cannot:** where the zero is, which way is better, how many runs
  each level is made of, "lowest first" where the runs of a thing are not all one, and always of an
  outcome, whose two groups go up, and of three things that each step is from the first, where one is
  drawn: of what holds, and of what is too little, whose short step is drawn too, unless nothing
  changed.
- **How many runs stands in the foot where all have as many,** those that have a result: "2 runs",
  "3 runs each". Where they differ, the sentence of two things says it, judged or not, and the foot is
  silent; of three the foot says it of each by its name, since the sentence speaks of two alone, or of
  nobody (`countNamed()`). An image has no sentence, and its foot gives them in the order of its rows,
  "medians of 3 runs and of one" (`countAlone()`).
- **The foot of pairs is about the differences,** which have no zero of the measure: "two less one:
  −1 to +3 ms, 5 pairs". Of shares they are points, a span always more than one, "−3 to +1 points".
  Those that are written alike are one value with no order, "each +2 ms", and one pair is "+2 ms, one
  pair".
- **An image is read alone, so it says all:** the claim starts with the measure, says "not clear"
  before a difference that is too little, and of three things says with which; the foot says the
  median or the mean, the number of runs of each where they differ, and the conditions. A row is
  the name, a colon and the value, with its "%" if it is a share, or "missing" (`Label`).
- **An image names a thing as its row does,** in the claim and in the step too (`typed()`): the words
  that a sentence says of it, "the default", stand nowhere on the image, and who looks for them finds
  no row. A name that a person types is in backquotes there too.
- **Where nothing is compared an image says of which thing** (`notCompared()`): "no result with two",
  whatever the others have, else "only one run of two", or "only one run each of one and two" where a
  third has more; and "no result" or "one run each" where it is so of all (these two points were
  decided by the session `manager-sessioni-claude`, delegated by the user, 2026-12-26).
- **Only things have an image,** and two at least: outcomes and pairs have a page, a yes or a no is a
  row of a table, and a trend waits for its drawing. Each is refused by name.
- **A page is its claim and its sentence,** twice: the one that a foot follows, and the one that
  stands alone. With no claim, the claim is empty.
- **An image does not say the `basis`,** nor why a result is missing: the page beside it does. The
  signed one did not either.

## How a slide, a sheet and a cover are written

- **They have two things, both with runs enough, and the words of the study** (`checkCanvas()`). Else
  each is refused by name, and the refusal sends to a page, which takes all of them.
- **The data chooses the words:** by the sign, one of the two of `words` with its way; and beside a
  number in the unit, more, less or fewer, since "896 MiB/s faster" goes with a rate and "8.6 s slower"
  with no noun. What is counted is fewer where the study says so. A difference told as a share, or none
  at all, takes the words of the study.
- **A slide goes on from its claim to one sentence:** "34% less | time to set a clock with monados than
  with NixOS default: 25 s, not 38. No run of NixOS default is as short." The claim has the word of the
  data, or leaves it to the sentence, or leaves the unit too: three forms, for the room there is.
- **The reason is one,** the strongest of the rule: that no run is as short, where the rule asks for runs
  apart; else what the rule asks, "The rule asks 10%", with the level that it is a part of where the
  levels are shares or the first is none, "10% of 47.5%"; of a miss, how far apart they are not, that the
  runs mix, or that the two are equal. Two levels that are written alike are "1 ms with both".
- **"Before rounding" is there too,** where the two levels, as they are written, give less than the
  percent of the rule: who subtracts them would call the slide false.
- **Beside the drawing a slide says what a line and a value are,** and the conditions, `when` first. A
  run that is not one alone is said too, in the sentence of the page (`based()`): "Each run is the median
  of 3 moves." A cover leaves it to the page that it leads to (decided by the session
  `manager-sessioni-claude`, delegated by the user, 2026-12-26). Where the runs differ in number each has
  its name, "the median of its runs, 3 with two and 2 with one". A sheet has the same words, under the
  headings "How it was measured" and "The conditions".
- **A cover says less, and has at most four rows:** the claim, the phrase, each thing with its value, and
  how it was measured, "Median of 3 runs, desktop, VM". What gives way is first what the levels are, then
  how many runs there are, which go over the zero, and then to the page it leads to; the conditions never
  do. A cover that would say none of the three is refused, `ErrCover`, and so is one that would say its
  unit "per second" alone.
- **A cover has a unit that starts with per before how it was measured,** since only `whole` must say it,
  and never where the phrase or a value beside it has said it (`leavesRate()`): "50% more reads, per
  second:" goes on with "Median of 2 runs". The name of a thing that holds the unit, "9 reads per
  second", says it of no value.
- **The address of the data is no word of a cover:** `Pieces()` gives none, and `Check()` refuses one
  among them. A cover that leaves the method out leaves its address
  (`.ai-docs/topics/design/composition.md`): who draws the piece puts it there, as the signed ones have
  it.
- **The forms of a cover grow with the square of the conditions,** since each row is cut after each item:
  the words of one result with 1,000 take 0.6 s of a processor, with 3,000 3.8 s (2026-12-26). The
  contract has no maximum, which would close it for a result that nobody writes: none has more than a
  few.
- **Its forms are all given, the fullest first:** a phrase with the unit in it or after it, the two values
  on one row or on two, the measure on one row or cut in two after an item, the most even cut first.
- **The zero is "0" with the unit, and gives way to a level that is written as none,** which stands there
  itself: the unit alone is left, or nothing. A slide says there which way is better, or beside the lines
  where the zero has no room; a cover says the order of its runs, "0, lowest first".
- **A share has its "%" on both values, and two shares are points apart.** A name is its short one, or as
  a row has it, in backquotes where a person types it. After a name a cover has a colon.
- **A piece is one of its forms to the letter, or is refused** (`Check()`): it is compared whole, and the
  refusal says which words are gone from the form that is closest, and which are added to it: the closest
  is the one with the fewest of both. The signed reading looked for each part in the text instead, and
  took a piece with a word more.
