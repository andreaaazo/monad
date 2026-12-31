<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Independent critique of answers-of-the-user, 2026-12-31

`<repo>` is the worktree of the work, `<scratch>` a folder outside it. The words are those written and received, but for the paths and for what is on a fourth commit, the answer on `internal/result`: it is not in this change, and `[…]` marks each place where its words are left out. The commits have other hashes now: the fixes went into each.

## Independent critique

- Level: normal, because words change a meaning and each door is two-way before 1.0.0.
- Critic: `.claude/agents/critic.md`
- Count: 6 findings: 6 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Findings 1 and 2 are on the fourth commit, and are kept with it. Cost: 206,831 tokens, 6 minutes.

### Brief

You judge a piece of work of Armorer, the design system in `armorer/` of this repository. Work in the folder `<repo>/armorer`, a git worktree: run git only there, and change nothing in it.

Read first, whole: `CLAUDE.md`, `.ai-docs/principles.md`, `.claude/skills/revisiona/checklist.md`, `.ai-docs/README.md` (how an ADR and a doc are written).

The work is four commits over `origin/main` (`git log origin/main..HEAD`, `git diff origin/main..HEAD`), each with its docs and its ADR:

1. `986a55c4`, a quote in the style `type.voice` may have more than one paragraph, and nothing else in that style: ADR 0166.
2. `94ccdfef`, the words of the network result, in the register `results/monados.json`, in the pages to copy `docs/slide.html`, `docs/sheet.html`, `docs/cover.html`, in `docs/results.md`, and the two pictures drawn again.
3. `ea3e5703`, two confirmations: ADR 0168.
4. […]

What the user asked, word for word, translated from Italian (they decided on 2026-12-31, by saying yes to a list with its advice):
- "(1) A quote in the voice of the author (type.voice) may have more than one paragraph: yes, quotes only (it changes ADR 0096 of the user, with their yes; align space.group and space.part, which already speak of it)."
- "(2) The chart of the network no longer says 'upload a file', because the test uploads no file but pushes traffic with iperf3 on a simulated line: 'to upload with monados than with NixOS…' and 'To a far server on a simulated line, in a virtual machine.' wherever those words stand (docs/cover.html, docs/sheet.html, docs/slide.html, docs/results.md, results/testdata), generating again what is generated and looking at the three pages."
- […]
- "(4) Record two confirmations of the user: no word ever fades (ADR 0056) and a trend always starts from zero; two items of a list stay one line apart (ADR 0085)."

The session that coordinates the work, `manager-sessioni-claude`, answered three questions on the user's delegation: the ADR numbers; that the short form of the condition stays "far server", with the gap written among the open points; […]

Rules of the project that bind it: everything in the repo in English; a commit is one header line; nothing outside `CLAUDE.md`, `AGENTS.md`, `.claude/` and `.ai-docs/` names or points to `.ai-docs/`; of an ADR already on `main` only the status and the `Details:` line may change, and a new ADR names in its "Context" the line it wins on; no comment in code but the licence header, a doc comment and a directive with its reason. ADRs 0166 to 0168 say `PENDING` in "Critique": this review fills it, and that is no finding. The report of the run is not written yet.

The bar: `.ai-docs/principles.md`, the checklist, and the ADRs in force these touch: 0056, 0083, 0085, 0096, 0103, 0110, 0114, 0115, 0116, 0141, all in `.ai-docs/decisions/`. The docs of the paths: `.ai-docs/code/docs/{type,space,motion,results,slide,cover-and-sheet}.md`, `.ai-docs/code/internal/result.md` with the folder beside it, `.ai-docs/code/results.md`, `.ai-docs/code/results/unheld.md`, `.ai-docs/topics/design/{type,space,motion,data}.md`, `.ai-docs/topics/design/data/contract.md`. The study of the network: `../monados/modules/network/benchmark/cable.py` and `../monados/docs/benchmarks/network.md`.

The fidelity of the docs too: read the doc of each path first, write what it says the change does, then find where the code or the words do otherwise. Does the work do what was asked, no less and no more? Look for a place where the old words or the old rule still stand.

Limits: no `WebFetch`; no long test; write nothing in the working tree. A short trial runs in a scratch copy, made in a new folder under `<scratch>/critic/` (copy `armorer/` there, link `monados` beside it, run `mise trust .` in the copy), and each run of tests starts with this cap, one at a time: `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 nice timeout 120 mise exec -- go test -timeout 60s <packages>`. Never the Figma file, never `../assets/`.

Find what is wrong. Each finding with evidence anyone can rerun.

### Reply

- Given: the four commits, the user's four requests, the coordinator's three answers, the bar and the paths. Not given: any verdict of the author. The run's report is not written yet, so I could not check the list behind "40 faults of 40"; I planted my own.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback.

Verdict by the scale of the checklist: ready with fixes. Nothing blocking. The three important findings are all in the text of new ADRs, which can no longer change once they are on `main`.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | […] | important | […] | reproduced | […] |
| 2 | […] | important | […] | verified | […] |
| 3 | **ADR 0168 states the list rule with no limit, and it is false on a cover and in Literata.** The Context says "The description of `space.next` gives two items of a list one line, whatever their length". The Decision says "Two items of a list stand one line apart, `space.next`, those of one line too". On a cover the description says the opposite: "it parts texts of one line; two texts of more lines ask two lines". In a window, on a sheet and on a slide it says "in Inter". ADR 0085, whose decision 0168 says still stands, and `docs/space.md` ask two lines for long texts on a cover and in Literata. The user confirmed the rule against 0085's line on items of one line, so the ADR says more than they decided and contradicts what it keeps. Its title, its register row and `.ai-docs/code/docs/space.md:26` repeat it. Fix: "two items of one line stand one line apart, as longer ones do in Inter; on a cover and in Literata longer ones keep two lines". | important | `tokens/medium/cover.tokens.json`, `space.next`; `tokens/space.tokens.json:146`; `docs/space.md:25-27`; ADR 0168, Context and Decision, third bullets. `.ai-docs/topics/design/space.md:201` words it correctly: "Two items of one line stand one line apart too" | verified | a cover description that gives one line to long items |
| 4 | **The old rule on Literata still stands in the public page.** `docs/space.md` still gives "two lines in Literata, `space.group`" to "paragraphs, items of a list, proofs". Under ADR 0166 only a quote may have a second text in that voice, and a proof is never in Literata. The same commit fixed the title rule four lines below. The new test reads only token descriptions, so it cannot see this. Someone with the package alone can still set a list in Literata by this sentence. Fix: say that in Literata the two texts are the paragraphs of a quote. | minor | `docs/space.md:25-27` against the new `type.voice` description; `tokens/space_page_test.go`, `TestOnlyAQuoteInLiterataHasMoreThanOneParagraph` reads `token.Description` only, and `TestThePageOfSpacePartsTwoTextsAsTheirFacesAsk` pins the old words | verified | a use of Literata in a list or a proof that ADR 0166 allows |
| 5 | **ADR 0168 cites `docs/motion.md` for something it does not say.** "Rejected" gives as evidence that "`docs/motion.md` has said the contrary since 2026-12-30". The page says no word *travels* and that what arrives is whole from the first instant. It has no sentence on words fading. The open point that this same commit deletes from `.ai-docs/topics/design/motion.md` said so: "`docs/motion.md` says neither". Only the description of `motion.fade` says the contrary. Fix: cite that description. | minor | `sed -n 18,30p docs/motion.md`; `git show ea3e5703 -- .ai-docs/topics/design/motion.md`; `tokens/motion/constant.tokens.json:6` | verified | a sentence of `docs/motion.md` that says no word fades |
| 6 | **ADR 0166 leans on a principle that does not say it.** Driver 1, "A quote is given as it was said or written (principle 15)", is the driver that decides the choice. Principle 15 is about reading current documentation and naming the source of a claim. The reason is sound; its source is not. Fix: give it as the user's reason or as inferred, as driver 2 does. | minor | `.ai-docs/principles.md`, "15. Current documentation first, never invent"; ADR 0166, "Drivers" 1 | verified | a line of principle 15 on quoting people |

- Runner-up: […]

- Right as it is:
  - […]
  - `./internal/result`, `./docs` and `./results` are green in a scratch copy of HEAD, under the memory cap. I did not run `./tokens`, the lints or the full checks.
  - […]
  - The words of the upload are true to the study: `far_upload()` pushes with `iperf3`, behind `internet_line(milliseconds=100, rate="500mbit")`. No file is sent.
  - No old upload wording is left in the pages, the register, `texts.md` or `says.json`. It remains only in `signed.jsonl`, kept on purpose and explained in `.ai-docs/code/results.md`.
  - I looked at `docs/slide.png` and `docs/sheet.png`: the new words fit, wrap cleanly and overlap nothing. `docs/cover.png` rightly did not change, since only the tab title did.
  - The short form "far server" stays, and the gap is written as an open point, as the coordinator asked. The simulated 20 ms line of the name search is written there too.
  - `type.voice`, `space.group` and `space.part` agree in the window, sheet, slide and cover files. No value changed, and the changelog has its line.
  - "A trend starts from zero" agrees in `data.md`, `docs/results.md` ("Never cut the scale") and the schema ("on one scale from zero").
  - In the ADRs already on `main`, only `Details:` lines changed. Each commit is one header line. I found no pointer to `.ai-docs/` in the changed public files.
  - `git status` of the working tree is clean after my review. My trials are in `<scratch>/critic/` (`old/`, `new/`, `faults.py`).

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted, with its commit | kept with it | kept with it |
| 2 | Accepted, with its commit: an ADR in force that asks for what goes was not named, three times over | a wider search of `.ai-docs/decisions/` and `.ai-docs/topics/` found no other in force | `held:` `.ai-docs/README.md`, "A decision changed". The class came back: "To decide" of the report |
| 3 | Accepted. ADR 0168, its title, its row and `.ai-docs/code/docs/space.md` speak of two items of one line, and say that longer ones on a cover keep two lines | `space.next` of `tokens/medium/cover.tokens.json`: "two texts of more lines ask two lines" | `work:` one rule of three, written wider than its answer |
| 4 | Accepted. `docs/space.md` gives the two lines in Literata to the paragraphs of a quote alone, and `TestThePageOfSpacePartsTwoTextsAsTheirFacesAsk` wants those words | the test red on the old page, green on the new | |
| 5 | Accepted. ADR 0168 cites the description of `motion.fade` | `docs/motion.md:22`: "no word does" is said of travelling | |
| 6 | Accepted. The driver is marked as inferred, with no principle | principle 15 speaks of documentation and of the source of a claim | |

### Rebuttal

None: no finding was rejected.
