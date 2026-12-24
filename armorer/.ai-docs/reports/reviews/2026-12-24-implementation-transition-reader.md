<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the reader of a transition, 2026-12-24

- Skill: /implementa
- Commit: written on `3137e253`, the design on `9d786ccc`, in the worktree `.claude/worktrees/motion-token-reader`.
- Implements: `.ai-docs/reports/designs/2026-12-24-transition-reader.md`, its one increment.

## Agreed

- `internal/dtcg` reads three more types of the format, `duration`, `cubicBezier` and `transition`. A time is a number of milliseconds, and `s` is refused by name.
- Level: normal. Every door is two-way, and the change reaches only the pipeline.
- The run was started by the session `manager-sessioni-claude`, to which the user gave the answers of this work. The design and the code ship in one pull request (decided by the manager session, delegated by the user).

## Points

Every door is two-way.

| Point | State | Files |
| --- | --- | --- |
| The 20 rows of the official suite, from the purpose of each fixture | done | `internal/dtcg/testdata/dtcg-2025.10.expected.json` |
| The three types, `number`, and what sets a part | done | `internal/dtcg/`: `value.go`, `tokens.go` |
| The time, the curve, the split of `readValue`, one path for whatever has parts | done | `internal/dtcg/`: `read.go`, `resolve.go` |
| The tests | done | `internal/dtcg/`: `transition_test.go`, new; `tokens_test.go`, `read_test.go` |
| The docs | done | `.ai-docs/code/internal/dtcg.md`, `.ai-docs/topics/design/motion.md` |

"Duration", "Cubic Bézier" and "Transition" were fetched again at the pinned commit of the format: the same bytes the design read.

Where it differs from the draft of the design:

- One refusal more, a time in `"ms "`, with a space. Without it, a reader that trims the unit passed every test.
- Nothing else in `internal/`.

The proof of the tests:

| Trial, in scratch copies | Result |
| --- | --- |
| The rows alone, on the old code | 20 fixtures red, those 20 |
| The new tests, on the old code | do not build: `undefined: Transition` |
| 256 faults by program: each value, condition, message and line that the change writes | 176 seen, 76 do not build, 4 not seen |
| 40 faults: each new `case` and `if` taken away whole; the type rule and `Declared` broken for the new types | 34 seen, 6 do not build |
| 66 faults: near values, narrower and wider; each line of the tables of kinds taken away; the parts crossed | 61 seen, 1 does not build, 4 not seen; `"ms "` is among the 61 since its test |

What no test sees:

- It ends in the same answer: the return after a curve that is no list; the skip of a missing part; the path of a colour, which is never a part; a unit that is neither `ms` nor `s` refused twice.
- It waits for the first reader of `number`: the name that `number` gives to its type; whether the height of a line is taken from a token it names. Both are open points of `dtcg.md`.
- An edge nearer than the one tested, as an x of -0.0005: the tests stand at -0.001 and 1.001.

## Surface

None: no command, dependency, port, secret or permission.

## Rollout

- It takes effect at the merge. No token, no generated file and no published name changes, so the changelog has no line.
- After the merge: `gh run list --workflow ci.yml --branch main --limit 1` reads "success"; `task generate:check` from `armorer/`.
- Signal to go back: a colour of `tokens/generated/` changes with no change to a token, or a valid file of ours is refused.
- The code was laid over `worktree-canvas-tokens` at `384873c5` and `worktree-data-step-role` at `396dbe93`, which may enter first: the tests of `internal/`, `tokens/` and `cmd/` pass and the lint has 0 issues on both. The texts of the docs are joined by `/consegna`.

## Checks

- The fast checks: exit 0, on the code and on this report.
- The unit tests, `task test:unit`: exit 0, eight packages.
- The title `feat(armorer): read the times and the curves of a motion`: accepted by `task lint:title`.
- Only CI shows: the root `task test:unit`, with every module in it.

## Verified

- G1, the signed motion tokens resolve: laid over the tokens of today, 24 views, 384 values, 0 differences from a table written by hand from `motion.md`. The old reader refuses them: `Unsupported in primitive.tokens.json at primitive.curve: cubicBezier`.
- G2, each fault for its own reason: 72 of the 147 invalid fixtures end on their own fault, and 25 of the 103 valid ones are read. Of 20,000 random tokens of the three types 7,751 are taken, every one by the official schema too.
- G3, no type stands for another: 14 cases, and each of the three types exempted from the rule is seen.
- G4, nothing else changes: 30,000 random tokens of the types read before, whole and broken, given to the old reader and to the new one: 0 answers differ, in value, kind, path or detail. 9,743 were taken. The two generated files keep their bytes.
- What the old reader refused and the new one takes: the three types, and an alias to one of them. Nothing the old one refused for a fault is taken.
- Figma: Brand Foundations and Color Specification were read in this session, before the design. The connection does not give the title of the file, so it was recognised by the IDs of its pages, the same as in `.ai-docs/topics/design.md`.

Not verified:

- Two resolutions of one document at the same time, as before.

## Way back

- Revert the commit, while the motion tokens are not in `tokens/` and nothing reads `Transition`, `Duration` or `CubicBezier`.

## Independent critique

- Level: normal, because every door is two-way and the change reaches only the pipeline.
- Critic: `.claude/agents/critic.md`.
- Count: 2 findings: 2 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 115,473 tokens, 3 minutes.

### Brief

Word for word in `.ai-docs/reports/reviews/2026-12-24-implementation-transition-reader/critique.md`.

### Reply

Word for word in the same file.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: "Open points" of `dtcg.md` names the two checks, and gives no count | rerun: without the guard on a missing `value`, and without the JSON type of the height of a line, the tests of `internal/dtcg` pass | minor |
| 2 | Accepted: `dtcg.md` says what the next type with parts takes, and what happens when its case in `setPart` is forgotten | rerun: with the case of the transition taken away, a transition written in place resolves to zeros, with no refusal. The tests of today see it, by the whole value | minor |

### Rebuttal

None: no finding was rejected.

## Sources

All read on 2026-12-24.

- The design, its draft `source/transition.diff`, and ADRs 0023, 0059 and 0060; `.ai-docs/principles.md`, the checklist of `/revisiona`, `.ai-docs/critique.md`.
- Design Tokens Community Group, format 2025.10: `types.md` and `composite-types.md` of `design-tokens/community-group` at `882ebd6716abef9a46d8ef5fb12e82009d6cee2e`, as raw files with `curl`. The official suite and the official schema, as the repository holds them.
- The signed motion tokens: `.ai-docs/reports/systems/2026-12-24-motion-foundations-2/source/tokens/`, with the curves of `2026-12-24-motion-foundations`.
- CSS Transitions 1, of 2026-01-08, as the design read it.
- Go 1.27.5, golangci-lint 2.16.0, mise and Task, the pinned tools of the repository. Python 3 with `jsonschema` 4.19.2, for the comparison with the schema.
