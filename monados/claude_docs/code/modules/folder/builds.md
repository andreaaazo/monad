<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The builds of another PC, measured and left out

A PC could take what another one of the same owner built or downloaded, instead of cache.nixos.org. It does not enter (principle 19): it
wins on a cable alone.

Tried on the owner's PC, on Wi-Fi, on 2026-12-31. The other PC was harmonia 3.3.0 behind a pipe of set speed (940, 396 and 198 Mbit/s), with no
WireGuard: a real one was not tried.

| From | Heavy: 930 MiB, 792 paths | Small: 6 MiB, 13 paths |
| --- | --- | --- |
| cache.nixos.org | 20 and 31 s; 23 to 32 s in eight runs on 2.34.4 | 0.7 s |
| the PC, both on a cable | 11 s; 11 to 14 s in five runs on 2.34.4 | - |
| the PC, one on Wi-Fi | 25 s; 25 s twice on 2.34.4 | 0.5 s |
| the PC, both on Wi-Fi | 49 s, on 2.34.4 | - |
| the PC by SSH, both on a cable | 34 to 40 s, on 2.34.4 | - |
| the PC off, never seen | - | 1.7 s |
| the PC off, seen before | 34 and 40 s, with 1622 errors | 2.7 s |

- Nix 2.35.6 but where 2.34.4 is said; `connect-timeout = 1`, one attempt for each path.
- The line moves by 10 s from one run to the next. Beside the run on cache.nixos.org of the same minutes, a cable wins 9 to 18 s, one PC on
  Wi-Fi goes from 5 s slower to 7 s faster, and a PC off loses 9 to 14 s.
- A PC off costs that because Nix keeps the `nix-cache-info` of a cache for 7 days (`narinfo-cache-meta-ttl`), so it opens it and asks it for
  each path. `fallback`, which leaves a cache out for a minute (`http-binary-cache-store.cc`), halves the errors, 792, and not the time.
- What two workstations both build is small files: a few seconds.

## Weigh it again when

- Nix forgets a cache that does not answer, or a machine builds something long by itself.
