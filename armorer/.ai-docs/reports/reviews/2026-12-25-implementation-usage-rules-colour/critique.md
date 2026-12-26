<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The critique of the implementation of the rules of colour, word for word

The brief and the reply of the critic, whole. Three local paths are written `<worktree>`, `<scratch>` and `<tools>`, and the headings of the reply are one level lower. The verdicts are in the report beside this folder. The critic read the change as it was before its findings.

## Brief

Find what is wrong. Each finding with evidence anyone can rerun.

The work: increments 0 and 1a, together, of the design `.ai-docs/reports/designs/2026-12-25-usage-rules-structure.md`, in the worktree `<worktree>`, folder `armorer/`. It is not committed: read it with `git diff HEAD` there (the new files are in it, as intent to add), and each new file whole: `docs/colour.md`, `docs/program.md`, `docs/docs_test.go`, `internal/roles/`, `tokens/generated/roles.md`, `.ai-docs/go.mod`, `.ai-docs/code/docs.md`, `.ai-docs/code/internal/roles.md`, and the new decision 0141 in `.ai-docs/decisions/`.

Read first, in this order: `CLAUDE.md`; `.ai-docs/principles.md`; `.claude/skills/revisiona/checklist.md`; the design, above all "Choices", "Tests" and "Plan"; its `source/homes.psv`, beside `.ai-docs/reports/plans/2026-12-25-usage-rules/source/rules.psv`, which gives the words, the decisions and the state of each rule (F final, R in revision, P provisional); then the doc of each path the change touches, in `.ai-docs/code/`. For each path write first what its doc says the change does, then find where the code or the text does otherwise.

The bar: `.ai-docs/principles.md`, the checklist with its "Scale of gravity", the decisions in force of `.ai-docs/decisions/` for the paths touched, "Design characteristics" of `README.md`, and what was asked, which follows.

What was asked, beside the two rows of the design's plan:

- Increment 0 is tried as a consumer lives it: a Go module that imports Armorer from a copy, with the zip before and after and the tests passing.
- A rule on how to use Armorer has one home, outside: the description of the one thing it is about, or the page of `docs/` that joins several. The increment that ships it writes it there, and leaves in `.ai-docs/` its reason, the rejected options and a pointer.
- The rules are read one by one against `homes.psv`: a rule repeated in other words, no test sees it.
- The user is revising space and shape. The rules of colour that touch hover, quiet buttons and the ground of a menu, a popover or a dialog may still change: they are written only if they are public already today, and none is added. C14 and C38 stay out, by a decision of the session that coordinates the work; the provisional X11 and X12 move as they are.
- `docs/` is the public part: its reader is a person or an agent who has only the package. No word on `.ai-docs`, decisions, sessions or reports. Short sentences, the fact first.
- The code and the pages stay small. `CLAUDE.md` and the skills do not change, but for the Map. Until increment 1b the links go to `README.md`; no page names a page that does not exist yet.
- Tests that read the text that moved are pointed at the page that now holds it, and none is dropped.

Look at least at these, and at what you find beside them: whether each sentence of the two pages, of "Use it" in `README.md` and of the opening of the list is true, checked against the tokens, `tokens/contrast.json`, the style sheet and the decisions; whether a rule of increment 1 is lost, changed in meaning, or said twice; what faults the new tests let through that their docs say they catch; what the writer of the list does on input that the resolver can really give; what the second module file changes for the checks, for Renovate and for who runs a program kept in a report.

Rules of the trial. Change nothing in the working tree, and no git command that writes. Work in a copy in a new folder under `<scratch>/critic/`: `tar` the folder `armorer/` there without `.ai-docs` and `.claude`. No `WebFetch`, no network, no long test. Never read `assets/` at the root of the repository, nor open anything under `.ai-docs/reports/systems/2026-12-25-space-and-shape-alternatives`. Go is at `<tools>/go/1.27.5/bin` and the browser at `<tools>/http-chrome-headless-shell/159.0.8154.112`: put both first in `PATH`, with `GOPROXY=off` and `GOTOOLCHAIN=local`. Every run of Go has a cap: `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 nice go test -timeout 60s ./docs ./internal/roles ./cmd/generate`, one at a time; of `./tokens` run only what you need, with `-run`. In the copy `TestReadmeLinksToWhatIsThere` and two tests of `fonts/` always fail, since they read the rest of the repository. Never run `task check`, `task verify` or `task test:unit`.

Reply with a numbered list. Each finding: its gravity (blocking, important or minor, by the scale), how sure it is (verified, reproduced or inferred), the file and line, what is wrong, the evidence with the command and its output, and the fix you would make. Then what you checked and found right, in a few lines, and what you did not check.

## Reply

- Given: the uncommitted diff of increments 0 and 1a, the design, `homes.psv`, `rules.psv`, the principles, the checklist and the docs of the paths. Not given: the report of the implementation, or its trial as a consumer.
- Tools: Read, Bash, WebSearch, SubagentHandback. I used Bash only.
- No blocking finding. By the scale: **ready with fixes** (4 important, 7 minor).

Paths are relative to `<worktree>/armorer/`. My copy is `<scratch>/critic/g7Ut`. The seeded faults are in `critic/seed.py`, those of the writer in `critic/w.py`. Run both with `/usr/bin/python3` and `GOFLAGS=-buildvcs=false`.

### Findings

**1. Important, reproduced. "Choose the view" lost the test that held it whole, and no doc says so.**
- Where: `tokens/views_test.go:356-397` and `README.md:39-53`.
- What is wrong: the table of choices was inside a section read sentence by sentence. It is now held by `strings.Contains` on three rows and one sentence, so anything added to it passes.
- Evidence, the same fault before and after:

| Fault | On `HEAD` | On the change |
| --- | --- | --- |
| A row ``\| `density` \| Take compact on a slide. \|`` after `medium` | fails, `views_test.go:463: README.md says ...` | every test run passes |
| The sentence "A program finds a view by its place in the list." beside "Brand is dark in both themes" | fails, `views_test.go:463` | every test run passes |
| "The style sheet knows it" for "cannot know it" | new text, not there | every test run passes |

- What I ran: `./docs`, and `./tokens -run 'Readme|Page|Readers|Words|Views' -skip TestReadmeLinksToWhatIsThere`. The baseline passes on both sides.
- The checklist says a check that is moved "keeps what it proved before, or the change says what it gives up". `.ai-docs/code/internal/views.md` says only that `docs/program.md` is held whole. `unheld.md` names only the sentence on a slide in a web page.
- Fix: compare the rows of the table with the modifiers both ways, so that a row with no modifier fails. For the free sentences, write in `unheld.md` that they are given up, since the project wants no new copies of sentences.
- Refuted by: a test of the full suite that fails on the extra row.

**2. Important, verified. The last sentence of `docs/colour.md` is false.**
- Where: `docs/colour.md:45-48`: "Each pair in `tokens/contrast.json` does, but for the texts that On paper names."
- What is wrong: every pair of that file holds in all 60 views, paper included. `go test ./tokens -run TestPairsHold` passes, and `refusedPairs` has no exception. The pairs are measured at 18 px, or 40 px for the display ink.
- The three texts of "On paper" are not failing pairs. Two miss at 16 px. The third, 93.4 on the white of a sheet, is on a ground that the file does not hold.
- The sentence also leaves out a real exception: selected text over 36 px has Lc 104.7 where 90 is the most. `README.md` names it under "Links and native controls", not under "On paper".
- In practice, a reader looks for failing pairs in the file, finds none, and takes the pairs as proof at 16 px too.
- Fix: "Each pair in `tokens/contrast.json` holds, at the size and the weight it names. What misses at another size or on white paper is in On paper, and a large text while it is selected in Links and native controls."
- Refuted by: a pair of `contrast.json` that does not hold in some view.

**3. Important, verified. Rule X16 was narrowed.**
- Where: `docs/colour.md:39-40`.
- What is wrong: `rules.psv` says "Colour, motion and sound never carry a **meaning** alone", which is also the last line of principle 21. `homes.psv` gives it to this page. The page says it of a **state** alone: "A state is told by its icon and its word, never by its colour alone. A motion or a sound never tells it alone either."
- The general rule, for a series, a change or a selection, is now on neither page. `README.md:32` comes near it for Evidence only.
- Fix: "**Colour, motion and sound never carry a meaning alone.** A state is told by its icon and its word."
- Refuted by: a sentence outside `.ai-docs/` that says it of any meaning.

**4. Important, reproduced. The tests of the pages let through faults that `.ai-docs/code/docs.md` says they catch.** Each of these passes:

| Seeded in `docs/colour.md` | What `docs.md` says |
| --- | --- |
| `` `tokens/missing.json` `` between backticks | "a file is named in a link, never between backticks alone" |
| `` `color.text.primary, color.text.nope` `` in one span | "Each name with a dot between backticks, outside a link, is a token" |
| `See [the web][web].` with `[web]: web.md`, a page that does not exist | "each link is there" |
| Violet: "the node alone, `color.mark.node`, and `color.action.primary`" | the table is held to "every role that takes it" |

- Cause, in `docs/docs_test.go`: the pattern at line 65 leaves out any span with a space or a `/`. The one at line 47 sees only inline links. The one at line 91 reads only the first name after "alone".
- The fourth matters most: the page may tell a reader to fill a button with violet.
- Fix: read every code span, and split or refuse those with a space or a `/`. Refuse `][` and `]: `. Compare every role in the second cell with the roles that take the colour, with `color.mark.ring` as the one named exception. Otherwise, correct `docs.md`.
- Refuted by: any of the four failing.

**5. Minor, reproduced. The writer of the list breaks its table on input the resolver accepts.**
- Where: `internal/roles/roles.go`, `rowOf`.
- What is wrong: it checks the description for `|` and `\n`, and never the name. `validName` in `internal/dtcg/tokens.go` refuses only an empty name and `{`, `}`, `.`.
- Evidence: these went through `dtcg.Load` and the generator, each with exit 0:
  - name `a|b` gives ``| `color.mark.a|b` | X pipe in name | ...``, one cell too many;
  - name ``a`b`` breaks the code span;
  - a name with a new line splits the row in two;
  - a description `one\rtwo` passes, and a carriage return ends a line in Markdown;
  - a description `" "` passes as words;
  - `<dialog>, <!-- hidden` passes, and is read as HTML.
- No token of today does this, so it is minor. `internal/roles.md` claims only `|` and a new line in a description.
- Fix: refuse ``|``, a backtick and control characters in a name. In a description, refuse `\r`, `<` and text that is blank once trimmed. Add a case for each.

**6. Minor, verified. The context of ADR 0141 has two wrong facts.**
- "Most stood in `.ai-docs/` alone": the column `out` of `rules.psv` counts 122 `whole`, 45 `part` and 104 `no`. So 104 of 271 stood inside alone, which is not most.
- "`README.md` repeated 25 descriptions in other words": the design says the test of seven equal words found them ("24 word for word, which the test counts"). They were repeats in the same words.
- "the question above tells them apart": the ADR holds no question. It is in choice 2 of the design.
- "Critique" is still `PENDING`.
- Fix: "104 of 271 stood in `.ai-docs/` alone, and 45 in part outside"; "word for word"; write the question out; fill in the critique before delivery.

**7. Minor, verified. "Never … a state" is wider than C3, and meets the description of the node.**
- Where: `docs/colour.md:29`.
- C3 is "error, warning, success or information". But `color.mark.node` is "the result, the **selection** or the origin", and `color.surface.raised` marks a selected row with the node. A reader may take "selected" for a state and drop the node.
- Fix: "the colour of an error, a warning, a success or an information".

**8. Minor, inferred. "No product has a colour of its own" meets sentences of `README.md` that say how to set one.**
- Where: `docs/colour.md:23`, against "On paper" ("a state colour that you set yourself", "Give a role of yours that changes with the theme its two values") and "Colours in a web page" ("A role that you set on `:root`").
- C9 is final, so the rule stands. The reader has both texts and no word on which wins.
- Fix: in 1b, say that those lines are how the sheet behaves, and link to the rule.

**9. Minor, verified. C11 is still said twice.**
- Where: `docs/colour.md:39` and "On paper" of `README.md` ("Their sign and their words say which state it is. A colour alone … no longer says it: put the sign and the words beside it").
- C20 was taken out of `README.md` in this change, and C11 was not. "On paper" moves in 1b, so this can wait, but nothing lists it as open.
- Fix: a line in "Open points" of `docs.md`.

**10. Minor, inferred. The package still ships instructions that point to the folder just left out.**
- `AGENTS.md` and `CLAUDE.md` are at the root of the module, and tell an agent to read `.ai-docs/overview.md` and `.ai-docs/principles.md` first. With increment 0 a consumer gets them, and the regular files of `.claude/`, without `.ai-docs/`.
- An agent that has only the package, the reader of `docs/`, may read `AGENTS.md` first and find nothing there.
- `CLAUDE.md` may not change here. Fix: write the limit in "The module file" of `.ai-docs/README.md`, and ask the user whether `.claude/` should stay out too.
- Refuted by: a zip that does not hold `AGENTS.md`.

**11. Minor, verified. Small things.**
- `.ai-docs/code/tokens/unheld.md:18` is 136 characters long after the edit: wrap it.
- The design says of increments 0 and 1a that "Each ships alone and is reverted alone", and the checklist asks for one pull request each. Together, a revert of the pages brings back the 174 MB zip. If the coordinator wants them together, write it down.

### Runner-up
- The strongest case is for B, one text. This change shows its point: until 1c, who makes a slide goes through `README.md`, `colour.md`, `roles.md` and back to "On paper". Findings 2, 8 and 9 are all two texts that do not agree, which one page would show side by side.
- C still wins for an agent that reads files whole, and B is these pages joined. I would not reopen it.

### Right as it is
- **Tests:** `./docs`, `./internal/roles` and `./cmd/generate` pass in the copy.
- **Rules of colour:** C2, C4, C5, C7, C8, C9, C11, C20, C29, C30, C31, C39 and C40 are all on the page. C14 and C38 are out, as decided. I found no new rule on hover, quiet buttons or the ground of a menu, a popover or a dialog.
- **Rules of a program and of the view:** X11 and X13 are in `program.md`. X1, X2, X4, X10 and X12 are in "Choose the view". X11 and X12 moved with their words unchanged.
- **Public pages:** no word on `.ai-docs`, decisions, sessions or reports, and no page that does not exist is named.
- **"What one distance, style or measure is for is in its `$description`":** true. I walked the token files at the root of `tokens/` and in `medium/`, `context/` and `motion/`, and every token has its own.
- **The list of the roles:** Product, a slide and a cover are each held to a column by the test. The words Brand has of its own are kept.
- **Moved tests:** each one renamed or pointed elsewhere still exists. No old name or heading remains outside the reports. Only the strength described in finding 1 was lost.
- **The second module file:**
  - Go accepts it (`go list -m`, `go vet ./...`), and the package no longer sees the folder.
  - Renovate has `gomod` on, and the file gives it no dependency and no `go` line (inferred from the file).
  - The shared Go checks take one module folder as an argument, so they do not pick it up by themselves.
  - Of the 13 folders of reports that hold Go, three pass `go vet` with the file removed, as `.ai-docs/README.md` says. With the file there, Go answers "main module … does not contain package", which that section explains.
- **`REUSE.toml`** covers `tokens/generated/**`, so `roles.md` needs no licence file.

### Not checked
- The sizes of the zip and the trial as a consumer. I only counted the tracked files: 5,765 in `armorer/`, 5,215 of them in `.ai-docs/`, in line with the counts given.
- The lint, the formats, the spelling check, the whole suite of `./tokens`, and CI.
- The Figma file, how GitHub shows the pages, and Renovate itself.
- `git status` shows the same files as at the start, and I wrote nothing in the working tree.
