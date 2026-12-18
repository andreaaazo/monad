<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of changes-6, 2026-12-18

- Skill: /implementa
- Commit: `e0fc8a1c`, with the changes not yet committed of the reviews before.

## Agreed

- The report: `claude_docs/reports/reviews/2026-12-18-changes-6.md`, findings 1 to 5,
  with the fixes it chose. One review, so one run.
- Level: light, by "The level of a run" of `claude_docs/critique.md`: this run changes
  only docs, and no rule. No code, test, task, check or step of CI changes.
  - The installer code under them was reviewed at the full level in that report, and
    found right.

## Points

Every point is a two-way door: docs only, undone by a revert, and no deployment reads
them.

1. Done, finding 1.
   - `claude_docs/code/modules/persistence.md` gets a bullet under the update of
     impermanence. With #334 nothing creates `/persist/var/log` and
     `/persist/var/lib/nixos` before the first boot of a new installation. When userborn
     is on, #334 turns off the activation that creates them in the chroot of
     `nixos-install` (`nixos.nix:510` at `4234f8d0`).
   - The note of `../README.md` gets step 5: decide what creates the two folders before
     the first boot, and test it. "Delete this note" becomes step 6. The note names no
     file of `claude_docs/`, by ADR 0002.
2. Done, finding 2.
   - `installer.md` says that `bound` shows a `/var/log` that is not bound while the
     system runs, and that a failed bind of the initrd passes it, with the sources of
     the activation in the initrd and of the second bind.
   - Under #334, `persist-storage-dirs` has no order before the bind of stage 2, so
     `failed` or `bound` may show the gap, or not.
   - ADR 0011: the proof of the third risk is now "a hope", with the reason. "Revisit
     when" asks to decide what creates the folders, and names the step of the note.
3. Done, finding 3: ADR 0011, "Why it wins": G is the only option that is "yes" on every
   driver. H ties on 2 and loses on 1; E, rejected on 1, ties on 2 and 5.
4. Done, finding 4: `critique.md` names the page by its address, its two sections, the
   date and Claude Code 2.1.352.
5. Done, finding 5: `renovate.md` says that #79 green after the rebase shows the rest. Its
   run stopped at `monados:go:check`, and it brings Go 1.27.5.

ADR 0011, "Critique": the line of `changes-6` now says that this report fixes it.

No test: no code changed. What the docs say of the boot is read on the sources, not run.

## Mutation trial

Not run: it belongs to the full level, and no code changed.

## Surface

None: no system reads these files.

## Rollout

Docs: they reach their readers with the merge, and change nothing on a machine. The step
of the note acts when the update of impermanence is done.

## Checks

- The fast checks, `task --dir .. check`: exit 0, "0 issues." for both Go modules, and "all
  checks passed!" for the flake, the Markdown of `../README.md` among them.
- The unit tests, `task --dir .. test:unit`: exit 0, nix-unit "96/96 successful".
- Only CI can show: `test:iso` after the merge, with its checks `log` and `bound`, and
  the Checks of #79 after its rebase, as `2026-12-18-implementation-changes-5.md` says.

## Verified

- On 2026-12-18, on the pinned sources:
  - #334 turns off the activation scripts (`nixos.nix:510` at `4234f8d0`, by `gh api`);
  - `core/` turns userborn on (`persistence.md:39`);
  - the activation runs in the initrd after its binds, and stage 2 binds again
    (`nixos.nix:269-308` at `fa627f4c8b8e`; `initrd.nix:774-806`, `top-level.nix:23` and
    `stage-2-init.sh:137` of nixpkgs).
- The page of subagents of Claude Code: its lines 228, 314, 427 and 431, read on
  2026-12-18 from the copy critic A of `2026-12-18-changes-5.md` had saved. A cleanup
  of the scratch has since removed that copy, so the line cites the page itself.
- Not verified: the order, with #334, between `persist-storage-dirs` and the bind of
  stage 2 on a real boot.

## Way back

Revert the commit: the docs, the step of the note and ADR 0011 go back to their text
before. Nothing on a machine changes.

## Independent critique

- Level: light, because this run changes only docs that change no rule
  (`claude_docs/critique.md`, "The level of a run").

No subagent ran.

## Sources

- `claude_docs/reports/reviews/2026-12-18-changes-6.md` and its sources, read on
  2026-12-18.
- impermanence `fa627f4c8b8e` and the head `4234f8d0` of #334; nixpkgs `5q9z4gxi…`;
  as listed in that report.
- `../README.md:36-68`; `claude_docs/code/modules/persistence.md`;
  `claude_docs/skills.md`, "The next step".
- Tools: Task (the root `Taskfile.yml`), nix-unit 2.35.1, Nix 2.34.3, `gh`.
