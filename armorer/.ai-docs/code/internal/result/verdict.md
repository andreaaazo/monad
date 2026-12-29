<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# How internal/result judges a difference

A part of `.ai-docs/code/internal/result.md`: the verdict of each difference, its claim, and the
decimals of the two levels. It is `judge.go`, `ends.go`, `digits.go` and `claim.go`.

## How a difference is judged

- **Only things and the claims of a trend are compared:** each thing after the first with the
  first, and the last values of each series claimed with its first ones. A pair has one group, its
  differences, the second thing less the first; an outcome has two, cut at the widest empty
  stretch; answers have no runs. The three have no verdict, and their `Lead` is -1; nor has a trend
  with no claims, whose `rule` may be left out.
- **An end of a series is as many of its values as `ends` says** (ADR 0112): one that is missing is
  passed over, and those between the ends are left out. The groups go two by two, the start and
  the end of each claim.
- **What `most` says is true or refused:** no other series, claimed or not, changes as much as the
  first, in the unit or in percent, whether its change holds or not. From a level that is none
  there is no percent, and the unit alone is asked.
- **The title of a trend speaks of `Verdicts[0]`, the node stands on `Lead`:** where the first claim
  does not hold and the next one does, they are two. The signed reading takes the title of the
  next, and so says of September what March did.
- **The rule is asked in one order:** a thing with no runs, one with a single run, runs that mix
  where the rule asks them apart, a difference under the least that the rule asks, then `holds`.
  Of a percent and a `least`, the larger is asked. A difference of nothing never holds.
- **`Lead` is the first verdict of the strongest kind there is:** holds, mixed, too little, one
  run, missing.
- **Fractions, never floats:** exactly 10% holds at every scale. The signed reading cut two groups
  of 12,000 random results by an error of its floats.
- **The claim is a share while it rounds under 100, from there the unit,** and of a measure in % it
  is points, or one point (ADR 0111). A unit of more than six letters leaves the claim, and stays in
  the table.
- **What is written stands on the side of the rule where it was measured,** for each limit that the
  rule asks, a percent or a `least`, in per cent, in points and in the unit: a miss never rounds to
  what is asked, "+9.9%", and what holds never falls under it. From 95.4 to 85.6% the levels are not
  95 and 86, nine points apart where a tenth is nine and a half. Where the rule asks both a percent
  and a `least`, it is the one that asks more, which the sentence says, that the two levels must
  miss as they are written: 10% and 9% are a point apart, and a tenth of 10% is a point, so 10.4%
  and 9.4%. A miss told in the unit is what the two levels give as they are written, as a claim in
  the unit is, and the levels take the decimals that keep it under the rule: from 1.2 to 1.7 ms it
  is "0.5 ms", and from 10.004 to 24.96 "14.96 ms, and the rule asks 150% of 10.00 ms", where 15
  would be all that is asked of 10.00. What holds is held by the share of the two levels, in the
  decimals of the percent of the rule and one at least, in per cent as in points and in the unit:
  from 94.4 to 84.6% the levels are not 94 and 85, where who subtracts finds 9.6%, and the means
  20.83 and 23 are not 21 and 23, 9.5%. One share stays as it is said: that of two levels which no
  decimals from none to four write as far apart as the rule asks, since it has no other way to be
  written (`neverReaches()`). 66.67 and 73.33 are a tenth apart, and as 66.7 and 73.3 a hair less:
  "+10%", and the sentence that says the rule says "before rounding". The rule is of the true
  values, and who subtracts the two written ones and rounds to the decimals of the rule finds it: of
  10, 9.96% as 10.0; of 12.5, 12.46% as 12.5 (decided for the user by the session it delegated,
  `.ai-docs/topics/design/data.md`). Of 0.25, 0.243% is 0.24, and is refused: from 659 to 660.648%
  the levels are not 659.0 and 660.6. At four decimals, the most there are, a whole percent has
  none. The decimals are never those of the share that was measured, which takes one more where the
  levels give it alone: good `digits` were refused for it at the very limit.
- **A share has one decimal more where the levels give that alone,** as near a half, with any of the
  decimals that they can take: 10, 11, 11 against 12, 12, 12, by the mean, is "+12.5%", from 10.67
  to 12.00, with the `digits` 2 that the refusal asks for. Who subtracts finds 12, and 13 is what it
  rounds to. The levels first take more decimals, if one of them gives it whole, whatever they show
  of a level, then fewer, as long as each level shows two figures or is exact: 395.10 and 345.72 are
  "−12%", where three decimals say "−12.5%". The figures are significant ones, which the zeros at
  the start are not: 0.92 shows two, and 0.9 for 0.923 one. So 7.637, 4.773 and 1.923 are 7.6, 4.8
  and 1.9, "−37%", and with 0.923 in place of the last they keep three decimals and "−37.5%". On the
  way up one figure is enough: 39.5, 26.67 and 0.667 are 39.5, 26.7 and 0.7, "−32%". Points say no
  share, so they look for no fewer. They take one more too where the share that holds reads as less
  than the rule asks, and one gives it: 104.6 and 115.1, not 105 and 115, which are 9.5% apart.
  Where a whole one is found it stays whole, "+13%" from 8 to 9 (decided for the user by the session
  it delegated, `.ai-docs/topics/design/data.md`).
- **The levels have the decimals of the least one:** none from ten, two under it, more under a tenth, so
  that two figures show, and never more than the runs have. Then one more where a level that no run holds
  would lose a figure, unless each share is whole without it and not with it, and the levels show their
  two figures: 21.25 and 16.25 are 21 and 16, "−24%". Then one more at a time, up to one past those of
  the runs, while they hide what was measured: a level that reads as none, a difference that who
  subtracts does not find, the two groups of an outcome that touch, a difference of a pair that reads as
  none, two values side by side that give another difference. Where none of those does, it takes the most
  of the fewer ones that do and give the difference that was measured, down to those of the least level:
  the means 10.25 and 12.25 say "+20%" as 10 and 12, and with one decimal, the most that they take by
  themselves, "+19%". Past that, or with the wrong `digits` in the data, the refusal says the fewest that
  would do, looked for from none, and why where they are none: "write 0: whole numbers do not hide it".
  That can be fewer than the levels take by themselves, as for 4.03 and 6.07, 4 and 6: a person chooses
  it. It passes over those that make a difference in the unit or in points another than the one that was
  measured, in as many decimals, unless no others do (`blurs()`): 1.45 and 1.6%, typed with one, are sent
  to two, and not to 1 and 2%, where a seventh of a point reads as one. In a trend the runs are those of
  every series, since they stand on one scale, and the levels those of the claims, unlike the signed
  reading, which with `most` counts those of the other series too; one that claims nothing has no level,
  and its values stand for them.
- **Two values side by side give the difference that was measured, to within a tenth of it,** whatever
  the unit and the verdict (`warps()`, ADR 0153): 27.33 and 27.59 of one run each are not 27 and 28, nor
  are 28.3 and 28.1 both 28. `beside()` says which values stand so, each two that one text writes: the
  levels of the things, the second and the third too; the two ends of a claimed series; the least and the
  largest run of each group of an outcome; of pairs the level, the least and the largest difference. A
  new text that writes another value adds it there. One exception: where no decimals up to one past those
  of the runs tell two of them apart, the levels stay with the most of those: 10.33 and 10.30, two means
  of whole runs, are both 10.3. `digits` that break the rule are refused where others do better
  (`takes()`), by the levels themselves or, where none of theirs does, by the fewest that can be asked.
  Four is the most that can be: of runs with five decimals or more it is taken where it writes two alike,
  though the levels by themselves would take five ("each +0.0100", of 0.01001 and 0.01002).
- **Points ask for a decimal more too where whole levels make them more or fewer than they are,** by the
  share between the two: from 49.4 to 50.5% it is "+1.1 points", not two, and `digits` 0 is refused. By
  themselves the levels never go back to such a one, in points as in the unit (`fewer()`): the means 1.45
  and 1.60% of whole runs hide a tenth with one decimal, and as 1 and 2% a seventh of a point reads as a
  doubling. They are refused, "write 2", as the same means in ms are (decided for the user by the session
  it delegated, `.ai-docs/topics/design/data.md`).
- **A refusal says what to write here too.** It shows the digits only where the data has them. Where
  none of those that can be asked would do, it asks for a smaller unit: 18 of 9,000 random times
  ended there, and each was judged, or told how many digits to write, a thousand times smaller. Of
  9,000 counts and 9,000 shares, which have no smaller unit, none did. An outcome that does not fall
  in two groups is sent to the kind `things`: its runs are measured, and nobody writes others. Of a
  false `most` it says to leave it out, since often no series changes most both in the unit and in
  percent, and then no order of the claims would pass.
