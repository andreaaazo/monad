<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of the work on the two servers and on what ships, 2027-01-01

- Skill: /revisiona
- Commit: `1edff82c5`, 2027-01-02, against `f32a7521`: 300 commits. Level: full.

## Verdict

**Ready with fixes**: R4 alone is important, and stops no release. No open fault is known that shuts the owner out or opens a door. One loses
data, older and in `history.md`: a folder's history deleted whole, with no other PC, begins again over the server's.

Nothing taken away is still missing.

## Findings

| # | Open | Fix | Gravity, sure | By |
| --- | --- | --- | --- | --- |
| R4 | A server at home passes its 256 MiB (computed): by 10 with an NVMe and a hard disk as partner, 98 with six disks more, 420 with eight hard disks | 56 MiB of journal on the partner; else another number | important, inferred | me |
| R6 | 30 MiB may enter the cloud, 39 the home, 131 a workstation, unseen, in packages under 10 (`tests/sizes.py`, `MARGIN`) | name what grew | minor, reproduced | me |
| R12 | `nix-leftovers` may take ten minutes in a switch, as long as the guard gives it (`modules/nix/leftovers.nix:92`) | a shorter limit | minor, reproduced | critic |
| R18 | `kheaders.ko`, 4.5 MiB in a server's kernel, kept with no reason | with the next change of the drivers | minor, verified | critic |
| R22 | A disk of monadOS that lost only its table stops the format once (`clear.md`) | the same command again | minor, inferred | me |
| R25 | A disk that missed the last update is named once: when the other fails, `status` names nothing, and a restart goes back (`next.go`, `passed`) | name it until it is even | minor, reproduced | another session |

Closed, each with its test: R1, R15 (#804), R2 (CI 53325857482), R3 (53218189657), R7 (#819), R8 (#809), R9 (#885), R10 (#842), R11 (#866),
R13 (#874), R14 (#805), R16 (#844), R17 (#886), R19 (#822), R20 (#829), R21 (#878, #888), R23 (#959), R24 (#961). R5 closes with
the last table.

Blocking were R1, R2, R7, R14, R15 and R21. Two could lose data: a `replace` typed again that erased the newest copy, and an erase that took a
group of another disk.

## The method

- None of the first 189 pull requests entered with a green `Gate`: so R1, R14, R15 and R17.
- Three limits of `disks-server` are lower than at the start, by a true clock (53143651975); seventeen are tighter, and no weight rose.
- #772 entered before its machines, by error, and was taken out (#873). Back as #876, it slowed two fast hard disks, unmeasured,
  to 0.60 (53219529146), until #921.
- #921 passes once its author's stop: a lone NVMe reads a large file at 0.794 of plain NixOS, not 0.80.

## The whole

| | `f32a7521` | `1edff82c5` |
| --- | --- | --- |
| Cloud: MiB; commands; units | 759.4; 713; 167 | 604.5; 694; 155 |
| Home | 983.1; 717; 190 | 779.3; 698; 179 |
| Workstation | 3381.2; 845; 209 | 2613.1; 838; 204 |
| The image, unpacked | 6020.0 | 4849.9 |
| The cloud installation, by its doc | 349 | 342 |

- Left: machined, oomd, the TPM and kexec of the servers, the set-uid `newuidmap` and `newgidmap`, 19 commands of a server, 7 of a
  workstation. Entered: `monad-disks-asked@`, `bind-kept-folders`, the account `monad-folder`. Ports and timers are the same.
- Eleven invented machines, none a reference, each built from the image alone, with no network.
- Each of 21 promises of the servers, taken away, turns a unit test red; one stops the evaluation.
- Short of memory on a hard disk, nobody enters for 18 to 22 s, 24 to 35 at worst (53217713692): more than the 20 of ADR 0252.

## Doors

The format of the disks, undone one at a time, and of the folder's history: each with its plan in its ADR.

## Since the last review

None of the whole.

## Checks

CI 53325857482: green; of 62 machines 50 ran, 12 were as in a green run. monadOS 53325857552: green at its second try, as
`network` was red by its own test; `disks-server` not judged on a Xeon 8573C: synced writes at 0.34 of plain, 0.31 and 0.45 in December.

## Independent critique

- Level: full, as it reads critical parts and one-way doors.
- Critic: `.claude/agents/critic.md`, nine, each on a part.
- Count: 35 findings: 35 accepted, 0 rejected, 0 to decide. Cost: 3,054,000 tokens, 122 minutes, summed.
- Who enters, 3; disks, guard and installer together, 2; disks, 2; the files of the folder, 5; guard and start, 3; the claims of the reports, 9;
  who is in the folder, 4; the removals, 4; the installer, 3.
- The strongest: R7, its code reproduced and its events inferred, and R21, reproduced in a machine.
- My own errors: a yes to a slice for who enters that a switch back would have stopped with `sshd` in it, found by its author before it entered;
  and a journal lost at shutdown, which a trial showed false.

## Not verified

- A real disk, firmware or provider; a Windows that shares the start partition; an update from an earlier release.
- The 65 commits between the last release and `f32a7521`, but where a critical part holds them.
