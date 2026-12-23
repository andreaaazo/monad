<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the token source, increment 2, 2026-12-23: the trial

A part of `.ai-docs/reports/reviews/2026-12-23-implementation-token-source-2.md`. It holds, word for word, the brief and the reply of the mutation trial. The verdicts are in the report.

## Brief M

You are a mutation tester. You try to find what the tests of a change do not catch.

The work is the uncommitted change in the git worktree `/home/andreaaazo/Dev/monad/.claude/worktrees/colour-tokens` (see `git -C /home/andreaaazo/Dev/monad/.claude/worktrees/colour-tokens status --short`; new files are untracked, so read them whole). It brings the signed colours of a design system into `armorer/tokens/` as DTCG 2025.10 token files, with a Go command that derives the neutral steps from a rule, a script that writes or checks that generated file, and tests.

Read first, in `armorer/` of that worktree: `CLAUDE.md` (its rules bind you too), `cmd/generate/main.go`, `cmd/generate/main_test.go`, `scripts/generate`, `tokens/tokens_test.go`, `tokens/neutral_test.go`, `tokens/armorer.resolver.json`, `tokens/primitive.tokens.json`, `tokens/theme/`, `tokens/context/`, `tokens/rules/neutral.json`, `CHANGELOG.md`, `Taskfile.yml`. The packages the command uses, `internal/dtcg` and `internal/ramp`, are unchanged by this work: read what you need of them, do not mutate them.

What to do:
1. Copy `armorer/` (without `.ai-docs`, `.claude`, `.agents`, `.codex`) to a scratch copy of your own under `/home/andreaaazo/.claude/jobs/24bba382/tmp/mutation/`. Never write in the worktree.
2. Make four to six small faults, one at a time, each alone: a value changed, a condition inverted, an element left out, a relation between two files broken. Choose the ones you think are most likely to pass unseen and would hurt a product that reads these tokens, or a developer who changes them; prefer faults in the data, in the relation between the data files, in the command and in the script over trivial typos. A test or its signed table may be edited together with the data when a real change would edit both.
3. For each, run the unit tests and the check of the generated file on the copy: in the copy, `MISE_TRUSTED_CONFIG_PATHS=<your scratch dir> scripts/test` and `MISE_TRUSTED_CONFIG_PATHS=<your scratch dir> scripts/generate --check`. Each takes under two seconds. Run nothing else long, no virtual machine, no root `task check`.
4. Restore the copy after each fault, and confirm the unmodified copy is green at the start and at the end.

Return, for each fault: its number (M1, M2, ...), the exact edit (file, old text, new text), the test that failed with its message, or "survived"; and for a survivor, what it would cause and the smallest test that would catch it. Then list, as R1, R2, ..., any promise of a doc comment, a usage text or a description in the changed files that you found to be false, each with a command anyone can rerun. Say plainly when you found none. Do not edit the worktree, do not commit, do not use WebFetch. Your final message is the whole report: keep it under 900 words.

## Reply M

**All six faults survived, and so did an extra seventh.** For each, `scripts/test` and `scripts/generate --check` both exited 0. The clean copy was green at the start and at the end, and after each restore it matched the pristine copy (`diff -r`). I wrote nothing in the worktree. I tried each test proposed below: it passes on the clean copy and fails on its fault.

## Faults

**M1: the dark page moves, the node's ring does not. Survived.**
- `tokens/theme/dark.tokens.json`, `color.surface.page`: `{primitive.neutral.19}` → `{primitive.neutral.20}`.
- `tokens/tokens_test.go`, `signedRoles`, same role: `dark: "neutral.19"` → `dark: "neutral.20"`.
- Causes: `color.mark.ring` stays at 19. Its description promises "the ground itself on dark", but the ring no longer matches the page.
- Test: in every view, the colour of `color.mark.ring` equals `color.surface.page` (dark, or Brand) or `color.text.primary` (light outside Brand).

**M2: a role is renamed, and descriptions still send readers to the old name. Survived.**
- `tokens/theme/light.tokens.json` and `dark.tokens.json`: key `color.text.display` → `color.text.large`. The same rename in `signedRoles` and `CHANGELOG.md`.
- Causes: `color.text.primary` still says "above 36 px, color.text.display", a role that no longer exists. `color.surface.highlight` names `color.text.inverse` the same way.
- Test: every match of `color(\.[a-z0-9]+)+` in a resolved description is the name of a role.

**M3: the command fails with exit status 0. Survived. The most harmful.**
- `cmd/generate/main.go`: `log.Fatalln(` → `log.Println(`.
- Causes: I set the peak lightness in `rules/neutral.json` to 2 and ran `scripts/generate`. It printed the error, exited 0, and replaced the 6729-byte generated file with an empty one. That breaks "When they cannot be derived, the file stays as it is". No test runs `main`.
- Test: re-execute the test binary with an environment variable that makes it call `main()` with no argument, and require a non-zero exit.

**M4: the check never fails. Survived.**
- `scripts/generate`: `if ((diff_status != 0)); then` → `if ((diff_status > 1)); then`.
- Causes: a stale file prints its diff but exits 0, so `task check` and CI stay green. Wrong colours are still caught by the signed table; descriptions and format are not. With "Step 16 of" changed to "Step 61 of" in the generated file, tests and check both passed. The unmodified script exits 1 on that same edit.
- Test: in `cmd/generate`, `run([]string{"../../tokens"}, output)` equals the bytes of `tokens/generated/neutral.tokens.json`. This catches the stale file, not the script fault itself. Catching that needs a test that runs the script on a stale copy; I did not write one.

**M5: a role is declared in the primitive file, hidden by the themes. Survived.**
- `tokens/primitive.tokens.json`, new top-level member: `"color": {"text": {"primary": {"$description": "Ink.", "$value": "{primitive.brand.accent}"}}}`.
- Causes: both themes override it, so no resolved view shows it. A developer who edits it sees no effect, and a tool that reads only the primitive set gets orange body text. The reader refuses a path declared by two set files, but not one declared by a set and a modifier.
- Test: the only top-level member of `primitive.tokens.json` without a `$` is `primitive`.

**M6: the changelog says a living role is removed. Survived.**
- `CHANGELOG.md`, appended: `### Removed`, then ``- `color.text.placeholder`.``
- Causes: products are told to drop a role that still exists. `TestChangelogNamesTheRoles` uses the removed names only to excuse missing roles, never the reverse.
- Test: no current role name is in `removed`. This must allow a role removed in one release and added again later.

**Extra, beyond the six you asked for: data series reversed in dark. Survived.**
- `tokens/theme/dark.tokens.json`: `color.data.series.1` 86 → 70 and `.4` 70 → 86, with the same edit in `signedRoles`.
- Causes: `.1` is described as "the strongest of the four in each theme" and `.4` as "the faintest". Both become false.
- Test: the lightness distance from the page falls from series 1 to series 4 in every view.

## False promises

**R1: `CHANGELOG.md`, on the primitives: "Their descriptions say the intent, never a measure."** False for the neutral steps, which that sentence includes. Their descriptions read "Step 16 of primitive.neutral, …", and a step is its lightness in hundredths (doc of `Ramp.At`). The test covers only the primitives written by hand.
`jq -r '.primitive.neutral["16"]."$description"' tokens/generated/neutral.tokens.json`

**R2: `color.text.display`: "held at or under Lc 90."** False in light on `color.surface.raised`, where it is Lc 91.4. On the light page it is 85.4, and it stays under 90 on page, raised and pressed in dark and Brand. Raised is also "the plate of a figure", so a large title can land on it. Either name the page in the sentence, or change a value. This uses the APCA 0.98G-4g formula, which I checked against its known value (#888 on #fff = 63.06). The command takes the two colours as 8-bit sRGB:
`python3 -c 'Y=lambda *c:sum(k*(v/255)**2.4 for k,v in zip((.2126729,.7151522,.072175),c));print(((Y(253,251,254)**.56-Y(65,65,76)**.57)*1.14-.027)*100)'`

**R3 (minor): the primitives "give the roles their colours" (`CHANGELOG.md`) and "semantic tokens alias them" (`primitive.tokens.json`).** Not true of `primitive.brand.accent`: no role aliases it and the rule does not use it. The command prints nothing:
`grep -rn 'brand\.accent' tokens/theme tokens/context tokens/rules`

I ran the usage text of `scripts/generate` and found nothing false: exit 65 with the file untouched on a broken rule, 1 for a stale or absent file with `--check`, 0 when in line, 0 for `--help`.

The trial tests are `proposed_test.go` and `proposed_main_test.go` in `/home/andreaaazo/.claude/jobs/24bba382/tmp/mutation/tools/`. They are drafts: not linted, and without license headers.
