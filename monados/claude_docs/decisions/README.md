<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Decisions

The register of the ADRs of the project: one line for each, in the order they were
written. A line is only ever added, never changed: the status of an ADR is in its file,
and a new decision that replaces an old one says so in its own line. Read from the top,
this is the history of the project.

| ADR | Date | Area | Decision |
| --- | --- | --- | --- |
| [0001](0001-adopt-the-harness.md) | 2026-12-18 | `claude_docs` | What Claude knows of the project lives in `CLAUDE.md` and `claude_docs/`, kept by Claude alone, and the skills act as the roles of an engineering company, hold their bar, and get the critique their risk asks for |
| [0002](0002-nothing-outside-the-harness-points-to-claude-docs.md) | 2026-12-18 | `claude_docs` | Nothing outside `CLAUDE.md`, `.claude/` and `claude_docs/` names or points to `claude_docs/` or what it holds, and a change inside it is described by what changes; words only, from today |
| [0003](0003-the-installer-creates-no-folder-under-the-persistence-root.md) | 2026-12-18 | `installer/program` | The installer writes its log into the folder of the persistence slice, made by the activation that `nixos-install` runs, and creates no folder that the slice persists |
| [0004](0004-the-nvidia-card-turns-off-when-idle-on-every-notebook.md) | 2026-12-18 | `modules/graphics` | The NVIDIA card turns off when idle on every notebook with two cards: before GA102 through the `finegrained` option of nixpkgs, with offload and no offload command; from GA102 by the driver |
| [0005](0005-the-power-profiles-stay-two-runtime-profiles.md) | 2026-12-18 | `modules/power` | The power profiles stay the two runtime profiles of TLP, with the Intel and AMD graphics cards added; a specialisation waits for a kernel per profile |
| [0006](0006-dynamic-boost-stays-on-and-the-cpu-registers-stay-closed.md) | 2026-12-18 | `modules/graphics` | Dynamic Boost stays on with a battery and a recent NVIDIA card, and the registers of the CPU stay closed |
| [0007](0007-two-tweaks-of-the-readme-are-left-out.md) | 2026-12-18 | `modules/power`, `modules/graphics` | `intel_pstate=active` and `NVreg_EnablePCIeGen3=1` of the README are left out |
| [0008](0008-the-power-plan-is-verified-in-virtual-machines-only.md) | 2026-12-18 | `modules/power`, `modules/graphics` | The plan of power management is verified by unit tests and by a VM test of the power slice in CI, with no step on real hardware |
| [0009](0009-the-installer-creates-the-folder-of-its-log-with-the-modes-of-the-configuration.md) | 2026-12-18 | `installer/program` | The installer creates the folder of its log, when it is missing, with the modes the configuration gives it; it supersedes 0003 |
| [0010](0010-the-backlight-of-amd-panels-keeps-its-colours-in-every-profile.md) | 2026-12-18 | `modules/power` | The backlight of AMD panels keeps its colours in every profile: TLP does not turn ABM on |
| [0011](0011-the-installer-writes-its-log-at-the-root-of-the-persistence-slice.md) | 2026-12-18 | `installer/program` | The installer writes its log at `/persist/installer.log` and creates no folder for it: it reads nothing of impermanence; it supersedes 0009 |
| [0012](0012-the-home-has-one-file-per-topic-and-a-folder-only-for-a-file-that-is-not-a-module.md) | 2026-12-18 | `modules/home` | The home has one file per topic, a job of the person, and a folder only for a topic with a file that is not a module; the settings are in Nix, the source of the owner's programs is outside, and a tool keeps one configuration for every role |
| [0013](0013-the-processor-is-held-at-its-maximum-on-mains.md) | 2026-12-18 | `modules/power` | On mains the processor is held at its maximum, by a percentage on Intel and by the governor where it is safe |
| [0014](0014-pci-devices-stay-awake-on-mains-and-sleep-on-battery.md) | 2026-12-18 | `modules/power` | On mains PCI devices stay awake and the links save no power; on battery they sleep, and graphics cards may turn off in both |
| [0015](0015-tlp-writes-abm-off-in-both-profiles.md) | 2026-12-18 | `modules/power` | TLP writes ABM off in both profiles; it supersedes 0010 |
| [0016](0016-the-driver-of-amd-cards-keeps-abm-off.md) | 2026-12-19 | `modules/graphics` | The driver of AMD cards keeps ABM off, so no program can turn it on while it runs; it supersedes 0015 |
| [0017](0017-a-unit-test-reads-the-source-of-tlp-while-nix-evaluates.md) | 2026-12-19 | `tests` | A unit test reads the source of TLP while Nix evaluates, to know that TLP reads each key; the pattern is for unit tests only |
| [0018](0018-a-workflow-of-its-own-takes-the-token-of-the-release-at-each-merge-that-changes-it.md) | 2026-12-19 | `ci` | A workflow of its own takes the token of the release at each merge that changes the workflow of the release, and publishes nothing |
| [0019](0019-the-memory-benchmark-runs-data-that-do-not-shrink-only-with-a-swap-disk-and-fails-when-the-kernel-kills-anything-but-its-program.md) | 2026-12-19 | `modules/memory` | The memory benchmark runs data that do not shrink only with a swap disk, and fails when the kernel kills anything but its program |
| [0020](0020-the-memory-benchmark-gives-the-shell-of-the-test-driver-a-timeout-on-the-host-until-nixpkgs-has-one.md) | 2026-12-19 | `modules/memory` | The memory benchmark gives the shell of the test driver a timeout on the host until nixpkgs has one, noted in the root README with NixOS/nixpkgs#604564 |
| [0021](0021-the-labels-that-split-the-release-notes-are-set-after-each-merge-with-the-github-token.md) | 2026-12-19 | `ci` | The labels that split the release notes by type are set after each merge, by a workflow of its own, with the `GITHUB_TOKEN`: a third exception to one App for each job that writes |
| [0022](0022-no-app-reviews-the-pull-requests-and-the-ai-review-stays-before-them.md) | 2026-12-19 | `ci` | No App reviews the pull requests: the AI review stays before them, in `/revisiona`; CodeRabbit, Copilot code review, the Claude action and Code Review, and Gemini Code Assist are rejected |
| [0023](0023-the-ci-cd-keeps-ten-invariants-each-held-by-its-check.md) | 2026-12-19 | `ci` | The CI/CD keeps ten invariants, each held by its check: the nine of "Built to last" and labels by type; a change to the list is a new ADR |
| [0028](0028-secrets-are-encrypted-in-the-repo-with-sops-nix-and-a-post-quantum-key-per-machine-made-by-the-installer.md) | 2026-12-19 | `modules/secrets`, `installer/program` | Secrets are encrypted in the repo with sops-nix: a post-quantum age key per machine, made by the installer; the owner's key offline, passphrase-protected, in two copies |
| [0029](0029-a-new-machine-is-enrolled-after-its-first-boot-from-the-owners-pc.md) | 2026-12-20 | `modules/secrets`, `installer/program` | A new machine is enrolled after its first boot, from the owner's PC, against `main`; the installer makes its key only; it wins on the enrollment line of 0028 |
| [0032](0032-the-power-tests-run-on-representative-machines-not-on-the-hosts.md) | 2026-12-20 | `modules/power`, `tests` | The power tests run on representative machines, laptops and desktops, physical and virtual, `vader`'s values among them; never on the hosts |
| [0033](0033-after-a-reinstall-a-machine-skips-the-secrets-of-its-old-key-with-a-warning-until-the-release-carries-its-new-key.md) | 2026-12-20 | `modules/secrets` | After a reinstall a machine skips the secrets of its old key, with a warning at `nh os switch` and in the journal, until a release carries its new key; any other error of decryption fails, and a service that needs a missing secret does not start |
| [0034](0034-a-work-gets-at-most-two-reviews-and-ready-with-fixes-ends-one-with-important-findings.md) | 2026-12-20 | `.claude/skills` | A work gets at most two reviews, the second on the diff, then the user decides; "ready with fixes" ends a review with only important findings; a fact of `claude_docs/` out of line is minor |
| [0043](0043-each-work-lives-in-its-own-worktree-and-consegna-brings-it-squashed-into-the-checkout-of-the-user.md) | 2026-12-20 | `.claude/skills` | Each work lives in its own worktree, where Claude commits as the user; `/consegna` merges the default branch into it, resolves the conflicts there, and brings it squashed into the checkout of the user, who commits and opens the pull request |
