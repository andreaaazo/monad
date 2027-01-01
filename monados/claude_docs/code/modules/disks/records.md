<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# What monad-disks writes down

Files of root in `/var/lib/monad-disks/`, which outlive a version: after a way back, or a trial that failed, an older program reads what a
newer one wrote (ADR 0276). `internal/sets/scrub.go`: `keep` writes each, `decode` reads each.

## The version

- Each record of JSON starts with `"version"`, 1 today and a whole number for ever: an older program takes another kind for a record that does
  not decode. With none it is from before, and means the same.
- It goes up when a field means something else, or when what an older program would do with the record does harm. A field that an older one
  may ignore leaves it as it is.
- `version` and the `new` of `replace.json` keep their name and their meaning for ever: by them an older program knows which disk to leave out.
- The number is one for all the records: the first change of one alone gives each its own, with no change to the files.

| Record | Reader | Of a newer version |
| --- | --- | --- |
| `replace.json` | `takeover` | no start goes on with it, and no `replace` begins: it is named, with the update that goes on, then the `rm`. The return adds its new disk to no array (`weighs`) |
| `look.json` | `waiting` | the copy waits: no disk comes back, and `look --write` opens nothing; with its array stopped, the way on of `write.md` |
| `<array>-read.json` | `recorded` | none: the read starts again, and meets a lost block again |
| `<set>.json`, `<array>.json`, `stick.json` | `result` | as it reads: a date may be wrong, a loss is told |

- `decode` gives the fields of a newer one too, for words alone, beside `errNewer`: each reader that acts asks for that.
- One that does not decode: as in `resume.md` and `write.md`; the last two rows count it as none.
- No version: `apart`, the notes of the start and the rolls (`roll.md`), which are lines of text; `layout.json`, which comes with its program.

## Tests

- `version_test.go`: each kind of record with the version of today, with none and with a newer one; what a newer one stops.

## Open points

- A program from before the version reads a newer record as its own: none of them is on a true server.
