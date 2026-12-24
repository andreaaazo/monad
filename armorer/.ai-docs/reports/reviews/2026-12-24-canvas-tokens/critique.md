<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of canvas tokens, 2026-12-24: the critics' briefs and replies

A part of `.ai-docs/reports/reviews/2026-12-24-canvas-tokens.md`. It holds, word for word, what each critic was given and what it returned, but for the paths of the machine: `<worktree>` is the worktree of the work, `<scratch>` a scratch folder. The verdicts are in the report.

## Brief A

You are critic A. Number your findings A1, A2, …

Find what is wrong. Each finding with evidence anyone can rerun.

The work: one commit, `fe93b72e`, over `49c40ff4`, in the project Armorer (a design system kept as data, with Go code). It publishes seven measures of a canvas as design tokens on three media, makes `slide` and `cover` choices of the resolver document, and says in the generator what the style sheet leaves out. It is code that will ship.

- The diff, whole but for two reports: <scratch>/work.diff
- The project after it, a copy for you: <scratch>/crit-a (read there, and try your faults there)
- A file before it: `git -C <worktree> show 49c40ff4:armorer/<path>`
- What was agreed: `.ai-docs/reports/designs/2026-12-24-canvas-tokens.md`, and the ADRs 0053, 0054, 0065, 0076 and 0078 of `.ai-docs/decisions/`. The signed drawings and values: `.ai-docs/reports/systems/2026-12-24-composition-of-media-3.md` with its `source/tokens/`, and `.ai-docs/topics/design/composition.md`.
- What was agreed after the design, and joins it: the generator leaves the measures out on the sheet alone, so that a measure in a window stops it; the file of each canvas holds its seven measures itself; a test compares the list of the views with the document; the changelog names each choice; a renamed medium keeps two names over one file for one major version; code that asks for a token by its path is refused from the next increment, the first that asks.
- Not of this change, decided before you: a filter shared with the coming JSON of the views, and `slide` and `cover` in the schema of that JSON. They belong to a later work. No piece is drawn yet.

Two reports on this change, by its author and by an earlier reviewer of the design, were taken out of your copy, since they hold conclusions. Do not open them in the repository. If you meet one, say so.

Read first, in your copy: `CLAUDE.md`; `.ai-docs/principles.md`, whole; of `.claude/skills/revisiona/checklist.md`, "Scale of gravity" and your half: "Reversibility and blast radius", "Configuration and composition", "State and data", "Start and storage", "Deployment and update", "Design system"; `.ai-docs/README.md`, for what may change in an ADR. Then the doc of each path of the diff, before its code: `.ai-docs/code/tokens.md`, `.ai-docs/code/tokens/tests.md`, `.ai-docs/code/cmd.md`, `.ai-docs/code/internal/dtcg.md`, `.ai-docs/code/internal/css.md`. Write what each says the change does, then find where the code or the data does otherwise. The fidelity of `README.md` and `CHANGELOG.md`, which people outside read, counts most.

Rules: no `WebFetch`, no test longer than a minute, nothing written in a working tree of the repository, no git command that changes state, no raised privileges. Never open `../assets/`. The tests and the generator run with the pinned tools through this script, from any folder:
`<scratch>/in-scratch <scratch>/crit-a go test ./cmd/... ./internal/... ./tokens`
(`./fonts` needs the whole repository and fails in a copy.) For Python use `/usr/bin/python3 -I`.

Return your reply in the shape your definition gives, under 900 words, the most serious first.

## Brief B

You are critic B. Number your findings B1, B2, …

Find what is wrong. Each finding with evidence anyone can rerun.

The work: one commit, `fe93b72e`, over `49c40ff4`, in the project Armorer (a design system kept as data, with Go code). It publishes seven measures of a canvas as design tokens on three media, makes `slide` and `cover` choices of the resolver document, and says in the generator what the style sheet leaves out. It is code that will ship.

- The diff, whole but for two reports: <scratch>/work.diff
- The project after it, a copy for you: <scratch>/crit-b (read there, and try your faults there)
- A file before it: `git -C <worktree> show 49c40ff4:armorer/<path>`
- What was agreed: `.ai-docs/reports/designs/2026-12-24-canvas-tokens.md`, and the ADRs 0053, 0054, 0065, 0076 and 0078 of `.ai-docs/decisions/`. The signed values: `.ai-docs/reports/systems/2026-12-24-composition-of-media-3/source/tokens/`.
- What was agreed after the design, and joins it: the generator leaves the measures out on the sheet alone, so that a measure in a window stops it; the file of each canvas holds its seven measures itself; a test compares the list of the views with the document; the changelog names each choice; a renamed medium keeps two names over one file for one major version; code that asks for a token by its path is refused from the next increment, the first that asks.
- Not of this change, decided before you: a filter shared with the coming JSON of the views, and `slide` and `cover` in the schema of that JSON. They belong to a later work. No piece is drawn yet.

Two reports on this change, by its author and by an earlier reviewer of the design, were taken out of your copy, since they hold conclusions. Do not open them in the repository. If you meet one, say so.

Read first, in your copy: `CLAUDE.md`; `.ai-docs/principles.md`, whole; of `.claude/skills/revisiona/checklist.md`, "Scale of gravity" and your half: "Services", "Security", "Dependencies and cost", "Tests", "What is seen". Then the doc of each path of the diff, before its code: `.ai-docs/code/tokens/tests.md`, `.ai-docs/code/tokens.md`, `.ai-docs/code/cmd.md`, `.ai-docs/code/internal/dtcg.md`. Write what each says a test holds, then try to break it: for each new or changed test of the diff, a fault of your own that it should refuse and does not, one that it refuses wrongly, and whether an older check lost something as it was changed. Choose the faults yourself. Compare each sentence and number of the docs that the diff changes with what the code and the data do.

Rules: no `WebFetch`, no test longer than a minute, nothing written in a working tree of the repository, no git command that changes state, no raised privileges. Never open `../assets/`. The tests and the generator run with the pinned tools through this script, from any folder:
`<scratch>/in-scratch <scratch>/crit-b go test ./cmd/... ./internal/... ./tokens`
(`./fonts` needs the whole repository and fails in a copy.) For Python use `/usr/bin/python3 -I`. Restore each file after each fault; `git show fe93b72e:armorer/<path>` in the worktree above gives it.

Return your reply in the shape your definition gives, under 900 words, the most serious first.

## Reply A

- Given: the diff without two reports, a copy of the project, the design, the ADRs, the signed drawings and the agreed points. Not given: the author's report and the earlier review of the design. I opened neither. Their file names appeared in `git show --stat`, and ADR 0078 quotes the review's strongest finding.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback. My trials ran in a second copy under `/tmp`, now deleted.

No blocking finding.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| A1 | **`README.md` gives outsiders a wrong rule for the gutter.** It says "beside the column stand three nodes of **empty space**". In the signed drawings that space holds the node and the vertical line, both centred in it. A reader who follows the README leaves it blank and has no place for the node or the line. The README never says where they go. Fix: "three nodes of space, with the node and the line in its middle". | important | `README.md:43-44`. Against it, in `.ai-docs/reports/systems/2026-12-24-composition-of-media-3/`: `source/system.css:28` (`.node` at thing + gutter/2 − node/2), `source/shape.py:41` (`axis = thing + gutter // 2`), and `slide-water.png`, `cover-result.png`, `sheet-garden.png` | verified | a signed drawing of a result with an empty gutter |
| A2 | **The README does not say that `mark.node` includes its ring.** It lists "the violet node, its ring and the line" as three things. Read that way, a slide's node becomes 24 + 2×3 = 30 px, and "three nodes" of gutter no longer matches what is drawn. The token description has it right: "its ring included". Fix: add those words. | minor | `README.md:42`; `tokens/medium/slide.tokens.json`, `mark.node`; `TestMeasuresOfEachCanvasAddUp` (core = node − 2 × ring) | verified text, inferred misreading | the same statement elsewhere in the README |
| A3 | **The new file test refuses the rename policy the user decided.** ADR 0078 keeps a renamed medium's two names "over the same file". `TestEachMediumIsOneFile` requires every choice to use `medium/<its own name>.tokens.json`. Its message steers the developer to a second file, which is the duplicate the policy avoids. `tokens.md` states the same strict rule with no exception. It fails loudly, and only at the first rename. Fix: allow a declared alias then, and write the exception in "A group or a medium more" now. | minor | `tokens/tokens_test.go:556`; `.ai-docs/code/tokens.md:42`. I added `deck` over `slide.tokens.json` in the resolver. `go test ./tokens` said `deck is in medium/slide.tokens.json, want medium/deck.tokens.json`. The other failures were the expected lists of choices | reproduced | a documented alias path that this test accepts |
| A4 | **`TestChangelogNamesTheChoices` accepts a choice that the changelog says was removed.** It splits the whole file into entries and ignores headings and releases. The test for token names does read "Added" and "Removed". `tokens.md` lists what passes for names, but not this gap for choices. `slide` and `cover` become a one-way door at 1.0.0, so a wrong line would reach readers with CI green. Fix: read the choices by section, or list the gap. | minor | `tokens/tokens_test.go:403`. I deleted the `medium` entry from "Added" and put ``- The choice `medium`: `wide`, `sheet`, `slide` and `cover`.`` under "### Removed". `go test ./tokens` said `ok` | reproduced | a test that fails on that edit |
| A5 | **`cmd.md` claims a refusal that does not always happen.** It says `internal/css` "refuses by name … a new group". A new group of **colours** is written into the style sheet. A new group on a slide or a cover is dropped without a word, since the whole view is left out. The old text, which this commit replaced, said rightly that a new group "leaves by itself, and is seen". Only the closed list in `TestEachFileHoldsItsOwnKind` stops both, and the next author must extend that list. Fix: say "a new group that is no colour, in a window or on a sheet", and name that test. | minor | `.ai-docs/code/cmd.md:25`. A `chart` colour group in both themes gave `--chart-line: light-dark(…)` in the generator's output. A `speed` dimension group in `slide.tokens.json` gave output identical to `generated/armorer.css`, exit 0 | reproduced | the generator refusing either case |
| A6 | **The commit carries facts of another work.** `composition.md` gains the rule that a cover of the disks says "VM", and the open point on "86,776"; `data.md` changes to match. Neither concerns the seven measures, the media or the generator. A revert of the tokens would also remove a recorded decision. Fix: ship them apart. | minor | `.ai-docs/topics/design/composition.md:86-87` and "Open points"; the last hunk of `data.md` in the diff | verified | a link between those lines and this increment |

- Runner-up: let `internal/css` know what a canvas is (Choice 5, fourth option).
  - The refusal would sit in the writer. A colour or a group found only on a slide or a cover would stop the generator itself.
  - Today that safety depends on tests in another package, as A5 shows.
  - It loses for now on "least to build", since no canvas has a style sheet. The increment that draws the pieces should take it up.

Right as it is:

- All 21 values and all descriptions equal the signed files: a structural comparison of slide, cover and sheet found no difference.
- `go test ./cmd/... ./internal/... ./tokens` passes. The generator's output is byte-identical to the committed `armorer.css`.
- The measures are left out on the sheet alone. A measure in a window stops the generator, also when the default medium has another name, and tests hold both cases.
- Each canvas file holds its own seven measures, and a test reads the file itself.
- The hand-written list of 24 views is compared with the document: my extra medium was reported in all six of its views.
- A refusal names the view in a stable order, and keeps the `*Error` inside.
- The changelog names all seven measures and each choice. It says that windows have none, that the style sheet lacks them, and that the PDF of a slide still takes the sheet.
- The README warns that a flowing page must not take `layout.margin` in print.
- A box of 794 × 1123 px does not spill onto a second A4 page: the pinned browser printed one page for one box, and two for two.
- The edits to ADRs 0054, 0065 and 0078 touch only their `Details:` lines, as the rules allow. The outdated "Confirmation" of 0078 is therefore not a fault of this change.
- No migration is missing: no version is released, and the user accepted the names and the choices.

Not checked: `./fonts`, the linters, and the full CI verify.

## Reply B

- Given: the diff of `fe93b72e`, a copy of the project after it, the design, ADRs 0053, 0054, 0065, 0076 and 0078, and the signed values. Not given: the author's report on the change and the earlier review of the design. I met neither. The brief stated no verdict.
- Tools: Read, Bash, WebSearch, SubagentHandback. I used only Bash.

Nothing blocking. Unmodified copy: `go test ./cmd/... ./internal/... ./tokens` passes, and `generated/armorer.css` comes out byte-identical. Each fault below was made alone in `<scratch>/crit-b`, run with that same command, then restored.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| B1 | **`TestChangelogNamesTheChoices` checks one way only, and accepts an entry under "Removed".** The changelog can offer a choice that does not exist, put a value under the wrong choice, or announce `medium` as removed. The test for role names works both ways and reads the headings; this one does neither. `.ai-docs/code/tokens.md` ("The changelog") says the test reads each entry "since a value under the wrong choice selects nothing", but that fault passes. `slide` and `cover` become one-way names at 1.0.0, and a later rename could leave the old name standing here. | important | `tokens/tokens_test.go`, `TestChangelogNamesTheChoices`: it loops over the document's contexts, never over the entry's names. All green: (a) add `` `narrow`, a phone `` to the `medium` entry; (b) write "The choice `theme`: `light`, `dark` or `slide`"; (c) move the whole `medium` entry under a new `### Removed`, with `color.text.primary` replaced by plain words, since that name alone trips another test. | reproduced | A test that fails on (a), (b) or (c) |
| B2 | **`TestEachMediumIsOneFile` refuses the rename the user decided.** ADR 0078, "Consequences": from 1.0.0 a renamed medium keeps both names for one major version, over the same file. The test wants every medium in `medium/<its own name>.tokens.json`, so the second name must fail. `tokens.md` ("A medium is one file at most, `medium/<medium>.tokens.json`") and `tests.md` ("by its own name") state the stricter rule without the exception. Whoever renames is pushed to copy the file, which gives two sources. It fails loudly, and only after 1.0.0. | minor | I added a context `page` over `medium/sheet.tokens.json`, and taught it to the schema, the changelog, the literal of the choices and the generator's list. Output: `page is in medium/sheet.tokens.json, want medium/page.tokens.json`. `TestEveryViewOfTheDocumentIsRead` failed too, rightly, as I had not added `page` to the views. | reproduced | A line in those docs that names the exception, or a test that takes two names over one file |
| B3 | **The generator drops a new group in silence when only a slide or a cover has it.** `.ai-docs/code/cmd.md` says the rest goes to `internal/css`, "which refuses by name what has no form: a new medium, a new group". It names only a colour as able to go unseen. `isUndrawn` removes those views whole, before any group is looked at. `tokens.md`, "A group or a medium more", says a test or the generator asks for each step, its place in `cmd/generate` included; here nothing asks for that one. The next such token is already signed: `type.claim.unclear`, on the cover alone. Tests in `tokens/` do refuse an unlisted group, so nothing is lost today. The sentence is false, and the new cases of `main_test.go` try a new group only on paper. | minor | `cmd/generate/main.go`, `isUndrawn`. I added a `type` group of one dimension to `cover.tokens.json`: `cmd/generate` stayed green, with the sheet unchanged. The same with `size` on the slide. | reproduced | A run where the generator names the group |
| B4 | **No test holds the new README paragraph, and the list of what a review must read omits it.** The paragraph tells a product to compute the gutter and the thick line itself, so a wrong number there becomes a wrong layout. | minor | `README.md`, "Foundations". All green: "three nodes" to "five nodes"; "four times as wide" to "nine times"; `layout.margin` to `layout.edge`; 1920 × 1080 to 1280 × 720. "What no test holds" in `tests.md` lists only the README's paper rules and CSS. In the changelog, the default "wide" changed to "sheet" and 1920 by 1080 to 1280 by 720 pass too; the list covers those only in general terms. | reproduced | A test that reads those words, or a line in that list |
| B5 | **The README does not say that `mark.node` includes its ring.** It lists "the violet node, its ring and the line", which reads as two sizes to add. On a slide that gives 30 px instead of 24. Only the token's description says "its ring included". | minor | `README.md`, "Foundations", against `mark.node` in `tokens/medium/slide.tokens.json`: node 24, ring 3; the test's core is 18. | inferred; a reader's trial would settle it | The README saying it elsewhere |
| B6 | **The grammar of the measures is open where the docs call it closed.** `tests.md` says names follow "closed lists"; `.ai-docs/topics/design.md` allows `mark.<part>` with no side. `isRoleName` takes any one or two words after `layout.` or `mark.`. The signed table still stops an unsigned token, so only a name signed by mistake gets through. | minor | Added to the refused names of `TestRoleNamesFollowTheGrammar`: `mark.node.width`, `mark.node.hover`, `layout.brand`, `layout.dark` and `layout.anything.goes` are all "taken". | reproduced | A closed list of the parts, or docs that say the parts are open |

- **Runner-up:** `internal/css` learns what a canvas is. The generator would hand over every view, and `internal/css` would refuse by name any group or colour it cannot draw. B3 could not exist, and `TestCanvasesKeepTheColorsOfTheScreen` would not have to stand in for a check the generator gave up. It costs one field and three checks now, for something the next increment builds anyway. The chosen way is still defensible: the product gets the same bytes, and the exclusion is two words to cross out.

- **Right as it is:**
  - The 21 values and their descriptions equal the signed files, group by group.
  - The literals of axis, label, core and step are right; the sums, the 16 by 9 and the A4 shape cover each measure but the height of a cover, as `tests.md` admits.
  - 24 views and 2184 measures (91 × 24) are right.
  - Leaving the slide out of the generator's list fails `TestGeneratedFilesAreInLine`, with the medium named.
  - The measures are left out on paper alone; the new cases refuse `layout` and `mark` in a window, near-names, and an unknown medium.
  - A new group in a slide file fails three tests of `tokens/`.
  - A medium in the document but not in the list of views is refused.
  - `TestEveryRoleHasPair` lost nothing for colours, and now reads every view instead of the default one.
  - The refusal of `Permutations` names the whole choice in a stable order, and `errors.AsType` still finds the `*Error`.
  - ADRs 0053, 0054 and 0078 keep lines written before this change; the rule in `.ai-docs/README.md` lets only the status and the `Details:` line change, so this is no finding.
  - Services, security, dependencies: no new process, port, secret or module. Nothing seen changes, so no render is owed.
