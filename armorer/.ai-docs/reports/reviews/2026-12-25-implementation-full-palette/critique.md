<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The critique of the implementation of the full palette, increment 1, word for word

The brief and the reply of the critic. The verdicts are in the report beside this folder. `<worktree>` is the worktree of the work, `<scratch>` the scratch folder of the session, `<mise>` where the pinned tools are.

## Brief

> The work to attack is the last commit of the git worktree `<worktree>` (project folder `armorer/`), titled `feat(armorer): derive a palette from a rule`: see it whole with `git show HEAD -- armorer`. It is increment 1, and only that one, of the design `armorer/.ai-docs/reports/designs/2026-12-25-full-palette.md` ("Plan"). Increment 2, the ten families and their data, ships later and is not here on purpose. The report of the implementation is not written yet.
>
> The request, as given: apply the diff that the design holds for increment 1 (`armorer/.ai-docs/reports/designs/2026-12-25-full-palette/source/increments/1-rule.diff`); have it read again, since nobody has read its last corrections; and correct who decided the palette: the user asked in person for a richer palette and wrote «Non portarmi le tavole scegli tu», so ADR 0130 no longer says "to be confirmed by the user": it says that the user wanted the richer palette and left the choice, and that the manager session chose the ten families on their delegation. ADR 0131, on the hues of equal series, still waits for the user. The code differs from the diff of the design in tests alone, added in this run.
>
> Read first, in this order: `armorer/CLAUDE.md`; `armorer/.ai-docs/principles.md`; `armorer/.claude/skills/revisiona/checklist.md`; "Design characteristics" of `armorer/README.md`; the ADRs in force of the paths touched, by `armorer/.ai-docs/decisions/README.md` (0024, 0130 at least). They are the bar.
>
> The question: find what is wrong. Each finding with evidence anyone can rerun. For the fidelity of the docs, read the doc of each path first (`armorer/.ai-docs/code/internal/ramp.md`, `armorer/.ai-docs/code/tokens.md` "The neutral rule", `armorer/.ai-docs/code/cmd.md`, `armorer/.ai-docs/code/tokens/tests.md`, the row of `internal/ramp/` in `armorer/.ai-docs/overview.md`), write what it says the change does, then find where the code does otherwise. Then: does the change do what increment 1 asks, no less and no more; does the code take an input it should refuse or refuse one it should take; does a test pass with the behaviour it names broken; does a neutral step, a generated file or the style sheet move; is a check that the old code made lost; does a line elsewhere in the repo (docs outside the reports, schemas, Go comments, README, the changelog) become false.
>
> Rules, by words: no `WebFetch`; nothing written in the working tree, not even a cache or a formatted file, and no git command that changes it; no long test. The machine is shared: try things in a copy of your own under `<scratch>/critic-i1/` (a `git clone` of the worktree), with `nice`, `GOMAXPROCS=4` and `go test -p 4` at the most. Go is `<mise>/installs/go/1.27.5/bin/go`, to be run with `GOTOOLCHAIN=local GOENV=off GOFLAGS= GOWORK=off`; `python3` is `/usr/bin/python3`; never run `mise trust`. Skip the test that needs a browser with `-skip Browser`, or set `CHROME_BIN` as `armorer/scripts/` does. Stop only processes you started.
>
> Reply with your findings numbered, the gravest first, each with its gravity (blocking, important, minor), the file and line, the evidence as a command and its output, and the fix you would make; then what you tried and found right, in short.

The computer closed every session while the critic read. It went on from where it was, with this message:

> The computer closed every session at 04:47 UTC, so your run stopped before its reply. Go on from where you were, on the same brief, and give the whole reply. The commit to read is still the last of the worktree; the only edits after it are one bullet at the end of `armorer/.ai-docs/code/internal/ramp.md` (what no test holds) and a script of faults under `armorer/.ai-docs/reports/reviews/2026-12-25-implementation-full-palette/`, which belongs to the report not yet written. New rule for every command that plants a fault or that may not end: `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 nice <command>`, with `-timeout 60s` for `go test`; exit 137 or 124 is a fault seen, never a run to repeat. Four processes at most in all.

## Reply

- **Given:** commit `0dd41459`, the design with its two diffs, and the bar. I was not given the implementation report (not written yet), or any record of the user's words beyond the brief. I ignored the claim that "the code differs from the diff in tests alone" until I had checked it. It is true.
- **Tools:** Read, Bash, WebSearch (not used), SubagentHandback.

No blocking finding. One important, five minor. By the scale of the checklist: **ready with fixes**.

Paths are under `<worktree>/armorer/`. Every trial ran in clones under `<scratch>/critic-i1/`.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The package doc of `ramp` is now false.** It promises "a token for each step that others name". `GeneratePalette` also makes steps that nobody names, and the doc never mentions a palette. The commit corrected this same sentence in `.ai-docs/overview.md` and `.ai-docs/code/internal/ramp.md`, but not in the Go doc that `go doc` prints. | important (the scale: "a doc outside `.ai-docs/` out of line") | `internal/ramp/ramp.go:5-8`. `sed -n 5,8p internal/ramp/ramp.go` gives "…by a rule kept as data, and a token for each step that others name. Hue runs straight from one end to the other." `TestGeneratePaletteGivesEachFamilyItsSteps` expects `a.hues.200.33`, which no alias names. | verified | A line of that comment that covers the palette |
| 2 | **The register row of ADR 0130 contradicts the ADR, and this commit rewrote that row without fixing it.** The row says it "wins on a line of 'Revisit when' of 0024". The ADR says it wins on three passages (Authored, Generated, Deferred) "and on nothing else in it". Someone who relies on the register takes the first two passages of 0024 as still in force. | minor | `.ai-docs/decisions/README.md:140` against `.ai-docs/decisions/0130-…md:18-21` | verified | A passage of 0130 that names "Revisit when" of 0024 |
| 3 | **No test holds how a tie is rounded.** Change `math.Round(value*parts) / parts` to `math.Round(value/multiple) / parts` and every test passes, with increment 2 applied too. The two forms give different colours on exact halves. A harmless-looking rewrite would move a step of a future peak, and be seen only if that step is signed. | minor (no step of today moves) | `internal/ramp/ramp.go:108`, `ramp_test.go:229`. With the change planted, `go test ./internal/ramp ./cmd/... ./tokens -skip Browser` gives `ok` three times, on this commit and with increment 2. `roundTo(0.005, 0.1175)` gives 0.12, the changed form 0.115. With 0.0001, 0.00065 gives 0.0007 against 0.0006. | reproduced | A test that fails on that change |
| 4 | **No test says that `GeneratePalette` leaves its input alone.** Swap the arguments, `append(palette.Steps, steps...)`, and the caller's list is sorted in place, with the package tests green. The shipped code is right. | minor | `internal/ramp/generate.go`, `steps = append(steps, palette.Steps...)`. With the swap, a caller that passes `[71 33]` holds `[33 71]` afterwards, and `go test ./internal/ramp` says `ok`. | reproduced | A test that reads `palette.Steps` after the call |
| 5 | **`ramp.md` says the palette "takes two things and says nothing". There is a third: an alias inside the group that names no family.** The aliases `a.hues.31.50`, `a.hues.mid` and `a.hues.30` are all ignored with no error. `Generate` refuses a word in its group (`ErrName`), and the doc says the palette refuses names as `Generate` does. Nothing wrong ships: `dtcg` stops it later, by name. | minor | `.ai-docs/code/internal/ramp.md`, "What it refuses". `GeneratePalette(hues(), declared("a.hues.31.50","a.hues.mid","a.hues.30"))` gives `err=<nil>` and the four plain steps. With increment 2 and a role moved to `chromatic.28.42`, the palette file is still derived, one step short. The style sheet then stops: `MissingTarget in theme/light.tokens.json at color.action.destructive.pressed: primitive.chromatic.28.42`. | reproduced | A refusal from `GeneratePalette` on those aliases |
| 6 | **Two hues that differ can come out as one, under two names.** The check compares the whole degrees of the hue as written, while the steps hold the rounded hue. With a round of 0.1, 30.46 and 30.5 become the families 30 and 31, both at hue 30.5. Likewise 29.46 is named 29 and holds 29.5, which rounds to 30, against the grammar `<H rounded>`. None of the ten hues of ADR 0130 is near a half. | minor | `internal/ramp/rule.go`, `groups()`. Output: `a.hues.30.33 {… Hue:30.5}` and `a.hues.31.33 {… Hue:30.5}`, `err=<nil>` | reproduced | A refusal of that pair |

**Fixes I would make**
1. In `ramp.go`, end the first sentence with "…and a token for each step that others name or, in a palette, that its rule lists", and say that a family keeps one hue.
2. In the register row, write "wins on three passages of 0024, on the chromatic steps".
3. Add the case `roundTo(0.005, 0.1175) == 0.12`.
4. In `TestGeneratePaletteGivesEachFamilyItsSteps`, compare the palette with a fresh `hues()` after the call.
5. Add the third case to that bullet, with `dtcg` as what catches it. No code is needed.
6. Add one sentence to the bullet on a hue finer than its round. Or name the family from the rounded hue, which costs more than the case is worth today.

**Runner-up: ship both increments as one pull request.** `GeneratePalette`, `ReadPalette` and three errors are production code that nothing calls, against the letter of principle 10 ("without a present use"). If the second never comes, dead code stays. The design says so (Choice 5) and gives the exit, to revert the first. One pull request would hold 1,460 lines by hand, over the limit of the request. I do not count this as a finding, but the report should state it.

**Right as it is**
- **Fidelity to the design:** the design diff applied to `HEAD~1` differs from the commit, outside `.ai-docs/`, only in `palette_test.go` and `ramp_test.go`. The documents that increment 1 lists are all changed.
- **Nothing generated moves:** the three files of `tokens/generated/` come out byte for byte, and the commit does not touch them.
- **The new round equals the old one:** no difference from the old formula on 200,000 values for each of 1 to 9 decimals. Every 1/n for n from 10 to 2,000,000 is accepted; 0.003 and 1 are refused.
- **Old checks kept:** the range of one to nine decimals is now a tenth to a billionth, in the code and in the schema. An old rule with `4` is refused. A fractional number of decimals has no meaning any more, so that test rightly left.
- **Tests:** of 36 faults planted in `internal/ramp`, 34 were caught, the check for one name for two hues among them (planted again after its first form did not build). The other two are findings 3 and 4. Coverage is 100% of statements.
- **Schema of the neutrals:** taking out `type`, `minimum` or `maximum` of either round is caught, and so is a tighter limit. A limit loosened by half a per cent (0.1005, 0.995e-9) passes, but `New` refuses such values anyway.
- **Unreachable input:** a NaN hue ends in `ErrGamut` under a nonsense group name. JSON cannot carry one.
- **Increment 2** applies over this commit, and its tests pass without the browser.
- **Checks:** unit tests without the browser pass, golangci-lint 2.16.0 with the repository settings gives `0 issues`, Biome is clean on the two JSON files, `git diff --check` is clean, and `AGENTS.md` equals `CLAUDE.md`.
- **Who decided:** ADR 0130, its register row and `topics/design.md` agree with the brief, and ADR 0131 still waits for the user. Outside the reports, no line still says that 0130 waits. Changing the row is allowed, since 0130 is not on `main`. The quote itself I could check only against the brief.
- **Changelog, `README.md`, `cmd.md`, `tokens/tests.md`:** I found no line made false. No token name, value or product file changes.

**Not checked:** the browser tests, `task check` and `task verify` as `task` runs them (mise does not trust a scratch copy), and REUSE.

I changed nothing in the worktree. Its two uncommitted edits are the ones you named.
