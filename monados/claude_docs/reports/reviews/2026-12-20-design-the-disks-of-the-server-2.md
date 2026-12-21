<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of design-the-disks-of-the-server, 2026-12-20

- Skill: /revisiona
- Commit read: `a2a46b1`, with the design
  `claude_docs/reports/designs/2026-12-20-the-disks-of-the-server.md` and ADRs 0035 to
  0040, not yet committed, in the worktree `server-disks-spec`.

## Verdict

Not ready: findings 1 and 2 are blocking. The monthly `repair` can overwrite the good leg
of the system, and the LVM set must turn integrity off to replace a leg. Level: full, a
one-way door of `modules/disks/`.

## Findings

"Critic" is the one of the first half of the checklist, "critic A" of the second.

1. Blocking, verified; critic and critic A. design:105-108, 136-138: md `repair` copies
   the first leg read without error over the others (`drivers/md/raid1.c:2286-2293,2332`,
   v6.18); both DUP copies bad on that leg overwrite the good one. `autoScrub` is not
   ordered after it.
   - Fix: no `repair` on the system; `/progetta` weighs a leg-level integrity for the
     system: dm-integrity under md with its initrd generator, LVM raid1 with integrity
     and a reduced activation, or btrfs RAID1 with a reduced boot.
2. Blocking, verified; critic, critic A and me. ADR 0040, design:146-150: LVM needs
   integrity off to repair or replace a leg (`lvmraid.7_main:789-794`, lvm2 2.03.41); added
   back, it takes the data present as good (`:945-951`); its journal doubles writes
   (`:916-925`), and X has no bound for it. The owner chose it without being told.
   - Fix: `/progetta` asks again, with these costs and md with DUP or btrfs RAID1 across
     kinds beside it.
3. Important, verified; me. The system md on every disk waits for every member at each
   write without write-behind (`md.4:932-944`): `/nix` writes at the slowest disk's speed.
   The owner's yes rested on "any disk dead", which the fast kind alone also meets.
   - Fix: `/progetta` asks again, with that cost.
4. Important, verified; me and critic A. Increment B, before C and D, measures stacks
   copied by hand (`benchmark/machines.nix:80-101`); the VM tests' CI cost is unpriced.
   - Fix: B after D, from `layout.server`.
5. Important, verified; me, critic and critic A. R5 and A1 for the LVM set: no replace
   path; a second fast disk breaks `partner` and may need a reformat; A1 runs last, not
   first (spec:118-119); the partner's size is unknown at evaluation (`layout.nix:195`).
   - Fix: a join rule per set, A1 in C, the size named.
6. Important, verified; critic. Choice 2 refuses C's own fixture (2 NVMe, 1 HDD: a large
   set of one), and C's test needs D's write-mostly; 1 NVMe with 1 HDD has no shape.
7. Important, verified; critic. md RAID5/6 for the large set starts with a disk less after
   30 s (`udev-md-raid-assembly.rules:42`), against ADR 0035; disko has no dm-integrity.
8. Important, verified; critic A. `join` erases any disk once its path and `erase` are
   typed: a live member or the stick. Fix: refuse a disk open, in a set, or the stick.
9. Important, verified; critic and critic A. `status` passes on a missing or stale file and
   on a faulty member still present; the last check lives in `/run`, and `/var/lib/btrfs`
   is not kept (`modules/persistence/state.nix:36-37`).
10. Important, verified; critic A. The new root services name no hardening.
11. Important, verified; critic A. The language of `monad-disks` is unsaid, so its
    refusals and its exit codes have no unit test.
12. Minor, inferred; me and critic A. LVM events reach the state only by the timer:
    `dmeventd` is off (`lvm.nix:40`).

## Doors

- The layout of a formatted server, one-way: ADR 0040 rests on findings 1 to 3;
  `/progetta` changes it, and the owner says yes again.

## Since the last review

`claude_docs/reports/reviews/2026-12-20-design-the-disks-of-the-server.md`: findings 3,
4, 7, 8, 10 and 11 fixed; 1 fixed for R2, not for A1 (finding 5 here); 2 answered by a
sequence that finding 1 here refutes; 5 weakened (finding 8 here); 6 in part (finding 4
here); 9 in part.

## Checks

Not applicable: a design, no code changed.

## Independent critique

- Level: full, because the design is a one-way door of `modules/disks/`.
- Critic: `.claude/agents/critic.md`, twice, one half of the checklist each; my findings
  were written before either returned.
- Count: 7 findings: 7 accepted, 0 rejected, 0 to decide. Cost: 118482 tokens, 5 minutes.
- Count A: 9 findings: 9 accepted, 0 rejected, 0 to decide. Cost: 103669 tokens, 5
  minutes.
- Proposal, for findings 2 and 3, `bar:` in `.claude/skills/progetta/SKILL.md`: "Each
  option asked of the user names, read at its source, its cost on each weighted
  characteristic and what it rules out later." Answer: "Aggiungila (Recommended)", added.
- The briefs and replies are not copied word for word: the run stopped at the usage
  limit of the session.

## Sources

- Linux `v6.18`: `drivers/md/raid1.c:2280-2334`; mdadm `4.6`: `md.4:244-256,930-950`;
  lvm2 `v2_03_41`: `man/lvmraid.7_main:785-796,914-926,943-952`; all with `gh api`,
  2026-12-20. The rest as cited by the critics, not reread.
