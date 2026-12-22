<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of modules-disks, 2026-12-22

- Skill: /revisiona
- Commit read: `7482c92`, on `6f584d7`, in the worktree `server-disks-a`: the fixes of
  `claude_docs/reports/reviews/2026-12-21-modules-disks.md`, and of the defects 13 and 14.

## Verdict

Ready with fixes: no blocking finding. Five important ones stand, each with its fix and
its check, made with no new review. Level: full; the second and last review of this work.

## Findings

"Critic" read the first half of the checklist, "critic A" the second. `server.nix`,
`tests.nix` and `vm-test/` are in `modules/disks/`.

1. Important, verified; me, critic and critic A. `server.nix:293-315`: disko still formats
   and opens the btrfs data LUKS, and formats and mounts the ESPs, by partition label
   (`gpt.nix:80-93`). With an old disk attached, the install stops, or formats that disk
   when it holds no LUKS; `/boot/esp-<n>` may be its ESP.
   - Fix: `device = partition <part> disk` on each partition.
   - Check: a unit test of the three devices and of the ESPs' `fileSystems`, as literals.
2. Important, verified, its outcome inferred; critic, critic A, and me as minor.
   `server.nix:89`: `integritysetup` writes its superblock before the wipe, and an
   interrupted wipe succeeds (`integritysetup.c:209-223`), so `dump` takes half a format
   for a whole one: later reads and rebuilds fail there. Any other error of `dump` leads
   to a format.
   - Fix: a member is whole once its opened device holds an md superblock, written after
     the wipe; else format. `blkid -p` tells "nothing" (2) from an error, which stops.
   - Check: the hook as a literal; its three branches run on images.
3. Important, reproduced; critic A, critic as minor. `server.nix:105-108`: an install cut
   while it writes `/tmp/recovery` leaves it empty; the next run enrolls an empty
   passphrase, and Enter opens the disk. Each run also adds a keyslot.
   - Fix: write a temporary file, check its shape, then rename it; enroll only when the
     passphrase does not open the LUKS yet.
   - Check: the hook run twice on an image, and with an empty file.
4. Important, reproduced; critic A. Fourteen faults pass the unit tests: the 0600 of the
   secrets, `set +x`, the stick's copy left behind, a passphrase of 4 characters, and most
   of `unlock-fast-<n>`.
   - Fix and check: the hooks and the unit compared whole, as literals.
5. Important, inferred; me. `vm-test/server.py`, `degrade`: `cryptsetup close fast-1`, then
   a mount by hand on `persist-fast.mount`. When systemd sees the device gone after that
   mount, it stops it (`unit-dependency-atom.c:75`, `unit.c:2812`): `disks-server` may fail
   at random.
   - Fix: wait until `dev-mapper-fast\x2d1.device` is inactive before the mount.
   - Check: only CI.
6. Important, inferred; critic, with critic A on PARTUUID. ADR 0049 hid a cost: after a
   replace, an earlier generation looks for the removed disk, so the server starts on one
   leg with its fast data unmounted. It also rejected PARTUUID on a wrong fact.
   - To decide: "Come procediamo?" Answer: "Resta by-id (Recommended)".
   - Fixed in this run: ADR 0049, its options and its risks.
7. Minor, verified; critic. `server.nix`, `unlock`: it lacks crypttab's link from the mapped
   device, so starting `persist-fast.mount` by hand does not unlock; `disks.md` calls it
   the same unit. Fix: `wantedBy` that device, since `Wants` passes no stop on.
8. Minor, verified; me. `layout.json` gives the program of increment C the labels, not the
   paths. Fix: the paths.
9. Minor, verified; critic A. `machine.sleep(TIMER)` passes an integer, deprecated in the
   pinned driver. Fix: `duration=`.
10. User's decision; me. The VM tests run first in CI. By reading, neither critic nor I
    found a step that must fail. The time of `disks-server` on the runner is not measured:
    its limit is 15 minutes.

## Doors

The layout of a formatted server is one-way; none is formatted (ADR 0039).

## Since the last review

Findings 1 to 4 and 6 to 10 of the first review are answered, and 13; 5 is half done
(finding 1); 14 opened finding 2.

## Checks

- `task --dir .. check`: passed. `task --dir .. test:unit`: 138 passed, 0 failed.
- Only CI: `disks-server` and `disks-joined`, in `VM (slices)`.

## Independent critique

- Level: full, the level of the first review.
- Critic: `.claude/agents/critic.md`, twice, one half of the checklist each; findings 1, 5,
  8 and 10, and 2 as minor, were written before either returned.
- Count: 6 findings: 6 accepted, 0 rejected, 1 to decide, answered; 0 withdrawn after the
  rebuttal. Cost: 149905 tokens, 4 minutes.
- Count A: 6 findings: 6 accepted, 0 rejected, 0 to decide; 0 withdrawn after the
  rebuttal. Cost: 163315 tokens, 14 minutes.

### Brief

You are an independent critic of the fixes of a code review, in the monados project (a NixOS flake). This is the second review of the same work: read only the findings of the first and the diff that answers them. Find what is wrong. Each finding with evidence anyone can rerun.

#### The work

- The findings of the first review: the section "Findings" of `/home/andreaaazo/Dev/monad/.claude/worktrees/server-disks-a/monados/claude_docs/reports/reviews/2026-12-21-modules-disks.md`, numbers 1 to 10.
- Two more defects the user asked to fix in the same run: (13) with the fast data on btrfs RAID1, systemd stops the mount of `/persist/fast` when the disk whose LUKS it names dies; (14) the hook that formats dm-integrity ran on every `disko --mode format`, on a formatted member too.
- The diff that answers them, whole: `/home/andreaaazo/.claude/jobs/5bcfe155/tmp/second-review.diff` (commit `7482c92` on `6f584d7`). The git worktree `/home/andreaaazo/Dev/monad/.claude/worktrees/server-disks-a` holds the files in their new state: read `monados/modules/disks/server.nix`, `shared.nix`, `keys.nix`, the server's tests at the end of `tests.nix`, and `monados/modules/disks/vm-test/server.nix`, `joined.nix`, `server-nodes.nix`, `server.py`.
- The docs the diff changes: `monados/claude_docs/code/modules/disks.md`, "The server", and ADR `monados/claude_docs/decisions/0045-*`. Read them before the code: write what they say the change does, then find where the code does otherwise.

#### The bar

- `monados/CLAUDE.md` first, then `monados/claude_docs/principles.md`, whole.
- From `monados/.claude/skills/revisiona/checklist.md`: the "Scale of gravity", and your sections only: "Reversibility and blast radius", "Configuration and composition", "State and data", "Start and storage", "Deployment and update".
- The ADRs in force of the area: `monados/claude_docs/decisions/0035-*`, `0037-*`, `0039-*`, `0041-*`.
- Sources at the versions the project pins, as `monados/claude_docs/sources.md` says: nixpkgs `23bf3288`, disko `a4a30114`, systemd `v262.2`, mdadm `4.6`, cryptsetup `2.8.8`, Linux `6.18.68`. They are in the nix store, or come from `nix build --inputs-from path:<copy>/monados 'nixpkgs#<pkg>.src'`.
- You may run, in a copy outside the worktree (under `/home/andreaaazo/.claude/jobs/5bcfe155/tmp/`, in a folder of your own made with `mktemp -d`; never `cd` into it, use absolute paths), `nix --extra-experimental-features 'nix-command flakes' eval`, the unit tests with the pinned nix-unit, and the pinned binaries on image files.

#### The question

Find what is wrong. Each finding with evidence anyone can rerun. Is each finding of the first review, and 13 and 14, really answered, and does any fix break something else: a server's install, its boot, its data with a disk dead, its shutdown, an update of the system? Read the docs' fidelity too.

By words: no `WebFetch`, no long test (nothing that starts a virtual machine or a benchmark: never run a `nixos-test-driver`), nothing written in any working tree. Reply in at most 400 words.

### Reply

- Given: findings 1-10, 13 and 14, the diff, the new files, the bar. Not given: a VM run. The diff holds the author's implementation report: I ignored its verdicts and used one disclosure (row 4).
- Tools: Read, Bash, WebSearch, SubagentHandback. The reply runs a little past 400 words, to keep every important finding.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | Finding 5 is half fixed. disko still formats and mounts each ESP, and formats and opens each btrfs-stack data LUKS, by `/dev/disk/by-partlabel/...`. With an old disk back, `/boot/esp-1` may mount its stale ESP. At install, `luksFormat` may overwrite an attached old `md` disk's `data-<n>`, while enrollment uses by-id. Fix: set each partition's `device`. | important | Eval of `disko.devices._create` and `fileSystems."/boot/esp-1".device`; `server.nix:293-315` sets only `label`; disko `gpt.nix:84-90` | label use reproduced; wrong-disk outcome inferred | The eval showing `-part<k>` everywhere |
| 2 | Fix 14 takes an interrupted format as finished. The superblock is written before the wipe, so after a crash or kill `dump` should succeed, the rerun skips the wipe, and `--assume-clean` builds the array on sectors with invalid checksums. Reads, and a later rebuild, then fail there. Before, the rerun wiped again. | important | `server.nix:89,98`; cryptsetup 2.8.8 `src/integritysetup.c:209-223`, whose own text says "not wiped device will contain invalid checksum" | order verified, outcome inferred | A format killed mid-wipe that `dump` rejects |
| 3 | By-id paths break rollback after a replacement. Older generations' initrds name the removed disk, so the system starts on one leg and the fast data stay unmounted; labels survived this. ADR 0045 never names this cost. | important | `integritytab` is built from `disk.device`; `grep -i rollback` on ADR 0045 finds nothing | inferred | A VM boot of the previous generation after the replace, with `[UU]` |
| 4 | Enrollment has no guard, against the checklist line this diff adds. Each same-boot `format` rerun adds a keyslot; after a reboot, the new `/tmp/fast.key` cannot open the data LUKS, so the rerun stops. The report discloses the stop, `disks.md` does not. | minor | `server.nix:105,129`; I ran the enroll command twice on an image: password slots 0, 1, 2; a new key gives "No key available" | reproduced | A rerun leaving the slots unchanged |
| 5 | `disks.md:169` calls `unlock-fast-<n>` "crypttab's own unit with `Requires` for `BindsTo`", but it also lacks the generator's `dev-mapper-<name>.device.requires` link. Starting `persist-fast.mount` after a repair therefore does not pull in the unlock. | minor | systemd `cryptsetup-generator.c:560-561`; eval: no `dev-mapper` unit in `systemd.units` | link verified, effect inferred | `systemctl start persist-fast.mount` unlocking it |
| 6 | ADR 0045 rejects PARTUUID as "known after the format only". disko accepts a declared `uuid` and writes it at format. | minor | `gpt.nix:126-136,290`; ADR 0045, lines 36 and 51 | verified | disko ignoring `uuid` |

- Runner-up: a declared PARTUUID per partition. disko would then use `by-partuuid` for every format, open and mount, ESPs included, closing row 1 natively. It costs values in `host.nix`, and does not fix row 3.
- Right as it is, by reading unless noted:
  - 1: enrollment uses a 4096-byte copy, matching the format's `--keyfile-size 4096`.
  - 2: the test reads the field after `integrity`.
  - 3: one shared passphrase; `password-cache=yes` on both stacks.
  - 4, 6, 7, 10: the test code now exercises each; only CI can prove them.
  - 8: the unit tests assert the flags, sector size, mount options, key path and modules as literals.
  - 9: the wrong reason is gone from `disks.md`.
  - 13: only `BoundBy` and `PropagatesStopTo` stop units when a device vanishes (`unit-dependency-atom.c:57,75`), so `Requires` keeps the LUKS open, and with it the mount.
  - Update: `X-RestartIfChanged=false` is in the unit, so a switch does not close the data.

### Brief A

The same as "Brief", with these differences: no `shared.nix` nor `keys.nix`, and the new lines of `monados/.claude/skills/revisiona/checklist.md` among the docs; no ADRs in the bar; the sections "Services", "Security", "Dependencies and cost", "Tests"; the test driver of nixpkgs and btrfs-progs `v7.3` among the sources; faults of its own in the copy, and the Python of the VM tests read against the driver and the programs it calls, never run; and this question: "Find what is wrong. Each finding with evidence anyone can rerun. Which test fails when each fix is reverted? Step by step, will `disks-server` and `disks-joined`, which never ran whole, pass in CI as written, and does each step assert what its requirement says? Is the new service `unlock-fast-<n>` right in its privileges, its order and what stops it? Does the recovery passphrase leak anywhere?"

### Reply A

- Given: the first review's findings 1-10, defects 13 and 14, the diff, its docs and the bar. Not given: any CI run of the two VM tests. The diff contains the author's implementation report; I ignored its verdicts and used it only as claims to test.
- Tools: Read, Bash, WebSearch (unused), SubagentHandback.
- This reply runs past 400 words, because no important finding may be dropped.

`server.nix`, `tests.nix` and `server.py` below are under `monados/modules/disks/`. My copy is `/home/andreaaazo/.claude/jobs/5bcfe155/tmp/critic2.6GWf`.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | Finding 5 is half fixed: the ESP mounts and the format and open of btrfs `fast-<n>` still use the label, so with an old disk attached `luksFormat` or `/boot/esp-<n>` can hit the wrong disk. | important | Evaluating the `monados` node of `disks-server` gives `/dev/disk/by-partlabel/data-1` for LUKS and `by-partlabel/esp-1` for `/boot/esp-1`. The built disko script runs `luksFormat` on the label, then enrolls on `-part3`. Default: `gpt.nix:81-90`, disko `a4a30114`. | verified; wrong disk inferred | These devices evaluating to `<device>-part<k>` |
| 2 | `enroll` has no guard, against the checklist line this diff adds: a second `format` in one ISO session adds a keyslot per LUKS. If an interrupted run left `/tmp/recovery` empty, it enrolls an **empty passphrase** and exits 0. | important | `server.nix:105-108`, run on an image with the pinned binaries: three runs gave slots 1, 2 and 3; an empty file gave "New password enrolled as key slot 4", rc 0. The empty passphrase then unlocked (rc 0), a wrong one did not (rc 1). | reproduced; the interruption inferred | A second run that adds no slot, and an empty file that stops it |
| 3 | The secrecy of the recovery and the wiring of `unlock-fast-<n>` have no unit test, though the report's "Surface" credits the 0600 to the "formats test". | important | 14 faults, each 138/138 green. Secrets: either `umask 077` removed, `set +x` removed, `/tmp/stick.key` not deleted, passphrase not printed, prompt removed, 4 characters instead of 64. Unit: no `After` device, `RequiresMountsFor`, `blockdev@` target, `Conflicts`, `ExecStop`, `RemainAfterExit` or shared keyring. | reproduced | A unit test that turns red on them |
| 4 | ADR 0045 rejects PARTUUID on a wrong fact, "known after the format only". | important | disko's partition option `uuid` sets `--partition-guid` and makes the device `by-partuuid` (`gpt.nix:84-85,126-138,289`). | verified | That option not reaching `sgdisk` |
| 5 | The format guard treats any failure of `integritysetup dump` as "not formatted" and hides its error, so a read error leads to a wipe (principle 11). | minor | `server.nix:89`; `action_dump` returns every error, and a missing device gave rc 4. | verified; the wipe inferred | `dump` telling "no superblock" from an I/O error by exit code |
| 6 | The new `machine.sleep(TIMER)` passes an integer, which the pinned driver deprecates (principle 15). | minor | `server.py:347`; `sleep` in `test_driver/machine/__init__.py` warns "The 'secs' argument is deprecated". | verified | No warning in the CI log |

One more minor finding is left out.

**Which test fails when a fix is reverted**
- 13: `testKeepsTheDataMountedWhenADiskDies`, reproduced with `bindsTo`.
- 1, 3, 5, 8, 14: by reading, the literals in `testFormatsWhatAServerNeeds`, `testOpensEveryIntegrityInTheInitrd` and `testMountsTheDataOfAServerWithoutWaiting`. I did not rerun those reverts.
- 2, 4, 6, 7, 10: only the VM tests. 9 is a doc change.

**Will the VM tests pass?** By reading, I found no step that must fail. This is inferred: neither has run whole.

- Runner-up: a declared PARTUUID per partition, as `server.stick` already is. One disko option would cover the ESP, LUKS and integrity, closing finding 1. Its cost is identifiers in `host.nix` for each new disk.
- Right as it is:
  - `Requires` for `BindsTo`: in systemd `v262.2`, `RequiredBy` has no retroactive stop and `BoundBy` has (`unit-dependency-atom.c`).
  - Privileges: root, with the same command, keyring mode and OOM score as crypttab's generated unit.
  - Leak: as written, the xtrace shows only `set +x`, and the passphrase is not on a command line.
  - `mismatches` reads the field after `integrity`.
  - `degrade`: 640 MiB exceeds the roughly 500 MiB I calculate as free in the RAID1 chunks, so a `single` chunk is expected.
  - `replace`: btrfs-progs `v7.3` prints `devid … MISSING` on a mounted set, which the grep matches.
  - Image copies: `aside` and `copy` use the names the driver expects, and the earlier local run booted from copied images.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: finding 1 | the evaluation: `by-partlabel/data-1`, `by-partlabel/esp-1` | `held:` `.claude/skills/implementa/SKILL.md`, "complete: no step left for later" |
| 2 | Accepted: finding 2 | `integritysetup.c:209-223`, reread | `held:` `.claude/skills/progetta/SKILL.md`, "what starts when the step stops halfway" |
| 3 | Accepted: finding 6, to decide, answered | integritytab names `device` | `held:` the "Risks" of `claude_docs/templates/adr.md` |
| 4 | Accepted: finding 3 | rerun: slots 2 and 3 added | — |
| 5 | Accepted: finding 7 | `cryptsetup-generator.c:560-561` | — |
| 6 | Accepted: finding 6 | `gpt.nix:80-90` | — |
| A1 | Accepted: finding 1 | as row 1 | as row 1 |
| A2 | Accepted: finding 3 | rerun: with an empty file, Enter unlocks, exit 0 | `held:` as row 2 |
| A3 | Accepted: finding 4 | rerun: seven of the faults at once, every test green | `held:` `claude_docs/principles.md`, principle 4 |
| A4 | Accepted: finding 6 | as row 6 | `held:` `claude_docs/principles.md`, principle 15 |
| A5 | Accepted: finding 2 | `server.nix:89` | — |
| A6 | Accepted: finding 9 | the pinned driver, `sleep` | — |

- The PARTUUID of both runner-ups was asked in finding 6: by-id stays.

### Rebuttal

None: no finding was rejected.

## Sources

- disko `a4a30114`: `lib/types/gpt.nix:80-101`, `luks.nix:208`, `filesystem.nix:54-61`.
- cryptsetup `2.8.8`: `src/integritysetup.c:209-223`. systemd `v262.2`:
  `src/core/unit-dependency-atom.c:17-101`, `src/core/unit.c:2809-2814`,
  `cryptsetup-generator.c:560-561`. nixpkgs `23bf3288`: `test_driver/machine/__init__.py:682-702`.
- Binaries run on images: cryptsetup `2.8.8`, systemd-cryptenroll `262.2`, mdadm `4.6`.
  Tools: nix of the machine, `task --dir .. check`, `task --dir .. test:unit`; 2026-12-22.
- Not verified: the VM tests, never run whole; the outcomes marked inferred.
