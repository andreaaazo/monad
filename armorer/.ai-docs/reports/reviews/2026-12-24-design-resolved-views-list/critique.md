<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of the design of the resolved views as a list, 2026-12-24: the critics' briefs and replies

A part of `.ai-docs/reports/reviews/2026-12-24-design-resolved-views-list.md`. It holds, word for word, what each critic was given and what it returned; only the home folder is written `~`. The verdicts are in the report.

## Brief A

You review a design before any code exists. Find what is wrong. Each finding with evidence anyone can rerun. Does the design do what was asked, no less and no more?

Work in `~/Dev/monad/.claude/worktrees/token-views/armorer`, commit `f28e8b47`. All paths below are relative to it.

**The work**
- The design: `.ai-docs/reports/designs/2026-12-24-resolved-views-list.md`, with its draft `source/views.diff` and its list of seeded faults `source/faults.txt`, in the folder of the same name.
- Its new decision: `.ai-docs/decisions/0117-the-resolved-views-are-a-list-one-for-each-choice-with-its-input-and-tokens.md`, and its edits: `git diff 72e09c73 f28e8b47 -- .ai-docs/topics/design.md .ai-docs/decisions/README.md`.
- What it answers: `.ai-docs/reports/designs/2026-12-23-css-and-json-outputs.md` (increment 2) and `.ai-docs/reports/reviews/2026-12-24-resolved-views.md` (seven findings on the six views).

**The request**, as given:
- "il JSON delle viste risolte come lista di dodici viste, ciascuna con il suo input (ADR 0053), a partire da [the two reports above]"
- "Tieni conto anche di type-token-reader, che entra a breve e cambia Token.Color in Token.Value, letto da internal/views/views.go. I rilievi 1-7 della revisione non sono ancora corretti: decidi nel progetto quali valgono ancora."
- Later, from the session that answers for the user: "se [canvas-tokens] aggiunge mezzi oltre a wide e sheet, le viste potrebbero non essere più dodici. Fai derivare il numero dal resolver, senza scriverlo fisso, e dillo nel progetto."
- Its three answers: the member is named `tokens`; on a sheet a program always takes light; it ships after the reader of the type, which is now in `main`.

**The bar**, each read whole: `CLAUDE.md`, `.ai-docs/principles.md`, `.claude/skills/revisiona/checklist.md` ("Scale of gravity", and your sections below), the ADRs in force of the area: 0011, 0012, 0038, 0040, 0048, 0053, 0054, 0060.

**Your sections of the checklist**: Reversibility and blast radius; Configuration and composition; State and data; Start and storage; Deployment and update; Design system. Another critic reads the others.

**Read also** the code and the docs of each path that the plan touches: `cmd/generate/`, `internal/views/`, `internal/dtcg/permutations.go`, `tokens/armorer.views.schema.json`, `tokens/views_test.go`, `README.md`, `CHANGELOG.md`, `.ai-docs/code/`, `.ai-docs/overview.md`; and the design it says it meets, `.ai-docs/reports/designs/2026-12-24-canvas-tokens.md`.

**Rules**
- Read only. Write nothing in the working tree. No `WebFetch`, no long test, nothing over two minutes. Never open anything of `Myndex/SAPC-APCA` or `apca-w3`.
- A scratch copy with the draft already applied and the file generated is yours alone: `~/.claude/jobs/3c1752ee/tmp/rev/a/repo/armorer`. Change it as you like. Run Go there only so: `~/.claude/jobs/3c1752ee/tmp/rev/go.sh a test -buildvcs=false ./cmd/... ./internal/views ./tokens </dev/null`, or `~/.claude/jobs/3c1752ee/tmp/rev/go.sh a run -buildvcs=false ./cmd/generate tokens generated/armorer.views.json </dev/null`. It has no git, so the test of `fonts/` cannot pass there.
- Sources as `.ai-docs/sources.md` says, at the pinned version, only the lines you need.

Return the shape that your own instructions give, in English.

## Reply A

- Given: the design, its draft and seeded faults, ADR 0117 and its doc edits at `f28e8b47`, the two reports it answers, the bar, and a scratch copy. Not given: the other half of the checklist, and the author's exchange with the manager session, which I know only from the brief and the report. The brief stated no verdict of the author.
- Tools: Read, Bash, WebSearch, SubagentHandback. WebSearch was not used.

Paths are relative to `~/Dev/monad/.claude/worktrees/token-views/armorer`. No finding is blocking: four are important, one is minor.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The recipe for merging with the canvases fails on the canvases' reviewed form.** Choice 5 says "`isCanvas` moves into `deriveSheet`: then 24 views … then all is green". It was tried on the canvases' first draft, which drops `layout.` and `mark.` on every medium. The review of that design is already in this base. Its finding 1 (important) limits that filter to the sheet, because slides and covers were dropped whole. If `isCanvas` then moves as this design says, the slide views keep `layout.*` and `mark.*`, and this writer refuses them, so `task generate` stops. The report never names that review, although its finding 12 leaves this very decision to "whichever ships second". Fix: read the review, then state the filter each output needs. The views leave out the measures on slide, cover and sheet, but a measure in a window still stops the command. Try it with `fixes.diff` applied. | important | `.ai-docs/reports/reviews/2026-12-24-design-canvas-tokens.md`, findings 1 and 12, and `isLeftOut(path, medium)` in its `source/fixes.diff`. It entered with `1dd57ee5`, an ancestor of `72e09c73`. `grep -c design-canvas-tokens` on the report gives 0. In the scratch copy I used that `isLeftOut`, put `isCanvas` in `deriveSheet`, and added a `slide` file with one `layout.margin`. Result: `write the views: layout.margin in map[context:brand medium:slide theme:dark] holds a value that is no color`, exit 1. The CSS kept its bytes. With the first draft's filter the same data gives 18 views. | reproduced, with one hand-made measure and only `slide` added, not the whole canvases patch | the canvases shipping with the measures filtered on every medium, or `fixes.diff` passing with only the move described |
| 2 | **The list of one-way doors leaves out the two largest known changes: the first token that is no colour, and `motion`.** ADR 0117 says a new value of `medium` is a major version from 1.0.0 because the schema is closed, so `slide`, `cover` and `narrow` "come before". The same reasoning covers a type or a measure inside `tokens`: the schema takes only names that start with `color.` and only the shape of a colour. It also covers `motion` inside `input`. That one is worse: a reader that follows the rule "by its whole `input`" finds no view at all. Neither is in "Doors" or in "Consequences". The ADR only says to "revisit" when they arrive, which may be after 1.0.0. The case for `tokens`, "one map for every type to come", is therefore true of the name and not of the contract. ADR 0011 also calls a new token a minor version, which this file contradicts without saying so. Fix: name both in the door table and in "Consequences", say whether they must come before 1.0.0, and state how a new token is versioned for this file. | important | ADR 0117, "Consequences" and "Revisit when". Report, "Doors and blast radius", whose rows name only `medium`. ADR 0011, "a new token is a minor version". On the generated file with Python `jsonschema`: a `type.body` in `tokens` is refused (`'colorSpace' is a required property`); `motion` in `input` is refused (`'motion' was unexpected`); the README's three-member lookup then matches 0 views. | reproduced | a line in the design or the ADR that names both as major changes, or a schema and reader rule that accept them |
| 3 | **"On a sheet, always light" is stated in a third place, in different words, and the plan does not touch it.** Choice 4 claims "two places that cannot differ". The resolver document, the source of the modifiers, says: "Outside Brand, a sheet **for paper** takes the light theme." That is the option this design rejected, light only when it is printed. `.ai-docs/code/tokens.md` also says the dark sheets are kept "for whoever reads the tokens without the style sheet". That is the program which is now told never to take them. A person who starts from the tokens still makes a dark A4 PDF. This is finding 1 of the review again, in another file. Fix: add `tokens/armorer.resolver.json` and that paragraph of `tokens.md` to the plan, and hold the sentence of the document in `TestReadersOfTheViewsAreToldEachChoice`. | important (a doc outside `.ai-docs/` out of line) | `tokens/armorer.resolver.json`, description of `medium`. `.ai-docs/code/tokens.md`, "Two of the twelve views…"; its "What no test holds" says no test reads the words of `medium`. Plan steps 1 to 7 name neither: for `tokens.md` step 7 lists only "six views" and the three missed sentences. `views.diff` does not change the resolver document. | verified | a plan step that changes both, or a decision that keeps "for paper" on purpose |
| 4 | **The new line on forced colours is wrong for a sheet, and a test locks it.** `README.md` will tell a program: "Where the reader forces the colours of the system, take those, and none of the file." It has no exception for paper. Taken literally, a program with a dark forced palette makes its A4 PDF or its print from that palette, against "On a sheet, always light". The web rules in the same `README.md` say the opposite for print: "Keep `screen`. A browser gives your colours back as it prints". The design says the rule is "one for pages and programs". Fix: "On a screen, where the reader forces…", and the same words in the test. | important (a rule given to copy that fails silently on one medium) | `views.diff`, the README bullet, and `TestReadmeTellsAProgramWhatTheFileCannot`, which requires "of the system, take those, and none of the file." `README.md`, "In forced colours", the paragraph after the first CSS block. | verified on the text; the dark PDF is inferred, as no such program exists | a decision that a program prints in the forced palette |
| 5 | **ADR 0117 does not say that the user's own yes is still owed before 1.0.0.** Its "Decided by" is a form the template does not have: "Claude, approved by the manager session on the user's delegation". It wins on the number in ADR 0053, which the user decided, and it fixes names that become one-way. Principle 17 asks for "the explicit approval of the user on that point" for a one-way change. Today the door is two-way, so nothing is broken. Fix: one line in "Consequences" that the user confirms `input`, `tokens` and the rule of the sheet before 1.0.0. | minor | `.ai-docs/templates/adr.md:13`. `grep -rh "Decided by:" .ai-docs/decisions/*.md`: this wording appears once, and 0117 is the only ADR that has it. Principle 17. | verified | the user's direct confirmation, or a rule in `.ai-docs/` that lets a delegated session approve a one-way door |

- Runner-up: `input` and `colors`, with a sibling member for each later type. Its strongest case is finding 2. A typed reader of `colors` keeps working when `type` arrives beside it, while a reader that maps all of `tokens` to a colour breaks on the first text style. The published schema is closed either way, so a strict validator breaks in both. The design rejects it for one more public name per type and for the order of members under RFC 8785. The second reason is about a person reading the file, not a program. `tokens` can still win, because it follows the names of the format and the manager session chose it, but the ADR should state this cost.
- Right as it is:
  - What was asked is done: a list, each view with its `input`, all 12 choices present. Nothing speculative is added.
  - The number comes from the resolver document. I found no count of the views in the draft's schema, `README.md`, writer or `tokens/views_test.go`. A new medium still needs hand edits to the schema's closed values and to the test's list of views, and tests say so.
  - The draft applies cleanly on the commit, and the tests of `cmd/generate`, `internal/views` and `tokens` pass in the scratch copy.
  - The file has 3,462 lines, 12 views and 6 different sets of colours, as claimed. The draft edits 655 lines, as claimed.
  - The limits the design admits for its schema are real and stated honestly: it accepts a file cut to one view, and one `input` on two sets of colours. The writer refuses the second, and the tests of the data catch the first.
  - `Token.Value` is read correctly. A token that is no colour stops the file by name and is never skipped.
  - The seven findings are each judged with a reason. Dropping `Levels` and `ErrInput` is sound, since a list cannot overwrite a view in silence.
  - State, start and storage: nothing is kept, and nothing runs or deploys. A revert takes the increment back while no product reads the file.
  - One increment is right: the writer, the schema, the tests and the README section fail without each other.
  - The changelog line is in the draft, and "Added" alone is correct, because `origin/main` has no views file.

I restored the scratch copy after the trial of finding 1, and its tests pass again. Nothing was written in the working tree.

## Brief B

You review a design before any code exists. Find what is wrong. Each finding with evidence anyone can rerun. Does the design do what was asked, no less and no more?

Work in `~/Dev/monad/.claude/worktrees/token-views/armorer`, commit `f28e8b47`. All paths below are relative to it.

**The work**
- The design: `.ai-docs/reports/designs/2026-12-24-resolved-views-list.md`, with its draft `source/views.diff` and its list of seeded faults `source/faults.txt`, in the folder of the same name.
- Its new decision: `.ai-docs/decisions/0117-the-resolved-views-are-a-list-one-for-each-choice-with-its-input-and-tokens.md`, and its edits: `git diff 72e09c73 f28e8b47 -- .ai-docs/topics/design.md .ai-docs/decisions/README.md`.
- What it answers: `.ai-docs/reports/designs/2026-12-23-css-and-json-outputs.md` (increment 2) and `.ai-docs/reports/reviews/2026-12-24-resolved-views.md` (seven findings on the six views).

**The request**, as given:
- "il JSON delle viste risolte come lista di dodici viste, ciascuna con il suo input (ADR 0053), a partire da [the two reports above]"
- "Tieni conto anche di type-token-reader, che entra a breve e cambia Token.Color in Token.Value, letto da internal/views/views.go. I rilievi 1-7 della revisione non sono ancora corretti: decidi nel progetto quali valgono ancora."
- Later, from the session that answers for the user: "se [canvas-tokens] aggiunge mezzi oltre a wide e sheet, le viste potrebbero non essere più dodici. Fai derivare il numero dal resolver, senza scriverlo fisso, e dillo nel progetto."
- Its three answers: the member is named `tokens`; on a sheet a program always takes light; it ships after the reader of the type, which is now in `main`.

**The bar**, each read whole: `CLAUDE.md`, `.ai-docs/principles.md`, `.claude/skills/revisiona/checklist.md` ("Scale of gravity", and your sections below), the ADRs in force of the area: 0011, 0012, 0038, 0040, 0048, 0053, 0054, 0060.

**Your sections of the checklist**: Services; Security; Dependencies and cost; Tests; What is seen. Another critic reads the others.

**Read also** the code and the docs of each path that the plan touches: `cmd/generate/`, `internal/views/`, `internal/dtcg/permutations.go`, `tokens/armorer.views.schema.json`, `tokens/views_test.go`, `README.md`, `CHANGELOG.md`, `.ai-docs/code/`, `.ai-docs/overview.md`; and the design it says it meets, `.ai-docs/reports/designs/2026-12-24-canvas-tokens.md`.

**Rules**
- Read only. Write nothing in the working tree. No `WebFetch`, no long test, nothing over two minutes. Never open anything of `Myndex/SAPC-APCA` or `apca-w3`.
- A scratch copy with the draft already applied and the file generated is yours alone: `~/.claude/jobs/3c1752ee/tmp/rev/b/repo/armorer`. Change it as you like. Run Go there only so: `~/.claude/jobs/3c1752ee/tmp/rev/go.sh b test -buildvcs=false ./cmd/... ./internal/views ./tokens </dev/null`, or `~/.claude/jobs/3c1752ee/tmp/rev/go.sh b run -buildvcs=false ./cmd/generate tokens generated/armorer.views.json </dev/null`. It has no git, so the test of `fonts/` cannot pass there.
- Sources as `.ai-docs/sources.md` says, at the pinned version, only the lines you need.

Return the shape that your own instructions give, in English.

## Reply B

- Given: the design, its draft, its fault list, ADR 0117 and the bar, all at `f28e8b47`, and scratch copy `b`. Not given: any verdict. The design says that the critics have not read it yet. I read 0011, 0012, 0038, 0040, 0048, 0053, 0054 and 0060. I opened none of `Myndex/SAPC-APCA` or `apca-w3`.
- Tools: Read, Bash, WebSearch, SubagentHandback. I used only Bash and SubagentHandback. Every trial ran in scratch copy `b`, and I wrote nothing in the working tree. The copy keeps one edit from finding 1 (the resolver description) and two small scripts, `mut.py` and `slide.py`.

No finding is blocking. The list, its members, the writer and the values hold.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The paper rule has a third copy, which says something narrower, and the plan never names it.** The design says that the rule stands in "two places that cannot differ" (Choice 4). The resolver document also tells its reader which theme a sheet takes: "Outside Brand, a sheet **for paper** takes the light theme". That is close to the runner-up the design rejected, "light only when it is printed". An A4 PDF read on a screen is light by the schema and `README.md`, and open by the resolver document. No test ties the third copy to the other two. Also, `.ai-docs/code/tokens.md` says that the dark sheets are kept "for whoever reads the tokens without the style sheet", the very reader now told never to take them. The plan's list of "each line that the list makes false" names neither. Fix: put the description of `medium` in the plan, in the same words or with the theme rule taken out; correct the line of `tokens.md`; let the test read the document too, or name the gap. The canvases rewrite this same description, so say who owns it. | important | `tokens/armorer.resolver.json:31`; `.ai-docs/code/tokens.md:40-42`; design, Choice 4 and plan steps 1 to 8. In the scratch copy I changed the sentence to "A sheet takes the dark theme." and ran `go.sh b test ./cmd/... ./internal/views ./tokens`: all three packages were `ok`. | verified, and reproduced for the missing test | a plan step that edits that description, or a test that fails on the change |
| 2 | **G4 and the fault list claim more than the tests hold.** The design says that it seeded "each sentence", and that 3 faults survive, "all words of `README.md`". I changed ten more sentences, one at a time, and all ten stayed green. In `README.md`: (a) "Where the reader forces…" turned into "does not force"; (b) the "On paper" line deleted; (c) the same line saying "does not hold here"; (d) the line on size and weight deleted; (e) the same line saying "Every role is for any size and weight"; (f) "theme, context and medium" cut to "theme and context". In the schema: (g) "Find a view by its place in the list."; (h) "One view for each theme."; (i) "The color of each primitive."; (j) "The rounded color." Three of these matter most. (a) inverts the rule on forced colours, which the review of the six views asked a test to hold (finding 3). (b) to (e) are two of the four answers to that same finding. (g) reverses the look-up rule in the schema, the contract, while only the `README.md` copy is held. The plan would write only three sentences into "What no test holds", so that doc would be false. Fix: hold (a) from its first word, and (g) and (h) whole, as the choices are held. Hold the two lines of (b) to (e), or name them as unheld. Correct "each sentence", "35 fail, 3 do not" and plan step 7. | important | Design, G4, "Tests" and plan step 7; draft `tokens/views_test.go`, `TestReadmeTellsAProgramWhatTheFileCannot`, whose string starts at "of the system, take those"; `describes` was green on (g) to (j). Rerun: `python3 -I ~/.claude/jobs/3c1752ee/tmp/rev/b/mut.py`. Its last line, "base green", is the unchanged copy. | reproduced | any of the ten edits turning a test red |
| 3 | **Several trials that decide a choice cannot be rerun.** The folder keeps the draft and a list of fault names with results. It does not keep the script that seeds the 96 faults, the QML program behind "372 of 372", the four schemas and the Python run behind the table of Choice 2, or the overlays behind Choice 5 (24 views, 60 views, the type). The design of the canvases, written the same day, keeps its `faults.py`. In practice `/implementa` cannot seed the faults again once the draft changes, and finding 2 shows that the list needs it. Fix: keep the fault script, the QML file and the schema variants in `source/`. | minor | `ls -R .ai-docs/reports/designs/2026-12-24-resolved-views-list` gives `faults.txt`, `views.diff` and their licences. The canvases' `source/` holds `faults.py`. | verified | the scripts, at a path in the repository |
| 4 | **The branch is behind `main` again.** #263 (`49c40ff4`) brought ADRs 0103 to 0116. So "not yet merged" in ADR 0117 is false, and the register conflicts. The number 0117 is still free there. Fix: merge `main` before delivery and correct that line. | minor | `git merge-tree --write-tree --name-only f28e8b47 49c40ff4` gives `CONFLICT (content)` in `armorer/.ai-docs/decisions/README.md` alone. `git ls-tree --name-only 49c40ff4 .ai-docs/decisions/` ends at 0116. | reproduced | a clean merge |

- Does it do what was asked? Yes on the shape, the input, the number taken from the document, `Token.Value`, and a verdict on each of the seven findings. Less than asked in one place: the answers to findings 1 and 3 are not fully held (findings 1 and 2 above). The one extra is a proposed line for `/revisiona`. It is marked "not applied" and waits for the user, so it does no harm.

- Runner-up: the strongest case is for `contains`, one entry for each choice, in Choice 2. The file is a contract for programs that Armorer does not control. The chosen schema takes a file with a view missing, and one with the input of one view on the colours of another. By the design's own table `contains` refuses both, in any order. "Nobody checks a file that we did not write" is true only until the first consumer, the moment at which the shape becomes one-way. It still loses today: no consumer exists, it costs 327 lines against 132, each medium needs six more entries by hand, and our own tests catch both faults. The schema can also be tightened before 1.0.0. ADR 0117 already names the case in which a stricter schema would win.

- Right as it is:
  - Tests: the scratch copy is green in the three packages, before and after my trials.
  - Numbers: 3,462 lines, 76,633 bytes, 12 views and 6 different sets of colours, as stated. The `jq` look-up of "Rollout" gives `#EABFB9`.
  - No number written: the 12 views in the tests are a list of signed cases, not a count. `TestTheViewsOfTheTestsAreEveryChoice` fails when the document gains a medium.
  - Canvases: I laid `slide` and `cover` over the draft with no change to the writer and got 24 views. The tests of the choices then fail until the lists are updated, so a new medium cannot enter unseen.
  - A wrong value: `TestViewsHoldTheSignedColorsOfTheRolesAlone` compares with literals, in OKLCH and in HEX, so an error shared by `Permutations` and the writer still shows.
  - Silent loss: `internal/dtcg` refuses `alpha` and `hex` on a colour, so the writer drops neither. A token that is no colour is refused by name.
  - Refusals: an input given twice and a colour just outside sRGB each have a case with the whole message, the second just past its edge.
  - Schema: each constraint in the fault list has a fault that fails without it. The edges of findings 5 and 6 of the review are real now.
  - Services and security: no process, port, privilege, secret or outside input is added. "Surface: none" holds.
  - Dependencies and cost: none is added. The comparison of inputs is quadratic over 12 to 60 views, which does not matter.
  - What is seen: no value and no style sheet changes, so no render is owed. The sentence for `medium` agrees with ADRs 0048, 0053 and 0054, and "always light" with ADR 0040.
  - Doors: two-way at 0.x by ADRs 0011 and 0012, with the migration from 1.0.0 written.
