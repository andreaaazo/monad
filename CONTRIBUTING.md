<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

<h1 align="center">
   <img src="https://github.com/andreaaazo/monad/blob/main/assets/logo/lockup-horizontal/png/monad_lockup-h_full-colour_on-paper_4096.png" width="200px">
   <br>
   <br>
   Contributing
   <br>
   <h4 align="center">
From a fresh clone to a merged pull request.
   </h4>
</h1>

<p align="center">
  <a href="#setup">Setup</a> •
  <a href="#making-a-change">Making a Change</a> •
  <a href="#names">Names</a> •
  <a href="#when-a-check-fails">When a Check Fails</a> •
  <a href="#where-things-go">Where Things Go</a>
</p>

---

## Setup

You need Linux on x86_64, the only platform the tools are locked for, with
Git, [mise](https://mise.jdx.dev/getting-started.html) and
[Nix](https://nixos.org/download). Everything else is pinned in the repository.

```bash
git clone git@github.com:andreaaazo/monad.git
cd monad
scripts/bootstrap # Installs Task
task bootstrap    # Installs the pinned tools of every module
task verify       # Runs everything CI runs: it must pass before you start
```

If `task` is not found, [activate mise](https://mise.jdx.dev/getting-started.html)
in your shell. `task --list` shows every command.

GitHub refuses unsigned commits on every branch. To sign them with your SSH
key:

```bash
git config --global gpg.format ssh
git config --global user.signingkey ~/.ssh/id_ed25519.pub
git config --global commit.gpgsign true
```

Then add the same public key to GitHub as a **Signing Key**: the one you use
to push is an Authentication Key, and does not count.

## Making a Change

1. Branch off `main`:

   ```bash
   git switch main && git pull
   git switch --create feat/short-description
   ```

2. Commit as you go. `task fmt` formats the whole repository, and
   `task commit` asks for the type, the scope and the subject, then commits
   what is staged.
3. Run `task verify`, then push and open a pull request with the template
   filled in. Open it as a **draft** while the work is not finished: CI runs
   on drafts too.
4. If `main` moved in the meantime, bring your branch up to date:

   ```bash
   git fetch origin && git rebase origin/main
   git push --force-with-lease
   ```

A pull request can be merged when:

- `Gate`, which needs every CI job, and `GitGuardian Security Checks` pass
- the branch is up to date with `main`
- every review conversation is resolved
- the [code owner](.github/CODEOWNERS) has approved it

The only way to merge is **squash**: one pull request becomes one commit on
`main`, so keep each one to a single topic.

## Names

Commits and pull request titles follow
[Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/), and CI
checks both: `type(scope): subject`.

| Part | Rule |
| --- | --- |
| `type` | `feat`, `fix`, `docs`, `refactor`, `perf`, `test`, `build`, `ci`, `style`, `chore` or `revert` |
| `scope` | required: `monados`, `checks`, `commits`, `monad-yamlfmt`, `mise`, `deps`, `readme`, or `repo` for anything else |
| `subject` | all lowercase, with no punctuation at the end |
| Whole line | 100 characters at most, with the ` (#123)` GitHub adds to a title |

```text
feat(monados): add the network slice       valid
feat(monados): Add the network slice.      uppercase letter, final dot
add the network slice                      no type, no scope
```

The squash commit takes the pull request title, or the commit message when
the pull request has a single commit: both must be right.

Branches are named `type/short-description`, for example
`fix/lock-check-message`.

## When a Check Fails

Every CI job runs one task, so you can reproduce it locally:

| CI job | Run | Usual fix |
| --- | --- | --- |
| Checks | `task check` | `task fmt` for the formatting. `task docs` in `monados/` when `docs/options.md` is not in line. `task annotate` when a license is missing |
| Commits | `task lint:commits` | `git commit --amend` for the last commit, `git rebase --interactive origin/main` for an older one, then `git push --force-with-lease`. A wrong title is edited on GitHub |
| Lockfiles | `task lock:check` | `task lock`, then commit the lockfiles |
| Test | `task test` | fix the code, or the test when the behaviour changed on purpose |
| Disks, in the Disks benchmark workflow | `task bench:disks` in `monados/` | the message names what `monados/modules/disks/layout.nix` lost. It needs KVM and runs on `main` after the merge, so the fix is a new pull request |
| Wi-Fi, in the Wi-Fi benchmark workflow | `task bench:wifi` in `monados/` | the message names the setting of `monados/modules/network/` that lost its effect. It needs KVM and runs on `main` after the merge, so the fix is a new pull request |

When GitGuardian finds a secret, revoke it first: it is public from the moment
it is pushed, and deleting it in a new commit does not hide it.

## Where Things Go

| Path | What it is | Before you change it |
| --- | --- | --- |
| `monados/` | the NixOS configuration of every machine | read [`monados/CLAUDE.md`](monados/CLAUDE.md): the architecture, and every decision with its reason |
| `tools/checks/` | formatters and linters of the whole repository | a stricter rule must pass on every existing file |
| `tools/monad-yamlfmt/` | the YAML formatter, in Go | every change comes with its test |
| `tools/commits/` | the rules for commit messages | a new module adds its scope here |
| `assets/` | logo and brand book | export from the masters in `source/`, never edit an export |

- **Versions** are pinned, and Renovate updates them. If you change one by
  hand, run `task lock` and commit the lockfiles with it.
- **Licenses**: every file carries an SPDX header. `task annotate` adds the
  missing ones. Run it before you commit a new file, but give a generated file
  a `.license` file next to it instead.
- **Vulnerabilities** are never reported in an issue: see
  [`SECURITY.md`](SECURITY.md).
- Everyone who takes part follows the [`CODE_OF_CONDUCT.md`](CODE_OF_CONDUCT.md).
