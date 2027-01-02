<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

<h1 align="center">
   Contributing
   <br>
   <h4 align="center">
From a fork to a merged pull request.
   </h4>
</h1>

<p align="center">
  <a href="#a-problem-or-an-idea">A Problem or an Idea</a> •
  <a href="#a-small-fix-in-the-browser">In the Browser</a> •
  <a href="#setup">Setup</a> •
  <a href="#making-a-change">Making a Change</a> •
  <a href="#names">Names</a> •
  <a href="#how-the-commands-fit-together">Commands</a> •
  <a href="#how-ci-works">CI</a> •
  <a href="#when-a-check-fails">When a Check Fails</a> •
  <a href="#where-things-go">Where Things Go</a>
</p>

---

## A Problem or an Idea

[Open an issue](https://github.com/andreaaazo/monad/issues/new/choose) and pick the form
closest to it. A security problem never goes there: see [`SECURITY.md`](SECURITY.md).

The form gives the issue its labels:

| Label | Means |
| --- | --- |
| `fix` or `feat` | a fault, or an idea |
| `monados` or `armorer` | what it is about; neither is on an issue about working on the code |
| `needs-triage` | the owner has not decided yet what to do with it, and takes the label off then |

An idea has no label of what it is about until the owner reads it. The new ones are
[here](https://github.com/andreaaazo/monad/issues?q=is%3Aissue+is%3Aopen+label%3Aneeds-triage).

## Before You Change Anything

Everyone works in a fork, a copy of the repository under their own account: you need no
permission to start. To correct a few words, the browser is enough. For the rest, start
from [Setup](#setup).

## A Small Fix in the Browser

1. Open the file on GitHub, press the pencil, then **Fork this repository**.
2. Make the change and press **Commit changes...**.
3. Keep the message that GitHub proposes, such as `Update README.md`, and press **Propose
   changes**.
4. Write the title of the pull request as in [Names](#names): `docs(repo): fix a typo in the
   guide`. Then press **Create pull request**. If the title is wrong, press **Edit** beside it:
   the checks run again.

GitHub signs what you commit in the browser. What happens next is in
[Until It Merges](#until-it-merges).

## Setup

You need Linux on x86_64, not tried on NixOS, and:

| Tool | Version | Ubuntu or Debian |
| --- | --- | --- |
| [Git](https://git-scm.com/downloads/linux) | any recent one | `git` |
| [mise](https://mise.jdx.dev/getting-started.html), which installs the tools the repository pins | 2026.12.0 or newer | its site |
| [Nix](https://nixos.org/download) | 2.18 or newer | its site. With the package of Ubuntu, add yourself to the group `nix-users` |
| `libatomic.so.1`, for Node.js | any | `libatomic1` |
| The libraries of Chrome, for the tests of Armorer | any | a desktop has them. If one is missing, Chrome names it, such as `libnss3` |

GitHub must know your SSH key. If you have none, `ssh-keygen -t ed25519` makes one. Then add
`~/.ssh/id_ed25519.pub` to [your account](https://github.com/settings/keys) twice: as an
**Authentication Key**, to push, and as a **Signing Key**, to sign.

Press **Fork** on GitHub, then:

```bash
git clone git@github.com:<you>/monad.git
cd monad
git remote add upstream https://github.com/andreaaazo/monad.git
scripts/bootstrap # Installs Task
task bootstrap    # Installs the pinned tools
task verify       # Runs what CI runs on a pull request but the title and the VMs: it must pass first
```

`origin` is your fork, and `upstream` is this repository. Its owner, who cannot fork it,
clones it and adds the same `upstream`.

If `task` is not found, [activate mise](https://mise.jdx.dev/getting-started.html) in
your shell.

### Sign Your Commits

Do this before your first commit. Your fork takes commits without a signature, but GitHub
then refuses to merge the pull request. To sign with your SSH key:

```bash
git config --global user.email '<an address of your account>'
git config --global gpg.format ssh
git config --global user.signingkey ~/.ssh/id_ed25519.pub
git config --global commit.gpgsign true
```

The address must be a verified one of [your account](https://github.com/settings/emails), and
the key must be there as a **Signing Key**: an Authentication Key does not count.

If you already have commits without a signature, sign them all and push again:

```bash
git fetch upstream && git rebase --force-rebase --gpg-sign upstream/main
git push --force-with-lease
```

## Making a Change

1. Branch off the latest `main`:

   ```bash
   git fetch upstream
   git switch --create feat/short-description --no-track upstream/main
   ```

2. Commit as you go: `task fmt` formats the repository, `task commit` commits what is
   staged. Write the messages as you like: only the title of the pull request is checked.
3. Run `task verify`, then push to your fork:

   ```bash
   git push --set-upstream origin HEAD
   ```

4. Open a pull request with the template filled in. Open it as a **draft** until it is done:
   CI runs on drafts too.
5. If `main` moved, rebase:

   ```bash
   git fetch upstream && git rebase upstream/main
   git push --force-with-lease
   ```

### Until It Merges

On a pull request from a fork, each run of CI waits until the owner allows it: a run that
does not start is not your mistake.

Within a few hours it gets the label of its type and, for `monados` and `armorer`, of its
product, both read from the title: change the title, not the label. So the open ones can be
[sorted](https://github.com/andreaaazo/monad/pulls?q=is%3Apr+is%3Aopen+label%3Amonados+label%3Afix),
and those with [no label](https://github.com/andreaaazo/monad/pulls?q=is%3Apr+is%3Aopen+no%3Alabel)
are new or have a wrong title.

A pull request merges when `Gate` and `GitGuardian Security Checks` pass, the branch is
up to date with `main`, every conversation is resolved and the
[code owner](.github/CODEOWNERS) approved it. Merges are **squash** only: one pull
request, one commit, one topic.

## Names

The title of a pull request follows
[Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/), checked by CI:
`type(scope): subject`. To check it locally: `PR_TITLE='<title>' task lint:title`.

| Part | Rule |
| --- | --- |
| `type` | `feat`, `fix`, `docs`, `refactor`, `perf`, `test`, `build`, `ci`, `style`, `chore` or `revert` |
| `scope` | required: `monados`, `armorer`, `checks`, `commits`, `maps`, `mise`, `deps`, `readme`, or `repo` for anything else |
| `subject` | lowercase, no final punctuation |
| Whole line | 92 characters at most: GitHub appends ` (#123)`, and the limit is 100 |

```text
feat(monados): add the network slice       valid
feat(monados): Add the network slice.      uppercase letter, final dot
add the network slice                      no type, no scope
```

The merge makes one commit of the pull request, with the title as its whole message. Branches
are named `type/short-description`, as `fix/lock-check-message`.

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
        monados_bench --> monados_bench_disks_server["bench:disks-server"]
        monados_bench --> monados_bench_memory["bench:memory"]
        monados_bench --> monados_bench_network["bench:network"]
        monados_bench --> monados_bench_server["bench:server"]
        monados_check["check"]
        monados_check --> monados_steps_check["steps:check"]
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
        monados_verify --> monados_history_check["history:check"]
        monados_verify --> monados_steps_words["steps:words"]
        monados_verify --> monados_lock_check["lock:check"]
        monados_verify --> monados_test_unit["test:unit"]
    end
```

<!-- end of map: commands -->

A command of the root also runs the one of the same name in each module that has it:
`task check` checks `monados/` too.

## How CI Works

A change reaches the machines through three workflows:

1. **CI**: every pull request, about 9 minutes, or about 15 when it changes a slice with
   tests in virtual machines, or nixpkgs: it then runs those tests. Only its `Gate` can
   block a merge.
2. **monadOS**: after a merge that changes more than `armorer/`, about 50 minutes, up to 110
   when `disks-server` measures a loss again. In virtual machines it tests the slices, the
   hosts and an installation from the ISO, and runs the benchmarks. Nothing is published
   unless `monadOS Gate` is green.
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
"Other changes". A commit pushed to `main` with no pull request has nothing to label, and
the workflow stays green.

When a gate is red on `main` or on the pull request of a bot, or a scheduled workflow
fails, its **Alert** job opens an issue labelled `red` that names the failed jobs, or
comments on the open one. The next green run there closes it, and so does the end of its
pull request. A red Alert says which issue it left open, and never holds `stable`.

On `main` the issue also names the merges that can have broken each test, the first one
first. A test that failed with no merge changing it is intermittent: it has an issue of its
own, commented at each failure, that a green run does not close. Close it from the pull
request of its cure, with `Closes #<number>`. One that passed too near its limit gets none:
its line says how to cure it.

**Settings** compares the settings on GitHub with
[`.github/settings.json`](.github/settings.json). Its token only reads, so it skips the
Actions policies, the bypass lists of the rulesets and the merge settings:
`task settings:check`, logged in as the owner, compares them too. Beside it, `Time servers`
asks the DNS whether each address of
[`clocks.json`](monados/modules/network/clocks.json) is still one of its name.

A benchmark with a new entry in its history opens a pull request with it, also when it is red
itself: its page then names the limit it passed, and keeps the tables of the last run within
them. These pull requests, and those of Renovate, merge by themselves once `Gate` passes, but a
benchmark gives way to a person. After each merge of its own Renovate starts again and updates the
others; after any other merge its run is skipped.

The table of a benchmark is in the summary of its run, or in the log when it is red. Its
samples stay 90 days in the artifact `<name>-run-<attempt>` of that run: `run.json`, or
`run.json.red` when it is red; one that stops before its last measure leaves none.

**monadOS Compare**, started by hand, measures a change before its merge: a benchmark of two
pushed commits, one after the other on one runner, a runner a pair, the first turned at each
pair. The same commit twice measures the noise; under six pairs nothing is clear. Choose before the
run the row that matters and the number of pairs: of many rows some look clear by chance, one of the
plain NixOS above all when the change does not reach it.

```bash
gh workflow run monados-compare.yml -f benchmark=boot -f base=<hash> -f head=<hash> -f pairs=6
```

Its table is in the summary and in the log of its job `Compare`; each run, with its log, stays 90
days in the artifact `<benchmark>-pair-<pair>-<attempt>`. It changes no history.

<!-- map: ci -->

```mermaid
flowchart TD
    subgraph ci ["CI: every pull request, after a merge"]
        ci_alert["Alert"]
        ci_builds["Test (builds)<br/>task test:unit:builds"]
        ci_check["Checks<br/>task check"]
        ci_commits["Commits<br/>task lint:commits<br/>task lint:title<br/>task history:check<br/>task steps:words"]
        ci_gate["Gate"]
        ci_hosts["VM (hosts)<br/>task test:host"]
        ci_list["List the hosts and the slices<br/>task test:changed"]
        ci_lock["Lockfiles<br/>task lock:check"]
        ci_longest["Test (longest build)<br/>task test:unit:longest"]
        ci_nix["Test (Nix)<br/>task test:unit:nix"]
        ci_python["Test (Python)<br/>task test:unit:python"]
        ci_slices["VM (slices)<br/>task test:slice"]
    end
    ci_gate --> ci_alert
    pr --> ci_builds
    pr --> ci_check
    pr --> ci_commits
    ci_builds --> ci_gate
    ci_check --> ci_gate
    ci_commits --> ci_gate
    ci_hosts --> ci_gate
    ci_list --> ci_gate
    ci_lock --> ci_gate
    ci_longest --> ci_gate
    ci_nix --> ci_gate
    ci_python --> ci_gate
    ci_slices --> ci_gate
    ci_list --> ci_hosts
    pr --> ci_list
    pr --> ci_lock
    pr --> ci_longest
    pr --> ci_nix
    pr --> ci_python
    ci_list --> ci_slices

    subgraph labels ["Labels: after a merge, every hour at minute 11"]
        labels_alert["Alert"]
        labels_label["Label the pull requests"]
    end
    labels_label --> labels_alert
    main --> labels_label

    subgraph monados_benchmarks ["monadOS Benchmarks: started by another workflow"]
        monados_benchmarks_measure["Measure<br/>task bench:…<br/>task history:add"]
        monados_benchmarks_propose["Propose the result"]
    end
    monados_benchmarks_measure --> monados_benchmarks_propose

    subgraph monados_compare ["monadOS Compare: by hand"]
        monados_compare_list["List the pairs<br/>task compare:run"]
        monados_compare_measure["Measure<br/>task compare:run"]
        monados_compare_table["Compare<br/>task compare:table"]
    end
    monados_compare_list --> monados_compare_measure
    monados_compare_list --> monados_compare_table
    monados_compare_measure --> monados_compare_table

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

    subgraph monados ["monadOS: after a merge of more than armorer/ and monados/benchmarks/results/ and monados/docs/benchmarks/"]
        monados_alert["Alert"]
        monados_benchmark["Benchmark"]
        monados_gate["monadOS Gate"]
        monados_hosts["VM (hosts)<br/>task test:host"]
        monados_iso["ISO<br/>task test:iso"]
        monados_judged["Speed judged"]
        monados_limits["Ask for limits"]
        monados_list["List the slices<br/>task test:slice"]
        monados_past["Speed past the common limits"]
        monados_slices["VM (slices)<br/>task test:slice"]
    end
    monados_gate --> monados_alert
    monados_judged --> monados_alert
    main --> monados_benchmark
    monados_benchmark -->|"starts"| monados_benchmarks
    monados_benchmark --> monados_gate
    monados_hosts --> monados_gate
    monados_iso --> monados_gate
    monados_list --> monados_gate
    monados_slices --> monados_gate
    main --> monados_hosts
    main --> monados_iso
    monados_benchmark --> monados_judged
    monados_benchmark --> monados_limits
    main --> monados_list
    monados_benchmark --> monados_past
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
        settings_clocks["Time servers<br/>task clocks:check"]
    end
    settings_check --> settings_alert
    settings_clocks --> settings_alert
    main --> settings_check
    main --> settings_clocks

    you(["You"]) --> pr["Pull request"]
    renovate_renovate -->|"new versions"| pr
    ci_gate -->|"all passed"| main[("main")]
    monados_release_publish --> release[("Release")]
    monados_release_publish -->|"moves it forward"| stable[("stable")]
    stable --> machines["Your machines<br/>nh os switch --update --ask"]
    monados_gate -->|"the last green commit"| monados_release_choose
    monados_benchmarks_propose -->|"new result"| pr
    ci_alert -->|"opened when the gate is red, closed when green"| red[("Issue with the label red")]
    labels_alert -->|"opened when it fails, closed when green"| red
    monados_release_token_alert -->|"opened when it fails, closed when green"| red
    monados_release_alert -->|"opened when it fails, closed when green"| red
    monados_alert -->|"opened when the gate is red, closed when green"| red
    renovate_alert -->|"opened when it fails, closed when green"| red
    settings_alert -->|"opened when it fails, closed when green"| red
```

<!-- end of map: ci -->

Times are those of Zurich. Both maps are drawn from the workflows and the Taskfiles;
the arrows no file states, such as `stable` to your machines, are in
`tools/maps/templates/ci.tmpl`.

On a workstation, `nh os switch --update --ask` installs the last release. To try the work
of a clone until the next reboot: `nh os test --override-input monad 'git+file://<path of
the clone>?dir=monados'`; a new file counts only after `git add`. A fix that cannot wait for Sunday: merge it, wait
for monadOS to be green, then start monadOS Release from the Actions tab.

The machines of a fork update from its own `stable`, which nothing there moves. Turn on its workflows once, in the
Actions tab. Once CI and monadOS are green on `main`, run `git push origin main:stable`, or on GitHub delete `stable`,
and make it again from `main`.

## When a Check Fails

A job fails where its task fails: run that task locally. A job that holds a key only CI
has shows the cause in its log. Read the message first: many say what to do. VM (hosts),
VM (slices) and the jobs of monadOS need KVM; those of monadOS run after the merge, so
their fix is a new pull request. The summary of a CI run on `main` names the merges that a
red covers. After a fix outside the repository, press "Re-run failed jobs"; also when the
checkout is what failed, with "Operation too slow": GitHub sent nothing three times. Each
job but the gates and the alerts needs a row here, or `task check` fails.

| CI job | Run | Usual fix |
| --- | --- | --- |
| Checks, in the CI workflow | `task check` | `task fmt` for formatting, `task docs` for `monados/docs/options.md` or a map, `task generate` in `armorer/` for its generated files, `task annotate` for a license, `git add` for an untracked file. `out of memory`: a limit in `monados/scripts/flake/check` |
| Commits, in the CI workflow | `task lint:commits`, `PR_TITLE='<title>' task lint:title`, and `task history:check` in `monados/` | the title is edited on GitHub, and the checks run again. No signature: [Sign Your Commits](#sign-your-commits). "Lost, changed or moved": "A Result That Cannot Merge", below. "Nothing says ... any more": `task steps:words` in `monados/` |
| Lockfiles, in the CI workflow | `task lock:check` | `task lock`, then commit the lockfiles |
| Test (builds), in the CI workflow | `task test:unit:builds` | fix the program or the test that the log names last, by what its red means |
| Test (longest build), in the CI workflow | `task test:unit:longest` | as for Test (builds) |
| Test (Nix), in the CI workflow | `task test:unit:nix` | fix the code, or the test when the behaviour changed on purpose. `chrome-headless-shell` not found: `task bootstrap`; "shared libraries": install the one it names. `std::bad_alloc`: the piece of the Nix tests that the log names passed its limit of memory; build fewer machines at once in its tests |
| Test (Python), in the CI workflow | `task test:unit:python` | fix the script, or its test when the behaviour changed on purpose |
| List the hosts and the slices, in the CI workflow | `task test:changed -- upstream/main` in `monados/` | the flake does not evaluate: `task check` says where. nix killed: the memory of the runner ran out, so lower `GROUP_SIZE` in `monados/scripts/test/changed` |
| VM (hosts), in the CI workflow | `task test:host -- <host>` in `monados/`, with the host in the name of the job | the message names each failed check; an install that stopped prints its log |
| VM (slices), in the CI workflow | `task test:slice -- <slice>` in `monados/`, with the slice in the name of the job | the message names what the slice lost |
| List the slices, in the monadOS workflow | `task test:slice -- --list` in `monados/` | the flake does not evaluate: `task check` says where |
| VM (slices), in the monadOS workflow | `task test:slice -- <slice>` in `monados/`, with the slice in the name of the job | the message names what the slice lost |
| VM (hosts), in the monadOS workflow | `task test:host` in `monados/` | the message names the host and each failed check |
| ISO, in the monadOS workflow | `task test:iso` in `monados/` | the last step in the log says where the installation stopped |
| Benchmark (audio) / Measure, in the monadOS workflow | `task bench:audio` in `monados/` | the message names the setting of `monados/modules/audio/` that lost its effect, or says that NixOS loses nothing: look in `monados/modules/audio/benchmark/`, then in what nixpkgs changed |
| Benchmark (boot) / Measure, in the monadOS workflow | `task bench:boot` in `monados/` | `monados/modules/boot/splash.nix` no longer brings the passphrase forward |
| Benchmark (disks) / Measure, in the monadOS workflow | `task bench:disks` in `monados/` | the message names what `monados/modules/disks/workstation.nix` lost |
| Benchmark (disks-server) / Measure, in the monadOS workflow | `task bench:disks-server` in `monados/` | a step failed; its page only lists a slow disk. With no entry yet it stays green: a warning, its log's end in the summary |
| Benchmark (memory) / Measure, in the monadOS workflow | `task bench:memory` in `monados/` | the message names what `monados/modules/memory/` lost, or what NixOS no longer does: look in `monados/modules/memory/benchmark/`, then in what nixpkgs changed, or a process killed beside the program: that run does not belong on that machine. "Does not say so": find the kill in the kernel log. `TimeoutError`: the kernel log above names who killed the shell of the driver |
| Benchmark (network) / Measure, in the monadOS workflow | `task bench:network` in `monados/` | the message gives each measure past its limit, with its value, or what NixOS passes too: look in `monados/modules/network/`, its `benchmark/` for NixOS, or in the packages updated, for what moved it |
| Benchmark (server) / Measure, in the monadOS workflow | `task bench:server` in `monados/` | a step of the installation or of the start failed, or the message gives the measure of the server at rest past its limit: a slice of `monados/roles/base.nix` or `server.nix`, or a package updated, that now works or keeps memory at rest. With no entry yet it stays green |
| Speed judged, in the monadOS workflow | nothing: it only tells that `disks-server` judged its speed | red, the runner failed: "Re-run failed jobs". Skipped after a green benchmark, it is no fault: the open issue waits for the next run, and `stable` too when that kind of processor has too few runs |
| Speed past the common limits, in the monadOS workflow | nothing: it only tells that `disks-server` lost more than the common limits, within those of its processor | it turns nothing red. The run closes no issue, and moves `stable` only with no red of `disks-server` since the last Speed judged |
| Ask for limits, in the monadOS workflow | its log | it turns nothing red, and the next run that is not judged asks again. The issue it opens: "A Processor with No Limits", below |
| Benchmark (…) / Propose the result, in the monadOS workflow | its log | only the benchmark page lacks the result; monadOS should stay green (not verified). "Still open": "A Result That Cannot Merge", below |
| Choose the last green commit, in the monadOS Release workflow | `monados/scripts/release/choose`, with `gh` logged in: it only reads | no commit of `main` is green in CI and monadOS with its speed judged: re-run or fix the red one, then start monadOS Release by hand. "GitHub did not answer": only start it again. "`stable` stays behind": every green commit after it waits for a run that judges its speed, or that takes away a red of `disks-server`: cure that red first. Then, on the run it names, re-run only Benchmark (disks-server) / Measure |
| Publish the release and move stable, in the monadOS Release workflow | its log | token refused: accept the permission waiting where `monad-release` is installed. "`main` no longer holds these": wait for a newer green commit. Once fixed, start monadOS Release by hand |
| Take the token of monad-release, in the monadOS Release Token workflow | its log | permission not granted: accept it where `monad-release` is installed, after adding it to the App if none waits. Refused key: renew it in its environment |
| List the pairs, in the monadOS Compare workflow | `task compare:run -- --list <benchmark> <base> <head> <pairs>` in `monados/` | the message names the input to correct. "No commit of this clone": push the branch that holds it, and start it again |
| Measure, in the monadOS Compare workflow | `task compare:run -- <benchmark> <base> <head> 1 <new folder>` in `monados/` | "measured nothing": the log of that commit, above or in the artifact of the pair, says where its benchmark stopped. "Re-run failed jobs" adds the pair to the others |
| Compare, in the monadOS Compare workflow | `task compare:table -- <folder of the artifacts> <pairs>` in `monados/` | no pair has both runs: read the red Measure first |
| Compare, in the Settings workflow | `task settings:check`, as the owner | "GitHub did not return": give the App read access to it, never write; if only write shows it, make `--read-only` of `scripts/settings` skip it |
| Time servers, in the Settings workflow | `task clocks:check` in `monados/` | "no longer an address": in `monados/modules/network/clocks.json` write the new one, of the same family, that passes the command of the message. "no answer": change nothing, the next run asks again; for days, put another resolver in `monados/scripts/clocks/check` |
| Renovate, in the Renovate workflow | its log | token of `monad-deps` refused: its key or its installation changed; renew them. While red, its issue gets a comment at each run |
| Label the pull requests, in the Labels workflow | `GH_TOKEN=$(gh auth token) GITHUB_REPOSITORY=andreaaazo/monad scripts/ci/label`: it writes the labels | follow the message. Past a limit of GitHub: the next run, within hours, makes the rest |

### A Result That Cannot Merge

Each result of a benchmark has its own pull request, which no later one replaces. While a
pull request of a person is up to date with `main`, it closes instead of merging, and the
next run of monadOS opens it again if the result still differs. Read only its last comment,
which names what got worse, as a warning in its run does.

When it only stays behind `main`, press "Update branch": its auto-merge, turned on by
`monad-bench`, does the rest. Never turn that off and on by hand: the auto-merge of a
person waits for a review.

When it waits for that review, is red or in conflict, add its entry after those of `main`:

```bash
name=network
branch='benchmarks/network-<commit>'
git fetch origin main "${branch}"
git switch --create result origin/main
cd monados
git show "origin/${branch}:./benchmarks/results/${name}.jsonl" | tail -n 1 >/tmp/run.json
git show "origin/${branch}:./docs/benchmarks/${name}.md" >/tmp/page.md
task history:add -- "${name}" /tmp/run.json /tmp/page.md
```

Open a pull request with the two files it changed, then close the other and delete its
branch. When `benchmarks/results/` did not change, the result opens no entry: only close.

### A Processor with No Limits

GitHub picks the processor of each run. On one whose generation has fewer than three runs in
`monados/modules/disks/benchmark/runs.csv`, `disks-server` judges no speed, and the run moves
neither `stable` nor the issue of a red. At the third, an issue lists the runs:

1. Wait until a later commit of `main` is green with Speed judged green, and no monadOS
   issue is open: a slowdown merged while these ran would set their limits. While `runs.csv`
   holds no run, none is judged: start monadOS Compare instead, with one commit as both, take each
   `base.json` and `head.json`, and write in `LIMITS` too what they give, as the tests of step 4 ask.
2. Take the `run.json` of the first three that have, in `versions`, the `measures` of the last one, as
   another measured otherwise: `gh run download <run> --name <artifact of the issue>`.
3. Give each two columns in `runs.csv`, `<8 digits of the commit> <CPU family>-<model>
   <processor> plain` and `… monados`, with `.<pair>` after the digits when a commit has several, and the medians of the samples of Plain NixOS and of
   monados.
4. `task test:unit` then prints the line to add to `OWN_LIMITS` of `limits.py`, beside that file.
5. Open a pull request that closes the issue.

If GitGuardian finds a secret, revoke it first: once pushed it is public, and a new
commit does not hide it.

## Where Things Go

| Path | What it is | Before you change it |
| --- | --- | --- |
| `monados/` | the NixOS configuration of every machine | read [`monados/README.md`](monados/README.md): its design characteristics judge every change |
| `armorer/` | the design system for Monad, in Go | read [`armorer/README.md`](armorer/README.md): its design characteristics judge every change |
| `tools/checks/` | formatters and linters of the whole repository | a stricter rule must pass on every existing file; a new language comes with a good file and a wrong one, in `scripts/test_refusals.py` |
| `tools/commits/` | the rules of commit messages | a new module adds its scope here |
| `tools/maps/` | the maps of this page, and the checks of the benchmark lists, of the modules, of Renovate's relock and of the rules of CI | run `task docs`, and look at the maps on GitHub; a new rule comes with a fault it refuses, in `scripts/test_docs.py` |

- **Versions** are pinned, and Renovate updates them. One changed by hand: run
  `task lock` and commit the lockfiles with it. For a security fix in an input of
  `monados/flake.nix` that cannot wait for its release age, run `task update -- <input>` in
  `monados/`, and name the input and the fix in the title.
- **Licenses**: every file has an SPDX header. `task annotate` adds the missing ones,
  in a `.license` file beside a file that cannot hold a comment. A new generated file
  goes in [`REUSE.toml`](REUSE.toml) first: a header inside it would be lost.
- Everyone who takes part follows the [`CODE_OF_CONDUCT.md`](CODE_OF_CONDUCT.md).
