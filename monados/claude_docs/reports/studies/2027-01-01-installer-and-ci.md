<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# What installs, builds, measures and ships, against the principles, 2027-01-01

- Budget: 4000 words (the manager session, for the user, 2027-01-01)
- Skill: `/revisiona`, the level full: `installer/`, `scripts/release/` and `../.github/` are critical parts
- Commit read: `22febc05`; each finding checked again on `312be0a7`
- Read: `installer/`, `scripts/`, `benchmarks/`, `docs/`, `Taskfile.yml`, `mise.toml`, and what of `../.github/`, `../tools/` and `../scripts/`
  serves them, by nine readers, each with a part, and two critics

## Verdict

Not ready by the letter of the scale: R1 to R4 break a principle where a person or a machine pays for it. The structure is right (ADR 0245), and
no production code fails to do what its doc says on the main path. What is wrong has three causes: the guide was never walked from each
state a reader starts in; the same fact is written twice between the installer and the slices; and CI has places where a red is not seen.

## Findings

By weight. Size: S, under 100 changed lines; M, one pull request; L, more. "Work" says what became of it on 2027-01-01.
"Reproduced" means run again by me; "verified", read on the source. The letters are branches, all built today: (a) `ci/no-check-hides-a-red`,
(b) `fix/installer-fails-closed`, (c) `docs/installer-steps-a-person-can-follow`, (d) `test/guide-words-and-people`, (e)
`ci/one-release-age-for-every-input`, (f) `fix/owner-files-stay-whole`.

### What could lose data, lock out, or hide a red

| # | Where | Harm | Breaks | Sure | Cure, size | Work |
| --- | --- | --- | --- | --- | --- | --- |
| R0 | `installation/installation.go:251` | a workstation erased one disk of a btrfs, RAID, LVM or ZFS set with no word on the others | 11 | reproduced | the check of a server for every role | #591 |
| R1 | `scripts/copy:390` | a history that Git cannot read passes for none: "The copy is whole", and the key of the stick loses the list of the devices, so `restore` refuses each copy there, the good ones too | 11 | reproduced | tell missing from unread, stop before the stick is touched; S | `monados-copies-kept` |
| R1a | `installation/stick.go:121` | a repair whose key stick fell off writes the new key to a plain file in memory, reads it back equal, closes the old key | 11, 9 | verified; the `dd` reproduced on a tmpfs | `conv=nocreat`, as the slice does; S | `monados-copies-kept` |
| R1b | `scripts/copy`, `scripts/secrets/owner`, `installation/repair.go:136` | a second copy of a day replaced the first; the two sticks of the key of the secrets are never read back; a repair after a stopped install drops `key.pub` | 11 | first and third reproduced, second verified | S each | #593; `monados-copies-kept` |
| R2 | `../.github/workflows/`, the `if` of `alert` in five | a release, or a Renovate, that reaches its time limit tells nobody | 11 | verified on GitHub's docs; `failure()` inferred | count `cancelled` of a needed job; S | (a) |
| R3 | `../tools/maps/templates/modules.tmpl:17` | one key or a `\|\| true` in a Taskfile turns Checks, a slice, a benchmark or the release green with nothing run | 11 | reproduced: 18 forms, 18 pass | an allowlist; S | (a) |
| R4 | `../.github/renovate.json:197` | five flake inputs, whose modules run as root, enter hours after their commit | 16 | verified | one release age for every input; M | (e) |

### The guide, `installer/README.md`

| # | Harm | Sure | Work |
| --- | --- | --- | --- |
| R5 | no page or screen says that a workstation empties the home at each restart; the page keeps two folders there for days | verified | (c) |
| R6 | after a repair with no copy of the folder, no step brings the host back into it: the next update finds no such host | verified | (c) |
| R7 | who left Secure Boot off is told later to turn it on: the server then does not start | verified | (c) |
| R8 | "A Machine with Secure Boot On Does Not Start" mends nothing, and never names the older versions of the boot menu | verified | (c) |
| R9 | on monadOS nothing mounts a stick, and no step says how | verified | (c) |
| R10 | "Start Again", step 3, fails as typed on the PC that it describes | reproduced | (c) |
| R11 | "A Server Is Stolen" gives a cloud server only steps that it cannot do | verified | (c) |
| R12 | the stick types as a US keyboard, unsaid, and the page asks for a name with hyphens | verified | (c) |
| R13 | nothing checks `person.nix` before the ISO is built and written | reproduced by a reader | (d) |
| R14 | most quoted words of the cloud, the repair and the key stick, and 52 numbers of steps, are held by no test | verified | (d) |

They break "Steps for a person" of `CLAUDE.md`, and 11 or 9. S each. Two more, found here and cured: the ISO built in the folder stopped its exchange
(#590), and the greeting of an update that waits ended as one that is over (#585).

### The same fact twice

- **R15.** 54 facts are written twice or more between the installer and the rest: 24 have nothing that holds the two, 7 of them differ today, and 20 more are held by
  machine tests alone. Breaks 9, 1 and the table of the layers. The slices offer nine facts by options, and the installer types about twenty by heart. Verified. L. Given
  to me, as one design with what `monados-review-modules` found between `boot` and `disks`.
  What both lists say: the facts are of two kinds. Some belong to the version being built, and want a read-only option or a program of the slice: the labels, the key and
  the table of the stick, the letters of the passphrase, how the keys of the boot are made. The others were written by an older version that is still on the disk: the roots, the
  slots, the line of the kernel, `monad-boot`. Those are a published interface, and want to be asked, not typed.
- **R16.** `installation/repair.go:226`: if the folder of the boot's roots moves, a repair says "Keys that enter no more: none", skips the retirement, and the lost key still
  enters. Reproduced. S. (b)
- **R17.** `internal/machine/machine.go:389`: the labels of a monadOS disk lack those of the cloud, so the last screen before the erase does not say that one is there. Reproduced. S. (b)
- **R18.** `installation/image.go`: eight names of `/etc/installer.json` can change in Go with every test green, and two then fail in silence. Reproduced by a reader. S. (b)

### Controls with no test

- **R19.** Nothing is red if the ISO lets `root`, whose password is empty, in by SSH. Principle 16. Reproduced by critic B. S. (b)
- **R20.** Nothing is red if `cloud-server` stops hearing a lost connection: the open disk stays in the memory of the provider. Principle 4. Reproduced by critic B. S. (b)
- **R40.** `internal/terminal/terminal.go`, `Confirm`: Enter alone could become a yes at every question, as "Install with Secure Boot off?". 4. Reproduced by a reader. S. (b)
- **R41.** `installation/stick.go`, `writeStickKey`: a key stick that gives back other bytes of the same length could pass, and a repair then closes the old key. 4. Reproduced by a reader. S. (b)
- **R42.** Ctrl+C during a repair, and while a secret is typed. 4. Reproduced by a reader. S. (b)
- **R43.** Four of the six scripts `lock` could say "not in line" and end green. 4. Reproduced by a reader. It goes with R22.

Of 222 faults seeded one at a time in the installer, the scripts, the workflows and the two images, 196 are seen before the merge, 3 change nothing and 23 are not seen. Today's code is right in
each of these places.

### Scripts and CI

- **R21.** `Taskfile.yml`: each Go program is named in four tasks, and a fifth has no lint, in green. 9, 11. Reproduced by a reader. S. (a)
- **R22.** Twelve copies of `bootstrap` and `lock`, 2,051 lines, do what `mise install --monorepo` and `mise lock --check` do, which ADR 0111 never weighed. 8, 10.
  Reproduced by a reader; the two commands are there in the mise of this PC. About 1,900 lines less. M, after (a).
- **R23.** The start of a script is written 32 times beside the two frames that hold it. 13. About 1,300 lines less. Not now: it waits for the copy to leave `scripts/`.
- **R24.** Each pull request that changes a test waits for `installer-repair`: 29 minutes at the median, and no budget holds it. Fast. M. `monados-qa-tests`.
- **R25.** Five tests of the installer start from SATA and NVMe disks with the QEMU that lost 26 of 296 starts from a USB stick; two tests have the guard. 5. The rate there is not
  measured. S. `monados-qa-tests`.
- **R26.** `alert` is written seven times, and the rules of the workflows are 699 lines of gomplate, a third of them a second copy of the jobs. 9. Cure: one `alert.yml`, and the
  rules in Python on the same JSON. M each, after (a).

### Measures

- **R29.** `roles/server.nix:25-32`: the costs that an owner accepts are better than the true ones. Against 78 runs that CI kept: a large file read up to 31% slower, not 15; small
  synced writes up to 69% fewer, not 60; the programs take a third less space, not half. 9. Reproduced. S. `monados-review-base`, its R6.
- **R30.** Of the 51 settings chosen for speed, size or power, 25 have a check that is red when they are lost, 18 are marked not measured with their source, 6 are measured with no guard, 2
  have neither: `integritysetup --sector-size 4096` (`modules/disks/legs.nix:96`), which no later version can change without a format, and `ssd` on the disk of the cloud
  (`shared.nix:27`). 18. Verified. One trial of the first before the first server; S.
- **R31.** The tables of the page of a benchmark are text beside the run that holds the same numbers, and `audio` and `boot` already differ. 9, 12. Reproduced. M, with the seven copies of
  the same table. `monados-bench-reader` has it.
- **R32.** `docs/options.md` mixes the 45 options that a person writes with the 107 of the slices. 14. S.

### The Go program of the installer

- **R33.** `internal/installation/prepare.go:176,381`, `cloud_install.go:139,172`: the files of the owner's folder are emptied before they are written, so a full disk or a power cut on the PC
  leaves `{` in place of `host.nix`. The safe way is in the same package, for the password alone. 5. Reproduced by a reader. S. (f)
- **R34.** `internal/command/command.go`: a second Ctrl+C kills the `umount` or the `cryptsetup close` that runs after the first. 11. Reproduced by a reader. S. (f)
- **R35.** `cmd/installer/main.go:219`: an action that the program does not know falls into the one that erases. 11. Verified. S. (f)
- **R36.** `internal/interview/text.go:64`: a folder passes for a time zone. 11. Reproduced by a reader. S. (f)
- **R37.** `internal/installation`: six capabilities in 28 files and 5,730 of the 12,059 lines, tied by one object of 48 fields that 203 methods share; no entry point uses more than 36 of them.
  `installation.go` is in 35 of the last 62 commits of the package. 1. Measured. Cure: three cuts, what opens a server, what drives a cloud, one engine of steps, then a rule on the imports. L,
  after R15, which moves the same files.
- **R38.** `../tools/checks/config/go/golangci.yml`: `maintidx` has a threshold of 65, so 432 of 458 files of Go turn it off: a check that cannot fail. 11. Reproduced. At its own default it finds nothing in the
  installer. S, and wide.
- **R39.** For the author: principle 7 has no exception for the doc of an exported name, which our linters ask (141); 114 more comments have no such excuse. And a new `host.nix` of any owner gets the license
  and the name of the author of monadOS (`text.go:34`).

### Smaller ones

| # | Where | Breaks | Cure |
| --- | --- | --- | --- |
| a | `../CONTRIBUTING.md:233,236,254,450`: minutes, a label and a red that are no longer so | 9 | say where to read the minutes, not how many |
| b | `../scripts/ci/`, 11 scripts with 54 equal lines each | 13 | with R23 |
| c | `../tools/maps/scripts/docs`: the rules of CI under the name "the maps", with a help of 1,123 words | 13, 14 | two tasks |
| d | `../tools/checks/scripts/bash/lint`: `SHELLCHECK_OPTS` of the machine gets in; a script of `sh` is read by no lint | 6, 11 | 4 lines |
| e | each `"{{.SCRIPTS}}/…"`: in a folder whose path has a space no task runs | 6 | `shellQuote` |
| f | `scripts/secrets/test_secrets.py`, `scripts/test_copy.py`: the false terminal twice, and they differ | 9 | one file in `tests/` |
| g | `installer/iso/tests.nix`: 190 of its lines test the guide; `installer/memory/tests.nix`: 5 of 13 test `program/` | 1 | a file beside what they test |
| h | the help of `Taskfile.yml`: `test` runs "before a release"; `check` says "who reads the secrets" | 9 | two lines |
| i | `contracts/host`: any text for the name of a host, a strict one in the installer | 3 | R10 of the base |
| j | `remote/inside.go:63`: a program not known by name runs on the PC, not on the server | 6 | refuse it; with R37 |

## On decisions of the user

The better practice, never a defect:

- **R27.** The gate lifted for a queue, and runs of `main` cancelled: from #528 to #564 no combined tree had a run that ended. `stable` was never at risk, since it wants both gates
  on the commit itself. And 87% of the minutes that a push of `main` spends in virtual machines repeat what its pull request passed on the same tree. Better: `strict` off for good, `Gate` always required, and each push tests what no one tested, proposal 1b of
  `claude_docs/reports/devops/2026-12-26-the-ci-from-the-pull-request-to-the-release.md`.
- **R28.** The thirty equal runs of ADR 0188: after 31 runs the count is 2, with three reds alone; at that rate the chance of thirty is 4%. Better: a red alone starts the count again only when it
  is red again on the same commit, a fault that CI cannot see.
- `bench:<name>`, `scripts/bench/` and a task for each benchmark: one task `bench:*` would take 110 lines away, and a new benchmark would touch 5 files, not 7.
- `bluetooth.mode` is the one answer of a person with no number (ADR 0178 leaves it to them).

## The map, principle by principle

| # | In what installs, builds, measures and ships |
| --- | --- |
| 1 | R15, R37. The copy of the folder, one capability in `scripts/`, `flake-modules/` and `modules/folder/`, waits for the design that ADR 0245 names |
| 2 | the packages of Go have no cycle and no low one that imports a high one; the facts of R15 cross the layers by text |
| 3 | the interview is drawn from the types of the host; R18, and smaller one i |
| 4 | R14, R19, R20, R24, R40 to R43. Each level has its task and its job; the Go tests see each step that fails, in turn |
| 5 | R25, R33. No TODO; every tool has its lock |
| 6 | smaller ones d, e, j |
| 7 | R39. Nothing else but licenses and directives |
| 8 | R22. The three workarounds of the ISO are still needed, and none fails once it is not (`monados-ships-iso`) |
| 9 | R15 to R18, R26, R29, R31 |
| 10 | R22. What the images carry: `monados-ships-iso`, `monados-ships-cloud-install` |
| 11 | R0 to R3, R13, R16, R21, R34 to R36, R38: the principle most broken here |
| 12 | R31; `flake-modules/copy.nix` writes Bash as text, and goes with the design of the copy |
| 13 | R23; smaller ones b, c |
| 14 | R24, R26. The command of a developer is the one of CI, but for two steps of the benchmarks in YAML (`monados-bench-ci`) |
| 15 | every option tried is at its pinned source; `actionlint` is a known open point |
| 16 | R4, R19. No secret in an argument, a log or an image; no key that a pull request reaches; each action pinned |
| 17 | the erase, the repair, the enrollment and the release have their way back; R1, R1a and R33 are what a way back lacked |
| 18 | R24, R30; what each benchmark proves: `monados-bench-reader` |
| 19 | each answer that tunes has its number but `bluetooth.mode` |

## The map, by the characteristics of `README.md`

| Characteristic | What meets it, or the finding |
| --- | --- |
| Fast, Optimized, Extreme | R24, R30 |
| Minimal, Essential, Indispensable, Bloat-free, Lightweight | R22, R23; the two images, of others |
| Up-to-date, New, Cutting-edge | every pin moves by Renovate; R4 is its price |
| Private, Protected, Secure | R4, R19, R20; the system in memory keeps less than the network and ssh slices decided (`monados-security-flows`) |
| Agnostic | R39 |
| Modular, Orthogonal | R15, R37 |
| Declarative | the answers become `host.nix`; nothing else is kept |
| Reproducible, Deterministic, Immutable | R25; a release is a tag and no file |
| Resilient, Reversible | R1, R1a, R16, R33, R41 |
| Transparent | R5, R12, R13, R29 |
| Verifiable, Rigorous | R2, R3, R14, R18, R21, R38, R40 to R43 |
| Rational | R27, R28 |

## Of others, named only

- The ISO has `cache.nixos.org`, since `substituters = [ ]` merges with the default of nixpkgs (`installer/iso/offline.nix:36`), and a guest of Hyper-V installs today only thanks to it: `monados-ships-iso`.
- The mute benchmarks, and what each proves: `monados-bench-reader`. The cost of the measures in CI: `monados-bench-ci`.

## Doors

(e) changes what enters `main` by itself, and is undone by a revert. Every other cure is a two-way door. R30 is the one that closes: the sector of `integritysetup` is for the life of a disk.

## What is right

- The guide: each command of "Update a Server" and of the cloud is typed in a virtual machine; every link resolves.
- The program: each step that fails is tried; secrets go by standard input; the start of a machine is written last.
- The ISO and the memory: no open port on the first, one on the second; no secret in either.
- The scripts: each `|| true` is a wait, a kill, or a status judged on the next line; the command of a developer is that of CI.
- CI: no secret that a pull request reaches, every gate red on a job skipped, `stable` moved only on both gates.
- The docs: no option without a description; `options.md` is in line by a check.

## Checks

- 222 seeded faults: 196 seen before the merge (8 by reading), 23 not; the list is with `monados-qa-tests`.
- Unit tests: the Go packages, the Python tests of `../scripts/ci/`, of the release and of the copy that the readers ran were green. The fast checks: with the commit.

## Independent critique

- Level: full, because `installer/`, `scripts/release/` and `../.github/` are critical parts.
- Critic: `.claude/agents/critic.md`, two, each one half of the checklist; both answered before my draft was written. Nine readers more, by the word of the manager session.
- Count A: 7 findings: 7 accepted, 0 rejected, 0 to decide. Cost: 338k tokens, 5 minutes.
- Count B: 5 findings: 5 accepted, 0 rejected, 0 to decide. Cost: 397k tokens, 19 minutes.
- No rebuttal: nothing was rejected, and the one blocking finding is cured by #591.

| # | Verdict | Where it is |
| --- | --- | --- |
| A1 | accepted, blocking: a set of disks | R0 |
| A2, A3, A4 | accepted | R1b |
| A5 | accepted | principle 1 above |
| A6 | accepted, heavier: 24 facts with no guard | R15 |
| A7 | accepted | mended in `modules/folder/program.md` |
| B1, B2 | accepted | R19, R20 |
| B3 | accepted; the flood is inferred | of others |
| B4, B5 | accepted | (b) |

## Not verified

- A real machine, a stick, a firmware, a provider: every step of the guide was read, or run in a part.
- R2 on GitHub: that `failure()` is false after a job past its time. R1a on the `/dev` of the ISO. The rate of R25 on SATA and NVMe.
- That a full disk leaves `{` in `host.nix`: seen on `facter.json`, by the same call.
- The lines that R22 and R23 take away: counted, not written.
