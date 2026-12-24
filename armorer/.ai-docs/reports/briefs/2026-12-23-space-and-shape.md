<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Brief of space and shape of Armorer, 2026-12-23

- Skill: /strategia-definisci
- Commit: `5d9814062d093ebabd6f6c901fff59ae072f76ae` (Monad)

## Summary

- Problem: Monad has a signed colour and a signed type, and no rule for the space between things or for the shape around them. Without one, each artefact groups by habit: a box, a tint, a shadow.
- Proposition: **in Monad's work you see what belongs together before you read it.**
- Idea: **The gap draws the form.**
- Level: normal: every later skill builds on a brief, and no shipped platform changes.
- Signed off by the user on 2026-12-23.

## The request

As the user gave it: `/strategia-definisci .ai-docs/reports/research/2026-12-23-landscape-space-and-shape.md`. The scope is that of the research: the scale of spaces, density, grid, corners, borders and elevation, only the universal foundations, with the step of 28 px as a reference and no scale fixed.

The problem behind it: six topics look like six lists of numbers. They answer one question: how does a reader know what goes with what, and what lies over what? It serves the technical readers of Monad's work and whoever builds a Monad artefact. If it succeeds, a page, a slide and a tool are grouped by one rule, and a check can say when the rule is broken.

| Part of the request | Verdict | Evidence |
| --- | --- | --- |
| Space needs a scale first | does not hold: it needs a rule for what a space says; the scale serves it | 14 of 15 scales stand on 4 px, and no guide read states how much farther two groups stand than two things of one group (the research) |
| The unit is the line of 28 px | open, and each route must earn it | 28 is 7 × 4, so a step of 4 px holds it already; a target of 44 px and the paragraphs of Literata (38.8 px) are not whole lines |
| Density is a setting | no: Main uses the word for "the amount of information" | Visual Alignment, `596:3077`; one density (the user decided) |
| Corners and elevation are styles to pick | they need a reason: a route draws its rule from the artwork or from the content (the user decided) | 16 of 18 systems round; the type route has 2 px with no written reason |

| Question | Answer of the user, 2026-12-23 |
| --- | --- |
| Which references of Main set the level for space? | Still Curve (`617:1318`) for composition and empty space, Performance evidence (`618:1344`) for how data sits |
| Do shadows enter the language? | Never outside the artwork: in Evidence and Product depth comes from space, line and tone; menus and dialogs stand apart by a border and a ground |
| One density, or a compact one too? | One. Dense means more information, chosen and ordered, not less air. A second is added when a product asks for it with a real case |
| How free are the corners? | Free, with a reason: each route proposes its rule and draws it from the artwork or the content, not from habit |

## Audience and insight

The people are those of the type brief: technical leads, engineering and hiring managers, founders, developers and researchers; and whoever builds a Monad artefact. Their task here: tie each claim to its unit, sample, method and limits, in a window, on a phone, on paper, on a slide.

Insight, **assumed**: **who checks a claim looks for what goes with it, and the air that makes a page look careful is what pulls the two apart.** The tie matters more than the thing, and space is where a page wins it or loses it.

- The tie helps understanding, from another field. A meta-analysis of 58 comparisons and 2,426 learners found better learning when a figure and the text that explains it stand together than apart, g = 0.63 (Schroeder and Cenkci, 2018, read in the review of the Technical University of Munich).
- Air loosens it, on our own page. In the signed route of the type, 7.34 s stands 47 px from the lines that prove it, and 27 px from 15 s, the other claim (`.ai-docs/reports/directions/2026-12-23-type-language/C-evidence-light.png`). By the law below the eye ties the two figures, and each loses its proof.
- What ties is the difference between distances, not their amount. In dot patterns shown for 300 ms, a group is stronger the nearer its dots are *relative* to the rival grouping, and three densities gave the same result, at ratios under 1.59 (Kubovy, Holcombe and Wagemans, 1998). With the slope the authors call representative, their model predicts a rival at 1.25 times the distance to be seen 0.19 times as often as the nearest, at 1.5 times 0.04, at 2 times 0.001.
- Most pages do part of it well. The space above a heading is at least twice the space below it on 14 pages of 21; it is also at least twice the space between paragraphs on 11. A caption is nearer its figure than the next text on 10 pages of 11.
- Not shown by any of these: that the law of dots holds for blocks of text, and that Monad's readers check better when it does. The study that would test both: find the sample and the limits of a result in two settings of one page, near and airy, and count time and errors. It is deferred by the user with every study with people.

So the design spends its space around a tie and never inside it. Then a page can be full and clear at once.

## Positioning

- For: technical readers who judge work by its evidence.
- Frame of reference: the pages, decks and tools they use.
- Point of difference, as proposed: Monad groups in one way everywhere. In articles others do it too; the difference is on the cover and in the tool, which say what belongs together by distance, and draw a frame only where distance cannot speak.
- Reason to believe: the main artwork has no outline. "Parallel lines shape both the monogram and the open field. Narrow gaps bring a ridge forward. Wider gaps let it recede into the dark" (`596:3077`).

A *frame* here: a closed shape at least 120 × 60 px that holds 40 characters or more and has its own ground, a border on four sides, or a shadow; tables, code, menus, headers and footers are left out. Counted by `source/frames.js` beside this report, in Chromium 159 at 1440 px, on 2026-12-23; the numbers of every measure are in `source/measures.json`.

| Organization | Home page, frames | per 1,000 px | Article, frames | per 1,000 px |
| --- | --- | --- | --- | --- |
| Zed | 39 | 6.47 | 1 | 0.05 |
| Cloudflare | 25 | 3.57 | 0 | 0 |
| Linear | 20 | 2.27 | 0 | 0 |
| Oxide | 17 | 1.72 | 0 | 0 |
| GitHub | 14 | 1.64 | 4 | 0.55 |
| Our World in Data | 8 | 1.60 | 5 | 0.76 |
| Apple, machine learning | 4 | 1.14 | 2 | 0.16 |
| Modal | 7 | 0.66 | 0 | 0 |
| Quanta | 3 | 0.46 | 2 | 0.16 |
| Stripe | 6 | 0.42 | 0 | 0 |
| Nature | 2 | 0.30 | 7 | 0.17 |
| PlanetScale | 0 | 0 | 0 | 0 |
| Vercel | 0 | 0 | 0 | 0 |
| Monad, the pages of the type route | none drawn yet | | 0; its tool has 2 | 0 |

The medians are 1.14 on the home pages and 0 in the articles; for the same height the article has fewer in 11 organizations, and none was found on either page in two. Limits: a home page is a catalogue and an article is a text, so part of the difference is the kind of page. The count is a floor: it misses frames drawn by separate lines, as on Vercel's home. The principle of proximity is no secret: Ant Design, Atlassian and Carbon state it in their guides. Ant gives it fixed steps (8, 16 and 24 px); none of the three states a ratio between inside and around.

## Platform of the brand

Unchanged, from Strategic Foundations (`596:198`). Purpose: "I build because I enjoy turning difficult ideas into working systems that people genuinely use." What each trait asks of space and shape:

- **Ambitious, not status-seeking**: empty space marks a result, never luxury for its own sake.
- **Precise, not inflexible**: few lines of alignment, held; each context doses the space.
- **Curious, not trend-driven**: an unexpected placement, as in Still Curve, never a corner or a shadow of the season.
- **Serious, not closed**: what can be pressed looks so.
- **Confident, not boastful**: a group needs no box to be seen.

Two principles of Main bind: "Precision Before Spectacle: … Use alignment, spacing and type to show what matters first and how the details relate"; "Luxury Through Restraint: Use precise typography and generous space". Generous is read here as around the tie, not inside it.

## Architecture of the brand

One brand over all (ADR 0005). Products share the one set of spaces and the one rule of shape; they vary their content. A token names what a space or a shape does, never a number of pixels or a product (ADR 0009).

| Context | Dials (`596:3077`) | What it asks of space and shape |
| --- | --- | --- |
| Brand | sparse 3, spatial 6, expressive 6 | the widest gaps; depth, only inside the artwork; the freest placement |
| Evidence | dense 5, flat 2, functional 2 | many groups, each tight; proof beside its claim |
| Product | density 4, flat 3, interface 6 | groups of controls; the only context where something covers something else |

When two contexts want different things from one space, Evidence wins, as in the type (the user decided).

## The idea

**The gap draws the form.**

- Fact: in the main artwork nothing is outlined. Parallel lines make the form in two ways: by their distance, "Vary the spacing to suggest depth. Let the darker intervals separate each crest" (`707:37`), and by their light, "Vary their brightness to create depth" (`596:3077`).
- Reading: colour already took the light ("Hold the field, light the crest", ADR 0005), and type took what rises ("Nothing sinks, one thing rises", ADR 0030). The distance is left, and it is what makes separate lines one form: close lines become one thing, a wider interval parts it from the next.
- Form, as direction: things that answer one question stand near; the next group stands clearly farther. The eye finds the groups with the words covered.
- Where the gap cannot speak, an edge does. Three cases: distance would say something false, as in a table, where the cells of a row stand farther apart than the rows; a thing must say that it can be pressed or typed in; a thing lies over another, and no gap is left between them. A corner belongs to an edge, so where there is no edge there is no corner. So the idea says how many edges, corners and layers there are, and why; how they are drawn is for the routes.
- What the routes vary: the unit; how many distances there are; where the lines of alignment fall, and on which side of them a claim hangs; how a claim is tied to the lines beside it; the rule of the corner; how what covers is edged.
- The swap test (`.ai-docs/crit.md`: would it fit another brand as well?): the line alone would suit any careful maker of plain pages, since proximity is in every guide. Its chain would not: it comes from Monad's artwork, and takes the one means that colour and type left.

| Alternative it beat | What belongs together is seen | Says when there is an edge, a corner, a layer | Works at 320 px, on paper and in forced colours | Why it lost |
| --- | --- | --- | --- | --- |
| The gap draws the form | yes | yes: only where the gap cannot speak | yes | chosen |
| Everything stands on the line, one rhythm of 28 px, the runner-up | no | no | the rhythm breaks at targets of 44 px and at paragraphs in Literata | Its case is strong: it comes from the signed route, arithmetic alone can check it, and it is rarer, since 14 of 15 scales stand on 4 px. It loses on one point, the one the proposition asks: it orders heights, and does not say what goes with what. It lives on in the claim, as tall as its lines |
| Cards: a box for each group | yes | yes: everywhere | the border stays, the tint and the shadow do not | the habit of the category; it says "group", never "how close" |
| Air everywhere | no | no | yes | the look of care, with the proof far from its claim |
| A list of steps, 4, 8, 16 and so on, with no rule | left to who builds | no | yes | any page may pick any gap |

## Principles of the product

1. **Near over airy.** Settles: a unit, a legend, a sample or a limit moved off to let a result breathe. The space goes around the tie, never inside it. It costs fuller groups.
2. **The gap over the line, the line over the frame.** Settles: a card, a tint or an outline added to hold a group. A line is drawn where distance says the opposite of the truth, as in a table, where the cells of a row stand farther apart than the rows. A frame is for what can be pressed or typed in, and for what covers. What the colour language signed stays: the hairlines of structure, a chart's grid, the frame of a cover, a Brand or theme section with its own ground, a highlight, the mark of a choice (ADRs 0007 and 0018). It costs longer pages.
3. **Few lines of alignment over a place for each thing.** Settles: a centred title over text that starts left, an indent to show rank, a third column because there is room.
4. **Fewer things over tighter things.** Settles: a full view that wants smaller gaps. Things are cut, joined or moved, and the gaps stay. There is one density; a second is added when a product asks for it with a real case (the user decided).
5. **A reason over a habit, in every shape.** Settles: a corner rounded because everyone rounds, a shadow added to look costly. Each corner, edge and layer has its reason written, drawn from the artwork or from the content; the same job has the same shape; no shadow outside the artwork (the user decided on the corners and the shadows).

## Accessibility target

The pins of ADR 0006, read again on 2026-12-23: WCAG 3, Editor's Draft of 9 December 2026; APCA, `apca-w3` 0.1.9; ARC Gold, Public Beta Draft of 12 March 2023. The licence of `apca-w3` was settled by the user in ADR 0006. ADR 0031 (text) and ADR 0079 (targets of 44 px, the space between paragraphs) hold.

WCAG 3 asks, as a core requirement still in development, that "Meaningful blocks of content are programmatically determinable and visually presented with sufficient surrounding space", and gives no value for "sufficient". These are Armorer's (the user decided on the first; the others follow from what is signed):

| Requirement | Value of Armorer | Where it comes from |
| --- | --- | --- |
| Blocks of content, WCAG 3 | from a group to the nearest thing outside it there is at least twice the widest gap inside it, whatever their directions; or a drawn line parts them. A view nests at most three levels of group | the law of proximity above; of the 21 pages measured above a heading, 11 do it |
| Text to 200%, WCAG 3 | the gaps between texts grow with the text, so the ratio holds | ADR 0079 ties the paragraph to the size of the font |
| The reader's own spacing (ADR 0031) | the gap around a group stays wider than any inside it | paragraphs move to 36 px at a text of 18, and twice 26.5 is 53 |
| One column at 320 px, WCAG 3 | the groups hold when columns fold; no group is split by another | WCAG 3, "Layout reflow supported" |
| An edge that alone says something | Lc 45 against each neighbour | ADR 0006, graphical objects |
| Forced colours, where the browser replaces the author's colours | each edge that parts, answers or covers is a border or an outline, never a ground or a shadow alone | the landscape: rings drawn as shadows and grounds vanish, borders stay |
| Focus | the ring is never cut and never touches a neighbour | ADR 0018, focus with a gap of 2 px |
| Targets | 44 × 44 px, and two areas never overlap | ADR 0079 |

How a gap is measured: between boxes, where the box of a text is that of its lines, and the box of a figure or a control is its drawn edge, not the larger area that answers a touch.

Why twice, and not 1.5: the box of a line holds some white of its own, so the eye sees less difference than the numbers say. For paragraphs in Inter at 18 on 28, 26.5 px apart, twice the gap is about 1.6 times the distance between the letters themselves.

What it costs, by arithmetic, not drawn yet. Three nested levels in Inter: on a phone at 18 on 28, 13, 26.5 and 53 px; on A4 at 16 on 24, 12, 24.4 and 49 px. The CV of the type route has 24 and 56 already. A quotation of several paragraphs in Literata, 38.8 px apart, asks 78 px around it.

What it fails today, in the pages of the type route: the two claims of the case study stand 27 px apart and 47 px from their own lines. ADR 0032 signs that a claim stands beside its lines and is as tall as they are; it does not sign that distance. It is the first case each route solves: by a narrower space beside the claim, a wider one between two claims, or a line.

## Success criteria

Checked at each `/direzione-critica` of space work and at the sign-off of `/sistema-progetta`. A *group* is what answers one question: a result with its unit, sample and limits; a figure with its legend; a label with its field; a heading with what it heads. Each route lists its groups before it is drawn.

1. **Groups hold**: in each render, for each listed group, the value of "Blocks of content" above, by script in the browser, between each level and the one that holds it. Exceptions: 0, but for a group parted by a line.
2. **Seen before read**: with each line of text replaced by a grey bar, a critic with an empty context marks the groups; they are the listed ones, and each claim goes with its own lines.
3. **No frame to group**: closed shapes outside the list of principle 2, artwork apart: 0. A block of code is named by its face; a ground under it needs its reason. Each drawn line has its reason written: what distance would have said wrongly.
4. **Few lines**: texts and figures hang by their left or right side on lines of alignment, and each line holds at least two things; the margins of the page, the inside of a table or a control and the menu of a site are apart. In Brand and Evidence at most four, as in Still Curve; the type route has three on its case study and four on its slide. In Product and on A4 the route says its number before it draws, and why; the type route has seven and nine.
5. **One density**: every gap of every render is one of the route's set, and Product has none of its own; with the longest content of the list the gaps do not change.
6. **A reason in every shape**: the route lists each corner, edge and ground with its reason and where it comes from, artwork or content; one job, one shape; shadows outside artwork: 0. In grey, a critic tells what can be pressed from what cannot.
7. **What covers**: with a menu and a dialog open over a full page, at 1440 and 390 px, light, dark and in forced colours, the critic names what is on top, and its edge is whole.
8. **The unit earns its place**: the route shows, on one same content, what its unit does that a step of 4 px does not; if nothing, it says so, and the foundations choose. The claim is still as tall as its lines (ADR 0032).
9. **In each medium**: criteria 1 to 4 in a window at 320, 390 and 1440 px, on A4 on screen and printed once by the owner, on a slide at 1280 px wide, on a cover at 390.
10. **The target holds**: each value of "Accessibility target", with the text at 200% and with the reader's own spacing.
11. Later, when the user allows studies with people: the study of "Audience and insight".

## Level references

Kept in `~/.local/share/armorer/references/` (the user decided), each with its origin, date and SHA-256; all seen on 2026-12-23. The owner's images set the level and the intent; no form of them is copied.

| Medium | Ordinary | Good | Excellent | Where the jump lies |
| --- | --- | --- | --- | --- |
| A page that proves | `form-page-danluu`: 18.7 px above a heading and 18.7 below; a table with every cell boxed | `form-brief-oxide-rfd`: names on one line, answers on another, hairlines between the rows | `form-page-distill`: a figure, the controls that change it and the words that explain it under one width; 21 px to the caption, 187 after | from blocks in a queue, to blocks on lines, to groups seen at a glance |
| A brand composition | `form-brief-modal`: all centred, each thing at a similar distance | `form-brief-rsms-inter`: a title and three texts on three lines of alignment, no frame | `type-owner-composition` (Still Curve): four lines of alignment; about 22 to 31 px inside a group and 257 between two, on a crop at 300% | from a stack, to a few lines, to a gap that says where one thing ends |
| Data | `form-brief-planetscale`: a grid of cells, each in its box | `form-live-govuk-table`: rows parted by one line, no box | `type-owner-evidence`: a label tight on its figure, a hairline between groups; its small justified text and filled blocks are not taken | from cells, to rows, to figures that carry their names |
| An interface | `form-home-github`: panels in panels | `type-linear-app`: lists ranked by place and tone | missing | from rank by box to rank by place |
| What covers | `form-live-radix-playground`: a panel told by a soft shadow | `form-home-linear`: a panel told by its border and its ground | missing | from an effect to an edge |
| A page of A4 | `type-arxiv-page`: every chart boxed | missing | `type-nature-page`: figure, legend and text on the two lines of the columns, no box | from boxes to shared lines |
| A slide | `type-deck-ordinary`: a frame around the slide, all centred | `type-deck-evans`: title, chart name and source on one line | missing | from a frame to a line |
| A cover in a feed | `type-cover-cloudflare`: a scene beside a title it does not explain | `type-cover-github`: name and figures on one line, each label under its number | `type-cover-vercel-kernel`: the claim beside its proof, each value at the end of its line | from decoration, to order, to a claim held by its proof |
| A specification of space | `form-govuk-spacing`: units and their sizes | `form-atlassian-spacing`: sizes by use, and what not to do | `form-antd-spacing`: three spaces named by what they relate; its values, 8, 16 and 24, are not taken | from a list to a relation |

What is missing is found before the first crit of that medium.

## Mandatories

- The type route and its text sizes (ADRs 0030 to 0032), the colour route and its foundations (ADRs 0007 and 0018), the targets and paragraphs of ADR 0079.
- The monogram artwork is respected: nothing frames it, and no layout imitates its lines.
- No shadow outside the artwork; one density; corners with a reason (the user decided).
- What the type route drew of shape (corners of 2 px, no box, hairlines under rows, the line at 632) is a sketch, and binds no route (the user decided).
- What the brief answers of the landscape, and what it leaves to the routes:

| The landscape asked | The brief | The routes |
| --- | --- | --- |
| What does the line rule? | the height of a claim; more only if it earns it (criterion 8) | the unit |
| What does "dense" mean? | more information, in the same gaps | what is cut or joined when a view is full |
| What does each medium align to? | lines shared by left or right side: at most four in Brand and Evidence | where they fall; their number in Product and on A4, said before drawing |
| What does a corner say? | nothing without a reason, from the artwork or the content; none where there is no edge | the rule |
| How does each edge survive? | as a border or an outline | its weight |
| What tells that one surface covers another? | its edge and its ground, never a shadow | how they are drawn; the colour of the ground is a need for `/sistema-progetta` |

What is supported, unchanged from the type brief: web pages and software interfaces in a browser, checked in Chromium 159; PDF in A4, on screen and printed; slides of 1920 × 1080; covers of 1200 × 630; windows of 320, 390 and 1440 px; scale factors 1 and 2; Brand dark, Evidence and Product in light and dark, forced colours honoured, no high-contrast mode; one density; English; sRGB.

## Deliverables and sign-offs

1. This brief: signed by the user.
2. `/direzione-esplora`: three routes of space and shape, each from its own lever, on the content the type route already used, so that only space and shape change: a page that proves, at 1440 and 390 px; an opening in Brand; a list with its settings in Product, once with a menu and once with a dialog open; a page of the CV in A4; a slide; a cover. The user chooses one: ADR.
3. `/sistema-progetta`: the foundations of type, space and shape as tokens, with the ground of what covers. Signed: ADR.
4. `/direzione-critica` at the full level on the foundations, before any build.

## Non-goals

- The numbers of a scale: the routes propose, the foundations fix.
- The monados shell and any one application (the user decided).
- Motion, icons, components, a new mark. A second density, until a product asks for it with a real case (the user decided).
- Studies with people (the user decided).

## To decide

| Question | Recommendation | Answer of the user, 2026-12-23 |
| --- | --- | --- |
| The idea: "The gap draws the form", or "Everything stands on the line" | the first: it says what goes with what, and when there is an edge | the first |
| How far a group stands from what is around it, where WCAG 3 says "sufficient": twice its widest inner gap, one and a half times, or left to the routes | twice, or a line between them | twice |
| When two contexts want different things from one space, which one wins? | Evidence, as in the type | Evidence |
| Sign-off of the brief | sign | "Sì, lo firmo" (yes, I sign it) |

Proposals of `.ai-docs/skills/learning.md`, for `.claude/skills/strategia-definisci/SKILL.md`, "Role and bar":

| Proposal | Fault it would have caught | Answer of the user |
| --- | --- | --- |
| "- Tried on the signed work: each rule and number the brief sets is applied to the pages already signed before the critic, and the brief says what fails there." | The draft set a distance, a number of lines and a list of frames that the signed pages of type and colour broke, and did not say so (findings 1, 9 and 10) | yes; written in this run |
| "- The answer whole: each answer of the user keeps its conditions in every part that uses it, and no principle or criterion narrows what it left free." | The draft dropped the condition on a second density, and closed the corners the user had left free (findings 5 and 6) | yes; written in this run |

## Independent critique

- Level: normal, because a brief is built on by every later skill and changes no shipped platform.
- Critic: `.claude/agents/critic.md`.
- Count: 16 findings: 16 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 186,721 tokens, 3 minutes.

### Brief

Read first: /home/andreaaazo/Dev/monad/.claude/worktrees/space-and-shape/armorer/CLAUDE.md. Then the bar, each file whole, all under /home/andreaaazo/Dev/monad/.claude/worktrees/space-and-shape/armorer/: .ai-docs/principles.md, .ai-docs/agency.md, .ai-docs/crit.md, .ai-docs/critique.md, "Space and layout", "Form", "Type" and "Contrast" of .ai-docs/craft.md (or the sections nearest to those names), .claude/skills/strategia-definisci/SKILL.md, README.md, .ai-docs/topics/design.md, and the ADRs in force of the area `design` in .ai-docs/decisions/ (0003 to 0007, 0009 to 0014, 0018, 0024, 0025, 0028 to 0032, 0079; the register is .ai-docs/decisions/README.md).

The work: a draft creative brief, /home/andreaaazo/.claude/jobs/f1d95a91/tmp/brief/draft/draft.md. It is not in the repository yet. "To decide" has no answers and the section "Independent critique" is missing, both on purpose. An earlier signed brief, for its form: .ai-docs/reports/briefs/2026-12-23-type-language.md.

The request as the user gave it: `/strategia-definisci .ai-docs/reports/research/2026-12-23-landscape-space-and-shape.md`. The scope the user gave to that research, word for word: "landscape spazio e forma nei design system: scala degli spazi, densità, griglia, raggi, bordi, elevazione. Il passo di 28 px di ADR 0032 è ancora una proposta: usalo come riferimento e non fissare la scala. Solo fondamenta universali di Armorer, a servizio del prossimo brief: la shell di monadOS e ogni singola applicazione restano fuori. Già decisi, non riaprirli: i colori (ADR 0018), le famiglie Barlow, Inter, Literata e JetBrains Mono (ADR 0028 e 0029), il brief e la rotta della tipografia (ADR 0030, 0031 e 0032)." During this run the user answered:
- Which references set the level for space: Still Curve (type-owner-composition) for composition and empty space, Performance evidence (type-owner-evidence) for how data is laid out.
- Shadows: "Mai fuori dal disegno": in Evidence and Product depth comes from space, line and tone; menus and dialogs stand apart by a border and a background.
- Density: one only. Dense means more information, chosen and ordered, not less air. A second one is added when a product asks for it with a real case.
- Corners: "Liberi, con un motivo": each route proposes its own rule of the corners and must draw it from the artwork or the content, not from habit.

The evidence, in /home/andreaaazo/.claude/jobs/f1d95a91/tmp/brief/evidence/: kubovy.txt (Kubovy, Holcombe and Wagemans, 1998), tum.txt (the review of Schroeder and Cenkci, in German), wcag3.txt (Editor's Draft of 9 December 2026), gaps.json with gaps.js (the gaps above and below headings on 23 live pages), captions.json (figures and their captions; `near` and `far` in px), frames-home.json and frames-articles.json with belong2.js (the frames of the 13 pairs), route-c.json (the pages of the signed type route measured the same way), cap.mjs (how the pages were opened). The texts of Figma Main that the draft quotes are in .ai-docs/topics/design.md in part; images of the frames read today are in /home/andreaaazo/.claude/jobs/f1d95a91/tmp/brief/fig/. The level references are in /home/andreaaazo/.local/share/armorer/references/, each .png with a .txt of its origin. The research the brief answers: .ai-docs/reports/research/2026-12-23-landscape-space-and-shape.md.

The question: does the brief hold? Is the insight true and not obvious, the proposition single, each principle a real trade-off, each success criterion observable, and does the brief ask what was asked, no less and no more? Check the numbers and quotes against the evidence, and the idea, principles and criteria against the accessibility target, the mandatories, the signed routes of colour and type, and the answers of the user. Find what is wrong. Each finding with evidence anyone can rerun, its gravity (blocking, important, minor) and the fix you would make.

By words only: no WebFetch, no long test, nothing written in the working tree. Do not open the Figma file, and do not read ../assets/.

### Reply

- Given: the draft brief, the bar, the request, the user's four answers and the evidence folder. Not given: the author's verdict. The empty "To decide" and the missing critique are not counted. No conclusion was suggested to me.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback. I read one public source with `curl`: Ant Design 6.7.4, `docs/spec/proximity.en-US.md`. I wrote nothing.
- Verdict: the brief does not hold yet. The proposition is single and most numbers reproduce. Three things fail: the central criterion does not test the idea, the fact under the idea is contradicted by Main, and two answers of the user are narrowed. I found nothing blocking.

Paths: D = `/home/andreaaazo/.claude/jobs/f1d95a91/tmp/brief/draft/draft.md`; E = `/home/andreaaazo/.claude/jobs/f1d95a91/tmp/brief/evidence/`; A = `/home/andreaaazo/Dev/monad/.claude/worktrees/space-and-shape/armorer/`.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The value "on the same axis" removes the competition the cited law measures, and the signed type route shows the hole.** Kubovy compares a distance in one orientation with a rival distance in another. In route C the claim stands 44 px left of its lines, while the two claims stand 28 px apart vertically, and so do the two proofs. By the brief's own law the two figures group together, and so do the two paragraphs; no claim groups with its proof. The accessibility value never compares 44 with 28, and criterion 1 does not say which gaps it compares. Criterion 2 (grey bars) could then fail the form ADR 0032 signs. The draft never mentions this conflict. **Fix:** compare the widest gap inside a group with the nearest gap to anything outside it, on any axis. Name "claim beside its lines" as the first case each route must solve, by a wider vertical gap, a smaller gutter or a line. | important | D:134, 148, 149. `.../tmp/brief/cap/C-evidence-a.png`: ink of the claims at y 317-415 and 443-540, claim ends at x 586, proof starts at 633. `A/.ai-docs/reports/directions/2026-12-23-type-language/source/C/route.css`: `--gap: 2.5rem`, `.duo { row-gap: 1.75rem }`. `kubovy.txt`: responses are the four orientations a, b, c, d | reproduced (the render uses fallback faces, but the two gaps come from the CSS) | A grey-bar render of route C in which an empty-context critic pairs each claim with its proof |
| 2 | **Criterion 1 cannot be run as written.** (a) Groups nest: a legend in a figure, a figure under a heading, a section in a page. "A heading with what it heads" makes every inner separation the widest gap of its parent, so gaps double at each level: 26.5, 53, 106, 212 px, or from 38.8 in Literata, 77.6, 155, 310. The brief prices this only as "fuller groups" and "longer pages", never at 390 px or on A4. (b) It does not say what is measured. Line 142 says "the boxes of two lines of text", but figures, 44 px targets and padded controls have other boxes. (c) "Exceptions: 0" leaves no room for either. **Fix:** apply the ratio between neighbouring levels only, cap the levels a view may have, name the box for text, figure and control, and work one example at 390 px and on A4. | important | D:134, 142, 146, 148. ADR 0079 gives 26.5 and 38.8 | verified (text), inferred (doubling) | A worked A4 page and a 390 px page with three nested levels that pass |
| 3 | **"14 of 21 pages already do it" supports a different rule.** Those pages have at least twice the space *above a heading as below it*. The proposed value is twice the *widest gap inside the group*, which includes the gaps between paragraphs. Set against the larger of the heading gap and the usual paragraph gap, 11 of 21 pass. If the smallest gap above a heading must be twice the largest below, 3 pass. This number is the evidence offered to the user for an accessibility value. **Fix:** give 11 of 21 with its definition, or keep 14 and say it measures headings only. | important | D:134. `gaps.json`, medians per page of `above`, `below`, `para`: `above >= 2*below` gives 14; `above >= 2*max(below, para)` gives 11 (appleml, atlassian, carbon, distill, gwern, linear, material, rust, stripe, tuftecss, webdev); `min(above) >= 2*max(below)` gives carbon, linear, stripe | reproduced | A count from the same file, by the brief's own definition of a group, that gives 14 |
| 4 | **The fact under the idea is false as written.** The draft says that in the artwork "only the distance between them changes". The lines also change in brightness, thickness and glow, and the frame the draft cites says so: "Vary their brightness to create depth", "Use subtle gradients for depth and keep each halo close to its line". So "one means does three jobs" does not stand, and the swap test rests on this chain. **Fix:** say that spacing *and* light make the form. Colour already took the light (ADR 0005), type took what rises, and this brief takes the spacing. That is true, and more specific to Monad. | important | D:104-105. `.../brief/fig/align.png` ("Expression Dials", "Light"), `fig/expl.png` (both wallpapers) | verified | A passage of Main saying that light is constant |
| 5 | **The density answer is cut, and principle 4 then contradicts it.** The user said a second density "is added when a product asks for it with a real case". The answer table drops that clause. Principle 4 "settles: Product asking for a compact mode" with a no, and a second density is a flat non-goal. **Fix:** restore the clause in the table, in principle 4 and in the non-goals: "none now; one is added on a real case". | important | D:31, 123, 208, against the answers in my brief | verified | The user's words without that clause |
| 6 | **Corners are decided, though the user left them free.** The answer lets a route draw its rule "from the artwork *or* the content". Principle 5 and the mandatories table answer already: a corner says "what the thing does", and criterion 6 enforces it. A route that draws its corner from the lines of the artwork fails before it is drawn. **Fix:** principle 5 becomes "a reason over a habit"; one job, one shape stays as consistency; criterion 6 asks for the written source of the rule, artwork or content. | important | D:32, 124, 153, 191 | verified | The user confirming that function alone may justify a corner |
| 7 | **The idea covers only part of the request.** "The gap draws the form" organizes spaces and alignment. It says nothing of corners, what covers, or the edge of a control, so principle 5 and criteria 6 and 7 stand without it. `agency.md` asks for one line "that organizes every choice of form". The table of alternatives hides this: its two columns are "what belongs together is seen" and "works at 320 px…". None asks whether an option governs corners, borders and elevation. The runner-up is rejected on the winner's own subject. **Fix:** add the column "governs corners, edges and what covers" and score all five. Then extend the chain (where the gap cannot speak, an edge does) or say plainly that shape has its own principle. | important | D:102-116, 124, 153-154; `A/.ai-docs/agency.md`, "Insight and idea" | verified | A chain from the idea to a corner and to a dialog's edge |
| 8 | **The insight is a known law, and its new part is not evidenced.** Proximity is textbook, and the draft admits three guides state it and most pages do it. `agency.md`: "a fact everyone knows is not an insight". What would be new is "then a page buys a frame to say what its spaces did not". No measure links frames to undifferentiated gaps: the frame count never looks at spaces, and home against article is confounded by page type, as D:74 says. "Brands know it where they explain, and leave it where they sell" states a cause from that count. The contiguity study is about how *near* text and figure are, so it supports "how much", which the insight denies. **Fix:** mark the insight line itself **assumed**; drop or measure the frame clause (gap ratio inside framed against unframed groups on the 13 home pages); present the study as support for principle 1 only. | important | D:38-46, 74; `tum.txt`, "integrierte vs. getrennte Anordnung"; `belong2.js` counts frames, with no gap between groups | verified | Data showing that framed groups have lower gap ratios than unframed ones |
| 9 | **Four lines of alignment is a poster's number applied to a tool.** Criterion 4 takes four from Still Curve, a brand composition, and binds every view. The Product view that deliverable 2 orders (a list with its settings) needs more: route C's tool hangs on about seven (64, 112, 632, 936, 1016, 1048, 1285) and the measure counts 7. Brand would then set a limit for Product, against "Evidence wins". **Fix:** set the limit per context, or exempt indents inside a control and the site's menu, and test it on that Product view first. | important | D:151, 200; `route-c.json`, `C-product-a`: `edges: 7`; `cap/C-product-a.png` | reproduced (count), inferred (need) | A list with settings, menu and radios drawn on four lines |
| 10 | **Criterion 3 forbids forms the colour foundations signed.** Its allowed closed shapes are a control, what covers, a chart's grid, the cover's frame and artwork. ADR 0018 supports a Brand or theme section inside a page, which "draws its own ink and ground", and highlighted text in reverse. Code with a ground is excluded from the frame count at D:55 but not from the criterion. All would count as faults, with a target of 0. **Fix:** add "a nested Brand or theme section, a highlight, a block of code", or say that code loses its ground. | important | D:55, 150; `A/.ai-docs/decisions/0018-*.md`, "Decision"; `A/.ai-docs/topics/design.md`, "System" | verified | A reading of ADR 0018 in which none has its own ground |
| 11 | **The ratio is not held under the reader's own spacing.** ADR 0031 requires that spacing to lose nothing, with paragraphs at 2 times the text size (type brief). At 18 px the inner gap becomes 36. A group at exactly twice 26.5 has 53 around it, so the ratio falls to 1.47. Criterion 10 checks only 200% text. **Fix:** tie the gap around a group to the paragraph gap in the code, and add the reader's spacing to criterion 10. | minor | D:135, 157; type brief, "Text style adjustable"; 53 / 36 = 1.47 | inferred | A render with that spacing applied and the ratio still at 2 |
| 12 | **Criterion 8 leans towards a scale the user said not to fix.** "If nothing, the step of 4 px is taken" names the default unit before any route exists. **Fix:** "if nothing, the route says so, and the foundations choose". | minor | D:155 against D:16 and D:206 | verified | The user accepting 4 px as the fallback |
| 13 | **The difference from competitors is not shown.** On articles Monad has 0 frames and so do seven of the 13. The gap is on home pages, where Monad's cell is empty; its tool has 2. "Monad groups in one way everywhere" is a promise in a table of measures. **Fix:** label it as proposed, as the type brief did, and say that the difference is in Brand and Product. | minor | D:52, 57-72; `frames-articles.json`, `route-c.json` | reproduced | A measured Monad home or cover |
| 14 | **"None gives a ratio that a check could fail" undersells Ant Design.** Its page gives three spaces (8, 16, 24) and a formula: "y = 8 + 8 * n, among which, n >= 0". That is no ratio by name, but a check can fail on it, and small to middle is exactly 2. The draft cites this page as its excellent reference. **Fix:** "Ant gives fixed steps; none states a ratio between inside and around". | minor | D:74, 174; `ant-design` 6.7.4, `docs/spec/proximity.en-US.md` | verified | The page without the formula at that version |
| 15 | **The figures at 1.5 and 2 are predictions, written as sightings.** "Is seen … about 0.04, at 2 about 0.001" comes from the fitted exponential. The authors excluded ratios of 1.59 and above from the density test because of a floor effect. **Fix:** "the model predicts", and say that the density result covers ratios under 1.59. | minor | D:40; `kubovy.txt`, "Results" of Experiment 1; exp(-6.6 × 0.25, 0.5, 1) = 0.192, 0.037, 0.0014 | verified | Observed values at 2 in the paper |
| 16 | **Still Curve's "25 inside and 270 between" mixes two measures.** From ink to ink, the gap between the two groups is about 255 px. 270 is from centre to centre, which would make the inside about 33 to 41. The file is a crop at 300%, so real sizes are a third. **Fix:** "about 25 and 255, on a crop at 300%". | minor | D:167; `type-owner-composition-2026-12-23.png`: text ends at y 547, "Services" starts at about 801; its `.txt`: "a crop at 300%" | reproduced | The same method giving 25 and 270 |

- Runner-up: "Everything stands on the line" is stronger than the draft allows. It comes from the signed route: ADR 0032 says "The space takes its unit from the line of the text, 28 px". It can be checked by arithmetic, with no list of groups. It is less common: the landscape found 14 of 15 scales on 4 px and only 2 pages of 19 on the line, while proximity is in every guide. It also answers "what does the line add", the first question the landscape left. Its breaks at 44 px and 38.8 px are real, but the winner has a break of its own (finding 1) that the draft does not state. It loses fairly on one point: it does not say what belongs to what.

- Right as it is:
  - The proposition is one sentence, single and repeatable.
  - Headings: 17 of 21 at 1.5 times or more, 14 of 21 at twice. Reproduced.
  - Captions: 10 of 11 nearer their figure. Reproduced (Rust ties at 16 and 16).
  - Frames: every row of the table, the medians of 1.14 and 0, "lower for 11" and "none for two". Reproduced.
  - Schroeder and Cenkci: 58 comparisons, 2,426 learners, g = 0.63. They match the review, and the indirect reading is declared.
  - The WCAG 3 quote is exact; the requirement is core, status Developing, with no value.
  - "Twice the gap is about 1.6 times between letters": I get 1.59 to 1.64.
  - The dials of the three contexts and the quotes of `596:3077` and `707:37` match the images.
  - Every level reference named exists on disk, and "missing" is said where it is so. I opened four images, not all.
  - Shadows follow the user's answer, and the border that survives forced colours follows the landscape.
  - Principles 1 to 4 are real trade-offs, each with a dispute and most with a cost; principle 4 needs finding 5.
  - The scope holds: no shell, no application; colour, families and the type route are not reopened.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted | Measured again on the shipped render `C-evidence-light.png`, with its own faces: 27 px between the two claims, 47 from a claim to its lines. The value now compares the inside of a group with the nearest thing outside it, in any direction, and the claim beside its lines is the first case of each route | bar: "Tried on the signed work", in "To decide" |
| 2 | Accepted | The value holds between a level and the one that holds it, a view nests three levels at most, the box of a text, a figure and a control is defined, and the cost is worked by arithmetic for a phone and for A4. No page of it is drawn yet: criterion 1 at the first render of each route settles it | work: a value written before an example of it |
| 3 | Accepted | `measures.json`, "headings": 14 pages of 21 by the heading alone, 11 when the gap between paragraphs counts too, 3 by the smallest above against the largest below. The brief gives 11 for the value | held: `.ai-docs/principles.md`, principle 15 |
| 4 | Accepted | `596:3077`: "Vary their brightness to create depth". The chain now has both means, distance and light, and says which one colour took | held: `.ai-docs/principles.md`, principle 15 |
| 5 | Accepted | The clause of the user, "when a product asks for it with a real case", is back in the table, in principle 4 and in the non-goals | bar: "The answer whole", in "To decide" |
| 6 | Accepted | Principle 5 is now "A reason over a habit", and criterion 6 asks where the reason comes from, artwork or content | bar: "The answer whole", in "To decide" |
| 7 | Accepted | The chain now says where an edge comes in and why a corner needs one, and the table has the column the critic asks for, with all five scored | held: `.ai-docs/agency.md`, "Insight and idea" |
| 8 | Accepted | The insight is written again on the tie between a claim and its proof, and marked assumed whole; the clause on frames is out of it, and the count of frames stays in "Positioning" with its limit | held: `.ai-docs/agency.md`, "A fact everyone knows is not an insight" |
| 9 | Accepted, with another fix | `measures.json`, "lines": 3 on the case study, 4 on the slide, 7 in the tool, 9 on the CV. Four binds Brand and Evidence; in Product and on A4 the route says its number first, and everywhere a line holds two things or more | bar: "Tried on the signed work", in "To decide" |
| 10 | Accepted | ADR 0018: "the highlight stays in reverse", "nesting supported for a Brand section or a theme section". Principle 2 lists what the colour language signed, and criterion 3 follows that list | bar: "Tried on the signed work", in "To decide" |
| 11 | Accepted, with another fix | 53 / 36 = 1.47. With the reader's own spacing the gap around stays the wider one, which is what "nothing lost" asks; criterion 10 checks it | |
| 12 | Accepted | Criterion 8: "it says so, and the foundations choose" | |
| 13 | Accepted | The point of difference is marked as proposed, and placed on the cover and in the tool | |
| 14 | Accepted | The page of Ant Design, read the same day: "y = 8 + 8 * n" | |
| 15 | Accepted | "Predicts", with the limit of 1.59 | |
| 16 | Accepted | Measured again from ink to ink: 22 and 31 px inside, 257 between, on the crop at 300% | |

No finding was rejected, so nothing was sent back. The case of the critic for the runner-up went into the table of "The idea", and to the user.

## Sources

- Personal Brand → Main, read through the Figma MCP on 2026-12-23: Strategic Foundations `596:198`, Visual Alignment `596:3077`, Visual Exploration `707:37` and `707:62`, the application rules `707:79`.
- `.ai-docs/reports/research/2026-12-23-landscape-space-and-shape.md`; `.ai-docs/reports/briefs/2026-12-23-type-language.md`; the renders of route C in `.ai-docs/reports/directions/2026-12-23-type-language/`; ADRs 0004 to 0007, 0009, 0018, 0030 to 0032, 0079.
- Kubovy, Holcombe and Wagemans, "On the Lawfulness of Grouping by Proximity", Cognitive Psychology 35, 71 to 98, 1998, from the repository of KU Leuven.
- Schroeder and Cenkci, "Spatial Contiguity and Spatial Split-Attention Effects in Multimedia Learning Environments: a Meta-Analysis", Educational Psychology Review 30, 2018, through the "Kurzreview 23" of the Clearing House Unterricht, Technical University of Munich.
- WCAG 3, Editor's Draft of 9 December 2026: "Blocks of content available (minimum)", "Layout reflow supported".
- The guides of Ant Design ("Proximity"), Atlassian ("Spacing") and Carbon ("Spacing"), read on 2026-12-23.
- The 26 pages of "Positioning", the 23 whose headings and the 11 whose captions were measured, each opened in Chromium 159 on 2026-12-23; their addresses are in `source/measures.json`.

Not verified: the full text of Schroeder and Cenkci; whether distance or a frame wins when the two disagree, which no source read measures; how the value "twice" looks on a page, since none is drawn yet; how hiring managers and technical leads check a claim.
