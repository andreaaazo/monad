<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The contract of a result, and its words

A part of `.ai-docs/topics/design/data.md`: what a result holds, what is said of it on each medium, and
the words that wait for the user. The code: `.ai-docs/code/results.md` and
`.ai-docs/code/internal/result.md`.

## The contract

- A result is data that follows `result.schema.json`, of one of five kinds: things,
  outcomes, pairs, trend, answers (the user signed it, ADR 0110). It names its statistic,
  its rule and its conditions; three things at most. It holds the parts of its sentences:
  the words of the measure and the short name of each thing (the user signed it, ADR
  0116).
- A condition is written in the words of the doc that says how the result was measured: the
  disks of Monad are simulated, so a page says "in a virtual machine" and a cover "VM"
  (ADR 0115). Its radios and its sound card are simulated in a virtual machine too, and
  say both. The signed drawings of the Wi-Fi and of the sound leave the machine out. The two
  tables of its memory add "with a swap disk" and "without a swap disk", "swap" and "no swap".
- The words of a direction come from closed lists, and no comparison is typed by hand: not in a phrase, a
  condition, a measure, a name, a unit or `each` (ADR 0118). "Worst case" passes in the name of a
  measure.
- Nobody types a title: the data puts it together (ADR 0156). Of two things with their `words` it is the
  sentence of a slide, from the word of the difference to the two names, then the short form of each
  condition: "Less wait for the passphrase at boot with monados than with NixOS, VM", or "Not clear if
  there is less …". Of any other result it is the measure with its conditions: one run, a result that is
  missing, three things, no `words`, an outcome, pairs, a trend. The conditions are never left out:
  without them two tables gave opposite titles, or the same one. A measure may be a statement, as "False
  clock on the network refused" of a system that takes it, so the title of a yes or a no is a question:
  its last character is "?".
- Each phrase of a canvas starts with the word that the data chooses, and takes no word that denies or
  multiplies it, nor an amount in words, from a closed list in English, as the phrase of a page (ADR
  0152). A person still reads each with both its words: "less time saved" passes. No list reads the
  conditions and the names, which stand in a title too: those of monados are read together, in
  `results/generated/texts.md`.
- No phrase names a thing: the reading says both names, and "36% less time with make" was printed of the
  slower one (ADR 0152). So a study of "A" and "B" gives them longer names, or writes no "a" there. No
  unit is a number of times: a slide would say "3 times more" of what doubled.
- A phrase says "time" or "wait" only where the unit is a time, and "speed" only where it is a rate.
- The levels of one comparison have the same decimals: one more than the runs, at most, when
  who subtracts them would not find the difference that is written, or would find it on the other
  side of what the rule asks. Where none of those does, they take the most of the fewer ones that
  do, down to those that the least level needs: "+20%" from 10 to 12, of the means 10.25 and 12.25
  (the session that the user delegated left the choice to the work, 2026-12-25). Past that, the
  result is refused by name.
- Two values side by side, as they are written, give the difference that was measured to within a tenth
  of it, and never none where there is one, in any unit and for any verdict (ADR 0153): 27.33 and 27.59
  MiB of one run each are never 27 and 28. Only where no decimals up to one past those of the runs
  tell two means apart do they stay alike.
- Where the levels give a share only with a decimal, whatever decimals they take, it has one: 10,
  11, 11 against 12, 12, 12, by the mean, is "+12.5%", from 10.67 to 12.00 with the `digits` 2 that
  the refusal asks for, since who subtracts finds 12 and it rounds to 13. The session that the user
  delegated added it on 2026-12-25 to what ADR 0111 decided.
- The image of a README names each thing with its value, says of which one the difference is when
  there are three, and says "not clear, +8%" of a difference that does not hold, as a row of the
  table does. It names a thing as its row does, in the claim too, and where nothing is compared it
  says of which thing: "no result with B", "only one run of B". Its foot says the median or the
  mean, and how many runs each thing has, where they differ too: "medians of 3 runs and of 4".
- The numbers of runs stand in the order in which the same piece names its things, or each has its name:
  "3 with two and 2 with one" on a slide, "medians of 3 runs with the NixOS default, 2 with `fast` and 4
  with slow" under a page of three. One check reads every such list, whatever the piece (the session
  `manager-sessioni-claude`, delegated by the user, 2026-12-26).
- A page that no foot follows says what its numbers are, also where nothing is compared: "Median of 3
  runs. No result with monados: …" (the same session, 2026-12-26).
- A slide and a sheet say all: why the difference holds or not, what a line and a value are, what a run
  is made of where it is not one alone, every condition. A cover has four rows, and says the median and
  the runs while there is room, the conditions always; it is refused where it would say none of them (the
  user decided that a piece without what was measured is refused, ADR 0114). Where its rows have no room
  for the number of runs, it says it over the words at its zero, "3 runs", so that no hand types it (the
  manager session, on the user's delegation, 2026-12-30). Where the drawing has no room either, the cover
  says it nowhere, and the check takes that too, since it cannot see the room: to refuse it would go
  against ADR 0110. A slide, a sheet and a cover
  have two things, with two runs each at least; three things, one run or a missing result have a page.
- Where a name and its value stand on one row, on an image and on a cover, a colon parts them:
  "Fedora 42: 38". The signed covers had none.
- Two shares are points apart, on a canvas as on a page: "20 points less", never "20% less"
  (ADR 0111).
- Two systems of Monad are judged by runs apart and 10% alone: the `least` of its history is
  between two dates (ADR 0119). So the signed state "clock", drawn "Not clear", is a loss
  that holds: 5.14 s against 0.31.
- One reading gives the verdict of each later thing against the first, or of the end of each series
  claimed against its start (`holds`, `too little`, `mixed`, `one run`, `missing`), the claim, every
  word, and what a piece must say. A piece without a name, a condition or what was measured is
  refused, and the reading writes the whole sentence of every canvas: nobody types one (the user
  decided, ADR 0114).
- The sentence of a page says why a difference holds or not in numbers that who reads it can check:
  "7%, and the rule asks 10%", "5 points, and the rule asks 10% of 91%", "the runs mix". Two runs that
  are equal mix, so where they stand apart "no run of one reaches a run of the other"; the signed
  sentences said "passes". A trend and the answers have no sentence yet.
- A cover says the order of its runs at its zero, "0, lowest first", where a run on the
  zero leaves the room (the user decided, ADR 0114).
- A level is the median or the mean. When no run holds it, it has a thin line of its own: on a
  page in the colour of the step, on a canvas in structure, as every level there.
- A difference is in per cent while it rounds under 100, from there in its unit, on every
  medium (the user decided, ADR 0111). A miss never rounds to what the rule asks, "+9.9%", and
  what holds never falls under it.
