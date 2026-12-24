<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Research of motion in design systems, 2026-12-23: the critic's brief, reply and rebuttal

A part of `.ai-docs/reports/research/2026-12-23-landscape-motion-design-systems.md`. It holds, word for word, what the critic was given and what it returned. The verdicts are in the report. The critic read the draft: its line numbers, and the claims it quotes, are those before the revision.

## Brief

You are given a piece of desk research before it ships. Find what is wrong. Each finding with evidence anyone can rerun. The question for the report: does each insight follow from its evidence, and is any reading presented as an observation?

Work in the worktree `/home/andreaaazo/Dev/monad/.claude/worktrees/motion-landscape`; the project is its folder `armorer/`, and every path below starts there. Nothing is committed yet.

Read first, whole: `CLAUDE.md`, `.ai-docs/principles.md`, `.ai-docs/README.md`, `.ai-docs/sources.md`, `.ai-docs/craft.md`, `.ai-docs/topics/design.md`, `README.md`.

The work:
- the draft of the report, `.ai-docs/reports/research/2026-12-23-landscape-motion-design-systems.md`, with its figures and `source/` in the folder of the same name;
- the diff of `.ai-docs/topics/design.md` (`git diff`).

The bar: those files; the "Role and bar" and the mode `landscape` of `.claude/skills/ricerca-analizza/SKILL.md`; "An argued choice" and "Reports" of `.ai-docs/README.md`; ADRs 0006, 0008, 0025, 0030 and 0032 in `.ai-docs/decisions/`.

The request of the user, word for word: "landscape motion nei design system: durate, curve, scopi, movimento ridotto. Solo fondamenta universali di Armorer, a servizio del prossimo brief: la shell di monadOS e ogni singola applicazione restano fuori. Già decisi, non riaprirli: i colori (ADR 0018), le famiglie Barlow, Inter, Literata e JetBrains Mono (ADR 0028 e 0029), il brief e la rotta della tipografia (ADR 0030, 0031 e 0032). Del lavoro passato vale solo quello che sta nel repo: non leggere vecchie sessioni né ~/.cache/armorer-research."

To rerun the evidence, with `T=/home/andreaaazo/.claude/jobs/0b7b4209/tmp/motion`:
- The packages, unpacked, are in `$T/pkg/` (one folder per package). The scales: `python3 -I source/scales.py $T/pkg <output in a scratch folder>`.
- The dialogs: `node source/dialogs.mjs $T/pkg/playwright-core /snap/bin/chromium <output in a scratch folder> [system ...]`; about 15 s for one system, 60 s for all ten. Name one to three systems at a time. The names are the keys of `DIALOGS` in the script.
- The figures: `node source/figures.mjs $T/pkg/playwright-core /snap/bin/chromium <folder of the two json> <scratch folder>`.
- The pages of the guides as saved, text and screenshot: `$T/shots/*.txt` and `*.png` (the address is on the first two lines); Cloudscape's is `$T/guides/cloudscape.html`, Carbon's source `$T/guides/carbon-*.mdx`; Media Queries 5 and CSS Easing 2 are `$T/guides/mq5.html` and `ease2.html`.
- WCAG 3 at the pinned commit: `$T/std/wcag3/`; the DTCG types: `$T/std/types.md` and `composite.md`.
- The studies: `$T/papers/drag2.txt`, `heer2.txt`, `tversky2.txt`.
- The frames of the ten dialogs: `$T/strips/<system>.png`, full motion above and reduced below, at 0, 50, 100, 150, 200, 300, 410 and 500 ms. Except Atlassian's lower row, which is live, they were taken with the animations paused at each time.
- Look at the figures and the frames with Read. `npm view`, `gh api` and `curl` work, to read only.
- The Figma file cannot be read by you: take what the report says it read there as given, unless a doc of the project contradicts it.

The report has no answers of the user, no "Independent critique" and no final recommendation in "To decide" yet: they are written after your reply. For each question of "To decide", say which option the evidence supports, and the strongest case for the runner-up.

Do not read old sessions, `~/.cache/armorer-research`, nor the images of `~/.local/share/armorer/references/` whose name does not start with `motion-landscape-`.

Rules: no `WebFetch`, no long test, nothing written in the working tree; a scratch folder outside it for any trial.

Return the shape your definition asks for.

## Reply

- **Given:** the draft report with its figures and `source/`, the diff of `design.md`, the bar, and the saved packages, guide pages, studies and frames. **Not given:** the Figma file (its quotes are taken as reported), the answers of the user, a final recommendation. The two recommendations already in "To decide" were ignored as a verdict.
- **Tools:** Read, Bash, WebSearch (not used), SubagentHandback.
- **Paths:** relative to `/home/andreaaazo/Dev/monad/.claude/worktrees/motion-landscape/armorer/`. `R` is `.ai-docs/reports/research/2026-12-23-landscape-motion-design-systems.md`; `T` is `/home/andreaaazo/.claude/jobs/0b7b4209/tmp/motion`.

**Verdict:** the measurements hold. Several insights do not follow from them. The weakest part is reduced motion, the one the brief depends on most: one source is reported as silent when it is not, and the headline claim has no support in the report's own tables. Fix 1 to 6 before the user is asked anything.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The report says Material gives nothing on reduced motion. Material gives an explicit rule, on a page the author saved.** `R:134` reads "Material, Ant Design: nothing in the pages read". The saved Material page says that with the setting on, transitions should "Use subtle fades instead of intense sliding or scaling animations" and "Disable decorative effects like parallax or shape morphing". The brief would lose a third major source for the fade, and a second clear case of a guide its dialog contradicts. The page is also missing from "Sources" (`R:227`) and from the reference folder, where only `m3-apply`, `m3-how` and `m3-specs` are kept. So "Nine public guides, read whole" (`R:33`) is not true as written. | blocking | `sed -n 47,57p T/shots/m3-trans.txt` (address on line 1: `m3.material.io/styles/motion/transitions/applying-transitions`); `ls ~/.local/share/armorer/references \| grep m3` | verified | a dated copy of that page without those lines |
| 2 | **"Three do not do what they write" (`R:17`) is a reading presented as a count, and the report's own evidence does not give three.** The three dialogs that do not change are Ant Design, Material and Spectrum. For two of them `R:134` says they write nothing, so only Spectrum is shown to contradict itself. Finding 7's heading, "the written one often is not the one that ships", rests on the same single case. From the sources, the clear mismatches are Spectrum (asks for a fade, changes nothing), Material (the same, see 1) and Primer (see 3). Ant Design is silent. Atlassian, Cloudscape, Fluent and GitLab ship something consistent with what they write. | blocking | `R:17`, `R:122-134`, `R:167`; `T/shots/antd.txt` has no line on reduced motion | verified | a sentence on reduced motion in the Ant Design guide |
| 3 | **Primer is held up as the model of the recommended answer, and its own rule asks for the opposite.** Finding 8 says "Primer's dialog shows the result". Primer's token guide says "MUST: Provide instant alternatives when motion is reduced", and its example sets `transition: none`. Primer has no row in the reduced-motion table, although the report uses Primer's guidance on duration. The omission favours the fade. | important | `T/pkg/_primer_primitives/DESIGN_TOKENS_GUIDE.md:80-81` and `:191-196` | verified | a Primer text that asks for a fade |
| 4 | **Carbon's "movement kept, fade dropped" is presented as one of "four answers", but its source shows a gap.** In the CSS path that was measured, `transition: none` covers the opacity of the modal, and the container's `transition: transform` has no such rule. In the newer `presence` path of the same file, both are switched off. Nobody chose this answer. Figure `reduced-models.png` and the table of directions give it the rank of a design option. There are three intended answers and one defect. | important | `T/pkg/_carbon_styles/scss/components/modal/_modal.scss:638-639` against `:688-694`; then `:648`, `:658`, `:703`, `:714` | verified in the package; that the live page runs the first path is inferred from its transitions | a Carbon text that asks to keep the movement |
| 5 | **The curves in the guides were read and left out, and finding 5 is weaker for it.** The report asks "Which curves, chosen by what?" and has no table of guidance on curves. It then says "agreement on entering, not on leaving" and uses 4 of 8 dialogs to weaken `craft.md`'s "leaving eases in". The guides do agree on leaving. Atlassian: ease-in, "Best for exit transitions". Carbon: "speeds up as it exits". Material: "emphasized accelerate". Spectrum: "Ease-in: Exiting". Primer: an accelerating `exit` token. The shared exception is also missing: what stays nearby and can return does not accelerate (Carbon, Material, Spectrum). Spectrum's dialog breaks its own exit rule, a drift finding 9 misses. As written, the brief may drop a rule that five systems state. | important | `T/shots/atlassian.txt`; `T/guides/carbon-overview.mdx`, "Exit easing"; `T/shots/m3-apply.txt`, "Choosing an easing type"; `T/shots/sp-fund.txt`, "Ease-in: Exiting"; `motion.json5`, `easing.exit`, in `_primer_primitives` | verified | guides that prescribe another exit curve |
| 6 | **The case against springs rests on two claims the sources contradict.** (a) "The token format cannot carry a spring", and the "no" in row C. Material publishes a web table that turns each spring into one cubic Bézier and one duration, for example `0.38, 1.21, 0.22, 1.00`, 500 ms. DTCG allows any real number for y and names "bounce". The format lacks stiffness and damping, not Material's web form of a spring. (b) "Overshoot is character", "character everywhere". Material has a second scheme, Standard, with "minimal bounce", "for utilitarian products", and says common transitions "should not use overt style effects like bouncy springs". Option C is compared in its loudest form only. It may still lose, but on cost and need, not on these two rows. | important | `T/shots/m3-specs.txt`, "Web: Convert springs to curves"; `T/std/types.md:168`; `T/shots/m3-how.txt`, "Standard"; `T/shots/m3-trans.txt`, "Simple style"; against `R:166`, `R:181`, `R:184`, `R:186` | verified | a DTCG rule that refuses y above 1 |
| 7 | **"Ordinary interface motion sits between 100 and 300 ms" (`R:16`) generalises one component and leaves out the longer guidance.** The sentence is close to Spectrum's statement about itself. The guidance table omits GitLab's 500 ms for "Action feedback", though it quotes GitLab's 100 to 200 for hover, and its 600 ms for position changes, which appears only in finding 9 as drift. It also omits Material's defaults: 400 ms to enter and 500 ms on screen in the set "recommended for most transitions". Two of the ten dialogs take 410 and 500 ms. "Nearly agree" is true of small feedback, not of what enters or moves. | important | `T/shots/pajamas.txt`, "Duration"; `T/shots/m3-apply.txt`, "Suggested easing & duration pairs"; `T/shots/sp-fund.txt`, "Duration range"; `R:86-93` | verified | a second component measured with the same range |
| 8 | **Finding 10 credits two studies with a result that one of them did not test.** "The two experiments ... found slow at both ends the easiest to follow." Heer and Robertson used slow-in slow-out for every animation and never compared curves. Only Dragicevic tested it. The errors quoted (0.28, 0.49, 0.65) are from the generated dataset alone, unsaid. On the real dataset they are 0.25, 0.39 and 0.51, and slow at both ends does not differ from the adaptive curve, which the report never mentions. Also missing: for stacked bars, animation gave no significant gain in estimating values. That is close to what an Evidence chart does. | important | `T/papers/heer2.txt:356`, and "5.2.1 Results" (Stacked Bars, p = 0.224); `T/papers/drag2.txt:545-563` | verified | a comparison of curves in Heer |
| 9 | **Finding 1's counts cannot be rerun, and one is wrong.** The report has no table of guide by purpose. It says five guides name "how things relate or what changed". I find at least seven: Ant Design ("hierarchies and logical relationships"), Atlassian ("what changed, why it changed"), Cloudscape ("changes from one state to another"), Fluent ("relationships and transitions to help people recognize changes"), GitLab ("relationships, changes, or transitions"), Material ("coherent spatial model"), Spectrum ("reveals relationships, communicates changes"). By the report's own numbers, "the guides converge on Main's" does not follow either: the answer to an action (seven) would be more common than two of Main's three purposes (five). | important | the overview text of each guide in `T/shots/` and `T/guides/cloudscape.html`; `R:161` | verified for the seven quotes; the other counts not rechecked in full | the author's table, one quote per cell |
| 10 | **The table of directions has cells that its own evidence contradicts.** (a) Option A, reduced motion: "all four answers". Its seven systems show three; the fourth is only Carbon, listed under B. (b) Option A: "3 to 8 steps". It includes Primer, which has 12 steps by `R:78`. Radix and Spectrum have no scale in the report. (c) Option B is said to fail "one set dosed by context", while its own durations cell reads "one scale shared by both registers". The table also lacks what "An argued choice" asks for: drivers in order of weight, and how sure each cell is. A looks tidier than what was measured. | important | `R:177-187` against `R:67-80` and `R:103-114` | verified | none for (a) and (b); a definition of "set" that separates A from B for (c) |
| 11 | **"The reduced variant has to live in the tokens, as in Cloudscape" does not follow.** The dialogs of Atlassian, Fluent, GitLab, Radix and Primer all answer the setting, and the report shows no reduced value in their tokens. No system is shown to have failed for lack of one. What the evidence supports is the second half: a check that opens each component with the setting on. A mode in the tokens is a sound proposal, but it is the author's design idea. It would also add a third modifier to the resolver, beside `theme` and `context`, a cost the report never names. | important | `R:167`, `R:193`, `R:209`; `.ai-docs/topics/design.md`, "What is supported" | verified for the report; the tokens of all five not searched in full | a system whose failure is traced to missing tokens |
| 12 | **Two readings are stated as fact with no evidence.** "At 100 to 200 ms the choice is a rule of order, more than something a reader would notice" (`R:165`): no reader took part, by the report's own limits, and Atlassian says that at this scale "easing differences are subtle but still matter". "Three or four steps cover what an interface does" (`R:162`): nothing counts the steps that components use; only one component was measured. | important | `R:44`; `T/shots/atlassian-tokens.txt`, "Choosing an easing curve" | verified | a count of durations used per system; a perception study |
| 13 | **Material's live dialog comes from a library in maintenance mode, and the report does not say so.** It stands for "Material" in every count of ten, and carries the line "On the web, Material's own dialog still runs on curves". That may show an unattended library, not a choice. | important | `T/pkg/_material_web/README.md:20-21` | verified | a sign that the dialog is still developed |
| 14 | **WCAG 3 is read in part.** Missing from the same guideline: "trigger warning available" (foundational, developing), whose triggers include pseudo-motion and motion over 5 seconds; the flash thresholds (foundational, developing); and "no visual motion (no exceptions)" (supplemental). The first bears directly on the brand's field of lines, which the report raises as an open question. | minor | `T/std/wcag3/guidelines_groups_animation-and-movement_avoid-physical-harm_trigger-warning-available.md` and its siblings | verified | the author's reason to leave them out |
| 15 | **The backdrop contrasts (5.7:1, 5.4:1, 1.2 to 3.4:1) have no script or data.** `source/` holds nothing that computes them, so nobody can rerun them, unlike every other number here. | minor | `R:147`; `source/scales.py`, `dialogs.mjs`, `figures.mjs` | verified | the script or the colours read |
| 16 | **Sources and references need repair.** ADR 0008 is cited as in force four times (`R:143`, `R:169`, `R:186` and the text around them); it is superseded by ADR 0024. Primer's guidance is quoted, but Primer is not among the nine guides, and its saved guide page is only the home page: the quotes come from the token package, and the "NEVER exceed 500ms" string is a rule for language models (`org.primer.llm`). "The chosen type route already says ..." quotes a line of the direction report marked "described, not seen", which ADR 0032 does not contain. | minor | `.ai-docs/decisions/0008-*.md`, Status; `T/shots/primer.txt`; `motion.json5:5-9`; `.ai-docs/reports/directions/2026-12-23-type-language.md:148` | verified | none |

**To decide: what the evidence supports**

1. **Which direction?** A is supported, but narrowly: by the project's rule of one scale dosed by context and by cost, not by proof that A works better. Say so, and correct 6 and 10 first. **Runner-up, B:** Main's dials put Brand at 5 and Evidence at 2 on Quiet to Energetic. Atlassian and Spectrum, both filed under A, also keep longer, expressive motion for brand moments. Carbon shares one duration scale across both registers and varies the curve. So "one set dosed by context" may turn out to be B under another name, and the brief should say what the dose changes: the duration, the curve, or only how often motion appears.
2. **What remains under reduced motion?** Movement goes and a short fade stays: supported by the guidance of Apple, Spectrum and, once finding 1 is fixed, Material. No study read here proves it, as the report admits. Leave the token mode out of the question, or mark it as a proposal (finding 11). **Runner-up, everything at once:** it is what most systems ship (5 of 10 dialogs), what Primer's rule asks for, what Atlassian and Cloudscape write, the simplest to test, and it cannot leave a movement behind by mistake as Carbon does.
3. **May a chart in Evidence move between two states?** The evidence supports a limited yes: only between two states of the same data, started by the reader, about 1 to 2 s, slow at both ends, with the final state complete without it and a cut under reduced motion. Figures do not count up. **Runner-up, no movement:** the studies are two, small, and on tracking and estimating, not on judging a claim. Stacked bars showed no significant gain in estimates. Tversky warns that animations are often too complex or too fast. The type route already changes claim and proof in one frame. If the user wants no exception before a test with people, "no" is defensible.

- **Runner-up of the whole report:** D, no motion, deserves more than finding 11 gives it. It meets "the meaning should stay clear when motion stops" by construction, costs nothing, needs no reduced variant, and suits media that are mostly still. It loses only on changes of a whole view, which Material calls "jarring", and no evidence here measures that loss.

**Right as it is**

- The twelve scales: `scales.py` rerun, output byte-identical.
- The dialogs: six of ten rerun live (Ant Design, Material, Spectrum, Carbon, Primer, Cloudscape), with the setting off and on. Every declared animation matches, and the times seen are close.
- The four figures: redrawn byte-identical from the two json files, and they match the tables.
- The counts from the dialogs hold: eight of ten open in 115 to 300 ms, median 250; eight close faster; seven open with an ease-out; five of ten at once under reduced motion.
- GOV.UK Frontend: no transition, animation or reduced-motion rule in its compiled CSS.
- The WCAG 3 provisions that are quoted, the Media Queries 5 quote and the DTCG types are accurate.
- The limits are honest on sample, single component, web only and no readers. The faults above are where the findings forget them.
- The scope is kept: no shell, no application, no decided colour or type reopened.
- The diff of `design.md`: the only change of content is the quote of "Motion With Meaning". The rest is rewrapping, which keeps the file at its limit of 300 lines.

**Not checked:** the Figma quotes; the live dialogs of Atlassian, Fluent, GitLab and Radix; the values of the backdrop contrasts; the counts of finding 1 beyond the seven quotes. Nothing was written in the working tree, and my scratch folder is deleted.

## Rebuttal

Sent to the critic:

Finding 5, sent back in part, with its counter-evidence.

Accepted (5a): the guidance on curves was read and left out, and the shared exception for what stays nearby is missing. The report gets a table of it, and Spectrum's dialog enters the finding on drift.

Rejected (5b): that Primer is one of five systems that prescribe an accelerating exit. The token `easing.exit` does accelerate, but Primer's own rules ask for the other curve. In `/home/andreaaazo/.claude/jobs/0b7b4209/tmp/motion/pkg/_primer_primitives/src/tokens/base/motion/easing.json5`, `easeIn` has the rule "Rarely used alone. Prefer ease-out for most exit animations." (line 33), and `easeOut` has "RECOMMENDED default. Use if an element enters or exits the viewport." (line 44). In `src/tokens/functional/motion/motion.json5`, line 63, the decision tree says "entering/exiting → enter". So four systems state the rule, and Primer contradicts itself.

Rerun it. Withdraw 5b if the evidence holds, and say why; keep it only with new evidence. Answer on 5b alone, in a few lines. The same rules as before: read only, no `WebFetch`, nothing written in the working tree.

Its reply:

**5b: withdrawn.** I reran it and your evidence holds. I had read only the functional `exit` token, not the base file.

- **Against an accelerating exit:** in `src/tokens/base/motion/easing.json5`, line 33 (`easeIn`) says "Rarely used alone. Prefer ease-out for most exit animations." Line 44 (`easeOut`) says "RECOMMENDED default. Use if an element enters or exits the viewport." In `src/tokens/functional/motion/motion.json5`, line 63 says "entering/exiting → enter".
- **For it, in the same package:** `easing.exit` points to `easeIn`, with "Element accelerates away" (`motion.json5:89-95`). The composite `transition.exit` uses it (`:177`). `DESIGN_TOKENS_GUIDE.md:137` sends exiting to `motion.easing.exit`.

So Primer contradicts itself and cannot count as prescribing the rule. Four systems state it: Atlassian, Carbon, Material and Spectrum. In finding 5, "a rule that five systems state" becomes "four".

For the new table, give Primer as "contradictory" with both sides quoted, not as a system that asks for ease-out. The three lines you cite are rules for language models (`org.primer.llm`), while the token values and their descriptions accelerate. The contradiction also belongs in finding 9, on drift.

Nothing was written in the working tree.
