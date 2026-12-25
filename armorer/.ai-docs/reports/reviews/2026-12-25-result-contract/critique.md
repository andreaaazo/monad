<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of the contract and the reader of a result, 2026-12-25: the critics' briefs and replies

A part of `.ai-docs/reports/reviews/2026-12-25-result-contract.md`, word for word, with the home
folder written `~`. The two commits they read were amended after them: their fixes are inside.

## Brief A

````text
You are critic A of a code change of the project Armorer, the design system in the folder `armorer/` of the repository. Work from the git worktree `~/Dev/monad/.claude/worktrees/result-contract`, branch `worktree-result-contract`. Doc paths below are relative to `armorer/`.

The question: "Find what is wrong. Each finding with evidence anyone can rerun."

THE WORK: two commits, each to become one pull request, squashed, in this order.
- `2ec45164`, "add the contract of a result": a JSON Schema, draft-07, of a measured result (`results/result.schema.json`), its lists of cases and its tests. `git show 2ec45164 -- armorer/results armorer/README.md armorer/CHANGELOG.md armorer/CLAUDE.md armorer/.ai-docs/code armorer/.ai-docs/overview.md armorer/.ai-docs/topics armorer/.ai-docs/decisions`.
- `0f1fa102`, "refuse a broken result by name": the reader in Go of that shape (`internal/result/`), and the tests that hold the two together. `git show 0f1fa102 -- armorer/internal armorer/results armorer/CLAUDE.md armorer/.ai-docs/code armorer/.ai-docs/overview.md armorer/.ai-docs/decisions`.
Read each new file whole. The commits before them on the branch are the design and its reviews, not the work to judge.

WHAT WAS AGREED: increments 1 and 2 of the section "Plan" of `.ai-docs/reports/designs/2026-12-24-result-contract-2.md` (its Goals, Non-goals and Choices say why). Does the change do what was agreed, no less and no more? The design and its choices are decided: attack them only with new evidence. Eight more increments follow; what each must take is in `.ai-docs/code/results.md`, "The lines of each piece".

READ FIRST: `CLAUDE.md`, `.ai-docs/principles.md`, `.ai-docs/README.md`, `.ai-docs/critique.md`, `.claude/skills/revisiona/checklist.md`, "Design characteristics" of `README.md`.

YOUR BAR: `.ai-docs/principles.md`; the "Scale of gravity" of the checklist, whose words you use for each gravity; the ADRs in force of the paths touched (register `.ai-docs/decisions/README.md`; among them 0011, 0023, 0110, 0111, 0114, 0115, 0116, 0118, 0119, the last two new on this branch); and these sections of the checklist, the first half by its table "The two halves": "Reversibility and blast radius", "Configuration and composition", "State and data", "Start and storage", "Deployment and update", "Design system". Another critic has the other half (services, security, dependencies, tests, what is seen): do not spend time there.

THE FIDELITY OF THE DOCS TOO: read the doc of each path first (`.ai-docs/code/results.md`, `.ai-docs/code/internal/result.md`, `.ai-docs/overview.md`, `README.md` "A result as data", `CHANGELOG.md`, the descriptions of the schema, ADR 0118 and its "Confirmation"), write what each says the change does, then find where the schema or the code does otherwise, and which doc of the project the change made false and left alone. The schema is a published interface: read it as a person who must write a result by hand from it and from `README.md` alone, and as a program that will depend on it for years. Take real published results of `../monados/benchmarks/results/*.jsonl` and try to write some by the schema: where does it refuse something honest, or take something false that it says it refuses?

The two reports `.ai-docs/reports/reviews/2026-12-25-implementation-result-contract.md` and `-result-reader.md`, with their folders, are the author's own account. Open them only after your own findings are written, to check whether what they claim is true; say in your reply that you did so and when.

RULES. Change nothing in the worktree: no write, no commit, no checkout there. For trials make your own copy, by `git archive 0f1fa102 armorer`, under `~/.claude/jobs/4c8f8c6a/tmp/rev/a` (it exists, empty); one copy reused. The machine is shared: one command at a time, nothing in parallel, only the quick unit tests of `./internal/result` and `./results`, as `GOMAXPROCS=3 GOCACHE=~/.claude/jobs/4c8f8c6a/tmp/gocache nice -n 15 ~/.local/share/mise/installs/go/1.27.5/bin/go test -p 2 -timeout 60s ./internal/result ./results` from `armorer/` of the copy; never a long or a fuzz test. In a copy use `/usr/bin/python3 -I`, since the python of mise refuses to start there. No `WebFetch`, no agent of your own. Never read `../assets/`. Never open `apca-w3` or anything of `Myndex/SAPC-APCA`. A file key of Figma that you meet is never repeated in your reply.

REPLY with: the findings, the most serious first, each with its number, the commit it belongs to, `file:line`, what breaks in practice and for whom, the command or the source that shows it, the fix you would make with the lines it costs (each commit has a limit of about 1,000 lines to read, and stands at 999 and 991), its gravity by the "Scale of gravity", how sure you are (verified, reproduced, inferred), and what would refute it; then what is right as it is, in a few lines; then what you did not check. No finding for its own sake.
````

## Reply A

````text
- **Given:** commits `2ec45164` and `0f1fa102`, the bar, the design, and the first half of the checklist. No author verdict was in the brief. I opened the two author reports only after the trials behind every finding were done. The only later runs were the check of ADR history in finding 5 and one rerun of python-jsonschema for finding 2.
- **Tools:** Read, Bash, WebSearch, SubagentHandback. I used Bash, and WebSearch once.
- **Result:** nothing blocking. Two important findings and four minor ones.

All paths are under `~/Dev/monad/.claude/worktrees/result-contract/armorer/`.

| # | Commit | Finding | Gravity | Sure |
| --- | --- | --- | --- | --- |
| 1 | `2ec45164` | The pattern of every text is invalid in JavaScript without the `u` flag, so some draft-07 validators reject the whole schema | important | reproduced |
| 2 | `2ec45164` | Honest conditions are refused, and nothing a writer reads says why | important | reproduced |
| 3 | `2ec45164` | The `clock` example uses `least` in the way the schema and ADR 0119 forbid | minor | verified |
| 4 | both | A rate of a share ("%/h") is refused, and the reader advises writing something false | minor | reproduced |
| 5 | `2ec45164` | `results.md` tells later increments to edit ADR sections that the project's own rule freezes | minor | verified |
| 6 | `0f1fa102` | `result.md` says more about refusals than the code does | minor | reproduced |

**1. `results/result.schema.json`, `definitions.line.pattern`**
- **Cause:** the character class holds ranges above U+FFFF (U+1BCA0-1BCA3, U+1D173-1D17A, U+E0000-E0FFF). Without `u`, JavaScript reads them as surrogate halves in descending order.
- **What breaks:** a program that validates with Ajv 6, or with Ajv 8 set to `unicodeRegExp: false`, cannot load the schema at all. Every text uses `line`. The failure is loud, not silent.
- **Evidence:**
  - Node 26.15.1: `new RegExp(line, '')` gives "Range out of order in character class". With `'u'` it is fine.
  - Ajv 6.15.0, default options: "schema is invalid: data.definitions['line'].pattern should match format "regex"".
  - Ajv 8.20.0: default options compile and take all four examples. With `{unicodeRegExp:false}` it fails.
  - With those astral ranges taken out, the pattern compiles in both modes, still refuses U+200B, and takes "Монада".
- **Same family, smaller:** python-jsonschema 4.19.2 takes the unit `"kB\n"`, because Python's `$` matches before a last newline. The schema says a text is on one line.
- **What the docs say:** `.ai-docs/code/results.md:32` considers only Go's regular expressions. Neither `README.md` nor the schema says which engine or flag is needed.
- **Fix, one of two:**
  - Cheapest: one sentence in the `line` description and one in `README.md`: "read the patterns with Unicode on (`u`)". Editing the description in place adds no counted line.
  - Stronger: drop the astral ranges from the schema, leave them to the reader, and mark the three cases (tag, note, shorthand) `alone`. `TestTextRefusesEachCharacterThatNobodySees` then needs about 5 to 10 lines, which commit 1 (999) cannot hold unless something else goes.
- **Refuted by:** a statement that only Unicode-mode validators are supported, in a doc the writer reads.

**2. `results/result.schema.json`, descriptions; `README.md`, "A result as data"**
- **Cause:** `README.md` says "the description of each member says what to write there", and names only "faster", "twice" and "better than" as refused. The schema also refuses "all", "every", "half", "most", "more", "less", "lower" and "double" in a condition, `basis` or `phrase`.
- **What the descriptions say instead:** `conditions/long` says only "As it ends a sentence." `short`, `name`, `said`, `measure`, `missing`, `each/one` and `each/many` do not mention the rule either. `basis` does not name it.
- **What breaks:** a person writing from the README and the schema types a true condition and is refused with no reason. All of these are refused in `/conditions/0/long`:
  - "with all the cores of the processor"
  - "on every core"
  - "with half of the memory in use"
  - "with 4 GiB of memory or more"
  - "at double precision"
- **Also refused:** as a `measure`, "Requests answered in less than 10 ms" and "Double precision multiply". As a `name`, "Beats Studio".
- **What the writer is told:** python-jsonschema prints only "should not be valid under {'$ref': '#/definitions/claims'}". The Go reader does name the word, but it is under `internal/`, so no product can call it.
- **Not disputed:** the closed lists are ADR 0118's. The finding is that they are not told. A limit that a user can meet belongs in the doc they read (checklist, "Design system").
- **Fix:**
  - Lengthen those descriptions in place, for example "As it ends a sentence. No word that compares or counts: more, than, all, half." This adds no counted line.
  - Add one README bullet with the full list and a way out, such as "write '8 of 8 cores', not 'all cores'".
  - In the README bullet on what the schema does not see, add numbers over 40 characters, a zero with an exponent, and a unit starting with a figure of another script. The `run` and `unit` descriptions promise these and the schema takes them.
- **Refuted by:** a public text that lists the counting words. I found none in `README.md`, `CHANGELOG.md` or the member descriptions. Only `definitions.claims` hints at it.

**3. `results/testdata/examples.json:94`**
- **Evidence:** `clock` compares two systems on "Clock one hour ahead" with `"least": 5`. ADR 0119 exists to stop exactly this, and the schema says of `least`: "A limit between two dates is no such rule." The medians are 5.23 and 0.30, so the difference is 4.93, under 5. By its own rule this example would read "not clear", the verdict the ADR calls wrong.
- **What breaks:** these are the only whole results in the repository, so a writer looking for a model copies the forbidden one. The value comes from the agreed draft (`1-shape.diff:959`).
- **Fix:** keep `least`, so the member stays covered, but move it to a result whose study sets one, or give `clock` another measure. No added lines. Run the later drafts again, since they stand on this example.
- **Refuted by:** a study of monados that sets 5 s between two systems.

**4. `definitions.unit`; `internal/result/words.go`, `checkUnit`**
- **Evidence:** the units "%/h", "%/s" and "% per hour" are refused. For "%/h" and "%/s" the reader answers "write % for a share, and what it is a share of in the measure".
- **What breaks:** the drain of a battery is a rate. Following the advice turns "4 %/h" into "4 %", which is false.
- **Fix:** keep the refusal, and change the reader's message in place, for example "…; a rate of a share is not known yet". No added lines. Opening the unit later is a minor version by ADR 0118.
- **Refuted by:** a decision that names "%/h" and accepts that advice. The design names only "% of the CPU" and "percent".

**5. `.ai-docs/code/results.md:100`**
- **Evidence:** the row "each" sends later pieces to rewrite the "Confirmation" of ADRs 0110, 0111, 0114, 0115, 0116 and 0119. `.ai-docs/README.md`, "Order", says: "On the default branch only the status and the `Details:` line of an ADR change." `git ls-tree --name-only main armorer/.ai-docs/decisions/` shows that 0110, 0111, 0114, 0115 and 0116 are already there. The history of `main` holds no commit that replaced a "None in the project yet" line.
- **What breaks:** the next author must break one of the two rules.
- **Not affected:** 0118 and 0119 are new on this branch, so the edit of 0118 is allowed.
- **Fix:** record the confirming test in the doc of the path, or ask the user to widen the rule. One doc line, not counted.
- **Refuted by:** a rule that lets a Confirmation change on the default branch.

**6. `.ai-docs/code/internal/result.md`, "How it works"**
- **Evidence:** it says a refusal comes "in one line, with the measure before it". `Read` adds the measure only after decoding. Refusals for a null, a blank text, an unknown kind, a missing or unknown top-level member, a wrong type or a bad number have none. For a run of `-3.2` the line starts "result: a number that is negative…".
- **What breaks:** with many results in one file, the reader does not say which one is wrong.
- **Also:**
  - A wrong type prints Go's own words: "cannot unmarshal JSON string into Go []*result.Number".
  - `(?i)` in Go also folds U+017F, so "leſs" is refused by the reader and taken by the schema. That difference is not in the list of what only the reader sees.
- **Fix:** correct the sentence, "once the types are read". No code lines. `TestRefusalSaysWhatWhereAndWhatToWrite` already asks for the measure only on the late refusals.
- **Refuted by:** a refusal of a bad number printed with its measure.

**Runner-up, the option not chosen:** keep in the schema only what every draft-07 validator reads the same way, and leave the invisible characters outside the basic plane to the reader. A published schema outlives its validator, and the reader already has rules of its own marked `alone`. Its cost: products cannot call the reader, so those characters would pass unseen.

**Right as it is**
- **Scope:** both commits do what increments 1 and 2 agreed. The extra tests serve the same goals, and nothing of increments 3 to 10 leaked in.
- **Independence:** in my copy, commit 1 alone passes its tests without the reader, and commit 2 passes on top. Each can be reverted, from the last.
- **Published results:** no measure, group or thing name in `../monados/benchmarks/results/*.jsonl` holds a refused word. No numeric run is out of range, and no numeric result has an empty unit. The backquotes of `saving` and `fast` become `code`. Yes-or-no results do not fit yet, and `README.md` says `things` is the only kind.
- **Numbers:** `-0`, `2.0`, 1e-12 and the rounding at 1e15 behave as the docs say.
- **Door:** one-way only from 1.0.0. The changelog, the README and the design say so. No kept data, start, deployment or rollback is touched.
- **Docs:** `CLAUDE.md` and `AGENTS.md` are identical. The overview, the changelog and `topics/design/data.md` match the change.
- **Known limits:** the phrase that may hold a figure is told in `README.md` and in "Open points".

**The author's reports:** their line counts are true: 412 + 426 + 161 = 999, 653 + 338 = 991, and 362 of data. The first says the sources on the dialect were "not read again". Neither the two reports nor the design mentions ECMA, Ajv or the Unicode flag, which fits finding 1.

**Not checked**
- The other half of the checklist, the lint, the fast checks and the fault scripts (542 and 448 faults).
- Whether the eight later drafts still apply after these fixes.
- The flag VS Code uses. A search found only a second-hand claim that it is in Unicode mode, in [check-jsonschema issue 511](https://redirect.github.com/python-jsonschema/check-jsonschema/issues/511).
- Validators in other languages, such as Java, .NET or Rust.

I wrote nothing in the worktree. The trials are under `~/.claude/jobs/4c8f8c6a/tmp/rev/`: `re.cjs` and `ajv.cjs` for finding 1, `hand.py` for findings 1, 2 and 4, `pub.py` for the published results.
````

## Brief B

````text
You are critic B of a code change of the project Armorer, the design system in the folder `armorer/` of the repository. Work from the git worktree `~/Dev/monad/.claude/worktrees/result-contract`, branch `worktree-result-contract`. Doc paths below are relative to `armorer/`.

The question: "Find what is wrong. Each finding with evidence anyone can rerun."

THE WORK: two commits, each to become one pull request, squashed, in this order.
- `2ec45164`, "add the contract of a result": a JSON Schema, draft-07, of a measured result (`results/result.schema.json`), its lists of cases and its tests. `git show 2ec45164 -- armorer/results armorer/README.md armorer/CHANGELOG.md armorer/CLAUDE.md armorer/.ai-docs/code armorer/.ai-docs/overview.md armorer/.ai-docs/topics armorer/.ai-docs/decisions`.
- `0f1fa102`, "refuse a broken result by name": the reader in Go of that shape (`internal/result/`), and the tests that hold the two together. `git show 0f1fa102 -- armorer/internal armorer/results armorer/CLAUDE.md armorer/.ai-docs/code armorer/.ai-docs/overview.md armorer/.ai-docs/decisions`.
Read each new file whole. The commits before them on the branch are the design and its reviews, not the work to judge.

WHAT WAS AGREED: increments 1 and 2 of the section "Plan" of `.ai-docs/reports/designs/2026-12-24-result-contract-2.md`, with its section "Tests". The design and its choices are decided: attack them only with new evidence. Eight more increments follow; what each must take is in `.ai-docs/code/results.md`, "The lines of each piece".

READ FIRST: `CLAUDE.md`, `.ai-docs/principles.md`, `.ai-docs/README.md`, `.ai-docs/critique.md`, `.claude/skills/revisiona/checklist.md`, "Design characteristics" of `README.md`.

YOUR BAR: `.ai-docs/principles.md`; the "Scale of gravity" of the checklist, whose words you use for each gravity; the ADRs in force of the paths touched (register `.ai-docs/decisions/README.md`; among them 0023, 0110, 0111, 0114, 0115, 0116, 0118, 0119, the last two new on this branch); and these sections of the checklist, the second half by its table "The two halves": "Services", "Security", "Dependencies and cost", "Tests", "What is seen". Another critic has the other half (reversibility, configuration, state, deployment, design system): do not spend time there.

Read the tests as their enemy. Does each test prove what its name says? Which can pass having tried nothing, or for another reason than its name? Which copies what it judges, or fails at a harmless rewording, or panics and hides the others? What does no test see: read `.ai-docs/code/results.md` and `.ai-docs/code/internal/result.md`, "What no test holds", and look for what they do not name. Then the reader itself, as a person who wants to break it: hostile or huge input (depth, size, repeated members, numbers at the edge of what is written and of what is rounded, letters that look alike, unusual Unicode, invalid UTF-8, exponents), a panic, a refusal that names the wrong place or tells the person to write something that is then refused too, an error that hides another. Find where the schema and the reader disagree on an input that no case names; a small loop of your own over odd values, that ends within seconds, is welcome. Check each standard-library function against `go doc` of the pinned version (`encoding/json/v2`, `encoding/json/jsontext`, `errors`, `math/big`, `regexp`), and the validator `github.com/google/jsonschema-go` as `go.mod` pins it.

The two reports `.ai-docs/reports/reviews/2026-12-25-implementation-result-contract.md` and `-result-reader.md`, with their folders, are the author's own account. Open them only after your own findings are written, to check whether what they claim is true; say in your reply that you did so and when.

RULES. Change nothing in the worktree: no write, no commit, no checkout there. For trials make your own copy, by `git archive 0f1fa102 armorer`, under `~/.claude/jobs/4c8f8c6a/tmp/rev/b` (it exists, empty); one copy reused. The machine is shared: one command at a time, nothing in parallel, only the quick unit tests of `./internal/result` and `./results`, as `GOMAXPROCS=3 GOCACHE=~/.claude/jobs/4c8f8c6a/tmp/gocache nice -n 15 ~/.local/share/mise/installs/go/1.27.5/bin/go test -p 2 -timeout 60s ./internal/result ./results` from `armorer/` of the copy; never a long or a fuzz test. In a copy use `/usr/bin/python3 -I`, since the python of mise refuses to start there. No `WebFetch`, no agent of your own. Never read `../assets/`. Never open `apca-w3` or anything of `Myndex/SAPC-APCA`. A file key of Figma that you meet is never repeated in your reply.

REPLY with: the findings, the most serious first, each with its number, the commit it belongs to, `file:line`, what breaks in practice and for whom, the command or the source that shows it, the fix you would make with the lines it costs (each commit has a limit of about 1,000 lines to read, and stands at 999 and 991), its gravity by the "Scale of gravity", how sure you are (verified, reproduced, inferred), and what would refute it; then what is right as it is, in a few lines; then what you did not check. No finding for its own sake.
````

## Reply B

````text
- **Given:** the worktree at `0f1fa102`, the two commits, the bar and the second half of the checklist. **Not given:** the first half. The brief held no verdict of the author.
- **Tools:** Read, Bash, WebSearch (not used), SubagentHandback.
- **The author's reports:** opened only after findings 1 to 8 were found and tried. Afterwards I ran only the mutant of finding 3. The reports name none of 1 to 8; their mutation trial saw a wider form of finding 3's gap, fixed only in part.
- **Trials:** one copy under `~/.claude/jobs/4c8f8c6a/tmp/rev/b`. Nothing was written in the worktree, and its `git status` is still clean. The copy now holds the mutant of finding 3, not the committed code.

**Verdict by the scale: ready with fixes.** Nothing is blocking, three findings are important, and all fixes together fit under the limit. Paths are relative to `~/Dev/monad/.claude/worktrees/result-contract/armorer/`.

## Findings

| # | Commit | Finding | Gravity | Sure |
| --- | --- | --- | --- | --- |
| 1 | both | A forbidden word is found inside a longer word when the next letter is accented, so honest texts are refused | important | reproduced |
| 2 | `0f1fa102` | The refusal of a number tells the person to write 0 where 0 is refused | important | reproduced |
| 3 | both | The test that tries "each text" never tries `basis`; a reader that forgets 23 of the 28 words there passes every test | important | reproduced |
| 4 | `0f1fa102` | The place of a refusal is computed for every token, so a small deep file takes seconds | minor | reproduced |
| 5 | `0f1fa102` | The schema and the reader disagree on the long s, and the docs do not list it | minor | reproduced |
| 6 | `0f1fa102` | Some refusals name the wrong place, or give advice for another fault | minor | reproduced |
| 7 | `0f1fa102` | The doc says that the measure stands before every refusal; six kinds of refusal come without it | minor | reproduced |
| 8 | both | Three unseen characters pass, and some names that look the same are not seen as one | minor | reproduced, except how they display (inferred) |

### 1. A word does not count whole beside an accented letter

- **Where:** `results/result.schema.json`, the patterns of `claims` and `judges` (`[^\\w-]`); `internal/result/words.go:24-25`.
- **Cause:** `\w` is ASCII in both dialects, so an accented letter counts as the end of a word.
- **What breaks:** a condition "on the Allée server" is refused by both sides: `/conditions/0/long has "All": say what was measured, with no word that compares or counts`. The name "Thané" is refused for "Than". "faster‑whisper" with U+2011, the hyphen that does not break, is refused too, while the plain hyphen passes. The person cannot write the real name, and the reason given is false.
- **Against:** ADR 0118, "looked for as whole words", and `.ai-docs/code/results.md`, "A word counts whole, and a hyphen joins two in one".
- **Why no test sees it:** `text_test.go` joins the words only to `zz`.
- **Fix, tried on both sides:** replace the edge `\w-` with `\w\u00c0-\u00d6\u00d8-\u00f6\u00f8-\u1fff\u2010\u2011\u2c00-\ud7ff-`.
  - "Allée" then passes and "Señor more" is still refused.
  - The only existing test that failed was the row of finding 8, which I had changed in the same trial.
  - The `unit` pattern has the same edge. It must change in the schema and in `inShares` together; I changed only its schema side.
- **Cost:** no net line in the schema, about 1 in `words.go`, and 2 lines of data in `taken.jsonl`.
- **Refuted by:** a decision that a word means ASCII letters only.

### 2. The advice of a number is refused in its turn

- **Where:** `internal/result/read.go:72-75`, reused by `Whole` at `read.go:91-93`.
- **What breaks:**
  - `"percent": -1` answers "write 0, or a number from 1e-12 to under 1e+15". Writing 0 then answers "a rule that asks nothing: write a number above zero". `least` does the same.
  - `"digits": -1` gives the same advice. Writing 1e-12 then answers "write a whole number", and 7 answers "from 0 to 4". That is up to three rounds for one member.
- **Why it matters:** saying what to write instead is the purpose of this reader (ADR 0118).
- **Why no test sees it:** I changed the message to "write -1, or …" and both packages passed. `says` exists in the case format, but no line of `refused.jsonl` uses it. The docs name "the words of a refusal" as untested, but not that these words are wrong.
- **Fix, tried:**
  - The number says "write a number from … to under …, in at most 40 characters; a run may be 0 too".
  - `Whole.UnmarshalJSON` refuses both of its failures with "write a whole number from 0 to 4".
  - Fill `says` in the cases of `percent`, `least` and `digits`.
- **Cost:** 3 lines fewer in `read.go`; the cases are data.
- **Refuted by:** a run where 0 is taken for `percent` or `least`.

### 3. `basis` is never tried by the test of the words

- **Where:** `results/text_test.go`, `TestEachTextRefusesTheWordsThatTheDataSays`. It walks the example `memory`, which has no `basis`. Its own pattern `mayNotCount` lists `basis`, so the author meant to try it.
- **What it tries:** I printed the places. They are 12, and `/basis` is not among them. The only guard is `tried == 0`, so a text can leave the walk in silence.
- **Proof:** I made the reader refuse only "twice", "every", "most", "less" and "more" in `basis`. "The faster of 3" then passes the reader, and `go test ./internal/result ./results` is green.
- **What is false today:** ADR 0118, "Confirmation" ("tries each word of the lists in each text"), and the same claim in `.ai-docs/code/results.md`.
- **Fix, tried:** add `"basis": "the median of 3"` to `memory` in `testdata/examples.json`. The committed code passes, and the mutant fails at `text_test.go:45` in `/basis`. Better still, also replace `tried == 0` with the list of places wanted, as a literal.
- **Cost:** 1 line of data; about 3 lines of test for the list.
- **Refuted by:** a committed test that fails on that mutant.

### 4. Time grows with depth multiplied by size

- **Where:** `internal/result/read.go:215`. `StackPointer()` builds the whole path for each token, and the path is used only when something is refused.
- **Measured, with lists nested 5,000 deep:** 60 KB takes 1.1 s, 110 KB 2.0 s, 210 KB 3.0 s and 410 KB 6.6 s. The standard decoder allows a depth of about 10,000.
- **For whom:** nobody today, since no program calls the reader. The code does already defend against "a number of a million digits", and this is the same kind of file.
- **Fix, tried:** give `refuseBlank` the decoder, and compute the place only inside a refusal. The same 410 KB then takes 7.6 ms. Cost: about 2 lines.
- **Refuted by:** a timing on the committed code that does not grow with depth.

### 5. The long s

- **Where:** `internal/result/words.go:24`. In Go, `(?i)` also folds U+017F to `s`; the schema's `[Ss]` does not.
- **What breaks:** "faſter" and "leſſ" are taken by the schema and refused by the reader, in every text. `.ai-docs/code/internal/result.md`, "It sees what the schema cannot", lists four differences and not this one. The later fuzz test, `FuzzReaderTakesOnlyWhatTheSchemaTakes`, can meet it.
- **Fix:** one case with `alone` in `refused.jsonl`, and a few words in that doc. No line to read.
- **Refuted by:** the schema refusing "faſter".

### 6. Refusals that point to the wrong place

- **A name with a slash:** `read.go:261` does not escape it. A top-level member called `things/0` answers `/things/0: leave it out`, which is the address of the first thing. Inside a record the same case is escaped, as `/rule/a~1b`. Fix: `jsontext.Pointer("").AppendToken(name)`, no net line, tried.
- **A blank member name:** `refuseEmpty` reads names as if they were values. A member called `" x"` or `""` answers "write words on one line…", where the right advice is "leave it out". No doc says so. A line in the doc is enough.
- **Refuted by:** the same inputs giving other places.

### 7. The measure is not always there

- **Where:** `.ai-docs/code/internal/result.md`: "in one line, with the measure before it". Only the checks after the decoding add it (`read.go:57`).
- **What breaks:** "read", "empty", "kind", "member" and "number" never have it; "absent" lacks it when a whole top-level member is missing. In the tests, `late` in `refusal_test.go` asks it of five names only. With many results in one register, `/unit: add it` does not say which result.
- **Fix:** correct the sentence, and note for increment 10 that its caller must add which result it was. No line of code.
- **Refuted by:** a missing `/unit` whose refusal starts with the measure.

### 8. Unseen characters and equal names

- **Unseen:** U+FFF9, U+FFFA and U+FFFB, the marks of an interlinear annotation, are taken alone as a whole condition or inside a text. The rule says "no character that nobody sees". The list stops at U+FFF8, and `text_test.go` fixes that edge. That they show nothing is inferred; a render would settle it. Fix, tried in the code and the schema: end the row at `\ufffb`, and change that row of the test. No net line.
- **Equal names:** "ΟΔΟΣ" and "οδος" pass as two names, though `.ai-docs/code/internal/result.md` says "whatever the case". `strings.ToLower` does not join the two Greek sigmas. A Korean syllable and the same one in separate letters pass as two names too. A line in "What no test holds" is enough; ADR 0118 already leaves lookalikes to a person.
- **Refuted by:** a render where the three marks are visible; `Read` refusing those pairs.

## Cost of all the fixes

- `2ec45164`: about 999 to 1,002 lines. If the list of places in finding 3 passes the limit, the line of data alone kills the mutant.
- `0f1fa102`: about 991, since the lines saved in finding 2 pay for findings 1 and 4.
- The later drafts are applied over these lines, so they must be tried again on them.

## Runner-up

The option not chosen is to generate the words and the character rows of one side from the other. Findings 1, 3 and 5 all sit in that hand-written pair, and the pair grows in increments 3 and 4. A test that reads the schema's pattern and compares the lists would be the cheap form. I do not ask for it here, since the design is decided.

## Right as it is

- **No panic and no endless loop** on every odd value I put at every place of the four examples: `-0`, `0.0`, `2e0`, `20e-1`, 1e-12 in two forms, numbers near 1e15, nested lists and empty member names.
- **The two sides agree** on all of those, except the long s and digits that are whole only once rounded, which the docs already name.
- **A number of five million digits** is refused in 22 ms. The message does repeat the whole number, 5 MB of it.
- **Repeated members, bad UTF-8, two results in one file and a cut file** are refused as "read"; the committed tests cover them.
- **The patterns compile in an editor's dialect:** in Node 26 all pass with the `u` flag. Without it, `line` alone fails, with "Range out of order".
- **Standard library:** `StackPointer`, `AppendToken`, `SemanticError` and `errors.AsType` are used as `go doc` of 1.27.5 says.
- **Dependencies:** `go.mod` is unchanged, and the validator, v0.4.4, is imported in tests alone.
- **Services, secrets, privileges, renders:** none in this change.
- **The author's counts are true** where I checked: 999 and 991 lines, and 29 values in the agreement test. The two packages run in 0.9 to 2 seconds.

## Not checked

- The first half of the checklist.
- The whole-repository checks, the linters and CI.
- The author's fault scripts: I read parts of their output and did not rerun them.
- The validator with each of its rules switched off.
- The source of `jsonschema-go`: I judged it only by what it did.
- `go doc` of `regexp` and `math/big`: also judged only by what they did.
- Whether the eight later drafts still apply after these fixes.
- How the unseen characters look on a real page.
````
