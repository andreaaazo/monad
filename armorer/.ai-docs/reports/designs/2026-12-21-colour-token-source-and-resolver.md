<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of colour token source and resolver, 2026-12-21

- Skill: /progetta
- Commit: `2a73601` in the worktree `.claude/worktrees/crit-colour-foundations-3`, on `aa317ea` of the default branch.
- Designs: increment 1 of `.ai-docs/reports/systems/2026-12-21-colour-foundations.md`, "The token source and its resolver, with the conformance, anchor, rule and grammar tests".

## Summary

- The four DTCG token files and the resolver file enter `armorer/tokens/` as the only source. A Go module at `armorer/` resolves them in `internal/dtcg`, which decodes strictly with `encoding/json/v2` into the subset Armorer uses (colour in OKLCH, aliases in braces) and refuses the rest by name.
- The official DTCG test suite runs against the decoder. The official schemas validate the token files, and literal tests hold the signed decisions beside the data.
- Two pull requests: the mechanism, then the data. Level: full, because it adds a published token interface (`.ai-docs/critique.md`).

## Goals

The problem: the signed tokens live only in a report, read by a JavaScript prototype, so no build has a source it can trust. The goals are the specs and tests of increment 1 of the system's report, and the signed form bounds them.

| Goal | Met when |
| --- | --- |
| G1. The five DTCG files are the only source, in the repository | `armorer/tokens/` holds the four `.tokens.json` files and the `.resolver.json`, byte for byte the Biome-formatted `source/tokens/` of the system's report |
| G2. Each file is valid DTCG 2025.10 | each passes its official schema in a unit test, and a known-invalid document fails it |
| G3. The resolver follows the DTCG Resolver where Armorer uses it, and refuses the rest by name | the official suite: each of the 147 negative fixtures refused, and each of the 103 positive ones accepted or refused as unsupported, against a literal list; the prototype's 13 refusals; Example 12 |
| G4. The data keep the signed decisions | literal tests: the five brand anchors (ADR 0004), the neutral rule (ADR 0018), the grammar (ADRs 0009, 0013), roles aliasing primitives, a description on each token, 35 primitives and 30 roles, the same roles in the 6 permutations, the Brand view as the dark view on Void Black |
| G5. It runs where the monorepo runs its checks | `task test:unit` in `armorer/`, then `task check`, `task test:unit` and `task lock:check` at the root, and their CI jobs, all green |

Questions asked, with their answers:

| Question | Answer |
| --- | --- |
| The language of Armorer's code | Go (the user decided, ADR 0020) |
| Where the renders of the reports live | in the repository, at their size of use, never copied twice (the user decided, ADR 0021) |

The request as a hypothesis: it holds. The crit that gated it ended "ready with fixes", and the system's report of 2026-12-21 made those fixes. One line of the system's Tests table does not hold as written: "the files against the DTCG schemas" in the fast checks. The schemas are not normative ("The group is currently exploring the addition of a JSON Schema", Format 2025.10). So they validate Armorer's files in a unit test, while the decoder's own rules are the gate (Choices 4 and 5).

## Non-goals

- Contrast, CSS, fonts, renders and Figma: increments 2 to 6 of the system's plan.
- The OKLCH to sRGB conversion and the gamut refusal: they enter with their first use, APCA in increment 2.
  - Reproduced: `go-colorful` v1.4.1 puts Signal Violet's linear blue at 1.000000142510 and would refuse it.
  - The prototype puts it at 0.999999996351, with an explicit tolerance.
- A command or a binary: increment 3 brings the first, with its composition root (principle 10).
- DTCG features no Armorer file uses, each refused by name, never ignored (principle 11):
  - `$extends`, and a JSON Pointer `$ref` as a value;
  - a type other than colour;
  - a colour space other than OKLCH, and `alpha`, `hex` or `none`;
  - `$extensions` and `$deprecated`;
  - a remote URI, and a reference to part of a file.

  The prototype accepted `$extensions` and then dropped it, which the Resolver's "Preserve Token Properties" forbids.
- A version or a changelog file: no consumer exists (ADRs 0011, 0012). The history of `armorer/tokens/` is the changelog of 0.x.

## Choices

Weights, stated once:
- correct to the standard and the signed form (principles 11, 21): 30;
- essential only (principles 8, 10): 20;
- consistent with the monorepo (principles 13, 14): 20;
- the lowest test level (principle 4): 20;
- reversible (principle 17): 10.

### 1. Where it lives

| Option | Correct | Essential | Consistent | Testable |
| --- | --- | --- | --- | --- |
| Status quo: the tokens in a report | no source a build reads | — | — | outside the repository |
| A: `armorer/go.mod`; data in `armorer/tokens/` with the tests of its decisions; mechanism in `armorer/internal/dtcg/` (chosen) | yes | one module, one lock | a module at its own root, as `../tools/monad-yamlfmt/` (verified) | each test beside what it proves |
| B: files of the project at `armorer/`, the Go module in a subfolder, as `../monados/installer/program` | yes | yes | yes | tests reach the data across modules |
| C: `../tools/armorer/` | yes | yes | `../tools/` holds the shared checks (`CLAUDE.md`) | a slice split in two places |

- Why A wins: it gives one build and one lock (principle 1), and keeps policy apart from mechanism (principle 2).
  - Go skips folders whose names begin with a dot (`go help packages`), so `.ai-docs/`, `.claude/`, `.agents/` and `.codex/` stay out of `./...` (verified).
  - A test-only package passes `go vet`, `go test` and golangci-lint (reproduced by the `Plan` subagent).
- It loses to C on nothing measured.
- B would win if a tool of Go walked into dot folders.
- No folder is named `source/`: the glob `armorer/**/source/**` of `aa317ea` turns off Biome's JS lint and Ruff there.

### 2. The resolver

| Option | Correct | Essential | Consistent |
| --- | --- | --- | --- |
| A Go subset written here, after the prototype (chosen) | the prototype passed three crits | about the prototype's 105 lines | the language of ADR 0020 |
| `bennypowers.dev/asimonim` v0.3.5 | no: `config/resolver_doc.go`, `ExtractSourcePaths`, collects the files of every context and applies no input (verified) | GPL-3.0, pre-1.0, a language server and tree-sitter in its `go.mod` | — |
| Terrazzo 2.11.0 | "Full support for the DTCG v2025.10 spec, including resolvers" (its CHANGELOG at 2.0.0) | removes the resolver | JavaScript, against ADR 0020 |

- Why it wins: no Go library resolves a resolver document (`WebSearch` and the module proxy, 2026-12-21).
- The interface, sketched for `/implementa` (the names belong to the code):
  - `Load(fs.FS, name)` reads the resolver file and every file any context names. It checks each one statically (version, contexts, defaults, inline names, pointers, cycles of sets) before any resolution. Callers pass `os.OpenRoot(dir).FS()`, which refuses escapes by symbolic link (`go doc os.Root.FS`).
  - `Modifiers()` lists the modifiers with their contexts and default, so the permutations are read from the document and never written by hand.
  - `Resolve(Input)` takes `type Input map[string]string` and works in the Resolver's order (6.1 to 6.4): it validates the input, applies the order, merges with the last occurrence winning, resolves aliases, then types the values.
  - It returns the tokens sorted by path, `$root` kept in the path (Format 2025.10). Each token holds its type, its OKLCH value, its description, its first alias and the primitive it ends on.
  - Errors are one `*Error` with a `Kind` enumeration, checked by `errors.As`, as the shared lint's err113, errorlint and exhaustive rules ask.
- A non-string input cannot be written in a `map[string]string`. The compiler meets "Tools MUST throw an error if an input contains a non-string value", with no runtime check (principle 8).
- Inputs are case-sensitive: the Resolver says they "SHOULD be case-insensitive", and tools "MAY" decide (`dtcg-resolver.txt`). Strict, by principle 11, so `Theme` is refused.
- An override beside `$ref` replaces its keys shallowly: "tools MUST flatten these shallowly" (Example 12).
- `$defs` is accepted and ignored: tools "MUST NOT throw an error when encountering $defs".

### 3. Decoding

| Option | Correct | Essential | Consistent |
| --- | --- | --- | --- |
| `encoding/json` | silent fallbacks: duplicate names, case-insensitive matching, unknown keys ignored (verified in `go doc`) | std | — |
| `encoding/json/v2` with `RejectUnknownMembers` (chosen) | duplicates, case variants, invalid UTF-8 and unknown members refused (reproduced) | std | stable in Go 1.27.5: `JSONv2: true` in the baseline of `src/internal/buildcfg/exp.go`; 45 lines of `api/go1.27.txt` (verified) |
| a `jsontext.Decoder` stream | the same, with byte offsets | more code | std |

- The resolver document decodes into closed structs. A field that may be absent, such as `default`, is a pointer, so an absent value never becomes an empty string.
- Groups decode into maps of `jsontext.Value`, walked in sorted order so that the first error is always the same. The entries of `sources`, `contexts` and `resolutionOrder`, and token values, are tagged unions.
- The static level stays: Biome's `noDuplicateObjectKeys` refuses a duplicate `$value` in `task check` (reproduced).
- A correction: this design first read `json/v2` as experimental, from the build tag `goexperiment.jsonv2` of `src/encoding/json/v2/arshal.go`. That experiment is on by default in 1.27.5, so the reading was wrong.

### 4. Validation against the official schemas

| Option | Correct | Essential | Consistent |
| --- | --- | --- | --- |
| None | ADR 0008 asks for "a validator" with the first increment | — | — |
| `github.com/santhosh-tekuri/jsonschema/v6` v6.0.3 in a test of the data (chosen) | draft-07, which both schemas declare. Reproduced: the five files pass; a `.` in a name, a hue of 400, `$foo`, an inline item without name or type and the version 2026.01 fail | Apache-2.0, a stable major, one dependency (`golang.org/x/text`), a file loader that never reads the network | `gomod` is a manager of `../.github/renovate.json`, with `gomodTidy` |
| `github.com/google/jsonschema-go` v0.4.4 | draft-07 and 2020-12 (`jsonschema/doc.go`) | MIT, pre-1.0 | same |
| `jsonschema` in Python through `../tools/checks` | yes | a pinned tool in a second language | static only |

- Why it wins: it is a stable major in test code only, so no third-party code sits in the resolver's path.
- The schemas, `format.json` and `resolver.json` of `https://www.designtokens.org/schemas/2025.10/`, were downloaded on 2026-12-21 and are equal to the copies of 2026-12-20. Their SHA-256:
  - `32e93b780e4e4bca778d0780cb797a560deedc470c608af16576223f7e42915f`;
  - `a5acd14318f3c347ea2d12b4ab0f873d1340e74e957c454d112672e58b1da977`.
- They are built from the community group's sources and are not kept in its repository. So they are vendored in `armorer/tokens/testdata/schemas/2025.10/`, each registered under its `$id`, and a test compares their hashes with these literals.
- Reproduced: the schemas alone let through 32 negative format fixtures and 2 negative resolver fixtures (references, cycles, type mismatches, duplicate names in `resolutionOrder`). The decoder's rules refuse them.

### 5. Conformance

- The official test suite of the community group, `test-suite/tests/2025.10` at commit `882ebd6716ab` (2026-09-08), read with `gh` and a sparse clone:
  - 220 format fixtures, 127 negative;
  - 30 resolver fixtures, 20 negative;
  - 1.3 MB, vendored in `armorer/internal/dtcg/testdata/dtcg-2025.10/`, which the Go tool ignores outside the tests.
- The test reads the manifests:
  - each negative fixture must be refused;
  - each positive one must be accepted, or refused as unsupported by a literal list of identifiers. A refusal that grows shows up in the diff of that list.
- Beside it run the prototype's 13 refusals, the Resolver's added ones and the edges, on fixtures held in memory (`testing/fstest`). The edges:
  - two contexts accepted, one refused;
  - H 359.99 accepted, 360 refused;
  - L 1 accepted, 1.0000001 refused;
  - an escape by `..` or by a symbolic link refused.
- Licence, read at the origin with `gh` (`LICENSE.md`, 2026-12-21):
  - "Contributions to Test Suites and Other Software are made under the W3C 3-clause BSD License";
  - REUSE 6.3.0 lists no SPDX identifier for it, so it enters as `LicenseRef-W3C-BSD-3-Clause`, with its text read at w3.org, through `../REUSE.toml`.
- Rejected, fetching the suite at test time: a test would read the network (principle 5).

### 6. The data's tests

All live in `armorer/tokens/tokens_test.go`, as literals (checklist, "Tests"):
- **anchors:** the five Figma cards, compared exactly;
- **rule:** H = 273.81 + 41 × (L − 0.1015) / 0.8919, and C through (0.1015, 0.0087), (0.40, 0.019) and (0.9934, 0.00448), within 0.005 and 0.00005; the name equal to L × 100;
- **grammar:** closed expressions on every resolved name, with the prototype's four bad names as negative controls;
- **tiers:** every `color.*` ends on a `primitive.*`;
- **descriptions:** one on every token (principle 3);
- **counts:** 35 primitives, 30 roles;
- **permutations:** the same roles in all 6;
- **views:** product equals evidence; light Brand equals dark Brand; Brand equals dark except `surface.page` and `mark.ring`, both `primitive.brand.void` (`.ai-docs/topics/colour.md`).

Rejected: generating the neutrals from the rule. The hand-written files are the source (ADR 0008, the user), so the test proves them in line.

### 7. Wiring into the monorepo

- **`armorer/`** is a config root of `../mise.toml`, with:
  - its own `mise.toml` (Go 1.27.5, `GOTOOLCHAIN=local`) and `mise.lock`;
  - a `Taskfile.yml` holding bootstrap, check, fmt, fmt:check, lint, lock, lock:check, outdated and `test:unit` (named so that renders join a later `test`, as in monados);
  - `scripts/` copied from the template of `../tools/monad-yamlfmt/`.
- **`../Taskfile.yml`** includes it in each aggregate.
- **Renovate:**
  - `../.github/renovate.json` relocks it;
  - `../.github/workflows/renovate.yml` allows the command by name. Today its `RENOVATE_ALLOWED_COMMANDS` admits only `(\.|monados|tools/[a-z][a-z0-9-]*)` (verified).
- **Commits:** `../tools/commits/config/commitlint.config.mjs` gains the scope `armorer`, which `scope-enum` lacks (verified), with `../CONTRIBUTING.md` ("Names", "Where Things Go") and the module list of `../README.md`.
- **Biome:** `../tools/checks/scripts/json/{fmt,lint}` leave the vendored files out, as they do `facter.json`. The vendored files stay byte for byte upstream, and the schemas fail Biome as they are (reproduced by `Plan`).
- Rejected:
  - the tasks in the root alone (principle 13);
  - a Nix flake: Armorer needs none.

## Conflicts

- Strictness over interoperability: a valid DTCG file that Armorer does not support is refused by name.
- The user's language over one toolchain end to end (ADR 0020): later JavaScript reads what Go generates.
- Principle 7 against the shared Go lint: doc comments only (the user decided, ADR 0022). Directives such as `//nolint:maintidx // <reason>` remain, as monad-yamlfmt has them.

## Pre-mortem

1. **A later increment resolves the tokens again in JavaScript.** Changed: there is one resolver, in Go, and increment 3 writes the resolved permutations as generated JSON for every other language (ADR 0020).
2. **The root wiring turns every pull request red, or Renovate cannot relock Armorer.** Changed:
   - the root `task check`, `task test:unit` and `task lock:check` run before the hand-over, now as the fast checks (the user said yes);
   - the Renovate allowlist names `armorer`;
   - the relock is proven only by the first Renovate run, a residual risk with its alert.
3. **A token of another type is signed, and the subset refuses it.** Holds as intended: the refusal names the feature, and the conformance list shows what to add.

## Doors and blast radius

- **Two-way, the repository only:** the module path, `tokens/`, the package names, and the token names in 0.x with no consumer. A rename needs only its changelog (ADRs 0011, 0012). The code is no consumer.
- **Two-way, every pull request and every bootstrap:**
  - the root Taskfile and `mise.toml`, and the commit scope;
  - Renovate's configuration and workflow, which CI never runs.

  What would tell the owner: the jobs `check`, `test`, `lock` and `commits` of `../.github/workflows/ci.yml`, and the alert of `../.github/workflows/renovate.yml`.
- **One-way, small: third-party files in a public repository**, the two schemas and the 253 fixtures. The plan:
  1. Read the licence at the origin (done, 2026-12-21).
  2. Take the bytes at the origin, pinned by SHA-256 or by commit (done).
  3. Run `reuse lint` before the push, in the fast checks.
  4. The user's yes, given on 2026-12-21.

  The backup: none is needed, since nothing is lost. The cost: they stay in the history.

## Surface

| System | Entry | Need | Threat | Test |
| --- | --- | --- | --- | --- |
| the developer's machine and CI | `github.com/santhosh-tekuri/jsonschema/v6` v6.0.3 and `golang.org/x/text`, run by `go test` | the official schemas | a malicious release | `go.sum` and the checksum database; Renovate's 7 days of release age; `go mod tidy -diff` in the lint |
| the resolver | the files it reads | the token source | a path or a link that leaves the folder | `os.Root`, and its refusal test |
| the repository | two schemas and 253 fixtures | conformance | none: data, never run | `reuse lint` |

## Data and code

- No deployment. `armorer/tokens/` is the data, the policy: names, values, modifiers and order. A new theme or context is a change of data only.
- `internal/dtcg` holds the mechanism, with no literal of Armorer.

## Tests

| Test | Level | Where | Confirms |
| --- | --- | --- | --- |
| Biome format and lint of the token files, duplicate keys included; `reuse lint` | static | the fast checks, CI `check` | Choices 3 and 5 |
| golangci-lint and `go mod tidy -diff`; `lock:check` | static | the fast checks, CI `check` and `lock` | Choice 7, ADR 0022 |
| Duplicates, case variants, invalid UTF-8, unknown members | unit | `task test:unit`, CI `test` | Choice 3 |
| The official suite against its manifests and the unsupported list | unit | same | G3 |
| The 13 refusals of the prototype, the added ones, the edges, Example 12, a changed order seen, `$defs` ignored, two resolutions identical | unit | same | G3 |
| A non-string input | build | the compiler | Choice 2 |
| The files against the official schemas with a negative control each; the schemas' SHA-256 | unit | same | G2 |
| Anchors, rule, grammar, tiers, descriptions, counts, permutations, views | unit | same | G4 |

All of it runs on the user's machine in seconds, and none is a long test. Not covered by CI: the Renovate relock, until its first run.

## Plan

1. **The DTCG mechanism.**
   - `armorer/go.mod` (`github.com/andreaaazo/monad/armorer`, Go 1.27, no dependency yet), `mise.toml`, `mise.lock`, `Taskfile.yml`, `scripts/` from the template.
   - `armorer/internal/dtcg/`: the decoder, the subset, the refusals, `Load`, `Modifiers` and `Resolve`, with its tests on fixtures in memory and the official suite in `testdata/dtcg-2025.10/`.
   - Root: `../mise.toml`, `../Taskfile.yml`, `../.github/renovate.json`, `../.github/workflows/renovate.yml`, `../tools/commits/config/commitlint.config.mjs`, `../CONTRIBUTING.md`, `../README.md`, `../REUSE.toml` and `../LICENSES/LicenseRef-W3C-BSD-3-Clause.txt`, `../tools/checks/scripts/json/{fmt,lint}`.
   - Docs:
     - "Commands" (`task test:unit`) and "Map" of `CLAUDE.md` and `AGENTS.md`;
     - `.ai-docs/overview.md`: the module, its layer table, its boundaries, and "Checks", whose line on commit `0571be449dd1` ends;
     - `.ai-docs/code/internal/dtcg.md`: the subset, the refusals, `$defs`, the suite, its commit and licence;
     - `.ai-docs/code/scripts.md`;
     - `.ai-docs/sources.md`: Go 1.27.5, the suite;
     - `../monados/claude_docs/topics/ci/checks.md` and `renovate.md`, which keep the CI docs of the whole repository.
   - ADRs 0020, 0022, 0023.
2. **The colour token source.**
   - `armorer/tokens/`: the five files, each with its `.license`; `testdata/schemas/2025.10/`; `tokens_test.go`.
   - `armorer/go.mod` and `go.sum`: `github.com/santhosh-tekuri/jsonschema/v6` v6.0.3.
   - Root: `../REUSE.toml` and the Biome exclusion, for the schemas.
   - Docs:
     - `.ai-docs/code/tokens.md`, with the SHA-256 of the schemas;
     - `.ai-docs/sources.md`, the validator;
     - "System" of `.ai-docs/topics/design.md`: the token files live in `armorer/tokens/`.

Each is green and reverted alone. The second needs the first.

## Rollout

| Increment | How it takes effect | Coexistence | Checks after the merge | Roll back when |
| --- | --- | --- | --- | --- |
| 1 | the merge to the default branch; nothing is deployed or published as a version | none | `gh run list --workflow ci.yml --branch main --limit 1` shows success; `task test:unit` in `armorer/` | an Armorer task red on the default branch, or a Renovate alert on `armorer/mise.lock`: revert |
| 2 | the same | the mechanism of 1 stays | the same | the same |

## To decide

| Question | Recommendation | Answer of the user |
| --- | --- | --- |
| Principle 7 against the shared Go lint, which demands doc comments | doc comments only, as the Go form of a schema's description | the same: ADR 0022 |
| Publishing the official DTCG schemas and test suite (a one-way door) | approve | approved |
| The shape of the module, a new pattern | approve | approved: ADR 0023 |
| Proposal: the fast checks of `CLAUDE.md` and `AGENTS.md` gain `task --dir .. check`, which would have caught the formats and the two missing licence headers of `2a73601` | add it | added |

## Independent design

`Plan` chose otherwise in nine places. The choices changed:
- `encoding/json/v2` for decoding, which this design had read as experimental (Choice 3).
- The schemas in a test of the data, not in the resolver's path, which keeps third-party code out of it (Choice 4).
- The mechanism before the data, so that no commit holds data whose aliases are unchecked.
- `test:unit` as the task's name.
- `$extensions` and `$deprecated` refused by name, and `$defs` accepted.
- The views test.
- `os.Root`.
- The Biome exclusion through the scripts, after `facter.json`.
- Conversion entering with increment 2, not 3.

It found what this design had missed: the commit scope, the Renovate allowlist, and the docs outside the harness. This design kept two things `Plan` could not reach without the web: the official test suite, and the licence read at the origin. Its option F, a schema of Armorer's own, is rejected, because the licence allows redistribution.

## Independent critique

- Level: full, because it adds a published token interface (`.ai-docs/critique.md`).
- No critic ran: at the full level the two critics of `/revisiona` read this design, and ADRs 0020, 0022 and 0023 are `PENDING`.
- Plan: 12 options this design had not found (above). Cost: 374,783 tokens, 25 minutes.

## Sources

- Figma *Personal Brand → Main* through the Figma MCP, 2026-12-21: Color Specification `579:1150` (five cards, values equal to the anchors), Visual Alignment `596:3077`, Strategic Foundations `596:198`.
- Go 1.27.5 through mise:
  - `go help packages`, `go help test`, `go doc encoding/json/v2`, `go doc os.Root.FS`;
  - `src/internal/buildcfg/exp.go` (`JSONv2: true`), `api/go1.27.txt`, `src/encoding/json/v2/arshal.go`.
- golangci-lint 2.16.0 with `../tools/checks/config/go/golangci.yml`, Biome 2.6.11 with `../tools/checks/config/json/biome.json`, REUSE 6.3.0 (`reuse supported-licenses`), Task 3.55.0, gh 2.107.0: each run on 2026-12-21.
- From the module proxy, 2026-12-21:
  - `github.com/santhosh-tekuri/jsonschema/v6` v6.0.3 (`h1:1EYB5IzjZawrrnELUi78f9fPu57HuXjmddZPjrls/28=`, README and LICENSE);
  - `github.com/google/jsonschema-go` v0.4.4;
  - `bennypowers.dev/asimonim` v0.3.5;
  - `github.com/xeipuuv/gojsonschema` v1.2.0, of 2019-10-15.
- From npm, 2026-12-21: `@terrazzo/parser` 2.11.0 (its CHANGELOG), and `style-dictionary` 5.8.1, whose `lib/` names no `resolutionOrder`.
- DTCG:
  - the schemas at `designtokens.org/schemas/2025.10/`, 2026-12-21;
  - the Format and Resolver texts saved on 2026-12-20 (Example 12; "Preserve Token Properties"; `$defs`; case of inputs);
  - `design-tokens/community-group` at `882ebd6716ab`: `LICENSE.md`, `test-suite/README.md`, the manifests.
- The monorepo at `aa317ea`:
  - root: `mise.toml`, `Taskfile.yml`, `REUSE.toml`, `CONTRIBUTING.md`, `README.md`;
  - `.github/`: `workflows/ci.yml`, `actions/setup/action.yml`, `renovate.json`, `workflows/renovate.yml`;
  - `tools/`: `commits/config/commitlint.config.mjs`, `checks/scripts/json/lint`, `monad-yamlfmt/`;
  - `monados/claude_docs/topics/ci/checks.md`.
- `WebSearch`, 2026-12-21, for Go libraries of the DTCG Resolver.
- The `Plan` subagent's reproductions, in its scratch: json/v2's refusals, the lint on a test-only package, the five seeded schema faults, and `go-colorful` on Signal Violet.

Not verified:
- an SPDX identifier for the W3C 3-clause BSD License in a later SPDX list;
- `github.com/kaptinlin/jsonschema`, not read;
- the meaning of mise's `config_roots`, inferred from the five roots that use it;
- the Renovate relock of `armorer/`, until its first run.
