<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of design-colour-token-source-and-resolver, 2026-12-21

- Skill: /revisiona
- Commit: `e9e189b` in the worktree `.claude/worktrees/crit-colour-foundations-3`.
- Reviews: `.ai-docs/reports/designs/2026-12-21-colour-token-source-and-resolver.md`, with ADRs 0020 to 0023.

## Verdict

- **Not ready.** Finding 1 is blocking: the design drops the changelog that ADR 0011, a decision of the user, starts "with the first increment".
- Seven important findings also stand. Most concern tests that cannot fail on the fault they target: the official suite as asserted, the role values, the link escape, the defaults and the lower edges. The other two are principle 6 and "the verify".
- Level: full, because the design adds a published token interface (`.ai-docs/critique.md`). This is the first review of the work.

## Findings

Gravity by the "Scale of gravity" of the checklist. "Line" is a line of the design report unless another file is named.

1. **The changelog that ADR 0011 starts with the first increment is dropped** (line 55).
   - The non-goal reads "A version or a changelog file … The history of `armorer/tokens/` is the changelog of 0.x", and cites ADR 0011 for it.
   - ADR 0011 (decided by the user) says the opposite:
     - "0.x while no product uses Armorer: a rename needs only its changelog" (line 34);
     - "a changelog line per rename" (line 28);
     - "The changelog starts with the first increment" (line 63).
   - Commits are one header line, squashed by `/consegna`, so the history holds no line per rename.
   - Breaks: a decision of the user. Increments 1 and 2 ship with no changelog, so the first rename in 0.x has nowhere to go.
   - Fix: increment 2, the data, adds `armorer/CHANGELOG.md` with its first entry (the 35 primitives and the 30 roles of each view). Each later change of a name, a value or a meaning adds its line in the same pull request. Remove the non-goal.
   - Why not the other fix: amending ADR 0011 so that the history counts as the changelog is the user's call. The user's decision stands until the user changes it.
   - Blocking. Verified on ADR 0011. Found by critic A.

2. **The official suite, as asserted, proves almost nothing about the subset** (lines 27, 136–139; ADR 0023, line 33).
   - Almost every fixture also holds a feature the subset refuses as unsupported: sRGB, another `$type`, `$extends`, a JSON Pointer `$ref`.
   - "Each negative fixture must be refused" therefore passes whatever the decoder does about the fault each fixture targets.
   - Reproduced by both critics:
     - format: 8 of 127 negatives fall inside the subset, and 2 of 93 positives;
     - resolver: 6 of 20 negatives, and 0 of 10 positives.
   - Rules Armorer relies on are covered only by such fixtures, for example `token-name-period` and `modifier-single-context`, both in sRGB.
   - The manifests carry no expected resolution output, so the suite says nothing about order, merging or aliases.
   - Fix:
     - The test asserts a literal map from each negative fixture to its expected `Kind`.
     - A fixture refused only as unsupported goes on a literal "masked" list.
     - `Load` checks structure, names and references before the types of values, so that a structural fault is reached even in an sRGB fixture.
     - Each masked rule of the subset gains an OKLCH fixture of our own: a `.`, `{}` or `$` in a name, a node that is both token and group, duplicate names in `resolutionOrder`, a single context, a modifier pointing to a modifier, a wrong or missing version, additional properties.
     - G3 and ADR 0023 say what is proven, with the counts measured by the code.
   - Asked of the user, with these numbers: keep the suite with this fix, or drop it for about 25 fixtures of our own. Answer: keep it, with the fix.
   - Important. Reproduced. Found by both critics and by the author.

3. **No test pins which primitive each role aliases** (lines 28, 150–160).
   - Anchors, rule, grammar, tiers, descriptions, counts and permutations never read the alias of a role. "Product equals evidence" and "light Brand equals dark Brand" are true by the resolver file's construction, whatever the values.
   - Swapping two aliases in `theme/light.tokens.json`, or moving `text.primary` to another step, passes every test of the increment. ADR 0018 signs these values.
   - Fix: a literal table of role to primitive for light and dark (60 rows) in `tokens_test.go`, with the two Brand overrides. The same table holds the claims of the primitives' descriptions ("No semantic token aliases it").
   - Important. Verified. Found by critic B.

4. **The escape refusal is tested where it cannot fail** (lines 92, 140–144; the Surface row).
   - `Load` takes any `fs.FS`, so the guard of `os.Root` lives in each caller, and the edge cases run on `testing/fstest`.
   - Reproduced by both critics:
     - in a `MapFS`, a link out of the folder fails as "file does not exist", like a missing file;
     - `os.DirFS` reads through the link;
     - `os.Root` refuses with "path escapes from parent".
   - A caller that passes `os.DirFS` stays green.
   - Fix: `Load` takes a directory and opens the `os.Root` itself, so no caller can skip the guard. A test builds a real symbolic link in `t.TempDir()` and expects the escape `Kind`, not "not exist". The memory fixtures keep serving the other cases through an unexported function that takes an `fs.FS`.
   - Why not the other fix: a caller-side test protects only that caller.
   - Important. Reproduced. Found by both critics.

5. **The modifiers, their defaults and an absent input are never tested** (lines 93, 232–235).
   - Every planned resolution passes both inputs, and so does the prototype.
   - A resolver that ignores `default`, or a default edited in the resolver file, passes.
   - Fix:
     - `Modifiers()` equals the literal list: `theme` with light and dark, default light; `context` with evidence, product and brand, default evidence (`.ai-docs/topics/design.md`, "What is supported").
     - `Resolve(Input{})` equals `Resolve` with both defaults stated.
     - A modifier with no default and no input is refused by its `Kind`.
   - Important. Verified. Found by critic B and the author.

6. **The OKLCH ranges are tested at their upper edges only** (lines 140–143).
   - The floors are missing: L, C and H just below 0 (`minimum: 0` in `format.json`), and a component count of 2 or 4.
   - The suite cannot cover them: its only OKLCH negative is `color-oklch-hue-equals-360`.
   - Fix: 0 accepted and −0.0000001 refused for each of L, C and H; 2 and 4 components refused.
   - Important. Verified. Found by critic B.

7. **Principle 6: the Go environment file and `GOFLAGS` leak into Armorer's go commands** (line 169: the scripts copied from `../tools/monad-yamlfmt/`).
   - No script and no `mise.toml` of the monorepo neutralises them: `grep` finds no `GOENV` or `GOFLAGS` in `../tools/` or `../monados/`.
   - `go help environment`: "Setting GOENV=off in the environment disables the use of the default configuration file."
   - A user's `go env -w GOFLAGS=…` changes what `task test:unit` runs, with no word.
   - Fix: `armorer/mise.toml` sets `GOENV = "off"` and an empty `GOFLAGS` under `[env]`. The test script checks `go env GOENV` reads `off`, as it already checks that `GOTOOLCHAIN` reads `local`.
   - The other Go modules share the gap: a change of its own for them, named as an open point of `.ai-docs/overview.md`.
   - The `Plan` subagent of the design raised it; the design dropped it.
   - Important. Verified. Found by the author.

8. **"The verify" stays "none", and pre-mortem 2 rests on it** (lines 190, 246).
   - Pre-mortem 2 says the root `task check`, `task test:unit` and `task lock:check` "run before the hand-over, now as the fast checks". The fast checks run only `task --dir .. check`.
   - `/consegna` runs "the verify" after the merge (`.claude/skills/consegna/SKILL.md`, "Run the verify"), and it would read "none".
   - Fix: increment 1 sets "the verify" of `CLAUDE.md` and `AGENTS.md` to `task --dir .. verify`, which runs check, lint:commits, lock:check and test:unit, as CI does. Its time is measured when it is set. "The unit tests" become `task test:unit`.
   - Important (the author's gravity; critic A gave minor). Verified. Found by both.

9. **`$schema` is neither accepted nor checked** (lines 92, 52–54).
   - It is a root property of both official schemas, and every file holds it. The subset refuses unknown `$` keys and decodes into closed structs.
   - Fix: accept `$schema` at the root of a file only, equal to the official URL of its kind; test both.
   - Minor: the data test of increment 2 would catch it. Verified. Found by the author.

10. **"The name equal to L × 100" fails on real data** (line 154).
    - 0.58 × 100 is 57.99999999999999 in float64.
    - Fix: compare L with the name divided by 100, as the prototype does.
    - Minor. Reproduced. Found by critic B.

11. **The grammar against `$root`** (lines 95, 155).
    - Paths keep `.$root`; the prototype's expression has none, and passed only because its generator stripped it.
    - Fix: the grammar applies to the name with `.$root` stripped, said in the design.
    - Minor. Verified. Found by critic B.

12. **Chromatic names are checked for shape only** (line 155).
    - Fix: H rounded equals the first segment, and L × 100 the second (by the comparison of finding 10).
    - Minor. Verified. Found by critic A.

13. **The root `test` gets no Armorer task** (lines 168–170).
    - Fix: Armorer's `test` runs `test:unit`, as monados does, and the root `test` calls it.
    - Minor. Verified. Found by critic A.

14. **Nothing keeps the vendored suite as upstream** (line 136; ADR 0023, line 46).
    - Fix: a literal SHA-256 over the sorted list of paths and file hashes, in the conformance test. The upstream tree is `cded54ae797cc75000fd1c479ace47cf7ab59db3` at `882ebd6716ab`.
    - Minor. Verified. Found by both critics.

15. **Wrong numbers** (lines 136, 140, 203, 217; ADR 0023).
    - The suite is 186,556 bytes, not 1.3 MB: `du -sh` counted blocks.
    - It is 250 fixtures and 3 manifests, not 253 fixtures.
    - The prototype's refusals are 12 cases of `neg()` plus the input check, not "13 refusals of the prototype".
    - Fix: correct them.
    - Minor. Reproduced. Found by both critics.

16. **Nothing keeps third-party code out of the resolver's path**, the reason Choice 4 wins (line 124).
    - Fix: a `depguard` rule in `../tools/checks/config/go/golangci.yml` that denies `github.com/santhosh-tekuri/jsonschema` under `armorer/internal/`.
    - Minor. Verified. Found by critic B.

17. **The cost in CI is not named** (Surface).
    - CI caches `~/.ci` and `~/.local/share/mise` only, so each `check` and `test` job downloads `golang.org/x/text` v0.14.0 (9.2 MB) and the validator.
    - `go.sum` also gains `github.com/dlclark/regexp2`.
    - Fix: name it, not measured.
    - Minor. Verified. Found by critic B and the author.

18. **The Surface row overstates its controls** (line 215).
    - `go.sum` and the checksum database stop tampering, not a malicious release by the author, and `tidy -diff` checks consistency only.
    - Renovate automerges updates (`"automerge": true`, with `ignoreTests` because the ruleset enforces the checks): no person reads a bump.
    - The controls are the 7 days of release age and the required checks.
    - Fix: say so.
    - Minor. Verified on `../.github/renovate.json`. Found by critic B.

19. **The schemas' origin and licence are misread** (line 128).
    - Their sources are kept, at `schemas/src/2025.10/`, and bundled by `scripts/bundle.ts`; only the bundles are not committed.
    - `LICENSE.md` gives the W3C 3-clause BSD License to "Test Suites and Other Software" and the W3C Software and Document License to "Reports".
    - Fix: say that the schemas are software of the package `schemas/` (inferred), so BSD, and name the option of building them at the same commit.
    - Minor. Verified. Found by critic B.

20. **Revert order** (lines 262, 268).
    - Increment 2 imports `internal/dtcg`, so 1 is reverted only after 2.
    - Fix: say so in "Rollout".
    - Minor. Inferred. Found by critic A.

21. **No trigger for `$deprecated` and `$extensions`** (lines 52–54).
    - Fix: the subset gains `$deprecated`, with its alias test, before the first persistent consumer (ADRs 0011, 0012); add it to ADR 0023, "Revisit when".
    - Minor. Inferred. Found by critic A.

22. **The relock of Renovate is left to its first live run** (lines 171–173).
    - `../tools/maps` already asserts Renovate against commitlint. A like assertion over each config root would catch a missing relock in `task check`.
    - Fix: build it, or name it as an open point with its reason.
    - Minor. Verified. Found by critic A.

23. **Choice 4 weighs no "Testable" column**, though the lowest level weighs 20.
    - Fix: add it. The Python runner-up is the static level, which principle 4 prefers, and it loses on the second language.
    - Minor. Verified. Found by critic B.

24. **"`scripts/` copied from the template" brings `build`**, which no binary needs yet (line 169).
    - Fix: name the four scripts: bootstrap, lock, outdated, test.
    - Minor. Inferred. Found by critic B.

25. **`armorer/README.md` is not in the plan.**
    - Its "What comes next" item 3, and its line on tokens, become partly stale.
    - Fix: increment 2 adds one line on `tokens/`, with no path into `.ai-docs/`.
    - Minor. Verified. Found by the author.

26. **A citation and a copied fact** (lines 92, 258).
    - The link rule is in `go doc os.Root`, not `os.Root.FS`.
    - The schemas' hashes would live in the test and again in `.ai-docs/code/tokens.md`. Fix: the doc names the test that holds them.
    - Minor. Verified. Found by critic B.

## Doors

- **One-way:** the third-party files in a public repository.
  - Its plan holds:
    - the licence read at the origin;
    - the bytes pinned;
    - `reuse lint` in the fast checks before the push;
    - the user's yes, given again on 2026-12-21 with the corrected numbers (finding 2).
  - What it lacks: an integrity check of the suite (finding 14), and the size, which is wrong (finding 15).
- **Every other change is a two-way door**, reverted in order (finding 20).

## Since the last review

- None: no earlier review reads this path.

## Checks

- Not applicable: a design, no code. The fast checks of `CLAUDE.md` passed on `e9e189b`, before this review.

## Independent critique

- Level: full, because the design adds a published token interface (`.ai-docs/critique.md`).
- Critic: `.claude/agents/critic.md`, twice: A with the first half of the checklist, B with the second.
- Count A: 11 findings: 11 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 164,988 tokens, 8 minutes.
- Count B: 17 findings: 17 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 153,216 tokens, 9 minutes.
- Author: 7 findings, written before the replies arrived. 3 are the author's alone (7, 9, 25); 4 match a critic's (2, 5, 8, 17).
- The briefs and the replies, word for word: `.ai-docs/reports/reviews/2026-12-21-design-colour-token-source-and-resolver/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1, B1 | Accepted: finding 2 | rerun on the manifests: 147 negatives across the categories of the folders; 14 inside the subset | `held:` `.claude/skills/revisiona/checklist.md`, "Tests": "A fixture never gives the value that the fault would give" |
| A2 | Accepted: finding 1 | ADR 0011, lines 28, 34, 63, read again | `held:` ADR 0011 |
| A3, B3 | Accepted: finding 4 | the critics' probes; `go doc os.Root` | `held:` the checklist, "Tests", the same line |
| A4, B12 | Accepted: finding 14 | the commit pins only by a doc | `work:` |
| A5, B13 | Accepted: finding 15 | `du -sb`: 186556 | `work:` |
| A6 | Accepted: finding 13 | the root `Taskfile.yml`, `test:` | `work:` |
| A7 | Accepted: finding 8 | `CLAUDE.md`, "Commands" | `work:` |
| A8 | Accepted: finding 22 | `../tools/maps/templates/types.tmpl` | `work:` |
| A9 | Accepted: finding 12 | `.ai-docs/topics/design.md`, "System" | `work:` |
| A10 | Accepted: finding 20 | the plan's import | `work:` |
| A11 | Accepted: finding 21 | ADR 0011, line 36 | `work:` |
| B2 | Accepted: finding 3 | the resolver file: `evidence` and `product` are `[]`, `brand` reapplies `theme/dark.tokens.json` | `held:` the checklist, "Tests": "An assertion compares with the value its spec or decision states, written as a literal" |
| B4 | Accepted: finding 5 | the prototype's calls all pass both inputs | `held:` the checklist, "Tests": "it runs on each value of the settings that gate what it checks" |
| B5 | Accepted: finding 6 | `format.json`: `zeroToOneComponent`, `chromaComponent`, `hueComponent` | `held:` the checklist, "Tests": "a value just past its edge" |
| B6 | Accepted: finding 10 | `0.58*100` gives 57.99999999999999 (Python) | `work:` |
| B7 | Accepted: finding 11 | the prototype's generator strips `.$root` | `work:` |
| B8 | Accepted: finding 16 | the shared `depguard` rules | `work:` |
| B9 | Accepted: finding 17 | `.github/actions/setup/action.yml`, the cache's `path` | `work:` |
| B10 | Accepted: finding 18 | `.github/renovate.json`: `automerge`, `ignoreTests`, `minimumReleaseAge` | `work:` |
| B11 | Accepted: finding 19 | the clone at `882ebd6`: `schemas/src/2025.10/` | `work:` |
| B14 | Accepted: finding 23 | Choice 4's table | `work:` |
| B15 | Accepted: finding 24 | `../tools/monad-yamlfmt/scripts/` holds `build` | `work:` |
| B16 | Accepted, within finding 3 | the alias scan | `work:` |
| B17 | Accepted: finding 26 | `go doc os.Root` | `work:` |

- Every lesson of a blocking or important finding is `held:`: each line of the bar already said it. No proposal follows.
- Two notes of critic B outside its half are no findings:
  - nearly every function will need `//nolint:maintidx`, which the design's "Conflicts" already names;
  - monad-yamlfmt silences `godoclint` on its tests, while ADR 0022, a decision of the user, asks for doc comments.

### Rebuttal

- None: no finding was rejected.

## Sources

- `.ai-docs/principles.md`, `.claude/skills/revisiona/checklist.md`, `CLAUDE.md` at `e9e189b`, read whole.
- The design and ADRs 0011, 0018, 0020 to 0023, at `e9e189b`.
- `../.github/renovate.json`, `../.github/actions/setup/action.yml`, `../tools/monad-yamlfmt/scripts/`, `../tools/checks/scripts/go/`, `../monados/scripts/`, read on 2026-12-21.
- Go 1.27.5: `go help environment` (GOENV), through mise.
- The DTCG test suite at `882ebd6716ab` (manifests), and `format.json` of 2025.10, saved on 2026-12-21.
- The critics' reproductions, rerun where named in "Verdicts".

Not verified:
- the time of `task --dir .. verify`, measured when it is set (finding 8);
- the count of negatives that reach their own fault once structure is checked first, about 45 to 50 by the categories of the manifests (inferred), measured by the code.
