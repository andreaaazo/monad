<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of changes-6, 2026-12-19

- Skill: /implementa
- Commit read: `0571be4`, with the changes of increment 1, "Colours", and of its fixes. Not part
  of it: `hosts/vader/host.nix`, `claude_docs/topics/ci/renovate.md`, `../armorer/`,
  `../.claude/`.

## Agreed

- `claude_docs/reports/reviews/2026-12-19-changes-6.md`, findings 2 to 5. Level: full, as the
  review it fixes; `/revisiona` attacks the diff after the cut below.
- The user's answer on its finding 1, "only outside `claude_docs/`", no longer holds: #136 put
  docs, ADRs and reports of `claude_docs/` under budgets of words. Its line in
  `claude_docs/README.md` is gone.

## Points

All two-way doors: a name, a sentence and docs.

| # | Done | Files | Proof |
| --- | --- | --- | --- |
| 2 | yes: "in `balanced`" | `power.md` | `TLP_PROFILE_BAT = "SAV"` (`profiles.nix`) |
| 3 | yes: "The driver of AMD cards starts with ABM off, which dims the backlight of a built-in panel at the cost of its colours" | `options.nix`, `docs/options.md` | docs check red on the old page (exit 201), green after the docs task |
| 4 | yes: `testStartsTheDriverOfAmdCardsWithAbmOffOnEveryMachine` | `modules/graphics/tests.nix` | without the import of `amd.nix`: 100/101, that test red |
| 5 | yes: the property "ABM level" from Linux 6.19, attached only below 0 | `graphics.md`, ADR 0016 | `amdgpu_dm.c:5397-5401` at `v6.19` |

### The pull request against `main`

As `2026-12-19-implementation-changes-5.md` describes it, with the four points above and
without the line of `claude_docs/README.md`.

## Mutation trial

None: no value or condition changed.

## Surface

None in this run; the pull request adds `amdgpu.abmlevel=0` to the command line of the kernel.

## Rollout

As the last report: it applies at the next start after `stable` moves and `nh os switch`.

## Checks

- On a copy at `0571be4` with the change: the fast checks exit 0; the unit tests exit 0,
  nix-unit 101/101.
- A rebase on `0125194`: one conflict, the count of `tests.md`, kept with the text of `main`
  and 101; then the unit tests exit 0, and the fast checks stop at the lint of YAML: this
  machine lacks the `uv` that #135 pinned, and `main` alone stops there too.
- `main` reached `72ac867` (#136) during the run. A rebase on it meets only that conflict.
- Only CI shows the step `abm-level-of-amdgpu` on `vader`, in `VM (hosts)`.

## Verified

The four points, the docs check, the renamed test red. Not verified: a real AMD panel (ADR
0008), the lint of YAML after the rebase.

## Way back

As the last report.

## To decide

| Question | Answer, 2026-12-19 |
| --- | --- |
| #136 bounds docs at 800 words, ADRs at 600, reports at 800, designs at 1200; `power.md` grows from 1717 to 2515, `graphics.md` from 1190 to 1565, `tests.md` from 1275 to 1530, ADRs 0013, 0014, 0016 and 0017 hold 750 to 2080 | cut the docs and the ADRs in the next `/implementa`, the rejected options into the ADRs; the reports and designs stay as written |

## Independent critique

- Level: full, because the run fixes a review at the full level.

No subagent ran: no critic at the full level, and no mutation trial, since no value or
condition changed.

## Sources

All read on 2026-12-19: the review; `CLAUDE.md` and `claude_docs/README.md` at `72ac867`;
`amdgpu_dm.c` at `v6.19`, with `gh api`; `task`, nix-unit 2.35.1.
