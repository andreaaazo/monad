<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# How the folder takes from another device

What a look does with `refs/devices/<name>`, the last change of each device (ADR 0234). In `claude_docs/code/modules/folder/`:
who fetches it, `meet.md`; how its files get into the folder, `arriving.md`; the rest of a look, `program.md`.

| Package | What it holds |
| --- | --- |
| `internal/look/take.go`, `words.go`, `shut.go`, `meet.go`, `guard.go` | what to take; who is in, alone; who gets nothing; the first meeting; the bounds |
| `internal/rights/` | who may write |
| `internal/history/join.go`, `graph.go` | a join, a history made again, the note of an arrival |

## Which change

- From each device the newest change that counts.
- **One rule, `judge`, says what counts.** A device is in when a change that counts lets it in, or if this one knew
  it at its own beginning, `refs/monad/first`, and no history says who let it in.
- Of who came by a key that nobody here knows, as from a PC sold, a new machine asks once: a yes is `refs/monad/first` on the change
  it met. Who came by a known device stays as good as that change.
- **Out wins.** What a device that is out signed counts only if each of those who put it out had seen it, or one who is in without it: its
  unseen guests are out too, and a thief is no witness for itself.
- A put-out by a device that is itself out, unseen, is none. Two that put each other out are a question, for a third. A key that says of
  itself that it is out is out, whatever else that change is worth. No device believes that of itself.
- A join is no word on who is in. What it took out by a lie comes back, on either side: each change is made again once,
  at 24 ms, and kept in `history/remade`.
- **Who is in comes at once**, also when the rest clashes, cannot come or is not read yet, as a **quote**: a change of `devices/` alone, signed here, with
  the change and the key it comes from. It counts as a change of both, until that one is here, and says no lie that its maker still believes.
  Git gives those words in one line (`unfold`): what goes on over more is of that change alone.
  What counts no more by the change that does not come goes too.
- A change whose maker has not heard yet waits, as one that clashes. Who is out elsewhere says so, with the line.
- **While a commit by hand waits nothing comes**, but who a change puts out gets nothing from here at once: the door and the seal leave it
  out. It is still heard, every ten minutes, as the word may be of a thief: one that was heard alone would win. So each word is believed in
  this alone, until it comes in, and a line says it. When nobody is left to open it, a server keeps the file that it has. When `shut.json`,
  which holds them, does not read, nobody gets anything until a look writes it again, and a line says so.
- **A name with another key is another device**: the old key gets nothing from the word on, as who is put out, also while the two files of
  `devices/` clash and the owner has not chosen, or while nothing can be judged here.

## Bounds

- A thief signs 35,000 changes a second. A look reads 10,000 signatures, 5 ms each, and the next goes on, from
  `history/signers`. A change that nobody signed is refused.
- The devices that are in have 300,000 changes at most: 400,000 took 590 MB of the 2 GiB (measured). Those of who is out do not
  count. 64 devices at most, and 1024 in a change on its way.
- What a device gives is weighed before anything else reads it, and ours before it leaves: 10,000 files and folders, and 256 MiB, at most.
  What is over, or what nobody reads, as a date past 9999, is a line on that device: the look goes on, and hears a put-out of the others. Who
  ended a look goes last in the next.
- A look ended by its memory or its nine minutes leaves a note in `/run`: for an hour the next take only who is in, and say it.

## A join

- `git merge-tree`, with no renames: a copied machine would get the changes of the first.
- By lines, but `*.json` and `flake.lock` whole: no key opens two versions of a secret joined by lines (trial).
- `flake.lock`: the newer release, by `lastModified` of `monad`, when both went forward with the same inputs. Else, as on
  the same lines, each keeps its own: `choosing.md`.
- It must fit: no link, no name that the disk does not take, or that a look leaves out (`history.IsLeft`), as nobody would be shown that
  file, no private key, no newer `devices/`, no key twice, every machine evaluates. `flake-modules/hosts.nix` reads `devices/` by the same
  names.

## The first meeting

A folder with no history that names other devices waits, then takes their state. Its own stays in `hosts/<itself>/`, `devices/`, or where
they had no file. What gives way goes aside.

## Open points

- Only the last state of a device is weighed, not each before it. Guests that a thief lets in and out may in hours end each look, by name: put it out on each PC.
- A device let in again under a question goes out with the answer: it says so.
- The suite plays five random stories, and those that once failed. `folder-stories{,-more}` each play twenty of an owner, twenty of a thief, after a merge and when
  the program changed: at most two thirds may end with a question, which alone tells of a join that asks too much. Who changes what counts, a join or an
  arrival plays a thousand by hand, in parts at once: `MONAD_STORIES=1001-1600 go test ./internal/look -run 'NoStory|NoThief' -timeout 1h`.
