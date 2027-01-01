<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The older keys of a server

The last step of `sudo monad-disks stick`, `program/internal/sets/close.go`: it closes each key that opens the system but
the one of the stick and the recovery passphrase. **One-way**, so the owner types it each time (ADR 0169).

## How it works

- It runs once the stick opened the system: right after a new one is made, and on each run with one that opens already. So
  a run cut halfway, or an owner who changes their mind, goes on by the same command.
- With two keys it says nothing. With more, in this order, and each step stops the ones after it:
  1. the recovery passphrase, when this run did not ask it yet;
  2. each slot is tried with the passphrase, then those left with the stick, by `--key-slot`. Exit 2 is a wrong key; any
     other answer stops it. Each of the two must open a slot: one whose slot is damaged also exits 2 (trial), and would
     pass for an older key;
  3. it says how many keys are left, in which slots, what stops opening the disks and that there is no way back; then the
     disks that hold no copy in use, spares too, whose older header still opens with those keys;
  4. `close`, typed after the question. With anything else, or a session that ended, it keeps them, says so, and exits 0,
     as the stick opens. Once a line it said was lost it asks nothing, and exits 65 (`pipe.md`);
  5. `luksKillSlot` for each, with the passphrase: it never drops the slot of the key that it is given, but drops that of
     the stick, and any slot when it is given nothing (`verify_keyslot`, cryptsetup 2.8.9; trial). Hence 2, and a
     passphrase that opened the system first.
- A slot that opens with either of the two stays, a second one too: another may be of a priority that a start skips.
- It holds the turn (`turn.md`) until the last key is closed and counted: no other change of the disks runs beside it.
- From the first slot it ends without its terminal or a reader (`pipe.md`). A step that fails says that the stick opens, and to run it again.
- `Probe` hides what cryptsetup says of a wrong key, and nothing else.
- `luksDump` takes no lock: the unit of the monthly try cannot write one, and LUKS checks the sum of the header it reads.

## What it does not do

- It changes no key of the disk itself: who had an older stick and once read the header of a disk still opens that disk.
  After a theft the server is installed again (`installer/README.md`).
- It cannot promise that an SSD forgets a slot: the old one may stay in its flash (`FAQ.md` 5.19, 2.8.9).
- It does not see a slot that also opens by a token of the kernel's keyring, added by hand: cryptsetup tries that first, so
  the slot passes for one that stays (trial).
- It tells no key from another: LUKS keeps no name and no date for a slot. One added by hand closes too.

## Tests

- `close_test.go`, on a fake header with the answers of cryptsetup, itself tested: what closes and what stays, each word
  that is not `close`, each state that stops it, a fault and a closed session at each slot, then the next run; the turn let go last.
- `disks-stick`: with `erase` typed in place of `close` a key added by hand still opens; with `close`, on the next run, it does
  not, the passphrase does, and the server starts alone.

## Open points

- None.
