<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The critique, word for word, 2026-12-30

The paths of the machine are written `<repo>` and `<scratch>`.

## Brief A

Find what is wrong. Each finding with evidence anyone can rerun.

You are critic A of two. Prefix your findings A1, A2, and head your reply "### Reply A".

The work, in the git worktree <repo> (the project is its folder armorer/):
- the design: commit 8bb84ac4, armorer/.ai-docs/reports/designs/2026-12-30-how-a-paragraph-breaks.md with source/draft.diff beside it;
- the decision: armorer/.ai-docs/decisions/0163-*.md, which no critic has read yet;
- the code and the docs that build increment 1 of it: `git diff HEAD` in the worktree, not committed yet.

The request, as the user gave it, in short: finding 3 of armorer/.ai-docs/reports/reviews/2026-12-30-published-names.md: how a paragraph breaks into lines is a rule each page copies from docs/web.md, and from 1.0.0 the format closes on it. Wanted in the design: which browsers know it and what who has not got it sees (readable, with no jumps); what happens in print and in programs that read no CSS; how much what is seen in the pages already signed really changes, measured, which lines move; the smallest thing that removes the rule copied by hand; no new options nobody asked for. Decided already by the manager session on the user's delegation: do it before 1.0.0; the rule `:read-write { text-wrap-style: stable; }` in the style sheet; one commit, nothing new beside it.

Your half: the doors, the published formats (tokens/extensions.schema.json, tokens/armorer.views.schema.json, the generated files), the design system (which styles, the words a product reads in docs/web.md, docs/program.md, CHANGELOG.md), the fidelity of the design, of ADR 0163 and of every doc of .ai-docs/ to the code. Does it do what was asked, no less and no more? Read the doc of each path first, write what it says the change does, then find where the code does otherwise.

The bar, read whole first: armorer/CLAUDE.md, armorer/.ai-docs/principles.md, armorer/.claude/skills/revisiona/checklist.md, "Design characteristics" of armorer/README.md, armorer/.ai-docs/sources.md, and the ADRs in force of the area, among them 0011, 0099, 0123, 0133, 0134, 0135.

Rules: read only, nothing written in the working tree. No WebFetch. No long test and no whole suite: a single Go test may run in a scratch copy under <scratch>/criticA/ (make it), always as `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 nice timeout 60 <command>`, one at a time. Browser tests need `mise -C <armorer folder> exec --` before. If something asks for a permission, take it as a no, and say it was not tried. Never open armorer/.ai-docs/reports/systems/2026-12-25-space-and-shape-alternatives nor armorer/.ai-docs/reports/ux/2026-12-25-space-and-shape-cases. Never read assets/. Be done in about eight minutes: the most serious first, no finding for its own sake.

## Brief B

Find what is wrong. Each finding with evidence anyone can rerun.

You are critic B of two. Prefix your findings B1, B2, and head your reply "### Reply B".

The work, in the git worktree <repo> (the project is its folder armorer/):
- the design: commit 8bb84ac4, armorer/.ai-docs/reports/designs/2026-12-30-how-a-paragraph-breaks.md with source/draft.diff beside it;
- the decision: armorer/.ai-docs/decisions/0163-*.md, which no critic has read yet;
- the code and the docs that build increment 1 of it: `git diff HEAD` in the worktree, not committed yet.

The request, as the user gave it, in short: finding 3 of armorer/.ai-docs/reports/reviews/2026-12-30-published-names.md: how a paragraph breaks into lines is a rule each page copies from docs/web.md, and from 1.0.0 the format closes on it. Wanted: which browsers know it and what who has not got it sees (readable, with no jumps); what happens in print; how much what is seen in the pages already signed really changes, measured; the smallest thing that removes the rule copied by hand; no new options nobody asked for. Decided already by the manager session on the user's delegation: the rule `:read-write { text-wrap-style: stable; }` in the style sheet; one commit, nothing new beside it.

Your half: the code (internal/css/styles.go, internal/css/values.go), the style sheet it writes (tokens/generated/armorer.css: cascade, layers, scopes, specificity, inheritance, old names, print, forced colours), the tests and what they do not hold, and what a person sees or loses: a page, a field, an editable text, a command, a claim beside its proof, a printed page, a browser that does not know the word, a reader who enlarges the text. Try cases the author did not name. Does it do what was asked, no less and no more?

The bar, read whole first: armorer/CLAUDE.md, armorer/.ai-docs/principles.md, armorer/.claude/skills/revisiona/checklist.md, "Design characteristics" of armorer/README.md, armorer/.ai-docs/sources.md, armorer/.ai-docs/code/internal/css.md, armorer/.ai-docs/code/tokens/tests.md, and the ADRs 0121, 0133, 0134, 0162.

Rules: read only, nothing written in the working tree. No WebFetch. No long test and no whole suite: a single Go test, or a page read with the package internal/browser, may run in a scratch copy under <scratch>/criticB/ (make it), always as `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 nice timeout 60 <command>`, one at a time. What needs the pinned browser runs with `mise -C <armorer folder> exec --` before. If something asks for a permission, take it as a no, and say it was not tried. Never open armorer/.ai-docs/reports/systems/2026-12-25-space-and-shape-alternatives nor armorer/.ai-docs/reports/ux/2026-12-25-space-and-shape-cases. Never read assets/. Be done in about eight minutes: the most serious first, no finding for its own sake.

## Brief of the mutation trial

A mutation trial. In the git worktree <repo>, folder armorer/ (a Go project), read CLAUDE.md, .ai-docs/code/tokens/tests.md and the uncommitted change: `git diff HEAD`. It gives the text styles type.body, type.proof and type.voice the member "wrap": "pretty", and ends the style sheet with `:read-write { text-wrap-style: stable; }`.

Write nothing in that worktree. Copy the folder armorer/ (with rsync, without .ai-docs) to <scratch>/trial/armorer, and copy ../monados/docs/benchmarks beside it as <scratch>/trial/monados/docs/benchmarks, since the docs tests read it. Work only there.

Make six small faults of your own invention, one at a time, each put back before the next: a value changed, a condition inverted, an element left out, in the lines the change writes or in what keeps them true (the Go code, the schemas, the tokens, the page of docs/web.md, the page of a program docs/program.md, the test pages in tokens/testdata/browser/). Choose faults that a tired person would really make and that you think the tests may miss, not the obvious ones. After a fault in the tokens or in the Go code, write the generated files again as scripts/generate does (`mise -C <repo>/armorer exec -- bash -c 'cd <your copy> && task generate'`), so that you do not only find that the files are out of line.

On each fault run the unit tests, never two runs at once, always with this cap:
`mise -C <repo>/armorer exec -- systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 nice timeout 100 bash -c 'cd <scratch>/trial/armorer && GOWORK=off GOFLAGS=-buildvcs=false go test -timeout 60s ./internal/... ./cmd/... ./tokens ./docs ./results'`
First run them once with no fault: they must be green. If something asks for a permission, take it as a no and say so. No WebFetch.

Return, in English, a table: M1 to M6, the fault as a small diff, the test that failed by name, or "survived". For each survivor say what a person would see, and the smallest test that would catch it. Nothing else.

## Replies

### Reply A

- Given: the worktree at `8bb84ac4`, the design with its draft, ADR 0163, the uncommitted diff, the request in short and my half. Not given: the signed pages with their measuring scripts (the design says they are not kept), Safari and Firefox. The brief states what the manager session decided. I took that as scope, not as proof.
- Tools: Read, Bash, WebSearch, SubagentHandback. I used Bash and SubagentHandback only.
- Not run: any Go test, the linters, or the measures of 16,504 blocks. ADRs 0011, 0123, 0133 and 0134 I did not read whole. Of 0099 and 0135 I read only the lines a search returned.
- Browser: my one trial ran the pinned browser on a local page in the scratch folder. Its first start failed for lack of a sandbox, so I used `--no-sandbox` with the network blocked, as `internal/browser/browser.go:72-73` does.

No blocking finding. Two are important.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| A1 | **The published words promise what the pinned browser does not do.** `docs/web.md:388` says that the three classes "leave no word alone on the last line of a paragraph", and makes an exception only for Firefox and Safari before 26. `docs/program.md:63` is stronger: `pretty` "never ends a text on a single word, where the line before can give it one and no line is added". Chrome leaves a word alone when it is not under a third of the width. A program that follows `program.md` therefore breaks lines differently from the web page of the same style. The meaning of the word also closes with 1.0.0, in two wordings: the schemas say "with no word alone on its last line, where a program can". The design knew both facts. Its Goals say that 156 paragraphs still end on one word with the rule, and its Sources give the third-of-the-width limit. Neither reached a doc that a product reads. The title of ADR 0163, "leave no word alone", and `topics/design/type.md:173` repeat the absolute. **Fix:** in `web.md` and `CHANGELOG.md`, say that a browser avoids a *short* word alone, and that a long one can stay. In `program.md` and the two schemas, give one meaning that Chrome meets: a program avoids it where it can, and may leave a word that fills a good part of the line. | important | Pinned Chrome 159.0.8154.112, the generated sheet, Inter loaded, 3 sentences at 111 widths from 200 to 640 px. Paragraphs of more than one line that end on one word: `.type-body` 39 of 333 (112 with `auto`), `.type-proof` 39 (112), `.type-voice` 85 (150). Example, `.type-body` at 204 to 224 px: "under its label and its / documentation." The line before has a word to give. Page: `<scratch>/criticA/t.html`; output: `out` beside it | reproduced; that moving "its" adds no line is inferred from the widths | a run of that page with 0 for the three classes, or a doc sentence that already states the limit |
| A2 | **A known limit is written only where a product cannot read it.** The tokens and the views of `slide` and `cover` now say `pretty` for `type.proof`, and `docs/slide.md:91` and `docs/cover.md:75` say that the label is `type.proof`. The label in the HTML to copy does not set it, so a product with a longer label can get one word on its last line. `docs/sheet.html:107` does set it, so the three examples disagree on one style. The design accepts this limit "in the doc of the path", and the change puts it in `.ai-docs/code/docs.md:80` alone. The bar asks for it in the doc that the user of the system reads, in the same change (`checklist.md`, "Design system"). **Fix, the smallest:** one sentence in `docs/slide.md` and `docs/cover.md`. The alternative is the one line that `sheet.html` has, in `.label` of both files. The design reports the same pixels with it, and it would make the examples agree with their own tokens. | important | `grep -n "wrap\|last line\|one word" docs/slide.md docs/cover.md` gives nothing. `.label` in `docs/slide.html` has no `text-wrap-style`. `grep -n text-wrap-style docs/*.html` finds `sheet.html` alone | verified | a sentence on it in `slide.md` or `cover.md` |
| A3 | **A second accepted limit is missing from `docs/web.md`.** Where the browser does not know `pretty`, a `.type-body`, `.type-proof` or `.type-voice` inside a `.type-title` keeps the inherited `balance`. `web.md:389` says that Firefox and Safari before 26 "fill each line instead", and further on that a class "is whole wherever it stands". Both are false in that case. The design (pre-mortem 2) and the ADR (Risks) state the limit, and no public doc does. **Fix:** half a sentence in that bullet. | minor, since the nesting is rare | Design, pre-mortem 2; ADR 0163, Risks, third row; `docs/web.md:388-391` | inferred from CSS inheritance; Firefox not seen | Firefox drawing that nesting with each line filled |
| A4 | **"The first rule of the sheet that asks for no class" is false as written,** in the design (choice 3) and in ADR 0163 (Decision). The sheet already has `:root`, `[data-theme="light"]`, `[data-theme="dark"]`, `[data-context="brand"]` and `[data-context]`. What is new is a rule for the *text* with no class, one that reaches elements the page never marked, even in a page that links the sheet for its colours alone. That is the point a reader of the ADR needs. `css.md:132`, "the one rule with no class", is true only inside its section on styles. **Fix:** "the first rule of the styles that asks for no class". | minor | `grep -nE '^  [^ .@}].*\{' tokens/generated/armorer.css`: lines 11, 48, 52, 62, 68, 116, 121, then 548 | verified | none of those selectors in the sheet |

- **Runner-up:** the constant of the generator, `pretty` written by `internal/css` as `overflow-wrap` is. A1 makes its case stronger. What the browser does is a heuristic, and the format now has to put it into words for every program, for good. The constant closes no door, needs no word in two closed schemas, and removes the copied rule just as well. The design names no program that reads `wrap` today. It still loses on the request, which asks what programs that read no CSS get, and a member can come later only with a major version. So the choice stands, if its meaning is worded as in A1.

- **Right as it is:**
  - The copied rule is gone from the page of `docs/web.md`, and nothing there asks for it again.
  - The chosen value works: in my trial single last words fall from 112 to 39 of 333 in body and proof, and `.type-label` is unchanged at 115.
  - Both schemas take the same two words with the same text. `stable` is now the refused example in both tests.
  - The value stands in 12 places, three styles in four files of tokens. In the diff of the generated files only these three styles change, plus the last rule of the sheet.
  - `:read-write` stands last in `armorer.context`, so it wins over a class of equal weight, and a rule of the page in no layer still wins over it.
  - It is written only when the sheet has styles, as `css.md` says.
  - `page.md` says that a figure in `.type-data` takes no break and that the test reads it. It does, through the whole style of `td:last-child`.
  - Taking `delete(allowed, "text-wrap-style")` out of `texts_test.go` makes that test stricter, and `tests.md` says so.
  - The fixture `page.html` now gives `stable`, a value no style writes, so it no longer hides a missing `pretty`.
  - The door is named rightly: two-way until 1.0.0, then one-way, with the signature of the user still to come.
  - Scope: I found no new option, token or class that nobody asked for. The rule for fields was decided by the manager session.
  - `CHANGELOG.md` has its entry under `[Unreleased]`, and no public file in the diff points to `.ai-docs/`.

### Reply B

- Given: the design (its `draft.diff` was not opened), ADR 0163, and the uncommitted diff but for `armorer.views.json`, which was not read. The brief also said the `:read-write` rule was already decided by the manager session. I took that as the scope, not as proof that the rule is right. I was given no test output from the author. ADRs 0121, 0133, 0134 and 0162, `tests.md`, the checklist and "Design characteristics" of the README were read only in part, because the output was cut.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback.
- How I measured: a scratch copy in `<scratch>/criticB/copy`, with the pinned Chrome 159 opened through `internal/browser`. The pages are `a.html` and `b.html`, the program is `copy/internal/probe/main.go`, and the picture is `b.png`. Launching the browser directly failed for lack of a sandbox, so I used the package, which already sets `NoSandbox`. No Go test was run.

To rerun: `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 nice timeout 60 mise -C <armorer> exec -- go -C <criticB>/copy run ./internal/probe`

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| B1 | **The words in a field jump when the field is disabled or made read-only.** `:read-write` stops matching, and the field inherits `pretty` from `<body class="type-body">`. A form that disables its fields while it sends moves what the person has just written, then moves it back. HEAD had no such jump, because its copied rule never reached a `textarea`. It makes "In a field … the words already written stay on their line" false in `docs/web.md:390` and in `CHANGELOG.md`. `docs/web.md` itself gives rules for `.field:disabled`, so the case is an expected one. Smallest fix: `:read-write, textarea { text-wrap-style: stable; }`, with a disabled and a read-only `textarea` added to `readExample` and `exampleParts`. | important | `internal/css/values.go:77-82`. Computed value on one `textarea`: editable `stable`; `disabled`, `readonly` and inside `<fieldset disabled>`, all `pretty`. In `b.png`, at 340 px, the editable field ends "Send it to / everyone." and the disabled and read-only ones end "Send it / to everyone.". With `stable` forced on the disabled one, it matches the editable one again. | reproduced; the exact selector of the fix is inferred | The same text on the same lines in all states, or a doc that states the limit |
| B2 | **A text that becomes editable in place jumps when editing starts and again when it ends.** The new rule causes this by itself: `pretty` or `balance` becomes `stable`, and back. The design and the ADR count only the letters typed ("0 jumps", "0, in a title too"), never the switch. It is a fair trade, since the alternative moves words during typing, but nobody recorded it. An app that edits in place, as a title renamed with a click, will meet it. Write it as a limit in `docs/web.md` and in the Consequences of ADR 0163. | minor | The same `<div>` before and after `contentEditable = "true"`, 60 texts at 280, 340, 420 and 512 px. Text of the body: 38 of 240 change lines. `.type-title`: 94 of 240. The number of lines changes in none. | reproduced | A line of the design or the ADR that measures the switch |
| B3 | **The docs promise more than the browser does.** `docs/web.md:388` says the three classes "leave no word alone", with no "where it can", which the changelog and the schemas do say. `docs/program.md` says `pretty` "never ends a text on a single word, where the line before can give it one and no line is added". Chrome does end on one when that word is long, since it acts only when the last line is under a third of the width, as the design's own Sources say. A program that follows the text of `program.md` would break differently from the page. Soften both: "a short last word", or "where a browser can". | minor | 240 paragraphs: 42 end on one word with `auto`, and 4 still do with `pretty`. One at 340 px ends "… was who a / internationalization.", where "a" would fit on the last line. The design's own count leaves 156 such paragraphs in the signed pages. | reproduced; the third of the width is read in the design, not in the source of Chromium | A rerun with 0 left |
| B4 | **"It wins by its place" holds only against rules outside a scope.** A declaration inside `@scope` wins over an unscoped one of equal specificity, whatever their order. `css.md` says so itself, under "What a context changes stands inside `@scope`". No scoped block writes `text-wrap-style` today, so nothing is wrong now. The day a context gives a style another `wrap`, the generator writes it in `@scope`, and an editable title there loses `stable`. The editable title of the test stands in no section with a context. One clause in the new bullet of `css.md` is enough; no code is needed. | minor | `tokens/generated/armorer.css`: the `@scope` blocks hold only `color`, `font-size`, `letter-spacing` and `line-height`. `internal/css/styles_test.go` expects the rule last, which a scope ignores. | inferred | A generated sheet with a scoped `wrap` where the editable title stays `stable` |

- Runner-up: the strongest rejected option for fields is a sentence in `docs/web.md`. It adds no classless rule to a sheet that had none for text, and a product would choose where words may move. It loses because whoever forgets it gets jumps in silence. B1 does not revive it: it asks for a wider selector, not for the rule to go. For the break itself, a constant of the generator closes no door at 1.0.0, but programs would be told nothing.

- Right as it is:
  - Cascade: the rule stands last in `armorer.context`, after print and the narrow window. It wins on an editable `.type-title`, and on a `<p class="type-body">` and an `<h2 class="type-title">` inside an editor.
  - An editable claim keeps `text-wrap-mode: nowrap`, so the rule does not let it break.
  - A part with `contenteditable="false"` inside an editor keeps the break of its own class.
  - A claim beside its proof: with the text at 200%, 240 proofs from 280 to 512 px have the same height with `pretty` and with `auto`. In Chrome the count of lines holds.
  - A browser that does not know the word drops the declaration and keeps the inherited value. The ADR states the one bad case, a class of the three inside a title.
  - Old names: the new rule names no class and no token, so ADR 0162 does not touch it.
  - Forced colours: the change writes no colour. Read, not rendered.
  - Print: no rule for paper writes `text-wrap-style`, so paper takes the value of the class. Read only; I did not repeat the author's printed count.
  - `TestThePageToCopyHoldsWithThePackageAlone` no longer lists `.result>:last-child` and `td:last-child` for this property by hand. They are still compared, through `drawnStyle` of `type.proof` and `type.data`. Read, not run.
  - Scope: one value, three styles, one rule in the sheet, and the copied rule gone from `docs/web.md`. I found no option that nobody asked for.

Not tried: Safari and Firefox, the 26 of 16,504 blocks, the 32 seeded faults, and any Go test. My runs wrote nothing in the working tree, which still shows 27 changed files.

### Reply M

All six faults were tried; none is left out. The run with no fault was green.

These results hold for the copy I took at about 22:09. **The worktree was edited by someone else from 22:12**: the selector is now `:is(:read-write, textarea)`, the text says "no short word", and there are new tests. I had not started a repeat on that state.

| | Fault | Result |
| --- | --- | --- |
| M1 | `docs/program.md`, row `wrap`, the two names swapped:<br>`` -`balance` breaks the text in as many lines… `pretty` never ends a text on a single word `` <br>`` +`pretty` breaks the text in as many lines… `balance` never ends a text on a single word `` | **survived** |
| M2 | `docs/web.md`, "Text":<br>`` -`.type-body`, `.type-proof` and `.type-voice` leave no word alone `` <br>`` +`.type-body`, `.type-proof` and `.type-data` leave no word alone `` | **survived** |
| M3 | `docs/web.md`, page to copy, half of the old rule left in:<br>`+p, li, dd { text-wrap-style: pretty; }` | `TestEachMistakeInATextIsSeen`, and only that one. One of its cases puts `.type-label` on a `<p>`. The test of the page itself, `TestEachTextOfThePageToCopyFollowsThePageOfType`, stayed green |
| M4 | `extensions.schema.json` and `armorer.views.schema.json`, value added but not described:<br>`-pretty: with no word alone on its last line, where a program can.` | **survived** |
| M5 | `internal/css/values.go`, CSS generated again:<br>`-Selector: ":read-write",`<br>`+Selector: "textarea, [contenteditable]",` | Go line alone: `TestWriteGivesEachStyleAClass`, `TestWriteGivesAnOldStyleTheRulesOfTheNewOne`. **Survived** once the same line was also changed in the expected sheet of `styles_test.go`: no browser test saw it |
| M6 | `tokens/testdata/browser/page.html`, `.around`, old line back:<br>`-text-wrap-style: stable;`<br>`+text-wrap-style: pretty;` | **survived** |

**Survivors.** I tried each test below in the copy: green with no fault, red on its own fault.

- **M1.** Who writes a program from the page evens out the lines of every paragraph, and lets a title end on one word.
  - Test: like `TestAProgramIsToldTheFeatureOfEachKindOfFigures`. For the schema description and `rowOfMember(t, "wrap")`, want `balance\b[^.]*\bas many lines` and `pretty\b[^.]*\b(word alone|single word)`.
- **M2.** A reader expects it of a figure in `.type-data`, which does not have it, and is not told that `.type-voice` does.
  - Test: the classes named before "leave no word alone", in `docs/web.md` and in `CHANGELOG.md`, equal the styles whose `drawnStyle` has `text-wrap-style` `pretty`. Today's words are "leave no short word alone", so the test must look for those.
- **M4.** The schema accepts `pretty` and never says what it does. The two schemas are held equal, so the same omission in both passes.
  - Test: the one of M1, looped over `wrap.Enum`, so that a value with no words fails. It catches both faults.
- **M5.** Words already written change line while someone types in a text that wears a class.
  - Seen in the pinned browser: `textarea.type-body`, and a `<p class="type-body">` inside an editable `<div>`, become `pretty`. In that `<p>`, 4 letters of 165 moved earlier words, against 0 with the change.
  - The tests read a `<textarea>` with no class, and a class only on the editable element itself.
  - Test: in `example.js` add `wear("textarea", "type-body", long)`, and append `wear("p", "type-body", long)` inside the editable field. In `exampleParts` want `stable` for `textarea.type-body` and `[contenteditable]>.type-body`.
  - On the newer worktree, by reading only: the new `.type-title:disabled` part covers a `<textarea>` with a class. No part covers a class inside an editable box, so `:is([contenteditable], textarea)` would probably still pass.
- **M6.** Nobody sees anything: the test goes blind. The text around the styles is `pretty` too, so this page can no longer tell a class that sets `pretty` from one that inherits it. The writer's own tests still hold that.
  - Test: the one `text-wrap-style` value in `page.html` is the `drawnStyle` value of no signed style in any view.

**What went differently from the brief**
- `task generate` does not run in the copy, since its Taskfile includes `../tools`. I ran the steps of `scripts/generate` by hand (`go run ./cmd/generate`, same six files, same order). With no fault they gave the files back unchanged.
- mise refused the copy's `mise.toml` as not trusted. I took it as a no and did not trust it.
- `trial/` already held an earlier trial that ended at 21:26. My rsync wrote over its `armorer/`, which still has an old `.ai-docs`; its other files are untouched.
- I wrote nothing in the worktree. The copy is back to its 22:09 state, and my scripts and logs are in `<scratch>/trial/wrap-trial`.
