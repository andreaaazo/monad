<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Study: the skills as roles, the principles, and the order of `claude_docs/`

- Date: 2026-12-16
- Commit of `HEAD`: `19916448e16f5be2d4a5f736c0fc0001f534c942`, with the uncommitted
  changes of that day.
- Asked by the user: do the skills act as the best engineers of a large company; which
  roles are missing; are the principles enough; how can `claude_docs/` be kept in order
  as the ADRs grow, and keep the analyses worth keeping.
- Led to: ADRs 0085, 0086, 0087 and 0088.

## 1. The skills against the roles of a large company

| Gap, as found | Why it mattered | Answer |
| --- | --- | --- |
| A role in one line, "the best in its field", and no bar | words do not change what a skill checks | a bar per role: the checklist of `/revisiona`, proofs, a self-review (ADR 0088) |
| The checks were the rules of the repo, not how NixOS fails | a review passed what breaks a machine: `if` on `config` (infinite recursion), a path out of the persistence, a secret in the store | the checklist, each fact with its line in the pinned nixpkgs |
| `/implementa` handed over tests it had never seen fail | a test that cannot fail proves nothing | every new test seen to fail in a scratch copy |
| No scale for the gravity of a finding | "important" meant what the reviewer felt | blocking, important, minor, and verified, reproduced or inferred |
| No idea of a one-way door | a generation brings back the system, never the disk | doors and blast radius; now principle 17 |
| No design review | the design went straight to code | `/revisiona` reviews a design report |
| `/consegna` had no role | the pull request did not say how it was tested or how to go back | release engineer |
| No role for the machines' security, none for a failure | `README.md` asks for Private, Protected, Secure; CI was red 2 times in 156 runs, the machines are the risk | `/security-analizza`, `/sre-indaga` |
| `/devops-analizza` had no numbers | its level 4, "measured", could not be reached | `metrics.md`, tried on 2026-12-16: CI on a pull request p50 2 min, p90 3 min; monadOS p50 44 min |
| A skill missed a fault and stayed the same | the next run misses it again | a skill learns what it missed |

- Roles rejected: product manager, separate QA, architect apart from `/progetta`, release
  manager, technical writer, FinOps; a performance engineer waits for "Tailored Build".
  The reasons are in ADR 0088.
- What no change can give: a skill is tested only by running it. None had run on
  2026-12-16.

## 2. The principles

- Fifteen principles judge the code well, but three duties of the characteristics of
  `README.md` had no principle: Secure and Private (only a line of principle 5),
  reversibility (now only in the checklist of a skill), and measurement (benchmarks
  exist, but no rule asked a setting for speed to name one).
- Three facts of the code lived in the principles and would go stale there: the slices
  that use the options of others (principle 1), `config.warnings` of today (principle
  15), and the install of mise in CI (principle 14).
- Rejected: a principle for each characteristic of `README.md` (they are already the
  bar, the principles say how to meet them); a principle on observability (the machines
  have no fleet; `/sre-indaga` covers a failure); "simplicity" (principle 10 holds it).

## 3. The order of `claude_docs/`

Measured on 2026-12-16:

| What | Value |
| --- | --- |
| ADRs | 84 in 7 days, 77 in force, 3375 lines, about 40 lines each |
| ADRs of the area `claude_docs` | 19, the largest area; `ci` 8, `release` 6 |
| `claude_docs/README.md` | 295 lines, 5 under its limit: rules, three templates and the Checks as Bash to copy |
| The skills | 1243 lines of `SKILL.md`, with no doc of their own |

- The ADRs grew because each choice got one, even when it had no real alternative or
  was cheap to undo: the area `claude_docs` grew by one ADR for each turn that changed a
  skill. A reader of an area read the history of the area, superseded ADRs included.
- The skills had no doc: their flow and their boundaries were in ten ADRs and in
  `CLAUDE.md`.
- An analysis asked in a conversation, outside the skills, was lost when the session
  ended, or was copied into the Context of an ADR.

| Change | Why |
| --- | --- |
| An ADR only with real alternatives, and a choice of the user or costly to undo | most of the growth came from choices that a doc holds as well |
| The ADRs of `claude_docs` merged into four by subject, each superseding the old ones | a reader reads 4 ADRs, not 19 |
| `claude_docs/checks --decisions AREA` lists only the ADRs in force | the superseded ones are history, read only when asked |
| `claude_docs/skills.md` | the skills get a doc, as every path does |
| `reports/studies/` | an analysis outside a skill is kept when the user asks or when it leads to an ADR, which then links it and stays short |
| `claude_docs/checks` as a script, the templates as files | the README falls from 295 to 176 lines of rules; the checks run as one command, and the Bash linters of `task check` read the script |
| `claude_docs/checks --open-points` | the open points stay in the docs of their paths, and are listed in one command, with no second list to keep |

- Rejected: archiving the superseded ADRs in a folder (an ADR never moves, ADR 0068
  then 0086); one register per year now (the register has 102 lines, under its 300); a
  backlog file of open points (a second place for each fact, principle 9); a check of
  `claude_docs/` in `task check` (not wanted by the user).
