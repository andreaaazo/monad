<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the DTCG mechanism, increment 3, 2026-12-22

- Skill: /implementa
- Commit: read at `673141a`, the default branch; written in the worktree `.claude/worktrees/dtcg-reader`.
- Implements: `.ai-docs/reports/designs/2026-12-21-dtcg-mechanism.md`, increment 3, with findings 2 to 8, 13 to 15 and 20 to 23 of its review, `.ai-docs/reports/reviews/2026-12-22-design-dtcg-mechanism.md`, "ready with fixes".

## Agreed

- Increment 3: Armorer becomes a Go module, wired in the root, with the reader of its tokens in `internal/dtcg/`, proven by the official test suite and by fixtures of our own. No token of Armorer enters.
- The findings of the review that belong to it.
- Level: full. A run that makes the fixes of a review has at least the level of that review (`.ai-docs/critique.md`), and this one opens a one-way door.

## Points

| Point | State | Files | Door |
| --- | --- | --- | --- |
| The module and its tasks | done | `go.mod`, `mise.toml`, `mise.lock`, `Taskfile.yml`, `scripts/` | two-way |
| The reader (Choices 1 to 4) | done | `internal/dtcg/*.go` | two-way |
| The official suite, and how each fixture must end (Choice 5) | done | `internal/dtcg/testdata/`, `../REUSE.toml`, `../LICENSES/LicenseRef-W3C-BSD-3-Clause.txt` | **one-way** |
| The wiring (Choice 8) | done | `../Taskfile.yml`, `../mise.toml`, `../.github/renovate.json`, `../.github/workflows/renovate.yml`, `../tools/checks/scripts/json/{fmt,lint}`, `../tools/commits/config/commitlint.config.mjs`, `../CONTRIBUTING.md`, `../README.md` | two-way |
| The docs | done | `CLAUDE.md`, `AGENTS.md`, `.ai-docs/overview.md`, `sources.md`, `topics/design.md`, `code/internal/dtcg.md`, `code/scripts.md`, the "Details" of ADR 0023; `../monados/claude_docs/topics/ci/{checks,renovate}.md` | two-way |

**The one-way door:** 253 files of others in a public repository. The user approved it twice (ADR 0023). Its plan was followed: the bytes at the pinned commit, the digest and the git tree equal to the published ones, the licence read at its origin, `reuse lint` green. Nothing is public until the push.

The findings:

| # | What it asked | How it is met |
| --- | --- | --- |
| 2 | a revert keeps the scope `armorer` | for the body of the pull request: "Way back" |
| 3 | only a context overrides | a set after a modifier, and a set or modifier the order does not name, are `Unsupported` |
| 4 | a name listed twice in the order | `DuplicateName`, also for a set and a modifier that share it |
| 5 | an alias resolves after the merge, and may name an alias | the fixture of the finding |
| 6 | a fixture of ours for each rule the suite masks | one fault each, in OKLCH, with files as sources; `code/internal/dtcg.md` says what an edited row can hide |
| 7 | the three refusals of the inputs | one fixture each, an empty context, and a default taken beside a given input |
| 8 | a `null` is refused | `MemberType` in the document, the groups, the tokens and the values; ignored inside `$defs` |
| 13 | an empty context name; a file that is a token; an alias with no type | `InvalidName` twice; the alias is read |
| 14 | valid references are not faults | `Unsupported`, with the feature; `Escape` for paths only |
| 15 | an unknown `$` member of a token | `UnknownMember`, in the row of its fixture too |
| 20 | "none is built yet" | rewritten in `CLAUDE.md` and `AGENTS.md` |
| 21 | the order of the reverts | "Way back" |
| 22 | the holder of the suite | "Contributors to the Design Tokens Community Group" |
| 23 | rules of the replaced design | the two addresses of `$schema`, accepted when absent; a path judged before it opens; `go.mod` with no dependency |

Where it differs from the design, or goes past its letter:

- **Eleven Go settings, not the five or eight it names:** ADR 0027 came after it. The lint of the repository asks for them.
- **`loadFrom`, not `load`:** the lint refuses a `load` beside `Load`.
- **`alpha` and `hex` are refused by name whatever they hold,** a malformed one too: the reader does not judge a member it lacks. The counts are those of the design.
- **`MissingType` comes after the unsupported members,** since a type can come through `$extends` or a `$ref`.
- **`Escape` comes after what is unsupported.** The design lists it with the files, its fourth pass.
- **A `$ref` is read as a URI:** `%2e%2e/` is `../`, and a query is an address.
- **An empty name of a token, and a `$root` that is a group,** are `InvalidName`; a chroma no float holds is `Range`; an empty group over a token is `TokenAndGroup`.
- **The exclusion in `json/lint` fails nothing today:** without it Biome still accepts the suite. It was agreed beside the one in `json/fmt`, which does fail, and it holds when a rule of Biome is added.

The proof of the tests: 31 of them, 425 with their cases, in 0.02 s.

- Each was seen red: on an empty implementation, all but the one of the absent folder; that one with its rule deleted.
- One rule at a time was deleted or changed in a scratch copy: 84 faults, 84 caught. They include the faults of the trial.
- The tests reach every statement but one, the folder that fails to close.
- **The suite:** 2 valid fixtures accepted and 101 `Unsupported`; 39 invalid ones refused for their own fault (25 of the format, 14 of the resolver) and 108 as `Unsupported`; none accepted: the counts of the design. A row deleted, added or changed, and one byte added to a fixture, each turn it red.
- **The signed tokens,** in scratch, since they enter later: the 12 combinations of theme and context, 65 tokens and 30 roles, equal in value and alias to the output of the JavaScript tool kept beside them; and equal when the 22 neutrals move to a second file of the same set, as the engine will do.

The proof of the wiring, each line deleted in a scratch copy:

| Deleted | Result |
| --- | --- |
| `armorer` in `config_roots` | `docs:check`: 65 |
| the root call to `armorer:lock:check` | `docs:check`: 65 |
| Renovate's command | `docs:check`: 65 |
| the scope | `lint:title`: 3 |
| the annotation of `../REUSE.toml` | the licensing lint: 1 |
| the exclusion in `json/fmt` | `json/fmt --check`: 1 |
| the exclusion in `json/lint` | 0: said above |

## Mutation trial

A subagent, on its own copy. Each survivor was run again here on the package as it read it: all five survived.

| # | Fault | First result | Verdict | Now |
| --- | --- | --- | --- | --- |
| M1 | a text keeps its JSON escapes | survived | accepted: no fixture had one | caught, `TestLoadReadsTokens` |
| M2 | the error names the file of the first alias, not of the broken one | survived | accepted: both were in one file | caught, `TestResolveRefusesAliasWithNoTarget` |
| M3 | the error loses the folder of the file | survived | accepted: only the success was tested | caught, `TestLoadReadsFilesFromTheFolderOfTheDocument` |
| M4 | two inputs share one list of files | survived | accepted: wrong colours, though only for parallel callers | caught, `TestChooseSharesNothingBetweenTwoInputs` |
| M5 | a cycle that returns to the first token never ends | caught, by the suite alone | accepted: a fixture of ours | caught, `TestResolveRefusesCycle` |
| M6 | the spaces inside braces are dropped | survived | accepted: a rule of the design with no test | caught, `TestResolveRefusesAliasWithNoTarget` |

It also read the package as it was, and found two faults, each fixed after its test was seen red:

- **S1. A malformed reference in the order was accepted.** `"//"` or `"?"` gave a modifier with no name. It is `InvalidReference` now.
- **S2. A `$ref` as a value with no type** was blamed as `MissingType`. A reference takes the type of its target (Format, 5.2.2), so the file may be valid: it is `Unsupported` now.

Two more were left as they are:

- **S3.** `base.json?` and `base.json/` are read as `base.json`. The file they name is the one read; written in `code/internal/dtcg.md`.
- **S4.** A lightness of `-0` is accepted: its value is zero, inside the range.

## Surface

| System | Entry | Need | Threat | Test |
| --- | --- | --- | --- | --- |
| the reader | the files a document names | the token source | a path or a link that leaves the folder | `Escape`, `os.Root`, and a real link in a test, with its control |
| Renovate | one command more, the relock of `armorer` | the lock of the module | a command wider than its need | the pattern accepts `armorer`, and refuses `assets` and `armorer/x` (tried); the maps check |
| the repository | 253 files of others | conformance | none: data, never run | the digest, `reuse lint` |

No dependency, port, secret or permission is added.

## Rollout

- It takes effect at the merge to the default branch. Nothing is deployed, and nothing uses the reader yet.
- The key of the tools' cache in CI holds each `mise.toml` (`../scripts/ci/cache-key`), so the first run after the merge fills it again, once.
- After the merge: `gh run list --workflow ci.yml --branch main --limit 1` reads "success" (the command was run here), and `task test:unit` in `armorer/` passes.
- The first update of Go by Renovate must change `mise.lock` here too.
- Roll back when a task of Armorer is red on the default branch, or Renovate reports an artifact error on `armorer/mise.lock`.

## Checks

- The fast checks: exit 0, 45 s beside the three below.
- The unit tests, `task test:unit`: exit 0.
- `task lock:check` of the root, every module in it: exit 0. The title `feat(armorer): read and resolve the dtcg tokens`: accepted by `task lint:title`.
- Only CI shows: the root `task test:unit` with every module in it, in the job Test. Here the tests of Armorer were run alone.

## Verified

- Increments 1 (`33bae0d`) and 2 (`76efbf5`) can each be reverted with this one in place: no conflict, and the tests of Armorer and of monad-yamlfmt pass.
- The suite in the tree of a commit is `cded54ae797cc75000fd1c479ace47cf7ab59db3`, the one published at `882ebd6716ab`.
- The brand in Figma was read before the work, Color Specification `579:1150`, and Strategic Foundations `596:198` and Visual Alignment `596:3077` on Brand Foundations `580:3077`: no difference from `.ai-docs/topics/`.
- The work merges with the default branch at `06ddb70` with no conflict (`git merge-tree`).

Not verified, or found and not done:

- Renovate was not run.
- Two resolutions of one document at the same time are not tested; `Resolve` changes nothing in it.
- No check compares the four scripts with those of `../tools/monad-yamlfmt/`, which they copy byte for byte. An open point of `.ai-docs/code/scripts.md`.

## Way back

- Revert the commit, **but keep the scope `armorer`** in `../tools/commits/config/commitlint.config.mjs` and `../CONTRIBUTING.md`: the lint of the commits reads the whole history, and the merged title would fail it (finding 2). The body of the pull request says so.
- **The order:** it can be reverted alone until the token source of the engine merges, which will use the reader. After that, the token source first (finding 21). The body says this too.
- The suite stays in the history of the public repository.

## Independent critique

- Level: full, because it makes the fixes of a review at the full level.
- Critic: none in this run; at the full level the critics of `/revisiona` read the code.
- Trials: one mutation trial, 6 faults: 1 caught, 5 survived, all accepted and now caught; 4 things seen in the package, 2 fixed and 2 left. Cost: 136,711 tokens, 5 minutes.
- The brief and the reply, word for word: `.ai-docs/reports/reviews/2026-12-22-implementation-dtcg-mechanism-3/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M1 | Accepted, fixed | run again: survived, then caught | `held:` `.claude/skills/revisiona/checklist.md`, "Tests": a test sees only the conditions its fixture meets |
| M2 | Accepted, fixed | the same | `held:` the same file: "A fixture never gives the value that the fault would give" |
| M3 | Accepted, fixed | the same | `held:` the same line as M1 |
| M4 | Accepted, fixed | the same | `work:` a guard that no test asked for |
| M5 | Accepted, fixture added | caught before by the suite alone | `work:` the suite proves the kind, never the detail |
| M6 | Accepted, fixed | the same as M1 | `held:` the same line as M2 |
| S1 | Accepted, fixed | loaded with no error, then `InvalidReference` | `held:` the same file: "A refusal or a check of a value is tested with a value just past its edge" |
| S2 | Accepted, fixed | `MissingType`, then `Unsupported` | `work:` the order of two checks |
| S3 | Accepted, no fix | the file named is the one read | `work:` a limit, written in the doc |
| S4 | Rejected | `-0` equals 0, and the range starts at 0 | — |

- These lines have come back before, in the reports of the design and of increments 1 and 2. The next step after words is a test that fails on the class, and here it exists: it is this trial, which caught them before the commit. Nothing new is proposed.

### Rebuttal

- None: the one rejected has no gravity.

## Sources

- The design, its review and ADRs 0020, 0023, 0025, 0026 and 0027, at `673141a`; Choices 2, 3 and 9 of `.ai-docs/reports/designs/2026-12-21-colour-token-source-and-resolver-2.md`.
- `design-tokens/community-group` at `882ebd6716abef9a46d8ef5fb12e82009d6cee2e`: `technical-reports/{format,color,resolver}/`, `test-suite/tests/2025.10/`, `LICENSE.md`; read on 2026-12-22.
- `https://www.w3.org/copyright/3-clause-bsd-license-2008/`, HTTP 200, on 2026-12-22.
- Go 1.27.5: `go doc` of `encoding/json/v2`, `encoding/json/jsontext`, `os.Root`, `io/fs`, `net/url`.
- golangci-lint 2.16.0, mise 2026.12.11, Task 3.55.0 and the other pinned tools of the repository, run in the worktree and in scratch copies.
