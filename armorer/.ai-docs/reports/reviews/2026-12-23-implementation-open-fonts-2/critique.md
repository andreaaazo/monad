<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the open fonts, increment 2, 2026-12-23: the trial

A part of `.ai-docs/reports/reviews/2026-12-23-implementation-open-fonts-2.md`. It holds, word for word, the brief and the reply of the mutation trial. The verdicts are in the report.

## Brief M

You run a mutation trial on a change that brings 24 font files and 4 licence texts into a public repository. What a push publishes there cannot be called back, so its checks must refuse every wrong file, and every wrong record of a file. Your job: make four to six small faults that a careless edit could make, each alone (a value changed, a condition inverted or dropped, an element left out, a call replaced by a like one), run the checks on each, and tell which one failed or that the fault survived.

Your own copy is the clone `/home/andreaaazo/.claude/jobs/fe8f21ec/tmp/inc2/trial/repo`. Work only there and in new folders beside it, under `/home/andreaaazo/.claude/jobs/fe8f21ec/tmp/inc2/trial/`: write nothing anywhere else, never in `/home/andreaaazo/Dev`. The change under trial is its last commit (`git show --stat HEAD`): `armorer/fonts/` (the list `fonts.json`, its schema `fonts.schema.json`, the tests `fonts_test.go`, the files), four blocks of `REUSE.toml`, `LICENSES/OFL-1.1-no-RFN.txt`, and the docs, with the two blocks of commands of "The door" in `armorer/.ai-docs/code/fonts.md`.

Read first, in the clone: `armorer/CLAUDE.md`, `armorer/.ai-docs/principles.md`, "Tests" of `armorer/.claude/skills/revisiona/checklist.md`, `armorer/.ai-docs/code/fonts.md`, findings 2, 4, 10 and 11 of `armorer/.ai-docs/reports/reviews/2026-12-23-design-open-fonts.md`, then the change.

Run the unit tests from `armorer/` with `TMPDIR=/home/andreaaazo/.claude/jobs/fe8f21ec/tmp/inc2/tmp MISE_TRUSTED_CONFIG_PATHS=/home/andreaaazo/.claude/jobs/fe8f21ec/tmp scripts/test`. For `REUSE.toml` and the licences, from the root of the clone: `mise x 'pypi:reuse@6.3.0~uv~cf4795fa0a512765' -- reuse lint`. The first block of "The door" reads four public repositories on GitHub, about 32 requests: run it at most three times. Never run its second block: nothing is pushed. Restore everything after each fault (`git checkout -- . && git clean -fdq`).

Choose the faults you think are the likeliest to survive and the most harmful: a wrong or commercial font, a false record of its origin, or a wrong licence, that would then go out in silence. For fonts to seed, use free ones from `/usr/share/fonts`. Beside the faults, say in at most three remarks what else you saw wrong: a claim of `armorer/.ai-docs/code/fonts.md` that is false, a state of the repository where a check breaks, a command that does not do what its text says. Each with the command that shows it.

Rules: no `WebFetch`, no long test, no command over a minute, no push, no privileges. Do not fix anything.

Return, in English:

| # | Fault (the exact change) | Result: the check that failed and its message, or "survived" | What a survivor would let through |
| --- | --- | --- | --- |

Then the remarks, numbered R1 to R3, each with its command and output.

## Reply M

**Result: six faults, five survived every check you listed. The sixth is stopped only by the door.** The unit tests and `reuse lint` exit 0 on all six. The weak points are the door, the licence record and symlinks. I made no mutant of the Go code: reading its tables, I found no harmful one likely to survive.

"Door" is the first block of "The door", taken byte for byte from HEAD.

| # | Fault (the exact change) | Result: the check that failed and its message, or "survived" | What a survivor would let through |
| --- | --- | --- | --- |
| 1 | **A failed download is recorded.** In `fonts.json`, the key `fonts/woff2/Barlow-Bold.woff2` becomes `fonts/webfonts/Barlow-Bold.woff2` (a path that does not exist), with the digest `e3b0c442…b855`. `barlow/Barlow-Bold.woff2` is 0 bytes. | **Survived everything, door included.** Live run: 32 `ok`, exit 0, with `ok …/fonts/webfonts/Barlow-Bold.woff2`. The only sign is `curl: (22) The requested URL returned error: 404` on stderr. A fresh clone of the committed fault is green too, so CI would not catch it. | An empty file as Barlow Bold, with an origin that is a 404. Cause: the door hashes the output of `curl` and ignores its exit status, so any failed fetch equals the hash of nothing. `TestEachChangedFileIsFound` covers this case (`missing.txt: {nothing}`); the door does not. |
| 2 | **Wrong file as the licence.** In `jetbrains-mono.license`, `OFL.txt` becomes `AUTHORS.txt` with its true digest `33f99c94…`. The real `AUTHORS.txt` of the same commit replaces `OFL.txt`, staged. | **Survived everything.** Door live: 32 `ok`. | JetBrains Mono published without its licence and copyright notice, which the OFL asks for with each copy. The schema takes any one `*.txt` in the root, and no check reads the text. |
| 3 | **A fork as the origin.** Barlow `repository`: `https://github.com/jpt/barlow` becomes `https://github.com/googlefonts/barlow`, a real fork created on 2026-12-01. | **Survived everything.** Door live: 32 `ok`; the fork has the tag and serves the 19 files. | A false origin. The schema takes any owner on GitHub, and nothing compares the list with the URL in `REUSE.toml`. By inference, not tried: a stranger's repository with a tag and other fonts would pass too, if the list and files agree with it. |
| 4 | **A glob one folder too wide.** In the last block of `REUSE.toml`, `armorer/fonts/literata/**` becomes `armorer/fonts/**`. | **Survived.** `reuse lint`: 1660 / 1660, "compliant", exit 0. The door does not read this file. | `reuse lint --json` then gives the Literata authors as holder of Barlow, Inter and JetBrains Mono, and puts `fonts.json`, its schema and `fonts_test.go` under the OFL in place of the AGPL. `fonts.md` admits that a wrong holder or identifier is not seen. It does not name a wide glob, where the other three blocks still read correctly. |
| 5 | **A link in place of the copy.** `barlow/Barlow-Bold.woff2` is a symlink to the same bytes elsewhere on the machine (`ln --symbolic` for `cp`), staged. | **Survived every check before the push.** `os.ReadFile` follows the link, the guard sees a listed name, and `fonts.json` is unchanged, so the door's answer is too. In a fresh clone with the target absent, the unit tests fail: `Barlow-Bold.woff2 is not the one file that … records`. So CI is red, but after the push. | No font, and a public link whose text is an absolute path of the user's home (Git mode `120000`). |
| 6 | **Another font under a listed name, hash made to agree.** `barlow/Barlow-Bold.woff2` is `MaterialIcons-Regular.woff2` from `/usr/share/fonts`, and its digest in the list becomes `5743ed3d…`. | **Caught by the door alone:** `WRONG https://raw.githubusercontent.com/jpt/barlow/b4726ddf…/fonts/woff2/Barlow-Bold.woff2`. I ran only that address. The door's `awk` exits 1 on 31 `ok` and 1 `WRONG`. | As `fonts.md` says, only the check against the origin sees it. No task or workflow runs that check, so a commercial font passes everything if the push skips the block. |

## Remarks

**R1. `fonts.md` ends with a leftover placeholder,** which principle 5 forbids. The change adds it, as the last line under "Open points".
```
$ git show HEAD:armorer/.ai-docs/code/fonts.md | grep -n PLACEHOLDER
162:- PLACEHOLDER
$ git show HEAD~1:armorer/.ai-docs/code/fonts.md | grep -c PLACEHOLDER
0
```

**R2. A clean tree does not prove that the commit holds what the tests read.** `fonts.md` relies on this ("A clean tree, since the tests read the disk and the push sends the commit"). If a global ignore covers `*.ttf`, the two JetBrains Mono files can be missing from the commit while the tree looks clean and the tests pass.
```
$ git rm --cached -- 'armorer/fonts/jetbrains-mono/*.ttf' && git commit --amend --no-edit
$ GIT_CONFIG_GLOBAL=<file with excludesFile holding "*.ttf"> git status --porcelain
(empty)
$ scripts/test                      -> exit 0
$ git ls-tree -r --name-only HEAD armorer/fonts/jetbrains-mono
armorer/fonts/jetbrains-mono/OFL.txt
$ scripts/test   (in a fresh clone) -> exit 1, both .ttf "is not the one file that … records"
```
CI catches it, but after the push. No wrong font goes out: the list names two files that are not there.

**R3. The guard misses two font formats that "What the guard does not see" does not name:** SVG fonts and PCF bitmap fonts. `fonts.md` opens by calling the test the one that "keeps every other font out of the repository". I put one seed of each format in `monados/`.
```
$ scripts/test | grep 'is not in'
monados/seed-eot.bin, seed-otf.bin, seed-ttc.bin, seed-ttf.bin, seed-woff.bin, seed-woff2.bin   (all refused)
not reported: seed-t1.bin (Type 1, documented), seed-pcf.bin, seed-svg.svg
$ sed -n '/^## What the guard/,/^The review/p' armorer/.ai-docs/code/fonts.md | grep -i 'svg\|pcf\|bitmap'
(nothing)
```
The SVG seed is a one-glyph `<font>` I wrote by hand; the PCF one comes from `/usr/share/fonts`.

## How it was run

- **Restoring:** the permission system blocked my first command, which ended with `git checkout -- . && git clean -fdq`. I did not retry it. Each fault got its own fresh clone, and `trial/repo` is untouched and still at `69cffa3`.
- **Requests:** three full runs of the door, on faults 1, 2 and 3. Beyond them, three single requests: `AUTHORS.txt`, the list of Barlow's forks from the GitHub API, and the one address of fault 6.
- **Exit status of the door on faults 2 and 3:** my live command lost it. I saw 32 `ok` lines live, then ran the same block with local stand-ins for `curl` and `git ls-remote`: exit 0 in Bash and in zsh.
- **Not run:** `task verify`, and the second block. I found no task or workflow that runs the check against the origin.
- **Nothing was pushed or fixed.** The folders `f1` to `f6`, `s1` to `s3`, `ci-*`, `scratch` and `tools` remain in `/home/andreaaazo/.claude/jobs/fe8f21ec/tmp/inc2/trial/` and can be deleted.
