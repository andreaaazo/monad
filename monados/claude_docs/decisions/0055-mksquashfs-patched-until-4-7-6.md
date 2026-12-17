<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0055. `mksquashfs` is patched in the ISO until 4.7.6

- Status: Accepted
- Date: 2026-12-14
- Area: `installer`
- Decided by: Claude, approved by user

## Context

`mksquashfs` 4.7.5 fails by chance when it looks for files that are the same, which made
1 ISO in 5 red in CI.

## Decision

- `squashfs.nix` adds the two fixes of its author through an overlay, for the ISO only:
  a workaround (principle 8).
- Details: `claude_docs/code/installer.md`.

## Rejected

| Option | Why not |
| --- | --- |
| `-no-duplicates`, the option of `mksquashfs` that avoids the fault | the ISO would grow by up to 70 MiB (measured on the copies alone), and it has about 80 left |
| `-mem` and `-processors` | they make the fault rarer and do not remove it |
| An `override` of `squashfs-tools` | `make-iso9660-image.nix` takes a `squashfs-tools` and ignores it (tried) |

## Revisit when

- `squashfs-tools` 4.7.6 reaches the pinned nixpkgs: the overlay stops by itself, and
  the note in the root `README.md` says when to delete it.
