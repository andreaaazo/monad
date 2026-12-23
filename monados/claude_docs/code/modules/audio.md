<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Audio

- Budget: 1000 words (the user decided, 2026-12-19)

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the schema |
| `server.nix` | PipeWire, started at the login |
| `priority.nix` | the priority of the sound |
| `standby.nix` | whether the card sleeps in silence |
| `volumes.nix` | the volumes kept, while the users slice is on |
| `tests.nix` | the unit tests |

## How it works

- PipeWire with WirePlumber, turned on by the workstation, whose setting `audio` is
  `mode`. A slice, not part of `core/`: a server is silent. It weighs about 230 MiB
  (measured).
- PipeWire with its PulseAudio server, for the person and not for the whole system (the
  user decided). `pulse.enable` is not for old programs: Firefox and Chromium play only
  to PulseAudio and ALSA (`cubeb.c` of Firefox).
- `alsa.enable` stays off, with its 32-bit libraries (the user decided: no compatibility
  with old programs): a program that speaks only ALSA finds the card busy while another
  plays, or always after the first sound with `fast`.
- It is written although off by default: `graphical-desktop.nix` of NixOS turns it on
  with `mkDefault` for any desktop; a unit test holds it off.
- `wantedBy = [ "default.target" ]`, the `[Install]` of the upstream unit, starts
  PipeWire at the login, not for `root`: NixOS starts it only when a program asks, and
  until then headphones cannot connect (trial).
- WirePlumber closes an output after 5 seconds of silence, and some cards answer with a
  pop or cut the next sound. With `fast` the outputs of ALSA never close (matched by
  `node.name`), for wakeups of the CPU in silence.
- `fast` leaves out the microphones, which close in both modes, and the Bluetooth
  headphones, which would spend their battery.
- A sound device on SOF or AMD's `snd_pci_ps`, as in many recent laptops, follows the power
  profile: awake on mains with `saving` too. One on `snd_hda_intel` is left to its driver
  (ADR 0014).
- `rtkit` gives PipeWire and the browsers a real-time priority of 20, and stops a thread
  that holds the CPU for 200 ms. What it and `fast` gain is in
  `docs/benchmarks/audio.md`.
- `rtkit` turns `polkit` on, as Hyprland does anyway, and adds no setuid program: the
  wrapper of `pkexec` is off, the default of nixpkgs, and `wheel` is the administrator
  of `polkit`.
- The volumes, the chosen output and the profile of each card are in
  `~/.local/state/wireplumber`, kept through `monad.persistence.users` (the user
  decided), or the volume is 40% at every boot (trial). Without the users slice nobody's
  are kept, and the sound works for every account but `root`.
- Every other setting keeps its default: all were read on WirePlumber 0.5.20, not again
  on the pinned 0.5.21.

## Benchmark

- `task bench:audio`, about 10 minutes, on three machines: PipeWire as NixOS turns it on
  (with `pulse`), `saving` and `fast`.
- The person logs in on the console by itself: `rtkit` gives its priority only to a
  program of a real login.
- The wait for a busy processor is the mean of every turn of the playing threads
  (`schedstat`), not `wait_max`: one stall of the PC passes its limit, and cleared while
  a thread waits it counts from the kernel start.
- The first sound waits until the card is among the outputs of PipeWire: played before,
  it can be lost, and the run then waits until its limit of 20 minutes.
- The limits, each seen to fail without its rule: the server is ready at the login, and
  the threads wait less than 20 µs for a busy processor.
- With `saving` the card sleeps and the processor wakes less than once a second in
  silence; with `fast` the card never sleeps.

## When another setting is worth it

| Setting | When |
| --- | --- |
| the group `pipewire` instead of `rtkit` | no `polkit`, but every program gets up to 95 with no limit of time, and Firefox, which asks only `rtkit`, none |
| `default.clock.allowed-rates` | an external DAC and music at 44.1 kHz, otherwise converted to 48 kHz |
| `clock.force-quantum`, through `pw-metadata` | making music: a lower latency while needed, without a rebuild |
| `bluetooth.profile-preference = "latency"` | games with Bluetooth headphones, for a lower quality |
| `bluetooth.autoswitch-to-headset-profile = false` | headphones that must keep their quality when a program opens the microphone |
| LE Audio: `Experimental`, the ISO socket and `ControllerMode = "le"` in BlueZ | headphones that support it, once stable: PipeWire calls it experimental, and with `le` the classic headphones no longer connect |
| `device.routes.mute-on-alsa-playback-removed` | pulling out the headphones must not start the loudspeakers: it mutes every output until undone by hand |
| a convolver in PipeWire (`filter-chain`, or `node.filter-graph.rules` of WirePlumber) | a laptop corrected with a measured response |

## Rejected

| Option | Why not |
| --- | --- |
| PulseAudio itself, or ALSA alone | PipeWire does the work of both, with Bluetooth and the permissions of each program (the user decided) |
| `services.pipewire.jack.enable` | deprecated in the pinned nixpkgs (`pipewire.nix`), and its warning fails the fast checks; `pw-jack` starts the one program that needs it |
| PipeWire for the whole system (`systemWide`) | its own authors advise against it, and one person uses the machine (the user decided) |
| AirPlay (`raopOpenFirewall`) | it opens two ports, and nobody uses it |

## Open points

- A real card, HDMI, USB and real headphones are not tested, nor how much battery
  `saving` gains.
