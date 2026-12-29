<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The critique of the published results, 2026-12-26

Word for word, but for the paths of the machine and for the level of the headings.

## Brief

You are the independent critic of one change, at the normal level. Try to prove it wrong, with evidence that anyone can rerun. Change nothing in the repository.

**The work.** The worktree you are in, folder `armorer/`: what is not committed on the branch `feat/read-the-published-results`, over the commit 3667197d (`git status`, `git diff HEAD -- .`, and each new file). It is increment 10 of `.ai-docs/reports/designs/2026-12-24-result-contract-2.md` ("Plan"; the draft is `source/10-published.diff` of its folder), with one request more of the user, translated: "Remember the memory of the kernel: 27.33 and 27.59 that come out as 27 and 28. A difference that vanishes by rounding, or that looks like a larger one, is a false sentence: decide how many decimals with a rule that holds for every unit, and not with a case apart for the kernel."

It has two parts:

1. The rule of the decimals: `internal/result/digits.go` (`beside()`, `warps()`, `takes()`, and who calls them), its listed rows in `internal/result/testdata/`, the general test in `results/{levels,page,slide,false}_test.go`, and `.ai-docs/decisions/0153-*.md`.
2. The register that makes results of the contract out of those of monados: `results/monados.json`, `results/monados.schema.json`, `results/monados_test.go`, `results/testdata/monados/`.

And their docs: `README.md`, `CHANGELOG.md`, `results/result.schema.json`, `.ai-docs/code/results.md`, `.ai-docs/code/internal/result.md`, `.ai-docs/code/internal/result/verdict.md`, `.ai-docs/code/results/random.md`, `CLAUDE.md` and `AGENTS.md`.

**The bar.** `.ai-docs/principles.md`; `.claude/skills/revisiona/checklist.md`; the ADRs in force of the area `design` in `.ai-docs/decisions/`, 0103, 0110 to 0119, 0152 and 0153 above all. The sentences are read by people who meet one alone: a true one that leads a person to a false difference is a fault.

**What to try, at least:**

- Results of any unit, kind and statistic, with typed `digits` and without, where two values that stand side by side still give another difference, a noise of decimals that no one needs, a refusal of what is fine, or a refusal that asks for digits which are refused in turn. Write your own arithmetic, apart from both the reader and its test.
- Whether the numbers that ADR 0153 and the docs cite are those of the data, and whether the reasons against the other options hold.
- Whether each condition, rule and name of the register is what the documents of monados say (`../monados/docs/benchmarks/*.md`, `../monados/benchmarks/results/*.jsonl`; the newest entries are on `origin/main`, read with `git show origin/main:<path>`), and whether any sentence that comes out of the register is false or misleads: read them, whole, on every medium.
- What a test says it holds and does not.
- What a doc says that the code does not do.

**What is known already, and is no finding:** nothing calls the reader yet; the copies of the entries have a date and are taken again by hand; rows 52 to 56 of the table of signed words wait for the user; the title of a result put together by the data is a later piece; "at once" is a later piece.

**Rules of this machine.** Work in a copy of your own, made with `mktemp -d` inside `<scratch>`, and remove it at the end. Go is `mise exec -- go`, and it needs no network. Every run of tests, or of a program that may not end: `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 nice timeout 120 <command>`, one at a time, since two others run beside you. No long run: a minute or two each. Never open `../assets/`, nor write anywhere in the worktree, nor touch other worktrees.

**What to give back:** the findings, the most severe first, 12 at most. Each with: a name; the severity (blocker, important, minor); the place (`file:line`); what is wrong; the evidence, with the command or the input and what came out; and the smallest fix. Then, in five lines at most, what you tried and found right. If something is not proven, say so. No praise.

## Reply

- **Given:** the uncommitted diff over 3667197d in `<repo>/armorer`, plus the brief. The brief gave no verdict of the author. The author's report `.ai-docs/reports/reviews/2026-12-26-implementation-result-published.md` appeared in the worktree while I worked, and `internal/result/testdata/verdicts.jsonl:293` changed under me. I judged the state of about 17:58.
- **Tools:** Read, Bash, WebSearch (not used), SubagentHandback. All trials ran in a scratch copy, now removed. Paths below are relative to `armorer/`.

#### Findings

**1. A page says that three different runs are "each 140 ms"**
- Severity: **important**
- Place: `internal/result/digits.go:127` (`beside()`); `internal/result/page.go` (`sayOutcomes`, `sayPairs`, `span`); the same gap in `results/levels_test.go:397`
- What is wrong:
  - For outcomes, `beside()` looks only at the two runs that face each other. For pairs it looks at nothing, since there is one level.
  - The sentence also prints the two ends of each group, and the least and largest difference of the pairs. Two printed ends that differ then collapse to "each N".
  - This is the fault the user named, a difference that vanishes by rounding, and here the word "each" states it.
  - ADR 0153 limits itself to the facing runs and gives no reason, while its driver 2 says "every pair".
- Evidence, reproduced with `digits` left out:
  - Outcomes `139.6,140,140.4,254.6,255,255.4` give "3 of 6 runs, each 140 ms, and 3 of 6 runs, each 255 ms".
  - Outcomes `27.6,28.0,28.4,90,91,92` give "each 28 ms". That spread is 2.9%; the kernel case was 0.95%.
  - Pairs `10,10,10` and `22.5,23.0,23.4` give "+13 ms, the median of 3 pairs, each +13". The differences are 12.5, 13.0 and 13.4.
  - The general test cannot see this, because its `beside()` makes the same choice as the reader's. So the ADR's mitigation for "the reader and its test share a mistake" does not hold here.
- Smallest fix: add the two ends of each printed span to `beside()`, in the reader and in the test, with one listed row for each kind.

**2. "99 reads of 100 end within: 102 µs … 289" leaves out that the data shrinks to a third**
- Severity: **important**
- Place: `results/monados.json:197-199`; locked as right in `results/testdata/monados/says.json:23`
- What is wrong:
  - The page never prints the measure, and the phrase drops "Data that shrinks to a third".
  - The same table has the other case, data that does not shrink: 264.2 against 297 µs. A person who meets the page alone takes a 65% lower wait as true of any data.
  - `TestPublishedResultsAreToldApart` compares measure plus conditions, so it cannot see what a page omits.
- Evidence: the whole page reads "99 reads of 100 end within: 102 µs with monados, 289 with the NixOS default, with a swap disk, in a virtual machine. One run of each, so nothing is claimed." The other values are in `results/testdata/monados/memory.jsonl`.
- Smallest fix: put it in the phrase, such as "for data that shrinks to a third, 99 reads of 100 end within". Also check that no page text fits two measures of one table.

**3. The one disk is said to have been measured on a server it was not in**
- Severity: **important**
- Place: `results/monados.json`, `conditions.disks-server`, the four tables with three systems
- What is wrong: the study says "One NVMe" and "One HDD" are disko "on that disk alone" (`../monados/docs/benchmarks/disks-server.md`, `../monados/modules/disks/benchmark/server.py:37-38`). The condition of the table is put on every system in it.
- Evidence, from pages that come out:
  - "7,963 µs with one HDD, 65 with plain NixOS, **on a server with a simulated NVMe and a hard disk**"
  - "160 MiB/s with one HDD, 74 with plain NixOS, **for the large data of a server with three simulated hard disks**"
- Smallest fix: leave the one disk out of these results and compare monados with Plain NixOS, or word the condition so that it is true of that system. Leaving it out also fixes finding 4.

**4. On the server tables the claim is mostly about the bare disk, and the doc gives a false reason**
- Severity: **important**
- Place: order of `things` in `results/monados.json`; `.ai-docs/code/results.md:200-202`; `internal/result/judge.go`, `setLead`
- What is wrong:
  - The doc says the one disk leads "where it is what is better". `setLead` takes the first verdict that holds, and the one disk stands before monados.
  - So it leads when it is worse too, and it hides the results of monados.
- Evidence, from every piece of the register:
  - 25 of the 38 images of these four tables have the one disk in the claim. In 10 of those, the difference of monados holds as well.
  - 11 of the 14 pages do not name monados at all.
  - One HDD leads while far worse: "4 KiB read, median wait: +7,898 µs with One HDD" (less is better), and "Large file, read: −75% with One HDD" (more is better).
  - "Large file, written: +18% with One HDD" stands over a monados value of 65.86 against 135.80, a loss of about half that the claim does not mention.
- Smallest fix: as in finding 3. If the third system stays, monados must lead, and the sentence in the doc must go.

**5. The tests stay green on false conditions and false words**
- Severity: **important**
- Place: `results/monados_test.go` (`TestPublishedResultsSayWhatIsListed`); `results/testdata/monados/says.json`, 29 of 448 pieces
- What is wrong: nothing holds the words of a table or a measure that has no listed piece. The report gives these tests as the proof of the register.
- Evidence: I changed `monados.json` one edit at a time and ran `go test ./results -run 'Published|Register'`. All seven stayed green:
  - the conditions of Desktop and Laptop swapped;
  - "three simulated hard disks" to "two";
  - Boot "in a virtual machine" to "on a real laptop";
  - "CPU to write 1 GiB" to "processor time to read 1 GiB";
  - "Game, first read" to "on a second read";
  - "without a swap disk" to "with a swap disk of 8 GiB";
  - "after 20 s idle" to "after 2 s idle".
- Smallest fix: list at least one piece for each table and for each entry of `words` and `phrases`, with a test that wants them all covered. Otherwise say in `.ai-docs/code/results/unheld.md` that these words are held by no test.

**6. The docs promise "never none where there is one", and the reader writes one**
- Severity: **important**, since it is the contract's text
- Place:
  - "never none": ADR 0153 "Decision", `.ai-docs/topics/design/data/contract.md:51-52`, `.ai-docs/code/internal/result/verdict.md:92`
  - the refusal of `digits`: `README.md:566-568`, `CHANGELOG.md:110-112`, `results/result.schema.json:386`
- What is wrong: `contract.md`, README, CHANGELOG and the schema state no exception. The ADR and `verdict.md` give the exception a few lines after the absolute rule.
- Evidence, by the mean, runs `10,10,11` and `10` seven times with `11` three times:
  - `digits` left out gives "10.3 ms with two, 10.3 with one".
  - Typed `digits: 1` is accepted with the same text, though README says it is refused.
  - `digits: 2` gives 10.30 and 10.33, so a value the contract allows does tell them apart.
  - In my 60,000 random results, 1,175 stayed a tenth or more away. For 1,137 of them some value from 0 to 4 would have done. The ones I read were all means.
- Smallest fix: let the levels go past `runs + 1`, up to 4, when only that tells two apart. Or write the exception in the four texts.

**7. The runner-up is judged by a false cell and is missing from "Rejected"**
- Severity: **important** for the decision record; the choice itself stands
- Place: ADR 0153, "Options" row 3 and "Rejected"
- What is wrong:
  - "The same, unless it is under a tenth away" changes 160 results where the chosen rule changes 220. It is therefore the strongest rival on driver 3.
  - The table calls it true "but for a rounding that nobody sees". "Rejected" has no row for it, so no criterion it loses on.
- Evidence: I applied that rule to the old rows with the author's own `rules.py`. 86 pairs stay a tenth or more away. The worst are 100% off: 232.9 and 232.4 as 233 and 232, and 28.67 and 28.62 as 28.7 and 28.6.
- Smallest fix: correct the cell to "no: a half reads as one", and add the row to "Rejected", losing on driver 1.

**8. "The most decimals are four" is false**
- Severity: minor
- Place: ADR 0153, "Risks", second row
- Evidence: runs `27.12345` and `27.12349` are written "27.12349 ms with two, 27.12345 with one", five decimals. The bound in `setDigits` is one past those of the runs, not `mostDigits`. A difference with no weight is also spelled out: `100.4` and `100.4001` give "100.4001 … 100.4000", and `1000000` and `1000000.1` give "1,000,000.1 … 1,000,000.0".
- Smallest fix: cap it at 4 and say what happens past that, or correct the row.

**9. "One run each" is said of values that the study made of many**
- Severity: minor
- Place: `results/monados.json`, `phrases`: only "Silence while moving…" has a `basis`
- What is wrong: `../monados/docs/benchmarks/network.md` says 100 packets, 40 during an upload and 20 connections. Four more measures of the table Speed are therefore a median or a percentile kept as one number. The register does not record it.
- Evidence: the image reads "Wait of a packet during an upload on the slow line, median: one run each". The image of the silence says the same, though its `basis` is known, because no image prints it.
- Smallest fix: record the basis of those four, and either say it on an image or list it as an open point.

**10. A caveat of the study is lost on the synced writes**
- Severity: minor
- Place: `results/monados.json`, `words["4 KiB writes, each synced"]` and the conditions of `disks-server`
- What is wrong: the study warns that emptying a disk's cache costs nothing there, so a layout that does it more often "looks better than it is, most of all in the synced writes". No piece carries it.
- Evidence: the image of "One NVMe and its partner, an HDD" shows 41.0 for monados against 25.0 for Plain NixOS, with only "in a virtual machine". The slide, sheet and cover of "One NVMe" carry nothing either.
- Smallest fix: a condition for that measure, or an open point in `.ai-docs/code/results.md`.

**11. "RAM of the kernel tables" loses "with the memory still free"**
- Severity: minor
- Place: `results/monados.json`, `conditions.memory`
- Evidence: `../monados/docs/benchmarks/memory.md:17,24` and `../monados/modules/memory/benchmark/measures.py:177` give the measure with that limit. The entry's name lacks it, and the register, whose job is what an entry does not say, does not add it.
- Smallest fix: add it for that measure. Conditions are per table today, so this needs a place per measure.

#### Tried and found right

- **Rule for `things`:** 60,000 random results (four units, median and mean, two or three things) with my own arithmetic. No warped pair where decimals up to one past the runs would do, and no refusal asking for digits refused in turn. Five typed cases got no number, all from one result.
- **Numbers of ADR 0153:** `rules.py` gives 341 and 116, 36 of 98, 188 of 942, 117 of 432, and 265, 160, 220 (46 by two), 166 and 137. The diff changes 220 published rows and 15 drawn ones.
- **Copies:** the six entries equal the last lines on `origin/main`, byte for byte.
- **Tests:** `./internal/result` passes on the current files. `./results` passed on my copy, whose files matched the worktree.
- **Not proven:** that the 29 pieces were "each read by a person" (`.ai-docs/code/results.md:45`). A trend gives no piece yet, so I could not read its rule in a text.
