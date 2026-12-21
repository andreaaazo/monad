<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of design-dtcg-mechanism, 2026-12-22

- Skill: /revisiona
- Commit: `0812ef7` in the worktree `.claude/worktrees/crit-colour-foundations-3`; the wiring read on the default branch at `7db9ba4`.
- Reviews: `.ai-docs/reports/designs/2026-12-21-dtcg-mechanism.md`, with ADRs 0023, 0025 and 0026.

## Verdict

- **Ready with fixes.** No finding is blocking. Ten are important, each with its fix and the check that proves it.
- The reader is sound: its counts, its 12 combinations and its files were reproduced by three readers. What is missing are rules and tests at its edges, two Go settings that change results in silence, and an order of delivery that can be undone.
- Level: full, as the review it answers. This is the second and last review of the work.

## Findings

Gravity by the "Scale of gravity" of the checklist. "Line" is a line of the design unless another file is named. DTCG is the token format; its resolver document lists sets (tokens always there) and modifiers (a choice, such as the theme, with its contexts), and `resolutionOrder` says in which order they apply.

Where each one is fixed:

| Work | Findings |
| --- | --- |
| The documents, before any code | 1 |
| Pull request 1, the check of the modules | 10, 19 |
| Pull request 2, the Go settings | 9, 11, 19 |
| Pull request 3, the module and the reader | 2 to 8, 13 to 15, 20 to 23 |
| In this run, in the ADRs and the docs | 12, 16, 17, 18 |

1. **The documents this design stands on are not on the default branch** (lines 296-314).
   - Pull requests 1 and 2 start from the default branch. There the ADRs end at 0018 and no design exists, so `/implementa` would have nothing to read, and pull request 2 would merge a rule whose ADR is missing.
   - Pull request 3 would then carry 168 files of documents with the code. Its revert would take back the ADRs too.
   - Fix: this worktree ships first, its documents alone, by `/consegna`. Each increment of code then starts from the default branch, in its own worktree.
   - Asked of the user: ship the documents first, or everything with the code. Answer: "Sì, prima i documenti".
   - Check: `git ls-tree origin/main armorer/.ai-docs/reports/designs/` names the design before pull request 1 starts.
   - Important. Verified. Found by critic A.

2. **Pull request 3 cannot be reverted as the design says** (lines 224, 314).
   - It adds the scope `armorer` to the lint of commit messages, which reads the whole history. After a revert, the merged `feat(armorer): …` is still there and its scope is not, so the job Commits is red, and `Gate` with it.
   - Fix: the rollback of 3 keeps the scope, in `../tools/commits/config/commitlint.config.mjs` and `../CONTRIBUTING.md`. The pull request says so in its body. Not a scope added earlier: that would put a line of Armorer in an unrelated change.
   - Check: the revert, on a clone: exit 3 without the scope, 0 with it.
   - Important. Reproduced by the critic and again here. Found by critic A.

3. **"Only a context overrides" is not held** (lines 58-65, 129-133).
   - A set placed after a modifier in `resolutionOrder` overrides the chosen theme: with `theme=dark`, the token takes the set's 0.1, not the 0.3 of dark, with no word.
   - A modifier left out of the order is still listed by `Modifiers()`, takes its input and does nothing. A set left out disappears.
   - Breaks: one line moved or deleted in the document gives wrong colours in silence, which Choice 1 refuses elsewhere (principle 11).
   - Fix: `Load` refuses by name a set after a modifier, and a set or a modifier that the order does not name. One fixture each.
   - Important. Reproduced. Found by critic B and the author.

4. **The rule on repeated names was dropped, and it still applies** (lines 121, 135-143).
   - The design dropped the kind `DuplicateName` as a fault of items written inside the order. The Resolver says more: "It is only invalid to duplicate a name inside the resolutionOrder array" (4.1.6.1, note). References repeat names too.
   - `[set, theme, set]` loads, and the second set erases the theme. The first review, finding 2, had asked for this fixture.
   - Fix: the kind comes back. A reference listed twice is refused, and so are a set and a modifier of one name both in the order. A fixture for each. Line 121 is wrong on this one of its six faults.
   - Important. Reproduced; that the rule covers references is a reading of the note. Found by critic B and the author.

5. **No test proves that an alias resolves after the merge, or that it may point to an alias** (lines 75, 164-167).
   - Two faults were seeded: aliases resolved file by file, and any chain refused as a cycle. Every test the design names stays green on both.
   - The signed data cannot show it either: all 62 aliases point straight to a primitive. The first context that overrides a primitive would keep the old colour in every role.
   - Fix: one fixture. A set holds `a`, `r` → `a`, `z` → `r`; a context overrides `a`. Both `r` and `z` take the new value.
   - Important. Reproduced. Found by critic B.

6. **The two rules over the expectations do not do what the design claims** (lines 160, 258).
   - "So a row edited to turn the test green cannot hide a wrong reading" is false. With the check of a single context deleted, its fixture falls to `Unsupported inline tokens`: both rules hold, and an edited row is green. The same for the version.
   - Fix:
     - withdraw the claim; the rules stay, for what they do catch: a fault accepted, and a valid file refused as a fault;
     - each rule that only such a fixture reaches gets one of ours, in OKLCH and with files as sources, whose only fault is that one: a period, a brace and a `$` in a name; a token that is also a group in one file; a single context; no context; a wrong version; a set and a context that name a modifier.
   - Important. Reproduced on two of the critic's six. Found by critic B.

7. **The three refusals of the inputs have no fixture** (lines 142, 166).
   - `UnknownInput`, `UnknownContext` and `MissingInput` are kinds, the suite holds no inputs, and the list of our fixtures names only accepted ones. A reader that ignores a misspelt theme and serves the default would ship green. Finding 5 of the first review had asked for the last of them.
   - Fix: one fixture for each, and a partial input that takes the default of the other modifier.
   - Important. Verified. Found by critic B.

8. **A `null` passes as an absent member** (line 129).
   - `encoding/json/v2` turns a `null` into an empty value with no error. `"dark": null` becomes an empty context, and dark gives the colours of the set.
   - Fix: a `null` is refused as `MemberType` wherever it stands, but inside `$defs`, which the reader ignores. Fixtures: a context, a `default`, a `$description`.
   - Important. Reproduced. Found by critic B.

9. **`GOOS` and `GOARCH` change results in silence; the design says they fail at once** (lines 187, 190).
   - With the five lines in place, on `../tools/monad-yamlfmt`: `GOARCH=386` runs the tests for another processor, green; `GOOS=windows` lints another set of files, and finds 0 issues where Linux finds 1.
   - `Plan` had found both. The design wrote the opposite and did not say so.
   - The linter also runs a program named `gopackagesdriver` when it finds one on the `PATH`: principle 6, "no program found by chance on the machine".
   - The design's reason against, "pinning them would fix the platform", does not hold: empty values pin nothing, and Go takes the machine's own (`linux`, `amd64`).
   - Fix: three more lines, `GOOS = ""`, `GOARCH = ""` and `GOPACKAGESDRIVER = "off"`, in every `mise.toml` that pins Go, seeded and read back by the same check. `go env` does not print the last one, so the check reads it from the environment. Reproduced: the eight lines shut out eight hostile values, and the tests pass.
   - Asked of the user: eight lines or five. Answer: "Sì, otto righe". ADR 0026 says so now.
   - Important. Reproduced. Found by the author.

10. **A module that no list names is seen by no check** (lines 32, 314; ADR 0026, "Risks").
    - The check of Renovate reads `config_roots`, and the Go check runs where a Taskfile calls it. A module left out of `config_roots` and of the root `Taskfile.yml` has a stale lock and tests that never run, all green. "The third cannot be wired wrong without turning them red" is false.
    - Fix: `../tools/maps/scripts/docs` passes to gomplate the `mise.toml` files that git tracks, as `../scripts/ci/cache-key` lists them. The template asserts that each folder is in `config_roots`, and that the root `Taskfile.yml` includes each of them. When Renovate's note is done, these two assertions stay.
    - Not the other fix, a narrower goal: this is the likeliest mistake of pull request 3.
    - Check, reproduced here on the default branch: green today, `CONTRIBUTING.md` unchanged; red for a tracked `armorer/mise.toml` in no list; red when only the Taskfile lacks it.
    - Important. Reproduced. Found by critic A.

11. **Pull request 2 names one of the four places that check `GOTOOLCHAIN`** (lines 192, 305).
    - `../tools/checks/scripts/go/fmt` and `../tools/monad-yamlfmt/scripts/{build,test}` check that setting alone. A `mise.local.toml` that sets `GOFLAGS` still gives a green test script with no test run; only the lint sees it.
    - Fix: say that `task check` alone proves G4, and leave the three as they are. Not the check in each script: four copies of one rule.
    - Minor. Reproduced. Found by critic A.

12. **The installer's tests are not the ones that go green with none run** (line 187; ADR 0026, "Context").
    - `task test:unit` of monados builds the installer with Nix, which the shell's `GOFLAGS` does not reach; mise's Go serves its checks only (`../monados/claude_docs/code/scripts.md`, "mise"). The case was seen by calling `go test` by hand.
    - The task that is green today with no test run is the one of `../tools/monad-yamlfmt` (reproduced). The user was told the installer's. The decision does not change.
    - Fix: ADR 0026 corrected here.
    - Minor. Verified. Found by the author.

13. **Three rules have no kind or no fixture** (lines 70, 92).
    - An empty name of a context loads, then answers `MissingInput`. A file whose root is itself a token gives a token with an empty path. An alias with no type takes its target's (Format 5.2.2), and line 70 reads as if it were refused.
    - Fix: the first two are `InvalidName`; the third is accepted, and said. One fixture each.
    - Minor. Reproduced. Found by critic B.

14. **Valid references are refused as faults** (G2, line 29; Choice 3).
    - A remote address and a fragment are valid, with optional support, yet they answer `Escape`. A pointer elsewhere in the document answers `InvalidReference`. `file:/etc/passwd` reads as a missing file.
    - A context that references a set is valid too (4.1.5) and refused, but the list of Choice 3 names only a set that references a set.
    - Fix: `Unsupported`, with the feature, for any address with a scheme, a fragment, a pointer to anything but a set or a modifier, a name that needs `~0` or `~1`, and a context that references a set. `Escape` is for paths only.
    - Minor. Reproduced. Found by critic B; the context by the author.

15. **The prototype is not "exactly this subset"** (lines 145, 257).
    - On a token, an unknown `$` member is `InvalidName` in the prototype and `UnknownMember` in the design. The counts do not change.
    - Fix: the row of `metadata-unsupported-dollar-property` is `UnknownMember`.
    - Minor. Reproduced. Found by critic B.

16. **ADR 0023 differs from the design** (its "Decision" and "Risks").
    - It gives each refusal a kind of its own, while an unused feature shares `Unsupported`. It also names increments by numbers the engine has changed.
    - Fix: corrected here.
    - Minor. Verified. Found by both critics.

17. **The new border leaves increment 2 without its anchors** (line 242).
    - The rule's file names its two anchors by alias, and their file enters in increment 3.
    - Fix: an open point for the design of increment 2, written here in `.ai-docs/topics/design.md`.
    - Minor. Verified. Found by critic A.

18. **What the design found for later increments is only in a report** (lines 238-247).
    - The next run reads the engine's report, which is never rewritten.
    - Fix: written here in `.ai-docs/topics/design.md`, "Open points".
    - Minor. Verified. Found by critic A and the author.

19. **Docs missing from pull requests 1 and 2** (lines 300, 307).
    - For 1: the usage text of `../tools/maps/scripts/docs`, which lists every check, and `../monados/claude_docs/topics/ci.md`.
    - For 2: `../monados/claude_docs/topics/ci/checks.md`, "Go is checked by module".
    - Minor. Verified. Found by critic A and the author.

20. **A sentence of `CLAUDE.md` and `AGENTS.md` turns false with pull request 3** (line 312): "none is built yet", under "What Armorer is".
    - Fix: that section joins the plan.
    - Minor. Verified. Found by critic A.

21. **The order of the reverts is lost** (line 314).
    - Once the token source imports the reader, the reader alone cannot be reverted. Finding 20 of the first review.
    - Fix: "until increment 3 of the engine merges; after it, that one first".
    - Minor. Verified. Found by critic A.

22. **The licence of the suite names no holder** (lines 156, 368).
    - The text was read here at its origin (`https://www.w3.org/copyright/3-clause-bsd-license-2008/`, HTTP 200): redistribution keeps the copyright notice, the conditions and the disclaimer. The suite carries no notice of its own.
    - Fix: `../REUSE.toml` names the holder as `LICENSE.md` does, the contributors of the Design Tokens Community Group, never the owner of the repository. `../LICENSES/LicenseRef-W3C-BSD-3-Clause.txt` holds the text of that page.
    - Minor. Verified. Found by critic B.

23. **Rules of the design it replaces are not restated** (lines 104, 132, 215).
    - The two official addresses of `$schema`; that an absent `$schema` is accepted; how a path is judged before it opens (`path.Join`, then `fs.ValidPath`); the content of `go.mod`.
    - Fix: `/implementa` takes them from Choices 2, 3 and 9 of `.ai-docs/reports/designs/2026-12-21-colour-token-source-and-resolver-2.md`, which still hold.
    - Minor. Verified. Found by the author.

## Doors

- **One-way: 253 files of the official suite in a public repository.** Its plan holds:
  - the bytes, the digest and the tree were reproduced by all three readers;
  - the licence was read at its origin in this run;
  - the user approved it twice (ADR 0023).
  - What it lacked is the holder's name (finding 22).
- **Every other change is a two-way door,** once findings 1, 2 and 21 are kept.

## Since the last review

Of the 26 findings of `.ai-docs/reports/reviews/2026-12-21-design-colour-token-source-and-resolver.md`:

| Findings | State |
| --- | --- |
| 4, 6, 8, 9, 13, 14, 15, 24 | answered here |
| 2 | in part: each fixture has its kind, but our own fixtures for the masked rules are missing again (findings 4 and 6) |
| 5 | in part: the defaults are tested, the missing input is not (finding 7) |
| 7 | in part: five settings of eight (finding 9) |
| 20 | lost (finding 21) |
| 22 | answered, with a gap (finding 10) |
| 1, 3, 10, 11, 12, 16, 17, 18, 19, 21, 23, 25, 26 | they concern the token data, or a dependency that enters with it: increment 3 of the engine |

The six points of the stopped second review each have their answer or their increment, as the design says.

## Checks

- Not applicable: a design, no code.

## Independent critique

- Level: full, because it reviews the answer to a full review, with a one-way door (`.ai-docs/critique.md`).
- Critic: `.claude/agents/critic.md`, twice: A with the first half of the checklist, B with the second.
- Count A: 10 findings: 10 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 211,688 tokens, 6 minutes.
- Count B: 11 findings: 11 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 143,078 tokens, 3 minutes.
- Author: 7 notes, written before the first reply arrived. Three findings are the author's alone (9, 12, 23); the others match a critic's.
- The briefs and the replies, word for word: `.ai-docs/reports/reviews/2026-12-22-design-dtcg-mechanism/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted: finding 1 | `git log origin/main..HEAD`: 9 commits, 168 files; no design on the default branch | `held:` `CLAUDE.md`, "A work is what one pull request ships" |
| A2 | Accepted: finding 2 | rerun on a clone: exit 0, then 3 after the revert | `work:` |
| A3 | Accepted: finding 10 | rerun: exit 0 for the unregistered module; the fix tried, three cases | `held:` `.claude/skills/revisiona/checklist.md`, "Tests": "sees only the conditions its fixture meets" |
| A4 | Accepted: finding 17 | the engine's report, the excerpt of the rule file | `work:` |
| A5 | Accepted: finding 18 | `.ai-docs/README.md`, "Reports" | `work:` |
| A6 | Accepted: finding 11 | rerun: "[no tests to run]" with a `mise.local.toml` | `work:` |
| A7 | Accepted: finding 19 | the usage text, read | `work:` |
| A8 | Accepted: finding 20 | `CLAUDE.md`, line 12 | `work:` |
| A9 | Accepted: finding 16 | ADR 0023, read | `work:` |
| A10 | Accepted: finding 21 | the first review, finding 20 | `work:` |
| B1 | Accepted: finding 3 | an own trial, before the reply: 0.1 for 0.3 | `held:` `.ai-docs/principles.md`, principle 11 |
| B2 | Accepted: finding 4 | the same trial; Resolver 4.1.6.1, read | `held:` the checklist, "Tests": "A check that is moved or removed keeps what it proved before" |
| B3 | Accepted: finding 5 | the outputs of its two mutants, compared again; the unchanged prototype gives 0.3 | `held:` the checklist, "Tests": "Which test fails when the change is reverted?" |
| B4 | Accepted: finding 6 | two mutants made again: a single context, the version | `held:` the checklist, "Tests": "A fixture never gives the value that the fault would give" |
| B5 | Accepted: finding 7 | the design's list, read against its kinds | `held:` the checklist, "Tests": "A refusal or a check of a value is tested" |
| B6 | Accepted: finding 8 | rerun: a `null` context gives 0.1 | `held:` principle 15 |
| B7 | Accepted: finding 13 | rerun, the three cases | `work:` |
| B8 | Accepted: finding 14 | rerun, four references | `work:` |
| B9 | Accepted: finding 15 | rerun: `InvalidName` | `work:` |
| B10 | Accepted: finding 16 | ADR 0023, read | `work:` |
| B11 | Accepted: finding 22 | the licence's page, read | `work:` |

- **The lesson of finding 9,** the author's, is `bar:`. The design hid a result of `Plan` that went against it, the class of fault the user had found in the engine's report. Proposed for "Role and bar" of `/progetta`: "Each check it ran, those of the `Plan` subagent included, is reported whole: every result that goes against a choice or a claim of the design is named in it." Answer of the user: "Sì, aggiungila". Added.
- **The runner-up of critic A,** no check of Renovate at all, is not taken: it guards the wiring of pull request 3, which comes next, and two of its assertions outlive Renovate's fix (finding 10).

### Rebuttal

- None: no finding was rejected.

## Sources

- `CLAUDE.md`, `.ai-docs/principles.md`, `.ai-docs/critique.md`, `.ai-docs/sources.md` and the checklist, at `0812ef7`, read whole.
- The design, the first review, the plan of the engine, ADRs 0017 and 0023 to 0026, and Choices 2, 3 and 9 of the design it replaces.
- The default branch at `7db9ba4`, through `git show`: `Taskfile.yml`, `mise.toml`, `REUSE.toml`, `.github/workflows/ci.yml` and `renovate.yml`, `tools/maps/`, `tools/checks/scripts/go/`, `tools/monad-yamlfmt/`, `monados/installer/program/`, `monados/scripts/test/unit`, `monados/claude_docs/`.
- DTCG 2025.10, Resolver and Format, saved on 2026-12-21; the suite at `882ebd6716ab`.
- The W3C 3-clause BSD License, read with `curl` on 2026-12-22.
- Go 1.27.5, mise 2026.12.11, golangci-lint 2.16.0, gomplate 5.3.1 and the pinned commitlint, run in scratch copies.

Not verified:
- Renovate's live behaviour with the new entries;
- the time of the new module in CI;
- that `reuse lint` accepts the entry of the suite, which `/implementa` runs.
