<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# What the ISO holds to build a host, entry by entry

MiB of NAR on the ISO of `8f53337d`. "Lack it": of ten hosts unlike the references, how many cannot be built with that
entry alone taken away.

| Entry | MiB | Lack it | Who asks for it | Verdict |
| --- | --- | --- | --- | --- |
| `makeBinaryWrapper` | 284.71 | 10 | disko's script, which wraps nothing | goes (1) |
| `lklWithFirewall.lib` | 52.74 | 10 | the check of the firewall's rules | needed |
| `microcode-intel` | 15.97 | 7 | the initrd | needed |
| `shellcheck-minimal` | 6.21 | 10 | the checks before a switch | needed |
| `erofs-utils` | 1.12 | 10 | the image of `/etc` | needed |
| the home, 13 inputs together | 0.67 | 10 | the files of each person | needed; none alone is |
| `microcode-amd` | 0.29 | 2 | the initrd | needed |
| `composefs.dev` | 0.19 | 10 | the image of `/etc` | needed |
| `ckbcomp` | 0.15 | 3 | a keyboard other than `us` | needed |
| `kmod.dev` | 0.05 | 5 | other drivers in the initrd | needed |
| `libxslt.bin` | 0.04 | 10 | the files of D-Bus | needed |
| `libredirect` | 0.03 | 10 | the check of the firewall's rules | needed |
| `libcap-text-verifier` | 0.02 | 10 | the check of the privileged wrappers | needed |
| `lndir` | 0.02 | 10 | the folders of units | needed |
| `makeShellWrapper` | 0.01 | 10 | the system | needed |
| `jq.dev` | 0.01 | 0 | the check for Perl of a server that differs | needed: by reading, not by this trial |
| `stdenvNoCC` | 0.00 | 0 | every build; others hold it | left the list with #773 |
| `zram-generator` | 0.00 | 0 | a host with no swap file; the server holds it | stays, costs nothing |

`python3`, which writes the text of `/etc`, came after, with #773: others hold it, it adds nothing.
