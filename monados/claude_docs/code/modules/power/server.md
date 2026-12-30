<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The power of a server

What `monad.power.server.enable` does, in `server.nix`, in place of the two profiles of
`claude_docs/code/modules/power.md`: an assertion refuses both. The maximum on mains (ADR
0013) is of the workstation alone.

## How it works

- The processor rests when idle, and nothing caps it under load: no TLP, no governor of ours,
  no floor. The kernel's default governor, `schedutil`, follows the load
  (`common-config.nix`, nixpkgs).
- `amd_pstate=passive`, last on the kernel's line. On a real AMD machine nixpkgs writes
  `active` first (`facter/amd-cpu.nix`), where a kernel told that it runs on a server holds
  the processor at its nominal frequency (`amd-pstate.c`, 6.18.68); the last one wins, since
  each is read in turn (`early_param`).
- It is always there, with no question to the hardware report: only the driver of AMD reads it.
- A processor with no CPPC keeps `acpi-cpufreq`. An Intel with HWP keeps `intel_pstate`, which
  follows the load by itself: `powersave`, since `schedutil` is no policy of it
  (`intel_pstate.c:3107`, `cpufreq.c:1159`).

## Tests

- nix-unit: the last `amd_pstate=` of a real AMD machine, no TLP and no governor; the assertion;
  the server role turns it on.

## Open points

- Not verified on a real server: the time in each idle state, the speed and the watts, which step 6 of
  "After, before Any File of Yours" of `installer/README.md` reads; the driver and the governor, by `cat
  /sys/devices/system/cpu/cpufreq/policy0/{scaling_driver,scaling_governor}`; the power at the wall.
- A firmware that hides CPPC, as some boards do by a setting of theirs, leaves the driver out.
