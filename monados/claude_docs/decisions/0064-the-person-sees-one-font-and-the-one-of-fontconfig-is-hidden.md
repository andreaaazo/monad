<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0064. The person sees one font, JetBrainsMono Nerd Font, and the one of fontconfig is hidden

- Status: Accepted
- Date: 2026-12-23
- Area: `modules/home`
- Decided by: user

## Context

- kitty is the first program of the home that needs a font. Every program showed DejaVu
  Sans, which fontconfig carries inside (pinned source, `--with-default-fonts`).

## Drivers

1. Best practice first (principle 8): an option, given as data.
2. Essential (principle 10): nothing rebuilt, a small ISO.
3. Fail loud (principle 11): a missing font is seen.

Constraints, choices of the user on 2026-12-23:

- "Solo i miei fonts che installo io e basta".
- JetBrainsMono Nerd Font, whole, its cost in the ISO known: one package, six families.

## Options

To hide DejaVu Sans:

| Option | Best practice | Essential | Fails loud |
| --- | --- | --- | --- |
| Status quo: the last resort | the default | nothing to add | no: it shows without an error (trial) |
| `rejectfont` in the home, `fonts.fontconfig.configFile` | an option, as data (pinned source) | one setting | the search of kitty ends in an error (trial) |
| `rejectfont` in the system, `fonts.fontconfig.localConf` | an option, XML as text (pinned source) | one file | the same, also for `root` |
| fontconfig built without it | an override | what links it is compiled here (inferred) | the same |

The font in the ISO (measured): whole 108 MiB; JetBrains Mono, with or without Symbols
Nerd Font, 5; the upstream archive of the whole, unpacked at the install, 6.

## Decision

- Chosen: `rejectfont` in the home, beside the font and the defaults, in
  `modules/home/fonts.nix`; the whole font, by the constraint.
- Why it wins: one font seen, as data, with no build; `root` keeps a last resort. The font
  loses on driver 2: the user accepted an ISO past 2 GiB.
- Details: `claude_docs/code/modules/home.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | the constraint | the words of the user | they wanted a last resort |
| `localConf` | driver 1 | its type, `lines`; `root` has no font | a second person came |
| fontconfig rebuilt | driver 2 | its library names DejaVu | its 760 KiB mattered |
| JetBrains Mono, with or without the symbols | the constraint | refused by the user | the ISO stayed on GitHub |
| The archive | driver 2 | about 3 MiB left, and a new installer step (not tried) | the same |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| fontconfig carries another font | a check counts other families | `fonts-not-of-the-person` of `test:host` |
| The font goes, DejaVu Sans stays hidden | one file holds both | `testShowsOnlyTheFontOfTheHome` |
| No release, nor security fix, until the ISO leaves GitHub | accepted by the user | the job ISO |

## Confirmation

- `testShowsOnlyTheFontOfTheHome`, then three checks of `test:host`.

## Critique

- One critic: the unit test stayed green with DejaVu Sans shown. Accepted, fixed. Its
  others: the archive, and ADR 0065.

## Consequences

- A character it lacks, as Chinese or a colour emoji, is an empty box.
- GRUB, Plymouth and the console keep their own fonts.

## Revisit when

- The ISO has its new place, or a program needs another font.
