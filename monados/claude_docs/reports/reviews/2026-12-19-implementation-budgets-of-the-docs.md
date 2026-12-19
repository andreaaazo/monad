<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of budgets of the docs, 2026-12-19

- Skill: /implementa
- Commit read: `74344ed`, with the changes of increment 1, "Colours", and of its fixes. Not
  part of it: `hosts/vader/host.nix`, `claude_docs/topics/ci/renovate.md`, `../armorer/`,
  `../.claude/`.

## Agreed

- The "To decide" of `claude_docs/reports/reviews/2026-12-19-implementation-changes-6.md`:
  the user chose to cut the docs and the ADRs of this change to the budgets of #136; the
  reports and designs stay as written. Level: full, the level of the change; `/revisiona`
  next.
- During the run the tree moved from `0571be4` to `74344ed` (#136, #137), with the change
  stashed as "tlp" and applied again; `tests.md` was left in conflict. Its rewrite below
  holds the text of `main`; marking it resolved and dropping the stash are the user's.

## Points

All two-way doors: docs and ADRs, read by no machine.

| File | Words before | After | Budget |
| --- | --- | --- | --- |
| `claude_docs/code/modules/power.md` | 2515 | 797 | 800 |
| `claude_docs/code/modules/graphics.md` | 1565 | 705 | 800 |
| `claude_docs/code/tests.md`, from the text of `main` | 1298 | 797 | 800 |
| ADR 0013, and its title in the register | 1668 | 566 | 600 |
| ADR 0014, and its title in the register | 2080 | 599 | 600 |
| ADR 0016 | 1034 | 575 | 600 |
| ADR 0017 | 750 | 490 | 600 |

- Cut: source lines, runs, numbers and the story, which stay in the reports of their
  changes; every fact the code relies on, each decision of the user and each open point kept.
- The open points of `power.md` keep the later increments and the kind of machine of their
  fixtures.

### Options moved here from the docs

The others are in ADRs 0004, 0005, 0007, 0013 to 0016, and in the Non-goals of
`claude_docs/reports/designs/2026-12-19-the-two-tlp-profiles-at-their-extremes-2.md`.

| From | Option | Why not |
| --- | --- | --- |
| `power.md` | power-profiles-daemon | `balanced` cannot be removed, and its values are in the program (the user decided) |
| `power.md` | TuneD | a daemon in Python, always running; its switch asks for `balanced` too (the user decided) |
| `power.md` | one preference of the CPU for both profiles | the same value on mains and on battery (the user decided) |
| `power.md` | `low-power`, or its name in `host.nix` | some laptops lack it, and a wrong name gives no error (the user decided) |
| `power.md` | `auto` for an AMD card in `power-saver` | it saves nothing; it wins if `low` stutters |
| `power.md` | frequency caps of Intel cards | MHz valid in one card's range, no default, an error only at runtime (principles 3, 11) |
| `power.md` | the cards' keys in the graphics slice, or only with the card | two slices would write TLP; TLP already skips a missing file |
| `graphics.md` | the free driver on a recent NVIDIA card | no CUDA (the user decided) |
| `graphics.md` | a driver in the initrd for each card | it can double the initrd, and the passphrase needs none (the user decided) |
| `tests.md` | `lib.runTests` | it cannot check the message of an error |
| `tests.md` | the whole layout against a saved copy | it fails at every intended change |
| `tests.md` | a coverage percentage | no tool measures it for Nix |

Settings that would win on other hardware, from `graphics.md`: `intel-vaapi-driver`, for an
Intel card older than 2015; `hardware.nvidia.branch = "legacy_580"` with `open = false`, for
CUDA or games before Turing; `prime.offload.enableOffloadCmd`, when a program stays on the
slower card (the user decided without it); a newer kernel, for a card newer than it.

### The pull request against `main`

As `2026-12-19-implementation-changes-5.md` describes it, with the points of
`2026-12-19-implementation-changes-6.md`, and with these docs and ADRs cut as above.

## Mutation trial

None: no code changed.

## Surface

None.

## Rollout

As `2026-12-19-implementation-changes-5.md`.

## Checks

- On a copy of `74344ed` with the change: the unit tests exit 0, nix-unit 101/101; the fast
  checks stop at the lint of YAML, since this machine lacks the `uv` that #135 pinned, as on
  `main` alone; with that lint left out of the copy, they exit 0.
- `git diff --name-only HEAD -- '*.yml' '*.yaml'`: the change has no YAML file.

## Verified

- The words of each file, counted without the license header.
- Not verified: the lint of YAML on this machine.

## Way back

Revert the commit; the docs and ADRs come back with it.

## Independent critique

- Level: full, because the change is at the full level. The critics of `/revisiona` read it
  next.

No subagent ran: no critic at the full level, and no mutation trial, since no code changed.

## Sources

All read on 2026-12-19: `CLAUDE.md` and `claude_docs/README.md` at `74344ed`; the docs and
ADRs as they were; `task` of the root; nix-unit 2.35.1.
