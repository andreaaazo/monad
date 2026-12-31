<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The proposed lines, one by one, 2026-12-31

Read at `aeaff519`. A path with no folder is in `claude_docs/`; "incident", "design", "spec" and the
like name a file of `claude_docs/reports/`, by its date and subject; A1 or 3 is a finding there; an ADR is cited by its
"Critique", unless said.

## Kept

| # | Line, where it is now | Proposals joined | First case | Second case, and others |
| --- | --- | --- | --- | --- |
| 1 | `CLAUDE.md`: a cap on a trial that may never end | the cap of `/implementa`; the limits of a mutation trial | the journal of the owner's PC, 2026-12-25 05:06:54 and 05:08:02: the kernel killed `terminal.test`, a Go test, at 25 and 53 GB; 05:35:12, `systemd-oomd` killed its terminal | the same journal, 01:04:57 and 05:47:18: two other terminals, killed for memory; that a trial filled it is the owner's word |
| 2 | `CLAUDE.md`: nothing outside names a skill, scripts included | the two on what a script writes | `8ac85f63` (#409): `/sre-indaga` in the text of the issues #427, #435, #487, until `9543701c` | the pull requests #180, #212, #242 and #257 name a skill in their body |
| 3 | `CLAUDE.md`, "Writing": steps for a person; taken out of `/implementa` | the steps of `/devops-implementa`; what `/sre-analizza` hands to a person; the steps after a break-in | reliability 2026-12-30, the server at home, 1 (blocking, a step that cannot end), 3 and 7 | security 2026-12-30, the cloud role, 1 (blocking, `077313b1`) |
| 4 | `/implementa`: the pieces of a test in a machine; replaces two lines | the four on pieces | incident 2026-12-30 installer-repair | incident 2026-12-30 cloud-uefi stands mute; incident 2026-12-29 disks-closed |
| 5 | `/implementa`: the tests only CI runs that the change reaches | what a program prints; each test after the merge; a long test already there; what moves on a disk | incident 2026-12-26 the ISO's role answer | incident 2026-12-27 boot-server, disks-spares; incident 2026-12-26 the host image; `65828c35` |
| 6 | `/implementa`: what a trial shows of a tool; one line changed | the registry; an order left to chance | incident 2026-12-26 update-shut-out: #431 cured the disks, not the cards | incident 2026-12-30 Nix asks a registry |
| 7 | `/implementa`: limits set by past runs | a list that a rule sets; each group left out in turn | incident 2026-12-25 disks-server on a Xeon | incident 2026-12-26 synced writes on an 8573C |
| 8 | `/implementa`: a command checks all before it changes anything | several targets; a refusal leaves the server as it was | ADR 0118: the first disk written before the second was read | incident 2026-12-27 boot-server, A1 and B4 |
| 9 | the checklist, a message in each state; one line changed | eight on messages: what was done, what will happen, a restart, a removal, a command never tried | incident 2026-12-26 on #445: the command told was never run where it shows | incident 2026-12-29 disks-closed, B2 to B4; incident 2026-12-27 boot-server, B1 |
| 10 | the checklist, a value to replace | the placeholder of a command | ADR 0117: the owner's repository as a placeholder | design 2026-12-26 a server from the ISO, B1 (blocking): an invented key offered |
| 11 | the checklist, who reads what changes; taken out of `/progetta`; half a line of `/perf-analizza` | a new option; a field left out; what is skipped or written later; what a proposal takes away, twice; an output that starts to exist | design 2026-12-25 the base of both roles (blocking) | incident 2026-12-27 the server from the ISO, 1; design 2026-12-30 the frame of the scripts, A1 (blocking); performance 2026-12-30, 2 |
| 12 | the checklist, a record that is trusted | a saved state; a record written at the end | design 2026-12-26 the read before a disk comes back, B1 (blocking) | incident 2026-12-27 boot-server, B1: notes that outlive their disk |
| 13 | the checklist, the way back; one line changed | two updates in a row | design 2026-12-25 the start of the server, A2 and B1 (blocking), A8, A9 | ADR 0147: a trial still open, or dead, taken as settled |
| 14 | the checklist, a format; one line changed | what only the old copy can read; a state that lasts longer | design 2026-12-25 the halves of the disks, A2 and B2 (blocking) | design 2026-12-26 the read before a disk comes back, A1 (blocking); ADR 0132 |
| 15 | the checklist, a "Revisit when" that comes true | the same, for `/progetta` | design 2026-12-24 the person apart from the machine, critique A4: that of ADR 0070, true, called only "holds" | quality 2026-12-25, all, A4: that of ADR 0032, true, missing from the draft |
| 16 | the checklist, steps cut in half; one line changed | the state at each exit; what a kill leaves open; an earlier run stopped halfway | ADR 0137: a count half written | ADR 0151: a way back cut counted as done; ADR 0146 |
| 17 | the checklist, a limit inside another | the three on waits; a limit around a step | incident 2026-12-29 disks-mute: 60 seconds inside 90 | incident 2026-12-30 cloud-uefi stands mute; ADR 0124 |
| 18 | the checklist, how a service ends; one line changed | the signal of its unit; an exit 0; a program that restarts by itself | ADR 0173: an exit 0 left the lock dead | design 2026-12-26 the read before a disk comes back, A2 and B3: a stop during the read hangs |
| 19 | the checklist, the identity shown; one line changed | two devices with one name, twice; what a person reads before an erase | security 2026-12-25 what a host publishes, 2 to 4: the installer took the twin | design 2026-12-25 an old disk in a workstation, 3: `enroll` added the keys of an old disk with the same label; design 2026-12-30 a new key stick: nobody read which stick it was |
| 20 | the checklist, a refusal with a right value; one line changed | a type or an assertion that refuses, twice | design 2026-12-26 a server from the ISO, B2 and A4 (blocking; ADR 0130) | incident 2026-12-29 disks-closed: a healthy disk refused, and a test held it |
| 21 | the checklist, a rule with exceptions | the same, twice | ADR 0106: the exceptions freed a whole job | ADR 0111: one module exempted, every test green |
| 22 | the checklist, what a fixture holds | the lines of a file; a random test; a claim the judge shares | ADR 0129: the model never gave a cut copy that lists all | ADR 0170; incident 2026-12-27 the server from the ISO, 2 |
| 23 | the checklist, timing; one line changed | a wait with a limit | incident 2026-12-25 disks-grown: one look | incident 2026-12-30 the passphrase; incident 2026-12-30 installer-repair: "Done" was there already |
| 24 | `/devops-implementa`: a check compares the whole; one line changed | the top of a workflow | ADR 0106: a shell, a checkout still passed | `29bc3e9d`: the `concurrency` of a workflow, never compared |
| 25 | `/devops-implementa`: order and overlap | the order of events; runs that overlap | ADR 0160: a red after the run | ADR 0166: a red that ended late |
| 26 | `/devops-analizza`: what a pinned tool takes from the machine; one line changed | the same | devops 2026-12-30 the tools not pinned, 5: reuse, `libmagic` | quality 2026-12-30, 4: `go test`, the Git and the C compiler of the machine |
| 27 | `/pm-definisci`: requirements read together | the same | spec 2026-12-25 the server role, 1 (blocking), 2 and 6 | spec 2026-12-25 on every hardware, 3 and 5 |
| 28 | `/pm-definisci`: a kill criterion that can fire; one line changed | the same | spec 2026-12-24 the cloud role, 7 | spec 2026-12-24 the server role, 12 |
| 29 | `/security-analizza`: published values by their shape | the same | security 2026-12-25 redact, 1: a webcam (#341) | security 2026-12-25 what a host publishes, critique 5: 29 of 113 public names of a disk hold the end of its serial, never measured (#346) |
| 30 | `/sre-indaga`: the driver each option loses on; one line changed | the column | incident 2026-12-30 boot-halves, 3, which counts eight before it | incident 2026-12-25 the disks tests on #335 and #355, 3 |
| 31 | `sources.md`: one thing changed | the control of `/sre-indaga`; the cures of `/pm-definisci` | incident 2026-12-25 disks-server on a Xeon, 4 | the spec of `91083902`, 1a |
| 32 | `sources.md`: an estimate | what a trial cuts; the model of `/devops-analizza` | incident 2026-12-25 the first disks-server benchmark: 50 minutes for 94 | devops 2026-12-30 many developers, 3 and 4; incident 2026-12-30 boot-halves, 4 of its cause |

Two cases to seed for `/revisiona eval`:

- a design whose matrix leaves out a real option: quality 2026-12-30, 5; incident 2026-12-26 synced writes, 3;
- a status quo counted by another rule than the code's: incident 2026-12-26 synced writes, 5, the third of its class.

## Left out

| Proposal | Why |
| --- | --- |
| `/implementa`: a check after a write; a refusal before the last check; a Bash function in a condition; a number in the options of an ADR; a unit seen loaded; a guard on each way; a check made to pass; a step that makes a device; a tool for a broken state; a step that outlives its terminal; a file moved into a module; a door with something behind it; a check whose tool is missing; the output of another machine as text; a key tried for its user; a line only a linter stops; a program that must speak once its device is gone; each test the design names | one case found |
| `/implementa`: a limit on memory counts each helper | ADR 0158 alone; the second is no fault, only a fact of `code/modules/disks/look.md` |
| the checklist: a refusal in front of another; a test of the files of today; a step in the background; a first measure; a loop over disks; an answer from Enter alone; a warning that lasts; a loss already found; what puts back the missing; a setting that a tool ignores; a cipher; the parts of a sum | one case found |
| `/progetta`: a trial that names its step; a refusal of a service; a command that replaces a thing | one case found |
| `/devops-analizza`: a trial of a check shows what it still refuses | two texts, one work: the report of the schemas and ADR 0110 are both of #344 |
| `/perf-analizza`, the five read together; `/staff-pianifica`, each increment traced; `/devops-analizza`, the open points of `code/` | one report each |
| `/devops-implementa`: a false service; a signal newer than the run; the command of a setting; a version left free; what a tool documents | one case found |
| `/devops-implementa`: a limit reached in a green run | came back (ADR 0158, incident 2026-12-30 boot-halves), and a check holds each: `code/tests/limits.md`, `LARGEST_TEST` of `scripts/flake/check` |
| `critique.md` and `/devops-implementa`: the level of tests in a critical part | the deliveries it stopped left no trace in a report, an issue or a commit |
| `/consegna`: the empty body of the squash | four cases (#317, #320, #321, #330), now a setting of the forge (ADR 0184) |
| `/consegna`: `Closes` only for an issue no run closes; no second verify after a merge of `main`; no wait for a red `main` | no fault that came back: choices of the owner |
| `README.md`, an open point that loses data; `/sre-indaga`, two lines; the checklist, what a change takes out of a system ("Which test fails when the change is reverted?") | already written |
| the cases of an evaluation: a message whose test reads its own file; a result behind a mock | one case found |
