<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The critique of the implementation of the contract of a result, 2026-12-25

A part of `.ai-docs/reports/reviews/2026-12-25-implementation-result-contract.md`: the briefs and
the replies, word for word, with the home folder written `~`. The verdicts are there.

## The critic of the cut in ten

### Brief

````text
You read a piece of work of the project Armorer with an empty context. The worktree is `~/Dev/monad/.claude/worktrees/result-contract`, branch `worktree-result-contract`; the project is its folder `armorer/`. Doc paths below are relative to `armorer/`.

Read first, whole: `CLAUDE.md`, `.ai-docs/principles.md`, `.ai-docs/critique.md`, `.claude/skills/revisiona/checklist.md`. They are the bar.

The work: a plan that cuts one change into ten pull requests.
- The section "Plan" (with "Open points" and "What differs from the signed reading") of `.ai-docs/reports/designs/2026-12-24-result-contract-2.md`. The rest of that report is context, already read by others: do not review the design again, nor its choices.
- The ten diffs, `.ai-docs/reports/designs/2026-12-24-result-contract-2/source/<n>-<name>.diff`, and the `README.md` beside them. Their base is the commit `457e62c7` (`git apply` from the root of the monorepo, in order).
- Pull request 1 as it was then written: the commit `908ff892` on this branch (`git show 908ff892`). It differs from `1-shape.diff`.

What was asked of the cut, by the session that answers for the user: at most 1,000 changed lines to read in a pull request, tests included; docs (`.ai-docs`, README, CHANGELOG), generated files and pure data are counted apart; code and tests are never parted; a piece that loses its sense when cut stays whole; no more pieces than needed. Main accepts one pull request at a time, squashed.

The question, and the only one: does some piece of the cut not stand on its own? Find what is wrong. Each finding with evidence anyone can rerun. A piece stands on its own when, with only the pieces before it merged: it builds, its tests pass, it brings one idea that can be read and reverted; what it brings is held by a test in it, or the plan says what is not and until when; nothing it writes (a description of the schema, a message, a doc comment, a doc) says or promises what only a later piece makes true, unless it says so; nothing in it is dead or unreachable until a later piece without the plan saying it; the text planned for its pull request tells a reader what is true at that point. Check the counts of lines of the plan too, and whether the documents planned for each piece match what the piece changes.

Rules. Change nothing in the worktree: no write, no commit, no checkout there. For trials make your own copy, by `git archive`, under `~/.claude/jobs/4c8f8c6a/tmp/impl/critic` (it exists, empty); one copy reused, not ten. The machine is shared: one command at a time, only quick unit tests of the packages `./results` and `./internal/result` in `armorer/`, never a long or a fuzz test. Go is `~/.local/share/mise/installs/go/1.27.5/bin/go`, always with `GOCACHE=~/.claude/jobs/4c8f8c6a/tmp/gocache`; in a copy use `/usr/bin/python3 -I`, since the one of mise refuses to start there. No `WebFetch`, no agent of your own. Never read `../assets/`. Never open `apca-w3` or anything of `Myndex/SAPC-APCA`. Any file key of Figma you meet is never repeated in your reply.

Reply with: the findings, the most serious first, each with the number of the piece, `file:line` in the diff or in the plan, what breaks and for whom, the command that shows it, its gravity by the "Scale of gravity" of the checklist, and how sure you are (verified, reproduced, inferred); then, piece by piece from 1 to 10, one line on whether it stands on its own; then what you did not check. If nothing is wrong, say it in one line.
````

### Reply

````text
- First line: I was given the plan section, the ten diffs with their README, the commit `908ff892` and the bar. I was not given the design's critique, and did not review the design's choices. The plan's own claim of readiness was ignored.
- Tools: Read, Bash, WebSearch, SubagentHandback. I used only Bash. My copy is `~/.claude/jobs/4c8f8c6a/tmp/impl/critic`, a scratch git repo. The worktree is clean, still at `908ff892`.

**Short answer.** On the drafts as written, all ten build, vet and pass their tests in order. On pull request 1 as really committed, piece 2 fails, and so does every piece after it until the cause is fixed. Pieces 2 to 7 also carry smaller promises, dead code or untested paths that the plan does not name.

Paths below are relative to `~/Dev/monad/.claude/worktrees/result-contract/armorer/`. `PLAN` is `.ai-docs/reports/designs/2026-12-24-result-contract-2.md`, and `N-*.diff` is in the folder `source/` beside it. My copy has one commit per diff: `46d8192` is piece 2, then `1c0b681`, `435effb`, `53c8090`, `afec53c`, `6a0f17f`, `f47b564`, `b7e7be9`, `f13baff`.

| # | Piece | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | 2, caused by 1 as committed | **Piece 2 is red on the real pull request 1.** `908ff892` added two cases with the wrong name: "a least under 1e-12" and "a share under 1e-12" want `rule`, and the reader of piece 2 answers `number`. No test of piece 1 reads `want`, `field` or `says`. `.ai-docs/code/results.md` says so; the plan and the text of pull request 1 do not. The author of 2 meets a red check caused by 1. Fix: `"want": "number"` on those two lines before 1 merges, and say in its text that `want` is unread until 2. | blocking (a check fails) | `results/testdata/refused.jsonl:39-40`. Lay `908ff892`, then `git apply 2-reader.diff`, then `go test ./results`: `--- FAIL: TestReaderRefusesByName … /rule/least has "9.9e-13" … want result: a rule that asks nothing`, and the same for `/rule/percent`. It still fails after each of 3 to 10. My script: `bash <copy>/.git/onhead.sh`. All nine later diffs do apply cleanly. | reproduced | a green `go test ./results` with `908ff892` and `2-reader.diff` |
| 2 | 5 (and 6) | **The whole path of pairs enters in 5 with no test, until 7.** The plan discloses one fault, "pairs written as none", as seen with 7. It does not say that nothing about pairs is held. The text of 5, "The listed cases hold each verdict here", reads as if all were held. In 5 no listed case is a pair, so `differences()`, the `Pairs` case of `groups()` and of `hides()` never run. In 6 they run on random results, but nothing compares them. Fix: two rows of `verdicts.jsonl` with the levels of a pair (data, counted apart), or say it at `PLAN:356` and `PLAN:381`. | important (test missing at the level that would catch it) | `5-verdicts.diff:460`. Turn `between(first[index], second[index])` round in `judge.go`. At `53c8090` and `afec53c` both packages pass; at `6a0f17f` `TestReadingSaysWhatIsListed` and `FuzzEveryWordIsTrue` fail. Script: `<copy>/.git/mut.sh`. | reproduced | a test of 5 or 6 that fails on that fault |
| 3 | 4 | **The published schema says something is refused, and nothing refuses it, in 4 or in any of the ten.** `claims.most`: "The first series is said to change most: refused when another changes more." The reader takes `most: true` with each of the four series of the example first in turn, and no code ever selects the field `Most`. `PLAN:54` puts the verdict of a trend in increment 7 of the foundations, but neither the schema nor the text of 4 says so; that text says "The contract is whole". Whoever writes a trend is told of a check that is not there. | important | `4-kinds.diff:855`. `grep -rn '\.Most\b' internal/result results` at `f13baff` is empty. A throw-away test over `ice` at `435effb` prints `<nil>` for March, June, September and December. | reproduced | a refusal of a false `most` in any of the ten |
| 4 | 7 | **Code that nothing can reach until 8.** In 7, `count()` is called only by `sayPairs`. So its branches for outcomes and for things, and all of `even()`, are unreachable; the foot of 8 is their first caller. The plan says only that 8 brings "the rest" of `foot.go`. Principle 5 allows no dead code. Fix: move those branches and `even()` to 8. It has room: 895 lines. | important (by the letter of the scale it breaks principle 5; nothing misbehaves) | `7-sentence.diff:25` and `:44`. At `6a0f17f`, a `panic` in each of the three branches leaves both packages green. Coverage shows `foot.go:28-45` never run. | reproduced | a caller of `count()` in 7 for another kind |
| 5 | 3 | **3 narrows and widens the published shape, and no changelog line is planned.** It adds `title` and `words`, and refuses phrases that 1 took. `PLAN:367` plans the changelog for 1 and 4 only. The README of 1 promises "The shape may still change, with its line in the changelog", and `CLAUDE.md` says the changelog holds every change to the contract. | important (a doc outside `.ai-docs/` out of line) | `PLAN:367`; `README.md:325-326`; `3-words.diff` on `result.schema.json`, +435 lines | verified | a row of the plan that gives 3 its line |
| 6 | 2 onwards | **Two shipped docs go stale, with no row that updates them.** `README.md:325` and `CHANGELOG.md:73` say "Nothing in Armorer reads a result yet". Piece 2 brings the program that reads one, and 10 reads the published results. The plan's docs for 2 are both in `.ai-docs/`. | important (same rule); inferred that a reader takes "reads" so, since until the end only tests call it | the two lines against `PLAN:367-369` | verified / inferred | a planned edit, or the sentence written as "nothing but its tests" |
| 7 | 2, 3, 4 | **The package comment and a message promise the code of 5 to 9.** In 2: "Package result reads a result…, judges its difference by the rule of its study, and writes every word that is said of it". Judging comes with 5, and words come with 5 to 9. The refusal says "the reading adds each word that compares", and nothing adds one yet. The plan does not say it. Fix: the comment says "reads" in 2 and grows with 5 and 7. | important by the line "a doc outside `.ai-docs/` out of line", at its light end | `2-reader.diff:12` and `:671` | verified | a `Judge` or a writer of words in 2 |
| 8 | 2 | **The text planned for 2 is false at that point.** It tells "Rows 1 and 2", and row 1 says "no figure of its own". In 2 both sides take a phrase with a figure, and one with "time" over `%`. The plan knows it (`PLAN:356`), and the text of 3 says so afterwards; the text of 2 does not. Rows 1 and 2 are also already in force in the schema of 1, whose text is silent on them. | minor | `PLAN:378`, `:405`. At `46d8192`, "in the time to read 9 files" with the unit `%`: `schema=<nil> reader=<nil>` | reproduced | a refusal of it in 2 |
| 9 | 1 | **The numbers of 1 are stale.** The commit adds `text_test.go` (160 lines), 10 refusals and 17 right texts. It is 998 to read and 357 of data, not 838 and 330; 108 and 47 cases, not 98 and 30. The planned text would state the old numbers. So would `PLAN:329`, the table of tests and the drafts' README; the total of 8,480 grows by 160. It is still under 1,000, by two lines, so any code fix to 1 breaks the limit. The fix of finding 1 is data. | minor | `git show 908ff892 --numstat`; `PLAN:329`, `:377`, `:342` | verified | – |
| 10 | 1 | **Schema descriptions say more than 1 does.** `phrase`: "No figure that the measure does not hold". `unit`: "It says whether a higher value takes longer, is faster…". The top: "What a comparison, a trend… are given", with one kind only. `.ai-docs/code/results.md` admits the first two as an open point. The schema and the README, which a writer of results reads, do not. The title "add the contract of a result" also covers one kind of five. | minor | `1-shape.diff:138`, `:382`, `:399` | verified | – |
| 11 | 5, 6, 8 | **Smaller things that wait for a later piece, not named in the plan.** In 5, `verdict.share` is only a step to `number` until 9, `verdict.left` and `verdict.by` are written and never read until 7, and the comments speak of "a piece" (8) and "a sentence" (7). In 6, `givenTitle`, `givenWords` and most text fields of `given` are decoded and never read, and `FuzzEveryWordIsTrue` "reads each sentence of a random result" when there are only claims. In 8, `Piece.Zero` is public and never filled until 9. | minor | `5-verdicts.diff:45`, `:383-385`; `6-general-test.diff:696-699`, `:717`; `8-image.diff:40`. `grep` in the files of 6 for `.Words`, `.Title`, `.Phrase`, `.Better` gives 0. | verified | – |
| 12 | 5 to 10 | **The refusal of a trend by `Judge` has no test in any of the ten,** though `PLAN:54` relies on it ("the reading refuses them by name"). | minor (one row of `verdicts.jsonl` closes it) | `5-verdicts.diff:494`. At `f13baff`, `ErrWords` replaced by `ErrGroups` there: both packages pass | reproduced | a test that names it |
| 13 | 4 to 10 | **Other docs with no row.** `README.md` must list the five kinds after `kind` in 4, or the committed `TestDocsNameEachKindOfAResult` fails; the plan says only "the four series". From 10, the rows of `results/` in `CLAUDE.md`, `AGENTS.md` and `overview.md` lack the register of monados. ADRs 0110, 0111, 0114, 0115, 0116 and 0119 say "None in the project yet" under Confirmation, and no row updates them, though these pieces bring their tests. `topics/design/data.md` now says "two parts are built", and only 4 revisits it. | minor (CI catches the first) | `PLAN:362-373`. The first is reproduced by `onhead.sh`: `README.md gives the kinds [things], want [things outcomes pairs trend answers]`. The ADRs: `grep -A2 '^## Confirmation'` | reproduced / verified | – |

**Runner-up: nine pieces, with 5 and 6 merged.** The strongest reason is that 5 ships arithmetic whose pairs nothing checks. It loses on the limit: 920 + 953 = 1,873 lines. Two rows of data fix finding 2 without it. The cut of ten is sound; no boundary needs to move except the few lines of finding 4.

**Piece by piece**

1. Stands alone: green, and its own docs are honest. It carries the two wrong `want` that break 2 (1), and stale numbers (9, 10).
2. Does not stand on the real 1: red (1). On the draft of 1 it is green, with a comment, a message and a text that promise later pieces (6, 7, 8).
3. Stands in code and tests, and its text says what it closes. It lacks its changelog line (5).
4. Stands in code and tests; one description promises a refusal that never comes (3).
5. Builds and is green, but does not hold what it brings on pairs (2).
6. Stands as tests alone, and its text says so. Some of its structures wait for 7 to 9 (11).
7. Stands, but for the dead branches of `count()` and `even()` (4).
8. Stands; only `Piece.Zero` waits for 9 (11).
9. Stands; I found nothing of its own.
10. Stands; only the rows of its docs are short (13).

**Right as it is**

- `go vet` and `go test` of the two packages pass after each of the ten drafts on `457e62c7`.
- The table of lines is exact for all ten drafts, read and apart, taken-away lines included. So are the total of 8,480, the 1,366 of the schema and the 1,838 with its tests.
- No piece passes 1,000 lines. 3 (985) and 9 (993) have almost no room. The fixes of the open points 22 and 23 go to 8, which has 105, and to data in 3.
- The table of faults adds up: 161 planted, 146 seen in their own piece, 15 later or never. It agrees with the rows of `faults.by-step.txt` I read.
- The gap of the phrases until 3 is real, and the plan says it.

**Not checked**

- The lint of the module and `task check`, on any piece.
- The 161 faults: I did not run them again, only added up their table.
- Whether the ten end byte for byte in the files of the first six, and the comparison with the signed reading.
- The values inside `monados.json` and its entries, and the numbers quoted in the text of 10.
- Every line of the data files, and the long run of the general test.
- The revert of a piece from the middle: the plan says they are reverted from the last.
````

## The mutation trial

### Brief

````text
You run a mutation trial on a small piece of work of the project Armorer: you plant small faults, one at a time, and see whether the unit tests notice. You fix nothing.

The worktree is `~/Dev/monad/.claude/worktrees/result-contract`, the project is its folder `armorer/`, the work is the commit `908ff892` (`git show 908ff892`). Change nothing in the worktree: no write, no commit, no checkout there. Read first, in `armorer/`: `CLAUDE.md`, "Subagents" of `.ai-docs/critique.md`, `.ai-docs/code/results.md`; then `results/result.schema.json`, `results/schema_test.go`, `results/text_test.go` and the lists in `results/testdata/`.

Make one scratch copy with `git archive 908ff892 armorer | tar -x -C ~/.claude/jobs/4c8f8c6a/tmp/impl/mutants` (the folder exists, empty). There make six small faults, one at a time, each undone before the next: a value changed, a condition inverted, an element left out. Choose them as a person could make them by mistake while editing this piece in a year, and where you think the tests are weakest after reading them: in the schema (a member that is no longer asked, a rule that moves to the wrong member, a bound, a pattern), in the helpers of the tests (a check that stops checking), and in the lists of cases (a case that no longer proves what its name says). Each fault must change what a result may say, or what a test proves: a change with no effect at all is no fault.

On each run the unit tests, from `armorer/` of the copy: `GOCACHE=~/.claude/jobs/4c8f8c6a/tmp/gocache ~/.local/share/mise/installs/go/1.27.5/bin/go test -count=1 ./results`, and once at the start with nothing changed, to see it pass. That package holds every test of this work; never a long or a fuzz test. The machine is shared: one command at a time. In the copy use `/usr/bin/python3 -I`, since the python of mise refuses to start there, and check after each edit, with `diff` against the worktree, that the fault is really in the file. No `WebFetch`, no agent of your own. Never read `../assets/`. Never open `apca-w3` or anything of `Myndex/SAPC-APCA`.

Reply with a table: the fault as a before and after, with `file:line`; what a result may now say that it should not, or what is no longer proved; the test that failed with the first line of its message, or "survived". For each survivor add the smallest case or check that would see it, tried in the copy: show that it fails with the fault and passes without. Then say what you did not try.
````

### Reply

````text
## Mutation trial on `908ff892`: six faults, six survivors

With nothing changed, `go test -count=1 ./results` passes (0.8 s). I planted each fault alone, checked it with `diff` against the worktree, and undid it before the next. The worktree is untouched: clean, still at `908ff892`. I chose the faults for where the tests looked weakest, and the schema ones are mostly additions, because "What no test holds" in `.ai-docs/code/results.md` says each existing value was already changed. So six of six is not a survival rate for the whole suite.

| # | Fault, before → after | What a result may now say, or what is no longer proved | Result |
| --- | --- | --- | --- |
| M1 | `results/result.schema.json:313`, `properties` of `things`: nothing → `"$schema": {"description": "The schema that the file follows, for an editor.", "type": "string"}` | A result may name its schema. `README.md:323` and `.ai-docs/code/results.md` both say it may not. More widely, any new optional member that has a description passes: the closed record is only tried with the name `zz`. | survived |
| M2 | `results/result.schema.json:108`, right edge of `judges`: `([^\\w-]\|$)` → `(\\s\|$)` | "faster, zz" and "zz (faster)" pass in a measure, a name, a unit, a reason and the names of a run. The tests only put a space or the end of the text after a word. | survived |
| M3 | `results/result.schema.json:63`, `conditions`: no lower bound → `"minItems": 1` | An honest result that nothing limits is refused, although line 28 says "Empty only when nothing limits it". No example or case has an empty list of conditions. | survived |
| M4 | `results/schema_test.go:411`, `triedOf`: `return len(list)` → `return min(len(list), 1)` | Only the first item of each list is tried, so `code` (only at `card/things/1` and `/2`) is tried nowhere. With the fault, removing `"type": "boolean"` from `code` also passes; without it, `TestSchemaRefusesAValueOfAnotherType` fails with `card/things/1/code is taken with "zz "`. | survived |
| M5 | `results/text_test.go:34`: row `"/measure": true,` → left out | Nothing proves any more that a measure may count. With the fault, `measure` can refuse `claims` instead of `judges`, so "All files, read" (the doc's own example) is refused and all tests pass. With the row, `TestEachTextRefusesTheWordsThatTheDataSays` fails. A new text member with no row is just as silent. | survived |
| M6 | `results/testdata/refused.jsonl:31`, "runs, and a reason why there are none": `"to": "it stopped"` → `"to": "it was slower than the limit"` | The text alone is now enough to refuse the case. With the fault, `thing.oneOf` → `anyOf` (line 210) passes every test, so a thing may hold both runs and a reason. With the original line, that schema change fails on this case. | survived |

## A check for each survivor

I tried each in the copy. Every one passes with no fault planted.

- **M1:** a line in `refused.jsonl`: `{"name": "a result that names its schema", "of": "read", "at": "/$schema", "want": "member", "to": "result.schema.json"}`
  - With the fault: `.../a_result_that_names_its_schema: <nil>, and only the reader refuses it: false`.
- **M2:** two entries in the map at `text_test.go:47-50`: `word + ", zz": refused, "zz (" + word + ")": refused,`
  - With the fault: `"more, zz" in /each/many: <nil>, want it refused: true`.
- **M3:** a line in `taken.jsonl`: `{"name": "a result that nothing limits", "of": "read", "at": "/conditions", "to": []}`
  - With the fault: `a result that nothing limits: ... oneOf: did not validate against any of [...]`.
- **M4:** a small test that every property of the schema's definitions stands at a place the tests try. It also kills M1 without the case above.
  ```go
  tried := make(map[string]bool)
  for _, whole := range examples(t) {
      for _, place := range placesOf("", whole) { tried[path.Base(place)] = true }
  }
  for kind, record := range readSchema(t, contract).Definitions {
      for name := range record.Properties {
          if !tried[name] { t.Errorf("%s of %s is tried at no place", name, kind) }
      }
  }
  ```
  - With M4: `code of thing is tried at no place`. With M1: `$schema of things is tried at no place`.
  - Limits: it compares by last name only, so `short` of a condition and of a thing count as one. It does not look inside `conditions.items`.
- **M5:** before the loop at `text_test.go:42`, ask for a row wherever an example takes the text "zz":
  ```go
  for name, whole := range examples(t) {
      for _, place := range placesOf("", whole) {
          _, there := mayCountAt[regexp.MustCompile(`/\d+`).ReplaceAllString(place, "/0")]
          text := encoded(t, edited(t, example(t, name), strings.Split(place, "/")[1:], "zz"))
          if !there && schema.refuses(text) == nil {
              t.Errorf("%s%s takes a text, and no word is tried there", name, place)
          }
      }
  }
  ```
  - With the fault: `card/measure takes a text, and no word is tried there`. By its logic it also catches a new text member with no row, if an example holds that member; I did not try that.
- **M6:** two options that do different things.
  - **Sees the fault itself:** in `TestSchemaRefusesWhatLeavesTheContract`, with `judges := regexp.MustCompile(readSchema(t, contract).Definitions["judges"].Pattern)`, add `if one.Want != "typed" && one.Want != "choice" && judges.Match(one.To) { t.Errorf(...) }`.
    - With the fault it fails on the case of line 31.
    - It only sees words that compare. A text spoiled another way, such as a space at its end, would still pass.
  - **Keeps the rule proved whatever line 31 says:** a case with no typed text: `{"name": "a reason, and runs beside it", "of": "memory", "at": "/things/0/runs", "want": "count", "to": [1], "field": "/things/0"}`.
    - It passes with M6 alone, and fails once `oneOf` also becomes `anyOf`.
  - **Tried and not enough:** matching each `want` to the validator's keyword (`count` → `oneOf|minItems|maxItems`, and so on). It passes with M6, because the validator reports `oneOf` before it reaches the text. It fails only once the rule is lost too. All of today's refused cases that are not `alone` agree with such a map.

## Seen on the way, not faults

- No case uses `with`, so the loop at `schema_test.go:78-80` runs for nothing. No case has `says` either, though `edit` has the field and the doc names it.
- "than, in a name" (`refused.jsonl:80`) is "Better Than Adventure": "Better" alone refuses it, so the case does not prove "than". The word list in `text_test.go` does.

## What I did not try

- The left edge of `judges`, either edge of `claims`, and the edges of the unit's per cent pattern (line 386). The added entries for M2 also reach `claims`, but I planted no fault there.
- New values in a closed list, such as `better: "neither"` or another `statistic`. By reading, nothing holds the exact lists, only that "higher", "sideways" and "middle" are refused.
- Taken cases that drift from their edge or their name: "the most digits" 4 → 3, "the smallest run" 1e-12 → 1e-11, "a rule of a least alone" with `apart` turned to `true`. By reading, I expect them to survive.
- Other helpers: `recordsOf` with its list branch removed, `partsOf`, and the guards that stop on a repeated name, an unknown member or an edit that changes nothing.
- `want` and `field`, which the doc says no test reads yet.
- `TestDocsNameEachKindOfAResult`, and any linter or `task check` on the proposed checks.

The copy is back to the commit, with my helper scripts beside it, in `~/.claude/jobs/4c8f8c6a/tmp/impl/mutants`.
````
