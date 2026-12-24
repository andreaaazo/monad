<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Crit of the motion foundations, 2026-12-24

- Skill: /direzione-critica
- Commit: `79d6502`, in the worktree `.claude/worktrees/motion-landscape`.
- The work: `.ai-docs/reports/systems/2026-12-24-motion-foundations.md`, with ADRs 0040 to 0042.
- Parts: the folder beside this report holds the renders, `critique.md` with the briefs and the replies word for word, and `source/`, which makes the renders and the proofs again.

## Verdict

- **Ready with fixes.** No blocking finding stands. Ten important ones do, each with its fix; the two that needed a choice have the user's answer.
- The idea holds where something arrives, and fails where something leaves. The values are right; two of the checks that claimed to prove them could not have failed.
- Level: full, because the work publishes tokens, a choice and a colour role. First crit of this work.

## First look

Written before the rationale was opened again. The lead of this crit also designed the work, in the same session, so this look is not fresh: that of critic A counts for more.

- Lead: something here has just changed, and this is where; the page itself holds still. It speaks to a reader who works in a list or reads a proof, and wants no show. What makes it different is three hairlines that close on an edge, in place of a fade or a shadow; the triple edge of the dialog is what a stranger would remember. What the look did not find is the meaning of the three level lines of a removal: they are a menu icon.
- Critic A, with an empty context: "this is the thing that changed"; for people who work in a dense list; different because "the content never moves, only a contour of three lines. In the removal, though, those lines look like a menu icon."

## Against the references

- **A change in an interface.** Above the ordinary one, Material's dialog, an empty shape at 50 ms: here the words are whole in all six moments of `act-dialog.png`. Level with the good ones, and with a sign of its own, which Radix and Vaul do not have. Below that level in the removal, whose sign belongs to everyone.
- **A moment of the brand.** The words are there from the first frame, as in Arc's page and not in those of GitHub and Linear. The end is not at Arc's level: the last quarter swaps one picture for another (finding 14). It is blocked until a calmer picture exists, so nothing rests on it.
- No excellent reference exists for a change in an interface, so "excellent" cannot be claimed there.

## Creative rubric

| Criterion | Judgment, at a place |
| --- | --- |
| Idea | Strong on arrival (`act-choose.png`, 0 to 28%): the gaps close on the row. Weak on leaving (`act-remove.png`), and at rest, where the gaps are 5 and 4 px and read as a frame (`rest-trials.png`, first row). |
| Distinctiveness | The dialog could not be taken for another's. The removal could be anybody's menu. |
| Specificity | The lines come from the relief of the artwork, and the still dialog keeps them. |
| Fit | Right for lists and proofs. The Evidence note fades three lines in place and moves nothing (`act-note-evidence.png`). |
| Simplicity | Three times, two curves, one gesture; a menu rightly gets none. In a choice the node, the raised ground and the lines say one thing three times (`act-choose.png`, 0%). |
| Coherence | Ink passes, blue stays: one rule in light, dark and forced colours. |
| Craft | The lines land with 1 px of air from the warning icon, and double the focus ring (`act-fail.png`, `act-restore.png`, 50%). |

## System rubric

| Row | Verdict | Proof |
| --- | --- | --- |
| Fidelity | FAIL | the words of `rest.1` do not match its drawing (finding 9); distances written by hand in the trial (17) |
| Completeness | FAIL | the signature has no still behaviour of its own (8); no removal drawn on a phone (2) |
| Generativity | PASS, on one page | the form of `new-screen.png` needed no new value |
| Accessibility | FAIL on its proof | no value seen to be wrong: 600 values against a table written by hand, 0 faults (`source/literal.mjs`). But a setting that changes is not followed (4), and "no travel" was never tested (5) |
| Behaviour | FAIL | finding 4. NOT SEEN: a real phone, a screen above 60 Hz, a margin under 11 px |
| Words | FAIL | `motion.arrive` promises a fade that nothing draws (3); one description false (9) |

## Findings

L is the lead, A the visual critic, B the system critic, each with the number of its own list.

| # | Finding | Gravity | Kind | Seen in | Evidence | Fix, its cost to the character, and how it will be seen | Who |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | **The removal reads as a menu icon, beside the wrong row.** Three short level lines, one under the other, next to "Disks", the row that stayed. The same sign stands under the plus when a Brand note closes. | important | concept | `act-remove.png` and `act-note-brand-close.png`, 0 to 14% | lines 28 px wide, 8, 17 and 28 px under the seam; both the lead and critic A saw a menu, apart | Lines as wide as the list, in the empty space under the seam (the user decided). Drawn in `removal-trials.png`: it reads as a gap that shuts. More ink for 160 ms, and the same gesture. Seen: the strip again, and the note, with a critic who is told nothing | L, A2 |
| 2 | **On a phone nobody sees the removal.** The button is under the list, so the lines close more than 500 px above the window. | important | composition | `removal-phone.png` | lines at −533 to −513 px in a window of 844; −793 to −773 in one of 640 (`source/out/proofs.txt`) | Out of the window, no lines; the words name the place, and offer a way to it. No cost. Seen: a removal at 390 px, and with text at 200% | A1 |
| 3 | **With less motion, what is added, chosen, restored or removed has no mark, and the token says it has.** `motion.arrive` promises "100 ms, a fade"; no line reads it. For a row added or removed, its place in the list is lost. | important | concept | third column of `act-remove.png`, `act-restore.png`, `act-choose.png`, `act-fail.png` | 0 animations in 9 of 12 acts (`check-reduced.txt` of the work); the first frame is the last one | A cut, the words name the place, and `arrive` is 0 ms in *still* (the user decided). Fade and movement are then apart, as ADR 0036 asked. No cost. Seen: the messages in the renders; the table of the values | L, A3, B6 |
| 4 | **The setting is not followed while something moves.** Asked for less motion during the signature, the page plays on. | important | execution | the opening page, `source/setting.mjs` | 1300 ms after the setting the lines are still drawn, while the token already reads 0 ms. The brief: "followed as soon as it changes" | A rule: the setting takes what runs to its last frame. No cost. Seen: a test that turns it on during an act and during the signature, in increments 4 and 5 | L, B5 |
| 5 | **The check of "no travel with less motion" cannot see a line move.** It follows the words, and here no word ever moves. | important | execution | `check` of the kit | with the still starts set to 8, 17 and 28 px: 3 animations, `"faults":0` | Compare the boxes of the lines between frames. Seen: the check fails on that copy | L, B1 |
| 6 | **The 156 combinations compare the tokens with themselves.** The expected values come from the program that writes the CSS. | important | execution | `combos.mjs` of the work | on the same broken copy: 9,672 values, 0 faults; the table written by hand finds 48 | A signed table written by hand, the relation "start = rest" for *still*, and a theme inside a page among the cases. Seen: both fail on that copy | L, B2 |
| 7 | **"The data alone carries the dose" is false.** One rule in the code does it too: where the start is the rest, a line that passes is not drawn. | important | concept | `source/no-rule.patch` | without the rule, with less motion, the lines go from 62, 58 and 53 px to the edge | Say "the data and one rule", and give each platform a test of that rule. ADR 0041 now says so. Seen: the test fails without the rule | B3 |
| 8 | **The signature breaks on its own still tokens.** With a total of 0 ms it divides by zero; the page works because the code asks for the setting, which the report says it never does. | important | execution | the opening page with less motion | "The provided double value is non-finite" (`source/out/proofs.txt`) | State it: a total of 0 is the last frame. Seen: a test in increment 5 | B4 |
| 9 | **The distances are not measured from one point.** "With one pixel of the page between", says `rest.1`; beside an answer there is none, and round a dialog the first line is its border. | important | execution | `at-rest.png` of the work | answer at 642, its lines at 641, 637 and 632; dialog at 456, its lines at 456, 452 and 447 | One measure, from the edge to a named side of the line; the words corrected; a test on the boxes. No cost: the drawing stays as signed, but for finding 11 | B7 |
| 10 | **Increment 5 does not name all it touches.** It leaves out the still signature, the curve `gather`, the list of Brand in the resolver, the signed table and the changelog. | important | execution | the report, "Plan" | without the still part, less motion would leave the 2600 ms of Brand in force (read from the files, not run) | List the files, and test that case | B8 |
| 11 | At rest the gaps are 5 and 4 px, so the lines read as a frame and not as gaps that narrow. | minor | composition | `rest-trials.png` | pixels at 207, 212 and 216 in `at-rest.png` | Rest at 1, 4 and 10 px (the user decided). It adds to the character. Seen: the same comparison at scale 1 | A4 |
| 12 | The lines land on what they mark: 1 px from the warning icon, against the ink ring of a restored row. From about 100 ms they are one bar, which goes in one frame. | minor | execution | `act-fail.png`, `act-restore.png`, 50% | the bar takes 109 to 111 px, the icon starts at 113 | At least 4 px between the edge and the first glyph; on a row with the focus, the lines end 2 px outside the ring. The 240 ms are the user's decision, and stay | L, A5 |
| 13 | At 200% on a phone, the dialog opens on its buttons, its question out of sight. | minor | composition | `at-rest-narrow.png` of the work, third panel | 764 px seen of 1212 | An open point of the author already, for who designs the dialog: focus on the title, or start at the top | L, A7 |
| 14 | The signature ends with a swap, not with the lines arriving. | minor | execution | the opening page, 75 to 100%, kept out of the repository | the last quarter changes as much as the second one: 0.0068 against 0.0072 of mean difference; the third, 0.0036 | With the calmer picture: line data that hold the light of the final artwork | A6 |
| 15 | Increment 2 holds two steps: the motion tokens, and the colour role. | minor | execution | the report, "Plan" | neither needs the other | Split them; the colour can go first | B9 |
| 16 | On a phone the starts are not 4, 9 and 14 px, but 4.5, 9 and 15 at scale 2. | minor | execution | the report, `motion.md` | `source/out/proofs.txt` | Corrected in `motion.md` in this run | B10 |
| 17 | Some distances of the trial are written by hand, and the rule "no lines under 11 px" is only words: with 4 or 8 px of room it still draws three. | minor | execution | `motion.js` and `route.css` of the work | critic B's probe | Derive them from `rest.3` and the width; draw that case | L, B11 |
| 18 | Text left behind: the trial's resolver still says "Armorer colour"; `design.md` kept Flux Blue to rules and grids; two tests to widen are not in the list, `TestChangelogNamesTheRoles` and `TestDescriptionsNameRolesThatExist`. | minor | execution | the files named | read | `design.md` corrected in this run; the rest with increments 1 and 2 | L, B12 |
| 19 | The start is "one line of the text away", but it stays 28 px when the text doubles. | minor | execution | the words of `start.3` | 28 px at every text size | Say "at the reading size", and do not promise more | L |
| 20 | In a choice, node, ground and lines say one thing three times. | preference | composition | `act-choose.png`, 0% | seen | None asked: the route is the user's | L |

To decide, with the answer of the user on 2026-12-24:

| Question | Recommended | Answer |
| --- | --- | --- |
| How does a removal look? (finding 1) | lines as wide as the list | "Larghe quanto la lista" |
| With less motion, what tells where? (finding 3) | a cut, and words that say where | "Taglio, e le parole dicono dove" |
| Where do the lines rest? (finding 11) | 1, 4 and 10 px | "1, 4 e 10 px" |
| Proposal: a line in "Role and bar" of `/sistema-progetta` (findings 5 and 6) | add it | "Aggiungila" |

The line, as added: "Each check it reports has been seen to fail: run on a copy with the very fault it guards against seeded in, its expected values written apart from the code that makes the output; the report names the fault." The class had come up before, as finding 3 of `2026-12-21-design-systems-colour-foundations-3.md`, where it was taken for a fact of that work alone.

## Character

What must survive the fixes, named by both the lead and critic A:

- the words are whole and still from the first frame, and only thin lines move beside them;
- the gaps narrow toward the thing that changed;
- a dialog is raised by its three edges, with no shadow;
- ink for the line that passes, blue for the one that stays;
- most of the page never moves, and a menu gets nothing.

## Independent critique

- Level: full, because the work publishes tokens, a choice and a colour role (`.ai-docs/critique.md`, "The level of a run").
- Critic A: `.claude/agents/critic-visivo.md`, what is seen. Critic B: `.claude/agents/critic.md`, the tokens, the proofs and the plan.
- Count A: 7 findings: 7 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 191,093 tokens, 5 minutes.
- Count B: 12 findings: 12 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 179,429 tokens, 6 minutes.
- Briefs and replies: `2026-12-24-design-systems-motion-foundations/critique.md`.
- Nothing rejected is a weak sign, since the lead is the author: each acceptance rests on evidence run again, named below.

### Verdicts

| # | Verdict | Evidence, run again by the lead | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted, important | `source/removal-phone.mjs`: the same tops, −533 to −513 | held: `.claude/skills/revisiona/checklist.md`, "What is seen", on combinations: the acts were shown on a phone but for this one |
| A2 | Accepted, important | the strip looked at again; 84 pixels differ, against 345 for a choice; its fix drawn in `removal-trials.png` | held: `.ai-docs/reports/briefs/2026-12-23-motion-language.md`, criterion 3: a critic names what changes from one frame. It was not run on the removal |
| A3 | Accepted, important; the choice was the user's | reduced against final frame: equal, but for 40 pixels one level apart in the failure | held: `.ai-docs/decisions/0036-the-motion-language-is-one-set-dosed-by-context-and-less-motion-leaves-a-short-fade.md`, "Consequences" |
| A4 | Accepted, minor; the choice was the user's | pixels at 207, 212, 216 | — |
| A5 | Accepted, minor | the bar at 109 to 111 px, the icon from 113; one pixel of air | — |
| A6 | Accepted, minor | the three differences come out the same | — |
| A7 | Accepted, minor | `double.txt` of the work; already an open point | — |
| B1 | Accepted, important | the lead had it too, on a copy of its own; again in `source/out/proofs.txt` | bar: the line above, added to `/sistema-progetta` |
| B2 | Accepted, important | the same | bar: the same line |
| B3 | Accepted, important | `source/no-rule.patch`, then `travel.mjs`: the lines move | work: a claim wider than its rule |
| B4 | Accepted, important | `source/probe.mjs`: the same error | work: a total of 0 was never tried |
| B5 | Accepted, important | `source/setting.mjs`; the lead had it too | held: `.ai-docs/reports/briefs/2026-12-23-motion-language.md`, "Accessibility target" |
| B6 | Accepted, important, with A3 | no still branch of `motion.js` reads `arrive` | held: the same ADR 0036 |
| B7 | Accepted, important | `source/probe.mjs`: the same boxes | work: words written before the drawing was measured |
| B8 | Accepted, important | the files of the trial against row 5 of the plan | held: `.claude/skills/sistema-progetta/SKILL.md`, "each with the files it touches" |
| B9 to B12 | Accepted, minor | the plan; the probe, 4.5, 9 and 15; the files named | — |

### Rebuttal

None: no finding was rejected.

## Sources

- The report of the foundations, with its folder; ADRs 0036 to 0042; the brief and the routes of the motion, both of 2026-12-23.
- `.ai-docs/crit.md`, `craft.md`, `agency.md`, `principles.md` and the checklist of `/revisiona`, at `79d6502`.
- The level references of "A change in an interface" and "A moment of the brand", named in `.ai-docs/topics/design/motion.md`, seen as images of 2026-12-23.
- Tools: Chromium 159.0.8154.58 driven by playwright-core 1.66.1, Node 22.22.1, for each frame; Pillow for the sheets; ImageMagick for the differences of finding 14.
- To make it again: `source/make.sh build <folder>`, then `acts`, `trials`, `proofs` and `sheets` with the same folder; `FONTS`, `ARTWORK` and `PLAYWRIGHT` as for the work. Each sheet came out the same, byte for byte, from an empty folder. They are at scale 1, but for `removal-phone.png` and `rest-trials.png`, at 2.

Not verified:

- The Figma file Main: its tools do not answer in this run. It was read on 2026-12-23, in the session that made this work.
- The motion at real speed, by anyone but the owner; a real phone; a screen above 60 Hz; a screen reader; browsers other than Chromium 159.
- Whether a person reads the wider removal as a gap that shuts: the lead and the user looked at stills.
- The frames of the signature, of finding 14, stay outside the repository, since they show the owner's artwork: `~/.local/share/armorer/crits/2026-12-24-motion-foundations/`, made by `node kit/tool.mjs signature <folder> --route F --at 0,0.1,0.25,0.5,0.75,1` in the folder `lab` of the build.
