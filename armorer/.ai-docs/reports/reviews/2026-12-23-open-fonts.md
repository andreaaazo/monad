<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of the open fonts, 2026-12-23

- Skill: /revisiona
- Commit: `85079f8`, in the worktree `.claude/worktrees/open-font-files`, on `09bae16`; the default branch is at `d3f0c68`.
- Reviews: the whole change of that worktree, `feat(armorer): add the four open font families`, the second increment of `.ai-docs/reports/designs/2026-12-23-open-fonts.md`.

## Verdict

- **Ready with fixes.** No finding is blocking. Two important ones stand, each with a fix that was tried and the check that proves it.
- The files are right: the 28 files of the commit are the ones the user approved, byte for byte, and the ones of their origins. What is weak is the check in front of the push, and one test of the licences.
- Level: full. This is the first review of this change; its design had its own.

## Findings

Gravity by the "Scale of gravity" of the checklist. The *door* is the block of commands of `.ai-docs/code/fonts.md` that checks the fonts and pushes them. The *trial* is a copy of the repository with another copy on the disk as its remote; each fault below was run there.

1. **The door checks the disk, and the push sends the commit** (`.ai-docs/code/fonts.md:97-103`; its reasons at lines 105 to 109 and 163).
   - Between the two stands only `git status`, and it can be wrong. Each case below was run: the tests are green, and the push goes out.

     | Case | What goes out |
     | --- | --- |
     | `git status` fails, for a wrong value in the Git settings: its empty answer reads as "clean" | another font under a listed name |
     | a file marked `assume-unchanged`, which Git then never compares | another font under a listed name |
     | a font hidden by `.git/info/exclude`, or by `status.showUntrackedFiles=no` | the family without that file |

   - The first case breaks the line that this same change adds to the checklist: a check that reads the output of a command fails when that command fails. The review of the design had refused to read the commit, because "the clean tree already makes the disk, the index and the commit the same": that was wrong.
   - Not blocking: no file is in any of these states today, and the files of `85079f8` were compared one by one, from the commit. But what goes out does not come back.
   - Fix: run the tests and the check against the origin on a fresh copy of the commit, so that the disk is the commit. The two looks at `git status` go away. The first block keeps `check_origin` and loses the call at its end; then:

     ```bash
     check_commit() (
       copy=$(mktemp -d) &&
         trap 'rm -rf -- "${copy}"' EXIT &&
         git clone --quiet . "${copy}/commit" &&
         cd "${copy}/commit" &&
         export MISE_TRUSTED_CONFIG_PATHS=${copy} &&
         armorer/scripts/test &&
         check_origin
     )
     ```

     ```bash
     git fetch origin main &&
       { [[ $(git rev-list --count HEAD --not --remotes=origin) == 1 ]] ||
         { echo 'not one new commit: squash them first' >&2 && false; }; } &&
       check_commit &&
       task verify &&
       git push --set-upstream origin HEAD
     ```

   - Why not the others. Comparing each listed file with the commit (critic A) misses a font hidden outside `armorer/fonts/`. Keeping the exit of `git status` (critic B) misses `assume-unchanged`. Both together are longer, and still miss the font outside. A script in `scripts/` would be read by ShellCheck, whose rule SC2312 names the first case; but it costs about a hundred lines of template for nine that run only when a font changes.
   - What it gives up: a file left out of the commit no longer stops the push. It is not published, and CI sees what is missing.
   - Check: in Bash and in zsh, the right commit goes out, and each case of the table stops, as do a font hidden in `../monados/` and another commit in a list hidden on the disk. On the real commit, without the push: 6 packages and 32 lines `ok` in both shells. It adds about 1 s.
   - Important. Reproduced. Found by critics A and B, and the author, who had only the first case and held it to be minor.

2. **A licence that reserves its name passes the test that says it refuses one** (`fonts/fonts_test.go`, `isLicensed` and `TestEachLicenseFaultIsFound`).
   - The test looks for the reserved name only on the first line, after the address. Real licences also put it on the second: `ofl/ptsans/OFL.txt` of `google/fonts` does.
   - A new version with such a text would be recorded as `OFL-1.1-no-RFN`, a false licence, with every check green. A converted or corrected copy under that name would then break the licence.
   - The four texts of today reserve nothing, on any line.
   - Fix: the expression ends with an empty line, `\)\n\n` in place of `\)\n`, and the table gets the row "a name reserved below".
   - Check: with the row alone, `a name reserved below is taken`; with both, green on the four real texts.
   - Important. Reproduced. Found by critic B.

3. **A path with `..` leaves the repository of the list, and the check against the origin says `ok`** (`fonts/fonts.schema.json:26`).
   - `curl` resolves `/../` before it asks. A file of Inter, written in the list as a file of Barlow, gave 32 `ok` and green tests. `.ai-docs/code/fonts.md` says that a fork given as the origin is red: not by this way.
   - Fix: the pattern `^([^/.][^/]*/)*[^/.][^/]*\.(ttf|woff2)$`, which refuses a part of the path that starts with a dot, and a row for it in `TestSchemaRefusesEachFault`.
   - Check: the list of today passes, that path is refused.
   - Minor: no path has one today, and the address that the door prints shows it. Reproduced. Found by critic B.

4. **The door has no form for a second push to the same pull request** (`.ai-docs/code/fonts.md:98`).
   - It wants one commit over `origin/main`. A fix of an open pull request is a second one, so the door refuses it, and the way that is left is a push with no check.
   - Fix: in the block of finding 1, the count is of the commits that the forge does not have yet: one at the first push, one at each fix. `/consegna` now asks the same test for a fix ("To decide").
   - Check: a first push and a fix after it go out; a fix that brings a font stops, and so does a font added by one commit and removed by the next.
   - Minor. Reproduced. Found by critics A and B.

5. **The door stops without a word** (`.ai-docs/code/fonts.md:98-100`).
   - A second commit or a new file gives exit 1 and no message. Principle 5 asks that each message say what failed.
   - Fix: in the block of finding 1. The one condition that is left says so; the tests and the check against the origin already name the file.
   - Minor. Reproduced. Found by critic A.

6. **REUSE takes four pieces of the test for holders of its copyright** (`fonts/fonts_test.go`).
   - `reuse lint --json` lists, beside the real holder, texts such as `Copyright 2017", "Copyright (c) 2017", 1)`. The lint stays green, but whoever reads the licences of the repository by a tool reads them.
   - Fix: `// REUSE-IgnoreStart` before `package`, away from the `nolint` line, and `// REUSE-IgnoreEnd` at the end, the directives of REUSE itself.
   - Check: one holder is left, and the lint is green.
   - Minor. Reproduced. Found by the author.

7. **The change meets the default branch in one point** (`.ai-docs/topics/design.md`, "Full ARC Gold").
   - `d3f0c68` rewrote the same point: it names the new engine of the contrast, and still says that Gold waits for the fonts. Either side taken whole loses a true fact.
   - Fix, for `/consegna`: the text of the default branch, with "the fonts, which are in `fonts/`". Nothing else conflicts; the tests of the two together are green.
   - Minor. Reproduced. Found by critics A and B, and the author.

8. **Barlow Thin and ExtraLight declare the weights 250 and 275 inside, not 100 and 200.**
   - A page gives each file its weight by hand, so nothing breaks there. A program that reads the weight from the file sees another one.
   - Fix: one line in "Open points" of `.ai-docs/code/fonts.md`, for the foundations of the type.
   - Minor. Verified in the files. Found by the author.

Right as it is, tried and not broken:

- The commit holds 24 fonts and no other binary file, 2,907,221 bytes in all, none of them a link or a program.
- Each font names its own family, its version and the licence; none forbids its embedding (`fsType` 0). Nothing of DIN Next W1G or Tiempos.
- The licence text is the one of SPDX 3.29.0, and `reuse lint` gives each family its holder.
- The guard names a font seeded in `../monados/` under another name.
- The change does what was agreed: no weight is fixed, no token changes, nothing reads the fonts.

## Doors

- **One-way: 24 fonts and 4 licence texts, in a public repository.** It opens at the push. The user approved the exact list on 2026-12-23. Its test before the release is the door, which finding 1 closes. It needs no backup, since nothing of the user changes.
- Every other change is a two-way door.

## Since the last review

`.ai-docs/reports/reviews/2026-12-23-design-open-fonts.md`, the review of the design, left five findings to this change:

| Finding | State |
| --- | --- |
| 2, the door is a gate | the check fails by itself and is joined to the push; what is left is finding 1 |
| 4, the command after the merge | fixed: `task --dir armorer test:unit` runs from the root |
| 10, an annotated tag | fixed: Literata 3.102 has two lines, and the last names the commit |
| 11, two files of one name | fixed, with a test |
| 13, the place of the guard and its message | fixed |

## Checks

- Fast checks, `task check` from the root: green. `CLAUDE.md` and `AGENTS.md` are equal.
- Unit tests: green, 6 packages, `fonts` in 0.1 s; green too with `d3f0c68` merged in a copy, 7 packages.
- The first block of the door, as written: 32 `ok`, exit 0.

## Independent critique

- Level: full, because the push publishes files that cannot be called back.
- Critic: `.claude/agents/critic.md`, twice: A with the first half of the checklist, B with the second.
- Count A: 4 findings: 4 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 140,634 tokens, 4.4 minutes.
- Count B: 6 findings: 6 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 141,823 tokens, 4.8 minutes.
- Author: 4 notes, written before the first reply arrived. Findings 6 and 8 are the author's alone.
- The briefs and the replies, word for word: `.ai-docs/reports/reviews/2026-12-23-open-fonts/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted: finding 1, as important | rerun: both cases go out; the files of the commit give 27 right and 1 wrong | as "To decide" |
| A2 | Accepted: finding 4 | rerun: refused | as "To decide" |
| A3 | Accepted: finding 5 | rerun: exit 1, no message | |
| A4 | Accepted: finding 7 | the merge, tried before the reply | |
| B1 | Accepted: finding 1 | rerun: exit 1 while `git status` works, exit 0 and pushed when it fails | `held:` `.claude/skills/revisiona/checklist.md`, "Tests": the line on the output of another command, added by this same change |
| B2 | Accepted: finding 2 | rerun: green with the name on the second line; the text of PT Sans, read | `held:` `.claude/skills/implementa/SKILL.md`: an input of the place it meets in real use. The same line had failed in M5 of the implementation, so the next rung is a test: the new row |
| B3 | Accepted: finding 1 | rerun: pushed without JetBrains Mono | |
| B4 | Accepted: finding 3 | rerun: tests green, 32 `ok` with the file of Inter | |
| B5 | Accepted: finding 4 | the two texts, read; the second push, tried | as A2 |
| B6 | Accepted: finding 7 | as A4 | |

### To decide

| # | Question | Answer of the user, 2026-12-23 |
| --- | --- | --- |
| 1 | In "Report" of `.claude/skills/consegna/SKILL.md`, the test of a door that opens at the push becomes "run on a fresh copy of the commit and joined to the push by `&&`, for a fix of an open pull request too"? It would have caught findings 1 and 4. The class came back: finding 2 of the review of the design asked that the test read the commit, and the line written then did not say so. | "Aggiungila". Written in this commit. No case in `.ai-docs/evals/`: they test the two reviews, and this review caught both faults |

### Rebuttal

None: no finding was rejected.

## Sources

All read on 2026-12-23.

- The commit `85079f8`, whole; ADRs 0028 and 0033; the design, its review and the report of the implementation; `/consegna` and the checklist.
- The 28 files and the four tags at their origin, by `curl` and `git ls-remote`; the tag 3.102 of `googlefonts/literata`.
- `google/fonts`, `ofl/ptsans/OFL.txt`, on `main`.
- The 24 fonts, by fontTools 4.61.1.
- REUSE 6.3.0, and ShellCheck 0.12.0 with the rules of `../tools/checks/config/bash/shellcheckrc`.

Not verified:

- The door as a whole, with the real `task verify` and the real push: for `/consegna`. Its parts were run apart, and its order in the trial.
- The rendering on Windows, on macOS and on paper, as in the design.
