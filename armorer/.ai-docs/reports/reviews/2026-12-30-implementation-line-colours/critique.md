<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The critique of the implementation of the colours of a line, 2026-12-30

A part of `.ai-docs/reports/reviews/2026-12-30-implementation-line-colours.md`: the brief and the reply of
the two critics and of the mutation trial, word for word, but for the paths of the machine, which are
`<repo>` and `<scratch>`. Each was started with one sentence more, "Your brief is the file (…). Read it
whole, then do what it asks. It is the whole of your task: nothing else is told to you."

## Brief A

> You are critic A of two. In all you write use the letter A: `### Reply A`, findings `A1`, `A2`, ..., and end with a line `- Count A: N findings`.
>
> Find what is wrong. Each finding with evidence anyone can rerun.
>
> The work, whole: one change of the project Armorer, not committed yet, in the worktree `<repo>` and, the same, in your own scratch copy `<scratch>`: there `git diff --cached HEAD` shows all of it, its docs too. The project is the folder `armorer/`; paths in the docs start from it. The folder `armorer/.ai-docs/reports/reviews/2026-12-30-implementation-line-colours/` is part of it: one picture, and the scripts that drew it and that plant faults; its report is not written yet.
>
> The request, as it was given: "Only the first piece" of the plan of the design `armorer/.ai-docs/reports/designs/2026-12-30-line-colours.md`, "Plan", item 1 (its patch is `source/1-lines.patch` beside it), "with the corrections of the review inside: the progress bar as one open line; the 35 with its reason in `tokens.md`; the new words of `color.border.structure`. The exception to ADR 0006, and ADR 0154, stay out, waiting for the user: no word of this commit promises them. Another session is rewriting the page to copy in `armorer/README.md`: touch only the lines you need." The three answers of the review, by the session that decides for the user:
> 1. The progress bar: "One open line, as the axis of a chart, under the part done in ink. It keeps one meaning for a closed edge on four sides."
> 2. The gap of 35: "Keep 35, with its reason and the numbers in tokens.md. Call it a judgment, not a measure."
> 3. The words of `color.border.structure`: "A line that parts: sections, rows, the head of a table, the bar at the top of a page; the grid and the axes of a chart, the scale of a progress bar, the frame of a cover, and the lines that stay beside an open answer or, outside its own edge, round a dialog. Never what can be pressed."
> The other corrections of that review are its findings 2, 3 and 8 to 12. Its report, `armorer/.ai-docs/reports/reviews/2026-12-30-design-line-colours.md`, and its folder hold the findings of others: open them only after your own findings are written, to check that each correction is there, and say so.
>
> Judge: does the change do what was asked, no less and no more? The fidelity of its docs too: read the doc of each path first, write what it says the change does, then find where the code does otherwise. Read every sentence the change writes beside every other that speaks of the same thing.
>
> Read first, whole: `armorer/CLAUDE.md`, `armorer/.ai-docs/principles.md`, the "Design characteristics" of `armorer/README.md`, `armorer/.ai-docs/sources.md`. Then the bar, in `armorer/.claude/skills/revisiona/checklist.md`: "Scale of gravity", and your half of the sections: "Reversibility and blast radius", "Configuration and composition", "State and data", "Start and storage", "Deployment and update", "Design system". The other half is of the other critic. Then the docs of the paths touched: `armorer/.ai-docs/code/tokens.md`, `armorer/.ai-docs/code/tokens/unheld.md`, `armorer/.ai-docs/code/docs.md`, `armorer/.ai-docs/topics/design.md`, `armorer/.ai-docs/topics/design/space.md`, and the ADRs in force 0006, 0011, 0013, 0143, 0146 and 0148 in `armorer/.ai-docs/decisions/`.
>
> Limits, binding:
> - Change nothing outside your scratch copy. No push, no pull request, no commit elsewhere.
> - Do not open or use anything in `.ai-docs/reports/systems/2026-12-25-space-and-shape-alternatives` (folder or report), nor its seven cases: start from the problem.
> - Of `apca-w3` and `Myndex/SAPC-APCA` open nothing but the published document that `sources.md` names (ADR 0034). Never read `assets/` at the root. No Figma: you have no access to it, and no link or key of it goes in what you write.
> - No test longer than two minutes. Every `go test`, and any trial that may not end, runs under a ceiling, from `armorer/` of your scratch copy: `MISE_TRUSTED_CONFIG_PATHS=<scratch> nice systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 mise exec -- go test -timeout 60s ./tokens/ ./internal/contrast/ ./docs/`, one at a time. After a change to a token, `./scripts/generate` first. Never `task check`, `task verify` or the tests of the whole repository.
> - No `WebFetch`. No subagent.
>
> Reply in the shape your definition gives, in English, with `<scratch>` in the place of the path of your copy and `<repo>` in the place of the path of the worktree. Your final message is the reply itself, whole.

## Brief B

The same as A, but for these two lines:

> You are critic B of two. In all you write use the letter B: `### Reply B`, findings `B1`, `B2`, ..., and end with a line `- Count B: N findings`.
>
> Read first, whole: `armorer/CLAUDE.md`, `armorer/.ai-docs/principles.md`, the "Design characteristics" of `armorer/README.md`, `armorer/.ai-docs/sources.md`. Then the bar, in `armorer/.claude/skills/revisiona/checklist.md`: "Scale of gravity", and your half of the sections: "Services", "Security", "Dependencies and cost", "Tests", "What is seen". The other half is of the other critic. Then the docs of the paths touched: `armorer/.ai-docs/code/tokens.md`, `armorer/.ai-docs/code/tokens/tests.md`, `armorer/.ai-docs/code/tokens/unheld.md`, `armorer/.ai-docs/code/internal/contrast.md`, `armorer/.ai-docs/topics/design/space.md`, and the ADRs in force 0006, 0011, 0013, 0143, 0146 and 0148 in `armorer/.ai-docs/decisions/`.

## Brief M

> You run a mutation trial, letter M. You are given one change of the project Armorer, not committed yet, in your own scratch copy `<scratch>`: there `git diff --cached HEAD` shows it whole. The project is the folder `armorer/`.
>
> Read first `armorer/CLAUDE.md`, then the diff, then `armorer/.ai-docs/code/tokens/tests.md` and `armorer/.ai-docs/code/tokens/unheld.md`. Do not open `armorer/.ai-docs/reports/`: what others tried is there.
>
> Make six small faults in what the change adds or touches, one at a time, each alone: a value changed, a condition or an order inverted, an element left out, a name swapped with another that exists. Choose the ones you think the tests would miss, in the data, in the tests' own rules, in the generated files, in `README.md`, `docs/colour.md` and `CHANGELOG.md`; not only the obvious ones. After a change to a token or to its words run `./scripts/generate` from `armorer/`, unless the fault is a generated file left out of line. For each, run the tests, note which test failed and its message in a line, or "survived", then put the copy back as it was (`git checkout -- .` from the root of the copy, which goes back to the staged change) and check with `git diff --stat` that it is clean.
>
> How to run the tests, from `armorer/` of the copy, one run at a time: `MISE_TRUSTED_CONFIG_PATHS=<scratch> nice systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 mise exec -- go test -timeout 90s ./tokens/ ./internal/contrast/ ./docs/ ./cmd/...`. For a generated file the check is `./scripts/generate --check`.
>
> Limits, binding: change nothing outside your copy; no commit, no push; no test longer than two minutes; never `task check`, `task verify` or the tests of the whole repository; do not open `.ai-docs/reports/systems/2026-12-25-space-and-shape-alternatives`, nor `assets/` at the root; of `apca-w3` and `Myndex/SAPC-APCA` open nothing (ADR 0034); no web, no Figma, no subagent; never raise your privileges.
>
> Reply in English, as your final message, starting with `### Reply M`: a table `| # | Fault, with its file and line | Command | Result: the test that failed, or survived |`, M1 to M6; for each survivor one line on what a reader or a product would see wrong, and the test that would catch it, or why none should. Write `<scratch>` in the place of the path of your copy. End with `- Count M: 6 faults, K killed, S survived`.

## Replies

### Reply A

- Given: the staged change (`<scratch>`, byte for byte the same diff as `<repo>`: both `git diff --cached HEAD` have sha1 `7ecede05…`), the request, the three answers of the review, the bar and the docs to read. Not given: the report of this implementation (not written yet), any verdict of its author, Figma. The report of the design review was opened only after findings A1 to A6 were formed. It then added one piece of evidence to A1 and one to A2, marked there.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback.
- Paths below start from `<scratch>/armorer/`.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| A1 | **The public page publishes a looser rule than ADR 0006 for every line and edge, and nothing in `.ai-docs/` records it.** `docs/colour.md`, "Contrast", now says "a line or an edge against the surface it is drawn on". ADR 0006, decided by the user, asks Lc 45 of graphical objects "against each adjacent colour", and `.ai-docs/topics/design.md:119` still repeats it with no exception. The new sentence covers all lines and edges, not only the case that needs it (a layer in front crossing ink). The change's own advice already uses the looser rule: the blue scale under the ink of a progress bar is under 45. The request keeps the exception to ADR 0006 out of this commit. This is a second departure, unnamed. In practice, someone who draws a grey edge against a dark fill reads the page and thinks it passes. The same file's reasons still say "The edge of a control against what is next to it" (`tokens/contrast.json`, the three `color.border.control.*` rules). Fix: keep "what is next to them" for all. Name the one case that misses, the outer side of the layer in front over ink, and the scale under the done part if it stays. Record that limit in "Open points" of `space.md`, for the user. | important | `docs/colour.md`, "Contrast"; ADR 0006, "Decision"; `.ai-docs/topics/design.md:118-119`. Measured with `internal/contrast.Lc` on the resolved tokens, by a throwaway test since removed: `color.border.structure` on `color.action.primary` is 36.2 in light and 38.9 in dark; `color.border.control` on it is 33.9 and 41.9. Read afterwards: finding 3 of the design review proposed these words. It restored the old rule for the other three things, and does not say why a line may leave ADR 0006. | verified (words), reproduced (numbers) | a decision of the user, or an ADR in force, that limits the 45 of a line or an edge to one side |
| A2 | **The reason written for the 35 is wrong about the step.** `tokens.md` says "the grey may take the next stronger step, `neutral.58` at 35.1". The next step is `neutral.59`: the round of the neutrals is 0.01, and "a role that names a step is what makes it". 58 is only the next one that some role already names. So the numbers a reader needs are 59 at 36.5 and 58 at 35.1: 35 leaves two steps, 36 leaves one, 37 none. The sentence hides that 36 was possible. The words were asked for as "its reason and the numbers". Fix: "the grey may grow two steps stronger, to `neutral.58` at 35.1; at 37 it could not grow by one". | minor | `.ai-docs/code/tokens.md`, "The constraints"; `.ai-docs/code/tokens/rules.md`, "The neutrals". Measured on the page in light: front 96.83, 60 at 58.89, 59 at 60.31 (chroma and hue of 59 taken by eye between its neighbours), 58 at 61.72. Read afterwards: finding 8 of the design review itself says "two steps stronger, to `neutral.58` at 35.1. At 37 it could not grow by one". The doc changed that reason. | reproduced | a rule that makes 59 no valid step |
| A3 | **`space.md` still counts the new role among those to add.** "The tokens" says "As built today. The plan of the third design still adds five". The five of its table "The words" not in the tokens at HEAD are `page.claims`, `window.least`, `color.border.control.disabled`, `color.border.layer.front` and `color.surface.veil`. This change adds the fourth, so four are left. The same file says 130 lines above that `color.border.layer.front` is built. The plan of the design named this very place (`space.md:150`) as one to update. Fix: "four". | minor | `.ai-docs/topics/design/space.md:153`, against `:20-24`; the third design, "The words"; the design, "Plan", 1, "Docs" | verified | a fifth token of that table that is still not in `tokens/` |
| A4 | **The new status in `space.md` drops a fact.** HEAD said that piece 1 also shipped the words of four colours of piece 2: `color.action.destructive.pressed`, `color.mark.node`, `color.surface.raised` and `.pressed`. The new paragraph says that of piece 2 "the words of the colours of a line" are built, and "Open points" that what is left of it waits for the user. The four are no colours of a line, so a reader of this doc finds them neither built nor waiting. Fix: keep the clause. | minor | `git diff --cached HEAD -- .ai-docs/topics/design/space.md`, first hunk | verified | another line of the docs in force that says those four are built |
| A5 | **The lists of what the blue line draws disagree.** The role names the scale of a progress bar and the lines beside an open answer or round a dialog. The table of the brand in `docs/colour.md`, column "Where it stands", has neither: only "the lines that part, the grid and the axes of a chart and the frame of a cover". So the page leaves out the use that `README.md` now advises. The `why` in `contrast.json` leaves out the bar at the top of a page and the frame of a cover. No test reads any of them. Fix: in the table, "the lines that part, and the others that its role names", with the link to the list of the roles (one source, principle 9), or the whole list. | minor | `docs/colour.md:31`; `tokens/theme/light.tokens.json:49`; `tokens/contrast.json:270`; `README.md:257-260` | verified | a line of that page that sends the reader to the role for the complete list of uses of the blue |
| A6 | **The advice gives the done part a role whose words exclude it.** `README.md` says to draw it in `--color-action-primary`, "nobody presses it". That role is "The fill of the primary action: ink", and `docs/colour.md` tells the reader to choose a role by what its description says. The change added the scale to the words of its role and left the other half of the same drawing out. The colour itself is right, and agrees with the `accent-color` rule already there. Fix: name the done part of a progress bar in the description of `color.action.primary`, with its changelog line, or record it as an open point. That is a change of meaning, so the deciding session answers. | minor | `README.md:257-260`; `tokens/theme/light.tokens.json`, `color.action.primary.$root`; `docs/colour.md`, "Take a role, never a colour" | verified | a description or a page that gives this role to what is not pressed |
| A7 | **The picture cannot be made again from its folder.** `bar.mjs` writes `window.png`, `forced.png` and `paper.pdf`. The file kept is one PNG with the three stacked, and no script turns the PDF into an image or joins them. `bar.mjs` also imports a browser module from an argument, with no usage line and no name for the module. Principle 19 asks for a render "made from the source by a command". Fix: add the last step, or give the commands and the module in the report still to be written. | minor | `.ai-docs/reports/reviews/2026-12-30-implementation-line-colours/source/bar.mjs`, whole; `bar.py`, whole | verified | the report, once written, with the full command |

- Runner-up: for the progress bar, no advice until the component exists. Its best case: `README.md` now gives a drawing in prose, with two roles, a rule for forced colours and one for paper, while Armorer has no component and no test reads which roles the sentence recommends (`unheld.md` says so). Saying only "where the edge is too faint, wait for the component" would avoid A6 and half of A1. It loses because the native bar is too faint today, and because the deciding session chose the open line.

Right as it is:

- The words of `color.border.structure` are those of answer 3, letter for letter, in both themes and in `roles.md`.
- The progress bar is one open line under the part done in ink, in `README.md`, `space.md`, the role, its `why` and the changelog. None of them still gives it a closed edge.
- The picture uses the real colours: pixels read as `#7883B2` in light and `#9AA3C5` in dark and Brand. The two rules that `README.md` names do keep the done part in forced colours and on paper.
- The 35 is called "a judgement and no measure", with who decided and when.
- No added line names ADR 0154, the exception, or a dim edge (searched in the added lines). `space.md` points only to the open question that was already there.
- The name follows ADRs 0013 and 0143. The role has a value in light and dark, Brand takes the dark one, and three pairs and a gap hold it.
- The faults seeded for the gap stand just inside and just outside the limit.
- Doors: all two-way in 0.x (ADR 0011), nothing deployed, no kept data. "State and data", "Start and storage" and "Deployment and update" have nothing to attack here.
- The counts hold: 44 rules, 112 rows, 110 in each view, 6600 measures, ten gaps, fifteen faults, 33 roles. No older count is left in the docs in force.
- `README.md` is touched in two bullets only, away from the page to copy.
- The changelog has a line for each role whose words change, and for the new one.
- `go test ./tokens/ ./internal/contrast/ ./docs/` under the ceiling is green (18.0 s, 0.003 s, 0.1 s). `AGENTS.md` and `CLAUDE.md` are equal, and `git diff --check` is clean.
- Corrections of the design review, checked after my own findings: 1, 2, 3, 4, 8, 9, 10, 11 and 12 are each there. Correction 3 leaves A1 open, and correction 8 was reworded into A2.

Not done: `mutate.py` was read and not run; `task check` and the lint were not run, by the limits; nothing was tried with people or in a second browser.

- Count A: 7 findings

### Reply B

- **Given:** the brief, the staged change in `<scratch>` (`git diff --cached HEAD`), and the docs and ADRs the brief names. **Not given:** a report of the implementation (not written yet) or any claim by the author about how sure they are.
- **State judged:** `<scratch>`. `<repo>` was edited while I worked (02:32 to 02:36), so the two are no longer the same. Seven files differ: `tokens.md`, `bar.py`, `space.md`, `colour.md`, `README.md`, `contrast.json`, `tokens_test.go`. I read that difference and say below where it already mends a finding. I did not test the edited state.
- **Order kept:** I settled my findings before I opened the review of the design. After that I added only its context to B1, and B8 from the difference with `<repo>`.
- **Outside the scratch copy:** I made one trial folder beside it, in the same job folder, and removed it.
- **Tools:** Read, Bash, WebSearch (not used), SubagentHandback.

Paths start from `<scratch>/armorer/`.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| B1 | **The public page writes a second exception to ADR 0006, and nobody put it to the user.** ADR 0006 (decided by the user) asks Lc 45 of every graphical object "against each adjacent colour". `docs/colour.md` now asks it of a line or an edge only "against the surface it is drawn on". It also says the outer side of the edge in front "is not seen there" on a filled button or a highlight, which is Lc 0. The request keeps the exception to ADR 0006 out of this commit. The design records that the delegation of the manager session "does not reach ADR 0006", so that session cannot settle this either. The files also disagree: `.ai-docs/topics/design.md:118-119` still says "each adjacent colour", and the three edges in `contrast.json` say "against what is next to it". The limit itself is harmless, since the inner side has 96.0 or more. What is missing is who accepted it. Fix: add it to the question already open for the user in `space.md`, "Open points", or have the user confirm that one side at 45 meets ADR 0006. Then make `design.md` say the same as the page. | important, to decide | `docs/colour.md:50-51`, `:58-60`; ADR 0006, "Decision"; `.ai-docs/topics/design.md:118-119`; `tokens/contrast.json:280,290,300`; design report, "To decide", 1 | the texts: verified. That this counts as an exception: inferred | a line where the user accepts Lc 45 on one side of an edge |
| B2 | **The new advice on the progress bar misses the page's own rule on contrast.** `docs/colour.md:58-60` asks Lc 45 of "each part of a drawing" against what is next to it. The part that is done stands directly on the blue line: 38.3 in light, 42.9 in dark and Brand. No pair measures the two together. A reader is not harmed, since the bar has 95 or more against the page on its other sides. But the page and the README cannot both be followed to the letter. Fix: one clause in "Contrast" for two marks of one drawing that touch, as a run on its line of zero does too, or a gap. | minor | `contrast.Lc` of `internal/contrast` on `#15161C` over `#7883B2`, and `#F0EDF1` over `#9AA3C5`. In the picture the two colours touch at rows 28-29 | reproduced | a pair or a sentence that covers two touching marks |
| B3 | **`mutate.py` stops working the moment this change is committed.** It finds the faults by comparing the files with `HEAD`. After the commit nothing differs, `next(...)` finds no gap, and the script dies with a traceback before it runs even the fault "none". The report's evidence could then not be run again from the repository. Fix: take the base commit as an argument, and refuse with a message when nothing differs. | minor | Copy `armorer/` to a new repository, commit it, run `mutate.py . <folder> 0/1 none`: `RuntimeError: generator raised StopIteration`, from line 286. Cause: line 118 | reproduced | a run from a commit that holds the change |
| B4 | **The role that draws the state line does not say so.** The words of `color.action.primary.hover` and `.pressed` put a line "in the ink of its words" inside the fill, and `contrast.json` gives that use to `color.text.inverse`. The description of `color.text.inverse` still names only labels and highlighted text, and the changelog says nothing of its new use. Who opens the list of the roles at that ink does not find the line. | minor | `tokens/contrast.json:114`; `tokens/generated/roles.md:79`; `CHANGELOG.md`, the lines on `color.text.inverse` | verified | a sentence on that line in the role's description |
| B5 | **The advice on the progress bar gives two colours and no thickness.** Two tokens could fit: `--edge-rest`, and `--data-scale-thickness`, "the line of zero, and those of a grid". The README calls it only "one open line", and `bar.py` writes `1px` by hand. Each reader will choose alone. Fix: name one. | minor | `README.md:255-261`, `:572`; `source/bar.py`, the rule for `i` | verified | a thickness named in that bullet |
| B6 | **"Lines and edges" leaves out two of the cases that the roles name.** With a menu open, the window under it keeps the ink: the role says "and of the one it was opened from". A window behind takes the grey of a control. The page speaks only of "a menu, a dialog or a window in front". Who reads that page alone has no rule for the other two, and may turn the window under its menu grey, the sign that ADR 0143 uses for "behind". | minor | `docs/colour.md:49-51` beside the descriptions of `color.border.layer.front` and `color.border.control` in `tokens/theme/light.tokens.json` | verified | either case written on that page |
| B7 | **In `<scratch>` the picture cannot be made again from its scripts.** `bar.mjs` imports a module given as an argument, and nothing says which. No script turns `paper.pdf` into an image or joins the three parts. With the `shoot.mjs` of the design `2026-12-26-space-and-shape-rules-3`, the window part comes out pixel for pixel the same, so the picture is honest. **`<repo>` already mends this:** `bar.py` now names the module and joins the parts. I read that version and did not run it. | minor | `source/bar.mjs:7`; my redraw of `window.png` compared with the top 240 rows of the picture: no difference | reproduced in `<scratch>` | a run of the new `bar.py` that gives the same picture |
| B8 | **`space.md`, "The tokens", still says the plan "adds five" tokens** after this change built one of them, `color.border.layer.front`. **`<repo>` already says four.** | minor | `.ai-docs/topics/design/space.md:153`; the tokens marked new in the third design and not built: `page.claims`, `window.least`, `color.border.control.disabled`, `color.surface.veil` | verified | a fifth token not built yet |

- **Runner-up:** no advice on a progress bar until the component exists. Nothing in the repository draws one, no test reads the advice (`unheld.md` says so), and it brings B2 and B5. It also asks each reader to remember two more rules, for forced colours and for paper. It loses because the old advice, a grey edge, became false with the new words of `color.border.control`, and the manager session chose the open line.

**Right as it is**

- **Tests:** `./tokens/ ./internal/contrast/ ./docs/` are green in `<scratch>`, and `./scripts/generate` changes no file.
- **The gap of 35 is held on both sides.** Left out, or set to 0, 34, 34.9, 35.1, 36 or 38, each value I ran fails a test (0 was not run). The two new seeded colours sit just inside and just outside it.
- **The numbers in the docs:** 44 rules, 112 rows, 110 measures in each view and 6600 in all, ten gaps, fifteen seeded faults and 33 roles all agree with the code. No old count is left in the docs in force.
- **The words of `color.border.structure`** are the answer of the review, letter for letter, in both themes and in the list of the roles.
- **The progress bar is one open line in the README and in the picture.** The pixels are the signed colours in light, dark and Brand. With the two rules the part that is done stays in forced colours and on paper; without them it is lost, but in Brand on paper. Its colour has its pair on the page and on the raised ground.
- **Misspelt names:** `--edge-rest`, `--edge-pressed` and `--color-border-structure` misspelt in the new README lines each fail a test. So do the words of the role changed in one theme alone.
- **Scope:** no word promises ADR 0154 or `color.border.control.disabled`. The README changes two bullets and nothing else, so the other session's page is untouched.
- **Services, security, dependencies:** the change adds no process, port, permission, secret or dependency.

**The corrections of the review, checked last in `<scratch>`**

| Its finding | There? |
| --- | --- |
| 1, one open line | yes: README, role, reason of the pair, changelog |
| 2, the limit told to its reader | yes, in `docs/colour.md` and in the reason of the pair; but see B1 |
| 3, the 45 loosened for the ring, icons and drawings | yes, the old words are back for those three; the narrower rule stays for lines and edges, B1 |
| 4, the words of the role | yes |
| 8, the gap in `tokens.md`, called a judgement | yes. The review says the grey may grow "two steps"; `<scratch>` says "the next stronger step". `<repo>` now says two steps of 0.01 |
| 9, "at rest" | yes, in the reason of the gap, with the open point in `space.md` |
| 10, faults close to the limit | yes, two |
| 11, the row of Flux Blue | yes: it names the grid, the axes and the frame. It left out the scale of a progress bar and the lines that stay; `<repo>` now sends to the role |
| 12, the line of `hover` | yes |

**Not checked:** the whole repository, the linters, the full list of faults of `mutate.py`, forced colours on paper for the progress bar, a second browser, scale 2, anything with people.

- Count B: 8 findings

### Reply M

`T` is the command of the brief, run from `<scratch>/armorer`: `MISE_TRUSTED_CONFIG_PATHS=<scratch> nice systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 mise exec -- go test -timeout 90s ./tokens/ ./internal/contrast/ ./docs/ ./cmd/...`. Before the first fault, `T` and `./scripts/generate --check` were both green. After each fault `git checkout -- .` was run and `git diff --stat` was empty.

| # | Fault, with its file and line | Command | Result: the test that failed, or survived |
| --- | --- | --- | --- |
| M1 | `tokens/theme/light.tokens.json:22` and `tokens/theme/dark.tokens.json:22`: in the words of `color.action.primary.pressed` the two edges are swapped, "of edge.pressed under the pointer, of edge.rest while pressed". Generated again, so `tokens/generated/roles.md:18` says it too. | `./scripts/generate`, `T`, `./scripts/generate --check` | survived |
| M2 | `tokens/tokens_test.go:911`: in `isRoleName` the order of the ordinal and the state is inverted, `(\.(front\|hover\|pressed))?(\.[1-9])?` for `(\.[1-9])?(\.(front\|hover\|pressed))?`. | `T` | survived |
| M3 | `README.md:260-261`: the two classes are swapped in the advice on the progress bar, "keep it in forced colours as `.filled` below does, and on paper as `.bar` does". | `T` | survived |
| M4 | `docs/colour.md:48-49`: the two roles are swapped, "A line that parts takes `color.border.control`" and "An edge takes `color.border.structure`". | `T` | survived |
| M5 | `CHANGELOG.md:179-180`: the entry "`color.text.disabled` is also for the tick or the dot of a choice that does not answer" is left out. | `T` | survived |
| M6 | `tokens/generated/armorer.css:77`: `--color-border-layer-front` is left out of the block of Brand, and the file is not generated again. | `T`, `./scripts/generate --check` | killed by four tests. `TestBrandWritesEveryRoleButTheOneTheReadmeNames`: "Brand writes [...], want [...]". `TestBrowserGivesTheSignedColorsInEveryCombination` and `TestBrowserKeepsTheRulesOfTheReadmeInForcedColors`: "color.border.layer.front is oklch(0.2 0.0121 278.34), want oklch(0.95 0.0055 312.81)", for a section with a theme inside Brand. `TestGeneratedFilesAreInLine`: "is not what its sources give". `--check` exits 1. |

The survivors:

- **M1:**
  - What goes wrong: a product draws the thick line under the pointer and the thin one while pressed. That is the opposite of `color.action.destructive.pressed` and of `CHANGELOG.md`.
  - Test: `unheld.md` lists it already ("the meaning of a role changed in both themes"). A cheap one exists all the same: the phrase "of edge.rest under the pointer, of edge.pressed while pressed" is the same, word for word, in the two `pressed` fills. A test could ask that both name the two edges in the same order, with no copy of the sentence.
- **M2:**
  - What goes wrong: nothing in a product today. By the changed expression, a later `color.border.control.hover.1` would be taken as a name, and a correct `color.data.series.1.hover` refused.
  - Test: add `color.data.series.1.hover` to the names that `TestRoleNamesFollowTheGrammar` takes, and `color.border.control.hover.1` to those it refuses. No case has both an ordinal and a state. `unheld.md` does not list it.
- **M3:**
  - What goes wrong: in the block of forced colours there is no rule for `.filled`, and `.bar` has no `print-color-adjust`. Who follows the sentence loses the done part of the bar in forced colours and on paper.
  - Test: the class named after "in forced colours as" is a selector of the `forced-colors` block of `README.md`, and the class named after "on paper as" has `print-color-adjust: exact` in its rules.
  - `unheld.md` excepts "each name, value, link and selector" from what is unheld in the lists beside the rules. For a class named in a sentence this is not so: either the test or that line should change.
- **M4:**
  - What goes wrong: a reader draws the rows of a table in grey and the edges of controls in Flux Blue. The table of the same page forbids that ("Never: the edge of a control").
  - Test: `.ai-docs/code/docs.md` leaves a rule turned round to a review. This one can be held from the data: the role named by "A line that parts takes" is the one that has `primitive.brand.secondary`, which `rolesIn` of `docs/docs_test.go` already finds.
- **M5:**
  - What goes wrong: a product that draws the tick of a disabled choice in another ink is never told that its role has changed. The head of the changelog promises "every change to a name, a value or a meaning".
  - Test: none should. The tests see one state of the files and not the one before, so they cannot know that a meaning changed. A review compares each changed `$description` with "Changed".

One slip against the limits: I made two things outside the copy, an empty folder `M-out` beside it and a temporary file in `/dev/shm` with the output of M6. I removed both. The copy is back to the staged change (23 files, 804 insertions, 60 deletions), with no commit.

- Count M: 6 faults, 1 killed, 5 survived

## Rebuttal

None: no finding was rejected.
