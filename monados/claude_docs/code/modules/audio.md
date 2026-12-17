<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Audio

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the options |
| `server.nix` | PipeWire, which starts at the login |
| `priority.nix` | the priority of the sound over the other programs |
| `standby.nix` | whether the sound card sleeps in silence |
| `volumes.nix` | the volumes that survive a reboot, and the assertion that the users slice is on |

## How it works

- `modules/audio/`: PipeWire 1.6.11 with WirePlumber 0.5.20, turned on by the
  workstation. It is a slice and not part of `core/`, because a server is
  silent. It weighs about 230 MiB, FFmpeg and GStreamer included.
- `pulse.enable` is not for old programs: Firefox and Chromium have no output
  for PipeWire itself, only for PulseAudio and ALSA (`cubeb.c` of Firefox, the
  build flags of Chromium in nixpkgs). Without it they are mute.
- `alsa.enable` stays off, with its 32-bit libraries (the user decided: no
  compatibility with old programs). A program that speaks only ALSA opens the
  card itself, and finds it busy while another one plays, or always after the
  first sound with `fast`. It needs a build with PulseAudio or PipeWire. It is
  written even if it is off by default: the module of NixOS for any desktop
  turns it on.
- NixOS starts PipeWire when a program asks for it, and WirePlumber with it.
  Until then BlueZ offers no audio, so headphones have nothing to connect to:
  seen in the VM with an emulated adapter (`btvirt`). `wantedBy =
  [ "default.target" ]`, the `[Install]` of the upstream unit, starts it at the
  login. It skips `root`.
- `mode`, from the workstation setting `audio`, decides whether the card sleeps.
  WirePlumber closes an output after 5 seconds of silence, and some cards answer
  with a pop or cut the next sound (the troubleshooting page of PipeWire gives
  the same rule). With `fast` the outputs of ALSA never close. Measured in the
  VM: the next sound starts after 1 ms instead of about 60, at the price of
  about 23 wakeups of the CPU per second in silence instead of none. The first
  sound after the boot takes about 150 ms either way.
- `fast` leaves out the microphones, which close in both modes, and the
  Bluetooth headphones, which would spend their battery.
- `rtkit` gives PipeWire and the browsers a real-time priority of 20, and stops
  a thread that holds the CPU for 200 ms. Measured in the VM with the CPU full:
  a program waits 0.16 ms for its turn instead of 3.8. No sound was lost in
  either case.
- `rtkit` turns `polkit` on. The two use about 13 MB of RAM, and the NixOS
  module of Hyprland turns `polkit` on anyway. It adds no setuid program:
  `pkexec` stays off, the default of nixpkgs. `wheel` is its administrator.
- The volumes, the chosen output and the profile of each card are in
  `~/.local/state/wireplumber`, the first directory of a home a slice keeps
  (the user decided). Without it the volume is 40% again at every boot.
- Every setting of WirePlumber 0.5.20 (`settings.rst`) and the default
  configuration of PipeWire were read; the others keep their default.
- Verified by booting the VM with two emulated cards, in both modes: the sound
  as `alice` through PulseAudio, the recording, the second card and its volume
  back after a reboot, the Bluetooth audio offered at the login, no failed
  unit.

## Benchmark

- `task bench:audio` takes about 10 minutes. Three machines: PipeWire as NixOS
  turns it on, `saving` and `fast`.
- The card is the `intel-hda` of QEMU: it opens and closes like a real one, so the
  waits are those of PipeWire and of the kernel. The pop of a card that wakes up
  and its battery need a real one.
- The person logs in on the console by itself: `rtkit` gives its priority only to
  a program of a real login.
- The wait for a busy processor is the mean of every turn of the threads that play,
  from `/proc/<pid>/task/<tid>/schedstat`, while 16 programs keep two processors
  busy. Not the longest one, `wait_max`: a single stall of the PC was enough to
  pass its limit, and cleared while a thread waits it counts from the start of the
  kernel (`proc_sched_set_task` in `kernel/sched/debug.c`).
- The first sound waits for the card to be among the outputs of PipeWire: played
  before, it was lost in 4 starts of 16, and the benchmark then waits until the
  limit of 20 minutes.
- The limits, each seen to fail when its rule is removed: the server is ready at
  the login, the threads wait less than 20 µs for a busy processor (about 3 with
  the priority, 50 or more without), the card sleeps with `saving` and not with
  `fast`.

## When another setting is worth it

| Setting | When |
| --- | --- |
| the group `pipewire` instead of `rtkit` | to do without `polkit`: the priority comes from the limits of the account. Every program of the user then gets up to 95, with no limit of time, and Firefox, which asks only `rtkit`, gets none |
| `default.clock.allowed-rates` | an external DAC and music at 44.1 kHz: without it everything is converted to 48 kHz |
| `clock.force-quantum`, through `pw-metadata` | making music: a lower latency for as long as it is needed, without a rebuild. A program already asks for the latency it needs |
| `bluetooth.profile-preference = "latency"` | games with Bluetooth headphones, for a lower quality |
| `bluetooth.autoswitch-to-headset-profile = false` | the headphones must never lower their quality when a program opens the microphone |
| LE Audio: `Experimental`, the ISO socket and `ControllerMode = "le"` in BlueZ | headphones that support it, once it is stable: the page of PipeWire calls it experimental and flaky, and with `le` the classic headphones no longer connect |
| `device.routes.mute-on-alsa-playback-removed` | pulling out the headphones must not start the loudspeakers: it mutes every output until it is undone by hand |
| a convolver in PipeWire (`filter-chain`, or `node.filter-graph.rules` of WirePlumber) | the sound of a laptop corrected with a measured response |

## Open points

- A real card, HDMI, USB and real headphones are not tested, nor how much
  battery `saving` gains.
- WirePlumber 0.5.21 and PipeWire 1.6.12 are out and not in the pinned nixpkgs
  (December 2026). Upstream asks to skip 0.5.20, which changes the description
  of some cards; `standby.nix` matches the name of the node, which it does not
  change.
