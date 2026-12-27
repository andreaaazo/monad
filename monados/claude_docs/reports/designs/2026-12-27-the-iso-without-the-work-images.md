<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of the ISO without the work images, 2026-12-27

- Skill: /progetta
- Commit read: a5c42dbe

## Summary

- `armorer/.ai-docs` says of itself that no archive takes it, by `export-ignore` of Git: GitHub's archives obey, and Nix with `exportIgnore=1` in the address.
- The ISO loses 199 MB; an update downloads 6 MB, not 211. One more step after the first login makes the installed copy whole.
- It touches `scripts/`, `installer/` and `flake-modules/installer.nix`. Level: full, a critical part.

## Goals

Of the repository's 256.6 MB, 210.7 are 1234 PNG that prove Armorer's decisions.

- No work image on the ISO: its copy stays within 64 MiB. Today 245, then 15.
- Nothing needed is missing: the fast checks evaluate each host and the ISO from the very tree it carries.
- The installed copy becomes a true clone: after the printed steps, `git status` names only what the installer wrote.

## Non-goals

- Rewriting the history of `main`, 206 MB a clone (the user decided).
- An ISO in a release again (ADR 0066, the user decided).

## Choices

Drivers: 1 Resilient, an installation and its clone stay whole; 2 Verifiable, CI tries what a person builds; 3 Lightweight; 4 Essential.

### 1. What leaves

Compressed as in the ISO, the repository is 204.0 MB; 4.9 without the folder (chosen), and `r2d2` keeps its derivation; 1.8 with `monados/` alone, which loses on 1: the root files and Armorer's code are missing offline.

### 2. Where it is said

- `export-ignore` (chosen): archive and address give one hash, and a needed file left out is red by name before the merge. `installer/README.md` builds the ISO from GitHub's archive, which a flag in our scripts alone would not reach.
- Runner-up, a filter in `flake-modules/installer.nix`: updates stay at 211 MB, and that file is missed on the ISO only. Its case: no flag to forget, no dependence on GitHub, and Nix calls `exportIgnore` not recommended, since Git may change it. No hash of ours is locked on that tree, and the limit below stops a forgotten flag.
- `inputs.self.exportIgnore`: Nix refuses it.
- The file goes in the folder, `* export-ignore`: Armorer's rules let nothing outside name it.

### 3. The clone

```bash
git fetch origin
git reset --quiet "$(git config get monad.revision)" &&
  git ls-files --deleted -z ':(attr:export-ignore)' | git checkout-index -z --stdin
git branch --set-upstream-to=origin/main
```

- Today's steps would show 6469 files as deleted. The `&&` at the end makes the shell wait for the line that writes them back.
- Rejected: `checkout-index --all`, which exits 1 when the installer changed a known file; `reset --hard`, which erases what it wrote; a sparse checkout, where Armorer's docs are missing without a word; `.git` in the ISO, the weight again.
- Only marked files come back: one deleted on purpose stays deleted (ADR 0161).

### 4. The weight

- The copy becomes a derivation that fails past 64 MiB of files and names the largest folders. Each build of an ISO passes through it, and `test:unit` too, by `test-installer-answers`.
- Rejected: no limit, since 31 MB became 241 in four days unseen; a test on `git archive`, blind to an address without the flag; 32 MiB, which `claude_docs/` would reach in about a month.

## Conflicts

Lightweight beats Resilient: the clone needs one more step, with its test.

## Pre-mortem

- A new script had no flag: a test reads every address.
- A step skipped, and a commit deleted Armorer's docs: `&&`, then `git status`; a revert brings them back.
- The limit stopped an unrelated pull request: it names the folders, and `claude_docs/` can take the same attribute.

## Doors and blast radius

- All two-way: a revert restores the ISO and the archives.
- It reaches who installs, and each machine at its next update: wrong, the evaluation stops and the running system stays.

## Surface

None.

## Data and code

No machine chooses anything.

## Tests

- A needed file left out: `task check` and `test:unit`, through the flag. Tried: red, by name.
- The limit: new `test-installer-repository`, with 67108864 and 67108865 bytes, by `testBuildFailure`. Tried: red with 63 and with 65. It counts files alone: `du` adds folders, whose size depends on the disk.
- The flag: new `scripts/iso/test_build.py` reads every `git+file` address of `scripts/`.
- The clone: a Go test runs the printed steps, with no setting of the machine, on a changed file, a new host, a missing file and a deleted one: with the pinned Git in the installer's build, with the machine's in `go test`.
- The real ISO: `task test:iso`, after the merge.

## Plan

1. The ISO, about 350 lines (estimate):
   - `../armorer/.ai-docs/.gitattributes`, new, the only file there;
   - the address in `iso/build`, with its help, `test/iso`, `flake/check`, `test/unit`, `secrets/sync`, `secrets/owner`;
   - `installer/iso/repository.nix`, new, and `flake-modules/installer.nix`;
   - `tieFormat` in `install.go`, and Git in the build of `installer/program/default.nix`;
   - the tests above, and the literals of those there;
   - `code/flake.md`, `code/installer.md`, `topics/release.md`; ADR 0159 is written.
2. To Armorer, as a proposal for a work of its own: new renders in lossless WebP. Its ADR 0021 (the user decided) keeps each image beside its report; so does this.

The ways for the repository, with who loses and the way back:

- WebP (proposed): 55% less on 96 PNG, for a converter; a habit of Armorer; `dwebp`.
- `oxipng`: 18% less, for a tool; nobody.
- Fewer images: the proof of a claim; from history.
- LFS: light clones, for a tool and a monthly quota; who clones past it is blocked; commit the files again.
- A branch apart: no gain, a clone fetches it; links; merge it.
- A place outside: light clones, for a second store; the proof leaves its commit; copy back.
- CI without the folder: a second a job at the median, 15 at most, for lines in each checkout; Checks reads the folder; drop the lines.
- `git clone --filter=blob:none --sparse`: 9 MB of history, today, with no change; who works on Armorer; `git sparse-checkout disable`.

## Rollout

- Before the next release: `nix flake prefetch` of `github:` at the pushed commit and of the local address give one hash. If not, revert, or the limit stops who builds from `stable`, which until then keeps today's ISO.
- After it: `gh api repos/andreaaazo/monad/tarball/stable | wc -c`, about 6 MB.

## To decide

1. GitHub's ZIP files, releases included, lose the folder. Recommended yes; answer: yes, two-way (`manager-sessioni-claude`, which the user delegated).
2. WebP proposed to Armorer. Recommended yes; answer: yes, the same.

## Independent design

`Plan` chose the same mechanism and folder, but the file in the root, against Armorer's rules; a test on `git archive`; and `checkout-index --all`.

## Independent critique

- Level: full, because the change is in a critical part, `installer/`.
- Critic: `.claude/agents/critic.md`.
- Count: 7 findings: 7 accepted, 0 rejected, 0 to decide. Cost: 107k tokens, 4 minutes.
- Count A: 9 findings: 9 accepted, 0 rejected, 0 to decide. Cost: 141k tokens, 4 minutes.
- Plan: no option missed; it changed no choice.
- 1, important: nobody had seen GitHub obey a mark inside a folder. Accepted: seen on `cakephp/cakephp`; the hash is compared before the release.
- 2 and A1, important: CI without the folder was rejected for the wrong reason. Accepted: measured, it gains a second a job.
- 3 and A2, important: no cost, loser or way back for each way. Accepted: the list has them, with the partial clone.
- 4 and A6, important: both texts past their budget. Accepted: cut.
- A3, important: no test held the number 64. Accepted: `test-installer-repository`, tried.
- A4, important: one run of the Go test has no pinned Git. Accepted: said, and the settings of the machine shut out.
- A5, important: the help of `iso/build` would be false. Accepted: in the plan.

## Sources

Read on 2026-12-27 with `gh`, unless said.

- NixOS/nix 2.35.6: `git.cc`, `git-utils.cc`, `github.cc`, `fetchTree.cc`, `flake.cc`. git/git v2.56.1: `gitattributes.adoc`, `git-checkout-index.adoc`.
- github/docs 4810584f: source archives, limits, LFS billing. actions/checkout v7.0.1: `README.md`.
- Archives of `composer/semver`, `cakephp/cakephp`. CI: 224 checkouts of four runs.
- Not verified: GitHub's archive of this repository with the mark; that Armorer's critics read WebP; the size of the whole ISO, not built.
