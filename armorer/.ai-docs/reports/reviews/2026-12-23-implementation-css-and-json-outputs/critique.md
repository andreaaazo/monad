<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the css and json outputs, increment 1, 2026-12-23: the trial

A part of `.ai-docs/reports/reviews/2026-12-23-implementation-css-and-json-outputs.md`. It holds, word for word, the brief and the reply of the mutation trial. The verdicts are in the report. ADRs 0033, 0034 and 0035 of this work, named here with the numbers of that day, are now 0038, 0039 and 0040.

## Brief M

You run a mutation trial on a change of Armorer, a Go module that holds design tokens and generates files from them. You did not write it. The question: which faults could enter this change with every test green?

Your scratch copy, the only place you write: /home/andreaaazo/.claude/jobs/d19e74e6/tmp/mutation-trial/armorer. It is a plain folder, not a git repository. Copy a file aside before you change it, and put it back after each fault.

How to run, from any folder:
- the unit tests: /home/andreaaazo/.claude/jobs/d19e74e6/tmp/mutation-trial/run test -count=1 ./...
- the generated files, after a fault in a source, when a developer would run them again: /home/andreaaazo/.claude/jobs/d19e74e6/tmp/mutation-trial/run run ./cmd/generate tokens generated/neutral.tokens.json, and the same with generated/armorer.css, each written over the file of that name in /home/andreaaazo/.claude/jobs/d19e74e6/tmp/mutation-trial/armorer/tokens/.

Read first: /home/andreaaazo/.claude/jobs/d19e74e6/tmp/mutation-trial/armorer/CLAUDE.md, .ai-docs/principles.md, .ai-docs/critique.md ("Subagents", the mutation trial), .ai-docs/decisions/0033-*.md and 0025-*.md, .ai-docs/topics/design.md ("System"). Then the change:
- internal/dtcg/permutations.go and its test;
- internal/css/ (css.go, sheet.css.tmpl, css_test.go);
- cmd/generate/ (main.go, main_test.go);
- tokens/generated/armorer.css, tokens/sheet_test.go, tokens/browser_test.go, tokens/testdata/browser/;
- scripts/generate, which writes and checks the generated files, and which no Go test runs.

What to do:
1. Read the change, and choose six small faults that a developer could really make, and that you believe the tests may miss: a value changed, a condition inverted, an element left out, two that hide each other. Go for what the page of a product shows wrong, and for what fails in silence. Do not spend one on a change that cannot matter.
2. Apply each alone. When the fault is in a source, also generate the files again, as a developer would. Run the unit tests. Put everything back.
3. For each survivor: what a page would then show or what would then break, how sure you are, and the smallest test that would catch it.

Rules: use /tmp for nothing, it is almost full with the files of someone else. No WebFetch and no web at all. Never run mise, git, task or any script of scripts/ (read them). Nothing outside /home/andreaaazo/.claude/jobs/d19e74e6/tmp/mutation-trial. No test longer than a minute. Stop only the programs you started. Do not change the tests to make a point.

Reply with a table: number, file, the exact change (old, new), files generated again or not, the test that failed or "survived". Then one paragraph for each survivor. Then anything in the change that you saw is wrong, each with the evidence anyone can run again. Plain text, no preamble.

## Reply M

MUTATION TRIAL: result

I found no fault in the Go code or in the token data that puts a wrong colour on a page with every test green. The holes are these:
- scripts/generate: no test runs it, so all four faults I put there passed.
- Template faults that only the whole-sheet literal of css_test.go sees. An edit of the template has to rewrite that literal anyway.
- One fault that the tests catch only by chance.

I tried 33 faults, each alone; the table has the six I chose, the rest are listed below it. "Without the literal" is a second run with -skip 'TestWriteGivesTheWholeSheet|TestWriteDoesNotDependOnTheOrderOfTheViews'. It shows what is left once a developer has rewritten the literal to match the edit. I changed no test.

| # | File | Exact change (old -> new) | Files generated again | Result |
| --- | --- | --- | --- | --- |
| 1 | scripts/generate:37 | GENERATED_FILES order: neutral.tokens.json, armorer.css -> armorer.css, neutral.tokens.json (as an alphabetical sort gives) | no, not a source | survived |
| 2 | scripts/generate:188 | if ((diff_status != 0)) -> if ((diff_status > 1)) | no, not a source | survived |
| 3 | internal/css/css.go:208 | in sections(): for _, context := range slices.Sorted(maps.Keys(contexts)) -> for context := range maps.Keys(contexts) | yes, CSS unchanged | survived 3 runs of 30 of the css package; otherwise the two whole-sheet tests fail |
| 4 | internal/css/sheet.css.tmpl:45 | color: var({{ .Ink }}); -> color: var({{ .Ink }}) !important; | yes | both whole-sheet tests failed; without the literal: survived |
| 5 | internal/css/sheet.css.tmpl:43 | in the last rule, [data-{{ .Context }}] -> one [data-{{ $.Context }}="{{ .Context }}"] for each of .Sections, so only "brand" is drawn | yes | both whole-sheet tests failed; without the literal: survived |
| 6 | internal/css/css.go:222 | before sections = append(...), a second DeleteFunc drops each role whose value the default context already has in that scheme; Brand goes from 29 values to 2 | yes | both whole-sheet tests and TestBrowserGivesTheSignedColorsInEveryCombination failed |

SURVIVORS

1. Order of the script. `task generate` would derive the sheet before the neutrals it reads. I replayed that order with the generate command, since I may not run the script.
   - A role names a new step (color.text.display in dark, neutral.90 -> neutral.88): the sheet is refused with "MissingTarget in theme/dark.tokens.json at color.text.display: primitive.neutral.88". The script stops there, so the neutrals are never written, and a second run fails the same way. The normal order works.
   - The rule changes (peak chroma 0.019 -> 0.03): one run leaves the old colours in the CSS (surface.raised dark stays 0.0135, a second run gives 0.0186). TestGeneratedFilesAreInLine then fails and says "run task generate", which had just run.
   - Sure: yes for both effects. They are loud, but only on the next token change, not when the fault enters.
   - Smallest test: a Go test that reads GENERATED_FILES from the script and compares it, in order, with {neutralFile, sheetFile}. It also catches a file missing from the list. Not tried.

2. The check that never fails. `task generate:check` would print the difference and exit 0, so the fast checks would pass on a stale file.
   - Sure of the exit status by reading, not by a run.
   - No page goes wrong today: TestGeneratedFilesAreInLine compares the same bytes, and I saw it fail on a stale sheet. What is lost is the check itself, with nothing to say so.
   - Smallest test: run scripts/generate --check from a Go test, on a temporary module folder with a stub `mise` first in PATH. Expect exit 1 and an unchanged file when it is stale, and 0 when in line. This would also catch an inverted check_only. Not tried.

3. Map order. No page changes today, because only Brand has a section. Once a second context has colours of its own, armorer.css can change from one run to the next and the check of the generated files fails at random.
   - Sure of the 3 in 30 (measured); the later effect is by reading.
   - Smallest test: in TestWriteDoesNotDependOnTheOrderOfTheViews, call Write about 20 times and compare each result. Not tried.

4. Ink !important (seen by the literal alone). A product can no longer set its own text colour on a themed or context element. In a page of mine in the pinned Chromium, a dark section with the product rule color: rgb(4, 5, 6) computed to that colour with the real sheet, and to oklch(0.95 0.0055 312.81) with the fault. The browser test checks that a product's ground wins (page.js:93, browser_test.go:120), never its ink.
   - Sure: yes, rendered.
   - Smallest test: add color: rgb(4, 5, 6) to the product rule at page.js:93, report the ink too, and compare both. Not tried.

5. Evidence and Product sections not drawn (seen by the literal alone). A data-context="evidence" section inside a plate of color.surface.raised loses its ground: rgba(0, 0, 0, 0) instead of oklch(0.96 0.0053 313.27). The browser test puts only "" and "brand" on a section, though it tries all the contexts on the page.
   - Sure: yes, rendered. The effect is small, since these contexts have the same colours as the page.
   - Smallest test: add "evidence" to `contexts` in lookInside of page.js; the expected count goes from 69 to 96. Not tried.

Fault 6 did not survive: the protection of Brand has two independent witnesses.

THE OTHER 27
- Survived, both in scripts/generate: check_only inverted; armorer.css left out of GENERATED_FILES (then neither the task nor its check touches the sheet, and only TestGeneratedFilesAreInLine notices).
- Caught by the literal alone, with no effect I would expect on a page: `only` dropped from color-scheme; `background` for `background-color` (my page rendered the same).
- Caught by a test other than the literal:
  - template: each of the three !important dropped; [data-theme] or :root or all of [data-context] not drawn; Brand's color-scheme moved to the context layer; ink not drawn; "dark light";
  - css.go: light and dark swapped; scheme inverted; ErrFollows weakened; dark not compared; six decimals; Brand compared with dark alone;
  - main.go: ground raised; ink display; only neutral primitives filtered out; default = last context;
  - permutations.go: input not cloned;
  - resolver: Brand without the dark file; product given light; default product.

WHAT I SAW WRONG IN THE CHANGE (in the copy I was given; some may be docs not written yet)

a. ADR 0033 relies on README.md for four things it does not say: which roles a native field takes (line 43), that a script must not read --color-… (61), use data-theme and not color-scheme on a part (62), do not register a role with @property (64). The ADR's own trials give Lc 0 for the third and light ink in a dark section for the fourth, and it gives neither a test.
   Evidence: grep -nE 'data-theme|data-context|color-scheme|light-dark|@property|armorer\.css' README.md CHANGELOG.md prints nothing.

b. Docs of the changed paths are behind the code:
   - .ai-docs/code/cmd.md:13 says `generate DIRECTORY`; the command takes DIRECTORY FILE.
   - .ai-docs/topics/design.md:191 says the outputs are "not built yet".
   - .ai-docs/code/scripts.md says `generate` writes only the neutrals and `bootstrap` installs only Go.
   - internal/css has no doc in .ai-docs/code/internal/.

c. The list of generated files is written by hand in three places: GENERATED_FILES in the script, derive() in main.go, and the loop at main_test.go:269. A file added to derive() alone, as the coming JSON could be, would be checked by nothing. I tried the nearest case: an extra tokens/generated/old.css leaves every test green. Smallest test: list tokens/generated/ and require each file to be one that the command makes.

d. A limit, not a fault: a product variable set at :root from color.surface.page (--card: var(--color-surface-page)) gives, inside a Brand section, the dark page oklch(0.19 0.0118 277.88) and not Void Black oklch(0.1015 0.0087 273.81). It is right inside a dark section. ADR 0033 promises this only for a nested theme; neither the README nor a test says Brand differs. color.mark.ring should do the same, by reading.

NOTES
- The machine was very busy with other work (load average about 130). A clean run of the tokens package took 11.9 s then, against 0.3 s before. The browser test allows one minute; I saw no false failure.
- My first backup went to mutation-trial/pristine, beside your scratch copy instead of inside it. I moved it inside at once.
- One batch was cut by my own time limit and left a fault in place. I restored the files and ran that fault again.
- At the end the copy was identical to my backup of the original. I then removed the backup and my temporary files, and a last run of the unit tests was all green.
