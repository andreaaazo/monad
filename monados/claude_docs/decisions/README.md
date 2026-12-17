<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Decisions

The register of the ADRs of monados: one line for each, in the order they were written.
A line is only ever added, never changed: the status of an ADR is in its file, and a new
decision that replaces an old one says so in its own line. Read from the top, this is
the history of monados.

ADRs 0002 to 0057 were moved here on 2026-12-16 from the old `monados/CLAUDE.md`, in the
order of their date: the day of the commit where their text first appeared in that file.

| ADR | Date | Area | Decision |
| --- | --- | --- | --- |
| [0001](0001-record-decisions-in-claude-docs.md) | 2026-12-16 | `claude_docs` | Claude's knowledge of monados lives in `claude_docs/` |
| [0002](0002-one-role-per-host-as-attrtag.md) | 2026-12-11 | `roles` | Exactly one role per host, as an `attrTag` |
| [0003](0003-roles-pass-settings-with-module-types.md) | 2026-12-11 | `roles` | A role passes its settings to the modules, and takes their types |
| [0004](0004-host-contract-holds-what-every-host-has.md) | 2026-12-11 | `contracts` | The host contract holds only what every host has |
| [0005](0005-host-is-data.md) | 2026-12-11 | `hosts` | A host is data: one `host.nix` with every choice |
| [0006](0006-facter-json-committed-and-redacted.md) | 2026-12-11 | `hosts` | `facter.json` is committed, filtered by one rule |
| [0007](0007-vader-is-a-placeholder.md) | 2026-12-11 | `hosts` | vader is a placeholder host |
| [0008](0008-every-nix-is-the-pinned-one.md) | 2026-12-11 | `flake.nix` | Every Nix that does work is the pinned one |
| [0009](0009-nix-static-checks.md) | 2026-12-11 | `ci` | Nix is checked by deadnix, statix and the parser of the pinned Nix |
| [0010](0010-options-reference-generated-markdown.md) | 2026-12-11 | `docs` | The reference of the options is generated Markdown, and nothing else |
| [0011](0011-disk-layout-from-settings.md) | 2026-12-11 | `modules/disks` | One disk layout, built from the settings, with values chosen by benchmark |
| [0012](0012-every-disk-fact-stated.md) | 2026-12-11 | `modules/disks` | Every fact of the disks is stated, and every derived value computed |
| [0013](0013-layout-of-a-slice.md) | 2026-12-12 | `modules` | The layout of a slice: an index, a schema, one file per topic |
| [0014](0014-unit-tests-with-nix-unit.md) | 2026-12-12 | `tests` | Unit tests with nix-unit, each refusal tested by its message |
| [0015](0015-persistence-only-user-of-impermanence.md) | 2026-12-12 | `modules/persistence` | The persistence slice is the only user of impermanence |
| [0016](0016-home-emptied-except-listed.md) | 2026-12-12 | `modules/users` | The home is emptied at every boot, except the directories listed |
| [0017](0017-sudo-rs-with-root-locked.md) | 2026-12-12 | `modules/users` | Administration through sudo-rs, with `root` locked |
| [0018](0018-immutable-accounts-hash-on-machine.md) | 2026-12-12 | `modules/users` | Immutable accounts: one person, uid 1000, the hash of the password on the machine |
| [0019](0019-every-name-to-quad9-over-tls.md) | 2026-12-12 | `modules/network` | Every name goes to Quad9 over TLS |
| [0020](0020-bbr-and-larger-send-buffer.md) | 2026-12-12 | `modules/network` | `bbr` and a send buffer of 16 MiB |
| [0021](0021-nftables-no-open-port.md) | 2026-12-12 | `modules/network` | nftables with no open port, and `ping` answered |
| [0022](0022-top-folders-are-layers.md) | 2026-12-13 | `monados` | The top folders are layers, and `core/` is named so |
| [0023](0023-capabilities-are-slices-not-core.md) | 2026-12-13 | `modules` | A capability is a slice turned on by a role, not part of `core/` |
| [0024](0024-composition-root-wires-one-list.md) | 2026-12-13 | `flake-modules` | The composition root wires every layer, from one list of modules |
| [0025](0025-store-cleanup-with-nh.md) | 2026-12-13 | `modules/nix` | The store is cleaned once a week by `nh clean all` |
| [0026](0026-flakes-without-channels-nix-for-wheel.md) | 2026-12-13 | `modules/nix` | Flakes without channels or registry, and Nix for `wheel` only |
| [0027](0027-one-github-app-per-writing-job.md) | 2026-12-13 | `ci` | One GitHub App for each job that writes, its key in an environment |
| [0028](0028-networkd-and-iwd.md) | 2026-12-13 | `modules/network` | systemd-networkd and iwd, with the VPN apart |
| [0029](0029-chrony-with-nts.md) | 2026-12-13 | `modules/network` | chrony with NTS, from four operators |
| [0030](0030-fast-or-saving-in-host-nix.md) | 2026-12-13 | `roles` | `fast` or `saving`, chosen in `host.nix` |
| [0031](0031-bluetooth-own-slice-bluez-defaults.md) | 2026-12-13 | `modules/bluetooth` | Bluetooth is a slice of its own, with BlueZ on its defaults |
| [0032](0032-no-hardening-beyond-nixos.md) | 2026-12-13 | `core` | No hardening beyond what NixOS already does |
| [0033](0033-pipewire-without-alsa-bridge.md) | 2026-12-13 | `modules/audio` | PipeWire with its PulseAudio server, and no ALSA bridge |
| [0034](0034-grub-with-plymouth.md) | 2026-12-13 | `modules/boot` | GRUB draws the menu, Plymouth the animations |
| [0035](0035-keyboard-layout-by-xkb-name.md) | 2026-12-13 | `modules/keyboard` | The keyboard layout by its XKB name, a setting of the role |
| [0036](0036-one-desktop-slice-hyprland.md) | 2026-12-13 | `modules/desktop` | One desktop slice, with the Hyprland of nixpkgs through the module of NixOS |
| [0037](0037-person-in-the-home-slice.md) | 2026-12-13 | `modules/home` | Everything of the person in the home slice, through home-manager inside NixOS |
| [0038](0038-license-in-three-places.md) | 2026-12-14 | `ci` | The license of a file is in one of three places |
| [0039](0039-machines-update-from-stable.md) | 2026-12-14 | `modules/nix` | The machines update from the branch `stable` on GitHub |
| [0040](0040-stable-moves-only-by-release.md) | 2026-12-14 | `release` | `stable` moves only through monadOS Release |
| [0041](0041-vm-tests-after-the-merge.md) | 2026-12-14 | `release` | Tests with a virtual machine run after the merge, in monadOS |
| [0042](0042-iso-tested-once-then-published.md) | 2026-12-14 | `release` | An ISO is tested once, then published by monadOS Release |
| [0043](0043-monados-one-job-per-kind-of-test.md) | 2026-12-14 | `release` | monadOS has one job per kind of test, and runs after every merge |
| [0044](0044-task-name-says-one-thing.md) | 2026-12-14 | `scripts` | A task name says one thing, the same everywhere |
| [0045](0045-one-benchmark-per-slice.md) | 2026-12-14 | `benchmarks` | One benchmark per slice, each apart from the others |
| [0046](0046-benchmark-history-only-when-something-happened.md) | 2026-12-14 | `benchmarks` | The history of a benchmark: JSON Lines, with an entry only when something happened |
| [0047](0047-benchmarks-after-every-merge.md) | 2026-12-14 | `benchmarks` | Every benchmark runs after every merge, and is part of the green |
| [0048](0048-task-run-installs-the-host.md) | 2026-12-14 | `core` | `task run` installs the host itself in a virtual machine |
| [0049](0049-swap-file-twice-the-ram.md) | 2026-12-14 | `modules/disks` | A swap file twice as large as the RAM, found through `HibernateLocation` |
| [0050](0050-root-on-disk-emptied-at-boot.md) | 2026-12-14 | `modules/disks` | `/` on the disk, emptied at every boot, with one old root |
| [0051](0051-zswap-with-swap-zram-without.md) | 2026-12-14 | `modules/memory` | zswap with a swap file, zram without |
| [0052](0052-tlp-two-profiles.md) | 2026-12-14 | `modules/power` | TLP with two profiles that follow the charger |
| [0053](0053-drivers-follow-the-report.md) | 2026-12-14 | `modules/graphics` | The drivers follow the cards of the report, NVIDIA's own driver from Turing on |
| [0054](0054-one-offline-iso.md) | 2026-12-14 | `installer` | One ISO that installs every host without a network |
| [0055](0055-mksquashfs-patched-until-4-7-6.md) | 2026-12-14 | `installer` | `mksquashfs` is patched in the ISO until 4.7.6 |
| [0056](0056-installer-one-go-program.md) | 2026-12-14 | `installer` | The installer is one Go program in the ISO |
| [0057](0057-repo-in-persist-monad.md) | 2026-12-14 | `modules/nix` | The repo is in `/persist/monad`, on a subvolume of its own |
| [0058](0058-claude-setup-only-claude-md-and-claude-docs.md) | 2026-12-16 | `claude_docs` | What Claude knows of monados is one `monados/CLAUDE.md` and `claude_docs/`, nothing else |
| [0059](0059-claude-writes-orders-and-checks-claude-docs-alone.md) | 2026-12-16 | `claude_docs` | Claude writes, orders and checks `claude_docs/` alone |
| [0060](0060-read-wide-to-narrow-one-register.md) | 2026-12-16 | `claude_docs` | Claude reads from wide to narrow, and every ADR stays in one register |
| [0061](0061-skills-only-when-the-user-asks.md) | 2026-12-16 | `claude_docs` | What Claude knows of monados is one `monados/CLAUDE.md` and `claude_docs/`, and skills come only when the user asks (supersedes 0058) |
| [0062](0062-ci-cd-built-to-last.md) | 2026-12-16 | `ci` | The CI/CD is built to last: its structure changes once, and what runs inside it moves by itself |
| [0063](0063-devops-skills-read-sources-through-gh.md) | 2026-12-16 | `claude_docs` | The DevOps skills read their sources through `gh`, never through subagents |
| [0064](0064-audit-reports-stay-in-claude-docs.md) | 2026-12-16 | `claude_docs` | The report of each audit stays in `claude_docs/audits/`, as a photo of its date |
| [0065](0065-every-skill-reads-sources-at-their-origin.md) | 2026-12-16 | `claude_docs` | Every skill reads its sources at their origin, as `claude_docs/sources.md` says (supersedes 0063) |
| [0066](0066-every-analysis-keeps-its-report.md) | 2026-12-16 | `claude_docs` | Every analysis keeps its report in `claude_docs/reports/`, as a photo of its date (supersedes 0064) |
| [0067](0067-every-skill-follows-one-structure.md) | 2026-12-16 | `claude_docs` | Every skill follows the structure and the principles of the DevOps skills |
| [0068](0068-adrs-name-the-paths-of-their-date.md) | 2026-12-16 | `claude_docs` | An ADR names the paths of its date: only its `Details:` line follows its doc |
| [0069](0069-renovate-hourly-without-limits.md) | 2026-12-16 | `ci` | Renovate leaves the `go` line of a `go.mod` alone, opens pull requests without an hourly limit, and runs every hour |
| [0070](0070-a-red-gate-opens-an-issue.md) | 2026-12-16 | `ci` | A red gate on `main` or on the pull request of a bot opens an issue |
| [0071](0071-release-notes-size-and-a-monday-run.md) | 2026-12-16 | `release` | The release notes leave out the benchmarks and group the dependencies, the size of the ISO is shown, and monadOS Release runs again on Monday |
| [0072](0072-benchmarks-propose-only-a-new-entry.md) | 2026-12-16 | `benchmarks` | Every benchmark runs after every merge and is part of the green, and proposes a pull request only when its history gets an entry (supersedes 0047) |
| [0073](0073-iso-tested-once-attested-then-published.md) | 2026-12-16 | `release` | The ISO is tested once, attested by monadOS, then published (supersedes 0042) |
| [0074](0074-github-settings-pinning-and-private-reports.md) | 2026-12-16 | `ci` | GitHub requires actions pinned by commit, and vulnerabilities are reported privately on GitHub |
| [0075](0075-mise-cache-saved-from-main-only.md) | 2026-12-16 | `ci` | CI saves the cache of mise only from `main` |
| [0076](0076-benchmark-lists-checked.md) | 2026-12-16 | `benchmarks` | Every list of the benchmarks is checked against `scripts/bench/` |
| [0077](0077-security-and-incident-roles.md) | 2026-12-16 | `claude_docs` | Two new roles, `/security-analizza` and `/sre-indaga`, and one `/implementa` for every report of monados |
| [0078](0078-five-kinds-of-report.md) | 2026-12-16 | `claude_docs` | Every analysis keeps its report in `claude_docs/reports/`, of five kinds (supersedes 0066) |
| [0079](0079-skills-hold-the-bar-of-their-role.md) | 2026-12-16 | `claude_docs` | Every skill holds the bar of the role it names: doors, a scale of gravity, proven tests and a review of its own diff |
| [0080](0080-devops-audit-measures-and-models-threats.md) | 2026-12-16 | `claude_docs` | `/devops-analizza` measures before it judges, models the threats of the pipeline, and weighs five proposals in full |
| [0081](0081-new-skills-named-after-a-job.md) | 2026-12-16 | `claude_docs` | A new skill is named after the job it would hold in a company, and the skills of before keep their names |
| [0082](0082-design-review-before-implementation.md) | 2026-12-16 | `claude_docs` | `/revisiona` reviews a design before it is implemented |
| [0083](0083-consegna-as-release-engineer.md) | 2026-12-16 | `claude_docs` | `/consegna` ships as a release engineer: the pull request says how it was tested, what it risks and the way back |
| [0084](0084-skills-learn-what-they-missed.md) | 2026-12-16 | `claude_docs` | What Claude knows of monados is one `monados/CLAUDE.md` and `claude_docs/`, skills come when the user asks, and a skill learns what it missed (supersedes 0061) |
| [0085](0085-secure-reversible-measured-principles.md) | 2026-12-16 | `monados` | Three more principles: secure and private, reversible, measured; and no fact of the code in the principles |
| [0086](0086-claude-docs-kept-by-claude.md) | 2026-12-16 | `claude_docs` | What Claude knows of monados lives in `claude_docs/`, kept by Claude alone, read from wide to narrow, with few ADRs (supersedes 0001, 0059, 0060, 0068, 0084) |
| [0087](0087-six-kinds-of-report.md) | 2026-12-16 | `claude_docs` | Every analysis keeps its report in `claude_docs/reports/`, of six kinds, studies included (supersedes 0078) |
| [0088](0088-skills-act-as-roles.md) | 2026-12-16 | `claude_docs` | Every skill acts as a role of a large engineering company, holds its bar, and learns what it missed (supersedes 0067, 0077, 0079, 0080, 0081, 0082, 0083) |
| [0089](0089-skills-critic-and-subagents.md) | 2026-12-16 | `claude_docs` | Every skill acts as a role, holds its bar, stays free of the facts of the code, uses at most three subagents, and has its work attacked by an independent critic (supersedes 0065, 0088) |
| [0090](0090-argued-decisions-and-gates.md) | 2026-12-16 | `claude_docs` | Every decision argues why it is the best choice, in one shape, and passes five gates |
| [0091](0091-ci-target-architecture.md) | 2026-12-16 | `ci` | The CI/CD keeps nine invariants, each held by a check |
| [0092](0092-renovate-image-from-docker-hub.md) | 2026-12-16 | `ci` | Renovate runs the image `renovate/renovate` of Docker Hub, so it updates itself |
| [0093](0093-github-settings-strict-defaults.md) | 2026-12-16 | `ci` | GitHub requires pinned actions, approves every outside contributor, runs only four events, and reports vulnerabilities privately (supersedes 0074) |
| [0094](0094-no-cache-in-a-job-that-writes.md) | 2026-12-16 | `ci` | A job that writes or holds a key reads no cache |
| [0095](0095-github-settings-in-a-file-checked-daily.md) | 2026-12-16 | `ci` | The settings of GitHub are recorded in `.github/settings.json`, and checked every day |
| [0096](0096-github-settings-checked-by-monad-settings.md) | 2026-12-16 | `ci` | The settings of GitHub are recorded in `.github/settings.json`, and `monad-settings` checks them every day and after each change (supersedes 0095) |
| [0097](0097-github-settings-five-events.md) | 2026-12-16 | `ci` | GitHub requires pinned actions, approves every outside contributor, runs only the five events of the workflows, and reports vulnerabilities privately (supersedes 0093) |
| [0098](0098-skills-critique-by-risk-measured.md) | 2026-12-16 | `claude_docs` | Every skill acts as a role, holds its bar, stays free of the facts of the code, gets the critique its risk asks for, keeps its proofs on disk, and is measured on seeded faults (supersedes 0087, 0089) |
| [0099](0099-claude-docs-and-one-setting.md) | 2026-12-16 | `claude_docs` | What Claude knows of monados lives in `claude_docs/`, kept by Claude alone, read from wide to narrow, with one setting of Claude Code that opens the coordinator (supersedes 0086) |
| [0100](0100-coordinator-lanes-and-roles.md) | 2026-12-16 | `claude_docs` | A coordinator dispatches every skill as a session in its own lane, and the skills act as roles, hold their bar, get the critique their risk asks for, and are measured (supersedes 0098) |
| [0101](0101-ci-target-architecture-rows-and-thin-yaml.md) | 2026-12-16 | `ci` | The CI/CD keeps nine invariants: thin YAML by audit, a row for each job by check, and the gates of `stable` only while no key that moves it writes workflows (supersedes 0091) |
| [0102](0102-monad-release-without-workflows-write.md) | 2026-12-16 | `release` | `monad-release` gets no Workflows write until the gates of `stable` bind a source that a workflow on a side branch cannot produce, and the owner probes first whether it needs it |
| [0103](0103-claude-docs-coordinator-held-by-routes-and-hooks.md) | 2026-12-16 | `claude_docs` | What Claude knows of monados lives in `claude_docs/`, one setting opens a coordinator that dispatches every skill as a session, and a table of routes, a cap, a gate and three hooks hold it to its routes (supersedes 0099, 0100) |
| [0104](0104-release-tags-only-by-monad-release.md) | 2026-12-16 | `release` | Only `monad-release` creates the tags `monados-*`, and `release:publish` checks that a release made before holds the attested ISO |
| [0105](0105-side-branches-written-only-by-the-bots-and-the-owner.md) | 2026-12-16 | `ci` | No GitHub App but `monad-deps` and `monad-bench` creates or updates a branch other than `main` and `stable` |
| [0106](0106-every-tag-only-by-monad-release.md) | 2026-12-16 | `release` | Only `monad-release` creates, moves or deletes a tag, any tag, and `release:publish` checks that a release made before holds the attested ISO (supersedes 0104) |
| [0107](0107-a-job-with-a-key-installs-only-the-root-tools.md) | 2026-12-16 | `ci` | A job that writes or holds a key installs only the tools of the root |
| [0108](0108-settings-compared-by-a-key-that-only-reads-and-by-the-owner.md) | 2026-12-16 | `ci` | The settings of GitHub are recorded in `.github/settings.json`; Settings compares every day what a key that only reads can see, the owner compares every setting, and `monad-settings` never gets Administration write (supersedes 0096) |
| [0109](0109-monad-settings-writes-no-contents.md) | 2026-12-16 | `ci` | `monad-settings` writes no contents: the owner alone compares the merge settings |
| [0110](0110-a-lane-lands-on-landed-and-each-batch-ships-as-one-pull-request.md) | 2026-12-17 | `claude_docs` | A finished lane lands by an unsigned local commit on the branch `landed`, the batch arrives in the main checkout as uncommitted changes, and the user ships each batch as one pull request, a lane that changes the coordinator alone |
| [0111](0111-a-caught-fault-leaves-a-lesson-applied-in-a-batch-and-claude-adds-gates-alone.md) | 2026-12-17 | `claude_docs` | A fault a critic caught leaves a lesson in its report, applied in a batch by the lane that owns the skills, an escape is written by a session other than the one that erred, and Claude applies alone only an addition to a gate |
| [0112](0112-a-stop-hook-of-the-lane-agent-holds-each-lane-to-the-checks-of-its-changes.md) | 2026-12-17 | `claude_docs` | One `Stop` hook of type command in `lane.md` holds each lane to the checks of its changes, and blocks once a turn on a fault of a path it changed |
| [0113](0113-the-stop-hook-of-a-lane-writes-an-end-record-of-each-turn.md) | 2026-12-17 | `claude_docs` | The `Stop` hook of a lane writes an end record of each turn that ends with nothing in flight, after its checks |
| [0114](0114-the-coordinator-keeps-its-queue-in-a-ledger-and-waits-on-a-background-watch.md) | 2026-12-17 | `claude_docs` | The coordinator keeps its queue in a ledger, the root `.claude/queue`, appended only by four pinned commands, and waits on a background watch that ends at the first change of the board or of an end record |
| [0115](0115-a-fourth-hook-of-lead-sends-a-turn-back-when-a-lane-needs-the-watch.md) | 2026-12-17 | `claude_docs` | A fourth hook of `lead.md`, a `Stop` command, sends a turn back once when a session of a lane needs the watch and none runs |
| [0116](0116-each-report-of-a-skill-carries-the-cost-of-its-run-every-kind-of-token-at-list-price.md) | 2026-12-17 | `claude_docs` | Each report of a skill carries the cost of its run, every kind of token once at the list price, which `claude_docs/checks --cost` reads from the transcripts |
| [0117](0117-each-level-of-a-run-has-a-budget-read-after-the-run.md) | 2026-12-17 | `claude_docs` | Each level of a run has a budget in dollars and minutes, read after the run and never enforced, and Claude Sonnet 5.5 is tried on `/consegna` after five measured runs |
| [0118](0118-each-run-holds-fewer-requests-and-less-context.md) | 2026-12-17 | `claude_docs` | Each run holds fewer requests and less context: one session per increment, only the lines needed, no MCP server in a lane, and ceilings on reports and on `claude_docs/checks` |
| [0119](0119-the-effort-of-a-run-follows-its-level.md) | 2026-12-17 | `claude_docs` | The effort of a run follows its level, set at dispatch: light `medium`, normal `high`, full `xhigh`; `/consegna` `medium`; each report writes its effort beside its level |
| [0120](0120-at-the-full-level-the-author-runs-no-critic-before-revisiona.md) | 2026-12-17 | `claude_docs` | At the full level, `/progetta` and `/implementa` run no critic of their own: the two critics of `/revisiona` read the work |
