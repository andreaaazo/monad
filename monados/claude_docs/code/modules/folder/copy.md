<!--
SPDX-FileCopyrightText: 2027 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# What a copy of the folder may hold

A copy holds all that the folder ever held (`history.md`), and a server and a new PC take 256 MiB of it. So a large file with which it would be more
stays on its PC: `internal/history/past.go`, called by `Left` and by a commit by hand.

- **`past.json` says how much a copy holds**: the one pack of it as it was last made, and what Git keeps of what came since. Past the limit that pack is
  made again, as Git keeps a file that changed a little many times larger than a copy holds it. Packed too large once, it stays so: a history only grows.
- The limit is 255 MiB, as what seals a copy takes some of it.
- **A file of 1 MiB or more counts by its object and its size**: one that is renamed, or put back, adds nothing, and two of one content count once. A
  smaller one is never held back, or the folder would take no edit any more.
- With no room a new one is left out. One that the others have is refused, as each version stays, but only once a pack with it was made and is too
  large: it may have one line more.
- **The history gets no object of a file that is only weighed**: a private key may be in it, and one that stays here would fill it. For that pack it is
  in a folder of its own, which goes, and the pack itself is counted and kept nowhere.
- **Each Git of the history packs in one thread**, and so does `scripts/copy`: each thread takes memory of its own, one for each processor, and the kernel
  killed the seal of a file of 10 MiB in 200 versions on a PC with 32 (trial). With one it takes 303 MiB, and a file of 200 MiB in two versions 967, so
  a look, a round and a visit have 2 GiB. 70 versions of a dump of 24 MiB take 17 s.
- What the pack holds with each set of objects stays in `past.json` until the next change, so what waits is packed once.

## Open points

- Two PCs that each give a large file before they meet go past the limit together: they keep alike, and no server takes the folder until its history
  begins again, on all PCs. No command begins it.
- A stick takes less: `scripts/copy` weighs the history and the files together.
- A new file counts by its size, though a copy would hold it smaller: a dump of text may stay here with room for it.
- A large file of the others that changes at each look, near the limit, costs a pack at each look.
- Each look reads each file of 1 MiB or more twice: with 200 MiB of them, half a second of processor a minute.
