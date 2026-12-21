<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of colour token source and resolver, 2026-12-21

- Skill: /progetta
- Commit: `8603bec` in the worktree `.claude/worktrees/crit-colour-foundations-3`.
- Answers: `.ai-docs/reports/reviews/2026-12-21-design-colour-token-source-and-resolver.md`, findings 1 to 26. It replaces `.ai-docs/reports/designs/2026-12-21-colour-token-source-and-resolver.md`, the photo of the first round.
- Designs: increment 1 of `.ai-docs/reports/systems/2026-12-21-colour-foundations.md`.

## Summary

- The four DTCG token files and the resolver file enter `armorer/tokens/` as the only source, with a changelog.
- A Go module at `armorer/` reads them in `internal/dtcg`. It decodes strictly with `encoding/json/v2`, then checks the subset Armorer uses (colour in OKLCH, aliases in braces) structure first, and refuses the rest by name, each refusal with its own kind.
- Proof:
  - the official DTCG suite, each of its 250 fixtures with an expected kind;
  - our own fixtures for what the suite cannot reach, and every edge;
  - literal tests of the signed role values, the anchors, the grey rule, the grammar and the defaults.
- Two pull requests: the mechanism, then the data. Level: full, as the review it answers.

## Goals

The problem: the signed colours live only in a report, read by a JavaScript prototype. No build has a source it can trust, nor a test that refuses a value breaking a signed decision.

| Goal | Met when |
| --- | --- |
| G1. The five DTCG files are the only source, with their changelog | `armorer/tokens/` holds the four `.tokens.json` files and the `.resolver.json`, byte for byte the Biome-formatted `source/tokens/` of the system's report, checked once by `cmp` at `/implementa` and recorded. `armorer/CHANGELOG.md` holds its first entry (ADR 0011) |
| G2. Each file is valid DTCG 2025.10 | each passes its official schema in a unit test, and a known-invalid document fails it |
| G3. The decoder refuses each fault of the subset for its own reason, and the rest by name | each manifest identifier of the official suite has one row of a literal expectations file, and the test fails on a missing or extra row. The modelled counts, re-measured by the code: of 147 negatives, 42 refused for their own fault (format 22, resolver 20) and 105 masked as unsupported; of 103 positives, 2 accepted and 101 unsupported, 0 refused otherwise. Every rule the suite cannot reach has a fixture of our own, and every edge is tested just past it |
| G4. The data keep the signed decisions | literal tests of the five Figma anchors, the grey rule, the chromatic names, the grammar, the 60 role values of light and dark with the Brand overrides, the modifiers and their defaults, the descriptions, and 35 primitives |
| G5. It runs where CI runs, and nothing of the machine leaks in | `task test:unit` in `armorer/`, and the verify of `CLAUDE.md` (the root `task verify`, then the title check), green; `go env GOENV` and `go env GOFLAGS` empty under mise |

Questions asked:
- during the first round: the language, the renders, the comments in Go, the publication of the DTCG files, the shape of the module (ADRs 0020 to 0023);
- in the review: the suite, kept with its fix;
- in this run: a colour engine was set aside for the signed palette as data ("procedi"); the rewrite of two commits; the rule on commit scopes (see "To decide").

The request as a hypothesis: it holds. One part does not hold as written in the system's Tests table: "the files against the DTCG schemas" in the fast checks. The schemas are not normative ("The group is currently exploring the addition of a JSON Schema", Format 2025.10). They validate Armorer's files in a unit test, and the decoder's own rules are the gate.

## Non-goals

- Contrast, CSS, fonts, renders and Figma: increments 2 to 6 of the system's plan.
- A colour engine that computes each role's step from targets:
  - the brand's colours are immutable (the cards of Color Specification);
  - the palette is signed as data (ADR 0008);
  - the user chose to go on with it on 2026-12-21.
- The OKLCH to sRGB conversion and the gamut refusal: they enter with APCA in increment 2, with an explicit tolerance. Reproduced by `Plan`: `go-colorful` v1.4.1 puts Signal Violet's linear blue at 1.000000142510, and would refuse it.
- A command or a binary: increment 3 brings the first.
- DTCG features no file uses, refused by name:
  - `$extends`, and a JSON Pointer `$ref` as a value;
  - the 12 other types;
  - the 13 other colour spaces, and `alpha`, `hex` and `none`;
  - `$extensions` and `$deprecated`, each with its trigger (Choice 3);
  - a remote URI, and a reference to part of a file.
- A rule that an alias matches its group's type: Format §5.2.2 gives an alias its target's type ("If the token's value is a reference, then its type is the resolved type of the token being referenced"), and with colour alone no mismatch can occur (`Plan`, verified).
- A version number: no release exists, so the changelog keeps "Unreleased" until one does.

## Choices

Weights, stated once:
- correct to the standard and the signed form (principles 11, 21): 30;
- essential only (principles 8, 10): 20;
- consistent with the monorepo (principles 13, 14): 20;
- the lowest test level (principle 4): 20;
- reversible (principle 17): 10.

### 1. Where it lives

As approved (ADR 0023):
- `armorer/go.mod`;
- the data in `armorer/tokens/`, with the tests of their decisions beside them;
- the mechanism in `armorer/internal/dtcg/`.

Go skips folders whose names begin with a dot (`go help packages`), so the harness folders stay out of `./...`. No folder is named `source/`: `armorer/**/source/**` turns off Biome's JS lint and Ruff there (`aa317ea`).

### 2. The resolver's interface (findings 4, 5, 26)

| Option | Correct | Essential | Consistent | Testable |
| --- | --- | --- | --- | --- |
| `Load(fs.FS, name)`, the caller passes `os.Root` (first round) | a caller can pass `os.DirFS` and read through a link (reproduced by both critics) | — | — | the guard tested only where it cannot fail |
| `Load(dir, name string)` opens `os.OpenRoot(dir)` itself; an unexported `load(fs.FS, name)` serves the fixtures in memory (chosen) | the guard is the mechanism's | std | — | a real link in `t.TempDir()` |
| `Load(*os.Root, name)` | the type refuses `os.DirFS` | std | — | same |

- **Why it wins.** `Load` reads every file in one call, so the root lives for one call and no caller can skip it. `go doc os.Root`: links "may not reference a location outside the root".
- **What `os.OpenRoot(dir).FS()` does,** reproduced on 2026-12-21 with Go 1.27.5:
  - `../outside/x.json`, `/etc/hostname`, `./a.json` and `sub/../a.json` fail as "invalid argument";
  - a link out of the folder fails as "path escapes from parent". Go exports no sentinel for that error (`Plan`, verified).
- **So the refusals split:**
  - `Load` joins each relative `$ref` to its file's folder with `path.Join` and checks it with `fs.ValidPath`. A path that leaves the folder, an absolute path, a remote URI and a fragment are refused as `Escape`, by name, before any open.
  - A link out of the folder fails inside `os.Root`, and is wrapped as `Read`.
- **The runner-up,** `Load(*os.Root, name)`, would win when a caller already holds a root, such as the generator of increment 3.
- **`Modifiers()`** lists the modifiers with their contexts and default.
- **`Resolve(Input)`** takes `type Input map[string]string` and works in the Resolver's order (6.1 to 6.4): the input, the defaults, the order, the merge (the last occurrence wins, with Example 12's shallow override), then the aliases.
  - An input absent with a default takes it, and one absent with none is refused.
  - A non-string input cannot be written in the type: the compiler meets "Tools MUST throw an error if an input contains a non-string value".
  - Inputs are case-sensitive: the Resolver says "SHOULD be case-insensitive" and tools "MAY" decide; principle 11.
- **The result:** tokens sorted by path, `$root` kept in the path. Each holds its type, its OKLCH value, its description, the first alias it names, and the primitive it ends on.
- **Errors:** one `*Error` with a `Kind`, matched by `errors.As`, one kind per rule, so that a test can tell two faults apart. The kinds (the names are the code's):

| Pass | Kinds |
| --- | --- |
| decoding | `Syntax` (not JSON, a duplicate name, invalid UTF-8), `UnknownMember`, `MemberType`, `MissingMember` |
| the resolver document | `Version`, `Schema`, `EmptyOrder`, `DuplicateName`, `InlineName`, `InlineType`, `ContextCount`, `DefaultOutside`, `ModifierReference`, `InvalidReference`, `Cycle` |
| the files | `Escape`, `Read` |
| the token trees | `InvalidName`, `TokenAndGroup`, `MissingType`, `InvalidType` |
| the values | `InvalidAlias`, `InvalidValue`, `Range`, `MissingTarget`, `Cycle` |
| the inputs | `UnknownInput`, `UnknownContext`, `MissingInput` |
| everywhere | `Unsupported`, with the feature as DTCG writes it |

### 3. The subset, and the order of its checks (findings 2, 9, 21)

- **Accepted:**
  - colour tokens in OKLCH with three components;
  - aliases in braces;
  - `$root`, `$type` inherited from a group, `$description`;
  - `$schema` at a file's root only, equal to `https://www.designtokens.org/schemas/2025.10/format.json`, or to `…/resolver.json` for the resolver file. It is a property of both official schemas, and all 250 fixtures hold it (`Plan`, reproduced). Another URL is refused as `Schema`, a nested one as `UnknownMember`, and an absent one is accepted;
  - `$defs` in the resolver file, accepted and ignored: tools "MUST NOT throw an error when encountering $defs".
- **`Load` checks in passes, each refusal on sight** (`Plan`):
  1. **The resolver document** in closed structs, with `RejectUnknownMembers`:
     - members, `$schema` and version;
     - a `resolutionOrder` that is not empty;
     - sets and modifiers, at least two contexts, the default among them;
     - `$ref` to an existing `#/sets/<n>` or `#/modifiers/<n>` only;
     - inline items with name and type, and no duplicate names;
     - no set or context that names a modifier, and no cycle of sets.
  2. **The files named:** escapes, then every read through `os.Root`.
  3. **Each token tree:**
     - node shape and names;
     - closed `$` members per node: a group has `$type`, `$description` and `$root`, and `$schema` at a file's root only; a token has `$value`, `$type` and `$description`;
     - the JSON type of each member;
     - a node that is both token and group.
  4. **Types:** a token's own `$type`, else its group's when it is no alias.
     - A name outside the 13 DTCG types is `InvalidType`.
     - Another DTCG type is `Unsupported`.
     - An alias takes its target's type (§5.2.2).
  5. **Values:**
     - an alias is `{path}`;
     - a colour has closed members, a space among the 14 DTCG spaces, and three components each a number or `none`, all checked before the space is refused;
     - then `alpha`, `hex`, `none` and any space but OKLCH are `Unsupported`;
     - then the OKLCH ranges.

  Every DTCG member outside the subset has a field of its own, so it is refused by name, never as an unknown member.
- **Triggers** (ADR 0023, "Revisit when"):
  - `$deprecated`, with its alias test, before the first persistent consumer (ADRs 0011, 0012);
  - `$extensions`, kept whole ("Preserve Token Properties"), with the first file that needs one, likely the identity of a variable in increment 6;
  - a second token type brings the type rule of §5.2.2.
- **The runner-up** defers every `Unsupported` refusal to the end of `Load`. It gives the same counts on the suite (`Plan`, reproduced). It would win if a positive fixture proved refused past its first unsupported feature.

### 4. Decoding (finding 15)

- `encoding/json/v2` with `RejectUnknownMembers`, stable in Go 1.27.5: `JSONv2: true` in the baseline of `src/internal/buildcfg/exp.go`, and 45 lines of `api/go1.27.txt`.
- It refuses duplicate names, case variants, invalid UTF-8 and unknown members (reproduced by `Plan` and critic B).
- Groups decode into maps of `jsontext.Value`, walked in sorted order. Biome's `noDuplicateObjectKeys` keeps the static level in `task check`.
- Rejected:
  - `encoding/json`, for its silent fallbacks;
  - a `jsontext.Decoder` stream: more code, for byte offsets no message needs.

### 5. Conformance (findings 2, 6, 14, 15, 19)

| Option | Correct | Essential | Consistent | Testable |
| --- | --- | --- | --- | --- |
| The suite asserted "refused" (first round) | 14 of 147 negatives test the subset (both critics) | — | — | cannot fail on most faults |
| The suite with one expected kind per identifier, under the order of Choice 3, and our own fixtures for what it cannot reach (chosen; the user kept the suite) | 42 negatives for their own fault, 105 masked by name (`Plan`'s model) | 253 files, data | left out of the formatter, as `facter.json` | unit |
| Our own fixtures alone, about 25 | each rule once | no third-party file | — | unit |

- **The suite:** `test-suite/tests/2025.10` of `design-tokens/community-group` at `882ebd6716ab` (2026-09-08), in `armorer/internal/dtcg/testdata/dtcg-2025.10/`.
  - It holds 250 fixtures and 3 manifests, 186,556 bytes.
  - Format: 127 negative, 93 positive. Resolver: 20 negative, 10 positive.
- **The expectations:** a JSON file of ours, `armorer/internal/dtcg/testdata/dtcg-2025.10.expected.json`, decoded strictly. It holds one row per manifest identifier: its kind, and for `Unsupported` the feature as DTCG writes it.
  - The test fails when an identifier has no row, or a row no identifier.
  - The rows modelled by `Plan`, re-measured by the code:
    - format, own kind: 22;
    - resolver: 20;
    - masked: type 60, `$ref` 21, srgb 6, alpha 4, hsl 3, `$extends` 3, hex 2, `$deprecated` 2, lab 1, lch 1, oklab 1, `$extensions` 1.
  - The runner-up, a literal in Go, would win if a file of data in the tests were judged a second source. It needs a `funlen` directive.
- **Our own fixtures,** in memory, in OKLCH, one fault each, where the rows show a rule masked or absent:
  - `$schema`, json/v2 syntax;
  - a default outside its contexts, a `$ref` to a missing set, a missing file, a remote URI, a fragment;
  - an escape by path and a link out of the folder;
  - the inputs (finding 5);
  - a cycle of two tokens (the suite reaches only a self-reference);
  - an untyped alias in an untyped group (§5.2.2);
  - the merge order, Example 12, a changed order seen in the result, `$defs` ignored, two resolutions identical.
- **The rules the review listed,** reached by the suite under this order, each with its row: names with `.`, `{}` or `$`, a node both token and group, duplicate names in `resolutionOrder`, a single context, a modifier naming a modifier, a version, additional properties. The runner-up adds them as about ten fixtures of our own too, if the code's rows show one masked.
- **Edges,** each accepted at the edge and refused just past it:
  - L at 0 and 1, refused at −0.0000001 and 1.0000001;
  - C at 0, refused at −0.0000001;
  - H at 0 and 359.99, refused at −0.0000001 and 360;
  - 3 components accepted, 2 and 4 refused;
  - two contexts accepted, one refused.
- **The link,** on `t.TempDir()`:
  - a relative link to `../outside` is refused as `Read`, `errors.Is(err, fs.ErrNotExist)` is false, and the outside value never appears;
  - as positive controls, `os.ReadFile` reads through the link, and a relative link inside the folder resolves;
  - an absolute link inside the folder is refused.
  - The test fails if `Load` used `os.DirFS`.
- **Integrity:** in the suite's folder, `find . -type f -print0 | LC_ALL=C sort -z | xargs -0 sha256sum | sha256sum` gives `a54c774aedba3a4a94b82d7578918a2f40036d27399a56eebadd617e1f03b53b`. That was computed upstream on 2026-12-21 and reproduced twice; the test computes the same digest over the vendored copy. At vendoring, `git rev-parse HEAD:armorer/internal/dtcg/testdata/dtcg-2025.10` must equal the upstream tree `cded54ae797cc75000fd1c479ace47cf7ab59db3`, recorded once.
- **Licence:**
  - `LICENSE.md` of the community group (2026-12-21) puts "Test Suites and Other Software" under the W3C 3-clause BSD License, and "Reports" under the W3C Software and Document License.
  - The suite is a test suite. The schemas are software of the package `schemas/`, built from `schemas/src/2025.10/` by `scripts/bundle.ts`, so both fall under the BSD licence (inferred from `LICENSE.md`, which speaks of contributions).
  - REUSE 6.3.0 has no identifier for it, so it enters as `LicenseRef-W3C-BSD-3-Clause`, with its text read at w3.org, through `../REUSE.toml`.

### 6. Validation against the official schemas (findings 16, 17, 19, 23, 26)

| Option | Correct | Essential | Consistent | Testable |
| --- | --- | --- | --- | --- |
| None | ADR 0008: "A validator and a generator, pinned, enter the project with the first increment" | — | — | — |
| `github.com/santhosh-tekuri/jsonschema/v6` v6.0.3 in the data's test (chosen) | draft-07, which both schemas declare; the five files pass; five seeded faults fail (reproduced) | Apache-2.0, a stable major; `golang.org/x/text` v0.14.0 builds into the test; `go.sum` gains the `go.mod` hash of `github.com/dlclark/regexp2` (inferred) | `gomod` is a manager of Renovate | unit, with a negative control |
| `github.com/google/jsonschema-go` v0.4.4 | draft-07 and 2020-12 | MIT, pre-1.0 | same | unit |
| A JSON Schema CLI pinned in `../tools/checks`, which already pins Python, uv and five PyPI tools | yes | no Go dependency | Renovate's `mise` manager | static, the level principle 4 prefers |

- **Why it wins:** a stable major, verified offline on the files and the seeded faults. The CLI's offline behaviour is not verified (principle 15), and ADR 0023, approved, places the validation in a test.
- **The runner-up,** the CLI, would win once a PyPI validator is verified offline on the five files and the faults. It would remove findings 16 and 17 and half of 18.
- **The validator lives only in `armorer/tokens/tokens_test.go`.**
  - A `depguard` rule in `../tools/checks/config/go/golangci.yml`, in strict mode, allows only `$gostd` and `github.com/andreaaazo/monad/armorer` to `**/armorer/internal/**`. It sits beside the rules monad-yamlfmt keeps there.
  - `$gostd` and strict mode are in depguard's README, v2.2.1, and golangci-lint 2.16.0 embeds v2.3.0 (`Plan`, verified). Whether `$gostd` covers `encoding/json/v2` is proven by `/implementa` with a seeded import in scratch.
  - The runner-up, a lax rule that denies the one module, would win if it does not.
- **The schemas** `format.json` (56,523 bytes) and `resolver.json` (70,725 bytes):
  - as served at `https://www.designtokens.org/schemas/2025.10/`, equal on 2026-12-20 and 2026-12-21;
  - equal to their sources at `882ebd6` in every validation keyword (`Plan`, reproduced);
  - vendored in `armorer/tokens/testdata/schemas/2025.10/`, each registered under its `$id`.
  - A test holds their SHA-256, `32e93b780e4e4bca778d0780cb797a560deedc470c608af16576223f7e42915f` and `a5acd14318f3c347ea2d12b4ab0f873d1340e74e957c454d112672e58b1da977`. The doc of the path names that test, with the command and the upstream origin, and copies no hash.
  - Vendoring the 22 source files of the schemas, for one commit over every third-party file, would win if the user asked for one pin. It needs 20 more files and a new yes.

### 7. The data's tests (findings 3, 5, 10, 11, 12)

All in `armorer/tokens/tokens_test.go`, as literals:
- **Anchors:** the five Figma cards, exactly.
- **Grey rule:**
  - H = 273.81 + 41 × (L − 0.1015) / 0.8919;
  - C through (0.1015, 0.0087), (0.40, 0.019), (0.9934, 0.00448), within 0.005 and 0.00005;
  - L equal to the name divided by 100, which division rounds exactly (0.58 × 100 is 57.99999999999999; reproduced on all 22 steps).
- **Chromatic names:** `math.Round(H)` equals the first segment, and L the second divided by 100. All 8 steps hold, with no H ending in .5 today.
- **Grammar:** closed expressions on every resolved name with `.$root` stripped, and on every primitive, with the prototype's four bad names as negative controls.
- **Roles:** a literal table of the 30 roles in light and dark, 60 rows, with `.$root` kept in the paths.
  - It is written from the signed table of `.ai-docs/reports/systems/2026-12-20-colour-foundations-3.md`, "Colour" (ADR 0018), and not from the files under test. Round 4 changed no value.
  - Brand is the dark column with `color.surface.page` and `color.mark.ring` set to `primitive.brand.void`.
  - It replaces the tests of views, role counts and permutations.
- **The brand primitives' claims:** a literal of 5 rows holds what their descriptions say of who aliases them, so a change of the table that breaks a description fails a test named for it. These descriptions copy derived facts (principle 9), an open point for `/sistema-progetta`.
- **Modifiers:**
  - `Modifiers()` equals context brand, evidence, product, default evidence; and theme dark, light, default light (`.ai-docs/topics/design.md`, "What is supported");
  - `Resolve(Input{})` equals light with evidence.
  - Named: evidence and product resolve alike today, both `[]`, so the literal of `Modifiers()` holds the context's default. The mechanism's test of Choice 5 proves the defaults on contexts that differ, with defaults neither first in the document nor first when sorted. A partial input takes the other default.
- **The rest:** descriptions on every token, and 35 primitives.

Rejected:
- the 90-row table, one column per view, which would win if Brand stopped being dark plus overrides;
- a golden file written by the resolver, which compares the code with itself.

### 8. The changelog (finding 1)

| Option | Correct | Essential | Consistent |
| --- | --- | --- | --- |
| No changelog (first round) | breaks ADR 0011, a decision of the user | — | — |
| `armorer/CHANGELOG.md` in the form of Keep a Changelog 1.1.0, from pull request 2 (chosen) | ADR 0011: "a rename needs only its changelog"; "The changelog starts with the first increment" | one file | a known form; no changelog in the monorepo |
| Generated from the resolved names | yes | speculative today | — |
| Release notes of `../.github/release.yml` | Armorer has no release | — | — |

- **The form:** "Unreleased" at the top, entries under Added, Changed, Deprecated and Removed. Read at the origin: `source/en/1.1.0/index.html.haml` of `olivierlacan/keep-a-changelog`, 2026-12-21.
- **Pull request 2 starts it:** under Added, the 35 primitives and the 30 roles of each view. Pull request 1 holds only `internal/`, which no consumer can import.
- **The rule:** each pull request that changes a name, a value or a meaning adds its line. `.ai-docs/code/tokens.md` says so, and the Version line of `.ai-docs/topics/design.md` names the file.
- **Residual:** no check enforces the line. The role table fails on any rename or remap, and `/revisiona` reads the changelog.
- The generated changelog would win at the first persistent consumer (ADR 0012), when each rename needs its line proven.

### 9. Wiring into the monorepo (findings 7, 8, 13, 17, 18, 20, 22, 24)

- **`armorer/mise.toml`:** Go 1.27.5; under `[env]`, `GOTOOLCHAIN = "local"`, `GOENV = "off"` and `GOFLAGS = ""`.
  - Reproduced with mise 2026.12.11: under `mise exec`, `GOENV` reads `off` and a shell's `GOFLAGS=-v` reads empty.
  - With `GOENV=off`, `go env GOENV` and `go env GOFLAGS` print empty (reproduced).
  - `go help environment`: "Setting GOENV=off in the environment disables the use of the default configuration file". An empty `GOFLAGS` alone would not override that file (`src/cmd/go/internal/cfg/cfg.go`, `Getenv`; `Plan`, verified).
  - `$GOROOT/go.env` still applies.
- **`armorer/scripts/`:** `bootstrap`, `lock`, `outdated` and `test`, from the template of `../tools/monad-yamlfmt/`, with no `build`. `test` checks, as it checks `GOTOOLCHAIN`, that `go env GOENV` and `go env GOFLAGS` print empty.
- **`armorer/Taskfile.yml`:** bootstrap, check, fmt, fmt:check, lint, lock, lock:check, outdated, `test:unit`, and `test`, which runs `test:unit` as monados does.
- **Root:**
  - `../Taskfile.yml` includes it in each aggregate, `test` and `test:unit` included;
  - `../mise.toml` adds `armorer` to `config_roots`.
- **Renovate:**
  - `../.github/renovate.json`: `armorer/mise.toml` in `matchFileNames`, the relock `env MISE_SAFE=1 mise -C armorer lock --bump`, and `armorer/mise.lock` in `fileFilters`;
  - `../.github/workflows/renovate.yml`: `armorer` by name in `RENOVATE_ALLOWED_COMMANDS`.
- **The static test of that wiring** (finding 22), in `../tools/maps`, as its other assertions (`test.Assert` in `templates/*.tmpl`):
  - a datasource `mise.toml` in `config/gomplate.yml`;
  - a template, run by `contributing.tmpl`, which asserts for the root and each entry of `config_roots` that:
    - `matchFileNames` matches `<root>/mise.toml`;
    - `fileFilters` matches `<root>/mise.lock`;
    - the exact relock command is there;
    - an entry of `RENOVATE_ALLOWED_COMMANDS` matches it.
  - Reproduced by `Plan` with gomplate 5.3.1: the four hold for the 6 roots of today and fail for `armorer` before it is wired. `/implementa` seeds a fault in scratch and records the message.
- **Commits and docs outside the harness:** `../tools/commits/config/commitlint.config.mjs` gains the scope `armorer`, with `../CONTRIBUTING.md` ("Names", "Where Things Go") and the module list of `../README.md`.
- **Biome:** `../tools/checks/scripts/json/{fmt,lint}` leave out the vendored suite and schemas, as they do `facter.json`.
- **`CLAUDE.md` and `AGENTS.md`, "Commands":**
  - the unit tests: `task test:unit`;
  - the verify: `task --dir .. verify`, then `PR_TITLE='type(scope): subject' task --dir .. lint:title`, as `../monados/CLAUDE.md` has it. It takes about 70 s, measured by its parts on 2026-12-21: check 36.6 s, lock:check 0.6 s, test:unit 29.5 s, and lint:commits.
- **The cost in CI:** each `check` and `test` job downloads `golang.org/x/text` (9,235,236 bytes) and the validator (94,453 bytes), since the setup action caches `~/.ci` and `~/.local/share/mise` only. Not measured.
- **Open points** in `.ai-docs/overview.md`:
  - caching the Go module cache, for `/devops-analizza`;
  - `GOENV` and `GOFLAGS` in the other Go modules;
  - the descriptions' derived claims (Choice 7).

## Conflicts

- Strictness over interoperability: a valid DTCG file Armorer does not support is refused by name.
- The user's language over one toolchain end to end (ADR 0020).
- Doc comments only (ADR 0022) against a short function: the shared lint's `maintidx` flags even ten lines, so `//nolint:maintidx // <reason>` directives appear, as in monad-yamlfmt.

## Pre-mortem

1. **A later increment resolves the tokens again in JavaScript.** Changed: one resolver, in Go; increment 3 writes the resolved permutations as generated JSON for every other reader.
2. **The root wiring turns every pull request red, or Renovate cannot relock Armorer.** Changed:
   - the verify is the root `task verify`, run before the hand-over;
   - the static assertion of `../tools/maps` holds the relock;
   - Renovate's allowlist names `armorer`.
3. **A signed value changes in silence.** Changed: the role table, written from the signed report, and the changelog.

## Doors and blast radius

- **One-way, small: third-party files in a public repository.** The two schemas (127,248 bytes), and the suite's 250 fixtures and 3 manifests (186,556 bytes). The plan:
  1. Read the licence at the origin (done, 2026-12-21).
  2. Take the bytes at the origin, pinned by SHA-256, by the suite's digest and by its tree (done).
  3. Run `reuse lint` in the fast checks before the push.
  4. The user's yes, given and given again in the review.

  No backup is needed: nothing is lost. The cost: they stay in the history.
- **Every other choice is a two-way door.** Revert pull request 2 before 1, which it imports; the `depguard` rule and the assertion leave with 1.
- **Blast radius:**
  - the CI of every pull request, through the root tasks, the shared lint and the assertion;
  - every bootstrap;
  - Renovate's updates, through the relock;
  - Armorer's go commands, where a developer's `go env -w` stops applying.
- **What would tell the owner:**
  - the jobs `check`, `test`, `lock` and `commits` of `../.github/workflows/ci.yml`;
  - the alert of `../.github/workflows/renovate.yml`.

## Surface

| System | Entry | Need | Threat | Test |
| --- | --- | --- | --- | --- |
| the developer's machine and CI | `github.com/santhosh-tekuri/jsonschema/v6` v6.0.3 and `golang.org/x/text` v0.14.0, run by `go test` | the official schemas | a harmful release by its author | Renovate merges updates by itself (`automerge`, `ignoreTests`, `platformAutomerge`) after 7 days of release age and the required checks, and no person reads a bump. CI holds `contents: read`. On the developer's machine the 7 days are the only control. `go.sum` and the checksum database keep the bytes, not the intent. A threat model belongs to `/security-analizza` |
| the resolver | the files it reads | the token source | a path or a link that leaves the folder | `os.Root` in `Load`, and its test on a real link |
| the repository | two schemas and 253 files of the suite | conformance | none: data, never run | `reuse lint`, and the hashes |

## Data and code

- No deployment. `armorer/tokens/` holds the policy: names, values, modifiers and order. A new theme or context is a change of data, with its changelog line and its table.
- `internal/dtcg` holds the mechanism, with no literal of Armorer.

## Tests

| Test | Level | Where | Confirms |
| --- | --- | --- | --- |
| Biome format and lint of the token files, duplicate keys included; `reuse lint` | static | the fast checks, CI `check` | Choice 4, the door |
| golangci-lint with `depguard`; `go mod tidy -diff`; `lock:check`; the maps assertion | static | the fast checks, the verify, CI `check` and `lock` | Choices 6, 9 |
| `go env GOENV` and `GOFLAGS` empty | script | `task test:unit` | G5 |
| Decoding: duplicates, case, UTF-8, unknown members | unit | `task test:unit`, CI `test` | Choice 4 |
| The suite: one row per identifier, its digest | unit | same | G3 |
| Our own fixtures, the edges, the order of passes, Example 12, `$defs`, the link on a real folder, the defaults on distinct contexts | unit | same | G3, Choice 2 |
| A non-string input | build | the compiler | Choice 2 |
| The files against the official schemas, a negative control each, the schemas' hashes | unit | same | G2 |
| Anchors, grey rule, chromatic names, grammar, the role table, the brand claims, modifiers and defaults, descriptions, 35 primitives | unit | same | G4 |

All of it runs on the user's machine: the verify in about 70 s, Armorer's unit tests in seconds. Not covered by CI: nothing named here.

## Plan

1. **The DTCG mechanism.**
   - `armorer/`:
     - `go.mod` (`github.com/andreaaazo/monad/armorer`, Go 1.27, no dependency);
     - `mise.toml` with its `[env]`, and `mise.lock`;
     - `Taskfile.yml`, and `scripts/{bootstrap,lock,outdated,test}`.
   - `armorer/internal/dtcg/`:
     - `Load`, `load`, `Modifiers`, `Resolve`, `Input`, `Error` and `Kind`;
     - its tests;
     - `testdata/dtcg-2025.10/`, vendored;
     - `testdata/dtcg-2025.10.expected.json`, ours, with its `.license`.
   - Root:
     - `../mise.toml`, `../Taskfile.yml`;
     - `../.github/renovate.json`, `../.github/workflows/renovate.yml`;
     - `../tools/maps/config/gomplate.yml` and its new template;
     - `../tools/commits/config/commitlint.config.mjs`, `../CONTRIBUTING.md`, `../README.md`;
     - `../REUSE.toml` and `../LICENSES/LicenseRef-W3C-BSD-3-Clause.txt`;
     - `../tools/checks/scripts/json/{fmt,lint}`;
     - `../tools/checks/config/go/golangci.yml` (`depguard`, so that pull request 2's dependency meets it).
   - Docs:
     - "Commands" and "Map" of `CLAUDE.md` and `AGENTS.md`;
     - `.ai-docs/overview.md`: the module, its layer table, "Checks", its open points;
     - `.ai-docs/code/internal/dtcg.md`: the subset, the passes, the kinds, `$defs`, what the suite does not prove, its commit, digest and licence;
     - `.ai-docs/code/scripts.md`;
     - `.ai-docs/sources.md`: Go 1.27.5, the suite;
     - `../monados/claude_docs/topics/ci/checks.md`, `renovate.md` and `ci.md`, which keep the CI docs of the repository, and whose sentence on new modules holds only under `../tools/`.
   - ADRs: 0020, 0022, and 0023's body as in "Independent design".
2. **The colour token source.**
   - `armorer/tokens/`:
     - the five files, each with its `.license`;
     - `testdata/schemas/2025.10/`;
     - `tokens_test.go`.
   - `armorer/CHANGELOG.md`, with its first entry.
   - `armorer/README.md`:
     - "Foundations" gains one line on `tokens/` and the changelog;
     - item 3 of "What comes next" keeps what remains: conversions, contrast, state coverage, platform values;
     - no path into `.ai-docs/`.
   - `armorer/go.mod` and `go.sum`: the validator.
   - Root: `../REUSE.toml` and the Biome exclusion, for the schemas.
   - Docs:
     - `.ai-docs/code/tokens.md`, naming the tests that hold the hashes and the table, and the rule of the changelog;
     - `.ai-docs/sources.md`, the validator;
     - "System" of `.ai-docs/topics/design.md`: the files live in `armorer/tokens/`, and the Version line names the changelog.

Each is green and reverted alone, in reverse order: 2 imports 1.

## Rollout

| Increment | How it takes effect | Coexistence | Checks after the merge | Roll back when |
| --- | --- | --- | --- | --- |
| 1 | the merge to the default branch; nothing is deployed or published as a version | none | `gh run list --workflow ci.yml --branch main --limit 1` shows success; `task test:unit` in `armorer/` | an Armorer task or the maps assertion red on the default branch, or a Renovate alert on `armorer/mise.lock`: revert, after 2 if 2 is merged |
| 2 | the same | the mechanism of 1 stays | the same | the same: revert 2 alone |

## To decide

| Question | Recommendation | Answer of the user |
| --- | --- | --- |
| A colour engine instead of the signed palette as data | the palette as data: the brand's colours are immutable | "okay va bene allora procedi" |
| Rewrite two commits of the worktree whose scope `armorer` commitlint refuses, with `repo`, content unchanged | rewrite | yes: done, the tree `28df0635…` unchanged, every commit signed, `task lint:commits` green |
| Proposal: `CLAUDE.md` and `AGENTS.md`, "A commit message is one header line, `type(scope): subject`, with a type and a scope that `../CONTRIBUTING.md` lists under "Names": …". It would have stopped those two commits | add it | added |

## Independent design

`Plan` worked the 26 findings on its own. Its choices changed nine of this design's:
- The kinds: one per rule, not one per family. A family could hide a fault behind another of the same family.
- Its measured model of the suite under the order of passes: 42 own, 105 masked. This design had estimated 45 to 50.
- The expectations as a file of ours, decoded strictly.
- The link refused by `os.Root` as `Read`, since Go exports no sentinel for the escape. This design had named it `Escape`.
- The defaults proven on a fixture whose contexts differ, since evidence and product resolve alike.
- The check of `GOENV` through `go env`, which prints empty, not `off`. This design had checked the variable.
- The verify with the title check, as monados.
- `depguard` in strict mode.
- The maps assertion built in pull request 1, where this design had left an open point.

It also found:
- that `$schema` gates every fixture;
- that §5.2.2 removes a type rule;
- the evidence of the schemas equal to their sources;
- the 5-row literal of the brand claims.

This design kept what `Plan` could not verify and verified it:
- mise exports an empty `GOFLAGS` (reproduced);
- the verify's time (measured);
- the suite's digest (reproduced, `a54c774a…`).

Where they differ, the reason stands beside each choice.

## Independent critique

- Level: full, as the review it answers (`.ai-docs/critique.md`: "A run that fixes the findings of a review has at least the level of that review").
- No critic ran: the two critics of `/revisiona` read this design, as its second and last review (ADR 0016).
- Plan: 13 options or facts this design had not found, and nine choices changed (above). Cost: 369,707 tokens, 26 minutes.

## Sources

- The review and its critics' replies, the first design, ADRs 0008, 0011, 0012, 0016, 0018, 0020 to 0023, at `47092e7`, then `8603bec`.
- Go 1.27.5 through mise, 2026-12-21:
  - `go help environment`, `go help packages`, `go doc os.Root`;
  - `os.OpenRoot` and `go env` under `GOENV=off`, reproduced in scratch.
- mise 2026.12.11: `[env]` with `GOENV = "off"` and `GOFLAGS = ""`, reproduced in scratch.
- `task verify` and its parts, measured on 2026-12-21: check 36.6 s, lock:check 0.62 s, test:unit 29.54 s. Its lint:commits failed on the two commits since rewritten.
- `../monados/CLAUDE.md`, "Commands": the verify with `lint:title`.
- `../tools/maps/config/gomplate.yml`, `../tools/maps/templates/*.tmpl`: the `test.Assert` pattern.
- `../tools/checks/config/go/golangci.yml`: the `depguard` rules.
- DTCG:
  - the suite at `882ebd6716ab`, its digest reproduced;
  - the schemas served on 2026-12-21;
  - `LICENSE.md`;
  - the Format text (§5.2.2, saved on 2026-12-20).
- Keep a Changelog 1.1.0, `source/en/1.1.0/index.html.haml`, read with `curl` from GitHub on 2026-12-21.
- The signed role table: `.ai-docs/reports/systems/2026-12-20-colour-foundations-3.md`, "Colour".
- The `Plan` subagent's reproductions and readings, named where used.

Not verified:
- that `$gostd` covers `encoding/json/v2` (proven at `/implementa`);
- the offline behaviour of a PyPI validator;
- the BSD licence as the schemas' (inferred);
- the `regexp2` line of `go.sum` (inferred);
- the counts of the suite, which come from a model and are re-measured by the code.
