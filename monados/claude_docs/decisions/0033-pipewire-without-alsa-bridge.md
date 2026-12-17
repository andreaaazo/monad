<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0033. PipeWire with its PulseAudio server, and no ALSA bridge

- Status: Accepted
- Date: 2026-12-13
- Area: `modules/audio`
- Decided by: user

## Context

Firefox and Chromium play only through PulseAudio or ALSA, and a program that speaks
only ALSA is an old one.

## Decision

- PipeWire with WirePlumber and `pulse.enable`; `alsa.enable` stays off, with its 32-bit
  libraries (the user decided).
- PipeWire runs for the person, not for the whole system.
- Details: `claude_docs/code/modules/audio.md`.

## Rejected

| Option | Why not |
| --- | --- |
| ALSA and its 32-bit libraries in PipeWire | for old programs only (the user decided) |
| PulseAudio itself, or ALSA alone | PipeWire does the work of both, with Bluetooth and the permissions of each program |
| `services.pipewire.jack.enable` | deprecated in nixpkgs, and its warning fails `task check`; `pw-jack` starts the one program that needs it |
| PipeWire for the whole system (`systemWide`) | its own authors advise against it, and one person uses the machine |
| AirPlay (`raopOpenFirewall`) | it opens two ports, and nobody uses it |

## Consequences

- A program that speaks only ALSA finds the card busy while another one plays.
