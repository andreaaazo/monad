<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0079. Every skill holds the bar of the role it names: doors, a scale of gravity, proven tests and a review of its own diff

- Status: Superseded by 0088
- Date: 2026-12-16
- Area: `claude_docs`
- Decided by: Claude, approved by user

## Context

The user asked that the skills act as the best engineers in their field, and apply the
code as their own. They had a role in one line, and a strong method for sources and
evidence (ADRs 0065 and 0067). But what they looked for was mostly the rules of the repo,
not how NixOS fails on a machine. `/implementa` handed over tests it had never seen
fail, the gravity of a finding of `/revisiona` had no criteria, and the analyses ran at
the effort of the session.

## Decision

- The bar of a review of monados lives in `.claude/skills/revisiona/checklist.md`, a
  file of the skill whose role owns it, read only when a skill opens it: the doors and
  the blast radius, the scale of gravity and how sure a finding is, and how NixOS fails:
  the module system, state and impermanence, boot and disks, services, security, the
  closure, the tests. Each fact names its source in the pinned nixpkgs. `/revisiona`
  walks it whole, `/progetta` designs so that it finds nothing, and `/implementa`
  reviews its own diff with it.
- Two-way and one-way doors: a generation brings back the system, never the data or the
  disk. A one-way change needs a migration plan, a backup, a test in monadOS before
  `stable`, and the approval of the user on that point; without them it is blocking.
- `/progetta` writes its non-goals and its doors and blast radius, and every one-way
  door goes to "To decide".
- `/revisiona` reviews a path, a slice, a pull request, a branch or the uncommitted
  changes. A change to `flake.lock` is read as `claude_docs/sources.md` says in
  "Two revisions of an input".
- `/implementa` and `/devops-implementa` own what they write: the smallest complete
  change; every new test or check seen to fail without the change, in a scratch copy
  and with `task test:unit` or the check alone; a review of their own diff before the
  report; and for each setting of GitHub left to the user, the GET that proves it.
- The analyses (`/progetta`, `/revisiona`, `/devops-analizza`, `/security-analizza`,
  `/sre-indaga`) set `effort: xhigh`, and take the date and the commit of `HEAD` from
  the shell before they start (`!` in the skill). Both are documented on
  `code.claude.com/docs/en/skills`, read on 2026-12-16.
- Details: `claude_docs/README.md`.

## Rejected

| Option | Why not |
| --- | --- |
| A stronger persona in words, such as "the best in the world" | words do not change what a skill checks; a bar, a proof and a review do |
| The checklist in `claude_docs/` | it is how a role judges, not a fact of a path of monados; in the folder of its skill it is read only when a skill opens it |
| A copy of the checklist in each skill | the copies would drift apart (principle 9) |
| `effort: max` | the costliest level, kept for when the user asks for it |
| A hook or a permission that enforces the bar | not wanted by the user (ADR 0061) |
| Proving on the PC the tests that run in a virtual machine | long tests run in CI only (the user decided) |

## Consequences

- An analysis costs more time and tokens per run.
- `/implementa` runs `task test:unit` once more in a scratch copy for each test it proves.
- A change to the checklist changes how three skills work at once.
