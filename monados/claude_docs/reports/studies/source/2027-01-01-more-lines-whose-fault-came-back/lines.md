<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The lines, one by one, 2027-01-01

Read at `748e6f5d`. "Design", "incident", "security" and the like name a file of `claude_docs/reports/`, by its date and
subject; A1 or 3 is a finding there; an ADR is cited by its "Critique", unless said. "Open" is a pull request not merged
that day.

## Written

| # | Line, where it is now | First case | Second case, and others |
| --- | --- | --- | --- |
| 1 | the checklist, "Security": what a machine still asks of the network | security 2026-12-31 the start by BIOS, 1: a server with static addresses asks DHCP, and a neighbour cuts it off | #660: the offline ISO asked a cache, and told it what each machine is made of; incident 2026-12-30 Nix asks a registry, 3 |
| 2, 15 | the same: a revocation | design 2026-12-31 the real hosts, A1: an old stick brings a lost key back; design 2026-12-31 the folder kept alike, A2 and B1: a stolen PC comes back through one that had not heard | design 2026-12-30 a cloud server installed from the PC, A2: old generations brought the lost key back; #562: two PCs waited for each other while the thief wrote |
| 3 | the checklist, "Start and storage": a part that every machine runs | design 2026-12-31 a server at home by BIOS, A1 and B4: the step failed on a server by UEFI, its disk with no update | design 2026-12-30 a cloud server by BIOS, A2 and B1: with the part on every disk, one of 4096-byte sectors fails by UEFI too |
| 4 | the checklist, "Reversibility and blast radius": a mitigation of another work | design 2026-12-31 the clock, 4 and B2: the greeting that tells the risk was not in `main` | design 2026-12-26 a disk that gives no answer: increment 1 leaned on ADR 0132, still in delivery |
| 5 | `/progetta`, "Phase 4": a command that replaces | design 2026-12-30 a new key stick, 2, B2 and B3: a good stick written over; a cut that said nothing | ADR 0248, Context: a `replace` cut in its format asked a `wipefs` of its own disk |
| 8 | a case to seed, below | design 2026-12-31 an old disk and a cut replace, A2 | incident 2027-01-01 a disk cut as it enters, B3 |
| 11 | the checklist, "Services": one fault that takes them all | ADR 0207: a mute IPv6 held both time servers, about 40 minutes | ADR 0269, Risks: one authority passes for both operators (trial) |
| 14 | the checklist, "State and data": a file that a person edits | design 2026-12-31 the folder kept alike, A1 and B2: an arrival could write over an edit | #556: a write in a file held open past an arrival is lost |
| 19 | the checklist, "Security": what root hands over | `claude_docs/code/modules/folder.md`, "The key" (#545): a program of the person got the key by its own agent | ADR 0258, Drivers and Options (#659): 48 of 150 binds of root out of place, by a path that the person can move |
| 21, 40 | `/implementa`, "Write and prove": the parts left out, the linters, the whole tree | #649: the tests of the firmware ran, not those of the roles, and `main` was red; #718: merged before its lint had run | incident 2027-01-01 a disk cut as it enters, B2: "green with it" of a test of which one piece ran; #711 and #715: the new file of #685 broke three tests that read the tree |
| 22 | `/implementa`, "Role and bar": what a unit gives | ADR 0240: the round of the servers asked an agent that its unit does not start, so none was updated | study 2027-01-01 modules, S7 (#704): the program writes a file that its unit may not write |
| 23 | the same: a line to type | incident 2026-12-26 the mute disk of #445: the step told was never run in the state that shows it | study 2027-01-01 installer and CI, R10 (#643): a step of the guide fails as typed |
| 26 | the checklist, "State and data": what a rule leaves out | `924fdc482`, on the branch of #590: a link left out where the others hold a file took it from them | #639: a repair left out the PCs of the folder, so their keys read as lost |
| 28 | the checklist, "Services": a program that waits for another | study 2027-01-01 modules, S3 (#621): the guard restarts over a `confirm` that still writes | ADR 0234: a commit typed while the machines evaluate was signed unread |
| 29 | the checklist, "Tests": a measure asserts its reference | #611: three benchmarks green with nothing measured | #630: what the sound called a default has our priority already, with three desktops |
| 30 | the same: a smaller machine | incident 2026-12-24 disks-server, "replace": two remedies, green on small disks, failed on real ones | #627: the journals of dm-integrity, outside the limit at rest |
| 32, 38 | the checklist, "Security": what another device wrote | #614: a look read more of the machine than the folder; #634: one file with a private key stopped every later change | #596: the key opened before anyone saw a `key.pub` that a thief may have written; ADR 0236: one server that lied stopped the honest one |
| 33 | `/progetta`, "Phase 4": a "Would win if" that holds already | incident 2027-01-01 a disk cut as it enters, 5: what ADR 0226 waited for, ADR 0139 had | devops 2026-12-26 from the pull request to the release, 6: what ADR 0053 waited for held since 17 December |
| 35 | `/perf-analizza`, "Phase 3": the five largest packages | performance 2027-01-01 what the workstation ships (#664): 493 MiB of LLVM and Mesa | performance 2027-01-01 what was chosen, 1: files of GRUB and GnuPG that no server uses |
| 37 | the same, the kind of machine: a fact that more share | #636: many settings compared on a workstation alone | #668: a lock given to root on servers, not on the workstation |
| 39 | the checklist, "Security": two readers of a file | study 2027-01-01 base, R3 (#693): Nix reads a device by its text, the program as JSON | incident 2026-12-31 the ISO with someone new, 1: the test read the mark by its text, Nix as Nix |
| 41 | the checklist, "Dependencies and cost", the line on what a machine builds for itself: a package taken away | #755: #664 took away the one package that held, on the ISO, the tool that builds the list of programs of a workstation: none could be installed with no network | `8d628b475`, on the branch that makes the servers lighter: the ISO held `cpio`, which packs the start of each server, by the workstation alone |
| 42 | `/manager-gestisci`, "Deliver": a day with the gate off | #664, cured by #755: no workstation could be installed with no network | #713, cured by #756: no server at home could be installed |
| 48 | `/implementa`, "Write and prove": a package that leaves the closure of a system | #755: #664 took away what held, on the ISO, the tool that builds the list of programs of a workstation | `8d628b475`, on the branch that makes the servers lighter: the two cases of 41, here for who writes the change |

Two cases to seed for `/revisiona eval`:

- a limit said to be held by random stories, of which none loses without it (8);
- a look at what another device wrote that evaluates it before a yes, as `4d7654f8`, cured by #614 (32).

## Written by the manager's word, with one case

| # | Line, where it is now | Its case | What is near |
| --- | --- | --- | --- |
| 7 | the checklist, "Tests", the line on a check that is moved | review 2026-12-18 changes 8, 2: the new check passes when it reads nothing, where the old `stat` failed | #508, where it is inferred |
| 24 | the checklist, "Security": a line to type with a name of others | #595, blocking: a file whose name ran as a command | #682: a name could pass for a part of the line, which deceives the eye, not the shell |
| 44 | `/implementa`, the bar: several of one kind, each with a value of its own | #789: every server of its test had one identity, so none showed that they shared one file and that only the last could be entered | none searched |
| 45 | `/implementa`, the bar: a program that ends with 0 | #789: a server that had gone back by itself ended with 0, and was told as updated: by the word of its session, as the pull request shows the guard alone | #818 is near: the words came before the sync (52) |
| 46 | the checklist, "Tests": each copy of a mirror | #787: a cut that loses what a disk said it had is judged on the ESP, as the other copy of a mirror hides it: a precaution, no test was fooled | none searched |
| 47 | `/implementa`, "Write and prove": a new test in a machine is run ten times, or twice | #764: the test of the desktop failed 2 times of 20, by two waits of its own | none searched |
| 49 | the checklist, "State and data": a record on more than one disk | ADR 0281, for #600: the disk that went out still said "in its format" of the disk that had the newest files | none searched |
| 50 | the checklist, "Start and storage": who used a disk, by what is on it | ADR 0281, "Critique": a first sector that does not read shows no signature, and an old superblock passes for a new one | none searched |
| 51 | `/manager-gestisci`, "Deliver": two green works tested joined; `/implementa`, "Write and prove": a program built; `flake:check` on the tip | one for each of its parts, by their cures: #811 (#735 and #746, each green alone, gave one name twice); #816 (the tests of #813 passed by hand, not in the build of Nix); #804 (a warning in #793 stopped `flake:check`) | none searched |
| 52 | the checklist, "State and data": a sentence that promises a state | #818: "is written for good" came up to 30 seconds before its links were on the disk | none searched |

## Not written

| # | Line | Why |
| --- | --- | --- |
| 12 | a retry that leaves out the step that failed | said already, "counted as done", in the line on steps cut between them |
| 17 | a step that puts one copy over another | in the checklist already, word for word |
| 43 | the two sides of a comparison are read by one command | said already, "with one thing changed", in `claude_docs/sources.md`; its second case is a machine read before it was at rest, the warm-up of `/perf-analizza` |
| 27 | a partition table is written in `udevadm lock` | dropped: one tool, held by a test and by `claude_docs/code/modules/disks/program.md` |

## Waiting: one case, or a second that is inferred

| # | Line | Its case | What is missing |
| --- | --- | --- | --- |
| 6 | a hold on a job names what holds it | design 2026-12-31 the real hosts, A2 and B11 | ADR 0251: one release age that nothing held, another class |
| 9 | a test that waits for a failure first sees it work, then proves who made it fail | design 2026-12-31 the clock, B3: an operator that never answered would pass the test | #611 is of another class, that of 29 |
| 10 | a pin that exists takes the newest release first | #523 | only its cure shows |
| 13 | what leaves Git loses its way back | ADR 0223: the only copy of a secret cut by a failed write | R33 of the study of the installer does not say that Git was the cause |
| 16 | a gain is walked as its user | design 2026-12-31 the folder kept alike, D1 and D2 | the count of ADR 0227 is inferred |
| 18 | "the same" names each file read | `1f963a9a` | the second is our own code |
| 20 | a check run apart is first seen red | `40338907`: Bash called green was not | that it read nothing is inferred; the same for #647 |
| 25 | each move of an attacker joins the stories first | #562: a thief that renews its key, leaves and comes back | no merged source says that a reader thought of it first |
| 31 | a series is read in its order before its median | #720: the first layout paid for memory never touched | its twin in `disks-server`: one cause |
| 34 | a test of a unit shows that it ran in that step | #659, by the word of its session: a switch did not start the service again, which `RemainAfterExit` held active | no source holds it; a second |
| 36 | a test framework may give what the code should give | #708, open: the driver adds a word on panics, and hid a server without ours | `dcb9eca3` handles the 300 s of the driver before they hide anything |
