<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Brief of the type foundations of Armorer, 2026-12-23

- Skill: /strategia-definisci
- Commit: `5c731e42` in the worktree `.claude/worktrees/type-foundations-landscape`

## Summary

- Problem: the signed route was shown on one story, told in four numbers. Most of what Monad has written in its repository has no result to raise, and two of its benchmarks have dozens of values. There the route gives no rule, so whoever makes the page would choose sizes by eye again.
- Proposition: **say what a text is, never how large: only its proof can make it larger.**
- Idea, signed and unchanged: **Nothing sinks, one thing rises**, by the route **No claim is bigger than its proof**.
- Level: normal: every later skill builds on a brief, and no shipped platform changes.

## The request

As the user gave it: `/strategia-definisci .ai-docs/reports/research/2026-12-23-landscape-type-foundations.md`. The research was asked "for the foundations of the text, which start from the route of ADR 0032", with the shell of monadOS and every single application left out, and the brief and the route of the type not to be reopened.

The problem behind it: the brief of the type language and its route are signed, and between them and the tokens there are questions that no document holds together. ADR 0032 leaves the phone and a page of prose to the foundations; ADR 0093 leaves them the list of names; the research leaves the claim in enlarged text, the tracking of Barlow and the lines of the heads. This brief is their contract. If it succeeds, the foundations set any text of Monad with no new rule, and nobody picks a size again.

| Part of the request | Verdict | Evidence |
| --- | --- | --- |
| A new brief is needed | in part: audience, positioning, platform, idea and accessibility target of the type brief hold, and are not written again. New here: who makes the pages, what may be a claim, the rule on a phone, the trial texts and their criteria | `.ai-docs/reports/briefs/2026-12-23-type-language.md`; ADRs 0030 to 0032 and 0093 |
| The route is ready to become tokens | not yet: its page that proves has two pairs of claims, from the benchmarks of the boot and of the network, and a table of three columns | `C-evidence-full-light.png` of the route; "Audience and insight" |
| The conventions of 16 systems can be followed | in part: names of common text, line height that falls with size, tabular figures in columns. No system ties a size to its proof, so there is nothing to follow there | the research, findings 1, 6 and 9 |
| New routes are needed | no: the route is chosen (ADR 0032). The next skill is the one of the system, not of the routes | `.ai-docs/agency.md`, "A phase may be skipped only when its question is already answered" |

| Question | Answer of the user, 2026-12-23 |
| --- | --- |
| What may become a claim? | Only a result: a value measured or verified, with its unit, sample and method. A page with no result has no claim |
| On a phone the claim stands over its lines, and the equal height is lost. What must stay true there? | The claim is never taller than its proof, and the two are seen together in one view. "Equal" holds where they stand side by side |
| Who will make pages with this type in the next year? | "I, with Claude": rules that matter become checks, and the guide stays short |
| On which real texts are the foundations tried, besides the boot benchmark? | The network benchmark and `CONTRIBUTING.md` |

## Audience and insight

Readers: those of the type brief, unchanged. Technical leads and hiring managers, founders, developers and researchers, who look for evidence.

Makers: the owner, with Claude (the user said). They make pages, a CV, slides and covers from facts that are already written. Assumed: they need the text set without a decision on size, and what stops them is a rule that is silent on the text at hand.

**The texts Monad has written in its repository**, measured by `source/texts.py`, in the folder of this report, on the 12 Markdown files that people read (READMEs, guides, benchmarks; not the generated options, nor what is written for agents), 9,506 words, at the sizes of the route. "Today" leaves out the history that each benchmark keeps:

| What the route assumes | What the texts hold |
| --- | --- |
| a page has a result | outside the benchmarks, 0 of 64 sections hold a measured result. Eight quantities stand there as limits, estimates or examples ("7 days", "92 characters", "20kg"). In the benchmarks, 47 of 56 sections hold a value with its unit |
| few values compete | today the network benchmark has 33 values with a unit in its tables, that of the disks 175, that of the memory 8, that of the boot 2 |
| a table is narrow | one of `CONTRIBUTING.md`, with three columns, asks 833 px at 18 px with each cell as narrow as its longest word: more than the 720 of the route on a computer. Of the other six tables of the trial texts, one does not fit the 358 px of a phone. The history of the network adds 25 tables of five columns, of 371 px or more |
| a command is short | 5 of 15 lines of commands are wider than the column of 512 px, 11 than that of a phone |
| a heading may take two lines | at 24 px all 115 headings hold on one line on a computer; 2 take two on a phone, 4 at 320 px |
| a proof has two to four lines | no benchmark has them written: its values are cells of a table, and the samples stand apart, in one or two lines for the whole table or page. Of 204 paragraphs, 95 have two to four lines |

GitHub sets these files in its own faces: they are a sample of Monad's content, not pages of Armorer. The CV, the slides and the portfolio are in no count.

Insight, **assumed**: **a size that must be earned is also a prize, and words are cheap: where nothing is proven, whoever makes the page will make the size out of words.**

- The hint, one case, in our own work: the first version of the route gave its Product page two sentences that the shared text did not have, and more lines made its title larger (`.ai-docs/reports/directions/2026-12-23-type-language.md`, finding 5). The rule was at fault, since it sized names by their caption, and the fixed step for names corrected it. Why the lines were added is written nowhere.
- Why it is not obvious: a size that must be earned sounds like a guard against vanity.
- The study that would test it: on the first ten pages made with the foundations, compare the copy fixed first with the words set, and count the sizes written by hand (`/ricerca-analizza`, on the pages, with no participant). It cannot run before the foundations exist.

What the brief asks does not wait for it. Two facts are enough: most sections have nothing to raise, and lines added have grown a size once. So the foundations design first the page with nothing large on it, and make it look finished; and the words of a page are fixed before any size.

The insight of the type brief, on readers, stays assumed: the user deferred every study with people.

## Positioning

- For: whoever makes a page of Monad.
- Frame of reference: the type scales that design systems publish.
- Point of difference: whoever makes a page names each text, as elsewhere, and cannot make it larger. One thing can: the lines that prove it.
- Reason to believe: the formula of ADR 0032, which the research tried in CSS: a claim and its 2, 3 or 4 lines measure the same height, to 0.2 px after rounding.

On two axes, from the 16 systems of the research (`source/compare.json` there). In all of them the maker says what a text is; the first axis is whether the same text can then be made larger:

| System | Can the maker make the same text larger? | Styles | Largest over default text |
| --- | --- | --- | --- |
| Geist | yes: headings are named by their size | 30 | 5.1 |
| Carbon | yes: headings by level, in two sets | 40 | 9.8 |
| Material 3 | yes: each role is large, medium or small | 15 | 3.6 |
| Atlassian | yes: its role for numbers, metric, has three sizes | 13 | 2.3 |
| GOV.UK | yes: a heading takes one of four sizes | 7 | 4.2 |
| Tailwind's prose plugin | not one text: the element sets it. The whole page takes one of five sizes | 1 for each element | 2.1 to 2.8 |
| Armorer | no: only the lines of its proof can, and only for a claim | 1 for each role in a medium | 7.7 |

Images: `type-foundations-<system>-2026-12-23.png` in the folder of "Level references". The nearest is Tailwind's plugin, where the element decides; it has no word for a result.

## Platform of the brand

Unchanged (Main, `596:198`, read again on 2026-12-23). Two lines of it bear on this work. What the brand should not be: "Filled with unsupported claims or generic superlatives", which is why only a result may rise. And "Confident. Able to communicate conviction without exaggeration, self-congratulation or arrogance": a page with nothing proven speaks at the size of reading, and is not apologetic about it.

## Architecture of the brand

Unchanged: one brand over all, one scale dosed by context (ADR 0030). What it asks of the names: the known names for common text, plus claim and proof (ADR 0093). A name never holds a size in pixels, a context or a product (ADR 0009). A role takes one step of the scale in each medium (a computer window, a phone, A4, a slide, a cover) and in each context (Brand, Evidence, Product). The system sets that step, as it does for the colours; the maker never picks it, and there is no size variant. Two texts of different size in one page are two roles: the name that opens a page of Brand, 139 px in the route, and the names of its works, 59.

## The idea

**Nothing sinks, one thing rises**, by **No claim is bigger than its proof**. No new idea: a third line would compete with two that are signed. What this brief adds is how they hold where the route was silent.

| Where the route is silent | Fact | Reading | Form asked, as direction |
| --- | --- | --- | --- |
| A page with no result | 0 of 64 sections outside the benchmarks have one; the page of Butterick on line spacing sets its title at 1.25 of its text, and does not look empty | "at most one thing rises" allows none | the title takes its fixed step, and nothing else is large. The left of the axis, empty in the route, has a use or is given back to the text |
| A page with many results | 33 values in one benchmark | one thing rises: the others are a table | the maker names the one result of the view, with the value it is compared with; the rest stay at 18 px, in columns whose digits line up |
| A phone | the claim stands over 6 lines at 390 px | "no claim is bigger" is the rule, "as tall as" is its form side by side. ADR 0032 reopens the route if the idea does not hold at 390 px: the user's answer says what must hold there | never taller than its lines, both in one view |
| Enlarged text | the proof grows to 36 px, and wraps into more lines | "no claim is bigger" holds if the claim grows less; "as tall as" is lost, even side by side | the foundations show the claim that grows and the one that stays, and the user chooses; nothing is lost in either |

- Alternative it beat, as the one line of this work: "Quiet until proven", for the page with no result. A stranger could repeat it, no other system could say it, and it tells whoever makes a page what to do with most of them. It loses as the line of everything, because in Brand the name opens large with no proof, at its fixed step (ADR 0032), and because it would be a third line beside two that are signed. It stays as the name of principle 1.

## Principles of the product

The five of ADR 0030 stand. These five settle the disputes of the foundations.

1. **Quiet until proven: a calm page over a page with something large.** Settles: a guide, a README or a decision whose author wants a strong opening. With no result there is no claim: a slogan, a title or a count of files never takes that role. It costs pages that impress less at first sight.
2. **The rule over the picture.** Settles: the phone, enlarged text, A4, a claim with more lines than it needs. "Never taller than its proof" holds everywhere; "exactly as tall" only side by side, at the default size of text. It costs the sight of the equal height on a phone, which is what made the route recognisable.
3. **One size for a role over a size for each taste.** Settles: "the same title, a little larger". There is no small, medium and large: a text that needs another size is another role, or the role is wrong. It costs a second request to the system each time a role is missing.
4. **Words fixed before the size over words bent to it.** Settles: a line added to grow a claim, a unit dropped to fit. The copy is written first, from the facts of its source, and there words are cut or moved, as principle 1 of ADR 0030 asks. Then it is fixed, and the setting changes no word of it. When it does not fit, the form changes: a table turns, a command wraps or scrolls inside its own box. It costs a second form for each thing that may not fit.
5. **A check that refuses over a guide that explains.** Settles: where the effort goes. A claim without its proof, a size outside the roles or a text under its minimum is refused by a check; the guide holds only what an eye must judge. It costs rules that are blunt: what a check cannot see, such as whether a proof really proves, stays with the person.

## Accessibility target

Unchanged but for the line height of titles (the user decided, "To decide", 1): WCAG 3, Editor's Draft of 9 December 2026; APCA 0.1.9; ARC Gold, Public Beta Draft of 12 March 2023; the sizes and values of ADR 0031. The licence of `apca-w3` was settled by the user (ADR 0006). What the foundations must know:

- **Line height.** 1.5 or more from three lines on, in running text. A title or a label may be tighter, while no letters touch. The type brief says so; ADR 0031, written from it, had left the exception out, and the audit of the route failed its own title for it, three lines at 1.2 on 320 px. WCAG 2.2, 1.4.8, the source of the number, asks it "within paragraphs".
- **Space between paragraphs.** The user decided on 2026-12-23, in the work on space and shape (branch `worktree-space-and-shape`, not merged yet; its ADR "Armorer's targets are at least 44 by 44 px, and the space between paragraphs is measured as W3C does", which wins on a line of ADR 0031), that it is measured as W3C explains it: from top to top, 250% of the font's own single line. For 18 on 28 that is a gap of 26.5 px in Inter and 38.8 in Literata. The route has 18: the foundations correct it.
- **Targets** of 44 px at least, links in a sentence exempt (the same decision). A list of 18 on 28 must leave room for them.
- **Small text needs weight.** The work on contrast (branch `worktree-contrast`, not merged yet) measured the signed colours: at 16 px and weight 500, which need Lc 75, the words of the three states (70.8 to 72.0) and the label of a pressed destructive action (73.8) fail, and hold at 600; at 12 px the primary ink holds from 600, the secondary at 700 only. This does not change ADR 0031, which says "500 or more": the colour decides how much more.
- **Text to 200%.** WCAG 3 asks at least 200% of the default size of the platform. A claim of 59 px is past it already, so it may stay while the text grows, if nothing is lost.
- **Every pair is measured again** at each size and weight the foundations set, and each family passes ARC's Font Weight Test before its first use (ADR 0031).

## Success criteria

The ten of the type brief stand, each at `/direzione-critica` and at the sign-off of `/sistema-progetta`. These are added, at the same two moments unless said.

1. **No size is chosen**: in the source of every render, sizes, line heights, weights and letter spacings written outside a role: 0. Sizes for one role in one medium and one context: 1; for the claim, the three of ADR 0032, by the lines of its proof.
2. **No new rule for a new story**: the network benchmark and `CONTRIBUTING.md`, set at 1440, 390 and 320 px, in light and dark, with the roles made for the boot benchmark. Each role added is named with the text that forced it; more than two, and the list goes back to the user before the sign-off.
3. **The quiet page is finished**: `CONTRIBUTING.md` has no claim. A visual critic with an empty context, shown its render alone beside the prose references below, names the title as the first thing seen, and lists nothing large as missing.
4. **Only a result rises**: each claim in each render has a value with its unit, and its proof says what was measured, on which sample, in which conditions and with which limits, the method in view or one link away. Claims without: 0. Lines of a proof that say none of these: 0. Once the tokens are built, a check refuses a claim with no proof.
5. **Never bigger**: in every render the height of the claim, from its capitals to its base, is at most that of its proof. At the default size of text, side by side, the two differ by at most 1 px. At 390 × 844 and 320 × 640 a claim and its whole proof fit in one view; at 390 × 844 the value it is compared with fits too, with its own proof.
6. **The words come first**: the copy of each test page is fixed before its first render and kept beside it, each fact with the line of the source that holds it. The text read from the render equals the copy, word for word. Facts with no source: 0. Lines added after the first render: 0, or named with their reason.
7. **Nothing lost when the reader changes the text**: at 200%, with the reader's own spacing, and at 320 px: no text cut, no overlap, no scroll of the whole page to the side, and the claim is still at most as tall as its proof. The one view of criterion 5 is asked at the default size only.
8. **Nothing lost without the script**: with scripts off, and in the PDF, every text is there at its role, and the claim is still at most as tall as its proof. Reason: the script of the route counts the lines as the browser wraps them.
9. **Figures line up**: in each column of numbers the digits have one width, at each weight used in that column.
10. **Nothing without a use**: each role, size and weight appears in at least one of the test pages of "Mandatories". The sizes of ADR 0031 and ADR 0032 all have a role (ADR 0093): one that no test page shows is brought to the user, never dropped in silence.
11. **What does not fit is seen**: the table of three columns of `CONTRIBUTING.md` that asks 833 px, at 1440 and 390 px; a table of five columns and a command wider than its column, at 390 px; each in the form chosen and in the runner-up.
12. Later, on the first ten pages made: sizes written by hand, words changed to fit, pages with a claim and without. By `/ricerca-analizza`.

## Level references

In `~/.local/share/armorer/references/` (the user decided), each with its origin, date and SHA-256. The table of the type brief stands. Its empty cells were filled by the user on 2026-12-23, in the work on the level references (branch `worktree-level-references`, not merged yet): A4, good, `type-resolution-page`; cover, excellent, `type-cover-vercel-kernel`; deck, good, `type-deck-evans`; deck, excellent, `type-deck-figma` for its proof and `type-deck-appleton` for its composition. All were looked at again for this brief.

Two media are new, since the route is silent on both (the user decided, "To decide", 2). All seen on 2026-12-23, in Chromium 159.

| Medium | Ordinary | Good | Excellent | Where the jump lies |
| --- | --- | --- | --- | --- |
| A page of prose, 1440 px | `form-page-rust`: text at 16 px, code at 14, captions at 12.8; a menu that weighs as much as the text | `form-page-tuftecss`: 21 on 30, a calm column, a title of 48; its notes at 16.5 and its code at 13.5 | `form-page-butterick`: the largest text is 1.25 of the running text; the name of the rule and its value stand left of the axis, beside the lines that explain them; notes at 0.91. Its hyphenation, its small capitals and its pale notes are not taken | from a page of parts, to a calm column with an empty side, to a page where the side works and nothing needs to be large |
| A page on a phone, 390 px | `type-phone-cloudflare`: title, faces, tags and a picture fill the view; the text is not in it | `type-phone-webdev`: the result is the title, and its method and its figures are the five lines under it; the sample is missing, and the title is taller than its proof | `type-phone-butterick`: what stood beside now stands above, in order, and the page loses nothing. Nothing rises, though: as in the decks, no page seen has both | from a view with no proof, to a result with its proof under it, to a page recomposed and not folded |

## Mandatories

- What is supported: the list of `.ai-docs/topics/design.md`, unchanged.
- The four families in their roles, the colour foundations, the violet node, no type from Main (ADR 0018, 0029, 0030, 0032).
- Claims: 2, 3 or 4 lines; 59, 99 and 139 px over text of 18 on 28, in Barlow 500, until the foundations round or correct them on a render (ADR 0032).
- Names and tasks take a fixed step (ADR 0032). They are not claims: no node, and never the word "claim" in a token.
- The names: known ones for common text, plus claim and proof (ADR 0093).
- Tokens in DTCG 2025.10, whose `typography` type takes family, size, weight, letter spacing and line height only: figures, slashed zero and the trim of the line box are kept beside it.
- The test pages, one or more for each medium and context. The network benchmark (its text of today, and the newest entry of its history) and `CONTRIBUTING.md` (the user decided), as the files stand at one commit that the report names; and the pages of the route on the same content (`source/kit/KIT.md` there): the boot benchmark, the choice of a run in Product, Brand, the CV, the slide and the cover.
- The copy of a page is written by whoever makes it, before the setting (principle 4).
- Desk research only: no study with people.

## Deliverables and sign-offs

1. This brief, signed by the user.
2. `/sistema-progetta`: the type foundations. The list of roles, each with its step in each medium and context; line height, weight, tracking and figures of each; the page of prose; the phone; enlarged text; the space that belongs to text (between paragraphs, between a claim and its proof); the matrix of colours at each size and weight. Shown on the test pages of "Mandatories". Two choices of the user are asked on renders: the claim that grows with enlarged text or the one that stays, which the research left open; and the forms of criterion 11. Signed: ADR.
3. `/direzione-critica` at the full level on them, before any build.
4. The fonts, in an increment of their own (ADR 0028), then the tokens and their checks, by `/progetta` and `/implementa`.

`/direzione-esplora` is skipped: its question, which form the type takes, is answered by ADR 0032.

## Non-goals

- The brief and the route of the type, the families, the colours: signed.
- The shell of monadOS and any one application (the user decided).
- The system of space, density, grid and corners: it has its own research and will have its own brief. Here only the space that belongs to text.
- Components: a table and a block of code are shown as text that must fit, not designed as components.
- A guide for outsiders: the makers are the owner and Claude.
- New texts: the copy of a test page says only what its source holds. A case of the portfolio waits for its text.
- Diagrams: `CONTRIBUTING.md` has two, 437 words of their source. The trial leaves them out and says so where they stood; the labels of a diagram are text under ADR 0031 when their work comes.
- Ligatures of code, other scripts, a compact density.

## To decide

Asked on 2026-12-23, after the critique.

| # | Question | Recommendation | Answer of the user |
| --- | --- | --- | --- |
| 1 | May a title of three lines or more be tighter than 1.5? ADR 0031 says no exception, the type brief says yes | Yes, while no letters touch: the source of the number speaks of paragraphs | Yes. A new ADR wins on that line of ADR 0031 |
| 2 | The level references of a page of prose and of a page on a phone | The two rows of "Level references" | All six |
| 3 | A line changed in the bar of `/strategia-definisci`: "One contract: the idea, each principle and each success criterion are checked against each other, the decisions in force, the answers of the user, the accessibility target and the mandatories before the critic; a form the target forbids is not asked." It would have caught findings 2, 3, 4 and 7 | Add it | Added |
| 4 | A line added to the same bar: "Tried on its material: each success criterion is read against the real text, page or product it names before the critic, so that none asks what that material cannot give." It would have caught findings 1, 8 and 9 | Add it | Added |
| 5 | The sign-off of this brief | Sign | Signed on 2026-12-23 |

## Independent critique

- Level: normal, because a brief is built on by every later skill and changes no shipped platform.
- Critic: `.claude/agents/critic.md`.
- Count: 15 findings: 15 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 201,801 tokens, 3 minutes.
- The brief and the reply, word for word: `.ai-docs/reports/briefs/2026-12-23-type-foundations/critique.md`. The critic read a draft whose proposition was "say what a text is, and its size is decided", and whose insight was presented as seen once.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted, important: the copy is written first, from the facts of its source, then fixed; criterion 6 compares the render with the copy, and the copy with its source | `boot.md` has a table and "Samples: 3 boots."; `network.md` has its samples in two lines | `bar:` "Tried on its material", in `.claude/skills/strategia-definisci/SKILL.md`: answer 4 of "To decide" |
| 2 | Accepted, important: words are cut or moved while the copy is written, never by the setting | principle 1 of the type brief: "When room is short, words are cut or moved, never shrunk" | `bar:` "One contract", in the same file: answer 3 of "To decide" |
| 3 | Accepted, important: the 1 px holds at the default size of text; the user chooses on renders whether the claim grows | the research, "Open questions", first item | `bar:` the same line, "One contract" |
| 4 | Accepted, important: a role takes one step in each medium and context, set by the system; two sizes in one page are two roles | `source/C/audit.txt` of the route: Brand at 139 and 59 px in one page | `bar:` the same line, "One contract" |
| 5 | Accepted, important: the insight is marked assumed, the case is a hint, and the fault is given to the rule | finding 5 of the route: "Size follows caption length, not importance"; `KIT.md`, section 3, gives the chosen run its result | `held:` `.claude/skills/strategia-definisci/SKILL.md`, "Evidence before opinion" |
| 6 | Accepted, important: the proposition says what only Armorer can say, and one rule scores every system | the table of the draft gave "by role" two verdicts | `held:` `.ai-docs/principles.md`, principle 20 |
| 7 | Accepted, important: the test pages are listed for each medium and context, and a size with no use goes to the user. The question on 12 and 16 px is gone: ADR 0031 says "500 or more", and the contrast decides the rest | ADR 0093, driver 3 | `bar:` the same line, "One contract" |
| 8 | Accepted, important: the counts split today from the history; the widest table is the test of criterion 11 | `source/texts.py`, run again: 833 px for "CI job, Run, Usual fix"; 26 of 31 tables of five columns are in a history | `bar:` the same line, "Tried on its material" |
| 9 | Accepted, important: the diagrams are a non-goal, and the trial says where they stood | two `mermaid` blocks of `CONTRIBUTING.md`, 78 and 359 words | `bar:` the same line, "Tried on its material" |
| 10 | Accepted: more than two added roles send the list back to the user | the draft accepted any number | |
| 11 | Accepted: "unchanged but for", the other ADR named by its title, and ADR 0095 written | the register of `worktree-space-and-shape` | |
| 12 | Accepted: conditions and limits are in criterion 4, and the compared value in criterion 5 | ADR 0032, "Consequences" | |
| 13 | Accepted: "a measured result", with the eight other quantities, and the text before a first heading is counted | `source/texts.py`, run again: 0 of 64 sections | |
| 14 | Accepted: the sample is named as missing | `type-phone-webdev-2026-12-23.png` | |
| 15 | Accepted: "in its repository" | the 12 files of `source/texts.json` | |

The runner-up of the critic, "Quiet until proven", is now the name of principle 1.

### Rebuttal

- None: no finding was rejected.

## Sources

- Personal Brand → Main, read through the Figma MCP on 2026-12-23: Strategic Foundations `596:198`, Visual Alignment `596:3077`, Color Specification `579:1150`, `707:37`, `707:79`.
- `.ai-docs/reports/research/2026-12-23-landscape-type-foundations.md`; `.ai-docs/reports/briefs/2026-12-23-type-language.md`; `.ai-docs/reports/directions/2026-12-23-type-language.md` with its renders and `source/C/`; ADR 0004, 0006, 0009, 0018, 0028 to 0032, 0093.
- The Markdown files of the repository at `5c731e42`, counted with `python3 -I source/texts.py <repository> <fonts> <output>` of the folder of this report; fontTools 4.61.1, with Barlow 1.408 and Inter 4.001 from `google/fonts` at `ba5b6e57f9ba`.
- On branches of the same repository, not merged on 2026-12-23: `worktree-space-and-shape` at `5d98140`, `worktree-level-references` at `d623ee5`, `worktree-contrast` at `088fc6c`.
- WCAG 2.2, 1.4.8, W3C Recommendation, `https://www.w3.org/TR/WCAG22/`: "Line spacing (leading) is at least space-and-a-half within paragraphs".
- `https://practicaltypography.com/line-spacing.html`, `https://edwardtufte.github.io/tufte-css/`, `https://doc.rust-lang.org/book/ch04-01-what-is-ownership.html`, `https://web.dev/case-studies/vodafone`, `https://blog.cloudflare.com/20-percent-internet-upgrade/`, `https://danluu.com/input-lag/`, and six more at 390 px that were not chosen; their computed sizes read in Chromium 159.0.8154.58.
- Not verified: the renders of the route in Brand and on the cover, which hold the owner's artwork and stay outside the repository, were not looked at; whether the insight on makers holds beyond the one case.
