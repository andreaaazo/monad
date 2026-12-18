<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of graphics-cards-in-the-power-profiles, 2026-12-18

- Skill: /implementa
- Commit read: `5f34b26`, with the uncommitted changes of other sessions (the installer,
  other docs and ADRs), which this change does not touch.

## Agreed

- `claude_docs/reports/designs/2026-12-18-graphics-cards-in-the-power-profiles.md`,
  increment 1: the test of the power slice in a virtual machine, with the test charger of
  the kernel. Increment 2, the cards in the profiles, is the next run.
- Level: normal, because it is a two-way door that reaches the pipeline (a VM test in the
  job `VM (slices)`) and no deployment (the system of vader is the same derivation with
  and without it).

## Points

| Point | Done | Files | Door | Proof |
| --- | --- | --- | --- | --- |
| The test machine: the slice with a battery, `test_power`, no screen, no network | yes | `modules/power/vm-test/machines.nix` | two-way | `nix flake check --no-build` with `abort-on-warn` in a scratch clone: "all checks passed!" |
| The steps: `performance/AC`, charger off, `power-saver/SAV`, on, `performance/AC`, the system running with no failed unit | yes | `modules/power/vm-test/steps.py` | two-way | Ruff 0.17.6 with `tools/checks/config/python/ruff.toml`, check and format; the driver's own steps rebuilt in scratch: `ty` 1.1.0 and `ruff --select F`, "All checks passed!" |
| Its line in `test-slice` | yes | `flake-modules/vm-tests.nix` | two-way | the same flake check: `test-slice` evaluates |
| The docs of the paths | yes | `claude_docs/code/modules/power.md`, `claude_docs/code/tests.md`, `claude_docs/code/flake-modules.md` | two-way | read against the code by the critic |
| The docs command | yes, no change | `../CONTRIBUTING.md`, `docs/options.md` | | `task --dir .. docs`: no file changed |

- The test runs only in CI, in `task test:slice`, the job `VM (slices)` of
  `.github/workflows/monados.yml`, after each merge. Its red: `scripts/test/slice` prints
  the log of the machine and `power: failed`; the driver stops on the
  `wait_until_succeeds` that did not see its profile within 30 seconds, or on
  `systemctl is-system-running --wait`, which fails on a degraded system.
- Seen to fail: not run, a long test. Inferred from the sources: with
  `TLP_AUTO_SWITCH = 0`, the value without a battery, `tlp auto` keeps the profile, so
  `power-saver/SAV` never appears and the test fails after 30 seconds (the critic,
  "Failing when the slice breaks").

## Surface

- None: the system of vader evaluates to the same derivation with and without the change
  (`/nix/store/kjn2qjlzscj56j4bavv9ixwasfjm82ix-nixos-system-vader-...drv`, both, in a
  scratch clone); `test_power` loads only in the test machine.

## Rollout

- It reaches no machine: after the merge, monadOS runs it in the job `VM (slices)`. The
  owner checks that job green in the run after the merge. The signal to roll back: the
  job red on a slice that still follows the charger; then revert the commit.

## Checks

- The fast checks, `task --dir .. check`: every check green, flake check excluded, which
  reads the repository through `git+file:` and refuses the two new files while they are
  not tracked ("is not tracked by Git"). In a scratch clone with them added, the same
  script passes: "all checks passed!". Before the commit the two new files must be added
  to Git, or the flake check fails.
- The unit tests, `task --dir .. test:unit`: 99/99.
- Only CI shows the test run, in the job `VM (slices)`.

## Verified

- Verified: the configuration of the pinned kernel holds `CONFIG_TEST_POWER=m`; the
  signatures of the driver (`wait_until_succeeds`, `timeout` a `Duration`); the
  evaluation, the type check and the lint of the test; the system of vader unchanged.
- Not verified: the test run, left to CI; whether udev serialises the two runs of
  `tlp auto` (the critic, inferred).

## Way back

- Revert the commit: it removes the test and its line; nothing is kept.

## Independent critique

- Level: normal, because it is a two-way door that reaches the pipeline.
- Critic: `.claude/agents/critic.md`, run with effort medium, as the owner asked.
- Count: 3 findings: 3 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 78482 tokens, 5 minutes.

### Brief

```text
You are the independent critic of a change written by the skill `/implementa`, in the repository at `/home/andreaaazo/Dev/monad/monados` (paths below are from there).

## The work

Increment 1 of the design `claude_docs/reports/designs/2026-12-18-graphics-cards-in-the-power-profiles.md` (its "Plan", item 1; choices 3 and 4): a test in a virtual machine of the power slice. The change, uncommitted:

- new: `modules/power/vm-test/machines.nix`, `modules/power/vm-test/steps.py`;
- changed: `flake-modules/vm-tests.nix` (one line);
- docs: `claude_docs/code/modules/power.md` (the row `vm-test/` of "Files" and the bullet that starts "`vm-test/` starts a machine"; the other changes in that file's diff belong to earlier work, not this change), `claude_docs/code/tests.md` (one row), `claude_docs/code/flake-modules.md` (one line).

Read it with `git diff -- flake-modules/vm-tests.nix claude_docs/code/tests.md claude_docs/code/flake-modules.md claude_docs/code/modules/power.md` and the two new files. Other uncommitted changes in the tree (the installer, other docs and ADRs) belong to other work: not part of this change.

## The request, as the owner gave it

`/implementa claude_docs/reports/designs/2026-12-18-graphics-cards-in-the-power-profiles.md`: the first increment of that design, and nothing else.

## The bar, read each whole before you judge

`CLAUDE.md`; `README.md` (the design characteristics); `claude_docs/principles.md`; `.claude/skills/revisiona/checklist.md`; `claude_docs/sources.md`; `claude_docs/critique.md`; the ADRs in force of the area by `claude_docs/decisions/README.md` (above all 0005, 0008, 0010); the docs of the paths: `claude_docs/code/modules/power.md`, `claude_docs/code/tests.md`, `claude_docs/code/flake-modules.md`; and the existing VM tests as the pattern: `modules/disks/vm-test/`, `modules/persistence/vm-test/`, `scripts/test/slice`.

Pinned sources: nixpkgs at `/nix/store/5q9z4gxizaxcifgzyvg7nzccqi2chxm5-source` (rev `23bf3288d87fd6d46b0f2ef6e7050b770839f5d6`; the test driver in `nixos/lib/test-driver/` and `nixos/lib/testing/driver.nix`, which type checks the test script with `ty` and lints it with `ruff --select F`); TLP 1.10.2 (`linrunner/TLP`) and Linux v6.18.68 (`gregkh/linux`) with `gh api` at their tags; the configuration of the pinned kernel at `/nix/store/8dlbbl4mr8zfcwnshkq44zcq6jj2g8fz-linux-config-6.18.68`; the pinned Ruff of the checks, `mise which ruff` in `../tools/checks`, with `../tools/checks/config/python/ruff.toml`. Fetched copies, to verify at origin before you rely on them, are in `/tmp/claude-1000/s/070634747764/scratchpad/d1/tlp/` and `/tmp/claude-1000/s/070634747764/scratchpad/d1/linux/`.

## The question

Find what is wrong. Each finding with evidence anyone can rerun. First read the doc of each path, write what it says the change does, then find where the code does otherwise. Does the change do what the increment agreed, no less and no more? Would the test, as written, build (type check and lint of the driver), pass on a correct slice, and fail when the slice no longer follows the charger? Would the checklist of `/revisiona` find anything blocking or important?

By words: no `WebFetch`, no long test (no `task test`, no `task test:slice`, no VM run, no build of a test driver), nothing written in the working tree; read commands only, and short trials in a scratch copy outside it.

Return in the shape your definition gives.
```

### Reply

- **What I had:** the uncommitted change (`modules/power/vm-test/machines.nix`, `modules/power/vm-test/steps.py`, one line in `flake-modules/vm-tests.nix`, the three docs), the request, and the bar, which I read. I did not get the author's verdict, and none was in the brief. Nothing was run in a VM and no driver was built. Every trial ran in scratch: `/tmp/claude-1000/s/070634747764/scratchpad/crit2/` and `/tmp/claude-1000/s/070634747764/scratchpad/crit3/`, plus source files I fetched at the tags into `/tmp/claude-1000/s/070634747764/scratchpad/crit/`. That last folder already held another session's files; I replaced its `tlp-func-base.in`, `test_power.c` and `tlp.rules.in` with copies fetched at the same tags.
- **Tools:** Read, Bash, WebSearch, Yield, SubagentHandback. Only Bash was used, read-only in the repo.

**What the docs say the change does:** `power.md` says `vm-test/` boots the slice with `test_power`. `tlp-stat --mode` should say `performance/AC` after boot, `power-saver/SAV` once `ac_online` is `off` (through the kernel's `change` uevent and TLP's udev rule running `tlp auto`), and `performance/AC` again on `on`. Then no unit may have failed. The test shows the profile TLP chose, not the values it wrote. `tests.md` and `flake-modules.md` add power to the list of tests run by `test:slice`. The code matches the docs and the design, choice 4, line for line. The only difference from the design's trial copy is Ruff's line wrapping at 80 columns.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | `timeout=30` passes a bare int. The pinned driver flags this as deprecated with `warnings.warn` on every call, so each run's log carries a deprecation warning. Principle 11 asks for warnings to be treated as errors. Principle 13: the repo's other timeouts are `dt.timedelta` or a shell `timeout`. | minor | `modules/power/vm-test/steps.py:17`. In the pinned nixpkgs: `nixos/lib/test-driver/src/test_driver/duration.py:56-64` (`_warn_if_numeric_duration`) and `machine/__init__.py:652` (it is called from `wait_until_succeeds`). Repo pattern: `modules/network/benchmark/measures.py:408` (`timeout=dt.timedelta(minutes=1)`) and `core/vm-test/steps.py:28-30` (shell `timeout`). | verified | A driver at the pinned revision that does not warn on an int. |
| 2 | The failed-unit check runs a few seconds after `tlp.service` is active, without waiting for the system to settle. A unit that fails after that moment is not seen, so the check can pass on a machine that will have a failed unit. When it does fail, it only reports the exit status of `test -z`, not which unit failed. `core/vm-test` waits with `systemctl is-system-running --wait` first and compares a count. | minor | `modules/power/vm-test/steps.py:26,32` against `core/vm-test/steps.py:33-36` | inferred | A failing unit in this VM that the check reports by name, or proof that every unit has settled by then. |
| 3 | The boot check `performance/AC` would pass even if TLP had not seen the charger at boot. With power source unknown, TLP falls back to `TLP_PROFILE_DEFAULT=PRF`, which prints the same string. So step one shows that TLP started, not that it read the charger. Steps two and three cover the switch, and the write to `/sys/module/test_power/...` would fail loudly if the module were missing. | minor | In TLP 1.10.2, `tlp-func-base.in` (`get_next_power_profile`, the `init\|start` branch with `assigned_profile` and the unknown→default mapping) and `func.d/tlp-func-stat:214-231` (`print_saved_profile` adds ` (default)`). Matching with `grep '^performance/AC'` ignores the suffix. | inferred | None needed: this is about what the step proves, and the doc does not claim more. |

**Points I tried to break, and why they hold:**
- **The driver's checks:** `nixfmt` 1.5.0, `deadnix` 1.3.1 and `statix` with the project config pass on `machines.nix` and `vm-tests.nix`. Ruff 0.17.6 with `tools/checks/config/python/ruff.toml` passes both check and format on `steps.py` in place (`--no-cache`).
- **The driver's own type check and lint, rebuilt in scratch:** I rebuilt the driver's input file: the prepend, the hints for `monados` and `machine`, `steps.py`, then `main(monados)`. On it, `ty` 1.1.0 from the store (`--extra-search-path` pointing at the pinned test-driver sources) and `ruff --select F` both report "All checks passed!". This is an approximation of the driver's step; the real one runs only in CI.
- **The charger chain:** `echo off` reaches `param_set_ac_online`, which strips the newline in `map_get_value` and calls `power_supply_changed(test_ac)` (`test_power.c:445-489,720`, v6.18.68, mode 0644). `CONFIG_TEST_POWER=m` is in the pinned config at line 5540, and the test's kernel is `linux_default = linux_6_18`.
- **TLP's reading of the charger:** the rule `ACTION=="change", SUBSYSTEM=="power_supply"` runs `tlp auto` (`tlp.rules.in:7`, 1.10.2). `test_ac` is `Mains` and comes first in lexical order. TLP stops at the first Mains supply, offline meaning battery (`tlp-func-base.in:899-930`). `test_*` is not in `RE_PS_IGNORE`.
- **TLP under `TLP_DISABLE_DEFAULTS=1`:** `TLP_ENABLE`, `TLP_AUTO_SWITCH` and `TLP_PROFILE_AC/BAT` are kept as essential defaults (`tlp-readconfs.in:38`; read from the fetched copy, not checked at origin).
- **The pinned TLP version:** it is 1.10.2 (`pkgs/tools/misc/tlp/default.nix:33`).
- **A race between the off and on runs of `tlp auto`:** `tlp auto` takes a non-blocking lock (`lock_tlp_nb`), and the state file is written before the values are applied (`has_power_profile_changed`). So the test can see SAV while the first `tlp auto` still holds the lock. But udev handles a device's events one at a time, and both events are for `test_ac`, so the second `tlp auto` waits for the first. This last step I inferred from how udev works; I did not reproduce it.
- **Failing when the slice breaks:**
  - With `TLP_AUTO_SWITCH=0`, `auto` keeps the last profile, so `power-saver/SAV` never appears and the test times out after 30 s.
  - If the battery profile were no longer SAV, the test fails as well.
  - With `TLP_AUTO_SWITCH=2`, the test passes, which is right: the behaviour is the same.
- **Scope:** exactly plan item 1, no more and no less. The `power.md` hunks outside the `vm-test/` row and bullet belong to earlier work.
- **The docs:** the doc of every changed path was updated, including `flake-modules.md:78`. No other doc still says "disks and persistence" (I searched; only ADR 0008's context does, as history). The task graph in `../CONTRIBUTING.md` does not change.
- **Pattern and headers:** both new files have the license header and no comments. The layout follows `modules/persistence/vm-test/`. `globalTimeout`, `forceAccel`, `restrictNetwork` and `vlans = [ ]` are the same as in the other two tests.
- **Principle 4 and the checklist:** the long test is named as left to CI (job `VM (slices)`, `timeout-minutes: 30`). The `/revisiona` checklist finds nothing blocking or important.

**Runner-up (choice 3):** `X_SIMULATE_PS`. It needs no kernel module, so the test would not depend on the distribution kernel keeping `CONFIG_TEST_POWER=m`. It switches without uevent timing and would be a little faster. The design rejected it on Verifiable, which still holds: it skips the uevent and the udev rule, and those are exactly what this test exists to cover. Today the module is built. The case for it returns only if a future kernel choice drops `test_power`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: `timeout=SWITCH`, a `dt.timedelta` of 30 seconds | `duration.py:56-64` of the pinned driver | |
| 2 | Accepted: `systemctl is-system-running --wait`, the first check of `core/vm-test/steps.py` | `core/vm-test/steps.py`, `RUNNING` | |
| 3 | Accepted: `power.md` says the first step shows only that TLP started | `tlp-func-base.in` of 1.10.2, the default profile | |

### Rebuttal

None: no finding was rejected.

## Sources

All read on 2026-12-18.

- nixpkgs `23bf3288`: `nixos/lib/testing/driver.nix`, `nixos/lib/test-script-prepend.py`,
  `nixos/lib/test-driver/src/test_driver/machine/__init__.py`, `duration.py`.
- The configuration of the pinned kernel, `linux-config-6.18.68`.
- TLP 1.10.2 and Linux v6.18.68 with `gh api`, as the design names them.
- Ruff 0.17.6 of `tools/checks`; `ty` 1.1.0 of the pinned nixpkgs, from the store.
- `task --dir .. check`, `task --dir .. test:unit`, `task --dir .. docs`; `nix eval` and
  `scripts/flake/check` in scratch clones.
