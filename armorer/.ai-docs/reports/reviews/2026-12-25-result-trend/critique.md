<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of the trend of a result, 2026-12-25: the critics' briefs and replies

A part of `.ai-docs/reports/reviews/2026-12-25-result-trend.md`, word for word, with the home folder
written `~`. A and B read the piece as it was, `730c5b37`; C read the fixes of their findings,
`cd539d39`. Both commits were amended after them: the fixes are inside.

## Brief A

`````text
You are critic A of a code change of the project Armorer, the design system in the folder `armorer/` of the repository. Work from the git worktree `~/Dev/monad/.claude/worktrees/result-contract`, branch `feat/add-the-trend-of-a-result`. Doc paths below are relative to `armorer/`.

The question: "Find what is wrong. Each finding with evidence anyone can rerun."

THE WORK: one commit, `730c5b37`, "add the trend of a result", over `5806dd23`, to become one pull request. It adds the fifth and last kind of a result as data, `trend`: values in the order of time or of load, one to four series, each with a value for each mark or null, and `claims` that some series change from one end to the other; in the schema (`results/result.schema.json`) and in the reader (`internal/result/`). Read it with `git show 730c5b37 -- armorer/results armorer/internal armorer/README.md armorer/CHANGELOG.md armorer/.ai-docs/code armorer/.ai-docs/topics`. The four kinds before it are reviewed already: they are the base, not the work to judge.

WHAT WAS AGREED: increment 4 of the section "Plan" of `.ai-docs/reports/designs/2026-12-24-result-contract-2.md` (its Goals, Non-goals and Choices say why), of which this is the second half, 4b. The signed drawings and the signed reading of a trend are in `.ai-docs/reports/systems/2026-12-24-data-foundations-3/source/src/` (`result.mjs`, `figure.mjs`, `cases.json`). Does the change do what was agreed, no less and no more? The design and its choices are decided: attack them only with new evidence. So is this: a title that compares (`holds`) is refused where nothing is compared, with words that say what to write in its place. What each later piece must take is in `.ai-docs/code/results.md`, "The lines of each piece".

READ FIRST: `CLAUDE.md`, `.ai-docs/principles.md`, `.ai-docs/README.md`, `.ai-docs/critique.md`, `.claude/skills/revisiona/checklist.md`, "Design characteristics" of `README.md`.

YOUR BAR: `.ai-docs/principles.md`; the "Scale of gravity" of the checklist, whose words you use for each gravity; the ADRs in force of the paths touched (register `.ai-docs/decisions/README.md`; among them 0011, 0023, 0108, 0110, 0111, 0112, 0114, 0116, 0118, 0119); and these sections of the checklist, the first half by its table "The two halves": "Reversibility and blast radius", "Configuration and composition", "State and data", "Start and storage", "Deployment and update", "Design system". Another critic has the other half (services, security, dependencies, tests, what is seen): do not spend time there.

THE FIDELITY OF THE DOCS TOO: read the doc of each path first (`.ai-docs/code/results.md`, `.ai-docs/code/internal/result.md`, `.ai-docs/overview.md`, `.ai-docs/topics/design/data.md`, `README.md` "A result as data", `CHANGELOG.md`, the descriptions of the schema), write what each says the change does, then find where the schema or the reader does otherwise, and which doc of the project the change made false and left alone.

The schema is a published interface: read it as a person who must write a trend by hand from it and from `README.md` alone, and as a program that will depend on it for years. Write by hand at least three trends, from real data of `../monados/benchmarks/results/*.jsonl` (a history over dates, or a measure over a load) and of the signed cases: one that claims, one that claims nothing, one with gaps, in honest English that a careful author would choose, for units where less is better and where more is better. Where is something honest refused, or a false statement taken that the docs say is refused, or a false statement taken that no doc mentions at all? When a refusal tells you what to write, write that: is it taken? Is a sentence that the rules force on the author still true and readable? Can what the signed reading needs from a trend always be written in this contract, and does the contract take what the signed reading refuses? Do the conditions of the schema (`allOf`, `if`, `dependencies`) and the reader (`internal/result/contract.go`, `trend.go`) say the same?

The report `.ai-docs/reports/reviews/2026-12-25-implementation-result-trend.md`, with its folder, is the author's own account. Open it only after your own findings are written, to check whether what it claims is true; say in your reply that you did so and when.

RULES. Change nothing in the worktree: no write, no commit, no checkout, no stash there. For trials make your own copy, by `git archive 730c5b37 armorer | tar -x -C <dir>`, under `~/.claude/jobs/4c8f8c6a/tmp/p7/a` (it exists, empty). The machine is shared and has stopped twice for memory: one command at a time, nothing in parallel, and EVERY trial, loop or test starts with a cap, word for word: `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 nice -n 15 <command>`; exit 137 or 124 means the input broke it, not to try again. Only the quick unit tests of `./internal/result` and `./results`, from `armorer/` of the copy: `GOMAXPROCS=3 GOCACHE=~/.claude/jobs/4c8f8c6a/tmp/gocache <the cap> ~/.local/share/mise/installs/go/1.27.5/bin/go test -count=1 -p 2 -timeout 60s ./internal/result ./results`; never a long or a fuzz test. In a copy use `/usr/bin/python3 -B -I`, since the python of mise refuses to start there. No `WebFetch`, no agent of your own. Never read `../assets/`. Never open `apca-w3` or anything of `Myndex/SAPC-APCA`. A file key of Figma that you meet is never repeated in your reply.

REPLY with: the findings, the most serious first, each with its number, `file:line`, what breaks in practice and for whom, the command or the source that shows it, the fix you would make with the lines it costs (the piece has a limit of about 1,000 lines to read and stands at 559), its gravity by the "Scale of gravity", how sure you are (verified, reproduced, inferred), and what would refute it; then what is right as it is, in a few lines; then what you did not check. No finding for its own sake.
`````

## Reply A

`````text
- First line: I was given commit `730c5b37`, the design, the signed reading and my half of the bar. I was not given the author's verdict. I opened `.ai-docs/reports/reviews/2026-12-25-implementation-result-trend.md` only after my findings and trials were done (see "The author's report" below). I did not open its folder.
- Tools: Read, Bash, WebSearch, SubagentHandback. I used Bash and SubagentHandback. The worktree is untouched (`git status --short` is empty).
- Trials: all under `~/.claude/jobs/4c8f8c6a/tmp/p7/a`.
  - `gen.py` writes 20 trends to `try.json`. They use the history of `network.jsonl`, the signed ice, and two of my own (memory over hours, wait over load).
  - `armorer/results/try_test.go` gives each trend to the schema and to the reader.
  - `s/src/lead.mjs` and `s/src/ex.mjs` run the signed `result.mjs`, copied unchanged.

Nothing is blocking. By the Scale of gravity the verdict is **ready with fixes**: four important findings, three minor. Together the fixes cost about 25 lines, and the piece stands at 559 of 1,000.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The one example of a trend makes a false claim, and the signed reading refuses it.** `ice` says `most: true` with September first. Over its eight years September moves 6.81 to 6.47 (0.34) and March 15.89 to 15.42 (0.47). Neither holds: both are "mixed". | important | below | reproduced | `node ex.mjs` printing a title for `example ice` |
| 2 | **The published description of `title.holds` is false for a trend.** It gives a trend the naming rule of two things. | important | `results/result.schema.json:983` | verified | a sentence in that description that limits the rule to two things |
| 3 | **With two or three claimed series the contract cannot say which one the title is about, and a false title comes out.** No doc says so. | important | below | reproduced | a line in the schema or `README.md` naming the series a title speaks of |
| 4 | **"most" is taken in a title when `claims.most` is false or absent.** `README.md` forbids it, but does not list it among what nobody checks. | important | below | reproduced | a refusal by the reader, or that line in the README list |
| 5 | **Honest words for the place in time or load are refused, with a reason that is untrue.** | minor | below | reproduced | a taken title "After 24 hours, ... [more\|less] memory" in MiB |
| 6 | **A title may set the last values against any mark, one in the middle too, and be false.** | minor | below | reproduced | a line that says which marks a title may name |
| 7 | **Four sentences are out of line with a trend.** | minor | below | verified | the lines themselves |

**1. The example is false.** `results/testdata/examples.json:145-150`
- `node ex.mjs` on the unchanged file prints: `example ice ERR Extent of the Arctic sea ice: March changes as much as September, which is said to change most`.
- With `most` false, both series are `mixed` and the title is "No change of the Arctic sea ice is clear".
- `README.md:467-469` says to say "most" only where it is true. The project's own example breaks that. Whoever writes the verdict of a trend will find the base example refused, and so will every case in `refused.jsonl` and `taken.jsonl` built on it.
- The example also has `"better": "less"`, so the reading prints "less is better" of the Arctic sea ice. The signed `ice` has no `better`. `.ai-docs/code/results.md:127-129` lists what was made up for the example and leaves this out.
- Fix, tried: keep 1984 to 1987 and take 2022 to 2025 for the other four marks, from the signed data.
  - The signed reading then prints "Arctic sea ice shrank most in September", and both series hold (6.81 to 4.38, 15.89 to 14.43).
  - `go test ./internal/result ./results` stays green.
  - It changes 20 lines of data and adds none.
- For `better`, either remove it or name it in `results.md` as made up (1 line). The cases on `[worse|better]` need it.

**2. The description of `holds`.** `results/result.schema.json:983`
- It ends: "Before the two words it names only the thing that the difference is of, and after them only the first thing."
- In a trend the difference is between two ends of one series, so there is no "first thing". The signed title "Arctic sea ice [grew|shrank] most in September" names the series after the two words.
- This commit limited the same rule in `README.md` ("Where it compares two things") and left it alone in the schema, which `README.md` calls the place that "says what to write there".
- `unclear` (line 995) says only "When it does not hold". In a trend with no claims it is the title that is always shown.
- `.ai-docs/topics/design/data.md:107` has the same unlimited rule.
- Fix, 3 lines: "Where it compares two things, before the two words ...; in a trend the two words say how the last values of a series stand to its first." Add to `unclear`: "or where nothing is compared".

**3. Which series the title is about.** `README.md:428`, `results/result.schema.json`, `claimed`
- `README.md` says the two words tell "how its last values stand to its first", never of which series. The schema says the node stands "on the first that holds". The signed reading takes the word from that same series, whatever the title names.
- `node lead.mjs`, claims `[September, March]`, `most: true`, September 9, 3, 9, 2, 8, 2 (mixed), March 14 to 15.2 (holds). It prints the title **"The ice grew most in September"**, with the proof "1.0 million km² more ... in March". September did not hold, and its median fell.
- The author cannot avoid it from the docs, since nobody says the title can pass to the second series.
- The contract takes this today, and will after the verdict lands, because the check of `most` passes here.
- Fix now, 3 lines of docs in `README.md` and in `claimed`: "The title speaks of the first series named. Where a title names one series, claim that one first, and alone unless the title is true of each."
- Also add one row to the open points of `results.md`: the verdict of a trend must choose `holds` or `unclear` by the first claimed series, or refuse.

**4. "most" with no claim of it.** `README.md:467-469`, `results/testdata/taken.jsonl:120`
- Taken by both schema and reader: the title "Arctic sea ice [grew|shrank] most in September" with `most: false`; and "... most in June" with claims `[March]` and no `most`.
- `taken.jsonl:120` even fixes the first as right: it sets `most` to false and keeps the title that says "most".
- The signed reading compares the other series only when `most` is true. `lead.mjs`, March 16 to 15 and June 12 to 6, `most: false`, prints **"The ice shrank most in March"**. So the planned verdict will not catch it either.
- The three things "checked by nobody yet" include "where `most` is true, that the first one claimed changes most". This case is a different one, and is missing.
- Fix, about 12 lines: in a trend, refuse the word "most" in `title.holds` unless `claims.most` is true, with the message "set most to true, or leave it out". Put it in the reader and in one `if` of the schema, with one refused case. Change the title in `taken.jsonl:120`.
- The cheaper fix is one more item in the README list. It leaves the false title possible.
- This adds no list of words, so the closed round of ADR 0118 does not cover it.

**5. Words of time and speed.** `internal/result/words.go`, `checkNature`; `README.md:421`
- The order of a trend is time or load, so its honest titles name them. All of these are refused by both schema and reader:
  - "After 24 hours, monados holds [more|less] memory" (MiB), though its mark is "24 hours": `/title/holds has "hours": ... the contract knows no time in MiB`.
  - "The memory of monados [grew|shrank] over time".
  - The phrase "of upload over time" (Mbit/s).
  - "At a rate of 3200 requests per second, a read waits [longer|shorter]" (ms).
- "After a day" is taken, so there is a way out, but nobody tells the author.
- The rule was decided for the measure (ADR 0118) before marks existed. This commit already lets a title type a figure of a mark, but not the word beside it: "24" passes and "hours" does not.
- Fix, 2 lines in `README.md`, under that rule: "This holds for the place of a value in a trend too: write 'after a day', not 'after 24 hours' nor 'over time'." Taking a word that stands in a mark would open the schema, which cannot see marks, so I would not do it now.

**6. Any mark in a title.** `README.md:454-456`
- `node ex.mjs`, "a mark between the ends": March is 14, 14.1, 14.2, 20, 15, 15.1, 15.2, with `ends` 3. The title "The ice is [larger|smaller] than in 2004" prints **"larger than in 2004"**, where 2004 holds 20 and the last values are about 15.
- With `apart: true` a mark inside the first `ends` is safe. One between the ends never is.
- ADR 0108 was written because a claim on the ice had read single years.
- Fix, 1 line: "A title compares with the first values alone: name no mark between the two ends."

**7. Sentences out of line.**
- `README.md:457`, "Give every run, in the order they were measured", is wrong for a trend over load. Its runs stand in the order of the marks.
- `README.md` never says that a mark has `full` and may have `mark`. From the README alone nobody can write one, and the schema is needed.
- `.ai-docs/topics/design/data.md:180`, "A trend may leave zero, and says so in words", contradicts "on one scale from zero", which this commit publishes in `README.md`. The contract has no member to say it. The signed schema says "from zero" too, so the doc is the stale one.
- A trend with a `rule`, a `statistic` and a `phrase` but no `claims` is taken in silence. The signed schema does the same, so say it in one line: "without `claims` they do nothing".

**Trends written by hand**
- Claims, more is better: the upload of `network.jsonl`, 51 dates, Mbit/s, "[faster|slower]". Taken.
- Claims nothing, less is better: the wait of a packet, 51 dates, ms. Taken once a figure was out of the title.
- With a gap, less is better: memory over hours. Taken with "After a day".
- Over a load: "At 3200 requests per second, a read waits [longer|shorter] than at 100". Taken.
- A refusal obeyed: the text it tells you to write is taken. But "write unclear in its place" also takes "A packet waits shorter with `fast`, and it got twice as fast in ten days" in a trend that claims nothing. The schema declares that prose is not checked, so this is a stated limit and not a finding.

**The author's report**
- It says "after them only the first" was "mended: 'Where it compares two things'". That is true of `README.md` only. The schema still has it (finding 2).
- "The example has real values" is true of the numbers. It does not say that the claim on them is false, nor that `better` was added (finding 1).
- It answers "the title says 'most' with `most` false" with "`README.md` says to write it only where `most` is true". The README does, but does not say that nobody checks it (finding 4).
- Its pull request text says "Two things are checked by nobody yet, and `README.md` says so". `README.md:467` says three. Fix the text before it ships.
- The 559 lines and the fault counts: I did not recount them.

- Runner-up: the strongest case for the option not chosen is checking `ends` against the number of values here. It needs no verdict, only a count of what is not null, about 8 lines beside the check of the marks. `ends: 1000` over eight marks is taken today. The design gives it to the verdict of a trend (row 19) and `README.md` declares it, so I do not raise it as a finding.

**Right as it is**
- Schema and reader agreed on all 20 of my trends but one, a figure nobody measured, which `README.md` lists as unseen by the schema.
- The conditions match by reading: `dependencies` on `claims`, the title of a trend with no claims, the limits 2, 3, 1 to 3 and 1 to 4, and null only among the runs of a series.
- Against the signed schema: the members, the required ones and the limits are the same. What is stricter is described.
- Scope: one kind, one increment, no speculative member. Verdicts and sentences are left out, as agreed.
- `least` in a trend is right: ADR 0112 and the signed reading both ask for it.
- Refusing `holds` with no claims loses no signed title. The message offers both ways out.
- Reversibility: nothing calls the reader, and the version is 0.x. One revert takes it back, and the changelog has its line. The confirmation of the user before 1.0.0 is written in `data.md`.
- Start and storage, deployment and update: nothing here applies, since no data is kept and no program starts.
- No stale "four kinds" is left in the docs in force that I searched.

**Not checked**
- The other half of the checklist: services, security, dependencies, tests, what is seen.
- Other validators (Ajv, Python), the lint and the fast checks, the author's 614 faults, and the drafts of the later pieces.
- I ran the unit tests of `./internal/result` and `./results` only on the copy with the corrected example. They are green there.
`````

## Brief B

`````text
You are critic B of a code change of the project Armorer, the design system in the folder `armorer/` of the repository. Work from the git worktree `~/Dev/monad/.claude/worktrees/result-contract`, branch `feat/add-the-trend-of-a-result`. Doc paths below are relative to `armorer/`.

The question: "Find what is wrong. Each finding with evidence anyone can rerun."

THE WORK: one commit, `730c5b37`, "add the trend of a result", over `5806dd23`, to become one pull request. It adds the fifth and last kind of a result as data, `trend`: values in the order of time or of load, one to four series, each with a value for each mark or null, and `claims` that some series change from one end to the other; in the schema (`results/result.schema.json`) and in the reader (`internal/result/`). Read it with `git show 730c5b37 -- armorer/results armorer/internal armorer/README.md armorer/CHANGELOG.md armorer/.ai-docs/code armorer/.ai-docs/topics`. The four kinds before it are reviewed already: they are the base, not the work to judge.

WHAT WAS AGREED: increment 4 of the section "Plan" of `.ai-docs/reports/designs/2026-12-24-result-contract-2.md` (its Goals, Non-goals and Choices say why), of which this is the second half, 4b. Does the change do what was agreed, no less and no more? The design and its choices are decided: attack them only with new evidence. So is this: a title that compares (`holds`) is refused where nothing is compared, with words that say what to write in its place. What each later piece must take is in `.ai-docs/code/results.md`, "The lines of each piece".

READ FIRST: `CLAUDE.md`, `.ai-docs/principles.md`, `.ai-docs/README.md`, `.ai-docs/critique.md`, `.claude/skills/revisiona/checklist.md`, "Design characteristics" of `README.md`.

YOUR BAR: `.ai-docs/principles.md`; the "Scale of gravity" of the checklist, whose words you use for each gravity; the ADRs in force of the paths touched (register `.ai-docs/decisions/README.md`; among them 0011, 0023, 0108, 0110, 0111, 0112, 0114, 0116, 0118, 0119); and these sections of the checklist, the second half by its table "The two halves": "Services", "Security", "Dependencies and cost", "Tests", "What is seen". Another critic has the other half (reversibility, configuration, state, deployment, design system): do not spend time there.

Read the tests as their enemy. Does each test prove what its name says? Which can pass having tried nothing, or for another reason than its name? Which copies what it judges, or fails at a harmless rewording, or panics and hides the others? Which case of `results/testdata/refused.jsonl` that this commit adds is refused for another reason than the one it says, or differs from an accepted one in more than one part? Which pattern of `apartRules` in `agree_test.go` is wider than the rule it names, so that it hides a true difference between the schema and the reader? What does no test see: read `.ai-docs/code/results.md` and `.ai-docs/code/internal/result.md`, "What no test holds", and look for what they do not name. The same rule is written twice, in the schema and in the reader: look for a fault made in both at once, as an author who misunderstood the rule would make it, that leaves every test green; for a rule that holds in one kind or in the first item of a list and is lost in another; and for a rule of the things that a series does not get, or one that it gets and should not.

Then the reader itself (`internal/result/`, `trend.go` above all), as a person who wants to break it: hostile or huge input (many marks, many series, deep nesting, repeated members, nulls everywhere a null can stand, numbers at the edge, very large `ends`, names that look alike, unusual Unicode, invalid UTF-8), a panic, a slow path, a refusal that names the wrong place or tells the person to write something that is then refused too, an error that hides another. Find where the schema and the reader disagree on an input that no case names; a small loop of your own over odd values, that ends within seconds, is welcome. Check each standard-library function against `go doc` of the pinned version, and the validator `github.com/google/jsonschema-go` as `go.mod` pins it. Do `dependencies`, `contains`, `uniqueItems` and the new conditions mean the same in every validator of draft-07, as those that a user of the schema has?

The report `.ai-docs/reports/reviews/2026-12-25-implementation-result-trend.md`, with its folder (`source/faults.py` seeds faults, `source/faults.txt` says which test saw each), is the author's own account. Open it only after your own findings are written, to check whether what it claims is true, the faults it calls not seen above all: for each that changes neither words nor a repeated rule, is it true that no test should fail? Say in your reply that you did so and when.

RULES. Change nothing in the worktree: no write, no commit, no checkout, no stash there. For trials make your own copy, by `git archive 730c5b37 armorer | tar -x -C <dir>`, under `~/.claude/jobs/4c8f8c6a/tmp/p7/b` (it exists, empty). The machine is shared and has stopped twice for memory: one command at a time, nothing in parallel, and EVERY trial, loop or test starts with a cap, word for word: `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 nice -n 15 <command>`; exit 137 or 124 means the input broke it, not to try again. Only the quick unit tests of `./internal/result` and `./results`, from `armorer/` of the copy: `GOMAXPROCS=3 GOCACHE=~/.claude/jobs/4c8f8c6a/tmp/gocache <the cap> ~/.local/share/mise/installs/go/1.27.5/bin/go test -count=1 -p 2 -timeout 60s ./internal/result ./results`; never a long or a fuzz test. In a copy use `/usr/bin/python3 -B -I`, since the python of mise refuses to start there. No `WebFetch`, no agent of your own. Never read `../assets/`. Never open `apca-w3` or anything of `Myndex/SAPC-APCA`. A file key of Figma that you meet is never repeated in your reply.

REPLY with: the findings, the most serious first, each with its number, `file:line`, what breaks in practice and for whom, the command or the source that shows it, the fix you would make with the lines it costs (the piece has a limit of about 1,000 lines to read and stands at 559), its gravity by the "Scale of gravity", how sure you are (verified, reproduced, inferred), and what would refute it; then what is right as it is, in a few lines; then what you did not check. No finding for its own sake.
`````

## Reply B

`````text
- I was given commit `730c5b37`, the brief, the bar and the plan. I was not given the author's verdict. I opened the author's report, `faults.txt` and `critique.md` only after my differential loop, the validator runs and all 16 faults of my own were done.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback.

Nothing breaks the build, panics or is slow. No finding is blocking. Two are important and two are minor.

`$B` = `~/.claude/jobs/4c8f8c6a/tmp/p7/b/armorer`. My faults replay with `/usr/bin/python3 -B -I $B/../mut.py $B`, each run under the cap.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | A trend may claim a change with `apart: false`, against ADR 0112 | important, to decide | below | reproduced | a decision of the user that a trend may hold with mixed ends |
| 2 | Rules of the trend are held only at the first items of a list: nine faults in the reader and one in the schema leave every test green, and no doc names them | important | below | reproduced | a test of the commit that turns red on any of them |
| 3 | For `ends` a hair over 3 the refusal says `has "3": write a whole number, 3 or more`. The doc says a case holds this, and none does | minor | below | reproduced | a case in `refused.jsonl` with such an `ends` |
| 4 | The text of the pull request counts two unchecked things. `README.md` counts three | minor | below | verified | none |

**1. A claim whose two ends mix is accepted.**
- **Where:** `results/testdata/taken.jsonl`, "a trend whose ends lie a least apart", with `{"apart": false, "least": 0.5}`. Also `results/result.schema.json:1058`, where `rule` is the generic record, and `internal/result/trend.go`, `checkClaims`, which asks only that a rule stands there.
- **The decision:** ADR 0112, decided by the user, is titled "A trend holds when no value of its start mixes with those of its end". It adds a least difference "only where the study sets one, and then the page writes it too". So `least` comes on top of runs apart, never in their place.
- **Tried:** the example `ice` with `/rule` = `{"apart":false,"least":0.01}` and September = `[1,9,1,5,5,9,1,9]`, `ends` 3. The first three values are 1, 9, 1 and the last three 9, 1, 9. The schema and the reader both take it.
- **What breaks:** a study can claim a change that ADR 0112 says does not hold. When the verdict comes, its rule lets it hold. The signed reading does the same: in `judge` of `result.mjs` it is `if (apart && mixed)`. The new case fixes this as right data, on an interface that is one-way from 1.0.0.
- **Why not blocking:** the user also signed the generic boolean, and nothing judges a trend yet. So two signed things disagree.
- **The author's report:** it settles M3 (may a trend have `least`?) by the signed reading. It lists ADR 0112 among its sources and never says that the case drops `apart`.
- **Fix, if ADR 0112 wins:**
  - in the schema, a trend with `claims` asks `rule.apart` to be `true`;
  - in `checkClaims`, one refusal;
  - the taken case becomes `{"apart": true, "least": 0.5}`, and a refused case has `apart: false`;
  - one sentence in `README.md`.
  - This costs about 20 lines to read. If the signed reading wins instead, write that in the ADR's details and keep the case.

**2. Ten faults that no test sees.** The code is right today on each input I tried. What is missing is the test that keeps it so.

| Fault planted alone | Wrongly taken after it |
| --- | --- |
| `words.go`, `nouns`: only the first two marks are read | `/marks/7/full` = "faster 1991" |
| `trend.go`, `checkTrend`: `full` is asked of the first two marks | `/marks/7` = `{"mark": "91"}` |
| `checkClaims`: the third claimed name is not looked up | `["March","June","July"]` |
| `checkClaims`: a name twice is looked for only next to itself | `["March","June","March"]` |
| `checkClaims`: claimed names match in any case (`EqualFold`) | `["march"]` |
| `checkTrend`: the length is checked on the first and last series only | `/series/1/runs` = `[1,2]` |
| `checkFigures`: a title may type a figure of `source` | "Since 2025, no change is clear" |
| the same for `basis` | a figure that stands in the basis alone |
| `Claims.check`: `ends` a hair over a whole number passes | `3.0000000000000000001` |
| schema: an item of `claims.series` may be a boolean or a number | `true` at `/claims/series/0` |

- **Why the tests are blind:**
  - `triedOf` (`schema_test.go`), changed by this commit, leaves out every mark after the second, and no listed case names one.
  - The claims in the cases that must be refused go wrong only at index 0 or 1.
  - In `agree_test.go`, the pattern `^ice/claims/series(/\d)? .+$` excuses every broken value, not only names that are not there. That is how the last fault hides.
  - `^ice/series/\d/runs five of them$` permits a difference and never asks for one, so the sixth fault hides.
- **The docs:** "What no test holds" in `.ai-docs/code/results.md` and in `.ai-docs/code/internal/result.md` names none of these. The author's script did not plant them.
- **Fix:**
  - eight rows in `refused.jsonl`, one for each input above but the basis and the boolean. They are data, so they add no lines to read. A ninth row covers the basis.
  - narrow the pattern to the values that are texts or lists of texts, as its neighbour for `/series/[02]/name` does: one or two lines.
  - That row for `/claims/ends` also closes the test half of finding 3.

**3. The refusal of `ends` shows a number that nobody wrote.**
- **Where:** `internal/result/trend.go:52-56`. `claims.Ends.Float64()` rounds before it prints.
- **Tried:** `/claims/ends` = `3.0000000000000000001` gives `/claims/ends has "3": write a whole number, 3 or more`. `2.99999999999999999999` gives the same text. The person is told to write what the message says they wrote.
- **The doc:** `.ai-docs/code/results.md`, under "A case", says `alone` marks "digits or `ends` a hair over a whole number". `grep hair results/testdata/refused.jsonl` finds the digits alone, and the three cases on `ends` are 2, 3.5 and absent.
- **Fix:** print the exact decimal, for example with `FloatPrec` and `FloatString` of `big.Rat`. That is about two lines, plus the row of finding 2. I did not run this fix.

**4. The text of the pull request is behind `README.md`.**
- **Where:** `.ai-docs/reports/reviews/2026-12-25-implementation-result-trend.md`, "Rollout": "Two things are checked by nobody yet, and `README.md` says so: that a claimed series has twice as many values…".
- **Against it:** `README.md` says "Three things of a trend are checked by nobody yet", with the order of the marks, and "at least twice as many". The report's own table says both were mended.
- **Who meets it:** the reviewer, since this text is pasted into the pull request.
- **Fix:** two phrases, no lines of code.

- **Runner-up:** for finding 1, the strongest case for the commit is that the signed schema and the signed reading both leave `apart` free for every kind. One generic rule record is also less to learn than one that changes with the kind.

**Right as it is:**
- **Scope:** the change does 4b, no less and no more. The `holds` rule is in both sides, with words that say what to write.
- **Schema against reader:** I put 66 odd values at every place of `ice` that the tests walk, and at ten more. Every difference I read is one the docs name: names, claims, values for each mark, 40 characters, zero with an exponent, a hair over a whole number, the long s, a figure of another script or one that nobody measured. I did not read one by one the rows on claims of an absent series and on shared names.
- **Validators:** on 3,044 inputs (all refused and taken cases, plus broken members of `ice`), Ajv 8.20.0 agrees with the pinned Go validator on all. Python `jsonschema` 4.19.2 differs on one, in the refused list. The report says it is a unit that starts with a figure of another script. So `dependencies`, `contains`, `uniqueItems` and the new conditions mean the same in these three.
- **Size and depth:**
  - 4 series of 1,000,000 marks, 43 MB, read in 2.8 s;
  - 300,000 series refused in 0.9 s, and 300,000 claims in 0.05 s;
  - a null 9,000 levels deep refused in 2 ms at most;
  - no panic anywhere.
- **Gaps:** a null is taken only as a value of a series.
- **Cases:** the unit tests pass in my copy, and I found no added case refused for another reason than the one it says.
- **The author's `faults.txt`:** it does hold 62 not seen. I read the 45 that are not descriptions. Each is a wording, a repeated rule, a rule lifted from a kind that lacks what it judges, or a change of nothing, as the report says. No test should fail for them. My ten are not among its 614.
- **`most: false` under a title that says "most":** both sides take it, but `README.md` says so and the report records it, so I raise no finding.

**Not checked:**
- validators in Java, .NET and Rust, and the live JSON service of VS Code;
- the lint, the fast checks and any long or fuzz test;
- `go doc` of each standard-library function: I relied on how they behaved;
- the drafts of pieces 5 to 10 laid over this one;
- the fixes themselves, which I did not apply;
- the half of the other critic.

I changed nothing in the worktree: `git status --short` is empty at the end.
`````

## Brief C

`````text
You are critic C of a code change of the project Armorer, the design system in the folder `armorer/` of the repository. Work from the git worktree `~/Dev/monad/.claude/worktrees/result-contract`, branch `feat/add-the-trend-of-a-result`. Doc paths below are relative to `armorer/`.

The question: "Find what is wrong. Each finding with evidence anyone can rerun."

THE WORK: the commit `cd539d39`, "add the trend of a result", adds the kind `trend` of a result as data: in the schema (`results/result.schema.json`), in the reader (`internal/result/`) and in the docs. Two critics read its first version, `730c5b37`. What you judge is what changed after them: `git diff 730c5b37 cd539d39 -- armorer/results armorer/internal armorer/README.md armorer/.ai-docs/code armorer/.ai-docs/topics/design/data.md` (the same diff also holds what the default branch brought to `data.md`: the measures, `tokens/` and ADR 0132 are not this work). Three rules of a published interface are new in it:
1. A trend cannot claim a change with fewer values than its two ends need: each series claimed has at least twice as many values as `claims.ends` and, where `claims.most` is true, so has every other. The reader alone refuses it (`checkEnds` in `internal/result/trend.go`), since draft-07 cannot say it.
2. The title that holds (`title.holds`) of a trend says "most" only where `claims.most` is true, in the schema and in the reader (`checkMost` in `internal/result/words.go`).
3. A trend with `claims` has a `rule` whose `apart` is true, in the schema and in the reader (`checkAsked`), because ADR 0112, decided by the user, says so.
Also changed: the years of the example `ice` in `results/testdata/examples.json` (the claim of the first version was false of its years), the descriptions of the schema, `README.md` "A result as data", `.ai-docs/code/results.md`, `.ai-docs/code/internal/result.md`, some cases of `results/testdata/*.jsonl`, and some patterns of the tests.

WHAT IS DECIDED, and is attacked only with new evidence: that these three rules stand, by the owner's delegate; that the claim "changes most" and the verdict of a trend come in a piece of their own, 5b ("The lines of each piece" of `.ai-docs/code/results.md`), and that until then a trend is read and never shown; the choices of `.ai-docs/reports/designs/2026-12-24-result-contract-2.md`.

READ FIRST: `CLAUDE.md`, `.ai-docs/principles.md`, `.ai-docs/critique.md`, `.claude/skills/revisiona/checklist.md`, ADRs 0112 and 0118 in `.ai-docs/decisions/`.

YOUR BAR: `.ai-docs/principles.md`; the "Scale of gravity" of the checklist, whose words you use for each gravity; every section of the checklist, for what these changes touch; ADRs 0108, 0112, 0114, 0116, 0118, 0119.

LOOK FOR: an honest trend that one of the three rules refuses, with no way out, or a false one that passes a rule that the docs say stops it; a place where the schema and the reader say different things of rules 2 and 3 (absent members, null, capitals, letters beside the word, the claims absent, another kind); a refusal whose advice leads to a text that is refused again, or to a worse one, or in a circle: obey each one step by step; a refusal that names the wrong place; an off-by-one in rule 1 (odd numbers of values, nulls, `ends` a hair off, huge `ends`, one series, four series); a rule that leaks into a kind that should not have it; a sentence of the docs, of a description or of the open points that is not true of the code, or that contradicts another sentence. Is it true that nothing planned shows a trend before its verdict: read the drafts in `.ai-docs/reports/designs/2026-12-24-result-contract-2/source/`, `Judge` and `groups` in `5-verdicts.diff`? Is what the doc asks of piece 5b complete, against the signed reading `.ai-docs/reports/systems/2026-12-24-data-foundations-3/source/src/result.mjs`? Is the claim of the new example true of its years, of the whole signed series in `cases.json` there, and is the sample said to be one? Does each new case of `refused.jsonl` differ from an accepted result in one part alone, and is it refused for what it says? Does a new pattern of `apartRules` in `results/agree_test.go` hide more than the rule it names?

The report `.ai-docs/reports/reviews/2026-12-25-implementation-result-trend.md`, with its folder, is the author's account of the first version: a photo of its date, not to be judged here. `.ai-docs/reports/reviews/2026-12-25-result-trend/source/faults.py` is the author's script of the faults planted in this version: open it only after your own findings are written.

RULES. Change nothing in the worktree: no write, no commit, no checkout, no stash there. For trials make your own copy, by `git archive cd539d39 armorer | tar -x -C <dir>`, under `~/.claude/jobs/4c8f8c6a/tmp/p7/c` (it exists, empty). The machine is shared and has stopped twice for memory: one command at a time, nothing in parallel, and EVERY trial, loop or test starts with a cap, word for word: `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 nice -n 15 <command>`; exit 137 or 124 means the input broke it, not to try again. Only the quick unit tests of `./internal/result` and `./results`, from `armorer/` of the copy: `GOMAXPROCS=2 GOCACHE=~/.claude/jobs/4c8f8c6a/tmp/gocache <the cap> ~/.local/share/mise/installs/go/1.27.5/bin/go test -count=1 -p 1 -timeout 60s ./internal/result ./results`; never a long or a fuzz test. In a copy use `/usr/bin/python3 -B -I`, since the python of mise refuses to start there. No `WebFetch`, no agent of your own. Never read `../assets/`. Never open `apca-w3` or anything of `Myndex/SAPC-APCA`. A file key of Figma that you meet is never repeated in your reply.

REPLY with: the findings, the most serious first, each with its number, `file:line`, what breaks in practice and for whom, the command or the source that shows it, the fix you would make with the lines it costs (the piece has a limit of about 1,000 lines to read and stands at 717), its gravity by the "Scale of gravity", how sure you are (verified, reproduced, inferred), and what would refute it; then what is right as it is, in a few lines; then what you did not check. No finding for its own sake.
`````

## Reply C

`````text
- I was given the commit `cd539d39`, the diff against `730c5b37`, the bar and the list of what is decided. I was not told what to conclude. I did not open the report of the first version or `faults.py`.
- Tools: Read, Bash, WebSearch, SubagentHandback (used: Bash, SubagentHandback).
- **The worktree changed under me.** At 09:13:42 `results/agree_test.go` there was modified, not by me. The change only swaps the order of two entries of `apartRules`. I judge the commit. My trials ran in the copy, `~/.claude/jobs/4c8f8c6a/tmp/p7/c/armorer`.
- To rerun: `go test -run 'TestZZ|TestZY' -v ./results` in the copy, with your cap (`results/zz_test.go`, `results/zy_test.go`). For the years of the ice: `/usr/bin/python3 -B -I ~/.claude/jobs/4c8f8c6a/tmp/p7/c/t/a.py`.

No finding is blocking. Four are important, five are minor.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **"Most" passes with one series, compared with nothing.** | important | `internal/result/trend.go:143-165`; `taken.jsonl`, "a trend of one series that compares its two ends"; `TestZZ`, "one series alone, most" | reproduced; that 5b lets it pass is verified on the signed source | a rule, here or in the line of 5b, that refuses `most` with one series |
| 2 | **Piece 5b, as written, prints a false "nothing is clear".** | important | `.ai-docs/code/results.md`, row 5b; `result.schema.json`, `unclear`; `examples.json`, `ice/title/unclear` | the data is reproduced; the printed page is inferred, since 5b is not built | a sentence telling the author that `unclear` speaks of the first series claimed alone |
| 3 | **None of the cases listed for 5b tries its new rule, and trends with no claims are left out.** | important | row 5b against `cases.json`; output of `a.py` | verified (computed) | a listed case whose first series does not hold and whose second does |
| 4 | **The order to refuse a trend in 7 to 9 is written only in row 5b, which is deleted when 5b ships.** | important | `results.md`, "Who writes a piece takes its line, and then the line goes"; drafts 7, 8 and 9 | text verified; consequence inferred | a refusal of `Trend` in the drafts, or the order in rows 7 to 9 |
| 5 | **Obeying the refusal of a short first claim gives a title about another series.** | minor | `trend.go:158-160`; `TestZZ`, "first claim short", steps 0 and 1 | reproduced | the reader refusing step 1 |
| 6 | **An honest claim is told to shrink its ends.** | minor | `trend.go:151-157`; `TestZZ`, "40/12/4" | reproduced | a message that also offers to leave `most` out |
| 7 | **"Set most to true in claims" is advice towards a false claim, and a circle.** | minor | `internal/result/words.go`, `checkMost`; `TestZZ`, "most of the name", "in most months", "june short" | reproduced | an exception for names, or other advice |
| 8 | **Two docs say "most" is kept out of the whole title; the code keeps it out of `holds` alone.** | minor | `data.md:233-236`; `results.md`, "A claim of a trend asks for runs apart" | reproduced | the reader refusing it in `unclear` |
| 9 | **Two comments are broken.** | minor | `trend.go:140-142`; `results/text_test.go:35-36` | verified | nothing |

**Details and fixes**

1. A trend with March alone, `most: true` and the title "Arctic sea ice [grew|shrank] most in March" is taken by the schema and by the reader.
   - The description says "of all the series", but there is no other. The contract already refuses this idea elsewhere: "one thing is compared with nothing".
   - 5b does not catch it. Its line refuses "where another series changes as much". In the signed `result.mjs` the list `rest` is then empty, so its loop never runs. After 5b this can be printed.
   - The "taken" case even keeps the title "most in September" over a result that holds only March.
   - Fix: refuse `/claims/most` when there is one series ("leave it out: one series is compared with no other"). In the schema, `most` true asks two series, with `claims` under `required` in that `if`, or a trend with no claims is caught too. Add one refused case and correct the taken one. About 25 lines.

2. Row 5b says: where the first series claimed does not hold, the title is `unclear`, "though the next holds".
   - I made the last September of `ice` 7.2, so September mixes and March still lies apart. The reader takes it. By 5b the title would be "No change of the Arctic sea ice is clear", while March's change is clear. The schema also puts the node "on the first that holds", so the node would stand on March under that title.
   - The signed `drift` has a title of the same kind: "In ten days, no change of the silence holds".
   - The new descriptions say that `holds` speaks of the first series. Neither they nor `README.md` say it of `unclear`.
   - Fix: add to the description of `unclear` and to `README.md` "in a trend that claims, it speaks of the first series claimed alone". Make the example "The change in September is not clear". Note `drift` in row 5b. About 5 lines.

3. The cases of 5b are the signed `ice`, `thin` and `drift`, and `ice` with March first.
   - In `ice` and `thin` September holds (−34.57%, apart).
   - In `drift` both claimed series mix, so no next one holds.
   - `ice` with March first carries `most`, so it is refused before any title is chosen.
   - So the one point where 5b departs from the signed reading could be left out with every listed case green.
   - The row also does not say what a trend with no claims gives, though 5b removes the refusal that covers it. The signed `trend` and `chroma` are such trends, and have no `rule`. The draft's `compare` dereferences `result.Rule`.
   - Fix, in the row: add "`thin` with March first and no `most`: March −9.01% does not reach 10%, September holds, the title is `unclear`", and "the signed `trend` and `chroma`: no verdict". About 2 lines.

4. After 5b, `Judge` returns a reading for a trend.
   - In draft 7 `sentenceWith` has cases for outcomes and pairs, then falls to `sayDifference` or `sayOne`. In draft 8 `Title` and `images` read `Groups[Lead+1]`. A search for "trend" in drafts 7, 8 and 9 finds nothing.
   - Rows 7, 6/8 and 9 do not mention a trend, so whoever writes 7 after 5b has shipped has no line to follow. A trend could be worded as a comparison of things.
   - Fix: put "refuses a trend by name, with a case" in rows 7, 8 and 9. About 3 lines.

5. Claims `[September, March]`, `most` false, title "... [grew|shrank] in September", September with five values.
   - The refusal says "leave it out, or the claims". Leaving September out is accepted, and the title about September now takes its word from March.
   - If September is the only claim, leaving it out gives an empty list, refused again: "name 1 at least". Leaving the claims out is refused on the title, whose first advice is "add claims".
   - That no check reads the name is an open point already. Here the refusal itself creates the fault.
   - Fix: for claim 0, add "and give the title to the series claimed first". About 4 lines.

6. September has 40 values, March 12, June 4; the claim is of September, with `most` and ends of 10.
   - First answer: "write 6 at most, half of the values of March". Then: "`/claims/most`: leave it out: June has too few values".
   - The author ends with ends of 6 and no `most`, though 10 and no `most` was accepted from the start. Four values at each end are lost for nothing, and shorter ends mix less easily.
   - Fix: where the series is not claimed, add ", or leave most out". About 3 lines.

7. Three cases lead there:
   - `README.md` lets a name hold "most". A series called "the most used" cannot be named in `holds` unless `most` is true. A figure of a name, by contrast, is allowed in a title.
   - "[grew|shrank] in most months" gets the same advice, though it makes no claim of the largest change.
   - With June short, "leave most out" is followed by "or set most to true", which is refused again. The first half of each advice does get out.
   - Fix: say "leave it out; set most to true in claims only if the first series changes most of all". 1 or 2 lines. Write the limit on names in `README.md`, 1 line.

8. `data.md` says a trend has no "most" "in one with no claim of it". `results.md` says "Its title says "most" only where `most` is true: no other member says what the word claims".
   - The new taken case "a title that is not clear, and says most with no claim of it" contradicts both. So does the signed title of `chroma`, "Each hue is most vivid at a lightness of its own".
   - A trend with no claims and `unclear` "Arctic sea ice changes most in September" is taken too, and that title is always the one shown. No doc says so for "most".
   - Fix: write "its title that holds" in both, and name this case beside the open point on `unclear` in `data.md`. About 3 lines.

9. In `trend.go` a line holds only "those". `text_test.go` has two sentences that each define `Spot`, the first one stale. Fix: minus 2 lines.

- **Runner-up:** the strongest option not taken is to ship no `most` until 5b can judge it.
  - Findings 1, 6 and 7 all come from `most`, and adding a member later is a minor version, by the reasoning of ADR 0118.
  - The case against it is that the signed `ice` needs `most`, and nothing is released yet. This is not a finding.

**Right as it is**
- **Rule 1 has no off-by-one.** 40 values take 20 and refuse 21; 39 take 19 and refuse 20. Nulls are not counted, 3.0 passes, 3.0000000000000000001 is refused, and 999999999999999 is refused with no overflow.
- **Schema and reader agree on rules 2 and 3.** I tried `most` absent, null and a text; `claims` null, a list and empty; "MOST", "almost", "most-used" and "most" touching a bracket; `apart` false and null, and `rule` absent. Only the long s differs, and the docs say so.
- **Neither rule leaks:** a title of `things` with "most" passes, and a trend with no claims keeps a rule with `apart` false.
- **The example is true.** All its runs equal the signed ones. September changes most on the 48 years (−2.52, −34.57%) and on each of the six samples of that step, in the unit and in percent. March and September lie apart in each. The docs say it is a sample.
- **Each new line of `refused.jsonl`** starts from a result that both accept once its `with` is applied, and is refused for what its name says.
- **The patterns of `apartRules` hide nothing more.** On `ice`, each match is a case the schema takes and the reader refuses for the rule named.
- **Nothing planned shows a trend before 5b.** In draft 5 `groups()` returns `ErrWords` for a trend before anything else in `Judge`, and what drafts 7 to 9 write hangs on the `Reading` that it returns.
- **The comparison that 5b asks for `most`,** as much in the unit or in percent, is the signed one.
- The unit tests of the commit pass in the copy (5.8 s).

**Not checked:** the fast checks and the lint; the signed reading run in Node (I computed its levels and the "apart" rule again in Python); Ajv or any other validator on the new `if` and `else`; the other changes of `data.md`, `tokens/` and ADR 0132; mutation faults; ADRs 0108, 0114, 0116 and 0119, which I did not open, so no finding rests on their text.
`````
