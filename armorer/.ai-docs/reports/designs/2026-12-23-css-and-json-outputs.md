<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of the CSS and JSON outputs, 2026-12-23

- Skill: /progetta
- Commit: `bf58af6`
- Designs: item 3 of the "Plan" of `.ai-docs/reports/systems/2026-12-21-colour-foundations.md` ("the foundations"), and the two outputs the user decided on 2026-12-23 (ADR 0038).
- Starts after: the second pull request of `.ai-docs/reports/designs/2026-12-23-token-source.md` ("the token source"), which brings the tokens. On 2026-12-23 it was written and not committed, in the worktree `colour-tokens`; the trial of this design ran on a copy of those files.

## Summary

- Armorer writes two files from the same resolved tokens: `tokens/generated/armorer.css`, the 30 roles for a web page, and `tokens/generated/armorer.views.json`, the same roles in the six views for every other reader, in OKLCH and in HEX, with its schema.
- The mechanism goes in `internal/css/` and `internal/views/`, with one function more in `internal/dtcg` and one in `internal/oklch`. `cmd/generate/` wires them, and `scripts/generate` keeps the files in line. A real browser, pinned, proves the CSS.
- Two pull requests: the CSS with its browser test, then the JSON. Level: full.

## Goals

A role is a token that says what a colour is for, as `color.text.primary`. A view is one choice of theme (light or dark) and context (evidence, product or brand). OKLCH is the colour space of the tokens; HEX is a colour in sRGB, as `#B184FF`.

The problem: the signed colours are data that only Go code reads. A page needs CSS, and a reader that does not take OKLCH, such as Qt, needs HEX.

| Goal | Met when |
| --- | --- |
| G1. A page shows the signed colours in every combination (ADRs 0018 and 0025) | in the pinned browser, 114 combinations of the reader's choice, the preference of the system, the context and a nested section draw the 30 signed colours |
| G2. A reader without OKLCH gets the same colours | the 180 values of the JSON equal the signed OKLCH and the signed HEX, as literals |
| G3. Both outputs come from the same resolved tokens (ADR 0024) | `task generate:check` fails when a token, a writer or an output changes alone |
| G4. Only roles leave | the names in each output are the 30 roles |
| G5. The shape of the JSON is a contract | its schema accepts the file, and refuses each of 19 faults |

The request, part by part:

| Part | Holds | What the design does |
| --- | --- | --- |
| "The generated CSS, its layers, its nesting rule, its header" (item 3) | the layers, yes. The form had two faults, seen in Chromium 159 on a dark system: a page with no attribute stays white, and native controls stay light in the dark theme | keeps the colours, the layers and the nesting rule; changes the mechanism, and the page draws itself (the user decided) |
| "Its byte check" as the proof | not alone: ADR 0025 asks for the CSS "in each combination of choice and system preference, with the increment that generates it" | the browser test comes with the CSS, two increments before the foundations put it |
| Two outputs, CSS and JSON, one increment each | yes | Choices 3 to 7; two pull requests |
| The JSON is the resolved view of ADR 0024 | yes: "the resolved permutations". A DTCG file could not hold it: `.ai-docs/topics/design.md` said that those hold no `hex` | a format of ours, and that line is corrected |
| HEX, because Qt lists no OKLCH | yes, verified: `QColor::fromString` and the QML type `color` of Qt 6.12.1 take HEX and names | Choice 6 |
| No product in scope | yes, so no reader of the JSON exists yet. Principle 10 would wait for one: user's decision | the JSON carries the least a reader needs |

Asked of the user: the three questions of "To decide".

![On a dark system, the signed CSS on the left and the new one on the right. Above, a page with no attribute. Below, with the dark theme chosen.](2026-12-23-css-and-json-outputs/signed-and-new-on-a-dark-system.png)

The render: each page at 390 × 360, scale 1, one frame per case, made with `--window-size=390,360 --blink-settings=preferredColorScheme=0,hideScrollbars=false`. Its page and the new CSS are in `source/`; the signed one is `source/pages/armorer.css` of the foundations. The font is the one of the machine, so it says nothing of the type.

## Non-goals

- **Type, space and every token that is not a colour:** their foundations are not signed. The reader takes only colours today.
- **Figma Variables, the provenance, the matrix of pairs, contrast:** later increments of the engine (ADR 0024).
- **The pages, the audits and the forced colours** of the foundations, items 4 to 7 of its plan.
- **Display P3, a published package, a version, any product.**
- **What a page prints:** see "Pre-mortem", 3.

## Choices

Drivers, in order of weight: 1. exact to the signed colours and to the decisions in force; 2. one source for each fact (principle 9); 3. a fault caught early, and loud (principle 11); 4. native and essential (principles 8 and 10). A tie on the first is broken by the second, and so on.

"Tried" means in a scratch copy, on 2026-12-23, with Go 1.27.5 and Chrome headless shell 159.0.8154.112. "Read" means at its origin. The status quo is the same for all: no output exists, and G1 and G2 are not met.

### 1. Where the outputs live, and who writes them

| Option | One source | Caught early | Essential |
| --- | --- | --- | --- |
| `tokens/generated/`; `cmd/generate DIRECTORY FILE` prints one, `scripts/generate` holds the list (chosen) | one folder, one owner | yes: a difference, then "run task generate" (tried) | the licence and the skip of Biome already cover the folder |
| A folder of their own, as `outputs/` | two generated folders | the same | a second rule for licences and for Biome |
| One command for each output | yes | the same | three programs with the same reading |
| The command writes every file | yes | no difference to show; rejected in the token source, Choice 4 | a flag, and writing to test |
| Not committed, built on demand | yes | no review sees a changed value | needs a build, which does not exist |

- **Why it wins:** it extends the pattern of the token source and adds nothing to learn. `FILE` is the path inside the folder, as `generated/armorer.css`, so the command and the script share one name.
- **The order matters.** The CSS and the JSON read the generated neutrals. The script writes the neutrals first, so one run brings all in line. The check stops at the first file out of line, since the next ones would be derived from a stale one. Both tried, with a role moved to a new step. The three files take 0.25 s, warm.
- **The runner-up,** a folder of their own, wins when Armorer is published as a package.
- **Risk:** a failed run leaves the neutrals new and the CSS old. Proof: `generate:check` fails then, and the next run repairs it.
- **Confirmation:** `generate:check`, and the test of `cmd/generate` for each name, a wrong name and no output on a failure.

### 2. Which tokens leave, and who lists the views

| Option | Exact | One source | Caught early |
| --- | --- | --- | --- |
| All but the group `primitive`; the views from `dtcg.Document.Permutations()` (chosen) | yes | the document alone lists the views | a new group leaves, and is seen |
| Only the group `color` | yes | yes | a later group is left out in silence |
| Primitives too | no: "no product reads them", as their group says | yes | — |
| A literal list of six views | today | a second list | a new context is missed |
| Each writer loops on the modifiers | yes | the loop twice | yes |

- **"Permutation" is the word of the DTCG Resolver.** The matrix of pairs needs the same list later.
- **The default context is read from the document,** never written again in the command. A mutation of the first trial showed the copy: `product` in place of `evidence` passed every test, since the two are equal today.
- **The runner-up,** only `color`, wins if a group appears that must not leave.
- **Risk:** a third modifier would make two views one. Both writers refuse it by name (tried).
- **Confirmation:** the order of the permutations as a literal; the names in each output.

### 3. How the theme reaches a role

| Option | Exact | One source | Native |
| --- | --- | --- | --- |
| `light-dark(…, …)` in each role, and `color-scheme` as the only switch (chosen) | yes: 114 of 114 (tried) | each value once | yes. Baseline: widely available since 2026-11-13 (web-features `45d176f`) |
| The signed form: a block for each theme, and dark again under `prefers-color-scheme` | colours yes; native controls no | dark twice | half: `color-scheme` is needed anyway |
| `@container style()` | yes | yes | newly available since 2026-05-19 |
| `if()` | yes | yes | no: Firefox lacks it |
| One file for each theme | no: a nested section needs both (ADR 0018) | yes | — |

- **Why it wins:** `color-scheme: light dark` is ADR 0025 in one line: "If the user's preferred color scheme … is present among the listed color schemes … that's the element's used color scheme", otherwise "the first supported" (CSS Color Adjust 1, 16 December 2025). An attribute sets one scheme alone.
- **A value that a product builds on a role also follows a nested theme,** while in the signed form it keeps the theme of the page (tried: 12 wrong cases of 15 there). Under Brand it stays wrong for the page and the ring in both forms.
- **What it costs:** `getPropertyValue("--color-…")` gives the text `light-dark(…)`. A product that registers a role with `@property` freezes it at the root: a dark section then gets light ink (tried). `README.md` says both.
- **The runner-up,** the signed form with `color-scheme` added, wins for a token that is not a colour and changes with the theme: `light-dark()` takes only colours and images (CSS Color 5, 18 December 2026).
- **Risk:** the two schemes in the wrong order. No browser test can see it, since a browser always has a preference. Proof: a literal of that line, tried.
- **Confirmation:** the browser test, below.

### 4. What the style sheet says

The whole file is `source/armorer.css`: 66 lines, 3.4 kB, against 5.0 for the prototype.

| Point | Chosen | Runner-up, and when it wins |
| --- | --- | --- |
| A colour | `oklch()` alone, each number in its shortest exact form. The cards in Figma call OKLCH "Canonical" and HEX "Fallback". Baseline: widely available since 2025-11-09. Drawn, it gives the HEX of all 35 primitives at scale 1 and 2 (tried) | HEX first, then `oklch()` under `@supports`: when a browser older than 2023 is supported |
| A context | its block holds only what it changes from the default context. When its colours do not follow the theme, it fixes the scheme: Brand is `color-scheme: only dark` with 2 roles | all 29 roles that differ (`Plan`): when a context stops following a theme. Forgetting the scheme then breaks no colour, only native controls, so the fault is quieter |
| `only` | a browser may impose the scheme the reader prefers, unless `only` is there (CSS Color Adjust 1, 2.3). Without it, a light scheme imposed on Brand gives dark ink on Void Black | none |
| Which scheme a context fixes | computed: dark when its ground is darker than its ink. The same rule refuses two themes swapped | written by hand: a second place for a fact of the tokens |
| The layers | the two signed ones, with the line that orders them. Tried: with them a product's `section { … }` wins over the sheet, without them it loses | one layer: it draws the same, but undoes a signed name for nothing |
| What draws ink and ground | the signed rule, plus `:root` (the user decided) | the rule as signed: when a product embeds the file and must not paint its page |
| Names | `--color-surface-page` (ADR 0009), `data-theme` and `data-context` from the modifiers, `$root` removed. A name outside `a-z`, `0-9` and dots is refused, so two paths never give one property | a prefix `armorer-` on the attributes: when a product also uses a library with its own `data-theme` |
| `@property` | none: it breaks nested themes, see Choice 3 | with the signed form only |
| How the text is made | a `text/template` file, embedded: principle 12 forbids code assembled as text, and `../tools/maps/templates/` does the same | a tree of rules and a printer: when the sheet gains many conditions |
| The header | the licence alone. Principle 7 allows no other comment, and the folder says that the file is generated | a line "generated by" (`Plan`): when the file is read far from its folder |
| A linter of CSS | none: the browser sees more | the lint of Biome: with the first CSS written by hand |

- **Risk:** a context that follows the theme with colours of its own has no form here. The writer refuses it by name (tried), and its form is designed with the first that needs it.
- **Confirmation:** a literal sheet with invented names, the refusals, and the browser test.

### 5. The browser

**Where it comes from,** ADR 0039:

| Option | Pinned | Cost |
| --- | --- | --- |
| Chrome headless shell of Chrome for Testing, by the `http` backend of mise (chosen) | SHA-256 in `mise.lock` (tried: lock, install, `outdated`, `lock --bump` in safe mode) | 126 MB to download, 282 MB on disk |
| Chromium of nixpkgs, by a `flake.lock` in `armorer/` (`Plan`) | with its libraries | a flake, three scripts that learn it, nix to run the unit tests |
| Playwright from npm | yes | Node in the module |
| The Chrome of the runner or of the machine | no (principle 6) | none |

- **The runner-up,** nixpkgs, wins if the libraries of the system differ between machines: this browser takes them from the system. The CI image has Google Chrome, so they are there (read, not tried).

**How the test drives it:**

| Option | Tried | Cost |
| --- | --- | --- |
| `--dump-dom` on a page of ours that writes what it sees, with `--blink-settings=preferredColorScheme=0` or `1` (chosen) | both systems in 0.13 to 0.32 s | no protocol: one process, one text |
| The debugging protocol through a pipe, from Go (`Plan`) | 0.6 s | a client of the protocol to write and keep |
| `cdp.mjs` of the foundations | — | a second language now |
| A library, as chromedp | — | a dependency |
| Our own cascade in Go | — | proves our reading of CSS, not the browser's |

- **The flag names a setting inside Chromium,** read at tag 159.0.8154.112 (`settings.json5`, `preferred_color_scheme.mojom`: 0 is dark, 1 is light). It may change. The page also reports what `prefers-color-scheme` gives, and the test stops when it is not what it asked for.
- **The runner-up,** the protocol, wins when a test must press keys or force colours.

**Where it runs, and how it is updated:** with the unit tests, and by Renovate with no release age (the user decided, "To decide" 2 and 3). A job of its own would spend 70 to 90 s of setup for 0.3 s. The root `task test:unit` already means "without a virtual machine".

- **Renovate, tried with its version 44.257.9:** the manager `mise` skips the `http` backend, so a custom manager reads the line, and a custom datasource reads the Stable version. Without the exception the update is found, and stays pending for ever.
- **Risk:** the browser changes a detail that is not ours, and stops every tool update. So the test compares colours as numbers, and asks of a native field only that it is darker than its text in dark, never its exact grey.
- **Confirmation:** `task lock:check`; the test names `task bootstrap` when the browser is missing.

### 6. The shape of the JSON

```json
"views": { "dark": { "brand": {
  "color.action.primary": { "colorSpace": "oklch", "components": [0.95, 0.0055, 312.81], "hex": "#F0EDF1" }
} } }
```

| Option | A reader needs | One source | Essential |
| --- | --- | --- | --- |
| One file, `views[theme][context][role]`, all six views (chosen) | one lookup | the values repeat, on purpose | 1,642 lines, 36 kB |
| The three views that differ, and a map | to know that Brand ignores the theme | yes | smaller |
| Six DTCG files, resolved | a DTCG reader: groups, `$type`, `$root` | the same | the official schema |
| A bundled resolver document | a resolver, against the one resolver of ADR 0023 | yes | the official schema |
| A list of views, each with its input | a search | the same | takes a third modifier |

- **Why it wins:** the reader resolves nothing and converts nothing, which is what the output is for.
- **A colour is written as DTCG writes one:** `colorSpace`, `components`, and `hex`, "a fallback value of the color" (Color module 2025.10). So no name is invented. Rejected: `{lightness, chroma, hue}`, clearer and new; a string `oklch(…)`, which each reader must parse; HEX alone, which loses the canonical value.
- **HEX is `#RRGGBB`, in capitals as the cards,** each channel rounded once, and a colour outside sRGB is refused. Never eight digits: CSS puts alpha last, Qt first. The nearest channel is 0.011 of a step from a tie, so the last digit of a processor cannot change a HEX.
- **It carries no description, alias or default.** The alias belongs to the provenance (ADR 0024). A default would invite a reader to skip the preference of the system; the schema says the order instead.
- **The runner-up,** the list, wins before 1.0.0 if a third modifier comes.
- **Risk:** the reader of tomorrow needs another shape. Mitigation: 0.x, where a change costs a line in the changelog.
- **Confirmation:** the literals of the 180 values, and a literal file with invented names.

### 7. The schema

| Option | Caught early | One source |
| --- | --- | --- |
| By hand, `tokens/armorer.views.schema.json`, draft-07, closed on themes, contexts and colours, with a pattern for the names (chosen) | refuses 19 of 19 faults (tried) | yes |
| The same, with the 30 names | a name more | a second copy of the table of the tokens |
| Generated from the tokens | no: it follows every mistake | yes |
| The official schema of DTCG | does not fit a file of ours | — |

- It stands beside the resolver document, not in `generated/`, whose one owner is the command. The proposal is in `source/`.
- It cannot say that each view holds the same roles: the test of the values does.
- **The runner-up,** with the names, wins when a reader builds typed code from it.
- **Risk:** closed as it is, a new member breaks a reader that validates with an old copy. From 1.0.0 that is a major version.
- **Confirmation:** the 19 faults, each a change of one part of the real file.

### 8. Two pull requests

| Option | Reverted alone | Against |
| --- | --- | --- |
| The CSS with its browser test, then the JSON (chosen) | yes, the JSON first | — |
| Three: the CSS, its browser test, the JSON (`Plan`) | yes | "one increment each" (the user decided); for one pull request the CSS stands without the test ADR 0025 asks for |
| One | both outputs together | the user decided |

- **Risk:** the first pull request also brings a tool. Mitigation: the tool has no use without the test, and the test none without the CSS.
- **Confirmation:** the CI of each.

## Conflicts

- **One source against a reader that resolves nothing:** the JSON repeats Brand twice and `product` as `evidence`. The reader wins: the file is generated, so no value is copied by hand.
- **Exact to the signed form against exact to ADR 0025:** the signed CSS left the automatic page undrawn. The ADR wins, on the user's yes.
- **The release age against automated updates:** the updates win, for this tool alone, on the user's yes.

## Pre-mortem

It is June 2027, and the design was undone, or stopped a merge.

1. **An update of the browser stops every tool update,** since all tools share one pull request. Changed: no exact native colour in the test, and a stop that names the setting that no longer answers.
2. **The type tokens arrive, and the writers know only colours.** Holds, and is accepted: a size that does not change with the theme is one plain value. A shadow that changes needs the runner-up of Choice 3. No abstraction now (principle 10).
3. **Someone prints a page in the dark theme.** With no choice made, a page prints light; with dark chosen, it prints dark (tried). PDF and A4 are supported, and nobody decided it. Written in the open points of `.ai-docs/topics/design.md`, for `/sistema-progetta`.

Smaller, and written in the plan: the browser tools of the foundations read only `rgb()`, and Chromium now gives `oklch()`. The increment that brings the audits back must change them.

## Doors and blast radius

| Choice | Door | Blast radius |
| --- | --- | --- |
| 3, 4, 6, 7: names, attributes, layers, the shape of the JSON | two-way in 0.x: no reader exists (ADR 0011). One-way from 1.0.0 | no product; `generate:check` and the unit tests of every pull request |
| 5: the browser | two-way: the entry leaves `mise.toml` | `task bootstrap` on each machine; the cache of CI, 689 MiB today, grows by about 126; the tool updates of the repository |
| 1, 2, 8 | two-way | the module |

No one-way door today. Before the first persistent consumer, ask again about the shape of the JSON and the names of the attributes. What tells the owner: the jobs Checks or Test, red on the pull request.

## Surface

| System | Entry | Need | Threat | Test |
| --- | --- | --- | --- | --- |
| the developer's machine and CI | Chrome headless shell, a binary of Google | G1 | altered bytes | the SHA-256 of `mise.lock`, checked at each install |
| the same | it runs with `--no-sandbox`: Ubuntu blocks its own sandbox (tried: it stops without the flag) | it starts | a hostile page takes the user's rights | it opens one file of ours. Traced: no network connection, and nothing kept outside its profile, which is deleted. No test repeats the trace |
| Renovate | reads `googlechromelabs.github.io`, with no release age | the update | a bad release on its first day | a green CI; the hash |

Nothing listens, and no key or permission is added. A source of code is: `/security-analizza` owns its threat model.

## Data and code

One deployment, none yet. Data: the tokens, the resolver document, the schema. Code: how a view is written. The names of Armorer (the files, `armorer`, the ground, the ink, the two modifiers) stand only in `cmd/generate`.

## Tests

All run on the user's machine and in CI. No long test.

| Test | Level, task | Confirms |
| --- | --- | --- |
| The three files in line, the neutrals first | static, `generate:check` | Choices 1 and 2, G3 |
| `Permutations`: the order and the tokens of each, as literals | unit | Choice 2 |
| `css`: a literal sheet with invented names, one context dark and one light, nine digits in a number | unit | Choices 3 and 4 |
| `css` refuses: themes swapped, a context that follows the theme with its own colours, a token in one view only, a theme more, one missing, one misnamed, a third modifier, a name with a dash or a capital, no ground | unit | Choices 2 and 4 |
| The names of `armorer.css` are the 30 roles; its line of the layers and its `color-scheme: light dark`, as literals | unit, beside the tokens | G4, Choice 3 |
| The browser: for each system, 12 choices on the page and 45 with a nested section; the 30 roles against the signed table, ink, ground, a native field, and a rule of a product that wins | browser, in `test:unit` | G1, Choices 3 to 5 |
| `Hex`: the five colours of the cards, black, white, and one just outside sRGB, refused | unit | Choice 6 |
| `views`: a literal file; a modifier more, one missing, and a colour outside sRGB, refused | unit | Choice 6 |
| Each view of `armorer.views.json`: the 30 roles and no other, OKLCH and HEX as literals | unit, beside the tokens | G2, G4 |
| The schema takes the file, and refuses 19 faults | unit, beside the tokens | Choice 7, G5 |
| `cmd/generate`: each output, a wrong name, one argument, no output on a failure | unit | Choice 1 |

**The trial: 24 faults in the style sheet, each alone.** The tests beside the tokens catch 22. The other two are the eighth digit of a colour, since Chromium gives six, and `only` left out. The literal sheet of `internal/css` holds both. What the trial taught:

- A role lost or misnamed was **not** seen at first: a missing property leaves the ink of the page, which is the colour of some roles. The page now gives each role a fallback that no role uses.
- With no layers at all, every colour is right. Only the rule of the product shows it.
- `dark light` for `light dark` is seen by the literals alone.

**46 changes in the Go code and the template,** each alone, 14 of them followed by `task generate`. Two checks proved useless and left: a guard on an empty context, already refused, and a clamp in `Hex` that never changes a digit. The copy of the default context left too (Choice 2). Of the changes still in the design, one was green: the path of the schema in the JSON, which the test of the schema holds, and which that run left out.

**No test holds:** the words of the schema and of `README.md`; the Renovate rule, which only its next run shows; that the browser opens no connection.

**Kept from the foundations:** roles only, the same bytes on each run, the 18 root and 8 nested combinations, with the colours drawn. Added: the page with no attribute, `product`, both attributes on one section, native fields. **Dropped:** reading the custom property itself, which now gives `light-dark(…)`; the colour of an element that uses it replaces it, and "one role swapped" fails there.

## Plan

1. **The CSS,** `feat(armorer): write the style sheet of the colour roles`.
   - `internal/dtcg/permutations.go`: `Permutation{Input, Tokens}` and `(*Document).Permutations() ([]Permutation, error)`; its test.
   - `internal/css/`: `Sheet{Layer, Theme, Context, Default, Ground, Ink}` with `Write([]dtcg.Permutation) ([]byte, error)`; `sheet.css.tmpl`; its tests.
   - `cmd/generate/`: `generate DIRECTORY FILE`; the roles; the sheet; its tests take the new argument.
   - `scripts/generate`: the list of the files, in order; its messages say "its sources". `Taskfile.yml`: the two descriptions.
   - `tokens/generated/armorer.css`; `tokens/sheet_test.go`; `tokens/browser_test.go`, with a limit of a minute; `tokens/testdata/browser/page.html` and `page.js`.
   - `mise.toml` and `mise.lock`:

     ```toml
     [tools."http:chrome-headless-shell"]
     version = "159.0.8154.112"
     url = "https://storage.googleapis.com/chrome-for-testing-public/{{ version }}/linux64/chrome-headless-shell-linux64.zip"
     version_list_url = "https://googlechromelabs.github.io/chrome-for-testing/last-known-good-versions.json"
     version_json_path = ".channels.Stable.version"
     ```

   - `../.github/renovate.json`: in `customDatasources`, `chrome-for-testing`, with that list and the template `{"releases": [{"version": channels.Stable.version}]}`; in `customManagers`, a regex on `armorer/mise.toml` that takes the `version` after the table's name, versioning `loose`; in `packageRules`, `minimumReleaseAge: null` for that datasource, with its reason.
   - `README.md`: how a page uses the file, the two attributes, and the two warnings of Choice 3. `CHANGELOG.md`: the style sheet, naming only real roles.
   - Docs: a new `.ai-docs/code/internal/css.md`; `.ai-docs/code/internal/dtcg.md`, `.ai-docs/code/cmd.md`, `.ai-docs/code/scripts.md`, `.ai-docs/code/tokens.md`; `.ai-docs/overview.md`; `.ai-docs/sources.md` (CSS Color 5, CSS Color Adjust 1, Chrome for Testing); `.ai-docs/topics/design.md` ("Chromium 159" becomes the version `mise.toml` pins; "System"); `../monados/claude_docs/topics/ci/renovate.md` (a fourth manager, a second exception); in `CLAUDE.md` and `AGENTS.md`, "What Armorer is", "Commands" (the docs, the unit tests) and the Map.
   - ADRs: 0038 and 0039, written with this design.
2. **The JSON,** `feat(armorer): write the resolved views of the colour roles`.
   - `tokens/armorer.views.schema.json` with its `.license`, first (principle 3); its test and its faults.
   - `internal/oklch/hex.go`: `Hex(dtcg.Color) (string, error)`, `ErrGamut`; its test.
   - `internal/views/`: `File{Schema, Description, Levels}` with `Write([]dtcg.Permutation) ([]byte, error)`, in the form of `dtcg.Write` (RFC 8785 with an indent); its tests.
   - `cmd/generate/`, `scripts/generate`: one name more. `tokens/generated/armorer.views.json`; `tokens/views_test.go`, with the 35 signed HEX as literals.
   - `README.md`, `CHANGELOG.md`.
   - Docs: a new `.ai-docs/code/internal/views.md`; `.ai-docs/code/internal/oklch.md` (its open point keeps only the contrast); `.ai-docs/code/tokens.md`, `.ai-docs/code/cmd.md`, `.ai-docs/overview.md`, `.ai-docs/topics/design.md`; the Map in `CLAUDE.md` and `AGENTS.md`.

`../REUSE.toml` and the JSON scripts of `../tools/checks/` need nothing: the token source covers the whole folder. The trial's code is a proof, not a draft to copy: it passes no strict lint yet, and the tests of `cmd/generate`, written for one argument, fail on the second until increment 1 changes them.

## Rollout

- **How it takes effect:** at the merge, in the checks. No release and no reader, so nothing old and new coexist.
- **After the first merge:** `task bootstrap` once on each machine, or the test stops and names it. Then `task --dir armorer generate:check` and `task --dir armorer test:unit`; both only read. The first run of Renovate after it shows the browser among the tools it knows.
- **After the second:** the same two commands.
- **Signal to go back:** the gate red on `main` for a cause in these files, or the pull request of the tools stopped by the browser. Revert the pull request, the JSON before the CSS.

## To decide

| Question | Recommendation | Answer of the user, on 2026-12-23 |
| --- | --- | --- |
| 1. The signed CSS leaves the automatic page undrawn and native controls light. Correct both, only the page, or neither? | both: the colours stay the signed ones | both |
| 2. Does the browser test run with the unit tests, on the user's machine and in CI, or only in CI? | with the unit tests: 0.3 s, no new job | with the unit tests |
| 3. The browser has no release dates. Renovate with no wait, Renovate with the user's merge, or by hand? | no wait, as every `flake.lock`; the hash and a green CI stay | no wait |

No proposal for a skill: the bar of `/revisiona` already asks to verify the automatic mode ("What is seen").

## Independent design

`Plan` designed the same change and tried it. It agrees on the folder, one command that prints one file, `light-dark()` with `color-scheme`, `oklch()` alone, the layers, the template, the shape of the JSON, the schema by hand, and no one-way door. It found by itself both faults of the signed CSS.

| Where it differs | Outcome |
| --- | --- |
| The scheme of a context computed from its ground and its ink | adopted: it also refuses swapped themes |
| A page with no attribute, and a native field, as cases of the browser test | adopted: only they show two of the faults |
| A third modifier, and a token in one view only, refused | adopted |
| Brand written with the 29 roles that differ | not adopted: Choice 4 |
| Chromium from nixpkgs | not adopted: Choice 5. It did not run it |
| The debugging protocol, driven from Go | not adopted: Choice 5 |
| A task `test:browser`, a build tag and a job of CI | not adopted: the user's answer |
| Three pull requests | not adopted: Choice 8 |
| A line "generated by" in the CSS | not adopted: principle 7 |
| A test that painted pixels equal the HEX | not adopted: tried once here, 35 of 35. HEX and CSS are each compared with the same signed table |
| `armorer.json` | `armorer.views.json`: the kind stands in the name, as in `armorer.resolver.json` |

It reported a mistake of its own: a failed `cd` made it write three files and four folders in this worktree. It removed them by name. Checked after it: the tree was clean, and `HEAD` had not moved.

## Independent critique

- Level: full, because the change adds a published token interface.
- No critic ran: at this level the two critics of `/revisiona` read the design.
- Plan: 4 options the author did not have, 3 adopted and 1 not; no choice changed. Cost: 363,342 tokens; 669 minutes on the clock, most of them with the session suspended.

## Sources

All read on 2026-12-23.

- **The repository** at `bf58af6`; `main` was at `ad134cd`, with no change in `armorer/`. The files of the token source, read in the worktree `colour-tokens`, not committed.
- **Figma,** Personal Brand → Main: Color Specification, Brand Foundations, Visual Alignment, Strategic Foundations. The five cards equal `.ai-docs/topics/colour.md`, and label OKLCH "Canonical", HEX and RGB "Fallback".
- **W3C:** CSS Color 4 (17 December 2026), CSS Color 5 (18 December 2026), CSS Color Adjust 1 (16 December 2025), Cascade 5 (13 January 2022), Custom Properties 1 (16 June 2022), Media Queries 5 (19 February 2026).
- **Browser support:** `web-platform-dx/web-features` at `45d176f`; `mdn/browser-compat-data`, `main`.
- **Chromium** at tag 159.0.8154.112: `settings.json5`, `preferred_color_scheme.mojom`, `blink/common/switches.cc`, `headless_command_switches.cc`. **Chrome for Testing:** its README and its lists; the VersionHistory API of Google.
- **DTCG 2025.10** at `882ebd6716ab`: the Color and Resolver modules.
- **Qt 6.12.1:** `QColor`, the QML type `color`.
- **mise** 2026.12.11: `docs/dev-tools/backends/http.md`. **Renovate:** the readme of the custom datasource, and version 44.257.9, run on a scratch repository.
- **CI:** the times of the last run on `main`, its caches, and the readme of the runner image `ubuntu-26.04`, 20261214.36.1.

Not verified:

- The browser in CI: its libraries are inferred from the Chrome of the image. The time the bigger cache adds to each job.
- The outputs on a processor that is not amd64.
- Firefox and Safari, which were read and not run; forced colours; a real Qt program that reads the JSON.
- That a browser imposes a light scheme on a dark one: read in the standard, seen in none.
- The Renovate rule on the real repository, where it groups with the other tools.
