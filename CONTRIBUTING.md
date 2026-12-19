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
task verify       # Runs everything CI runs on a pull request but its title: it must pass before you start
```

The title of a pull request is linted on its own: `PR_TITLE='<title>' task lint:title`.

If `task` is not found, [activate mise](https://mise.jdx.dev/getting-started.html)
in your shell. `task` shows the commands of the folder you are in: the root has
the ones for the whole repository, and each module has its own.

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
| `scope` | required: `monados`, `checks`, `commits`, `maps`, `monad-yamlfmt`, `mise`, `deps`, `readme`, or `repo` for anything else |
| `subject` | all lowercase, with no punctuation at the end |
| Whole line | 92 characters at most: GitHub adds ` (#123)` to a title, and 100 is the limit |

```text
feat(monados): add the network slice       valid
feat(monados): Add the network slice.      uppercase letter, final dot
add the network slice                      no type, no scope
```

The squash commit takes the pull request title, or the commit message when
the pull request has a single commit: both must be right.

Branches are named `type/short-description`, for example
`fix/lock-check-message`.

## How the Commands Fit Together

`task` lists the commands of the folder you are in. Some of them only run others:

<!-- map: commands -->

```mermaid
flowchart LR
    subgraph root ["The whole repository"]
        root_verify["verify"]
        root_verify --> root_check["check"]
        root_verify --> root_lint_commits["lint:commits"]
        root_verify --> root_lock_check["lock:check"]
        root_verify --> root_test_unit["test:unit"]
    end
    subgraph monados ["Only monados, in its folder"]
        monados_bench["bench"]
        monados_bench --> monados_bench_audio["bench:audio"]
        monados_bench --> monados_bench_boot["bench:boot"]
        monados_bench --> monados_bench_disks["bench:disks"]
        monados_bench --> monados_bench_memory["bench:memory"]
        monados_bench --> monados_bench_network["bench:network"]
        monados_check["check"]
        monados_check --> monados_docs_check["docs:check"]
        monados_check --> monados_flake_check["flake:check"]
        monados_test["test"]
        monados_test --> monados_test_unit["test:unit"]
        monados_test --> monados_test_slice["test:slice"]
        monados_test --> monados_test_host["test:host"]
        monados_test --> monados_test_iso["test:iso"]
        monados_verify["verify"]
        monados_verify --> monados_check["check"]
        monados_verify --> monados_lock_check["lock:check"]
        monados_verify --> monados_test_unit["test:unit"]
    end
```

<!-- end of map: commands -->

In the root, a command also runs the one of the same name in every module that has
it: `task check` checks `monados/` too.

## How CI Works

A change reaches the machines in three steps, each a workflow:

1. **CI** runs on every pull request, in about 2 minutes, and starts no virtual
   machine. Only its `Gate` job can stop a merge into `main`.
2. **monadOS** runs after every merge, in about 45 minutes, except the ones that bring
   only new results of the benchmarks. In virtual machines it tries single slices, uses
   every host, builds the ISO and installs a host from it, and starts **monadOS
   Benchmarks** once for each benchmark. Its `monadOS Gate` job is green only when all of
   them are, and without it nothing is published.
3. **monadOS Release** runs on Sunday evening, in a few minutes, and tests nothing
   again. It takes the last commit of `main` where CI and monadOS are green, checks that
   monadOS built its ISO, publishes that ISO, and moves the branch `stable` to that
   commit. It runs again on Monday morning, in case GitHub did not start it on Sunday;
   that run also publishes a commit that turned green since Sunday evening, and does
   nothing when `stable` is already on the last green commit.

A merge that changes the workflow of monadOS Release starts **monadOS Release Token**: it
takes the token of the release and publishes nothing, so a permission that GitHub does not
grant to `monad-release` shows at once, not at the next release.

After every merge, **Labels** adds to the pull request the label of the type of its
title, such as `feat` or `fix`, so the notes of the next release list each type under a
heading of its own (`.github/release.yml`). A pull request with no such label is listed
under "Other changes".

A monadOS that started always ends. Of the merges that come meanwhile only the last one
waits for its turn: the changes of the others are in it. So many merges in a row still
leave a green commit.

When a gate is red on `main`, or on the pull request of a bot, or when a workflow that
runs on a schedule fails, the **Alert** job of that workflow opens an issue with the
label `red`, or comments on the one already open. Close it once the workflow is green
again.

**Settings** compares the settings of the repository on GitHub, which no other file
holds, with [`.github/settings.json`](.github/settings.json), every morning and after a
merge that changes that file. Its token only reads, so it leaves out what GitHub shows
only to a token that writes: the Actions policies, the bypass lists of the rulesets and
the merge settings; `task settings:check`, logged in as the owner, compares them too.
After you change a setting on GitHub on purpose, run `task settings` and commit the
file: until then Settings, or your `task settings:check`, is red.

When monadOS is red, `main` goes on and monadOS Release publishes the last green commit
before it. If it is not the fault of a change, such as a slow runner, press "Re-run
failed jobs": it runs only those again. While no newer commit is green the machines get
no update, security fixes included.

The machines update from `stable`. Nobody works on that branch, and Renovate does
not update it: only monadOS Release moves it, and GitHub refuses a push from anybody
else, the owner included.

A benchmark that ends well, and whose history gets a new entry, opens a pull request
with it, without waiting for the others, also when one of them is red. Its table is
always in the summary of its run. Those pull requests, and the ones of Renovate, merge
by themselves once `Gate` passes.

<!-- map: ci -->

```mermaid
flowchart TD
    subgraph ci ["CI: every pull request, after a merge"]
        ci_alert["Alert"]
        ci_check["Checks<br/>task check"]
        ci_commits["Commits<br/>task lint:commits<br/>task lint:title"]
        ci_gate["Gate"]
        ci_lock["Lockfiles<br/>task lock:check"]
        ci_test["Test<br/>task test:unit"]
    end
    ci_gate --> ci_alert
    pr --> ci_check
    pr --> ci_commits
    ci_check --> ci_gate
    ci_commits --> ci_gate
    ci_lock --> ci_gate
    ci_test --> ci_gate
    pr --> ci_lock
    pr --> ci_test

    subgraph labels ["Labels: after a merge"]
        labels_alert["Alert"]
        labels_label["Label the merged pull request"]
    end
    labels_label --> labels_alert
    main --> labels_label

    subgraph monados_benchmarks ["monadOS Benchmarks: started by another workflow"]
        monados_benchmarks_measure["Measure<br/>task bench:…"]
        monados_benchmarks_propose["Propose the result"]
    end
    monados_benchmarks_measure --> monados_benchmarks_propose

    subgraph monados_release_token ["monadOS Release Token: after a merge that changes .github/workflows/monados-release-token.yml or .github/workflows/monados-release.yml"]
        monados_release_token_alert["Alert"]
        monados_release_token_take["Take the token of monad-release"]
    end
    monados_release_token_take --> monados_release_token_alert
    main --> monados_release_token_take

    subgraph monados_release ["monadOS Release: Sunday 20:17, Monday 08:17, by hand"]
        monados_release_alert["Alert"]
        monados_release_choose["Choose the last green commit"]
        monados_release_publish["Publish the ISO and move stable<br/>task release:publish"]
    end
    monados_release_choose --> monados_release_alert
    monados_release_publish --> monados_release_alert
    monados_release_choose --> monados_release_publish

    subgraph monados ["monadOS: after a merge of more than monados/benchmarks/results/ and monados/docs/benchmarks/"]
        monados_alert["Alert"]
        monados_benchmark["Benchmark"]
        monados_gate["monadOS Gate"]
        monados_hosts["VM (hosts)<br/>task test:host"]
        monados_iso["ISO<br/>task test:iso<br/>task release:build"]
        monados_slices["VM (slices)<br/>task test:slice"]
    end
    monados_gate --> monados_alert
    main --> monados_benchmark
    monados_benchmark -->|"starts"| monados_benchmarks
    monados_benchmark --> monados_gate
    monados_hosts --> monados_gate
    monados_iso --> monados_gate
    monados_slices --> monados_gate
    main --> monados_hosts
    main --> monados_iso
    main --> monados_slices

    subgraph renovate ["Renovate: every hour at minute 41, by hand"]
        renovate_alert["Alert"]
        renovate_renovate["Renovate"]
    end
    renovate_renovate --> renovate_alert

    subgraph settings ["Settings: after a merge that changes .github/settings.json, every day 06:23, by hand"]
        settings_alert["Alert"]
        settings_check["Compare<br/>task settings:check:read-only"]
    end
    settings_check --> settings_alert
    main --> settings_check

    you(["You"]) --> pr["Pull request"]
    renovate_renovate -->|"new versions"| pr
    ci_gate -->|"all passed"| main[("main")]
    monados_release_publish --> iso[("Release of the ISO")]
    monados_release_publish -->|"moves it forward"| stable[("stable")]
    stable --> machines["Your machines<br/>nh os switch --ask"]
    monados_gate -->|"the last green commit"| monados_release_choose
    monados_benchmarks_propose -->|"new result"| pr
    ci_alert -->|"when the gate is red"| red[("Issue with the label red")]
    labels_alert -->|"when it fails"| red
    monados_release_token_alert -->|"when it fails"| red
    monados_release_alert -->|"when it fails"| red
    monados_alert -->|"when the gate is red"| red
    renovate_alert -->|"when it fails"| red
    settings_alert -->|"when it fails"| red
```

<!-- end of map: ci -->

monadOS Release, Renovate and Settings can also be started by hand, from the Actions
tab. The times are those of Zurich. The tasks of the virtual machines, of the benchmarks and of
the release are in `monados/`.

Both maps are drawn from the workflows and the Taskfiles. When `task check` says that
one is not in line, run `task docs`. The few arrows that no file describes, such as
the one from `stable` to your machines, are written in `tools/maps/templates/ci.tmpl`.

On a machine, `nh os switch --ask` installs the last release, whatever the folder
of the repository holds. A fix that cannot wait for Sunday: merge it, wait until
monadOS is green, then start monadOS Release by hand. To try your own work until
the next reboot, name the folder: `nh os test /persist/monad/monados`. A new file is
seen only after `git add`.

## When a Check Fails

A CI job that runs a task fails where that task fails, so you can reproduce it
locally. The jobs that publish, propose a result or update the dependencies hold a key
that only CI has: their log says what failed. Each job but the gates and the alerts
has its row, or `task check` fails:

| CI job | Run | Usual fix |
| --- | --- | --- |
| Checks, in the CI workflow | `task check` | `task fmt` for the formatting. `task docs` when `monados/docs/options.md` or a map of this page is not in line. `task annotate` when a license is missing. `git add` when a file is not tracked by Git |
| Commits, in the CI workflow | `task lint:commits`, and `PR_TITLE='<title>' task lint:title` for the title of the pull request | `git commit --amend` for the last commit, `git rebase --interactive origin/main` for an older one, then `git push --force-with-lease`. A wrong title is edited on GitHub |
| Lockfiles, in the CI workflow | `task lock:check` | `task lock`, then commit the lockfiles |
| Test, in the CI workflow | `task test:unit` | fix the code, or the test when the behaviour changed on purpose |
| VM (slices), in the monadOS workflow | `task test:slice` in `monados/` | the message names the slice and what it lost. It needs KVM and runs on `main` after the merge, so the fix is a new pull request |
| VM (hosts), in the monadOS workflow | `task test:host` in `monados/` | the message names the host and every check that failed. It needs KVM and runs on `main` after the merge, so the fix is a new pull request |
| ISO, in the monadOS workflow | `task test:iso` in `monados/` | the last step in the log says where the installation stopped. It needs KVM and runs on `main` after the merge, so the fix is a new pull request |
| Benchmark (audio) / Measure, in the monadOS workflow | `task bench:audio` in `monados/` | the message names the setting of `monados/modules/audio/` that lost its effect. It needs KVM and runs on `main` after the merge, so the fix is a new pull request |
| Benchmark (boot) / Measure, in the monadOS workflow | `task bench:boot` in `monados/` | `monados/modules/boot/splash.nix` no longer brings the passphrase forward. It needs KVM and runs on `main` after the merge, so the fix is a new pull request |
| Benchmark (disks) / Measure, in the monadOS workflow | `task bench:disks` in `monados/` | the message names what `monados/modules/disks/layout.nix` lost. It needs KVM and runs on `main` after the merge, so the fix is a new pull request |
| Benchmark (memory) / Measure, in the monadOS workflow | `task bench:memory` in `monados/` | the message names what `monados/modules/memory/` lost, or quotes the line of the kernel log of each process killed beside the program: a run left the memory full after the kill of its program, as data that do not shrink did in zram, so that run does not belong on that machine. When it says that the kernel log does not show the kill of the program, the kernel wrote that line in another form: read it in the log. `TimeoutError: timed out` after 5 minutes means the shell of the test driver is gone: the kernel log above it names who killed it. It needs KVM and runs on `main` after the merge, so the fix is a new pull request |
| Benchmark (network) / Measure, in the monadOS workflow | `task bench:network` in `monados/` | the message names the setting of `monados/modules/network/` that lost its effect. It needs KVM and runs on `main` after the merge, so the fix is a new pull request |
| Benchmark (…) / Propose the result, in the monadOS workflow | not on the PC: the log of the run | with `continue-on-error`, it should leave monadOS green, which no run has shown yet: the result is only missing from the page of the benchmark. A warning that the pull request is still open: press "Update branch" on it, or wait for the next result |
| Choose the last green commit, in the monadOS Release workflow | `monados/scripts/release/choose`, with `gh` logged in: it only reads | no commit of `main` is green in both CI and monadOS: find the red one, press "Re-run failed jobs" or fix it in a new pull request, then start monadOS Release by hand |
| Publish the ISO and move stable, in the monadOS Release workflow | not on the PC: the log of the run | the message names what failed: the checksum, the attestation of the ISO, the immutable releases, a tag with no release, a release already published where `gh release verify-asset` does not find this ISO, or the move of `stable`. When GitHub refuses the token of `monad-release`, a permission the workflow asks waits on its installation: accept it there, then start it by hand. The tag and `verify-asset` fail the same way when GitHub does not answer: start monadOS Release again before you delete anything, since the tag of a deleted release can never be used again. A tag is deleted only with the ruleset `all-tags` set to Disabled, and to Active again after. Once the cause is gone, start it by hand: a release already published with this ISO is kept, and `stable` moves |
| Take the token of monad-release, in the monadOS Release Token workflow | not on the PC: the log of the run | the log names the cause. When GitHub does not grant a permission that `.github/workflows/monados-release.yml` asks, accept it on the installation of `monad-release`, in the settings of your account, under Applications, Installed GitHub Apps; when no request waits there, add it first on the page of the App, under Permissions & events. When GitHub refuses the key, only the owner can renew it, in the environment `monad-release`. Then press "Re-run failed jobs". When a new version of the action fails, the fix is a new pull request |
| Compare, in the Settings workflow | `task settings:check`, logged in as the owner: it compares what Settings compares, and what the token of `monad-settings` cannot see | the diff names the setting that changed on GitHub. Changed on purpose: `task settings`, then commit `.github/settings.json`. Otherwise undo it on GitHub. A message that says "the token sees": `monad-settings` can write, so take that permission away on the page of the App. One that says "GitHub did not return": the App cannot read that setting; give it the permission that reads it, never one that writes, and if only a write shows it, it joins what `--read-only` of `scripts/settings` leaves out |
| Renovate, in the Renovate workflow | not on the PC: the log of the run | the log names the cause. When GitHub refuses the token of `monad-deps`, its key or its installation changed on GitHub, and only the owner can renew them. While it stays red, its issue gets a comment at every run, each hour |
| Label the merged pull request, in the Labels workflow | `GH_TOKEN=$(gh auth token) GITHUB_REPOSITORY=andreaaazo/monad GITHUB_SHA=<commit> scripts/ci/label`: it writes the label | the log names the cause. A type with no label on GitHub: create the label there, run `task settings`, commit `.github/settings.json`, then press "Re-run failed jobs". A title whose type cannot be read: edit it on GitHub, then press "Re-run failed jobs". Until then the pull request lands in "Other changes" of the next release notes |

When GitGuardian finds a secret, revoke it first: it is public from the moment
it is pushed, and deleting it in a new commit does not hide it.

## Where Things Go

| Path | What it is | Before you change it |
| --- | --- | --- |
| `monados/` | the NixOS configuration of every machine | read [`monados/README.md`](monados/README.md): the design characteristics every change is judged against |
| `tools/checks/` | formatters and linters of the whole repository | a stricter rule must pass on every existing file |
| `tools/monad-yamlfmt/` | the YAML formatter, in Go | every change comes with its test |
| `tools/commits/` | the rules for commit messages | a new module adds its scope here |
| `tools/maps/` | the maps of this page, drawn from the workflows and the Taskfiles, and the checks that every list of the benchmarks agrees and that every workflow keeps the rules of CI | run `task docs`, and look at the maps on GitHub |
| `assets/` | logo and brand book | export from the masters in `source/`, never edit an export |

- **Versions** are pinned, and Renovate updates them. If you change one by
  hand, run `task lock` and commit the lockfiles with it.
- **Licenses**: every file carries an SPDX header. `task annotate` adds the
  missing ones: run it before you commit a new file. It writes a `.license` file
  next to a file that cannot hold a comment. A new generated file goes in
  [`REUSE.toml`](REUSE.toml) first, because a header inside would be lost.
- **Vulnerabilities** are never reported in an issue: see
  [`SECURITY.md`](SECURITY.md).
- Everyone who takes part follows the [`CODE_OF_CONDUCT.md`](CODE_OF_CONDUCT.md).
