<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the change mark role, fixes, 2026-12-24

- Skill: /implementa
- Commit: written on `db9046b`, in the worktree `.claude/worktrees/change-mark-role`.
- Answers: `.ai-docs/reports/reviews/2026-12-24-change-mark-role.md`, "ready with fixes", findings 1 and 2.

## Agreed

- Findings 1 and 2 of that review, with its `source/fix.patch`. Finding 3 waits for the dialog, as the user decided.
- Level: full, because a run that fixes the findings of a review has at least its level.

A name *stands* when the changelog says that a product can use it: it was added, and not removed since.

## Points

| Point | State | Door | Proof |
| --- | --- | --- | --- |
| Finding 1: a changelog that changes a name already removed is refused | done | two-way | the fault passed on `1cc9e61`, and now fails `TestChangelogSpeaksOfNamesThatStand` |
| Finding 2: only "Added" and "Removed" make a name stand | done | two-way | structure out of "Added" and under "Fixed" or "Deprecated" passed, and now fails two tests |
| "The changelog" in `.ai-docs/code/tokens.md` | done | two-way | each sentence tried with a changelog, by the trial or by the author |

Files: `tokens/tokens_test.go` and `.ai-docs/code/tokens.md`. No token, no value and no generated file changes. No new decision, so no new ADR.

**The old check and the new one, on the same changelogs.** `source/compare.py` writes every changelog of one to three releases that names one role under up to two headings, "no heading" among them, and asks each version whether it refuses it, with the name a role and not. `source/compare.txt` holds what it said, on 67,642 questions:

| Refused by | and not by | Questions |
| --- | --- | --- |
| `d33ba74`, before this work | `1cc9e61` | 360: finding 1 |
| `d33ba74` | now | 0 |
| `1cc9e61` | now | 0 |
| what the doc says, written apart in Python | now, or the other way round | 0 |

It runs with a copy of `armorer/` at each version, and an empty folder:

```sh
/usr/bin/python3 -I compare.py <at d33ba74> <at 1cc9e61> <now> <an empty folder>
```

Where it differs from what was agreed:

- **The changelog in the test is larger than in the patch.** The wrong names come first and last, in an order that no sort gives; and it holds the three cases that the trial found missing.
- **The words of the doc are not those of the review.** "None removed it since" could be read as "until today", so it says "it already stood". The doc also names what the tests read, and what they let pass.

## Mutation trial

A subagent, on its own copy: six faults of its own, and each changed sentence of the doc.

| # | Fault | First result | Now |
| --- | --- | --- | --- |
| M1 | a name removed and changed in one release is refused | survived | caught, `TestChangelogSpeaksOfNamesThatStand` |
| M2 | "Changed" and "Deprecated" skipped, and no other heading | survived | caught, the same test |
| M3 | the text before the first release not read | survived | caught, the same test |
| M4 | structure taken out of "Added" | caught, two tests | caught |
| M5 | a primitive under "Changed" | survived | no test: the doc says so |
| M6 | a property that does not exist under "Changed" | survived | no test: the doc says what the tests read |

The faults of the author, beside it:

- The 16 of the review that this version can hold, run again with its script: 15 refused. The one that passes is a name removed and changed in one release, which the doc leaves to the review.
- 29 more, those of the trial but M4 among them: `source/faults.py`, with what it said in `source/faults.txt`. 22 are refused, one of them by `go vet` before any test runs. The seven that pass:
  - in the changelog, five that the doc now names: a name removed that no release added, a name with no backticks, M5, M6, and a role that is only in the words of another line;
  - in the test itself, two: it allows one wrong name, or does not read the real file. They are faults of the test, not of what it holds, and no test holds a test.
- The words of the messages are held by no test.

## Surface

None.

## Rollout

- By the merge. Nothing that a product reads changes.
- The check of the owner, in `armorer/`: `task test:unit` passes.
- Signal to go back: that test red on a changelog that is right.

## Checks

- The fast checks: exit 0, on the whole repository.
- The unit tests, `task test:unit`: exit 0, eight packages, the browser included.
- Only CI shows: the browser on the runner, and the root `task test:unit` with every module in it.

## Verified

- `slices.Backward`, `strings.Split` and `maps.Copy` are in the standard library of Go 1.27.5, as pinned: the code builds, and golangci-lint has nothing to say.
- `CHANGELOG.md` as it is passes, and so do a role changed and a role deprecated in a release after its addition.

Not verified:

- A real second release: there is one today. The later ones are those of the seeded changelogs.

## Way back

- Revert the commit: the tests of `1cc9e61` come back, with their fault.

## Independent critique

- Level: full, because the review it answers was.
- Critic: none in this run: at the full level the critics are those of `/revisiona`, and a run that makes the fixes of a review "ready with fixes" asks no new one (ADR 0016).
- Trials: one mutation trial, 6 faults: 5 survived. Of these, 3 accepted and now caught, 2 rejected as faults of this change, with their limit written in the doc. 3 remarks on the doc, all accepted. Cost: 77,105 tokens, 2.5 minutes.
- The brief and the reply, word for word but for the paths of the machine: `.ai-docs/reports/reviews/2026-12-24-implementation-change-mark-role-2/critique.md`.

### Verdicts

The reply gives no gravity; the one here is the author's.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M1 | Accepted, important, fixed | run again: survived, then caught | `held:` `.claude/skills/implementa/SKILL.md`: "Replace each with a near one too, narrower and wider". The next rung is a test: the new case |
| M2 | Accepted, important, fixed | the same. The author had tried "Changed" alone, and not the two together | `held:` the same file: an input of each kind. The next rung is a test: "Fixed" in the changelog of the test |
| M3 | Accepted, important, fixed | the same | `held:` the same file: "change or delete alone each value". The next rung is a test: the new case |
| M5 | Rejected, minor | it passes at `d33ba74` too, and neither finding asks for it. The doc now says that the review holds it | |
| M6 | Rejected, minor | the same | |
| Sentence 3 | Accepted, minor, fixed | run again: structure in the words of the line of the primitives passes. The doc names it | |
| Sentence 4 | Accepted, minor, fixed | "since" had two readings | |
| Sentence 5 | Accepted, minor, fixed | run again: a removed name that no release added passes. The doc names it | |

### Rebuttal

None: nothing of gravity blocking or important was rejected.

## Sources

Read on 2026-12-24:

- The review, its patch and its faults; `tokens/tokens_test.go` at `d33ba74`, at `1cc9e61` and now; `CHANGELOG.md`; the principles, the checklist and `.ai-docs/code/tokens.md`.
- The Figma file was read earlier in this session, for the first implementation, and not again: this change holds no colour, word or form of the brand.
- Tools: Go 1.27.5, Chrome headless shell 159.0.8154.112 and golangci-lint 2.16.0, as pinned; Python of the machine for the faults and the comparison.
