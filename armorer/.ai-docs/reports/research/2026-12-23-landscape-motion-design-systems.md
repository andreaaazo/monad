<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Research of motion in design systems, 2026-12-23

- Skill: /ricerca-analizza
- Commit: `bf58af6` in the worktree `.claude/worktrees/motion-landscape`.
- It serves the next brief: the motion of Armorer's universal foundations. The monados shell and every single application are out (the user decided).

## Summary

- **The question:** which durations, curves and purposes do design systems give to motion, and what do they do when a reader asks for less of it? Landscape, normal level.
- **On purposes and curves the guides nearly agree.** Motion guides attention, shows what changed and answers an action. What enters slows down as it arrives; what leaves for good speeds up. On durations they agree only on small feedback, 200 ms or less; larger changes go from 115 to 500 ms.
- **On reduced motion they do not agree.** Apple, Material and Spectrum ask for a fade in place of movement; Atlassian, Cloudscape and Primer for no motion. With the setting on, five of ten dialogs appear at once, three do not change, one keeps the fade, and one keeps the movement by an oversight. Three contradict their own guide: Material, Primer and Spectrum.
- **The user's choices for the brief (ADR 0036):** one set dosed by context; a short fade when motion is reduced; no chart that moves between two states for now.

## Questions

| What must we learn? | What waits on it |
| --- | --- |
| What is motion for, and what is it refused for? | The purposes that the brief admits in Brand, Evidence and Product |
| How many durations does a system need, and which? | The scale of the foundations, and its limit |
| Which curves, chosen by what? Do springs replace them? | The kind of token, since the token format has no spring |
| What does a reader who asks for less motion get? | The reduced variant, which `.ai-docs/craft.md` asks for and does not define |
| Does moving data help a reader? | Whether Evidence may animate a chart |

## Method

- **Terms.** *Duration*: how long a change takes, in milliseconds (ms). *Curve*, or easing: how the change is spread over that time. *Ease-out* starts fast and slows down; *ease-in* starts slowly and speeds up; *ease-in-out* does both; *linear* is constant. Each is written as four numbers, a cubic Bézier. *Spring*: motion computed from stiffness and damping, with no fixed duration; it may *overshoot*, that is pass its end and come back. *Backdrop*: the veil behind a dialog. *Reduced motion*: a setting of the operating system, which a page reads as `prefers-reduced-motion`. *Token*: a named value of a design system.
- **Guidance.** The motion pages of nine public guides, named in "Sources": Ant Design, Apple, Atlassian, Carbon, Cloudscape, Fluent 2, GitLab Pajamas, Material 3, Spectrum 2. For Primer, the rules that its token package carries, part of them written for language models.
- **Values.** The general duration scale of twelve systems, extracted from their npm packages by `source/scales.py`.
- **What ships.** The dialog of ten systems, opened and closed on their own public pages in Chromium 159 at 1440 × 900, with the setting off and on, three times each, by `source/dialogs.mjs`. The dialog was chosen because all ten publish it live, and it enters, leaves and has a backdrop. Its duration is the one the page declares, delay included, to the nearest 5 ms; the time seen on screen, in `source/dialogs.json`, checks that the animation really runs to its end.
- **Standards, studies and Main.** Each read at its origin, at the version in "Sources"; Main through the Figma MCP. Tools: Chromium 159.0.8154.58 driven by `playwright-core` 1.66.1; `npm view` and `curl`, read only.
- **Limits.**
  - The systems were chosen by hand among those with public code and a public guide. They belong to large organisations, most of them American; small studios and editorial sites, nearer to a personal brand, are missing.
  - One component was measured, in its default example. A menu, a tooltip or a page may behave otherwise in the same system, and so may another version of the dialog.
  - Material's dialog comes from `@material/web`, "in maintenance mode pending new maintainers" by its README. It shows what ships, not where Material is going. Apple and the native side of Material are read, not measured.
  - No reader took part. Nothing here shows that a duration or a curve is better for people, only that it is common.
  - The studies on data are few, small and from 2002 to 2011; no search for newer ones was exhaustive.
  - Motion was seen in frames and measured in one browser on one machine, not judged by feel on other hardware.

## Evidence

### Main, the brand

Read on 2026-12-23. The first two are its rules on motion; `.ai-docs/topics/design.md` did not hold the first.

| Where | What it says |
| --- | --- |
| Principles, `596:861` | "Motion With Meaning": "Use motion to show a change, guide attention or explain how parts connect. The meaning should stay clear when motion stops." |
| Selected direction, `707:78` | "If the lines move, each fold should remain clear when paused." |
| What it refuses, `596:823` | "Decorative without conceptual or functional purpose"; "Technically complex only to create an impression" |
| Dials, `596:3077`, 1 to 7 | Static to Kinetic: 5 for the brand. Quiet to Energetic: Brand 5, Evidence 2, Product 3 |
| Color Specification, `579:1150` | Flux Blue expresses "controlled motion"; Signal Violet expresses "forward motion", and is used in "covers, motion, illustrations" |
| Motion behaviour, `618:1356` | A still poster: rows of arrows whose repeats close up toward one edge. It shows motion without moving |

### Purposes, in the words of each guide

From the pages read; "not named" means that none of them says it.

| Guide | Guide attention | Show a change or a relation | Answer an action | Character |
| --- | --- | --- | --- | --- |
| Ant Design | "attract users' attention" | "hierarchies and logical relationships" | "Provide feedbacks" | "Bring vividness" |
| Apple | not named | not named | "providing feedback and instruction" | "enriching the visual experience" |
| Atlassian | "guide attention" | "what changed, why it changed" | "provide feedback from an action" | "express brand" |
| Carbon | "draw users' attention" | not named | "Give feedback, such as hover states" | an expressive style, for "occasional, important moments" |
| Cloudscape | "draw a user's attention" | "changes from one state to another" | "understand the consequences of their actions" | "Delightful" |
| Fluent | "direct people's attention" | "relationships and transitions to help people recognize changes" | not named | "humanity and delight" |
| GitLab | "Highlight important content" | "relationships, changes, or transitions" | "Confirm a user interaction" | "Build emotional bonds" |
| Material | "focus attention on what's new" | "a coherent spatial model" | not named | "more alive, fluid, and natural" |
| Spectrum | "directs attention" | "reveals relationships, communicates changes" | "gives feedback" | "branded or illustrative moments" |
| Count of nine | 8 | 7 | 7 | 9 |

### Durations, from the packages

![The duration scale of twelve systems](2026-12-23-landscape-motion-design-systems/scales.png)

| System | Package | Steps, ms |
| --- | --- | --- |
| Ant Design | `antd` 6.7.4 | 100, 200, 300 |
| Atlassian | `@atlaskit/tokens` 20.17.0 | 0, 50, 100, 150, 200, 250, 400, 600 |
| Carbon | `@carbon/motion` 11.59.0 | 70, 110, 150, 240, 400, 700 |
| Cloudscape | `@cloudscape-design/design-tokens` 3.0.121 | 115, 165, 250 |
| EUI | `@elastic/eui-theme-borealis` 8.5.0 | 90, 150, 250, 350, 500 |
| Fluent | `@fluentui/tokens` 1.0.0-alpha.25 | 50, 100, 150, 200, 250, 300, 400, 500 |
| GitLab | `@gitlab/ui` 147.1.1 | 100, 200, 400 |
| Material | `@material/web` 2.5.0 | 16 steps, 50 to 1000 |
| Polaris | `@shopify/polaris-tokens` 9.4.2 | 0 to 500 by 50, and 5000 |
| Primer | `@primer/primitives` 11.10.1 | 0, 50, then 100 to 1000 by 100 |
| Salesforce | `@salesforce-ux/design-system` 2.264.3 | 0, 50, 100, 200, 400; a pause of 3200 is left out |
| Tailwind | `tailwindcss` 4.3.5 | 150, one default |

`govuk-frontend` 6.6.0 ships none: its compiled CSS holds no transition, no animation and no rule for reduced motion.

### Durations, from the guidance

| Use | What the guides give |
| --- | --- |
| Hover, press | Atlassian 50 to 150 ms; Spectrum 0 to 160; Carbon 90 to 120; GitLab 100 to 200 |
| Something enters or moves | Atlassian 150 to 400 ms; Spectrum 160 to 220 near the pointer, 220 to 500 for a dialog or a panel; Primer 300; Material 400 to enter and 500 on screen, or 250 and 300 in its set for small changes; GitLab 500 for "Action feedback", 600 for changes of position |
| It leaves | shorter than it came: Ant Design, Atlassian, Material, Primer, Spectrum |
| The limit | Primer: "NEVER exceed 500ms for UI interactions"; Spectrum: "Keep UI motion at or under 500ms" |
| What makes it longer | size and distance: Atlassian, Carbon, Fluent, GitLab, Spectrum |
| What makes it shorter | how often it is met: Atlassian ("dozens of times a day, keep it under 150ms"), Spectrum; Apple asks to "avoid adding motion to UI interactions that occur frequently" |

### Curves, from the guidance

| What the element does | Curve | Guides that say so |
| --- | --- | --- |
| It enters | ease-out | Atlassian, Carbon, Material, Primer, Spectrum |
| It leaves for good | ease-in | Atlassian, Carbon, Material, Spectrum. Primer contradicts itself: its `exit` token accelerates, "Element accelerates away", and its rule for language models says "Prefer ease-out for most exit animations" |
| It leaves and stays near, as a side panel | it slows at the end | Carbon, Material, Spectrum |
| It moves or changes on screen | ease-in-out | Atlassian, Carbon, Material, Primer, Spectrum |

Atlassian adds that at the scale of a hover "easing differences are subtle but still matter".

### The dialogs, as they ship

![How long each dialog moves and fades](2026-12-23-landscape-motion-design-systems/dialogs.png)

GitLab declares 300 ms of movement on closing, and removes the dialog when its fade ends, at 150.

![The curve of each dialog](2026-12-23-landscape-motion-design-systems/curves.png)

| System | What moves on opening | With the setting on |
| --- | --- | --- |
| Ant Design | scale from 20%, fade | nothing changes |
| Material | 50 px down, height from 35%, fade | nothing changes |
| Spectrum | 20 px up, fade, after the backdrop | nothing changes |
| Carbon | 24 px down, fade | opens with the movement and no fade; closes as before. In its stylesheet the rule for reduced motion covers the opacity and misses the container; in the newer version of the same file it covers both |
| Primer | scale from 50%, fade | the fade stays, the scale goes |
| Atlassian | scale from 95%, fade | at once |
| Cloudscape | scale from 95%, fade | at once |
| Fluent | scale from 85%, fade | at once: 1 ms |
| GitLab | 50 px down, fade | at once |
| Radix | 5 px up, scale from 97%, fade | at once |

What the four outcomes look like, drawn for this report on one dialog. Removing the movement or everything is what a guide asks for; "Fade removed" is Carbon's oversight, and "Nothing changes" the lack of an answer:

![Four outcomes of reduced motion](2026-12-23-landscape-motion-design-systems/reduced-models.png)

The frames of the ten dialogs and the pages of the guides show the work of others: they stay outside the repository, in `~/.local/share/armorer/references/`, as `motion-landscape-dialog-<system>-2026-12-23` and `motion-landscape-guide-<page>-2026-12-23`, each with its origin.

### Reduced motion, in the guidance

| Source | What it asks | What its dialog does |
| --- | --- | --- |
| Apple | "don't remove or modify all animations prematurely"; where motion carries a meaning, "a dissolve, highlight fade, or color shift" | not measured |
| Material | "Use subtle fades instead of intense sliding or scaling animations"; "Disable decorative effects like parallax or shape morphing" | nothing changes: contradicts it |
| Spectrum | "'Reduced motion' does not necessarily mean 'no motion.'"; "swap position, scaling, or rotation for a short opacity fade" | nothing changes: contradicts it |
| Primer | "MUST: Provide instant alternatives when motion is reduced" | keeps a fade of 200 ms: contradicts it |
| Atlassian | "Currently, when reduced motion is active, motion is off and instant" | at once |
| Cloudscape | use the setting "to disable motion"; in its tokens each duration has a second value, `disabled`, of 0 ms | at once |
| Fluent | "include a 'no motion' setting" | at once |
| GitLab | "respect the user's motion preferences" | at once |
| Carbon | "Make sure there is always a way to communicate similar messages statically" | keeps the movement |
| Ant Design | nothing in the page read | nothing changes |

Media Queries 5 defines the setting as the wish for an interface that "removes or replaces the types of motion-based animation that either trigger discomfort for those with vestibular motion sensitivity, or distraction for those with attention deficits".

### Standards

| Source | What it says | What it touches here |
| --- | --- | --- |
| WCAG 3, Editor's Draft of 2026-12-09, no visual motion, *developing* | no "pseudo-motion or visual motion lasting longer than 5 seconds", unless essential | any loop; an artwork that moves |
| The same, trigger warning, *developing* | a warning, and the same information without the trigger, when there is flashing, motion over 5 seconds or pseudo-motion | the brand's field of lines |
| The same, flashing, *developing* | flashes stay below the general and red thresholds | anything that blinks |
| The same, *pseudo-motion*, exploratory | "static content on the page that gives the user the perception or feeling of motion" | the brand's field of lines, also when still |
| The same, single flash, *exploratory* | no change of contrast over 4.5:1 on more than 30% of the viewport, unless a new view loads | a backdrop, a change of theme |
| DTCG Format 2025.10 | types `duration`, `cubicBezier` and `transition`; no spring, no `linear()` | the token source, ADR 0024 |

The engine refuses today, as `Unsupported`, every type but colour (`.ai-docs/code/internal/dtcg.md`): motion tokens need an increment of their own.

### Studies on moving data

| Study | Who and how long | What it found |
| --- | --- | --- |
| Heer and Robertson, 2007 | 24 people; transitions of 1.25 and 2 s between charts, all slow at both ends | animated transitions "can significantly improve graphical perception" against a cut. For estimating a change of value this held in scatter plots, grouped bars and donuts, not in stacked bars (p = 0.224) |
| Dragicevic and others, 2011 | 12 students; 1 s, clouds of points | slow at both ends was followed best. On generated data its error was 0.28, against 0.49 for constant speed; on real data 0.25 against 0.39, and there it did not differ from a curve adapted to the data (0.32) |
| Tversky and others, 2002 | a review | "Animations are often too complex or too fast to be accurately perceived" |

## Findings

Each has what was observed, then the reading of it.

1. **Purposes: Main's are the common ground, and it lacks one.** Observed: of nine guides, eight name guiding attention, seven showing a change or a relation, seven answering an action; all nine admit character in some form, and three of them keep it for rare moments (Carbon, Atlassian, Spectrum). Reading: the brief can stand on Main's three purposes and has to say whether the answer to an action, which Main does not name, is a fourth. Main refuses decoration, so character has to serve one of the purposes.
2. **Durations: agreement on what is small, none on what is large.** Observed: hover and press take 200 ms or less in the four guides that give a number. For what enters or moves the guides go from 150 to 600 ms. Eight of ten dialogs open in 115 to 300 ms, with a median of 250; Spectrum takes 410 and Material 500. Eleven of twelve scales have at least two steps from 100 to 250 ms; four hold steps from 600 to 1000 ms, and Polaris one of 5000. Reading: the short end can be taken from the category; the long end is a choice, and the smaller scales show that three steps can be published as a whole scale. How many Armorer needs is not answered here.
3. **Leaving is shorter than entering, in most.** Observed: five guides ask for it, and eight of ten dialogs do it; two of those, Cloudscape and Primer, close at once. Carbon and Fluent take the same time. Reading: the exit can be a rule on the entrance, not one more step to choose.
4. **Frequency shortens motion, and our standards do not say it.** Observed: Atlassian, Spectrum and Apple tie motion to how often a person meets it; `.ai-docs/craft.md` ties it only to distance and size. Reading: for a tool used all day, frequency is a question to ask before the duration.
5. **Curves: the guides agree by role, and what ships follows them on entering only.** Observed: four guides ask for an ease-in on what leaves for good, and three make the same exception for what stays near. Of ten dialogs, seven open with an ease-out and three with an ease-in-out. Of the eight that animate the closing, four speed up, three keep the curve of the opening (Spectrum against its own guide), one uses an ease-in-out. Reading: `.ai-docs/craft.md`, "leaving eases in", is confirmed by the guides, and lacks their exception.
6. **Springs divide the systems, and on the web they add little to a curve.** Observed: Material says that its physics system "is replacing the previous system based on easing and duration". It has an expressive scheme that overshoots and a standard one with "minimal bounce", "for utilitarian products"; it asks that common transitions "not use overt style effects like bouncy springs"; for the web it gives each spring as one cubic Bézier with one duration. Carbon refuses "easing curves that suggest bounce, stretch, or sudden stops"; Spectrum wants native springs to "settle without visible bounce"; EUI ships a curve that overshoots. The token format holds the web form of Material's springs, since y may pass 1, and not their stiffness and damping. Reading: on the web, where Armorer ships, a spring without bounce ends as a curve and a duration. What it adds is a gesture that can be interrupted halfway, and one more concept to hold.
7. **Reduced motion: two schools, and three dialogs that contradict their own guide.** Observed: Apple, Material and Spectrum ask for a fade in place of movement; Atlassian, Cloudscape and Primer ask for none. Five of ten dialogs lose all motion, three do not change, Primer keeps the fade against its rule, and Carbon keeps the movement by a rule that misses the container. Material's and Spectrum's ignore the setting their guides explain. Reading: writing the rule is not enough, whatever the rule is. What would have caught these is a check that opens each component with the setting on.
8. **Movement and fade can be told apart in the tokens.** Observed: Material splits its tokens in spatial (position, size, rotation) and effects (colour, opacity), and its fade in place of movement is that same split. Cloudscape gives each duration a second value for reduced motion. Five other systems answer the setting in their components. Reading, and a design idea of this report: with the two families apart, "less motion" is one rule on one family. Held in the resolver, it would be a third modifier beside `theme` and `context`; that cost belongs to the foundations, not to the brief.
9. **Values drift between the guide and the code.** Observed: GitLab's guide gives 600 ms for position changes, its package stops at 400. Spectrum's guide gives durations and curves, and its package `@adobe/spectrum-tokens` 15.9.1 holds none. Primer's tokens give 300 ms to what enters, its dialog takes 200, and its tokens and its rules disagree on the curve of an exit. Reading: ADR 0024, one authored source from which the rest is generated, answers this.
10. **Data is another case.** Observed: the two experiments used transitions of 1 to 2 s, against 115 to 500 ms for the dialogs. The one that compared curves found slow at both ends the easiest to follow, or level with the best. They measured tracking objects and estimating changes, not judging a claim. Reading: a chart that moves between two states cannot take its values from the scale of the interface. The direction report of the type, in words and not built, has "claim and proof change in the same frame; a figure never counts up".
11. **A system can do without.** Observed: GOV.UK Frontend ships no motion. Material, which calls jump cuts "disorienting" as a default, allows them where "pure efficiency is a top priority, like opening a menu in a productivity app". Reading: no motion, where Armorer stands today, satisfies "the meaning should stay clear when motion stops" by itself, costs nothing and needs no reduced variant. It is the option that each use of motion has to beat.

### The directions compared

Four ways that the systems show, by the criteria of the request and then by the drivers, in order of weight. None is a proposal of values. "Sure" says how well the evidence carries the row.

| Criterion | A: one set | B: two registers | C: springs | D: none | Sure |
| --- | --- | --- | --- | --- | --- |
| Seen in | Ant Design, Atlassian, Cloudscape, Fluent, GitLab, Primer, Radix, Spectrum | Carbon: productive and expressive curves on one scale of durations | Material 3: standard and expressive schemes | GOV.UK Frontend | verified |
| Purposes | attention, change, answer to an action; character as a longer or stronger use of the same set | the same, with curves of its own for character | the same, with a scheme of its own for character | a cut | verified in the guides |
| Durations | 3 to 12 steps where a scale is published | 6 steps, shared | none in the spring; one for each on the web | none | verified |
| Curves | by role: enter, leave, move | by role, twice | stiffness and damping, twice; one curve each on the web | none | verified |
| Reduced motion, in the dialog | at once in five, unchanged in two, a fade in one | the movement stays, by oversight | unchanged | nothing to reduce | verified, one component |
| Driver 1: the meaning is clear when motion stops | needs a reduced variant | needs one for each register | needs one | holds by itself | inferred |
| Driver 2: a change is shown, as Main asks | yes | yes | yes | no | inferred |
| Driver 3: one set dosed by context, as for colour and type | yes; the brief says what the dose changes | in part: one scale, two sets of curves | in part: two schemes | yes | inferred |
| Driver 4: few things to hold and to check, in the format of ADR 0024 | roles and one scale | twice the curves, and a rule for when | in the web form; stiffness and damping do not fit | nothing to hold | verified for the format |
| Driver 5: the dials, Brand 5 and Evidence 2 on Quiet to Energetic | by dose | by register, its strongest point | by scheme | Evidence yes, Brand hardly | inferred |

## Opportunities

- From 1 and 4: how might we let a person who meets a motion fifty times a day not notice it, and one who meets a page once be guided by it?
- From 3 and 5: how might we derive the exit from the entrance, so that nobody chooses it?
- From 7: how might we make a forgotten reduced variant fail a check, instead of reaching a reader?
- From 8: how might we say "less motion" once, for every component?
- From 10: how might we let a reader follow a change of data without a figure that is false while it moves?
- From Main's reference: how might a cover, a slide and a printed page, which cannot move, show motion? Three of the four media are still.

## Open questions

- Does a reader of Evidence understand a comparison better when the chart moves? The studies are on other tasks; a test of tasks with people would answer, when the owner allows studies.
- Is a short fade better than a cut for someone who asked for less motion? Apple, Material and Spectrum ask for it, and no evidence for it was read here.
- How do the durations feel on the owner's displays, at 60 Hz and above? Only a prototype on that hardware tells.
- Does the brand's field of lines count as pseudo-motion? If it does, the draft of WCAG 3 asks for a warning and for the same information without it. The term is exploratory: it is read again when the draft moves.
- How many durations does a system use, beyond those it publishes? Only one component was measured; a count over the components of two or three systems would answer.

## To decide

| Question | Recommendation | Answer of the user, 2026-12-23 |
| --- | --- | --- |
| Which direction goes to the motion brief? | A, one set dosed by context: coherent with colour and type, and the least to hold among the three that move. It loses to two registers on the dials of Brand and Evidence, so the brief says what the dose changes. No study shows that it serves a reader better | A. User's decision, in ADR 0036 |
| What remains when a reader asks for less motion? | Movement and scale go, a short fade stays: Apple, Material and Spectrum ask for it, and the change is still announced. "At once" is simpler to check and more common, and is the runner-up | the fade stays. User's decision, in ADR 0036 |
| May a chart in Evidence move between two states? | not for now: no view of Armorer asks for it, and it needs a second scale of 1 to 2 s. It opens again with the first chart where a reader must follow one item among many | not for now. User's decision, in ADR 0036 |
| A line for "Role and bar" of `.claude/skills/ricerca-analizza/SKILL.md`: "In a landscape, Evidence holds a table of source by criterion: each cell is a quote or a number with its place, or "not found" after a search of every page read. A count in a finding comes from that table." It would have caught findings 1, 2, 3, 5 and 9 of the critique. The next rung, a case of evaluation for this skill, was offered beside it | the line alone: evaluations exist only for `/revisiona` and `/direzione-critica`, and one here needs a structure of its own | the line; written in this run |
| The line on duration of `.ai-docs/craft.md`: "Duration grows with distance and size, and shrinks with how often the motion is met; entering eases out, leaving for good eases in, what stays near slows at its end, and small feedback is the fastest [E]." From findings 4 and 5 of this report | change it | changed in this run |

What the choices leave to the brief: whether the answer to an action is a purpose beside Main's three; what the dose changes between Brand, Evidence and Product; how many durations; whether the brand's field of lines may move, and for how long.

## Independent critique

- Level: normal, because a landscape informs the next brief (`.ai-docs/critique.md`).
- Critic: `.claude/agents/critic.md`.
- Count: 16 findings, one of them split: 16 accepted, 1 rejected, 0 to decide; 1 withdrawn after the rebuttal. Cost: 187,593 tokens, 4 minutes.
- The brief, the reply and the rebuttal, word for word: `.ai-docs/reports/research/2026-12-23-landscape-motion-design-systems/critique.md`. The critic read the draft; the summary, findings 1, 2, 5 to 8, 10 and 11, and the table of directions were written again after it.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: Material's rule is in the report, its page in "Sources" and among the saved images | `m3-trans.txt`, lines 47 to 53: "Use subtle fades instead of intense sliding or scaling animations" | `bar:` the line of "To decide", with this case |
| 2 | Accepted: the three that contradict their guide are named, each beside what it asks: Material, Primer, Spectrum | the third column of "Reduced motion, in the guidance"; Ant Design's page has no word on it | `bar:` the same line |
| 3 | Accepted: Primer's rule has its row, and Primer is no longer the model of the fade | `DESIGN_TOKENS_GUIDE.md`, line 81: "Provide instant alternatives when motion is reduced" | `bar:` the same line |
| 4 | Accepted: Carbon's result is called an oversight in the table, the figure's text and finding 7 | `_modal.scss`, lines 638 and 688 to 694, against 703 and 714 | `held:` `.claude/skills/ricerca-analizza/SKILL.md`, "Observation apart from reading" |
| 5a | Accepted: a table of curves by role, with the exception for what stays near; Spectrum's dialog against its own rule | "Exit easing" of Carbon, "Choosing an easing type" of Material, "Ease-in: Exiting" of Spectrum | `bar:` the same line |
| 5b | Rejected: Primer does not prescribe an accelerating exit | `easing.json5`, line 33: "Prefer ease-out for most exit animations" | |
| 6 | Accepted: springs are judged with Material's standard scheme and its web form | `m3-specs.txt`, "Web: Convert springs to curves"; the `cubicBezier` type of DTCG, y in any real number | `held:` `.ai-docs/README.md`, "An argued choice" |
| 7 | Accepted: agreement is claimed on small feedback only; GitLab's 500 and 600 ms and Material's 400 and 500 are in the table | `pajamas.txt`, `m3-apply.txt` | `held:` `.claude/skills/ricerca-analizza/SKILL.md`, "Limits said" |
| 8 | Accepted: each study with what it tested, both datasets, and the stacked bars | `heer2.txt`, line 356 and 5.2.1; `drag2.txt`, lines 543 to 565 | `held:` `.ai-docs/sources.md`, "Every claim names its source" |
| 9 | Accepted: "Purposes, in the words of each guide", a quote for each cell; relations are seven, not five | the table | `bar:` the same line |
| 10 | Accepted: the table corrected, with its drivers in order and how sure each row is | "The directions compared" | `held:` `.ai-docs/README.md`, "An argued choice" |
| 11 | Accepted: the check is what follows; the split in the tokens is marked as a design idea, with its cost | findings 7 and 8 | `held:` `.claude/skills/ricerca-analizza/SKILL.md`, "Observation apart from reading" |
| 12 | Accepted: both sentences removed; the count of durations in use is an open question | finding 2, "Open questions" | `held:` `.claude/skills/ricerca-analizza/SKILL.md`, "Observation apart from reading" |
| 13 | Accepted: in the limits | the README of `@material/web` 2.5.0 | `held:` `.claude/skills/ricerca-analizza/SKILL.md`, "Limits said" |
| 14 | Accepted: the warning on triggers and the flashing thresholds have their rows | "Standards" | |
| 15 | Accepted: the contrasts of the backdrops are removed, since no finding used them | | |
| 16 | Accepted: ADR 0024 in place of 0008; Primer's rules named as such; the line of the type route said to be described and not built | `.ai-docs/decisions/0008-*.md`, "Superseded by 0024" | |

"Observation apart from reading" was already `held:` in the reports of 2026-12-19 and of the typefaces: that is why the next rung was offered.

### Rebuttal

- 5b went back once, with its counter-evidence; the critic withdrew it. It asked to show Primer as contradictory, with both sides quoted: done in the table of curves and in finding 9.

## Sources

- **Main**, the Figma file *Personal Brand → Main*, read on 2026-12-23 through the Figma MCP: `596:861`, `596:823`, `596:3077`, `596:4288`, `707:78`, `579:1150`, `618:1356`.
- **Guidance**, read on 2026-12-23:
  - Ant Design, `https://ant.design/docs/spec/motion`, site 6.7.4;
  - Apple, Human Interface Guidelines, Motion, change log of 2025-09-09, `https://developer.apple.com/design/human-interface-guidelines/motion`, and the reduced motion criteria of App Store Connect;
  - Atlassian, `https://atlassian.design/foundations/motion` and its page "Applying motion", in early access;
  - Carbon, `carbon-design-system/carbon-website` at `5e9cd1da43c3`, motion overview and choreography;
  - Cloudscape, `https://cloudscape.design/foundation/visual-foundation/motion/`;
  - Fluent 2, `https://fluent2.microsoft.design/motion`;
  - GitLab Pajamas, `https://design.gitlab.com/product-foundations/animation-fundamentals/`;
  - Material 3, `https://m3.material.io/styles/motion/`: how it works, specs, easing and duration, transitions;
  - Primer, `DESIGN_TOKENS_GUIDE.md` and `src/tokens/` of `@primer/primitives` 11.10.1;
  - Spectrum 2, `https://spectrum.adobe.com/foundations/motion/`: fundamentals, choreography, behaviors, accessibility.
- **Packages**, from npm on 2026-12-23: the twelve of "Durations, from the packages", and `@carbon/styles` 1.122.0, `@react-spectrum/s2` 1.9.0, `@primer/react` 38.50.0, `@radix-ui/themes` 3.3.0, `@fluentui/react-motion` 9.16.6, `@atlaskit/motion` 10.0.6, `@adobe/spectrum-tokens` 15.9.1, `govuk-frontend` 6.6.0.
- **The live dialogs**: the address of each is in `source/dialogs.json`.
- **Standards**: WCAG 3 Editor's Draft of 2026-12-09, `w3c/wcag3` at `7f9e9c33ed3a`; Media Queries 5, Working Draft of 2026-02-19; DTCG Format 2025.10 at `882ebd67`; CSS Easing 2, Working Draft of 2024-08-29.
- **Studies**: P. Dragicevic and others, "Temporal Distortion for Animated Transitions", CHI 2011; J. Heer and G. Robertson, "Animated Transitions in Statistical Data Graphics", InfoVis 2007; B. Tversky and others, "Animation: can it facilitate?", 2002. Each read in full text at a page of its authors or their universities.
- **Not verified**: whether an application built with these systems overrides what its dialog does; EUI's and Polaris's dialogs, not measured; the packages of Spectrum outside the two named; Apple's own values, which its guide does not give.
