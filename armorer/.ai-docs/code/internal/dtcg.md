<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# internal/dtcg

The reader of the design tokens: a strict subset of DTCG 2025.10 (ADR 0023). It reads a
resolver document with the token files it names, and resolves them for one choice of
contexts.

## How it works

- `Load(dir, name)` reads everything and refuses every fault of a file. `Resolve(input)`
  merges the sets, then the chosen contexts, in the order of the document, and only then
  follows the aliases: a context that changes a primitive changes each role that names it.
- `Load` opens the folder with `os.Root`, so a link that leaves it is refused by the
  system, on a real folder in a test. `loadFrom` takes any `fs.FS`, for the fixtures in
  memory; it is not `load`, a name the lint refuses beside `Load`.
- Each token file is valid alone: a type comes from a group of the same file, never of
  another. So a file can be read and checked by itself.
- It names no token, role or theme of Armorer: it is mechanism only (principle 12).
- Every refusal is an `*Error` with one `Kind`, the file, the place and the detail.

## The subset

- **Read:** colours in OKLCH with three components; aliases in braces; `$root`; `$type`
  inherited from a group; `$description`; `$schema`, absent or equal to the official
  address of its kind of file. An alias with no type takes the one of its target
  (Format, 5.2.2). `$defs` is ignored, as the Resolver asks (4.5).
- **Refused as `Unsupported`,** with the name of the feature, whatever is valid DTCG and no
  file of ours uses: the other types and colour spaces, `alpha`, `hex`, `none`,
  `$deprecated`, `$extends`, `$extensions`, a `$ref` in a token; tokens, sets and
  modifiers written inside the document; a set named as a source; members beside a
  `$ref`; an address, a fragment, a pointer to anything but a set or a modifier, or one
  with `~`.
- **Stricter than DTCG, on purpose,** since each would give a wrong colour in silence:
  - a token that two files of the sets declare: the order of the files would decide;
  - a set after a modifier: it would undo the chosen theme;
  - a set or a modifier the order does not name: it would do nothing.
- A `null` is `MemberType` wherever it stands but inside `$defs`: `encoding/json/v2` reads
  it as an absent member, so with `"dark": null` the dark theme would change nothing.
- A name listed twice in the order is `DuplicateName`, also when a set and a modifier share
  it: "It is only invalid to duplicate a name inside the resolutionOrder array" (Resolver,
  4.1.6.1). That it covers references is our reading of that note.
- A `$ref` is read as a URI: `%2e%2e/` is `../`, and a query makes it an address. An empty
  query and a final slash are dropped, so `base.json?` and `base.json/` are `base.json`.
- A space inside the braces of an alias is a part of the name: `{ red }` is not `red`.

## The order of the refusals

- A file with several faults names one: first its structure, then what is unsupported,
  then `Escape`, `MissingType` and `Range`. So a fault is not hidden by a feature the
  reader lacks, and a value is judged only in a file it can read.
- `MissingType` comes after the unsupported members, because a type can come through
  `$extends`; and a `$ref` as a value with no type is `Unsupported`, since the type is that
  of its target.
- The whole document is judged before any token file opens.
- An unknown `$` member is `UnknownMember` on a token and `InvalidName` in a group, where
  it reads as a name.

## The tests

- `internal/dtcg/testdata/dtcg-2025.10/` is the official test suite, byte for byte, at the
  commit in `.ai-docs/sources.md`; a test compares its digest. Never format it or edit it.
- `internal/dtcg/testdata/dtcg-2025.10.expected.json` is ours: how each fixture must end.
  A row is written from the purpose its fixture states, never copied from what the code
  answers.
- A row may not refuse a valid fixture for a fault, nor accept an invalid one. That does
  not make an edited row safe: a fixture whose rule is deleted can fall to another
  `Unsupported`, and a new row would hide it.
- **What the suite does not prove.** Of its 147 invalid fixtures 39 end on their own fault
  and 108 on a feature outside the subset; of its 103 valid ones 2 are accepted. It holds
  no input. So each rule has a fixture of ours too, in OKLCH, with that fault alone.
- To widen the subset: change the rows of the fixtures it reaches first, from their
  purpose, then the code.

## Open points

- No test makes the folder fail to close: the one statement of the package that no test
  runs.
- Two resolutions of one document at the same time are not tested. `Resolve` changes
  nothing in the document, and a test holds that two inputs share no list of files.
- No file of Armorer is read yet: the tokens enter with a later increment
  (`.ai-docs/topics/design.md`).
