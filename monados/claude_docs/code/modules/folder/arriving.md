<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# How a change gets into the folder

What `internal/arrival/` does with a change that `claude_docs/code/modules/folder/joining.md` takes, while the owner writes.

- First the note, `refs/monad/arriving`. Each file is written whole beside its place, under a name of ours no longer than a disk takes, then
  they change places in one step (`RENAME_EXCHANGE`); a new one is linked, or refused. A folder goes before the file that takes its place.
- What comes out is read, and once more before it goes. An edit goes back and is joined; on the same lines the whole arrival is taken out
  again, or half of it would be signed as an edit.
- An edit that no file has is kept in `refs/monad/aside`.
- The disk keeps the folder before the names move, or a cut takes the change back.

## Open points

- A program that holds a file open past an arrival writes in one that is gone; an editor that saves old content wins.
