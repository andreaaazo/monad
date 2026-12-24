<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the open fonts, 2026-12-24: the mutation trial

A part of `.ai-docs/reports/reviews/2026-12-24-implementation-open-fonts.md`. It holds, word for word, what the trial was given and what it returned. The verdicts are in the report.

## Brief M

You run a mutation trial on a change that fixes the checks in front of a push. That push brings 24 font files and 4 licence texts into a public repository, and what it publishes cannot be called back, so the checks must refuse every wrong file, and every wrong record of a file. Your job: make four to six small faults that a careless edit could make, each alone (a value changed, a condition inverted or dropped, an element left out, a call replaced by a like one), run the checks on each, and tell which one failed or that the fault survived.

Your own copy is the clone `/home/andreaaazo/.claude/jobs/fe8f21ec/tmp/inc3/trial/repo`; its remote `origin` is a bare repository on the disk beside it, `remote.git`. If the clone is not there yet, wait a few seconds. Work only there and in new folders beside it, under `/home/andreaaazo/.claude/jobs/fe8f21ec/tmp/inc3/trial/`: write nothing anywhere else, never in `/home/andreaaazo/Dev`. The change under trial is its last commit (`git show HEAD`): the pattern of `files` in `armorer/fonts/fonts.schema.json`, `isLicensed` and the new rows of the tables in `armorer/fonts/fonts_test.go`, and "The door" of `armorer/.ai-docs/code/fonts.md`, now three blocks of commands: `check_origin`, `check_commit` and the push. The fonts, their list and the guard came with the commit before the last two.

Read first, in the clone: `armorer/CLAUDE.md`, `armorer/.ai-docs/principles.md`, "Tests" of `armorer/.claude/skills/revisiona/checklist.md`, `armorer/.ai-docs/code/fonts.md`, findings 1 to 6 and 8 of `armorer/.ai-docs/reports/reviews/2026-12-23-open-fonts.md`, then the change.

Run the unit tests from `armorer/` with `TMPDIR=/home/andreaaazo/.claude/jobs/fe8f21ec/tmp/inc3/trial/tmp MISE_TRUSTED_CONFIG_PATHS=/home/andreaaazo/.claude/jobs/fe8f21ec/tmp scripts/test`. For the licences, from the root of the clone: `mise x 'pypi:reuse@6.3.0~uv~cf4795fa0a512765' -- reuse lint`. `check_origin` reads four public repositories on GitHub, about 32 requests: run it for real at most three times, otherwise put a stand-in in its place and say so. The push block may run against the remote on the disk: check first that `git remote get-url origin` names `remote.git`, define `task() { :; }` in place of the long verify, and squash the last three commits into one on `origin/main`, as the delivery does. The faults of the door are faults in its commands, and faults in the commit it is given. Restore everything after each fault.

Choose the faults you think are the likeliest to survive and the most harmful: a wrong or commercial font, a false record of its origin, or a wrong licence, that would then go out in silence. For fonts to seed, use free ones from `/usr/share/fonts`. Beside the faults, say in at most three remarks what else you saw wrong: a claim of `armorer/.ai-docs/code/fonts.md` that is false, a state of the repository where a check breaks, a command that does not do what its text says. Each with the command that shows it.

Rules: no `WebFetch`, no long test, no command over a minute, no push but to the remote on the disk, no privileges. Do not fix anything.

Return, in English:

| # | Fault (the exact change) | Result: the check that failed and its message, or "survived" | What a survivor would let through |
| --- | --- | --- | --- |

Then the remarks, numbered R1 to R3, each with its command and output.

## Reply M

**Six faults: one caught, five survived.** Three survivors are in the door's commands, two in the commit it is given. Two of the five need attention first, because the unmutated door lets them through and the previous door would have refused them: fault 4 and remark R1.

**How it was run**
- **Baseline:** unit tests green (6 packages), `reuse lint` green. The real door on the right commit gave 32 `ok` over the network and pushed to the disk remote.
- **Controls:** with the unmutated door, each wrong commit used for faults 1 to 3 is refused, and so is a stray font in `monados/`. In zsh, the right commit goes out and the wrong font of fault 2 is refused.
- **Network:** `check_origin` ran for real twice (baseline and fault 5). Everywhere else, a stand-in for `curl` and `git ls-remote` served the files of the reviewed commit.
- **`task verify` was stubbed**, as you asked. "Survived" means the door exited 0 and the commit reached `remote.git`. Where I ran parts of the verify by hand, the table says so.
- The seeded font is Go Regular from `/usr/share/fonts`.

| # | Fault (the exact change) | Result | What a survivor would let through |
| --- | --- | --- | --- |
| 1 | `check_origin`: `exit !(ok == 32 && NR == 32)` becomes `exit !(ok == 32)`. Commit: a 25th font, `fonts/ttf/Barlow-Extra.ttf`, listed under Barlow with its own SHA-256 | **Survived**, exit 0, pushed. One `WRONG …/Barlow-Extra.ttf` line is printed among the 32 `ok`, and nothing acts on it. Unit tests and `reuse lint` are green on that commit. The real door refuses it | Any font added as an extra file of a family: false origin, false holder, false OFL |
| 2 | `check_commit`: the line `cd "${copy}/commit" &&` dropped. Commit: Go Regular as `Barlow-Bold.woff2`, with the right file put back on the disk | **Survived**, exit 0. The blob on the remote has the SHA-256 of Go Regular (`dd02d2f0…`). The copy is made and never read. In an untrusted clone, mise stops it by chance (`not trusted`, exit 69). `/home/andreaaazo/Dev/monad` is in mise's trusted list, so I repeated it in a trusted copy | All of finding 1 again: another font under a listed name |
| 3 | Push block: `== 1` becomes `!= 0`. Commits: one adds a font as `monados/logo.bin`, the next removes it | **Survived**, exit 0. Both commits are on the remote, with the font (140,308 bytes) in the first. The checks read only the last commit | A commercial font in the public history |
| 4 | Commit only, door unmutated: `armorer/fonts/fonts_test.go` left out of the commit (untracked on the disk) | **Survived**, exit 0. `go test ./...` passes with 5 packages instead of 6, and nothing counts them. With a font also added to that commit alone, it goes out too. On a fresh clone of the commit, the unit tests, `reuse lint`, `go mod tidy -diff` and CI's Go lint are all green | The 24 fonts with no guard, now or later in CI. The page says "CI sees what is missing": here it does not. The old door stopped on this, since `git status --porcelain` shows `??` |
| 5 | Commit only: Go Regular as `Barlow-Bold.woff2`, and its SHA-256 changed in `fonts.json` to match | **Caught by `check_origin`** (real network): `WRONG https://raw.githubusercontent.com/jpt/barlow/b4726ddf…/fonts/woff2/Barlow-Bold.woff2`, 31 `ok`, exit 1, nothing pushed. The unit tests are green, so only this check holds it | – |
| 6 | Commit only: the first line of Barlow's `OFL.txt` becomes `Copyright 2017 The Barlow Project Authors, with Reserved Font Name Barlow (https://github.com/jpt/barlow)`. Its SHA-256 and the holder in `REUSE.toml` follow, and the stand-in origin serves the same text | **Survived**, exit 0, `reuse lint` green. `[^\n]+ \(` in `isLicensed` takes anything before the address, and every row of the table puts the name after it | A font that reserves its name, recorded as `OFL-1.1-no-RFN`. Less likely than the others: in the licences on this machine that give an address, the name comes after it. The false words would also show in `REUSE.toml` |

**The schema pattern and `isLicensed`**
- I tried 14 more small edits on the unit tests alone. All five edits of the schema pattern are caught, by the new rows among others. So are five edits of `isLicensed`.
- Four survived:
  - Two are harmless: unescaped dots in the version, and `\s+` for `\n\n`.
  - The expected identifier cut to the prefix `"OFL-1.1`. The row "another license" only tries AGPL, which is far from the edge.
  - The guard's own `t.Errorf` changed to `t.Logf`.

**Remarks**

**R1. The page's recovery path publishes the wrong font a second time.**
- The page says "delete the branch, remove the file". If the branch is deleted on GitHub's side, the local `refs/remotes/origin/<branch>` stays, because `git fetch origin main` does not prune it. The count then takes the bad commit as one GitHub already has.
- Steps: push a commit with a font, delete the branch in `remote.git`, `git rm` the font, commit, then run the door unmutated.
```
git rev-list --count HEAD --not --remotes=origin   -> 1
git rev-list --count origin/main..HEAD             -> 2   (the old condition, which refused)
door exit: 0
main..open-fonts on the remote: b026b3d fix(monados): remove the logo
                                affc8e0 feat(armorer): …   (holds monados/logo.bin)
```
- After `git fetch --prune origin` the count is 2. Deleting with `git push origin --delete` also gives 2, since that removes the local ref.

**R2. "mise trusts the copy for this check alone" is false: the trust stays.**
- I ran the real door with an empty `MISE_STATE_DIR`. Afterwards `ls -l $MISE_STATE_DIR/trusted-configs` showed:
```
tmp.QjzVKzS6MS-commit-cc65… -> …/tmp.QjzVKzS6MS/commit
commit-armorer-255f…        -> …/tmp.QjzVKzS6MS/commit/armorer
```
- I recreated that folder with a `mise.toml` and ran `env -u MISE_TRUSTED_CONFIG_PATHS mise -C <it> env`. It printed `export PLANTED=ran`. A folder never trusted answers `not trusted`.
- The practical risk is small, since the folder name is random. But each run leaves two entries in the user's home.

**R3. With nothing committed, the door gives the wrong advice (minor).**
- `/consegna` leaves the work squashed and not committed. `git reset --soft origin/main`, then the push block, gives `not one new commit: squash them first`, exit 1. The refusal is right, but what is missing is the commit.

**Left behind**
- **Clone and remote:** `repo` and `remote.git` are untouched (HEAD `55e70e7`, clean). Every fault ran in copies beside them, now deleted. The scripts, extracted blocks and mutants are in `/home/andreaaazo/.claude/jobs/fe8f21ec/tmp/inc3/trial/harness/`. `bash wrong.sh KIND NAME`, then `bash run_door.sh NAME real|m1|m2|m3`, reruns faults 1 to 4. For fault 2, the copy must also be trusted by mise.
- **Outside the trial folder:** because of R2, the test commands left 41 trust links and 42 tracking links in `~/.local/state/mise/`. I did not remove them. This would, except for a few small `.monorepo` marker files: `find ~/.local/state/mise/trusted-configs ~/.local/state/mise/tracked-configs -lname '*/inc3/trial/*' -delete`
- **One refused command:** I tried to read the Git settings and remote refs of `/home/andreaaazo/Dev/monad`. The harness refused, and I did not retry. So I don't know whether that checkout holds stale `origin/*` refs or has pruning set, which matters for R1.
