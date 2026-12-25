<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of the words and the kinds of a result, 2026-12-25: the critics' briefs and replies

A part of `.ai-docs/reports/reviews/2026-12-25-result-words-and-kinds.md`, word for word, with the
home folder written `~`. The two commits they read were amended after them: their fixes are inside.

## Brief A

`````text
You are critic A of a code change of the project Armorer, the design system in the folder `armorer/` of the repository. Work from the git worktree `~/Dev/monad/.claude/worktrees/result-contract`, branch `feat/add-three-more-kinds-of-a-result`. Doc paths below are relative to `armorer/`.

The question: "Find what is wrong. Each finding with evidence anyone can rerun."

THE WORK: two commits over `68d898e4` of main, each to become one pull request, squashed, in this order.
- Piece 3, `af0f5f1a`, "hold the words of a result to its unit": the sentences that a person writes for a slide, a sheet and a cover (`title`, `words`), and the rules that decide which words may compare by the unit of the result. `git show af0f5f1a -- armorer/results armorer/internal armorer/README.md armorer/CHANGELOG.md armorer/.ai-docs/code armorer/.ai-docs/topics`.
- Piece 4, `cdf08866`, "add three more kinds of a result": the kinds `outcomes`, `pairs` and `answers`, in the schema and in the reader. `git show cdf08866 -- armorer/results armorer/internal armorer/README.md armorer/CHANGELOG.md armorer/.ai-docs/code armorer/.ai-docs/topics`.
Pieces 1 and 2, the first kind and its reader, are in main and reviewed already: they are the base, not the work to judge.

WHAT WAS AGREED: increments 3 and 4 of the section "Plan" of `.ai-docs/reports/designs/2026-12-24-result-contract-2.md` (its Goals, Non-goals and Choices say why). Increment 4 was cut in two by the owner's delegate: the trend, a fifth kind, comes later as piece 4b and is not missing here. Does the change do what was agreed, no less and no more? The design and its choices are decided: attack them only with new evidence. So are: the size of each piece; that a title which compares (`holds`) is refused where there is one thing, with words that say to write `unclear`. What each later piece must take is in `.ai-docs/code/results.md`, "The lines of each piece".

READ FIRST: `CLAUDE.md`, `.ai-docs/principles.md`, `.ai-docs/README.md`, `.ai-docs/critique.md`, `.claude/skills/revisiona/checklist.md`, "Design characteristics" of `README.md`.

YOUR BAR: `.ai-docs/principles.md`; the "Scale of gravity" of the checklist, whose words you use for each gravity; the ADRs in force of the paths touched (register `.ai-docs/decisions/README.md`; among them 0011, 0023, 0110, 0111, 0114, 0115, 0116, 0118, 0119); and these sections of the checklist, the first half by its table "The two halves": "Reversibility and blast radius", "Configuration and composition", "State and data", "Start and storage", "Deployment and update", "Design system". Another critic has the other half (services, security, dependencies, tests, what is seen): do not spend time there.

THE FIDELITY OF THE DOCS TOO: read the doc of each path first (`.ai-docs/code/results.md`, `.ai-docs/code/internal/result.md`, `.ai-docs/overview.md`, `.ai-docs/topics/design/data.md`, `README.md` "A result as data", `CHANGELOG.md`, the descriptions of the schema, ADR 0118), write what each says the change does, then find where the schema or the reader does otherwise, and which doc of the project the change made false and left alone.

The schema is a published interface: read it as a person who must write a result by hand from it and from `README.md` alone, and as a program that will depend on it for years. Take real measures of `../monados/benchmarks/results/*.jsonl` and of the reports of monados, and write by hand at least one result of each of the four kinds with its `title` and `words`, in honest English that a careful author would choose, for units where less is better, where more is better, for a share, a count and a time. Where is something honest refused, or a false sentence taken that the docs say is refused? When a refusal tells you what to write, write that: is it taken? Is a sentence that the rules force on the author still true and readable? Do the conditions of the schema (`allOf`, `if`, `oneOf`) and the rows of the reader (`internal/result/contract.go`) say the same for each kind?

The reports `.ai-docs/reports/reviews/2026-12-25-implementation-result-words.md` and `.ai-docs/reports/reviews/2026-12-25-implementation-result-kinds.md`, with their folders, are the author's own account. Open them only after your own findings are written, to check whether what they claim is true; say in your reply that you did so and when.

RULES. Change nothing in the worktree: no write, no commit, no checkout, no stash there. For trials make your own copy, by `git archive cdf08866 armorer | tar -x -C <dir>`, under `~/.claude/jobs/4c8f8c6a/tmp/p5/a` (it exists, empty); one copy reused, `af0f5f1a` beside it if you need piece 3 alone. The machine is shared and has stopped twice for memory: one command at a time, nothing in parallel, and EVERY trial, loop or test starts with a cap, word for word: `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 nice -n 15 <command>`; exit 137 or 124 means the input broke it, not to try again. Only the quick unit tests of `./internal/result` and `./results`, from `armorer/` of the copy: `GOMAXPROCS=3 GOCACHE=~/.claude/jobs/4c8f8c6a/tmp/gocache <the cap> ~/.local/share/mise/installs/go/1.27.5/bin/go test -count=1 -p 2 -timeout 60s ./internal/result ./results`; never a long or a fuzz test. In a copy use `/usr/bin/python3 -B -I`, since the python of mise refuses to start there. No `WebFetch`, no agent of your own. Never read `../assets/`. Never open `apca-w3` or anything of `Myndex/SAPC-APCA`. A file key of Figma that you meet is never repeated in your reply.

REPLY with: the findings, the most serious first, each with its number, the piece it belongs to (3 or 4), `file:line`, what breaks in practice and for whom, the command or the source that shows it, the fix you would make with the lines it costs (a piece has a limit of about 1,000 lines to read; piece 3 stands at 1,071, accepted, piece 4 at 725), its gravity by the "Scale of gravity", how sure you are (verified, reproduced, inferred), and what would refute it; then what is right as it is, in a few lines; then what you did not check. No finding for its own sake.
`````

## Reply A

`````text
- **Given:** the brief, the two commits, the design, ADR 0118 and the docs of the paths. **Not given:** the other critic's half. The brief states some choices as decided; I judged none of them on its word.
- **Tools:** Read, Bash, WebSearch (not used), SubagentHandback.
- **The author's reports:** I opened both only after I had made, tried and reproduced findings 1 to 5. I verified finding 6 afterwards. The reports changed none of the six.

**Verdict of this half: ready with fixes.** Nothing blocking. Findings 1, 2 and 3 are important, 4 to 6 minor.

**How to rerun.** The copy is `~/.claude/jobs/4c8f8c6a/tmp/p5/a`, holding `cdf08866` plus my `results/trial_test.go`. That test reads `TRIAL=<file.tsv>` and prints what the schema and the reader each say. The inputs, beside `a/`, are `trial_a.tsv`, `trial_b.tsv` and `trial_c.tsv`. **My trial fixes for 1 and 3 are applied in that copy:** extract `cdf08866` again, and add `trial_test.go`, to see the faults themselves. From the copy: `TRIAL=<file> GOMAXPROCS=3 GOCACHE=<cache> <the cap> go test -count=1 -p 2 -timeout 60s -run TestTrial -v ./results`.

## Findings

### 1. `unclear` takes a bracket pair that nothing fills, and the new refusal leads straight to it
- **Piece:** 3 for the hole, 4 for the advice.
- **Where:** `internal/result/words.go:283-290` checks only the extremes in `unclear`. The advice is at `words.go:293-294`. In the schema it is `results/result.schema.json:844`, `unclear`.
- **What breaks:** a person writes one thing with `{"holds": "monados boots [slower|faster]"}`. The refusal says "write unclear in its place". They rename the key, and both the schema and the reader take it. The draft of piece 8 returns that text as it is (`8-image.diff:300`, `return title.Unclear, nil`), so the page would print "monados boots [slower|faster]".
- **Also taken by both sides:**
  - `unclear` = "The silence of the network is [longer|shorter]" on an outcome;
  - `unclear` = "monados boots [slower", with one bracket;
  - `holds` = "monados takes {word} time, [slower|faster]";
  - `phrase` = "{word} time to the passphrase" and `phrase` = "in the [longer|shorter] time".
- **Why it matters:** ADR 0118 was opened partly because a misspelt place "is printed". This is the same fault in the members beside it. No doc names it as a limit.
- **Shown by:** `trial_a.tsv`, "one thing, rule obeyed"; `trial_b.tsv`, the "unclear …", "holds with {word}" and "phrase with …" rows.
- **Fix:** refuse `[` and `]` in `unclear`, on both sides. In the reader that is one `ContainsAny` with `ErrPlace`, 5 lines; in the schema, one alternative in the existing `not` pattern, 1 line changed. Add two cases to `refused.jsonl`, and a few words in the description and in `README.md`. I applied the code and schema parts in the copy: the three `unclear` rows are refused by both, and all of `./results` still passes, the signed titles included. Refusing braces in a title, and brackets and braces in `phrase`, is about 6 lines more.
- **Gravity:** important. It fails silently, once something draws the title.
- **Sure:** reproduced for the acceptance; verified on the draft for the printing.
- **Refuted by:** a check in piece 8 that refuses a bracket in `unclear`, or a doc that names this as an accepted limit.

### 2. `README.md` does not tell the author that a title can still be false, nor which thing it may name
- **Piece:** 3.
- **Where:** `README.md:415-419` (the rule of `title`) and `README.md:445-450` (what the schema does not see).
- **What breaks:** these are taken by the schema and the reader, with disko default 15 s and monados 7 s:
  - "disko default takes [more|less] time than monados". The data chooses the word for monados, so it reads "disko default takes less time than monados", which is false;
  - "monados saves [more|less] time", which reads "saves less time", also false.
- **Why it matters:** the project knows both. The first is an open point of `.ai-docs/code/results.md`, to be refused by piece 8. The second is a limit of the design. The schema's description of `holds` gives the naming rule, but not that nothing checks it. `README.md`, where the author reads the rules, has neither the rule nor the limit, and its list of what is not seen leaves both out. A title accepted today would be refused after piece 8, with no warning. The checklist, "Design system", asks that an accepted limit its user can meet be written in the doc they read.
- **Shown by:** `trial_a.tsv`, "false: names first thing" and "false: turned by verb"; `trial_b.tsv`, "first thing named after". `grep -n 'Before the two words' README.md` finds nothing.
- **Fix:** 4 to 5 lines in `README.md`. "Before the two words name only the thing that the difference is of, after them only the first thing. Nothing checks this yet, nor a verb that turns the words round, as `saves [more|less] time`: read the title once with each word." Add it to the list of what is not seen.
- **Gravity:** important, by "a doc outside `.ai-docs/` out of line".
- **Sure:** reproduced; the doc gap is verified.
- **Refuted by:** a line of `README.md` that says either thing.

### 3. The refusal for a missing unit walks the author into "less ms time"
- **Piece:** 3.
- **Where:** `internal/result/words.go:425-441`, message "write the unit in it as a word: ms".
- **What breaks:** the author of a wait in ms writes three good phrases and forgets `{unit}` in `difference`: "{word} to read a block", "{word} time to read a block", "{word} time to read a block". The right repair is one `{unit}` in `difference`, and then the other two pass as written. The refusal never mentions it. Obeyed, it refuses `difference`, then `percent`, then `whole`, and ends by accepting "{word} ms time to read a block". By the draft of piece 9, the slide then says "34% less ms time to read a block with monados than with disko default: 25, not 38". That is true but not readable.
- **Which doc it makes false:** `.ai-docs/code/internal/result.md:40`, "What to write is true of its place".
- **Shown by:** `trial_a.tsv`, "ms no unit, step 1" to "step 4"; `trial_b.tsv`, "unit placed, percent honest", which is taken.
- **Fix:** 1 line. "write {unit} after the {word} of difference, or the unit as a word: ms". Tried in the copy: every test passes. For a unit that starts with "per", keep today's words, or accept that either repair works. Add a `says` to one case.
- **Gravity:** important. The bad text is accepted in silence, and it is the refusal that produced it.
- **Sure:** reproduced; the final sentence is inferred from the draft.
- **Refuted by:** a refusal along that path that names `{unit}`.

### 4. A unit with a figure gets two refusals that contradict each other
- **Piece:** 3.
- **Where:** `words.go`, `checkFigures` (it holds the figures of the measure alone) against `checkUnit`.
- **What breaks:** the unit is "per 1000 requests".
  - `whole` = "{word} failures per 1000 requests" is refused: "1000: leave it out, or write it in the measure too".
  - Leave it out, and it is refused again: "write the unit in it as a word: per 1000 requests".
  - The way out is the second half of the first message, or `{unit}` in `difference`. A figure of the result's own unit is not one "that the result does not hold", which is how `README.md` opens that rule.
- **Shown by:** `trial_a.tsv`, the two "per 1000" rows.
- **Fix:** add the unit to the texts whose figures are held, 1 to 2 lines, with one case in `taken.jsonl` and two words in `README.md`. Not tried.
- **Gravity:** minor. **Sure:** reproduced.
- **Refuted by:** a reason why a figure of the unit must not stand in a phrase.

### 5. A pair refused for an unknown unit does not say that the unit is the reason
- **Piece:** 3.
- **Where:** `words.go`, the last `refuse` of `checkTitle`.
- **What breaks:** with the unit "sec" or "ns/op", "[slower|faster]" is refused with "'slower' would be said of a higher Boot, and 'faster' of a lower: write one of more|less, …". The words were the right way round. The cause is that the contract does not know "sec", where "s" would pass. The two sister messages do name the unit: "the contract knows no time in …" and "write, of MiB/s, one of …". The title is checked first, so the author never reaches them.
- **Shown by:** `trial_a.tsv`, "sec" and "ns/op".
- **Fix:** 1 line, "write, of sec, one of …". `TestReadmeListsThePairsThatATitleTakes` looks for the suffix ": write one of ", so it changes too.
- **Gravity:** minor. **Sure:** reproduced.
- **Refuted by:** a message on that path that names the unit.

### 6. A time over a time counts as a rate, so more downtime is "faster"
- **Piece:** 3.
- **Where:** the `rate` definition of the schema, and `rates` in `words.go`: they read only what stands after "per" or "/".
- **What breaks:** "min per month" of downtime, 10 against 40, less is better. "monados comes back [faster|slower]" is taken by both, and would say "faster" of the 40. The honest "monados is down for [more|less] time" is refused: "the contract knows no time in min per month".
- **On the decision:** ADR 0118 decided "any unit over or per one of those times", and closed the round on words. So this is new evidence for a limit, not a request for one more list. No published result has such a unit.
- **Shown by:** `trial_c.tsv`, "downtime faster, title only"; `trial_a.tsv`, "downtime honest".
- **Fix:** one sentence among the limits: `README.md`, where it says what a rate is, or the open points of `results.md`. 1 to 2 lines.
- **Gravity:** minor. **Sure:** reproduced.
- **Refuted by:** a doc that already names the case.

**Cost of the fixes:** about 15 lines of code and schema, plus cases and prose. Finding 1 touches both pieces. If only one commit is to change, put the bracket rule in piece 3, where `unclear` enters; the advice of piece 4 is then safe.

## Runner-up
The strongest option not chosen is to drop `holds` until piece 8, when the reading can check what a title names. No false title could then be accepted in between. It loses because nothing draws a result yet, so the gap reaches nobody; finding 2 closes it with words.

## Right as it is
- **Scope:** piece 3 brings the words and the title, piece 4 the three kinds. The trend is absent and said to be so. I found nothing extra.
- **Schema and reader, kind by kind:** the members asked for and taken, what each thing holds and how many things there are agree between `shapes()` and the schema's records. In my 60 or so inputs they parted only on the rules that `README.md` names: a figure, a missing unit, and unequal runs of a pair.
- **Honest results pass.** I wrote by hand, from monados measures: boot in s, space in MiB, fragments, 4 KiB reads per second, and CPU seconds. I made up a share of the processor and a battery life in h. All had `title` and `words`, and all were taken. So were an outcome (title and phrase), a pair (phrase) and an answer; those kinds have no `words`, and pairs and answers no `title`.
- **A rate left out of the slide:** with `{unit}` in `difference`, `whole` may omit "per second". I took this for a hole, but the draft then prints the unit beside each value.
- **Pairs typed the wrong way round** are refused for a time and for a rate, with the right list.
- **An outcome whose runs make no two groups** is taken by both. `README.md` says the schema does not see it, and piece 5 is to refuse it.
- **Honest texts refused as already decided:** "of the time the processor sleeps" and "failure rate" of `%`. The design names this limit, and the message is clear.
- **Door:** one-way only from 1.0.0. The user's confirmation, the title of one thing included, is an open point of `data.md`. Nothing keeps data, starts or deploys, so those sections of the checklist have no subject here.
- **Changelog, overview and `data.md`** match the four kinds.
- **The author's reports:** what I checked holds. The unit tests are green in the copy, and the drafts do what the reports say on the points I read. Their own "not verified: how a person takes the messages" is where findings 1, 3, 4 and 5 lie.

## Not checked
- Piece 3 built and tested alone at `af0f5f1a`.
- The author's fault counts (1,131 and 540) and line counts (1,071 and 725).
- The lint and the fast checks; the schema in Ajv, VS Code or Python.
- The drafts of 4b to 10 laid over this work; I read only the parts of 7, 8 and 9 that print a title or a phrase.
- ADRs 0011, 0023, 0110, 0111, 0114, 0115, 0116 and 0119 whole: I read 0118 whole, and searched 0110 to 0119 and 0109 only for outcomes.
- The other half of the checklist.

The worktree is unchanged: `git status --short` was empty at the end.
`````

## Brief B

`````text
You are critic B of a code change of the project Armorer, the design system in the folder `armorer/` of the repository. Work from the git worktree `~/Dev/monad/.claude/worktrees/result-contract`, branch `feat/add-three-more-kinds-of-a-result`. Doc paths below are relative to `armorer/`.

The question: "Find what is wrong. Each finding with evidence anyone can rerun."

THE WORK: two commits over `68d898e4` of main, each to become one pull request, squashed, in this order.
- Piece 3, `af0f5f1a`, "hold the words of a result to its unit": the sentences that a person writes for a slide, a sheet and a cover (`title`, `words`), and the rules that decide which words may compare by the unit of the result. `git show af0f5f1a -- armorer/results armorer/internal armorer/README.md armorer/CHANGELOG.md armorer/.ai-docs/code armorer/.ai-docs/topics`.
- Piece 4, `cdf08866`, "add three more kinds of a result": the kinds `outcomes`, `pairs` and `answers`, in the schema and in the reader. `git show cdf08866 -- armorer/results armorer/internal armorer/README.md armorer/CHANGELOG.md armorer/.ai-docs/code armorer/.ai-docs/topics`.
Pieces 1 and 2, the first kind and its reader, are in main and reviewed already: they are the base, not the work to judge.

WHAT WAS AGREED: increments 3 and 4 of the section "Plan" of `.ai-docs/reports/designs/2026-12-24-result-contract-2.md` (its Goals, Non-goals and Choices say why). Increment 4 was cut in two by the owner's delegate: the trend, a fifth kind, comes later as piece 4b and is not missing here. Does the change do what was agreed, no less and no more? The design and its choices are decided: attack them only with new evidence. So are: the size of each piece; that a title which compares (`holds`) is refused where there is one thing, with words that say to write `unclear`. What each later piece must take is in `.ai-docs/code/results.md`, "The lines of each piece".

READ FIRST: `CLAUDE.md`, `.ai-docs/principles.md`, `.ai-docs/README.md`, `.ai-docs/critique.md`, `.claude/skills/revisiona/checklist.md`, "Design characteristics" of `README.md`.

YOUR BAR: `.ai-docs/principles.md`; the "Scale of gravity" of the checklist, whose words you use for each gravity; the ADRs in force of the paths touched (register `.ai-docs/decisions/README.md`; among them 0011, 0023, 0110, 0111, 0114, 0115, 0116, 0118, 0119); and these sections of the checklist, the second half by its table "The two halves": "Services", "Security", "Dependencies and cost", "Tests", "What is seen". Another critic has the other half (reversibility, configuration, state, deployment, design system): do not spend time there.

Read the tests as their enemy. Does each test prove what its name says? Which can pass having tried nothing, or for another reason than its name? Which copies what it judges, or fails at a harmless rewording, or panics and hides the others? Which case of `results/testdata/refused.jsonl` is refused for another reason than the one it says? What does no test see: read `.ai-docs/code/results.md` and `.ai-docs/code/internal/result.md`, "What no test holds", and look for what they do not name. The same rule is written twice, in the schema and in the reader: look for a fault made in both at once, as an author who misunderstood the rule would make it, that leaves every test green; and for a rule that holds in one kind or one place of a text and is lost in another.

Then the reader itself (`internal/result/`), as a person who wants to break it: hostile or huge input (depth, size, many marks in a sentence, repeated members, numbers at the edge of what is written and of what is rounded, letters that look alike, unusual Unicode, invalid UTF-8), a panic, a slow pattern, a refusal that names the wrong place or tells the person to write something that is then refused too, an error that hides another. Find where the schema and the reader disagree on an input that no case names; a small loop of your own over odd values, that ends within seconds, is welcome. Check each standard-library function against `go doc` of the pinned version, and the validator `github.com/google/jsonschema-go` as `go.mod` pins it. Is each pattern of the schema valid and of the same meaning in ECMA 262, which a user of the schema has, and in RE2, which the tests have?

The reports `.ai-docs/reports/reviews/2026-12-25-implementation-result-words.md` and `.ai-docs/reports/reviews/2026-12-25-implementation-result-kinds.md`, with their folders, are the author's own account. Open them only after your own findings are written, to check whether what they claim is true; say in your reply that you did so and when.

RULES. Change nothing in the worktree: no write, no commit, no checkout, no stash there. For trials make your own copy, by `git archive cdf08866 armorer | tar -x -C <dir>`, under `~/.claude/jobs/4c8f8c6a/tmp/p5/b` (it exists, empty); one copy reused, `af0f5f1a` beside it if you need piece 3 alone. The machine is shared and has stopped twice for memory: one command at a time, nothing in parallel, and EVERY trial, loop or test starts with a cap, word for word: `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 nice -n 15 <command>`; exit 137 or 124 means the input broke it, not to try again. Only the quick unit tests of `./internal/result` and `./results`, from `armorer/` of the copy: `GOMAXPROCS=3 GOCACHE=~/.claude/jobs/4c8f8c6a/tmp/gocache <the cap> ~/.local/share/mise/installs/go/1.27.5/bin/go test -count=1 -p 2 -timeout 60s ./internal/result ./results`; never a long or a fuzz test. In a copy use `/usr/bin/python3 -B -I`, since the python of mise refuses to start there. No `WebFetch`, no agent of your own. Never read `../assets/`. Never open `apca-w3` or anything of `Myndex/SAPC-APCA`. A file key of Figma that you meet is never repeated in your reply.

REPLY with: the findings, the most serious first, each with its number, the piece it belongs to (3 or 4), `file:line`, what breaks in practice and for whom, the command or the source that shows it, the fix you would make with the lines it costs (a piece has a limit of about 1,000 lines to read; piece 3 stands at 1,071, accepted, piece 4 at 725), its gravity by the "Scale of gravity", how sure you are (verified, reproduced, inferred), and what would refute it; then what is right as it is, in a few lines; then what you did not check. No finding for its own sake.
`````

## Reply B

`````text
- Given: the brief, commits `af0f5f1a` (piece 3) and `cdf08866` (piece 4), and the bar. Not given: any verdict of the author. The brief says which choices are decided, and I left those alone.
- I opened the author's two reports, their `critique.md` and `faults.txt` only after every finding below had been found and run. Afterwards I ran one corrected fixture (finding 2) and the trial fix of finding 1.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback.
- The worktree is untouched: `git status` is clean and HEAD is `cdf08866`. All trials ran under the cap in `~/.claude/jobs/4c8f8c6a/tmp/p5/b/c`. That copy is restored, and the scripts are in `~/.claude/jobs/4c8f8c6a/tmp/p5/b/p`: `mut.py` (faults), `fix.py` (trial fix of finding 1), `probe_test.go.txt` (inputs), `js.cjs` (patterns in JavaScript).
- To rerun the inputs: copy `probe_test.go.txt` to `results/probe_test.go`, then `go test -run TestProbe -v ./results`. `!!` marks where the schema and the reader disagree.

**Verdict by the scale: ready with fixes.** Nothing blocking, three important findings, five minor.

## Findings

| # | Piece | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | 3, made likely by 4 | Marks that the data should fill pass in texts where nothing fills them | important | below | reproduced | a test or a written limit that names it, or a later draft that fills or refuses it |
| 2 | 4 | Three cases of `refused.jsonl` are refused by the schema for another reason than their name | important | below | reproduced | one of the three mutants failing on the tests as committed |
| 3 | 3 | Four rules of the reader can be lost with every test green | important | below | reproduced | a test that fails on one of the four |
| 4 | 3 | The reader takes title pairs that the schema refuses | minor | below | reproduced | the schema taking them |
| 5 | 3 | For some honest units, two refusals send the person round in a circle | minor | below | reproduced | a message in the circle that names the way out |
| 6 | 3 | A unit called `word` is found inside `{word}` | minor | below | reproduced | the reader refusing it |
| 7 | 3 | The figure check is quadratic | minor | below | reproduced | linear timings |
| 8 | 3 | A unit with an apostrophe can never be typed in a phrase | minor | below | reproduced | the reader taking it |

### 1. A pair or a place is printed as it was typed (`words.go:275-290`; `result.schema.json`, `title.unclear` and `phrase`)

The schema and the reader both take all of these:
- `title.unclear` = `monados is [slower|faster]`
- `title.unclear` = `monados is {word} {unit}`
- `title.unclear` of the outcome `moves` = `the silence [grew|shrank]`
- `phrase` = `in the {word} [grew|shrank]`
- `title.holds` = `{word} [slower|faster]`

**What breaks, and for whom.** The reader of a slide or a page would see the brackets or braces.
- The draft of piece 8 returns the text raw: `8-image.diff`, `case !holds: return title.Unclear, nil`. The draft of piece 7 prints `result.Phrase` raw.
- Piece 4 leads a person straight into it. For an outcome or for one thing, the refusal says "write unclear in its place". Whoever moves the same sentence there, pair included, is accepted.
- ADR 0118 lists "a misspelt place, `{unt}`, is printed" among its three reasons to close the contract, and decides "there is no other place to fill".

This is the same omission in both halves, so the agreement test cannot see it. "The round on words is closed" does not cover it, because this is a mark of the contract and not a word. The open point in `topics/design/data.md` on `unclear` is about whether the prose is true, and does not name it either.

**Fix, tried.**
- Refuse `[ ] { }` in `unclear` and in `phrase`, and `{ }` in `holds`, as `ErrPlace`, in both halves.
- With it every existing test stays green, the signed titles included, and the five inputs are refused.
- About 14 lines of schema and 17 of reader, plus five cases.
- `when` and the conditions take `{word}` too (tried on `when`). The same line of schema would serve them.

### 2. "the words of pairs", "the words of an outcome", "the words of answers" (`results/testdata/refused.jsonl`)

- Their value has `"verb": "is"` and `"ways": ["less","more"]`, which `definitions/words` refuses by itself.
- So I added `"words": {"$ref": "#/definitions/words"}` to the record `pairs`, then `outcomes`, then `answers`, in the schema alone. **All three survive the whole suite.**
- The schema would then take a member that the reader refuses. A person whose editor shows the file as valid meets the refusal only in the program. `TestSchemaAndReaderAgreeOnEveryBrokenMember` cannot see it, since it breaks only members that an example already has.
- `code/results.md`, "To add a kind", relies on these cases for exactly this.

**Fix, tried: no line more, three values changed.** Use a value that `words` takes:

`{"difference":"{word} {unit} of silence","percent":"{word} silence","verb":"there is","ways":["low","high"],"whole":"{word} ms of silence","words":["less","more"]}`

- The three mutants then fail, each on its own case, and the clean schema passes.
- Keep `low, high`. With `short, long` the `answers` mutant still survives, because a result with no unit falls into the `then` of the rate.

### 3. Rules of the reader that no test holds

Each fault was planted alone in `internal/result/words.go`, and the suite stayed green:

| Fault | What it breaks |
| --- | --- |
| line 57: `['’]` becomes `[']` | the "s" of "the clock’s hand", with the curly apostrophe that people print, counts as the unit `s`. The one case has the straight apostrophe |
| line 168: a title takes the figures of the `short` condition alone | an honest title with a figure of the `long` form is refused |
| line 172: a title takes the figures of `name` alone | the same, for `short` and `said` |
| line 504: `rate()` asks for a time after "per " | a unit "per file" must then stand in all three phrases, where `README.md` says "of a unit that starts with per, `whole` alone does". Only "per second" is tried |

- "What no test holds" names none of these. Its "what stands in place of … an apostrophe" is about the replacement letter, not about which apostrophes are found.
- **Fix:** one line in `refused.jsonl` and four in `taken.jsonl`: 0 lines to read, 5 of data.

### 4. Letters that fold to ASCII, in a title pair (`words.go:320`)

- `strings.ToLower` turns `İ` (U+0130) into `i` and the Kelvin sign (U+212A) into `k`. So `[hİgher|lower]` and `[grew|shranK]`, with a Kelvin sign as its last letter, are taken by the reader and refused by the schema.
- This is the wrong direction: the docs list only what the reader refuses and the schema does not. `internal/result.md` says that the two were compared with each character of Unicode "before, inside and after a word", and "said the same". For the pairs that is not so.
- **Fix, tried on the suite:** lower the ASCII letters alone, about 6 lines, and two cases.
- A second difference that the lists do not name, harmless: `digits` of `2.00000000000000000001` is taken by the schema, which rounds, and refused by the reader.

### 5. Refusals that send a person in a circle (`words.go:235`, `:440`, `:518`, `:531`)

| Unit | Typed in the phrases | Left out |
| --- | --- | --- |
| `seconds per file` | "say what was measured without it: the contract knows no time in seconds per file" | "write the unit in it as a word: seconds per file" |
| `hours per week` | the same, for "hours" | the same |
| `half pages` | "/words/difference has "half": say what was measured, with no word that compares or counts" | the same |
| `L/100 km` | "/words/difference has "100": leave it out, or write it in the measure too" | the same. Here the first message does give a way out |

- The way out is `{unit}` in `difference`, which I tried on `seconds per file`: it is taken. No message says so.
- It breaks P1, the line the author himself proposes: "What a refusal tells to write is … taken."
- **Fix:** at line 441 write "write the unit in it as a word, or {unit} in the difference: …", 1 or 2 lines, and one case with `says`.

### 6. A unit that hides in the place of the word (`words.go:439`)

- With the unit `word` and the three phrases `{word} to read`, both halves take a result that never says its unit, because braces do not join. The unit `words` is refused as it should be.
- It is rare, since the plural is the natural form.
- **Fix:** take `{word}` out before `standing` looks: 1 line and 1 case.

### 7. Time grows with the square of the figures (`words.go:507-525`)

- Many figures in `measure` and in `phrase`: 40 KB take 0.30 s, 80 KB 0.88 s, 160 KB 3.4 s.
- No program calls the reader and the files are the project's own, so nobody meets it today. The same doc does set that standard for depth: "14 s in place of 2 ms".
- **Fix:** a set in place of `slices.Contains`, about 4 lines.

### 8. An apostrophe in the unit (`words.go:439`)

- The apostrophes of the phrase become `x`, those of the unit do not. The unit `points d'accès`, typed exactly in the three phrases, is refused with "write the unit in it as a word: points d'accès".
- **Fix:** the same replacement on the unit, 1 line and 1 case.

**Cost of all the fixes:** about 45 lines to read, nearly all in piece 3, which already stands over its limit. If that weighs, 1 and 2 matter most, and 2 and 3 cost no line to read.

## Runner-up

For finding 1, the best case for leaving it: `unclear` is declared prose that a person reads, and a printed bracket is ugly but not false. I do not think it holds, because the contract already refuses a stray bracket in `holds` and a stray brace in `words`.

## Right as it is

- **What was agreed:** within the sections I judged, the kinds, the unit rules, the signed titles and the refusal of `holds` for one thing are there, and nothing more. The trend is rightly absent.
- **ECMA 262 and RE2:** all 22 patterns compile in Node 22 with the flag `u`. I ran them on 14 seed texts with each character up to U+33FF, and 18 beyond, before, after and between. 21 give the same answers. The one that differs does so on 9 strings, a count that fits `%.|.%` in `unit` with the line ends that `.` leaves out in JavaScript (inferred). `line` refuses those characters anyway.
- **Alternation of the title pairs, "a title compares once", `than`, brackets around the pair:** the two halves agree on every other input I tried.
- **Hostile input:** the committed suite refuses invalid UTF-8, repeated members and cut files. The search for the unit stayed linear in what I tried, 53 ms at 160 KB. No panic in any trial.
- **The share pattern in `unit`,** a second copy of its letters: I took out a hyphen, then the accents, and a test failed each time.
- **Services, Dependencies, What is seen:** nothing listens, no dependency joins, nothing is drawn.
- **The author's reports:** the claims I could compare with my runs hold, but for two sentences. "A member that the schema and the reader both take by mistake is seen by those alone" is true of both together, not of the schema alone (finding 2). The comparison with each character of Unicode is not true of the pairs (finding 4).

## Not checked

- The 1,131 and 540 seeded faults were not run again, nor the lint, the fast checks or any long test.
- Ajv, the JSON service of VS Code and `jsonschema` of Python were not run on the schema.
- The source of `jsonschema-go` v0.4.4 was not read. I used it only as the judge of the tests, with no rule switched off in a copy. `go doc` was read for `strings.ToLower` and `utf8.DecodeRuneInString` alone.
- Of the ADRs named I read 0118 whole. In 0110, 0111, 0114, 0115, 0116 and 0119 I only searched for the rules on brackets and braces.
- Piece 3 was not run alone. Findings on it were reproduced on `cdf08866`, which contains it.
- The drafts of pieces 5 to 10 were searched for how they print `phrase` and `unclear`, not run.
- The other critic's sections.
`````
