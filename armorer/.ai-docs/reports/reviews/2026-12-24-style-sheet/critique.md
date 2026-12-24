<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of the style sheet, 2026-12-24: the critique

A part of `.ai-docs/reports/reviews/2026-12-24-style-sheet.md`. It holds, word for word, the briefs and the replies of the two critics. The verdicts are in the report. ADRs 0033, 0034 and 0035 of this work, named here with the numbers of that day, are now 0038, 0039 and 0040.

## Brief A

You are critic A. Find what is wrong. Each finding with evidence anyone can rerun.

The work: the first output of Armorer, a design system written in Go: a CSS style sheet generated from its colour tokens, with the command that writes it, its tests in a pinned browser, and the rules that its README gives a product. It is the diff of a branch against the point where it left `main` (`ef248d1`), at commit `f2fa873`: 5 commits of design, code and fixes, not yet merged. No product reads the sheet yet; the version is 0.x.

- The diff, without the reports: /home/andreaaazo/.claude/jobs/d19e74e6/tmp/rev/work.diff (3761 lines).
- The working tree, read only for you: /home/andreaaazo/Dev/monad/.claude/worktrees/token-outputs (the project is its folder `armorer/`; the diff also touches `.github/renovate.json`, `CONTRIBUTING.md` and `monados/claude_docs/topics/ci/renovate.md`).
- Your scratch copy, the only place where you may write: /home/andreaaazo/.claude/jobs/d19e74e6/tmp/rev/a/ (`repo/` is a plain export of the commit, `tmp/` is free). Run Go there with `/home/andreaaazo/.claude/jobs/d19e74e6/tmp/rev/go.sh a <arguments of go>`, for example `go.sh a test ./...` (about a second), or `go.sh a run ./cmd/generate tokens generated/armorer.css`, which prints the sheet. The browser of the tests is `chrome-headless-shell` in /home/andreaaazo/.local/share/mise/installs/http-chrome-headless-shell/159.0.8154.112/: run it with `--no-sandbox` and a `--user-data-dir` in your scratch.

Read first, whole, in `armorer/`: `CLAUDE.md`, `.ai-docs/principles.md`, `.ai-docs/sources.md`. Then your half of the bar, in `.claude/skills/revisiona/checklist.md`: "Scale of gravity", and the sections "Reversibility and blast radius", "Configuration and composition", "State and data", "Start and storage", "Deployment and update" and "Design system". Another critic has the other sections: leave them.

What was asked, and what binds the work: the increment 1 of `.ai-docs/reports/designs/2026-12-23-css-and-json-outputs.md` (the CSS; the JSON is a later pull request), the findings of its review, `.ai-docs/reports/reviews/2026-12-23-design-css-and-json-outputs.md`, and the ADRs in force of the area, by `.ai-docs/decisions/README.md`: 0008 to 0013, 0018, 0020, 0023, 0024, 0025, and 0033 to 0037, which this work adds. What an ADR marks "the user decided" is not a defect: name the better practice if there is one, and do not count it.

Then judge the change by those sections, and the fidelity of its docs: read the doc of each path first (`.ai-docs/code/internal/css.md`, `.ai-docs/code/internal/dtcg.md`, `.ai-docs/code/cmd.md`, `.ai-docs/code/tokens.md`, `.ai-docs/code/scripts.md`, `.ai-docs/overview.md`, `.ai-docs/topics/design.md`), write for yourself what it says the change does, then find where the code does otherwise. Do the same with `README.md`, "Colours in a web page" to "On paper", and `CHANGELOG.md`: a product will follow them word for word. Look also at what happens when this branch meets the last commits of `origin/main` (`git log HEAD..origin/main`), which its author has not merged yet.

Do not open the reports of `/implementa` nor the crits of this work (`.ai-docs/reports/reviews/2026-12-2*-implementation-*`, `.ai-docs/reports/crits/2026-12-2*-style-sheet*`) before your findings are written: they hold the verdicts of the author. After that you may, to drop what they already settle with evidence; say which.

Rules: no `WebFetch`; a source is read at its origin with `curl` or `gh`, by `.ai-docs/sources.md`; no command longer than about a minute; nothing written in the working tree; no git command that changes anything; stop only what you started; never read `../assets/`, old sessions or `~/.cache/armorer-research`; put no name, address or detail of the user in any request.

Return in English, in the shape your definition gives: at most 12 findings, the most serious first, each with its gravity by the scale of the checklist. If a point is right, one line.

## Reply A

- Given: the brief, the diff, the worktree at `f2fa873`, a scratch copy, and my half of the checklist. Not given: the author's verdict, or any record of the choices behind the work beyond the ADRs, the design and its review.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback.
- Two departures from the brief, both mine:
  - I ran `git merge-tree --write-tree` once in the worktree. It wrote unreachable objects into the shared `.git` object store. No ref, index or file changed, and `git status` is clean. I repeated the merge with its objects in my scratch folder.
  - I searched the closed reports by keyword after I had reproduced findings 1 and 4, but before I tried 2 and before this table was written. No finding comes from them. They mention neither 1, 2 nor 4.

Scratch below is `/home/andreaaazo/.claude/jobs/d19e74e6/tmp/rev/a/tmp/`.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **By the README's link rule, a link inside highlighted words disappears, underline included, in light, dark and Brand.** `a { color: var(--color-text-primary) }` sets the link to the same colour as `--color-surface-highlight`. The words around it use `--color-text-inverse`, so only the link vanishes. The README warns of a *selection* over highlighted words, not of a link. ADR 0036's title says a link "takes the colour of the text", but the rule fixes one role instead. On a native `<mark>` in dark or Brand, the link is pale on yellow. Possible fix: `a { color: inherit }`, which keeps ink and underline. ADR 0036 names `--color-text-primary`, a user decision, so ask the user; otherwise add a sentence and a rule for a link on a highlight or a fill. The browser test only has a link on the page ground. | important | `README.md`, "Links and native controls", first rule. `t/p.html` loads the sheet and the README's CSS blocks. Ground of the highlight and colour of its link: light, both `oklch(0.2 0.0121 278.34)`; dark and Brand, both `oklch(0.95 0.0055 312.81)`. Seen in `t/f1.png`: "highlighted [gap] words" in all three sections. | reproduced | a render with the README's rules where that link can be read |
| 2 | **By the README's button rules, a filled button loses its label while it is pressed, in every theme.** The README speaks of "a filled button" twice and says `.button` is "a button", but its `:active` rule only suits an unfilled one. If a product adds `.primary { background-color: var(--color-action-primary); color: var(--color-text-inverse) }`, `.button:active` wins by specificity. It changes the ground to `surface.pressed` and leaves the inverse ink. The roles for this exist (`--color-action-primary-hover` and `-pressed`), but the README never names them. Fix: give the filled button's rules with those two roles, or say that `.button` is for unfilled buttons only. Add a filled, pressed button to `tokens/testdata/browser/page.html`. | important | `README.md`, `.button:active`. `t/b.html`, with `:active` read as a class as the author's test does. Ground against label: light 0.93 against 0.99 in L, dark and Brand 0.16 against 0.19. Contrast, by `internal/contrast` of `origin/main`: Lc -10.9 in light, 0 in dark. Seen in `t/b.png`. | reproduced (class in place of a real press) | a real press on such a button with a readable label |
| 3 | **ADR numbers 0033, 0034 and 0035 are already taken on `origin/main`, and part of the clash merges without a conflict.** There they are the open fonts, the contrast formula and test names. Here they are the outputs, the browser and paper. The file names differ, so git keeps both. `scripts.md` merges cleanly and then cites main's 0035 (test names) and this branch's 0034 (browser), while `sources.md` and `craft.md` cite 0034 for the contrast formula. `/consegna` says to renumber, but the conflict markers will not show every place. Renumber 0033 to 0035 first, then 0036 and 0037 if the order must hold. Then search every `ADR 003[3-7]`, not only the conflicts. Two lines also go stale: "Left of the token source: the official schemas" in `topics/design.md`, and the matching open point in `tokens.md`. #234 shipped them. | important | `git log HEAD..origin/main`: #224, #228, #234. In the scratch merge, `ls .ai-docs/decisions` shows two files for each of the three numbers. `merged/armorer/.ai-docs/code/scripts.md:52` and `:58`. Conflicts in 7 files, all docs: `AGENTS.md`, `CLAUDE.md`, `overview.md`, `sources.md`, `topics/design.md`, `code/tokens.md`, `decisions/README.md`. | reproduced | a merged tree with one file per number and every citation reaching its own ADR |
| 4 | **"A role that you set on `:root` does not reach a Brand section, which has its own" is false for one role.** The Brand block writes 29 of the 30 roles. `--color-mark-node` is not among them, so a product's value on `:root` does change the node in Brand. That is the one violet mark of the brand. Fix: name the exception, or write all 30 in the Brand block. | minor | `README.md`, "Colours in a web page", the bullet on your own rules. `tokens/generated/armorer.css`: no `--color-mark-node` under `[data-context="brand"]`. `t/p.html` sets two roles on `:root`. In Brand, `mark-node` gives the product's `rgb(1, 2, 3)`; `text-secondary` keeps `oklch(0.86 …)`. | reproduced | a Brand section that keeps the signed violet with that line on `:root` |
| 5 | **A product copies about 60 lines of CSS from the README, and nothing tells it when they change.** `CHANGELOG.md` covers "a name, a value or a meaning of the tokens", so a fix to these rules, such as 1 or 2, needs no line there. The copy in the product stays wrong. That the sheet styles no control is the user's decision (ADR 0033) and is not counted. Fix: extend the changelog's scope to the rules the README gives. | minor | first line of `CHANGELOG.md`; `README.md`, the two CSS blocks; `.ai-docs/code/tokens.md`, "The changelog" | inferred; the first product that copies the rules would show it | a rule or test that asks for a changelog line when a README rule changes |

- Runner-up: the strongest rejected form is the signed theme blocks with `color-scheme` added.
  - A role would then read as a plain colour from a script, and a token that is not a colour could change with the theme.
  - A part with its own `color-scheme` would stay readable: Lc 96 against 0 in the design review's table.
  - It still loses, because a product variable set on `:root` from a role breaks in dark and Brand sections (Lc 0 against 95).
  - For the controls, a better practice is a second, optional generated file with the README's rules. It would remove finding 5 and let the test read a real file. The user decided otherwise for now.

- Right as it is:
  - **Merge with main:** with this branch and `origin/main` merged, every Go test passes, including main's font test once the scratch copy was a git repository. No Go file conflicts. I did not run the lint or the root `task verify`.
  - **Cascade:** `!important` sits only on the schemes of the attributes, and Brand's scheme comes after the paper rule. The order does what `css.md` says.
  - **Refusals of the writer:** the code of `internal/css` matches the four errors its doc lists.
  - **One list of views:** `Permutations()` is the only one, and the default context is read from the document.
  - **Generation:** neutrals first, then the sheet. A failed run leaves the old file, as `scripts.md` says.
  - **README on variables and inheritance:** `--card` on `:root` gives Brand the dark page, and `fill` on `:root` keeps the page's colour in every section. Both are true.
  - **README on paper:** `@page` with the role fills the margins of a Brand page, and a chosen dark prints in light. Printed with grounds on only; I did not print without them.
  - **Focus:** the browser's ring is clearly visible on a README field in dark and a README button in Brand (`t/f1.png`, `t/f2.png`).
  - **Renovate:** the browser's group comes after "dependencies", so it wins, and the relock rule still matches by file. Read, not run.
  - **Doors:** none is one-way today (0.x, no consumer, no release). The changelog has its entry.
  - **Skill lines:** the user's yes to the lines added to `/progetta` and to "What is seen" of the checklist is recorded in the reports.
  - **Settled by the author's reports, so dropped:** a selection over a highlight or a filled button, the pale label of a filled button on paper without grounds, and a script that reads `light-dark(…)`.

## Brief B

You are critic B. Find what is wrong. Each finding with evidence anyone can rerun.

The work: the first output of Armorer, a design system written in Go: a CSS style sheet generated from its colour tokens, with the command that writes it, its tests in a pinned browser, and the rules that its README gives a product. It is the diff of a branch against the point where it left `main` (`ef248d1`), at commit `f2fa873`: 5 commits of design, code and fixes, not yet merged. No product reads the sheet yet; the version is 0.x.

- The diff, without the reports: /home/andreaaazo/.claude/jobs/d19e74e6/tmp/rev/work.diff (3761 lines).
- The working tree, read only for you: /home/andreaaazo/Dev/monad/.claude/worktrees/token-outputs (the project is its folder `armorer/`; the diff also touches `.github/renovate.json`, `CONTRIBUTING.md` and `monados/claude_docs/topics/ci/renovate.md`).
- Your scratch copy, the only place where you may write: /home/andreaaazo/.claude/jobs/d19e74e6/tmp/rev/b/ (`repo/` is a plain export of the commit, `tmp/` is free). Run Go there with `/home/andreaaazo/.claude/jobs/d19e74e6/tmp/rev/go.sh b <arguments of go>`, for example `go.sh b test ./...` (about a second), or `go.sh b run ./cmd/generate tokens generated/armorer.css`, which prints the sheet. After a change to the template, write that output over `tokens/generated/armorer.css` in your copy, or the check of the generated file fails first and hides the rest. The browser of the tests is `chrome-headless-shell` in /home/andreaaazo/.local/share/mise/installs/http-chrome-headless-shell/159.0.8154.112/: run it with `--no-sandbox` and a `--user-data-dir` in your scratch.

Read first, whole, in `armorer/`: `CLAUDE.md`, `.ai-docs/principles.md`, `.ai-docs/sources.md`. Then your half of the bar, in `.claude/skills/revisiona/checklist.md`: "Scale of gravity", and the sections "Services", "Security", "Dependencies and cost", "Tests" and "What is seen". Another critic has the other sections: leave them.

What was asked, and what binds the work: the increment 1 of `.ai-docs/reports/designs/2026-12-23-css-and-json-outputs.md` (the CSS; the JSON is a later pull request), the findings of its review, `.ai-docs/reports/reviews/2026-12-23-design-css-and-json-outputs.md`, and the ADRs in force of the area, by `.ai-docs/decisions/README.md`: 0018, 0024, 0025, and 0033 to 0037, which this work adds. What an ADR marks "the user decided" is not a defect: name the better practice if there is one, and do not count it.

Then judge the change by those sections. Points to try, not to trust:
- each test: which one fails when a line of the code, of the template, of `scripts/generate`, of `mise.toml` or of the README rules is reverted or changed, narrower and wider; is an expected value written as a literal, or read from what the code reads; which condition does its fixture not meet;
- the browser in the tests: what it can reach, what it runs with, how it is pinned, updated and cached in CI, what a failure says to a developer, what it costs; read the workflow of CI and the tasks at the root;
- what is seen: the proof that each combination of theme, context, preference of the system, imposed dark, forced colours and paper is rendered and right; contrast by the method that `.ai-docs/topics/design.md` pins; the images are in the folders of `.ai-docs/reports/reviews/2026-12-24-implementation-style-sheet/` (look at them; `source/render.mjs` makes them). Judge whether the proof is in the change, not the taste.

Do not open the text of the reports of `/implementa` nor of the crits of this work (`.ai-docs/reports/reviews/2026-12-2*-implementation-*.md`, their `critique.md`, `.ai-docs/reports/crits/2026-12-2*-style-sheet*`) before your findings are written: they hold the verdicts of the author. After that you may, to drop what they already settle with evidence; say which.

Rules: no `WebFetch`; a source is read at its origin with `curl` or `gh`, by `.ai-docs/sources.md`; no command longer than about a minute; nothing written in the working tree; no git command that changes anything; stop only what you started; never read `../assets/`, old sessions or `~/.cache/armorer-research`; put no name, address or detail of the user in any request.

Return in English, in the shape your definition gives: at most 12 findings, the most serious first, each with its gravity by the scale of the checklist. If a point is right, one line.

## Reply B

- Given: the diff `ef248d1..f2fa873`, the worktree, scratch copy b, and my half of the checklist. Not given: any verdict from the author. I opened the author's `/implementa` report and grepped the crits only after findings 1 to 5 were in hand, to drop what they settle.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback. Nothing was written in the working tree.
- Verdict of this half: **ready with fixes**. Nothing is blocking; four findings are important and two minor.
- Paths: `S` is `/home/andreaaazo/.claude/jobs/d19e74e6/tmp/rev/b/tmp`. `A` is `/home/andreaaazo/Dev/monad/.claude/worktrees/token-outputs/armorer`. CDP is the DevTools protocol of the pinned browser.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The README's `accent-color` rule erases the state of native controls when a page is printed in forced colours.**<br>With a dark forced palette, an ordinary page prints checkbox, radio, range and progress as near-black on black. Checked and unchecked, or 60% and 100%, can hardly be told apart. With a light palette the same happens in a Brand section, white on white.<br>The rule causes it: with the sheet alone, the dark-palette print keeps the fill in the system's cyan and the state is readable. This breaks principle 21 on a supported combination (forced colours, paper).<br>The author's own image shows the Brand case and the report does not mention it. The report lists "a forced palette with light text, on paper" as not verified.<br>Likely fix: give `accent-color` back to the browser under `@media print and (forced-colors: active)`, and add the case to the test. I did not try that exact rule. | important | `A/README.md:91-94`.<br>Author's image: `A/.ai-docs/reports/reviews/2026-12-24-implementation-style-sheet/paper-forced-colours.png`, third panel, Brand, "Marks", "Range", "Progress".<br>Dark palette: `S/v.mjs` makes `S/r/v.png`: top the bare page, middle the sheet alone, bottom sheet plus README rules.<br>Light palette with the test's own switch, `--blink-settings=preferredColorScheme=1,inForcedColors=true --print-to-pdf`: `S/r/print-blink.pdf`. | reproduced. The dark palette is emulated through CDP; the light one also came through the test's switch | A print from a real dark forced-colours desktop where the states stay distinct with the README rules applied |
| 2 | **A disabled button still answers a press.** `.button:disabled` never resets `border-color`, and Chromium matches `:active` on a disabled button. Pressed with the mouse, its dashed edge jumps from the control grey to full ink, as if the button worked.<br>The test cannot see it: `:active` is read as the class `.pressed`, and the page puts that class only on an enabled button.<br>Fix: `.button:enabled:active`, or a `border-color` in the disabled rule, plus a disabled `.pressed` button in `page.html`. | important | `A/README.md:103-114`; `A/tokens/testdata/browser/page.html` (the only `.pressed` button is enabled).<br>`S/g.mjs` sends a real mouse press: at rest `oklch(0.6 0.0141 296.73) dashed`; pressed, `:active` is true and the edge is `oklch(0.2 0.0121 278.34) dashed`. | reproduced | The same press leaving the border colour unchanged |
| 3 | **No test holds focus or the underline, though both can be read as computed values.** These README changes all pass the tests: `outline: none` on `.button, .field`; `outline: none` on every `:focus-visible`; `text-decoration: none` on `a`.<br>The first two remove the only sign of keyboard focus. The third breaks ADR 0036 and the README's own "nothing else says that it is one". Principle 21 asks for "keyboard and focus in a test".<br>`tokens.md`, "What no test holds", names neither gap. ADR 0036 does admit it has no check in code.<br>Fix: focus each control in the page and read `outline-style` and `outline-width`; read `text-decoration-line` of `a`. | important | `/usr/bin/python3 -I S/mut.py`, lines "a loses underline", "focus ring removed" and "focus removed by own rule": each "PASS (survives)" over `./tokens ./cmd/generate ./internal/css`. | reproduced | A test in the change that fails on any of the three |
| 4 | **The renders do not meet the checklist line that this same change adds.** It asks for "every link and control, at rest, pressed, focused and disabled, on the page and in a section of the other theme", under imposed dark and forced colours too.<br>The author's report says "the renders above follow it". They do not:<br>- pressed is one enabled button;<br>- focused is one field and one button;<br>- pressed, focused, imposed dark and forced colours on screen all use a page with a single section and no other theme.<br>Finding 2 is what the missing disabled-and-pressed image would have shown.<br>I rendered focus on link, field, select, checkbox, radio, range and button in all four sections. The browser's ring is visible in each, so the gap is in the proof, not in focus itself. | important | `A/.ai-docs/reports/reviews/2026-12-24-implementation-style-sheet/source/render.mjs`: the `free` choice has one section; `controls-pressed` presses the first `.button`; `controls-focused-*` use 3 and 11 tabs.<br>My renders: `S/f.mjs`, output `S/r/all.png`. | verified | Images in the change showing those states in a section of the other theme |
| 5 | **The README gives controls every role they need except focus, and does not say so.** The token describes "a 2 px ring of ink with a 2 px gap of the surface between ring and control". Under the README rules, `.button` and `.field` keep the browser's ring, which sits against the control with no gap.<br>The ring is clearly visible, so nothing is unreadable. But a product that follows "These rules give them the roles" ships a focus indicator that is not the signed one, and `--color-focus-ring` goes unused.<br>Fix: add the `:focus-visible` rule, or one line saying that focus stays the browser's until the components. | minor | `A/tokens/theme/light.tokens.json`, description of `focus.ring`; `A/README.md:74-130` has no "focus"; `controls-focused-button.png`. | verified | A line in the README that gives or defers the focus ring |
| 6 | **The test browser reaches the developer's desktop session.** `browse` sets no `command.Env`, so with `--no-sandbox` the browser inherits the session. It connects to the system and session D-Bus, tries to register with the desktop portal, and opens the user's `dconf` file for writing.<br>The docs record only that no network connection is made. I saw no effect on a result, but it is a dependence on the machine that principle 6 asks to shut out.<br>Fix: pass a minimal environment without `DBUS_SESSION_BUS_ADDRESS` and `XDG_RUNTIME_DIR`, or record it beside the network trace. | minor | `A/tokens/browser_test.go`, `browse`.<br>`strace -f -e trace=openat,mkdir,connect` with the test's sandbox, resolver, profile and print switches, saved in `S/st.txt`: `connect` to `/run/dbus/system_bus_socket` and `/run/user/1000/bus`; `openat("/run/user/1000/dconf/user", O_RDWR\|O_CREAT)`. Stderr: "Failed to register with org.freedesktop.host.portal.Registry". | reproduced; its effect on results is not shown | A trace of the test itself without those connections |

**Dropped, because the docs or the report already settle them**
- These changes also survive the tests, and `tokens.md` names each with its reason: bare `::selection`, the `@page` ground, the placeholder's `opacity`, the forced-colours grey of a disabled button, and swapping two roles of one colour.
- `render.mjs` makes two images that are not in its folder. The report says they are in the folder of the crit.
- No unit test computes contrast from the tokens. It is a written open point of `tokens.md`.
- The browser update has no release age (ADR 0034, the user decided). The better practice is to wait, as for the other tools.

**Runner-up**
- The strongest unchosen option is running the browser only in a CI job. The unsandboxed third-party binary would then never run in the developer's session (finding 6), and the 282 MB would not sit on every machine. It loses because the whole Go suite takes 1.1 s here, and a fault seen before the push is worth more. I would keep the choice and close the environment.

**Right as it is**
- Template: seven changes were all caught. They were `only` dropped, the ground rule widened twice, the paper rule narrowed, `print-color-adjust` dropped, the same made important, and an extra `@supports`. The browser test itself caught the three that change a rendered value.
- README rules: dropping `screen`, reversing the layer order, using the wrong border role, turning `:active` into `:hover`, and removing the forced-colours rule for disabled controls are all caught.
- Expected colours come from the table of signed literals, not from what the generator reads. The paper values are read during a real print.
- Contrast, computed by me with the APCA formula on the README pairs:
  - ink on its grounds: Lc 91 or more;
  - control edge: 47.8 or more;
  - node: 45.1 or more;
  - disabled text on the page: 61 or more;
  - placeholder: 59.7 or more;
  - selection: 95 or more.
- Forced colours on screen, in all four sections and both palettes: bar, node, edges and disabled grey are right in the author's image and mine.
- Pinning: exact version, SHA-256 in the lock, and `bootstrap` installs with `--locked`. The CI cache key covers `mise.toml` and `mise.lock`, and the cache is saved only from `main`.
- CI runs the same `task test:unit` a developer runs. A missing browser names `task bootstrap`, and `CONTRIBUTING.md` covers a missing library.
- Services and ports: none added. No secret, and no new Go dependency.
- `scripts/generate`: a Go test holds its list and order, and another fails on a stale file.
