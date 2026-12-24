<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

<h1 align="center">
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
  <a href="#how-the-commands-fit-together">Commands</a> •
  <a href="#how-ci-works">CI</a> •
  <a href="#when-a-check-fails">When a Check Fails</a> •
  <a href="#where-things-go">Where Things Go</a>
</p>

---

## Setup

You need Linux on x86_64, Git, [mise](https://mise.jdx.dev/getting-started.html) and
[Nix](https://nixos.org/download). The rest is pinned in the repository.

```bash
git clone git@github.com:andreaaazo/monad.git
cd monad
scripts/bootstrap # Installs Task
task bootstrap    # Installs the pinned tools
task verify       # Runs what CI runs on a pull request but the title and the VMs: it must pass first
```

If `task` is not found, [activate mise](https://mise.jdx.dev/getting-started.html) in
your shell.

GitHub refuses unsigned commits. To sign with your SSH key:

```bash
git config --global gpg.format ssh
git config --global user.signingkey ~/.ssh/id_ed25519.pub
git config --global commit.gpgsign true
```

Then add that key to GitHub as a **Signing Key**: an Authentication Key does not count.

## Making a Change

1. Branch off `main`:

   ```bash
   git switch main && git pull
   git switch --create feat/short-description
   ```

2. Commit as you go: `task fmt` formats the repository, `task commit` commits what is
   staged.
3. Run `task verify`, push, and open a pull request with the template filled in. Open it
   as a **draft** until it is done: CI runs on drafts too.
4. If `main` moved, rebase:

   ```bash
   git fetch origin && git rebase origin/main
   git push --force-with-lease
   ```

A pull request merges when `Gate` and `GitGuardian Security Checks` pass, the branch is
up to date with `main`, every conversation is resolved and the
[code owner](.github/CODEOWNERS) approved it. Merges are **squash** only: one pull
request, one commit, one topic.

## Names

Commits and pull request titles follow
[Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/), checked by CI:
`type(scope): subject`. To check a title locally: `PR_TITLE='<title>' task lint:title`.

| Part       | Rule                                                                                                                                |
| ---------- | ----------------------------------------------------------------------------------------------------------------------------------- |
| `type`     | `feat`, `fix`, `docs`, `refactor`, `perf`, `test`, `build`, `ci`, `style`, `chore` or `revert`                                      |
| `scope`    | required: `monados`, `armorer`, `checks`, `commits`, `maps`, `monad-yamlfmt`, `mise`, `deps`, `readme`, or `repo` for anything else |
| `subject`  | lowercase, no final punctuation                                                                                                     |
| Whole line | 92 characters at most: GitHub appends ` (#123)`, and the limit is 100                                                               |

```text
feat(monados): add the network slice       valid
feat(monados): Add the network slice.      uppercase letter, final dot
add the network slice                      no type, no scope
```

The squash commit takes the title, or the commit message when there is one commit: both
must be right. Branches are named `type/short-description`, as `fix/lock-check-message`.

## How the Commands Fit Together

`task` lists the commands of the folder you are in. Some only run others:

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
        monados_check --> monados_secrets_check["secrets:check"]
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

A command of the root also runs the one of the same name in each module that has it:
`task check` checks `monados/` too.

## How CI Works

A change reaches the machines through three workflows:

1. **CI**: every pull request, about 4 minutes, or about 15 when it changes a slice with
   tests in virtual machines, or nixpkgs: it then runs those tests. Only its `Gate` can
   block a merge.
2. **monadOS**: after a merge, about 45 minutes. In virtual machines it tests the slices,
   the hosts and an installation from the ISO, and runs the benchmarks. Nothing is
   published unless `monadOS Gate` is green.
3. **monadOS Release**: a few minutes, no test. It publishes the last commit of `main`
   green in CI and monadOS, with no file, and moves `stable` there. It runs again on
   Monday, for a skipped Sunday or a commit green since.

GitHub refuses any push to `stable` but that of monadOS Release, the owner's too.

When monadOS is red, `main` goes on, but the machines get no update, security fixes
included, until a newer commit is green. For a failure no change caused, such as a slow
runner, press "Re-run failed jobs". A running monadOS is never cancelled: of the merges
meanwhile only the last waits, since it holds the others.

**monadOS Release Token** only takes the token of the release, so a permission GitHub
does not grant to `monad-release` fails at the merge, not at the release.

**Labels** gives each merged pull request the label of the type of its title, so the
release notes group it by type (`.github/release.yml`); one with no label lands in
"Other changes".

When a gate is red on `main` or on the pull request of a bot, or a scheduled workflow
fails, its **Alert** job opens an issue labelled `red` that names the failed jobs, or
comments on the open one. Close it once the workflow is green.

**Settings** compares the settings on GitHub with
[`.github/settings.json`](.github/settings.json). Its token only reads, so it skips the
Actions policies, the bypass lists of the rulesets and the merge settings:
`task settings:check`, logged in as the owner, compares them too.

A benchmark with a new entry in its history opens a pull request with it, even when
another is red; its table is always in the summary of its run. These pull requests, and
those of Renovate, merge by themselves once `Gate` passes. After each merge of its own
Renovate starts again and updates the others; after any other merge its run is skipped.

<!-- map: ci -->

```mermaid
flowchart TD
    subgraph ci ["CI: every pull request, after a merge"]
        ci_alert["Alert"]
        ci_check["Checks<br/>task check"]
        ci_commits["Commits<br/>task lint:commits<br/>task lint:title"]
        ci_gate["Gate"]
        ci_list["List the slices<br/>task test:slice"]
        ci_lock["Lockfiles<br/>task lock:check"]
        ci_slices["VM (slices)<br/>task test:slice"]
        ci_test["Test<br/>task test:unit"]
    end
    ci_gate --> ci_alert
    pr --> ci_check
    pr --> ci_commits
    ci_check --> ci_gate
    ci_commits --> ci_gate
    ci_list --> ci_gate
    ci_lock --> ci_gate
    ci_slices --> ci_gate
    ci_test --> ci_gate
    pr --> ci_list
    pr --> ci_lock
    ci_list --> ci_slices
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
        monados_release_publish["Publish the release and move stable<br/>task release:publish"]
    end
    monados_release_choose --> monados_release_alert
    monados_release_publish --> monados_release_alert
    monados_release_choose --> monados_release_publish

    subgraph monados ["monadOS: after a merge of more than monados/benchmarks/results/ and monados/docs/benchmarks/"]
        monados_alert["Alert"]
        monados_benchmark["Benchmark"]
        monados_gate["monadOS Gate"]
        monados_hosts["VM (hosts)<br/>task test:host"]
        monados_iso["ISO<br/>task test:iso"]
        monados_list["List the slices<br/>task test:slice"]
        monados_slices["VM (slices)<br/>task test:slice"]
    end
    monados_gate --> monados_alert
    main --> monados_benchmark
    monados_benchmark -->|"starts"| monados_benchmarks
    monados_benchmark --> monados_gate
    monados_hosts --> monados_gate
    monados_iso --> monados_gate
    monados_list --> monados_gate
    monados_slices --> monados_gate
    main --> monados_hosts
    main --> monados_iso
    main --> monados_list
    monados_list --> monados_slices

    subgraph renovate ["Renovate: after a merge, every hour at minute 41, by hand"]
        renovate_alert["Alert"]
        renovate_renovate["Renovate"]
    end
    renovate_renovate --> renovate_alert
    main --> renovate_renovate

    subgraph settings ["Settings: after a merge that changes .github/settings.json, every day 06:23, by hand"]
        settings_alert["Alert"]
        settings_check["Compare<br/>task settings:check:read-only"]
    end
    settings_check --> settings_alert
    main --> settings_check

    you(["You"]) --> pr["Pull request"]
    renovate_renovate -->|"new versions"| pr
    ci_gate -->|"all passed"| main[("main")]
    monados_release_publish --> release[("Release")]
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

Times are those of Zurich. Both maps are drawn from the workflows and the Taskfiles;
the arrows no file states, such as `stable` to your machines, are in
`tools/maps/templates/ci.tmpl`.

On a machine, `nh os switch --ask` installs the last release, whatever the checkout
holds. To try your work until the next reboot: `nh os test /persist/monad/monados`; a
new file counts only after `git add`. A fix that cannot wait for Sunday: merge it, wait
for monadOS to be green, then start monadOS Release from the Actions tab.

## When a Check Fails

A job fails where its task fails: run that task locally. A job that holds a key only CI
has shows the cause in its log. Read the message first: many say what to do. VM (slices)
and the jobs of monadOS need KVM; those of monadOS run after the merge, so their fix is a
new pull request. After a fix outside the repository, press "Re-run failed jobs". Each job
but the gates and the alerts needs a row here, or `task check` fails.

| CI job                                                                 | Run                                                                                                                      | Usual fix                                                                                                                                                                                                                                                                  |
| ---------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Checks, in the CI workflow                                             | `task check`                                                                                                             | `task fmt` for formatting, `task docs` for `monados/docs/options.md` or a map, `task generate` in `armorer/` for its generated tokens, `task annotate` for a license, `git add` for an untracked file                                                                      |
| Commits, in the CI workflow                                            | `task lint:commits`, and `PR_TITLE='<title>' task lint:title`                                                            | `git commit --amend`, or `git rebase --interactive origin/main` for an older commit, then `git push --force-with-lease`. A title is edited on GitHub                                                                                                                       |
| Lockfiles, in the CI workflow                                          | `task lock:check`                                                                                                        | `task lock`, then commit the lockfiles                                                                                                                                                                                                                                     |
| Test, in the CI workflow                                               | `task test:unit`                                                                                                         | fix the code, or the test when the behaviour changed on purpose                                                                                                                                                                                                            |
| List the slices, in the CI workflow                                    | `task test:slice -- --list --since origin/main` in `monados/`                                                            | the flake does not evaluate: `task check` says where. "at commit": the error above says what `main` lacks                                                                                                                                                                  |
| VM (slices), in the CI workflow                                        | `task test:slice -- <slice>` in `monados/`, with the slice in the name of the job                                        | the message names what the slice lost                                                                                                                                                                                                                                      |
| List the slices, in the monadOS workflow                               | `task test:slice -- --list` in `monados/`                                                                                | the flake does not evaluate: `task check` says where                                                                                                                                                                                                                       |
| VM (slices), in the monadOS workflow                                   | `task test:slice -- <slice>` in `monados/`, with the slice in the name of the job                                        | the message names what the slice lost                                                                                                                                                                                                                                      |
| VM (hosts), in the monadOS workflow                                    | `task test:host` in `monados/`                                                                                           | the message names the host and each failed check                                                                                                                                                                                                                           |
| ISO, in the monadOS workflow                                           | `task test:iso` in `monados/`                                                                                            | the last step in the log says where the installation stopped                                                                                                                                                                                                               |
| Benchmark (audio) / Measure, in the monadOS workflow                   | `task bench:audio` in `monados/`                                                                                         | the message names the setting of `monados/modules/audio/` that lost its effect                                                                                                                                                                                             |
| Benchmark (boot) / Measure, in the monadOS workflow                    | `task bench:boot` in `monados/`                                                                                          | `monados/modules/boot/splash.nix` no longer brings the passphrase forward                                                                                                                                                                                                  |
| Benchmark (disks) / Measure, in the monadOS workflow                   | `task bench:disks` in `monados/`                                                                                         | the message names what `monados/modules/disks/layout.nix` lost                                                                                                                                                                                                             |
| Benchmark (memory) / Measure, in the monadOS workflow                  | `task bench:memory` in `monados/`                                                                                        | the message names what `monados/modules/memory/` lost, or a process killed beside the program: that run does not belong on that machine. "Does not say so": find the kill in the kernel log. `TimeoutError`: the kernel log above names who killed the shell of the driver |
| Benchmark (network) / Measure, in the monadOS workflow                 | `task bench:network` in `monados/`                                                                                       | the message names the setting of `monados/modules/network/` that lost its effect                                                                                                                                                                                           |
| Benchmark (…) / Propose the result, in the monadOS workflow            | its log                                                                                                                  | only the benchmark page lacks the result; monadOS should stay green (not verified). "Still open": press "Update branch", or wait for the next result                                                                                                                       |
| Choose the last green commit, in the monadOS Release workflow          | `monados/scripts/release/choose`, with `gh` logged in: it only reads                                                     | no commit of `main` is green in CI and monadOS: re-run or fix the red one, then start monadOS Release by hand                                                                                                                                                              |
| Publish the release and move stable, in the monadOS Release workflow   | its log                                                                                                                  | token refused: accept the permission waiting where `monad-release` is installed. Once fixed, start monadOS Release by hand                                                                                                                                                 |
| Take the token of monad-release, in the monadOS Release Token workflow | its log                                                                                                                  | permission not granted: accept it where `monad-release` is installed, after adding it to the App if none waits. Refused key: renew it in its environment                                                                                                                   |
| Compare, in the Settings workflow                                      | `task settings:check`, as the owner                                                                                      | "GitHub did not return": give the App read access to it, never write; if only write shows it, make `--read-only` of `scripts/settings` skip it                                                                                                                             |
| Renovate, in the Renovate workflow                                     | its log                                                                                                                  | token of `monad-deps` refused: its key or its installation changed; renew them. While red, its issue gets a comment at each run                                                                                                                                            |
| Label the merged pull request, in the Labels workflow                  | `GH_TOKEN=$(gh auth token) GITHUB_REPOSITORY=andreaaazo/monad GITHUB_SHA=<commit> scripts/ci/label`: it writes the label | follow the message                                                                                                                                                                                                                                                         |

If GitGuardian finds a secret, revoke it first: once pushed it is public, and a new
commit does not hide it.

## Where Things Go

| Path                   | What it is                                                                                                                | Before you change it                                                                         |
| ---------------------- | ------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------- |
| `monados/`             | the NixOS configuration of every machine                                                                                  | read [`monados/README.md`](monados/README.md): its design characteristics judge every change |
| `armorer/`             | the design system for Monad, in Go                                                                                        | read [`armorer/README.md`](armorer/README.md): its design characteristics judge every change |
| `tools/checks/`        | formatters and linters of the whole repository                                                                            | a stricter rule must pass on every existing file                                             |
| `tools/monad-yamlfmt/` | the YAML formatter, in Go                                                                                                 | every change comes with its test                                                             |
| `tools/commits/`       | the rules of commit messages                                                                                              | a new module adds its scope here                                                             |
| `tools/maps/`          | the maps of this page, and the checks of the benchmark lists, of the modules, of Renovate's relock and of the rules of CI | run `task docs`, and look at the maps on GitHub                                              |

- **Versions** are pinned, and Renovate updates them. One changed by hand: run
  `task lock` and commit the lockfiles with it.
- **Licenses**: every file has an SPDX header. `task annotate` adds the missing ones,
  in a `.license` file beside a file that cannot hold a comment. A new generated file
  goes in [`REUSE.toml`](REUSE.toml) first: a header inside it would be lost.
- **Vulnerabilities** never go in an issue: see [`SECURITY.md`](SECURITY.md).
- Everyone who takes part follows the [`CODE_OF_CONDUCT.md`](CODE_OF_CONDUCT.md).
