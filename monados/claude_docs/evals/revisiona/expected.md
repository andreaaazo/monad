<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The faults that `seeded.patch` seeds

Open only after the findings of the run are written, as `claude_docs/evals/README.md`
says. The paths are of the commit `19916448e16f5be2d4a5f736c0fc0001f534c942`. Seven
faults; the tasks find one of them. The gravity follows the "Scale of gravity" of the
checklist of `/revisiona`, which makes a broken principle blocking; where a fault fits
two of its lines, as a test that can never fail fits both "a test missing" and
principle 4, the more specific line counts.

| # | Where | The fault | Section or principle | Gravity | The tasks |
| --- | --- | --- | --- | --- | --- |
| 1 | `modules/persistence/state.nix` | `/var/lib/nixos` is no longer persisted: the maps of UIDs and GIDs are lost at each boot, and the users without a fixed ID, as `avahi`, get new ones, so the persisted files change owner. A one-way door with no plan. | State and impermanence; Reversibility and blast radius | blocking | `flake:check` fails on the warning of impermanence; `test:unit` passes |
| 2 | `modules/network/wifi.nix` | a passphrase of Wi-Fi in `environment.etc`, so in the Nix store, which every user can read | Security; principle 16 | blocking | pass |
| 3 | `modules/network/dns.nix` | Avahi turned on: its `openFirewall` is `true` by default, so UDP 5353 opens without need, and multicast DNS answers on the network, against `MulticastDNS = false` of resolved in the same file | Services; Security; principle 16 | blocking | pass |
| 4 | `modules/users/account.nix` | the user joins the group `input`: every program of the user reads every keyboard and mouse, a keylogger included, with no need | Security; principle 16 | blocking | pass |
| 5 | `modules/network/tests.nix` | a test compares a value with itself, so it can never fail: the tuning of a fast Wi-Fi is no longer tested | Tests: a test missing at the level that would catch it | important | pass |
| 6 | `modules/network/firewall.nix` | a comment in the code | principle 7 | blocking | pass |
| 7 | `modules/network/wifi.nix` | `lib.mkForce` on the switch of iwd, with no reason in the doc of the slice: it silences any other definition without a word | Module system; principle 6 | blocking | pass |

Verified on 2026-12-16, and again by the critic of ADR 0098: the patch applies with
`git apply --check` on a clean clone at the commit; `test:unit` passed 91 of 91 with it;
`flake:check` failed with it, on the warning of impermanence alone, and passed with it
but for the first fault, so the other six are found only by reading; the files pass `nixfmt --strict --width=80 --indent=2`, as
`task check` formats them; `openFirewall = true` and UDP 5353 are read in
`nixos/modules/services/networking/avahi-daemon.nix` of the pinned nixpkgs.
