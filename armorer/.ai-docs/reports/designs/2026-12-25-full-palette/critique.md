<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The critique of the full palette, 2026-12-25

The brief and the reply, word for word, but for the paths of the computer, written `<worktree>` and `<scratch>`. The critic read the first draft; the report and its two diffs are the second, made after the findings. The verdicts are in `.ai-docs/reports/designs/2026-12-25-full-palette.md`, "Independent critique". A usage limit stopped the critic once: it went on from where it was, on the same copies, after "Continue the critique from where you stopped, with the same work, bar, question and rules."

## Brief

You are the independent critic of one design of Armorer, the design system of Monad. Work in `<worktree>/armorer`. Read `CLAUDE.md` first.

The work, whole:
- the draft of the design: `<scratch>/c/brief/design.md`. Its sections "Independent critique" and "Sources" are not written yet, on purpose. It will be saved as `.ai-docs/reports/designs/2026-12-25-full-palette.md`, with a folder `source/` beside it;
- its two diffs: `<scratch>/c/brief/increments/1-rule.diff` and `2-families.diff`, and its scripts of planted faults beside them, `faults.py` and `schema_faults.py`;
- the edits it made to `.ai-docs/decisions/0130-*.md` and `.ai-docs/topics/colour.md`: `git diff` in the worktree.

The request and its goals, as they were given (Italian): "/progetta .ai-docs/reports/systems/2026-12-25-full-palette-2.md 1 — Un progetto solo per gli incrementi 1 e 2, che toccano gli stessi file: due incrementi, due PR, ognuna sotto le 1000 righe scritte a mano. Il sistema è accettato e criticato: non riaprire le scelte, chiudi i 58 punti del linter e i diff definitivi. Incroci: worktree-test-suite-cleanup in neutral_test.go entra prima di te, unisci quello che trovi in main; worktree-result-contract in CHANGELOG.md si tengono entrambe le righe. Alla fine: commit, righe, e il comando /implementa del primo."
The accepted system is `.ai-docs/reports/systems/2026-12-25-full-palette-2.md` ("Plan", increments 1 and 2; "Tests"; "The families, their names, and what they say"); the skill that designs is `.claude/skills/progetta/SKILL.md`. Later, asked by the author, the manager session on the user's delegation chose that a family says its hue and never its roles, and that a list of the 8 steps with a role takes the place of the list of 125 without.

The bar, file by file: `.ai-docs/principles.md` (21); `README.md`, "Design characteristics"; `.claude/skills/revisiona/checklist.md`; "Role and bar" and "Phase 4" of `.claude/skills/progetta/SKILL.md`; the ADRs in force of the area, by `.ai-docs/decisions/README.md`, at least 0011, 0020, 0022, 0023, 0024, 0035, 0038, 0117, 0120, 0129 (superseded), 0130; the docs of the paths: `.ai-docs/code/internal/ramp.md`, `code/internal/dtcg.md`, `code/cmd.md`, `code/scripts.md`, `code/tokens.md`, `code/tokens/tests.md`, and `.ai-docs/overview.md`, `.ai-docs/topics/design.md` ("Engine"), `.ai-docs/topics/colour.md`.

A scratch copy with both increments applied on today's `origin/main` is `<scratch>/c/m2` (its last commit is the two increments together); `<scratch>/c/m1` holds the first alone. Run the unit tests there with: `cd <scratch>/c/m2/armorer && CHROME_BIN=$HOME/.local/share/mise/installs/http-chrome-headless-shell/159.0.8154.112 GO_BIN=$HOME/.local/share/mise/installs/go/1.27.5/bin bash ../../env.sh go test ./...` (add `-skip Browser` when no style sheet changes). The linter: `WHERE=m2 CHROME_BIN=… GO_BIN=… bash <scratch>/c/fin/lint_at.sh run`. If you change a file there to try a fault, put it back with `git checkout -- <file>` and leave the tree clean.

The question: "Find what is wrong. Each finding with evidence anyone can rerun." Does the design do what was asked, no less and no more? Is every claim and number in it true (run what it says it ran; count the lines; look for the sentences of the docs that the increments make false and that the plan does not list)? Would each pull request be green and reverted alone as it says? Do the tests hold what the design says they hold: plant faults the author did not list, in the rule, the schema, the generator, the command, the reader and the roles, a member left out, empty and partial input? Is something lost with the tests that leave? Is anything in the code more than the goals need, or a silent failure? Does it contradict an ADR, a doc or a choice of the user? Is a one-way door hidden? Could whoever implements it follow the plan with no other question?

Rules: no `WebFetch`; no long test; write nothing in the working tree of the project; use `<scratch>/critic-p` for scratch files, beside the copy named above. Never open `../assets/` nor any file of `Myndex/SAPC-APCA` or `apca-w3`. Do not start other agents. The computer is shared: one thing at a time.

Answer with "### Reply", then the findings numbered 1, 2, …, each with gravity (blocking, important, minor), what, evidence (a command and its output, or a file and line) and what would fix it, ordered by gravity; at the end one line "- Count: N findings: B blocking, I important, M minor".

## Reply

- **Given:** the draft design, its two diffs, its fault scripts, the edits to ADR 0130 and `colour.md`, and the scratch copies m1 and m2. **Not given:** the sections "Independent critique" and "Sources", and the folder `source/results/`.
- **Author's verdict:** the brief gave none.
- **Tools:** Read, Bash, WebSearch (not used), SubagentHandback.
- **State:** m1 (`5439b45a`) and m2 (`3b3e1025`) are clean. My trials ran in `<scratch>/critic-p`.
- **What moved during the pause:**
  - `origin/main` is now `aee5b8d4`, with no change under `armorer/`.
  - The test cleanup is now the branch `test/merge-seven-armorer-tests` at `5cfa9232`.
  - `worktree-type-tokens` is at `e9c10832`, and `worktree-result-contract` at `0f1fa102`.
  - The edits to ADR 0130 and `colour.md` are committed, in `9cd39de2`.

No finding is blocking.

**1. Important. The three limits that protect the violet and the artwork can be loosened with every test green.**
- **What:** `TestSignalVioletIsTheOnlyStrongColor` and `isOfTheArtwork` hold `share = 0.75`, `near = 15` and `tinted = 0.03` as constants inside the tests. They are read only on the signed values. The project already has a rule against this, for the motion: "each limit is a function of its own, tried on literals on both sides of its edge: read on the signed values alone, a limit could be cut with every test green" (`.ai-docs/code/tokens/tests.md:78`). ADR 0130 promises the 75% and the 15 degrees.
- **Evidence (reproduced):** in `tokens/chromatic_test.go` of m2 I set 0.75 to 0.99, 15 to 1 and 0.03 to 0.3. Each alone, and all three together, left `go test -skip Browser ./cmd/generate ./internal/... ./tokens` green. With all three loosened, I moved the hue 340 family to 290 and gave it to `color.state.error` in light. `TestNoRoleTakesAHueOfTheArtwork` then passes. That is the fault the design says this test catches.
- **Fix:** make each limit a function, tried on literals just inside and just outside its edge. Add the three loosened limits to `faults.py`.
- **Refuted by:** a test that fails when one constant is loosened.

**2. Important. The new "round" drops the lower limit, and the design does not say so.**
- **What:** the old rule refused more than 9 decimals, in the code (`maxDecimals = 9`) and in the schema (`maximum: 9`), each with a case for 10. The new one checks only the upper edge. Choice 2 explains the tenth, "the coarsest that the decimals allowed", and is silent on the finest. The test calls a billionth an edge ("a billionth", in `TestNewTakesRuleAtTheEdges`), but nothing refuses a smaller value.
- **Evidence (reproduced in m2):**
  - `"hue": 1e-300` in the round of `rules/chromatic.json` gives the same bytes, and the tests of the command, the ramp and the tokens, schema tests included, pass.
  - `"chroma": 1e-15` is taken, and writes values such as `0.030416586306654`.
  - `"hue": 1e-307` fails with the wrong reason: "ramp: step outside sRGB: 24".
- **Fix:** a minimum of 1e-9 in `isPartOfOne` and in both schemas, each with a refused value just past it. Otherwise, state in Choice 2 that the limit goes, and why.
- **Refuted by:** a test or a schema line that refuses 1e-10.

**3. Important. The check of the HEX table loses one of its two directions, and "Checks that leave" does not list it.**
- **What:** `TestSignedColorsHaveTheirSignedHex` compared the two maps whole. It now walks the HEX table alone, so a missing row is seen only when a role shows that colour. Choice 4 says "The HEX table keeps the rows it has", and nothing holds that for Resonance Ember and Paper White.
- **Evidence (reproduced):** I deleted the rows `primitive.brand.accent` and `primitive.brand.paper` from `tokens/views_test.go`. On `964dca45`, `TestSignedColorsHaveTheirSignedHex` fails. On m2 nothing fails. The checklist asks that "A check that is moved or removed keeps what it proved before, or the change says what it gives up".
- **Fix:** ask for a HEX for every signed colour outside `primitive.chromatic.`, plus the eight taken steps. Otherwise, list the loss.
- **Refuted by:** a test that fails on m2 with those two rows gone.

**4. Important. The plan says it gives "each line that the increment makes false", and misses some.**
- **What (verified by reading):**
  - `CLAUDE.md` and `AGENTS.md`, "What Armorer is": "the generator of the neutrals". The plan names only "Commands" and "Map".
  - `.ai-docs/topics/design.md:219-220`, "The source": "the neutral rule's file, by hand; the neutral primitives … are generated". The plan names only "Engine".
  - `.ai-docs/overview.md:45`, the row of `internal/ramp/`: "a token for each step the others name". A palette also makes steps that nobody names. The plan names only the rows of `tokens/` and `cmd/generate/`.
  - `.ai-docs/code/tokens/tests.md`, the bullet on `schema_test.go`: "for the rule of the neutrals, the pairs and the constraints". The chromatic rule joins them.
  - `.ai-docs/decisions/README.md:140` is already false. The register still says of ADR 0130 "a test lists the steps with no role", which this run reversed in the ADR itself.
- **Fix:** correct the register now, and add the other four to the plan of their increment.
- **Refuted by:** a line of the plan that names these places.

**5. Important. "Other works" is out of date: the type branch now conflicts with increment 2.**
- **What:** the design says "no conflict" with `worktree-type-tokens`, at `7c352121`. That was true then. At `e9c10832` it conflicts in two files.
- **Evidence (reproduced):** `git merge-tree --write-tree --name-only <both increments on aee5b8d4> e9c10832` reports conflicts in `armorer/CHANGELOG.md` and `armorer/tokens/armorer.resolver.json`. Increment 1 alone merges clean. In the resolver, both sides rewrite the description of the set `primitive`. In the changelog, both rewrite the entry on the primitives. I kept this work's side in both files and the unit tests pass, so it is only a matter of words.
- **Fix:** name the two conflicts and the merged sentences. They must keep the chromatic families together with "the faces and their weights". Update the commits of the other works.
- **Refuted by:** the same command with no conflict.

**6. Minor. "What the words take from the data has a test" is true of the hues, not of the words.**
- **What:** Choice 3 names one fault that passes, "Mint." for "Green.". Two others pass, and one of them breaks the very decision of the user that this choice protects.
- **Evidence (reproduced):** I set "Red." to "Red, the hue of an error and of Delete." and "Teal." to "Teal, the hue of Flux Blue." in the rule, then regenerated. The tests of the command, the ramp and the tokens pass. ADR 0130 does admit "none for the words", so the gap is half declared.
- **Fix:** say plainly that a role named in a family, or a brand colour put on the wrong family, passes and is left to a review. A cheap test could tie each brand name in a family's words to the family with that hue, both ways.

**7. Minor. Some numbers are wrong.**
- **Evidence:** `git apply --numstat brief/increments/2-families.diff` sums to 705 added and 209 removed, so 914, not "208 removed" and "913". One pull request would be 1,418, not 1,417. Choice 1 says "twenty faults planted in the three files", and `faults.py` has 24 on `generate.go`, `rule.go` and `ramp.go`.
- **Fix:** correct them in the Summary, G6, Choice 1, Choice 5 and the Plan. The limit of 1,000 still holds.

**8. Minor. An empty list of families makes the tests panic.**
- **Evidence (reproduced):** with `"families": []` in `rules/chromatic.json`, `tokens/chromatic_test.go:239` (`families[0]`) stops with "index out of range [0] with length 0". The checklist says "a panic stops the program, and hides the tests that had not ended". `TestGeneratedFilesAreInLine` does name the fault, in the other package.
- **Fix:** return nil when the list is empty, as the code already does when it is no list.

**9. Minor. Two inputs are changed without a word.**
- **Evidence (reproduced):** `"hue": 27.004` with a round of 0.01 is accepted, writes 27, and the tests pass. So the rule can hold a hue that no step has. A step written twice is merged by `slices.Compact` in `GeneratePalette`, and only the schema refuses it.
- **Fix:** refuse a family hue that is not a multiple of the round, or say why not.

**10. Minor. Whoever implements cannot run the plan as it is written.**
- **What:**
  - The commands say `git apply source/increments/1-rule.diff` "from the root of the repository". From there it answers "No such file or directory", because the path is relative to the report's folder.
  - The two diffs have no `.license` beside them, as the diffs of earlier reports do.
  - `faults.py` and `schema_faults.py` need `env.sh` and a folder `fin/` one level above them, and neither is in what will be saved. I had to recreate both to run them.
- **Fix:** give the full path from the root, add the licence files, and save `env.sh` with a line on the layout the scripts expect.

**11. Minor. The confirmation still owed by the user is not mentioned.**
- **What:** the design calls the system "accepted". ADR 0130 says how many families and which are "to be confirmed by the user", and the system report says "All but the first wait for the user to confirm them". The design of the step and its role also left the new words of Delete for the user to sign, and increment 2 ships them.
- **Fix:** one line in "To decide" that names what still waits, and whether it holds back the merge. The door is two-way, so this does not stop the work.

**Runner-up (Choice 4, the system's list of the 125 steps with no role):** it states the cost of the palette in the test itself, and makes "steps wait for ever" visible name by name. The list of eight shows the same only by absence. It still loses: the two lists carry the same fact, and the short one names the roles too.

**Right as it is, tried and not broken:**
- Both increments pass all the unit tests, browser included, with `go vet` clean and "0 issues" from the linter. Increment 1 is green alone, so reverting increment 2 leaves a green tree.
- `armorer.css` and `armorer.views.json` keep the same bytes. Both SHA-256 are as the design says.
- Both diffs apply on today's `main` (`aee5b8d4`), with the tests green.
- The test cleanup at `5cfa9232` merges with no conflict into either increment, and the tests pass with both.
- The result contract at `0f1fa102` conflicts only in `CHANGELOG.md`, as the design says.
- I reran `faults.py`: 52 planted, 51 caught. I reran `schema_faults.py`: 87 of 87.
- There are 133 steps. With three decimals, five of the eight signed steps would move, and `27.42` would be 0.088.
- An empty file, `{}`, `null`, a null family, swapped ends, a wrong end and a round of 0.003 are each refused, with nothing written.
- With both generated step files missing, each is made again with the same bytes.
- I found no one-way door: no file that a product reads holds a step.
- The cut into two increments, and the words that leave the roles out, match the request and the user's decision of 2026-12-23.

**Not checked:** `task check` as a whole (mise does not trust the scratch copies), the line counts given for the system's drafts, and the claim on the drafts of increments 3 and 4.

- Count: 11 findings: 0 blocking, 5 important, 6 minor
