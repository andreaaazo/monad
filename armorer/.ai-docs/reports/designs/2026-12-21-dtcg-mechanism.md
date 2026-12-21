<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of the DTCG mechanism, 2026-12-21

- Skill: /progetta
- Commit: `723442d` in the worktree `.claude/worktrees/crit-colour-foundations-3`. The change lands on the default branch, read at `7db9ba4`.
- Designs: increment 1 of `.ai-docs/reports/systems/2026-12-21-colour-engine.md`.
- Answers: the six points of the stopped second review of `.ai-docs/reports/designs/2026-12-21-colour-token-source-and-resolver-2.md`, listed in that increment. It replaces the first pull request of that design, called "design -2" here; its second pull request is now increment 3 of the engine.

## Summary

- A Go package, `armorer/internal/dtcg`, reads a DTCG resolver document and its token files, those written by hand and those generated alike, and resolves them for a theme and a context. What Armorer's files do not use is refused by name.
- It is smaller than in design -2: fewer features of the resolver document, fewer kinds of error, a smaller result. The engine needs it to merge files of different folders that share a group, and to say clearly that a generated file is stale; both are proven here on the signed tokens.
- Three pull requests: the check that Renovate relocks every module; the Go settings of the modules that exist; then the module of Armorer. Level: full.

## Goals

DTCG is the format of the Design Tokens Community Group. A resolver document is its file that says which token files make each theme and context.

The problem: the engine's first stage has no reader. Every later increment (the neutral generator, the token source, contrast, provenance, CSS) reads the resolved tokens through this one.

| Goal | Met when |
| --- | --- |
| G1. The files of the engine resolve, authored and generated alike | a set of two files in two folders that share a group resolves to both; on the signed tokens, with the 22 neutrals moved to a generated file, the 12 combinations of input resolve as before the move (reproduced here; the literal test comes with the data, increment 3) |
| G2. A fault is refused for its own reason, and an unused feature by its name | each fixture of the official suite has its expected kind, and each rule the suite cannot reach has a fixture of ours, tested just past its edge |
| G3. A generated file that is stale is a clear error, not a blocked start | a document whose alias has no target loads, and resolving it names the role and the missing step |
| G4. No Go setting of the machine changes a result in silence | in each Go module of the repository, hostile values of the five settings of Choice 6 do not reach `go`, and a check fails when a line is deleted |
| G5. No module can be left out of Renovate's relock | a check fails on a module of `../mise.toml` that Renovate does not relock |

The request as a hypothesis, part by part:

| Part | Holds | What the design does |
| --- | --- | --- |
| The mechanism is the first increment | yes: every other stage reads through it | — |
| "It also reads the generated sets" | yes, with no feature for them: to the reader a generated file is a DTCG file | two properties are pinned by tests (Choice 1) |
| It answers the second review's six points | in part: the fourth, and the tests of the first two, speak of data this increment does not hold | "The six points", below |
| `evidence` as the default, `light` as a fallback | yes: ADR 0025 | the mechanism applies the default a document declares; which ones is data |
| The engine's order: the generator, then the token source | no: the generator writes the steps the roles reference, and the roles come one increment later | "For the next increments", below |

Asked of the user in this run: "To decide". Answered with the request: roles by hand with constraints as checks, confirmed on the corrected comparison (ADR 0024); `evidence` and `light` (ADR 0025).

## Non-goals

- **Token data, the neutral generator, contrast, provenance, CSS:** increments 2 to 6 of the engine.
- **A list of the references, or of the file each token comes from:** the generator and the provenance will need them; each enters with its first reader (principle 10).
- **The official schemas and their validator, and the lint rule that keeps the validator out of the resolver:** they serve the token files, so they enter with them, in increment 3. With no dependency in `go.mod`, the rule would refuse nothing.
- **Gamut and colour conversion:** increment 2.
- **DTCG features no file uses,** refused by name (Choice 3). Each enters with the first file that uses it.
- **The Go settings that fail loudly,** such as `GOOS` and `GOARCH` (Choice 6).

## Choices

Weights, stated once: correct to the standard, refusing by name (principle 11): 30; essential only (principles 8, 10): 25; the lowest test level (principle 4): 20; consistent with the monorepo (principles 13, 14): 15; reversible (principle 17): 10.

### 1. What the engine asks of the reader

A set of the engine has two sources, `primitive.tokens.json` and `generated/neutral.tokens.json`, which share the group `primitive`. Design -2 had one file per set.

| Option | Correct | Essential | Testable |
| --- | --- | --- | --- |
| Each file is valid alone; tokens merge by path; the sets declare each token once, and only a context overrides; a path that is a token in one file and a group in another is refused after the merge (chosen) | a stricter subset of Resolver 4.1.4, never a different result | one map per file | fixtures in memory |
| The same, but the last declaration wins in a set too | to the letter of 4.1.4, "if a token is declared multiple times, the last occurrence in the array will be the final value" | one check less | same |
| Merge the trees first, then read types, so that a type can come from another file | to the letter of 6.2, "behaves the same as if it were one source" | the merge of groups, which DTCG does not define for `$description` or `$type` | same |

- **Why it wins:**
  - A file that needs another to know its type cannot be read or checked alone. It is refused as `MissingType`, naming the file.
  - A neutral written by hand beside the generated one would win or lose by the order of the files, with no word (principle 11). It is refused as `Unsupported`, naming the token.
  - The signed files pass, and the counts of the suite do not change (reproduced).
- **The runners-up:** the second wins the day a set must lay a decision over a generated value; the third, when a file of ours must inherit its type from another.
- **A context may override,** and its last declaration wins: `brand` lays two tokens over the dark theme. The whole token is replaced, its description too.
- **Aliases resolve only in `Resolve`,** as Resolver 6.3 asks ("Aliases MUST NOT be resolved until this step"). A generated file that misses a step still loads, and the error names the role: `MissingTarget`, at the path of the role, with the missing step.
- **A file named and absent** stops `Load`, as `Read`, naming the file. The reader does not know which files are generated.

### 2. The interface

```go
func Load(dir, name string) (*Document, error)
func (d *Document) Modifiers() []Modifier
func (d *Document) Resolve(input Input) ([]Token, error)

type Input map[string]string
type Modifier struct { Name string; Contexts []string; Default string }
type Token struct { Path, Description, Alias string; Color Color }
type Color struct { Lightness, Chroma, Hue float64 }
type Error struct { Kind Kind; File, Path, Detail string; Err error }
```

The names are the code's. A default is empty when the document declares none, and no context may have an empty name.

| Option | Correct | Essential | Testable |
| --- | --- | --- | --- |
| Design -2: also the type, and the primitive each token ends on | yes | the type is always colour; the 62 aliases of the signed files all point to a primitive directly, so the last field repeats `Alias` | same |
| The above (chosen) | yes | what increment 3 reads | same |
| Also the source file and the list of references | yes | read by nobody yet | untested by use |

- **`Load` opens `os.OpenRoot(dir)` itself** and closes it before it returns; an unexported `load(fs.FS, name)` serves the fixtures in memory. `os.Root` refuses a link that leaves the folder (`go doc os.Root`, Go 1.27.5). The runner-up, taking a `*os.Root`, wins when a caller already holds one.
- **`Resolve`** checks the input, applies the declared defaults, merges in `resolutionOrder`, refuses a token that is also a group, then follows the aliases. Its result is sorted by path. Inputs are case-sensitive (5.1: "tools MAY make individual decisions").
- **One `*Error`** with one kind per rule, matched by `errors.As`.

### 3. The subset

- **Of the token files,** as in design -2: colour in OKLCH with three components; aliases in braces; `$root`; `$type` inherited from a group of the same file; `$description`; `$schema` at the root, equal to the official URL.
- **Of the resolver document, less than in design -2.** Armorer's document holds sets and modifiers under their names, each source a file, and an order of references to them. So these are refused as `Unsupported`, by name:
  - tokens written inside the document;
  - a set or a modifier written inside `resolutionOrder`;
  - a set that references a set;
  - members beside a `$ref` (Resolver 4.2.2);
  - a token that two files of the sets declare (Choice 1);
  - `$extensions`.

| Option | Correct | Essential | The suite, 147 negatives |
| --- | --- | --- | --- |
| Design -2: all of these supported but `$extensions` | wider | a merge of members, a cycle of sets, three kinds more, and their fixtures, for no file of ours | 42 for their own fault, as modelled |
| Only what a file of ours uses (chosen) | the rest refused by name | the least code that reads the engine's files | 39 for their own fault, 108 by the feature's name, none accepted (reproduced with a prototype) |

- **Why it wins:** ADR 0023 already says "the subset Armorer uses", and design -2 left the resolver document out of its own rule.
- **What it loses:** six faults of the suite are now masked by an unsupported feature: five on items written inside `resolutionOrder`, one on a cycle of sets. They are faults of features the reader does not have.
- **The runner-up** wins the day a context reuses a set by reference, as `brand` could reuse the dark theme. Today it names the same file twice.
- **`$defs`** is accepted and ignored: tools "MUST NOT throw an error when encountering $defs" (4.5).

### 4. The order of the checks, and the kinds

Structure first, then what is unsupported, then values, so that a fault is named for itself:

1. **The document, decoded** into closed structures by `encoding/json/v2` with `RejectUnknownMembers`, which also refuses duplicate names and invalid UTF-8.
2. **Its structure:** `$schema`; the version; an order that is not empty; sources and contexts present; at least two contexts, the default among them; each `$ref` well formed and to something that exists.
3. **Its unsupported features.**
4. **The files:** a path that leaves the folder, an absolute path, a remote address or a fragment is refused before any file opens. Then each is read.
5. **Each token file:** its nodes and names; the JSON type of each member; a node both token and group; its types; its unsupported members; its values, a colour's structure before its space, then its ranges.

| Pass | Kinds |
| --- | --- |
| decoding | `Syntax`, `UnknownMember`, `MemberType`, `MissingMember` |
| the document | `Schema`, `Version`, `EmptyOrder`, `ContextCount`, `DefaultOutside`, `ModifierReference`, `InvalidReference` |
| the files | `Escape`, `Read` |
| the token files | `InvalidName`, `TokenAndGroup`, `MissingType`, `InvalidType` |
| the values | `InvalidAlias`, `InvalidValue`, `Range`, `MissingTarget`, `Cycle` |
| the inputs | `UnknownInput`, `UnknownContext`, `MissingInput` |
| everywhere | `Unsupported`, with the feature as DTCG writes it |

- An unknown `$` member is `UnknownMember` on a token and `InvalidName` in a group, where it reads as a name.
- A space inside braces is a part of a name, so `{ colors . color }` is `MissingTarget`, not `InvalidAlias`.
- **Decoding:** `encoding/json/v2` is stable in Go 1.27.5. The older `encoding/json` accepts duplicate names and names that differ by case, in silence.

### 5. The official suite

The user keeps it, with one expected kind per fixture (ADR 0023).

- **What enters:** `test-suite/tests/2025.10` of `design-tokens/community-group` at `882ebd6716ab`, as `armorer/internal/dtcg/testdata/dtcg-2025.10/`: 250 fixtures and 3 manifests, 186,556 bytes, byte for byte.
- **Its integrity:**
  - the digest: in the folder, `find . -type f -print0 | LC_ALL=C sort -z | xargs -0 sha256sum | sha256sum` gives `a54c774aedba3a4a94b82d7578918a2f40036d27399a56eebadd617e1f03b53b`, and the test computes the same;
  - the tree: once committed, `git rev-parse HEAD:armorer/internal/dtcg/testdata/dtcg-2025.10` gives `cded54ae797cc75000fd1c479ace47cf7ab59db3`, the one upstream.
- **Its licence:** the W3C 3-clause BSD License, by `LICENSE.md` of the group, as `LicenseRef-W3C-BSD-3-Clause`, through `../REUSE.toml`.
- **The expectations:** `armorer/internal/dtcg/testdata/dtcg-2025.10.expected.json`, ours: one row per fixture, its kind, and for `Unsupported` the feature. The test fails on a missing row and on a row with no fixture.
  - The rows are written from each fixture's stated purpose, before the code runs, never copied from its output (a test never compares the code with itself).
  - Two rules hold whatever the rows say: a positive ends accepted or `Unsupported`, never in another kind; a negative is never accepted. So a row edited to turn the test green cannot hide a wrong reading. Reproduced: 2 positives accepted and 101 `Unsupported`; no negative accepted.
  - The prototype's rows were read here for the 39 faults of their own: 25 of the format, 14 of the resolver.
- **A format fixture** is read through a document made in memory, with one set of one file.
- **Our own fixtures,** in OKLCH, one fault each:
  - what the engine asks (Choice 1): two folders sharing a group; a token two files of the sets declare, refused; a context that overrides, the whole token replaced; a file that two contexts name; a token against a group, in both orders, and only in the combination that causes it; a type that only the other file declares; an alias to the other file; a missing step; an absent file; a cycle across files;
  - the document: `$schema`; a default outside its contexts; a reference to a missing set; a remote address; a fragment; an escape by path; each unsupported feature of Choice 3;
  - the inputs, on contexts that differ, with a default neither first in the file nor first when sorted; a changed order seen in the result; `$defs` ignored; two resolutions equal;
  - on a real folder: a link out of it refused, with `os.ReadFile` reading through the same link as the control, and a link inside it that resolves.
- **Edges,** accepted at the edge and refused just past it: L at 0 and 1; C at 0; H at 0 and 359.99, refused at 360; 3 components, 2 and 4 refused; 2 contexts, 1 refused.

### 6. The Go settings of the machine

Each variable of `go help environment` (Go 1.27.5) that can change a result was tried on a module that imports `encoding/json/v2`:

| Setting of the machine | Without protection | With the five lines |
| --- | --- | --- |
| `GOFLAGS=-run=Nothing`, in the shell or in the file `GOENV` names | green with no test run: silent. Seen today on the tests of the monadOS installer | runs |
| `GOEXPERIMENT=nojsonv2` | the build fails, blaming the standard library | runs |
| a `go.work` in a folder above, or `GOWORK` set | the tests fail to start | runs |
| `GOOS`, `GOARCH` of another platform | the test binary cannot start: loud | unchanged |
| `GODEBUG`, `GOFIPS140`, `GOAMD64`, `CGO_ENABLED`, `GOPROXY`, `GOSUMDB`, `GO111MODULE` | the same result here | unchanged |

- **The lines:** `GOENV = "off"`, `GOEXPERIMENT = ""`, `GOFLAGS = ""`, `GOTOOLCHAIN = "local"`, `GOWORK = "off"`, under `[env]`. The two Go modules of today hold only the fourth.
- **Why these five:** a person sets them for other work and forgets them, and they pass in silence or fail with a message that names something else. `GOOS` and `GOARCH` fail at once, and pinning them would fix the platform for no need.

| Where they go | One place | Essential | The reach of a mistake |
| --- | --- | --- | --- |
| In every `mise.toml` that pins Go (chosen by the user, ADR 0026) | no: five lines in three files | each module stands alone, as `GOTOOLCHAIN` today | one module |
| In the root `../mise.toml`, which every module inherits | yes | four lines, once | every Go command of the repository |
| Only in `armorer/mise.toml` | — | the least | the two other modules stay open |

- **The user's decision:** each module holds its own; the root pins no Go, so it says nothing of Go. This design had recommended the root, for one place; the check below makes up for the copies.
- **The check:** `../tools/checks/scripts/go/lint`, which `task check` runs on each Go module, seeds hostile values and reads the five back. In place of its check of `GOTOOLCHAIN` alone:

```bash
GOENV=/dev/null GOEXPERIMENT=nojsonv2 GOFLAGS=-tags=seeded GOTOOLCHAIN=auto GOWORK=auto \
  mise -C "${module_dir}" exec -- go env GOTOOLCHAIN GOENV GOEXPERIMENT GOFLAGS GOWORK
```

- It must print `local`, three empty lines, `off`. A check with no hostile value would not notice a deleted `GOFLAGS` or `GOEXPERIMENT`: on a clean machine both are empty anyway.
- **Reproduced** on a copy of the default branch, with mise 2026.12.11: it fails on both modules of today; with the lines both pass their lint and their tests; with any one of the five deleted, it fails, and shows which.

### 7. The check of Renovate's relock

Renovate updates a tool and must then rewrite the lock of each module. A module it does not know keeps a stale lock, and its first update turns red.

| Option | Correct | Essential | Lowest level |
| --- | --- | --- | --- |
| A template in `../tools/maps/templates/`, run by `contributing.tmpl` as the other checks (chosen) | for the root and each module of `../mise.toml`: `matchFileNames`, `fileFilters`, the relock command, and the workflow's permission for it | 30 lines, no new tool | static, in `task check` |
| No check, and the wiring by hand | the first live run finds the fault: loud, but it stalls the update of every tool, which travels in one group | none | none |
| A pattern in Renovate's rules that covers any module | the relock commands are literal, one per module | — | — |

- **Reproduced** on the default branch at `7db9ba4`, with gomplate 5.3.1: it passes for the six roots of today and leaves `CONTRIBUTING.md` unchanged. With `armorer` added to `config_roots`, it fails four times in turn, until the file name, the lock, the command and the permission are there. It fails when a command of today is removed.
- **It has an end.** The note at the top of `../README.md` removes `postUpgradeTasks` and `RENOVATE_ALLOWED_COMMANDS` once Renovate installs `uv` itself (renovate#47884, open on 2026-12-21). The same steps must then delete this check, so pull request 1 adds it to them. If that release ships first, this pull request is not built.

### 8. The wiring of the module

As design -2, Choice 9, checked again on the default branch:

- `armorer/mise.toml`, with the five lines of Choice 6.
- `armorer/scripts/{bootstrap,lock,outdated,test}`, from `../tools/monad-yamlfmt/scripts/`, with no `build`; `armorer/Taskfile.yml` with the tasks of its siblings, and `test:unit`.
- Root: `../Taskfile.yml`, each aggregate; `../mise.toml`, `config_roots`.
- Renovate: `../.github/renovate.json` and `RENOVATE_ALLOWED_COMMANDS` in `../.github/workflows/renovate.yml`.
- The suite stays out of Biome: one pattern in `../tools/checks/scripts/json/{fmt,lint}`, beside `*.sops.json`, which the default branch added since.
- Commits: the scope `armorer`, in `../tools/commits/config/commitlint.config.mjs` and `../CONTRIBUTING.md`.
- `CLAUDE.md` and `AGENTS.md`, "Commands": the unit tests, `task test:unit`; the verify, `task --dir .. verify`, then the check of the title.

## The six points

| # | The point | Where it goes | The answer |
| --- | --- | --- | --- |
| 1 | The defaults were not signed | here, as a decision; increment 3, as data and test | ADR 0025: `evidence`; `light` after the reader's choice and the system's |
| 2 | Nothing checks the changelog line | here, as a line of the review; increment 3, as a test | the user added the line to the checklist of `/revisiona` ("To decide"). A test can compare names with the changelog, never a changed value or meaning |
| 3 | Settings of the Go of the machine leak in | here | Choice 6, for every Go module of the repository: pull request 2 |
| 4 | The role table names no combinations | increment 3 | its table is asserted on the six combinations of theme and context. Reproduced here: `brand` resolves alike under both themes |
| 5 | The check of the maps could ship alone | here | it does: pull request 1 |
| 6 | ADR 0023 copies counts | here | its counts of the suite give way to the file and the test that hold them |

## For the next increments

What this design found and does not settle:

- **Increments 2 and 3 of the engine, their border.** The generator takes "the steps the role files reference", and those files enter in increment 3. So increment 2 ships the rule's file, its schema and the generator as a function of the steps, tested against the 22 signed values; the generated file, its task and its check enter with the roles, in increment 3.
  - The other order, the token source first with the 22 neutrals by hand, then the generator, was weighed. It is simpler to start, but copies 22 derived values by hand for one increment, against the engine the user chose.
- **The generator never reads its own output.** The roles and contexts name exactly the 22 signed steps (reproduced), so it reads the authored files alone, one by one. `Load` already reads each file alone: that step is exported when the generator needs it, and no second reader is written.
- **Floating point.** Go may fuse a product and a sum into one operation on some processors, with a different last digit; an explicit `float64(…)` prevents it (the Go specification, "Floating-point operators"). A file identical on every machine needs it, or a proof that rounding hides it.
- **No output calls `Resolve` with an empty input.** It would ship light with evidence alone, and lose the preference of the system. The increment of the CSS tests the order of ADR 0025.
- **"HEX fallbacks"** in the engine's G2 can only be a value of the CSS: the token files hold no `hex`, and the reader refuses it.

## Conflicts

- Strictness over reach: a valid DTCG file Armorer has no use for is refused by name.
- Essential over the coverage of the suite: 39 faults of their own, where design -2 modelled 42.

## Pre-mortem

1. **A second reader of tokens appears in JavaScript,** for the renders or Figma. Kept: one resolver, in Go; every other reader takes the resolved views the engine writes (ADR 0024).
2. **The subset is too small, and each increment widens it.** Changed: the signed files of today, split as the engine asks, were read by a prototype of exactly this subset, in the 12 combinations of input, with no refusal.
3. **The expectations become a copy of what the code says,** rewritten whenever the test is red. Changed: each row is written from the fixture's stated purpose, and the two rules of Choice 5 hold whatever the rows say.

## Doors and blast radius

- **One-way, small: third-party files in a public repository,** 253 files of the suite. Approved by the user twice (ADR 0023). The plan: read the licence at the origin; take the bytes at the pinned commit; check digest and tree; `reuse lint` before the push. Nothing can be lost, so there is no backup. The schemas wait for increment 3, under the same approval.
- **Every other choice is a two-way door.** `internal/` cannot be imported from outside the module, so no name of the interface is published.
- **Blast radius:** the CI of every pull request, through the root tasks, the maps check, the Go lint and the JSON checks; every Go command of monadOS's installer and of `monad-yamlfmt`; every bootstrap; Renovate's updates. No deployment: the installer is built by Nix, which does not read `mise.toml`.
- **What would tell the owner:** the jobs Checks, Test, Lockfiles and Commits of `../.github/workflows/ci.yml`, and the alert of the Renovate workflow.

## Surface

| System | Entry | Need | Threat | Test |
| --- | --- | --- | --- | --- |
| the reader | the files a document names | the token source | a path or a link that leaves the folder | `os.Root` in `Load`, and its test on a real link |
| Renovate | one more command it may run, the relock of `armorer` | the lock of the module | a command wider than its need | the exact name in the workflow, and the maps check |
| the repository | 253 files of the suite | conformance | none: data, never run | `reuse lint`, the digest |

No dependency enters: `armorer/go.mod` requires nothing.

## Data and code

One deployment, none. The module holds the mechanism, with no value or name of Armorer's tokens; the policy is the resolver document and its files, in increment 3.

## Tests

| Test | Level | Where | Confirms |
| --- | --- | --- | --- |
| The maps check over each module | static | `task check`, CI Checks | Choice 7, G5 |
| `reuse lint`; the Go lint; `go mod tidy -diff`; `lock:check` | static | `task check`, `task lock:check`, CI | Choices 5 and 8 |
| The five settings, under hostile values, in each Go module | static | `task check`, CI Checks | Choice 6, G4 |
| Decoding: duplicates, case, UTF-8, unknown members | unit | same | Choice 4 |
| The suite: one row per fixture, none left over; its digest | unit | same | Choice 5, G2 |
| Our own fixtures and edges | unit | same | Choices 1 to 4, G1, G3 |
| The link on a real folder, with its control | unit | same | Choice 2 |
| An input that is not text | build | the compiler | Choice 2 |

All of it runs on the user's machine, the unit tests in seconds. Nothing is left to CI alone.

## Plan

1. **The relock check,** `ci(maps): …`. A work of its own, in its own worktree.
   - `../tools/maps/templates/modules.tmpl`, new; `../tools/maps/config/gomplate.yml`, the data source `mise.toml` and the template; `../tools/maps/templates/contributing.tmpl`, one line.
   - Docs: `../CONTRIBUTING.md`, the row of `tools/maps/`; the description of its task; `../monados/claude_docs/topics/ci/renovate.md` and `checks.md`, which keep the CI docs of the repository.
   - `../README.md`, the note on Renovate: its steps delete this check too.
   - Proof: a seeded module in a scratch copy, its four messages recorded.
2. **The Go settings,** `fix(mise): …`. A work of its own; it does not need the first.
   - `../monados/mise.toml` and `../tools/monad-yamlfmt/mise.toml`: four lines each.
   - `../tools/checks/scripts/go/lint`: the check of Choice 6 in place of the one of `GOTOOLCHAIN`, its help and its message.
   - Docs: `../monados/claude_docs/code/scripts.md` and `../monados/claude_docs/sources.md`, which name `GOTOOLCHAIN` alone.
   - Proof: in a scratch copy, each line deleted in turn, the lint red each time.
3. **The module and the mechanism.** After the first two, which hold it.
   - `armorer/go.mod`, `mise.toml`, `mise.lock`, `Taskfile.yml`, `scripts/`.
   - `armorer/internal/dtcg/`: the code, its tests, `testdata/dtcg-2025.10/`, `testdata/dtcg-2025.10.expected.json` with its licence file.
   - Root: `../Taskfile.yml`, `../mise.toml`, `../.github/renovate.json`, `../.github/workflows/renovate.yml`, `../tools/checks/scripts/json/{fmt,lint}`, `../tools/commits/config/commitlint.config.mjs`, `../CONTRIBUTING.md`, `../README.md`, `../REUSE.toml`, `../LICENSES/LicenseRef-W3C-BSD-3-Clause.txt`.
   - Docs: "Commands" and "Map" of `CLAUDE.md` and `AGENTS.md`; `.ai-docs/overview.md`, with the module, its layers and its open points; `.ai-docs/code/internal/dtcg.md`, with the subset, the passes, the kinds, and what the suite does not prove; `.ai-docs/code/scripts.md`; `.ai-docs/sources.md`; `../monados/claude_docs/topics/ci/{checks,renovate}.md`, whose sentence on new modules holds only under `../tools/`.

Each is green and reverted alone. The first two do not name Armorer, and the third cannot be wired wrong without turning them red.

## Rollout

| Increment | How it takes effect | Coexistence | Checks after the merge | Roll back when |
| --- | --- | --- | --- | --- |
| 1 | the merge to the default branch; nothing is deployed | none | `gh run list --workflow ci.yml --branch main --limit 1` | the check red on a pull request that touches no module: revert |
| 2 | the same; a developer's own `go env -w` settings stop applying inside these modules | none | the same, and `task check` | a Go task of a module red on the default branch: revert |
| 3 | the same | none | the same, and `task test:unit` in `armorer/` | an Armorer task red on the default branch, or a Renovate alert on `armorer/mise.lock`: revert |

## To decide

| Question | Recommendation | Answer of the user |
| --- | --- | --- |
| The one-way door: the official suite in the public repository | keep it, with one expected kind per fixture | approved on 2026-12-21, twice (ADR 0023); not asked again |
| Where the Go settings go: the root `../mise.toml` for every module, or `armorer/mise.toml` alone | the root | neither: in every `mise.toml` that pins Go. "Inutile a root, ogni modulo/sub-module/ecc... ha il suo." ADR 0026 |
| Proposal, "Role and bar" of `/sistema-progetta`: "Each check it ran is reported whole: every failure its output records is named in the report and in the reply, those of a rejected option included." It would have caught the three constraints of version C, which the user found in `constraints.txt` | add it | added |
| Proposal, "Design system" of the checklist of `/revisiona`: "A change to a token's name, value or meaning has its line in the changelog of the system, in the same change." The critic of the stopped second review found that nothing asks it | add it | added. No case of `.ai-docs/evals/` can be seeded yet: there is no token file nor changelog to seed |

## Independent design

`Plan` designed the same increment without this draft. Both reached the same reader: the merge by path, the type each file must declare, the check of token and group after the merge, the subset, the smaller result, the lint rule that waits for a dependency, and the check of Renovate alone and first.

Its choices changed five of this design's:
- **A token declared twice in the sets** is refused; this design let the last one win, in silence (Choice 1).
- **The check of the Go settings** seeds hostile values; this design read them on a clean machine, where a deleted line does not show (Choice 6).
- **The Go settings cover every Go module;** this design had left the other two as an open point. The place is the user's (ADR 0026).
- **Two rules over the rows of the suite** (Choice 5).
- **The generator reads only authored files;** this design had it read the whole document through `Load`.

It also found that the note of `../README.md` will delete what the check of Renovate reads (Choice 7).

Where this design still differs:
- **The suite in a pull request of its own,** because it is the one-way door. Kept with the module: it is the proof of the reader, and the reader would ship one pull request without it (principle 4). A revert takes back both, and nothing is lost. It wins if the review of 253 files hides the review of the code.
- **The token source before the generator.** Kept the engine's order, with its border moved ("For the next increments").

## Independent critique

- Level: full. A one-way door, and the answers to a full review (`.ai-docs/critique.md`).
- No critic ran: the two critics of `/revisiona` read this design (ADR 0016). The stopped second review gave no verdict, so the next one is the second and last of this work.
- Plan: 6 options or facts this design had not found, and five choices changed (above). Cost: 288,615 tokens, 10 minutes.

## Sources

- The engine report and its `source/constraints.txt`; design -2; ADRs 0016, 0020 and 0022 to 0024; at `723442d`.
- The wiring of the repository, on the default branch at `7db9ba4`: the Taskfiles, `mise.toml`, Renovate's rules and workflow, `tools/maps/`, `tools/checks/scripts/`, `README.md`.
- DTCG 2025.10, read on 2026-12-21: Format and Resolver; the suite at `882ebd6716ab`.
- Go 1.27.5: `go help environment`, `go doc os.Root`, `go doc encoding/json/v2`, `doc/go_spec.html` of its installation.
- mise 2026.12.11, gomplate 5.3.1, golangci-lint 2.16.0: run in scratch copies.
- renovatebot/renovate#47884, through `gh api`, on 2026-12-21: open, last updated on 2026-12-18.
- A prototype of the reader, 582 lines of Go, outside the repository: the 12 combinations, the cases across files, the counts of the suite. It is not the code: the shared lint finds 397 issues in it, of length, names and comments.

Not verified:
- a `go.work` above a module that lists it and moves the version of a dependency in silence (inferred; `GOWORK = "off"` closes it either way);
- the W3C licence as this design reads it: taken from the review of design -2;
- the time of the new module in CI.
