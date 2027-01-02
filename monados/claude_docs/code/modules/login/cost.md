<!--
SPDX-FileCopyrightText: 2027 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# What the greetings cost a login

`ssh HOST true`, warm, in CI (EPYC 9V74, run 53150602790, one pair, medians):

| Server | With its greetings | With none |
| --- | --- | --- |
| at home, three | 241 to 247 ms | 129 to 134 ms |
| in the cloud, two | 67 ms more than with none | |

- They stay as they are: a person types a login, and the visit of a PC, which came every ten minutes, runs none of them
  (`claude_docs/code/modules/folder/visit.md`).
- Rejected: one Go program for the three. It would save 80 ms at home, and join what five slices own, each its line.

## Open points

- Not measured under load, nor on a real server.
- In the cloud the line of the disk (`health/disk.md`) starts two programs, `realpath` and `basename`, at each login: some 6 ms idle and 20
  under a build, read from two comparisons, not isolated. To try: `-ef` of Bash on each device of `/sys/fs/btrfs`, which starts none.
