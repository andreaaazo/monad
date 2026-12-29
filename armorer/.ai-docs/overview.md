<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Armorer overview

Armorer is the design system in the Monad monorepo (the user decided on
2026-12-19). Its scope and design characteristics live in `README.md`.

## Inputs and boundaries

| Input | Role today |
| --- | --- |
| Personal Brand → Main, in Figma | Defines the brand; read first through the Figma MCP, named without its link (ADR 0004). See `.ai-docs/topics/design.md` for the frame inventory and open points. |
| `../assets/` | Not read: its brand book and exports are old; the brand comes only from the Figma file (the user decided on 2026-12-19). |
| `.ai-docs/topics/design.md` | Scope of the shared system, with its parts `design/type.md`, `design/motion.md`, `design/space.md`, `design/data.md` and `design/composition.md`. Product applications come later. |
| `.ai-docs/topics/colour.md` | Checked transcription of the existing colour specification. |
| `.ai-docs/topics/icons.md` | The language of the icons, their base and their values. |
| `.ai-docs/reports/studies/2026-12-19-design-system-references.md` | External precedents and questions to test. |

There is no import from Figma, dependency on monados, runtime, deployment or release. Six files are
generated, inside the module: the neutral tokens, the ten families of colour, the style sheet of the
roles and of the styles of the text, both resolved in JSON for every theme, context and medium, the
list of the roles to read, and the list of the words that a person typed of the results of monados.
No consumer reads them yet. None of them holds the motion.

## The Go module

`armorer/` is one Go module, `github.com/andreaaazo/monad/armorer` (ADR 0023). Its code uses the
standard library alone, but for `internal/browser/`, which only tests call and which drives a browser
by `chromedp` (ADR 0155); the lint holds both (`.ai-docs/code/scripts.md`, "Go"). Its tests also use a
JSON Schema validator. Its one program derives each generated file, and nothing is published.
`.ai-docs/` is a module of its own, so that it stays out of what a consumer downloads
(`.ai-docs/README.md`, "The module file").

| Part | What it is | Its doc |
| --- | --- | --- |
| `tokens/` | the decisions, as data, with their tests: the colour tokens, the space and the shape, the measures of a canvas and of a drawn result, the motion of a change, the styles of the text, the rules of the neutrals and of the families, the files generated from them, the pairs with the contrast each must have, the gaps the roles keep between them, and the official schemas that hold the tokens | `.ai-docs/code/tokens.md` |
| `docs/` | how to use Armorer, a page for what one makes and one for a subject, with the test of what they take from the data | `.ai-docs/code/docs.md` |
| `results/` | the contract of a result, which says what a chart, a table and a canvas are given: its schema, with the cases it takes and refuses, and the register that makes such results out of the entries of monados | `.ai-docs/code/results.md` |
| `cmd/generate/` | prints one generated file: the neutral tokens, the chromatic families, the style sheet, the resolved views, the list of the roles, or the words of the results | `.ai-docs/code/cmd.md` |
| `fonts/` | the files of the four open families, with their origins and SHA-256, and `fonts.css`, written by hand, which gives a page their faces; a test refuses any other font in the whole repository | `.ai-docs/code/fonts.md` |
| `internal/dtcg/` | reads the tokens, resolves them for one theme, context, medium and motion, and writes a file of them | `.ai-docs/code/internal/dtcg.md` |
| `internal/css/` | writes the style sheet: the roles, for every theme and context, the values that are no colour and a class for each style of the text, on a screen, in a narrow window and on paper | `.ai-docs/code/internal/css.md` |
| `internal/views/` | writes the roles resolved in JSON, one view for each theme, context and medium: the colours, in OKLCH and in HEX, and the styles of the text | `.ai-docs/code/internal/views.md` |
| `internal/roles/` | writes the list of the roles: what each is for, and its HEX in each column | `.ai-docs/code/internal/roles.md` |
| `internal/result/` | reads a result, refuses by name each part that leaves its contract, judges its differences by the rule of its study, and writes the words of a page, an image, a slide, a sheet and a cover | `.ai-docs/code/internal/result.md` |
| `internal/register/` | writes the words that a person typed of the results of a study, to read: what was measured, the conditions in short, the names of the systems | `.ai-docs/code/internal/register.md` |
| `internal/browser/` | opens a page in the pinned browser, reads what it holds and prints it, with nothing from the network | `.ai-docs/code/internal/browser.md` |
| `internal/oklch/` | tells whether sRGB can show a color, and gives its bytes and its HEX | `.ai-docs/code/internal/oklch.md` |
| `internal/contrast/` | measures the contrast of a color on its ground, from the bytes `oklch` gives, and holds the pairs a file names to what their use needs, and the gaps between tokens to what another file asks | `.ai-docs/code/internal/contrast.md` |
| `internal/ramp/` | gives the color of each step of a ramp, by a rule, and a token for each step the others name; for a palette, for each step its rule lists too | `.ai-docs/code/internal/ramp.md` |
| `Taskfile.yml`, `scripts/`, `mise.toml` | its tasks, their scripts, its pinned Go and the pinned browser of its tests | `.ai-docs/code/scripts.md` |

- **The layers:** the data lives in `tokens/` and in `results/`, with the tests of its decisions; the
  mechanism lives in `internal/`, and names no token, role or theme of Armorer (principle 12). `ramp`,
  `contrast`, `views` and `roles` use `oklch`; `css` and all five use the types of `dtcg`, which imports
  none. `register` uses the types of `result`. `cmd/generate` wires `ramp`, `css`, `views`, `roles` and
  `register` to the files, and alone knows their names; the pairs and the constraints are read by the
  tests of `tokens/`. `result` and `browser` import none of the others, and only tests judge a result or
  open a page yet: those of `results/`, the test of the style sheet in `tokens/` and those of the faces
  in `fonts/`.
- **The root knows it by name** in `../Taskfile.yml`, `../mise.toml`, `../.github/renovate.json`, the
  allowed commands of `../.github/workflows/renovate.yml`, and the scopes of
  `../tools/commits/config/commitlint.config.mjs`. The root `task check` fails when one of the first four
  leaves it out. `../REUSE.toml` and the JSON scripts of `../tools/checks/` name some of its folders:
  those of the generated files, the official test suite and the official schemas.

## Checks

- The root `../.github/workflows/ci.yml` runs `task check`, `task lock:check` and
  `task test:unit` from `../Taskfile.yml`. Each runs the one of Armorer too.
- For a documentation change, check relative links and every new file too.
  Git's ordinary diff omits untracked files. The licensing tool and its pin
  are in `.ai-docs/sources.md`.

## Open points

- In this checkout on 2026-12-19 the 23 directories in `.agents/skills/` were
  ordinary directories. A recursive diff matched `.claude/skills/`. The expected
  links in `.ai-docs/codex.md` need checking in the source checkout before editing
  skills. The local `.codex/config.toml` also configures the Figma MCP server.
- The initial harness has unfilled SPDX headers and MCP configuration files
  without licence metadata. Check them before delivery. No automated annotation
  was applied across the user's files.
