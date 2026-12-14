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
task verify       # Runs everything CI runs on a pull request: it must pass before you start
```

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
   again. It takes the last commit of `main` where CI and monadOS are green, publishes
   the ISO that monadOS tested, and moves the branch `stable` to that commit.

A monadOS that started always ends. Of the merges that come meanwhile only the last one
waits for its turn: the changes of the others are in it. So many merges in a row still
leave a green commit.

When monadOS is red, `main` goes on and monadOS Release publishes the last green commit
before it. If it is not the fault of a change, such as a slow runner, press "Re-run
failed jobs": it runs only those again. While no newer commit is green the machines get
no update, security fixes included.

The machines update from `stable`. Nobody works on that branch, and Renovate does
not update it: only monadOS Release moves it, and GitHub refuses a push from anybody
else, the owner included.

A benchmark that ends well opens a pull request with its result, without waiting for
the others, also when one of them is red. Those pull requests, and the ones of Renovate,
merge by themselves once `Gate` passes.

<!-- map: ci -->

```mermaid
flowchart TD
    subgraph ci ["CI: every pull request, after a merge"]
        ci_check["Checks<br/>task check"]
        ci_commits["Commits<br/>task lint:commits"]
        ci_gate["Gate"]
        ci_lock["Lockfiles<br/>task lock:check"]
        ci_test["Test<br/>task test:unit"]
    end
    pr --> ci_check
    pr --> ci_commits
    ci_check --> ci_gate
    ci_commits --> ci_gate
    ci_lock --> ci_gate
    ci_test --> ci_gate
    pr --> ci_lock
    pr --> ci_test

    subgraph monados_benchmarks ["monadOS Benchmarks: started by another workflow"]
        monados_benchmarks_measure["Measure<br/>task bench:…"]
        monados_benchmarks_propose["Propose the result"]
    end
    monados_benchmarks_measure --> monados_benchmarks_propose

    subgraph monados_release ["monadOS Release: Sunday 20:17, by hand"]
        monados_release_choose["Choose the last green commit"]
        monados_release_publish["Publish the ISO and move stable<br/>task release:publish"]
    end
    monados_release_choose --> monados_release_publish

    subgraph monados ["monadOS: after a merge of more than monados/benchmarks/results/ and monados/docs/benchmarks/"]
        monados_benchmark["Benchmark"]
        monados_gate["monadOS Gate"]
        monados_hosts["VM (hosts)<br/>task test:host"]
        monados_iso["ISO<br/>task test:iso<br/>task release:build"]
        monados_slices["VM (slices)<br/>task test:slice"]
    end
    main --> monados_benchmark
    monados_benchmark -->|"starts"| monados_benchmarks
    monados_benchmark --> monados_gate
    monados_hosts --> monados_gate
    monados_iso --> monados_gate
    monados_slices --> monados_gate
    main --> monados_hosts
    main --> monados_iso
    main --> monados_slices

    subgraph renovate ["Renovate: every day 10:41 and 22:41, by hand"]
        renovate_renovate["Renovate"]
    end

    you(["You"]) --> pr["Pull request"]
    renovate_renovate -->|"new versions"| pr
    ci_gate -->|"all passed"| main[("main")]
    monados_release_publish --> iso[("Release of the ISO")]
    monados_release_publish -->|"moves it forward"| stable[("stable")]
    stable --> machines["Your machines<br/>nh os switch --ask"]
    monados_gate -->|"the last green commit"| monados_release_choose
    monados_benchmarks_propose -->|"new result"| pr
```

<!-- end of map: ci -->

monadOS Release and Renovate can also be started by hand, from the Actions tab. The
times are those of Zurich. The tasks of the virtual machines, of the benchmarks and of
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

Every CI job runs one task, so you can reproduce it locally:

| CI job | Run | Usual fix |
| --- | --- | --- |
| Checks | `task check` | `task fmt` for the formatting. `task docs` when `monados/docs/options.md` or a map of this page is not in line. `task annotate` when a license is missing. `git add` when a file is not tracked by Git |
| Commits | `task lint:commits` | `git commit --amend` for the last commit, `git rebase --interactive origin/main` for an older one, then `git push --force-with-lease`. A wrong title is edited on GitHub |
| Lockfiles | `task lock:check` | `task lock`, then commit the lockfiles |
| Test | `task test:unit` | fix the code, or the test when the behaviour changed on purpose |
| VM (slices), in the monadOS workflow | `task test:slice` in `monados/` | the message names the slice and what it lost. It needs KVM and runs on `main` after the merge, so the fix is a new pull request |
| VM (hosts), in the monadOS workflow | `task test:host` in `monados/` | the message names the host and every check that failed. It needs KVM and runs on `main` after the merge, so the fix is a new pull request |
| ISO, in the monadOS workflow | `task test:iso` in `monados/` | the last step in the log says where the installation stopped. It needs KVM and runs on `main` after the merge, so the fix is a new pull request |
| Benchmark (audio) / Measure, in the monadOS workflow | `task bench:audio` in `monados/` | the message names the setting of `monados/modules/audio/` that lost its effect. It needs KVM and runs on `main` after the merge, so the fix is a new pull request |
| Benchmark (boot) / Measure, in the monadOS workflow | `task bench:boot` in `monados/` | `monados/modules/boot/splash.nix` no longer brings the passphrase forward. It needs KVM and runs on `main` after the merge, so the fix is a new pull request |
| Benchmark (disks) / Measure, in the monadOS workflow | `task bench:disks` in `monados/` | the message names what `monados/modules/disks/layout.nix` lost. It needs KVM and runs on `main` after the merge, so the fix is a new pull request |
| Benchmark (memory) / Measure, in the monadOS workflow | `task bench:memory` in `monados/` | the message names what `monados/modules/memory/` lost. It needs KVM and runs on `main` after the merge, so the fix is a new pull request |
| Benchmark (network) / Measure, in the monadOS workflow | `task bench:network` in `monados/` | the message names the setting of `monados/modules/network/` that lost its effect. It needs KVM and runs on `main` after the merge, so the fix is a new pull request |

When GitGuardian finds a secret, revoke it first: it is public from the moment
it is pushed, and deleting it in a new commit does not hide it.

## Where Things Go

| Path | What it is | Before you change it |
| --- | --- | --- |
| `monados/` | the NixOS configuration of every machine | read [`monados/CLAUDE.md`](monados/CLAUDE.md): the architecture, and every decision with its reason |
| `tools/checks/` | formatters and linters of the whole repository | a stricter rule must pass on every existing file |
| `tools/monad-yamlfmt/` | the YAML formatter, in Go | every change comes with its test |
| `tools/commits/` | the rules for commit messages | a new module adds its scope here |
| `tools/maps/` | the maps of this page, drawn from the workflows and the Taskfiles | run `task docs`, and look at the maps on GitHub |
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
