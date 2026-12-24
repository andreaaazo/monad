<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Brief of the composition of covers, decks, A4 pages and brand works, 2026-12-23

- Skill: /strategia-definisci
- Commit: `d623ee5e9574` (Monad)

## Summary

- Problem: Monad has a signed colour and a signed type, and nothing says how a cover, a slide, an A4 page or a brand work is composed: what it must show, what it may leave out, where the artwork stands.
- Proposition: **a person who meets one piece of Monad's work knows what it claims, and how far it holds.**
- Idea: **Every cut keeps the crest.**
- Level: normal: every later skill builds on a brief, and no shipped platform changes.

Terms. A *piece* is one cover, one slide, one A4 page or one brand work. A *brand work* is artwork with no result to prove: a wallpaper, a lock screen, a hero image, a cover without a result. *Composition* is what a piece shows, in what order, and where. The *crest* is, as in the signed colour idea, the one thing that matters.

## The request

As the user gave it: `/strategia-definisci armorer/.ai-docs/reports/research/2026-12-23-landscape-level-references.md`. That research found the missing level references of decks, covers, A4 pages and brand compositions "for the next brief".

The problem behind it: these four are the pieces of the work that leave the place where it lives. Strategic Foundations names them among the touchpoints: application package, social media, presentations and pitch decks, wallpapers and lock screens. It serves the people who meet Monad there first, and whoever makes the next piece. If it succeeds, a person who sees one piece, and nothing else, can say what was found, against what, how far it holds and whose it is.

| Part of the request | Verdict | Evidence |
| --- | --- | --- |
| The four media need a brief of their own | holds | the signed routes rule colour and type; the critic of the colour route called its brand cover "its weakest part" for coherence (`.ai-docs/reports/directions/2026-12-20-colour-language.md`) |
| The four are one subject | holds: each is met away from the rest of the work | "Audience and insight" |
| Level references are enough to compose | does not hold: each chosen image has faults, and no deck joined its two halves | the research, findings 3 to 6 |

| Question | Answer of the user, 2026-12-23 |
| --- | --- |
| What does the brief cover? | First: one brief for space, grid, shape, data, icons and motion together. Then changed, in another session, and confirmed here: only the composition of the four media; each of the other parts has its own brief |
| Which work do the routes show? | "It must not be bounded to monados. Something else, invented by you": a controller that waters a garden by what the soil measures, against a timer |
| Which artwork may they use? | The owner's artwork as it is, and new fields of lines in the same matter, each approved by the owner |

## Audience and insight

People, by Strategic Foundations (`596:198`): technical leads, engineering and hiring managers, "looking for evidence of technical depth, ownership, judgment, execution"; founders and deep-tech teams; developers, researchers and technical communities, "looking for useful knowledge, transparent reasoning, authentic technical work, and well-documented decisions". And whoever makes a piece: today the owner.

Insight, **assumed**: **a person makes up their mind on the piece in front of them, and does not go back for the proof.** So a link to the proof is not a proof: what the piece leaves out counts, for that person, as never said.

No source shows this for technical readers and Monad's four media. What stands beside it:

- By analogy, a cover: in a study of links to five news outlets on Twitter in one month of 2015, "59 percent of all links shared in their sample went unclicked"; one of its authors: "People form an opinion based on a summary, or summary of summaries, without making the effort to go deeper" (Columbia University on Gabielkov and others, 2016). It counts clicks on news, not covers nor engineers, and the paper itself could not be opened here.
- By analogy, a slide: "When engineering analyses and risk assessments are condensed to fit on a standard form or overhead slide, information is inevitably lost", wrote the board on the loss of Columbia (volume 1, 2003, page 191). On the slide it studied, the key fact was there, "only at the bottom", and "it is easy to understand how a senior manager might read this PowerPoint slide and not realize that it addresses a life-threatening situation". So it is not enough that a limit is on the piece: it must not sink.
- On the works, not on people: both of the best covers found need their article. One does not say what its two lines are, the other what its number measures. Of 94 covers, 11 show data, and on one of them the title states the result (the research, "A cover in a feed").

The study that would test it: five seconds with one piece at a time, then "what was found, against what, on how many?", asked of technical leads and hiring managers. The user has deferred every study with people.

What changes: a piece is not a door to the proof. It carries the whole claim with its limits, or it claims nothing.

## Positioning

- For: technical readers who judge work by its evidence.
- Frame of reference: the covers, decks and reports of engineering-led companies, analysts and research bodies.
- Point of difference: the proof travels with the claim, at a size that can be read, on every piece.
- Reason to believe: the signed type already ties the size of a claim to the lines that prove it (ADR 0032), and its sizes leave room for all of it on the smallest piece. In a trial on a cover of 1200 × 630, the claim in Barlow 500 at 158 px, as tall as its two lines of 56 px, stands with its comparison, sample, limit, the violet node, two named bars, the place of the method, the name and the words "Sample: invented data". Everything is inside margins of 56 px, and at 390 px the smallest text is 18 px.

![Trial of a cover that holds the whole claim, at 1200 and at 390 px: a wireframe for room, not a design](2026-12-23-composition-of-media/cover-trial.png)

The trial also shows the price: the cover is full. The node stands 6 px from the words beside it, so real words must be shorter still, and there is no room left for the artwork.

Where the best pieces found stand, seen again on 2026-12-23. The images are in `~/.local/share/armorer/references/`.

| Piece | States a finding | Says what is measured, against what | Gives sample or limits | Smallest text of its proof, at the size of use |
| --- | --- | --- | --- | --- |
| `type-cover-vercel-kernel` | yes | in part: the two lines have no name | no | about 6 px |
| `type-cover-vercel-workflow` | no: a number | no | no | about 8 px |
| `type-deck-evans` | yes, in the second line | yes | yes | 13.3 px |
| `type-deck-figma` | no: two numbers | yes | a note | 10.7 px |
| `type-deck-appleton` | yes | no data | no | none |
| `type-resolution-page` | yes | yes | source and notes, no interval | 8.6 pt |
| `type-nature-page` | yes | yes | yes, with the interval | about 7 pt |
| Monad, proposed | yes | yes | yes | 18 px; 12 pt on A4 |

No piece of the seven has the first three columns and a proof at reading size.

## Platform of the brand

Unchanged: purpose, five traits and five principles of the voice are in `.ai-docs/topics/design.md`. What the traits ask of a piece:

- **Confident, not boastful**: it claims what it proves, says how far that holds, and is silent on the rest.
- **Precise, not inflexible**: the same figures and the same words on the cover, the slide and the page.
- **Serious, not closed**: a person outside the field understands what was measured.
- **Ambitious, not status-seeking**: the comparison is with the usual way, not with a weak rival.
- **Curious, not trend-driven**: no layout because decks look like that this year.

Main also refuses pieces "filled with unsupported claims or generic superlatives".

## Architecture of the brand

One brand over all: Monad (ADR 0005). Every product takes the same composition of a cover, a slide, a page; it varies its content and its name, never the order of the parts. No template carries the name of a product.

| Piece | Context and ground | Dials of Main, 1 to 7 |
| --- | --- | --- |
| Brand work, opening slide | Brand, on Void Black | sparse 3, energetic 5, expressive 6 |
| Cover | Brand, on Void Black (ADR 0007), with the content of Evidence | as Brand; where proof and expression conflict, Evidence wins (the user decided) |
| Slide | Evidence, light or dark | dense 5, quiet 2, functional 2 |
| A4 page | Evidence, light | as the slide |

## The idea

**Every cut keeps the crest.**

- *A cut*: a cover, a slide, a page and a wallpaper are pieces cut from one work, closer or wider around the same point.
- *The crest*: in a piece that proves, the whole claim: the finding, what it is compared with, the unit, the sample and the limits. In a brand work, a place where the lines gather and take the light; there may be more than one.
- *Keeps*: whatever is left out, a crest is whole. A small piece holds fewer things, never smaller ones.

The chain:

- Fact: Main shows one field of lines on two displays: "Keep the initials inside the line pattern. Leave the upper left clear on the main display. Continue the pattern without the mark on the second display" (`596:3077`). The second is still the same work: "The same lines continue without the initials" (`707:37`), and it has lit crests of its own.
- Reading: a piece of the field is still the field without the mark, because it holds a lit crest and the dark intervals around it ("Let the darker intervals separate each crest", `707:37`).
- Form: a piece that proves has one crest, and from the cover to the page the crest stays while more of the work comes in around it. A brand work has at least one lit crest, with dark intervals around it, and seems to go on past its edges.

| Alternative | Loses because |
| --- | --- |
| *Every piece is a front page*: the finding, then where to read the proof. The strongest rival: it is what the best cover seen does, and it leaves room for artwork | the sample and the limits stay inside, and the trial shows that they fit on the smallest piece |
| *One poster, four sizes*: the same layout, scaled | `.ai-docs/craft.md`: a layout is recomposed for each size, never scaled; at 390 px its proof would be the 6 to 8 px of the covers seen |
| *One step on each slide*: the deck as a slow argument | a slide met alone claims a part, and nobody sees which |

What decided: the smallest piece. Each line was put to a cover seen at 390 px; the chosen one says what stays when almost everything goes, and the trial shows that it can.

Where it is weak: any careful publisher would agree with it. The crest, the field and the claim as tall as its proof make it Monad's, so the routes are judged with the names covered (criterion 11).

## Principles of the product

1. **The whole claim or none, over a part of it.** The finding, what it is compared with, the unit, the sample and the limits stand together; when they do not fit, the piece names its subject and claims nothing. Settles: the large number with no measure, the slogan on the opening slide, the superlative on a social cover, "the details are in the article".
2. **One subject over parts of equal voice.** In a piece that proves, one thing is seen first, and the rest is there for it. Settles: two figures of the same size, a row of four equal cards, everything centred. Two results compared are one subject.
3. **The same place over the best place for each page.** In a deck, on the slides that prove, the claim starts at the same corner, its proof hangs on the same axis, and the name stays where it is; from the cover to the page the order is the same. Settles: a new layout for each slide, a cover made like an advert. A slide that would look better otherwise pays the price.
4. **Proof or artwork, over both on one piece.** A piece that proves shows the shape of its result; a piece that opens shows the artwork. Settles: the field of lines behind a slide, a title across the crests, a cover that does half of each. Main: "Keep abstract imagery distinct from charts and diagrams." The user accepted its price: a cover with a result has no artwork, and is recognised by its type and its node.

Inherited from the type (ADR 0030), and binding here: nothing is shrunk to make it fit. What is left out goes in this order: first the artwork, then the shape, then the method, which leaves the address where it is.

What stays on each piece:

| | Cover with a result | Slide that proves | A4 page | Opening slide, cover without a result, other brand works |
| --- | --- | --- | --- | --- |
| The finding, and what it is compared with | yes | yes | yes | nothing is claimed: the name of the subject |
| Unit, sample, limits | yes, in the fewest words | yes | yes, with the interval when there is one | |
| A shape that shows the difference | one, the first thing to go after the artwork | one | one for each finding | never |
| The method | where to find it | where to find it | on the page, or where to find it | |
| Artwork | none | none | none | the owner's artwork, or a new field |
| Whose it is | Monad | Monad and the owner's name | Monad and the owner's name | Monad, but on a device of the owner; on an opening slide the owner's name too |

## Accessibility target

Unchanged: WCAG 3, Editor's Draft of 9 December 2026; contrast by APCA, `apca-w3` 0.1.9; ARC Gold, Public Beta Draft of 12 March 2023; Lc 45 for graphical objects (ADR 0006); the text values of ADR 0031. The licence of `apca-w3` was settled by the user.

What it asks here:

- Sizes on the canvas: 56 px on a cover of 1200 seen at 390; 27 px on a slide of 1920 seen at 1280; 12 pt on A4.
- A cover and a brand work are images: the page that shows a cover carries its finding, figures and limits as text, and its text alternative says them too. A brand work is marked as decorative, or described when it is the subject.
- A deck and an A4 page are PDFs with tags, a reading order and a text alternative for each shape.
- The difference shown by a shape is also said in words.

## Success criteria

Checked on the renders of the routes at `/direzione-critica`, and on the first real piece of each medium. "The critic" is `critic-visivo` with an empty context: a stand-in for a reader, not a proof about people.

| # | Criterion | How it is seen |
| --- | --- | --- |
| 1 | **Whole, alone**: shown one cover, slide or page that proves, and nothing else, the critic says what was found, against what, in what unit, on how many, with what limit, and whose it is. All six, on each piece. With the words covered, the shape still shows which of the two is greater | one piece at a time, at its size of use |
| 2 | **Nothing shrunk**: text of a claim or a proof under the minimum of its medium: 0; a piece that leaves out its method says where it is | sizes read from the source and from the PDF |
| 3 | **Nothing half claimed**: sentences that claim without comparison, unit, sample or limits on the same piece: 0. An opening slide and a brand work claim nothing | the list of the sentences, made by the route and checked by the critic |
| 4 | **One subject**: on a piece that proves, the critic names the first thing seen, and it is the claim; two separate parts at the largest size: 0 | the first look, before any text is given; the sizes in the source |
| 5 | **The same place**: on the slides that prove, the start corner of the claim, the axis of its proof and the name stay within 1 px; the name is there on all; on cover, slide and page the order of the parts is the same | a script that reads their boxes |
| 6 | **Proof or artwork**: pieces that hold both: 0; the critic never takes the artwork for a chart | the renders |
| 7 | **The cut**: in each brand work there is at least one lit crest with dark intervals around it; the initials are whole or absent, never cut and never covered; the owner's artwork is never enlarged | the pieces side by side with the original |
| 8 | **The matter of a new field**: every pixel with a chroma above 0.03 is within 10° of the hue of Signal Violet, and near-full violet, within ΔEOK 0.08 of it, stays under 1% of the image | a script on the render |
| 9 | **One work**: the same result has the same figures, unit and words on every piece: 0 differences | a comparison of the text of the pieces |
| 10 | **The target holds**: every line of "Accessibility target" | audit of the pages and of the PDFs |
| 11 | **Monad's, and one hand**: with the names covered, the critic picks the pieces of a route as one family out of a sheet with pieces of three other brands | a sheet with the names covered |
| 12 | **The level**: beside the references of its row, each piece is at the excellent level, or it goes back; the deck has both halves, proof and composition | side by side |
| 13 | **On paper**: the owner prints the A4 page and reads all of it | one printed page |
| 14 | Later, when the user allows studies with people: the test of five seconds | |

Criterion 8 was tried on the owner's two wallpapers, in the render of `707:37` at 2000 px: all such pixels are within 10°, and near-full violet is 0.93% and 0.59%. The colour brief had measured 0.3 to 0.5% on another export, so the limit is set at 1%.

Tried before the sign-off, on a case that must pass and one that must fail:

| # | Passes | Fails |
| --- | --- | --- |
| 1, 3 | the trial of the cover | `type-cover-vercel-workflow`: "5.7x faster", and not what was measured, nor on how many |
| 2 | the trial: 18 px at 390 | `type-deck-evans`: 13.3 px at 1280 |
| 4 | the trial: one size of 158 px | `type-deck-figma`: two numbers at 100 px |
| 7 | the two wallpapers | a phone cut of the Monogram: the initials do not fit whole, and the strips beside them have no lit crest |
| 8 | the two wallpapers | `catppuccin-home`: its quiet marks spread over 142° of hue |
| 12 | none yet | `type-deck-evans`, a good deck |

5, 6, 9, 10, 11 and 13 need the pieces of a route, and are tried on the first one. On 1 and 4 the reader was the author, not a critic who had not seen the piece.

Cover: the proposition, 1 and 3; *a cut*, 5, 7 and 9; *the crest*, 1, 4 and 7; *keeps*, 1, 2 and 3; principles 1 to 4, in order: 1 and 3; 4; 5; 6. Media: cover 1, 2, 3, 4, 12; deck 1 to 5, 12; A4 page 1, 2, 3, 4, 12, 13; brand work 6, 7, 8, 11, 12.

## Level references

The first four rows were signed by the user on 2026-12-23, and are in `.ai-docs/topics/design.md`. The good and excellent ones were seen again for this brief. They set a level, never a form to copy.

| Medium | Ordinary | Good | Excellent | Where the jump lies |
| --- | --- | --- | --- | --- |
| A cover in a feed | `type-cover-cloudflare` | `type-cover-github` | `type-cover-vercel-kernel` | from a cover where all is of one weight, to one that rises. Past it: the two lines named, the proof at 18 px |
| A deck | `type-deck-ordinary` | `type-deck-evans` | `type-deck-figma` for its proof, `type-deck-appleton` for its composition | from a title alone, to a finding with its proof smaller, to a claim with its proof at reading size. Past it: both halves on one slide |
| A document page, A4 | `type-arxiv-page` | `type-resolution-page` | `type-nature-page` | from a legend that labels to one that proves. Past it: the interval at 12 pt |
| Colour in a brand work | `catppuccin-home` | `linear-home` | `modal-home`, for its colour only | from colour as mood to one hue that holds field and crest |
| Composition of a brand work | missing | missing | `oxide-home`, for its composition only | from many subjects of equal voice to one large subject with the dark around it |

The last row is new (the user decided). Not taken from `oxide-home`: the terminal window, the small text, the row of logos. Its two missing cells are found before the first crit of a brand work. The owner's artwork is the matter of a brand work, never its level: a route that uses it would be measured against itself. `modal-home` was chosen for its colour only.

## Mandatories

- Signed and not reopened: the colours (ADR 0018), the route Paper and hairline (ADR 0007), the four families (ADRs 0028, 0029), the type brief and its route (ADRs 0030 to 0032); one violet node, for one meaning, in a view; glow and gradients in artwork only.
- The owner's artwork stays as it is, never enlarged: nothing over the initials or the crests. Type and layout never imitate its lines (the user decided).
- A new field of lines has the same matter: parallel lines on Void Black, violet on the crests only. The owner approves each. A stack of level lines with peaks in the middle is avoided: it is known as the plot of the pulsar CP 1919 on the cover of Joy Division's *Unknown Pleasures*.
- The renders that hold the owner's artwork stay outside the repository, which is public (the user decided).
- The work shown in the routes is **invented** (the user decided): a controller that waters a garden by what the soil measures, against a timer. One set of data, made by a script with a fixed seed, feeds every piece; it holds 24 beds over 60 days, one result better than the timer and one worse. Every piece that shows it says "Sample: invented data" at reading size. It tests a form, proves nothing about Monad, and is never published as work.

What is supported, unchanged but for the last line:

| What | Values |
| --- | --- |
| Covers | 1200 × 630, seen from 390 px |
| Decks | 1920 × 1080, seen from 1280 px, as PDF |
| Pages | A4 as PDF, on screen and printed |
| Language, gamut | English; sRGB |
| Brand works | wide: 2048 × 1152, the size of the owner's two wallpapers. Phone: 780 × 1688, 390 × 844 at scale 2, from a new field drawn at that size. The Monogram cannot give it: the initials take about 1,100 of its 2,048 px, a phone cut has at most 532, and the strips beside them have no lit crest. The Open field would have to be enlarged 1.47 times |

### What this brief waits for

These parts have their own brief, in their own worktree (the user decided). This one uses them and decides nothing of them.

| Part | What a piece needs from it | Until it is signed, the routes use |
| --- | --- | --- |
| Space and shape, `space-and-shape` | the units of margins and gaps, edges and corners | the spaces of route C of the type |
| Data, `data-language` | how a chart is drawn, its lines and labels | the parts of the signed colour foundations |
| Icons, `icon-landscape` | nothing: no piece here needs one | |
| Motion, `motion-landscape` | nothing: the four media are still | |
| Type foundations, `type-foundations-landscape` | the final sizes of claims and titles | the sizes of ADR 0032 |

The risk: several briefs can bring several ideas, while `.ai-docs/crit.md` asks that every element comes from one. This brief keeps the words of the two signed ideas, the field and the crest, and its routes are looked at beside the others before the foundations.

## Deliverables and sign-offs

1. This brief: signed by the user.
2. `/direzione-esplora`: three routes, each from its own lever, on the same invented content: one cover with a result; three slides in a row, the opening, the result, and where the controller is worse; one A4 page with a finding, its shape and its method; one wide brand work with the owner's artwork, and one new field, wide and for a phone. The user chooses one: ADR.
3. `/sistema-progetta`: the composition of each medium as the parts of the system, once space, data and type have their foundations. Signed: ADR.
4. `/direzione-critica` at the full level, before any build.

## Non-goals

- Space, shape, data, icons and motion: their briefs decide them.
- Pages on the web, documentation and interfaces: they are not cut from the work, they are its place.
- The content of the CV: only the owner can write it. The A4 page here is a report.
- The monados shell and any one application (the user decided); a new mark; templates for an office program.
- Studies with people (the user decided).
- The "Proposed first trial" of `README.md`, a cover for the monados boot benchmark whose artwork has one focal point: it stays as it is. By principle 4 that cover names the benchmark and gives no result, which stands in the Evidence example beside it.

## To decide

Asked and answered on 2026-12-23. The scope, the invented work and the artwork were asked before the draft: "The request".

| # | Question | Recommendation | Answer of the user |
| --- | --- | --- | --- |
| 1 | A cover with a result has no room for the artwork: do you accept covers without it? | yes: the artwork goes on covers without a result, wallpapers, hero images and the opening slide | yes: the proof or the artwork |
| 2 | Which name signs a piece that travels alone? | Monad on every piece; on a deck and an A4 page the owner's name too | as recommended |
| 3 | What sets the excellent level for the composition of a brand work? | `oxide-home`, for its composition only | as recommended |
| 4 | Four lines for the bars, below | add them | yes to the four |
| 5 | The sign-off of the brief | sign | "Yes, I sign it" |

The lines of question 4, written in this run:

| Line | Where | The fault it would have caught |
| --- | --- | --- |
| "Tried criteria: before the critic, each success criterion is tried on a real case that must pass it, such as the owner's work or a trial at the signed sizes, and on one that must fail it; the brief names both." | `.claude/skills/strategia-definisci/SKILL.md`, "Role and bar" | findings 1, 5, 6 and 7 |
| "A source about other people, or another medium, is an analogy: it leaves the insight assumed." | the same, "Evidence before opinion" | finding 4; the same class as finding 9 of the colour brief and finding 1 of the type brief |
| "A level reference is the work of others: the owner's own work is the matter, never the level." | the same, "References that are seen" | finding 8; the same class as finding 11 of the colour brief |
| "A quote is one run of words, found in its source by a search: words left out are marked, and two passages are two quotes." | `.ai-docs/sources.md`, "Rules" | finding 3 |

The last three were asked after the sign-off, not before it as `.ai-docs/skills.md` asks. They change no line of the brief. No case of an evaluation can hold any of the four yet: this skill has none in `.ai-docs/evals/`.

## Independent critique

- Level: normal, because every later skill builds on a brief and this one changes no shipped platform.
- Critic: `.claude/agents/critic.md`.
- Count: 12 findings: 12 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 145,698 tokens, 2 minutes.

The critic read the draft before its corrections, so its line numbers and its criteria are those of that draft.

### Brief

You judge a creative brief before the user signs it. You did not write it.

The work: the draft `~/.claude/jobs/2a52c419/tmp/brief/draft.md`, whole. Its evidence: `~/.claude/jobs/2a52c419/tmp/brief/evidence/` (page 191 of the Columbia board, the release on the study of shared links, the trial of the cover), the research `armorer/.ai-docs/reports/research/2026-12-23-landscape-level-references.md`, and the images in `~/.local/share/armorer/references/`: `type-cover-vercel-kernel`, `type-cover-vercel-workflow`, `type-cover-github`, `type-cover-cloudflare`, `type-deck-ordinary`, `type-deck-evans`, `type-deck-figma`, `type-deck-appleton`, `type-arxiv-page`, `type-resolution-page`, `type-nature-page`, `modal-home`, each with `-2026-12-23.png`. The owner's artwork: `~/.claude/jobs/2a52c419/tmp/figma/cp.png`, with `alignment.png`, `s1.png` and `s2.png`, frames of the Figma file Main.

The request, as the user gave it: `/strategia-definisci armorer/.ai-docs/reports/research/2026-12-23-landscape-level-references.md`. The answers of the user in this run, 2026-12-23: the brief covers only the composition of the four media, covers, decks, A4 pages and brand compositions; space and shape, data, icons and motion have their own briefs in other sessions and are named here as dependencies, never decided; the work shown in the trials is invented, not monados: a controller that waters a garden by what the soil measures, against a timer, always marked as invented data and never published as real work; the artwork is the owner's, with new fields of lines in the same matter, each approved by the owner.

Read first, from `~/Dev/monad/.claude/worktrees/level-references/armorer/`: `CLAUDE.md`, `.claude/skills/strategia-definisci/SKILL.md`. The bar: `.ai-docs/principles.md`, `.ai-docs/agency.md`, `.ai-docs/crit.md`, `.ai-docs/craft.md`, `.ai-docs/topics/design.md`, and the ADRs in force of the area `design` in `.ai-docs/decisions/`, above all 0005, 0006, 0007, 0018 and 0028 to 0032. The two signed briefs are in `.ai-docs/reports/briefs/`.

The question: does the brief hold? Is the insight true and not obvious, the proposition single, each principle a real trade-off, each success criterion observable, and does the brief ask what was asked, no less and no more? Check the numbers and quotes against the evidence, and the idea, principles and criteria against the accessibility target, the mandatories, the signed ADRs and the answers of the user. Find what is wrong. Each finding with evidence anyone can rerun, its gravity (blocking, important, minor) and the fix you would make.

By words only: no WebFetch, no long test, nothing written in the working tree. Do not open the Figma file, do not read `../assets/`, and do not read `~/.cache/armorer-research`, `~/.local/share/armorer/research`, `pull-requests` or `routes`.

### Reply

- Given: the draft whole, its evidence folder, the research, the Main frames and the reference images. I read the bar files you named, but `decisions/` only for 0005, 0006, 0007, 0018 and 0028 to 0032, and the two signed briefs only by search. Of the twelve reference images I opened seven: kernel, workflow, github, evans, figma, appleton, nature and resolution make eight with github; `type-cover-cloudflare`, `type-deck-ordinary`, `type-arxiv-page` and `modal-home` I did not open. Not given: the paper "Social Clicks", any render of a route, or the author's conclusions. I did not open the Figma file.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback.

**Verdict: the brief does not hold yet.** Its scope is right and most of its numbers reproduce. But its proposition promises more than its own table asks for, and its one proof that a cover can do this breaks the signed type.

`D:n` is a line of `~/.claude/jobs/2a52c419/tmp/brief/draft.md`.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The trial of the cover does not show that a cover can hold the crest under the signed type.** (a) It says it holds "claim, comparison, sample and limit", but its text has no limit, no name and no pointer to the method. The table asks for all three. (b) Its line height is 70/56 = 1.25; ADR 0031 asks 1.5 or more from three lines on. (c) Everything is 56 px, so nothing rises, and there is no claim as tall as its proof (ADR 0032). (d) It has five lines; ADR 0032 allows 2, 3 or 4. By the ADR 0032 formula, at 56 px on a line of 84, the claim is about 178, 298 or 418 px tall. Beside it, two or three lines hold about 54 characters. The trial's words after "38%" are already 68, before a limit, a name or a shape. **Fix:** redo the trial with a claim by the formula, line 84, a real limit, the name, the pointer and the shape. If it does not fit, say what a cover may drop, and change principle 1, the table and criterion 1 before the sign-off. | blocking | D:51; `evidence/fit.html`, `fit-cover.png`; ADR 0031 and 0032, Decision. Formula: ((n−1)×84 + 0.727×56)/0.7 | (a) to (d) verified; the character counts are inferred, from about 26 px a character and an estimated width of "38%" in Barlow, which is not installed | a cover at 1200 × 630 with every part the table asks, by the formula, at line height 1.5 |
| 2 | **The proposition contradicts the brief's own table.** "One piece … is enough to judge what it claims", and D:19 says the reader can say "how it was measured". Yet the table puts the method elsewhere on the cover and the slide, and allows that on the page. Criterion 1 never asks for the method. A reader with the result, the sample and the limit knows what is claimed, but cannot judge how it was obtained. This is a claim bigger than its proof. **Fix:** narrow it, for example "one piece of Monad's work says what it claims, against what, and how far it holds". Then align D:19, or put the method in a few words on each piece and in criterion 1. | important | D:19, D:130, D:165, Summary | verified | a reading of "judge" that needs no method, written in the brief |
| 3 | **The Columbia quote is spliced, and does not support its bullet.** "Only at the bottom of the slide…" comes from an earlier paragraph on the page. The draft puts it after "life-threatening situation." inside one pair of quotation marks, with no ellipsis. The board says information is filtered out "as information gets passed up an organization hierarchy". It does not say that the speaker was missing. The key fact **was on the slide**, at the bottom, under six levels of hierarchy. So the page proves that a proof can be present and still sink, which is the insight of the signed type brief. It does not prove that the proof stays behind. **Fix:** quote the two passages apart and in order, state the board's cause, and use the page for principle 3 and criterion 4. Mark "read without its speaker" as assumed. The page's caption, "also were circulated as e-mail attachments", supports only that the slides travelled. | important | `pdftotext -layout evidence/caib-191.pdf -`; D:40 | reproduced | the two sentences adjacent in the report |
| 4 | **The insight is more assumed than "partly".** The study counts shared links that got no click. It does not measure covers, engineers, or whether a proof was missed. With finding 3, neither outside source shows that people judge these pieces without their proof. The third bullet is about works, not people, while `agency.md` asks for "a truth about people". That a piece alone lacks its context is also close to obvious. **Fix:** mark the whole insight assumed and keep the two sources as analogies. State it about the person, for example: they form their opinion on the piece and do not go back for the proof. Name the study that would test it. | important | `evidence/eurekalert-social-clicks.html`; `agency.md`, "Insight and idea"; D:36 to 42 | verified for the sources; "obvious" is a judgement | a source on technical readers and covers, slides or reports |
| 5 | **The Monogram cannot pass criterion 7 on a phone.** In the 2048 × 1152 wallpaper the initials span about x 470 to 1570, so 1,100 px. A 390:844 cut is at most 532 px wide, so they cannot be whole. The free strips beside them are about 470 and 478 px wide, and hold almost no lit pixel: the bright pixels are all between 50% and 80% of the width. So a cut without initials has no lit crest. A full-height phone cut is also enlarged 1.47 times to reach 780 × 1688 (scale 2). The Open field can give a cut, at the same enlargement. **Fix:** name which artwork is cut for which size, with the phone from the Open field or a new field. Ask the owner for a larger original, or drop "scale 2 or more". | important | `figma/cp.png`, share of pixels above 200 per tenth of width: 0.01, 0, 0, 0.04, 0.06, 3.71, 7.87, 4.25, 0, 0; D:171, D:210 | reproduced; coordinates read from the image, within about 10 px | an original larger than 2048 × 1152, or a phone cut that passes |
| 6 | **"Each piece has one crest with a quiet side" does not describe the owner's second artwork.** The Open field has at least four separate lit crests and no single quiet side. Main asks to "let the darker intervals separate each crest". The colour brief's critic already found this, in its finding 2: the wallpapers show many violet regions. So the form step of the idea, principle 3 and criterion 4 read against the artwork they are drawn from. **Fix:** for a brand work, ask for "at least one lit crest, with dark intervals around it". Limit "one subject" to pieces that prove. | important | `figma/cp.png`, lower half and its caption; the form step under "The idea"; D:119, D:168; `.ai-docs/reports/briefs/2026-12-19-colour-language.md:235` | verified | the owner naming one crest of the Open field as its subject |
| 7 | **Three criteria cannot fail, or fail correct work.** Criterion 11 passes when a piece is excellent "or the crit says what is missing", so it always passes. Criterion 4 forbids two separate parts of the same size and weight, which two paragraphs of an A4 page break. Criterion 5 asks that claim and proof not move by 1 px over the slides in a row. But the opening slide has no claim, and a claim's height changes with its 2, 3 or 4 lines. **Fix:** 11: "at the excellent level, or the piece goes back". 4: "no two parts share the largest size", as ADR 0030 says. 5: the same start corner and axis, on slides that prove; the name on all. | important | D:168, D:169, D:175; ADR 0030 and 0032; deliverable 2 | verified | none likely |
| 8 | **The level for the composition of a brand work is circular.** The draft takes the owner's `704:10` and `707:37` as the level, and a route must use that same artwork. The first brief's critic refused this (finding 11), and the research repeats "refused as circular". The research did not look for a composition reference and find none: it chose Modal for colour alone and wrote that `oxide-home` "composes better, with one large subject". The line also sits under "Signed by the user", but `design.md` has no such row. **Fix:** write "missing", or propose `oxide-home` for composition in "To decide". Keep the owner's artwork as the matter, not the level. | important | D:192; research, "Questions" and "The options compared"; `.ai-docs/reports/briefs/2026-12-19-colour-language.md:244` | verified | the user's signature on that row |
| 9 | **To decide 1 hides its real cost.** Principle 5, the table and criterion 6 already assume its answer. By finding 1, a proving cover at reading size will almost never have room for artwork, so "beside, or none" means none. Main lists covers among the places for artwork, and `README.md` asks for a benchmark cover whose artwork has one focal point. **Fix:** ask it openly: "a cover with a result will usually carry no artwork: do you accept it?" Mark principle 5 as depending on the answer. | important | `figma/alignment.png`, "Usage"; `README.md`, "Proposed first trial"; D:121, "To decide" 1 | verified; "almost never" is inferred from finding 1 | a cover with proof and artwork, both at the signed sizes |
| 10 | **Principle 1 mostly repeats a signed one.** ADR 0030 already has "the proof at reading size over a page that looks clean", and "words are cut or moved, never shrunk". What is new is the list of what is never cut, and that list leaves no way out when it does not fit. **Fix:** make the order of sacrifice the principle: artwork first, then the shape, then the method. Say what happens when the five parts still do not fit: no cover with a result, only a cover that names its subject. | minor | D:117; ADR 0030, Decision and Risks | verified | a dispute it settles that ADR 0030 does not |
| 11 | **"Cut" has two opposite meanings.** In the idea, a cut is a piece. In principle 1, "cut whole" and "never cut" mean removed, and criterion 7 uses both. A stranger could read "Every cut keeps the crest" as "every deletion". **Fix:** keep "cut" for the piece, and write "left out" for what is removed. | minor | D:93, D:117, D:166, D:171 | verified | none likely |
| 12 | **Two checks proposed by the research are dropped without a word:** that a cover's proof still works with its labels covered, and the share of one hue in field, marks and crests. **Fix:** add them to criteria 1 and 7, or say why not. | minor | research, "Opportunities" | verified | a line in the draft that rejects them |

- **Runner-up:** *Every piece is a front page*. It is honest about what a cover can do: state the finding and its comparison, then say where the proof is. The draft's own table does this for the method. The best cover found, the kernel's, works this way, with one thing that rises and a shape that reads without its labels. It also leaves room for the artwork Main wants on covers. It loses on the insight, which is itself assumed. The draft should reject it on a trial that respects the signed type, not on the sentence that "any publisher could sign it": the draft admits the same weakness for its own line.

- **Right as it is:**
  - Scope: four media only. Space, data, icons, motion and type foundations are named as dependencies, and monados is out.
  - The invented work is marked on every piece, fed by one data set, and never published as work, as the user decided.
  - The 59% and the Legout quote are exact, and the limits of that study are stated.
  - 11 covers of 94 with data, and one whose title states the result, match the research.
  - The sizes of use are right: 56 px at 390 is 18.2 px, and 27 px at 1280 is 18 px. Five lines of 70 do take 350 of 518 px.
  - The positioning table agrees with the images I opened. No piece has the first three columns and a proof at reading size.
  - The dials of Brand and Evidence, the Main quotes on the two displays, and the 2048 × 1152 size match the frames.
  - "Its weakest part", for coherence, is in the colour route's report.
  - "Evidence wins" between contexts is a decision of the user (ADR 0030).
  - Principles 2, 4 and 5 are real trade-offs, each with a dispute it settles.
  - The colours, the families, ADR 0007 and the accessibility versions are not reopened.

Nothing was written in the working tree.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted, blocking | The trial was made again: the claim at 158.2 px by the formula, for two lines of 70, with the sample, the limit, the node, the shape, the method and the name; nothing outside the margins, 18.2 px at 390 (`source/cover-trial.mjs`). ADR 0031 asks 1.5 "from three lines on", so two lines may take 1.25. It fits, with no room for artwork | bar: "Tried criteria", in "To decide"; this finding is its case |
| 2 | Accepted, important | The table did put the method elsewhere. The proposition now says "what it claims, and how far it holds", and the sentence under "The request" asks no method | work: a promise written before the table that measures it |
| 3 | Accepted, important | `pdftotext` reran, and the page was looked at: the two passages are in two columns. They are quoted apart, and the page now shows a fact that sank | bar: the line on quotes, in "To decide"; this finding is its case |
| 4 | Accepted, important | The release and `.ai-docs/agency.md` read as the critic says. The insight is assumed whole, is about the person, and its two sources are called analogies | bar: the line on analogies, in "To decide" |
| 5 | Accepted, important | Measured again: the same shares per tenth of width; a phone cut is 532 px wide and enlarged 1.47 times. The phone takes a new field, and the owner's artwork is never enlarged | bar: "Tried criteria" |
| 6 | Accepted, important | The Open field has its light in several places: 0.5 to 3.3% of the pixels in six of its ten vertical strips. The form step, principle 2 and criterion 7 ask "at least one lit crest" of a brand work, and one subject only of a piece that proves | bar: "Tried criteria" |
| 7 | Accepted, important | The three criteria are written again as proposed, now 12, 4 and 5; each names a case that passes and one that fails, or waits for the first route | bar: "Tried criteria" |
| 8 | Accepted, important | Finding 11 of the colour brief says the same. The owner's artwork is the matter; the user chose `oxide-home` for the level, and the two other cells are missing | bar: the line on the level, in "To decide"; its class came back |
| 9 | Accepted, important | The trial leaves no room. The question was asked with its price, and the user accepted it; principle 4 says so | work: a question asked without what it costs |
| 10 | Accepted, minor | ADR 0030 holds that line. The principle is now "The whole claim or none", with the order of what is left out |  |
| 11 | Accepted, minor | "Cut" is only the piece; what is removed is "left out" |  |
| 12 | Accepted, minor | The words covered are in criterion 1, the hue in criterion 8, which was tried on the two wallpapers |  |

The runner-up, *Every piece is a front page*, is in "The idea" as the strongest rival, and loses on the new trial instead of on a sentence.

### Rebuttal

No finding was rejected, so nothing was sent back.

## Sources

- Figma, *Personal Brand → Main*: Strategic Foundations `596:198`, Visual Alignment `596:3077`, Visual Exploration `707:37`; read on 2026-12-23 through its MCP server.
- `.ai-docs/reports/research/2026-12-23-landscape-level-references.md`, and its images, seen again.
- Columbia Accident Investigation Board, *Report*, volume 1, August 2003, page 191, from nasa.gov, read on 2026-12-23.
- "New study highlights power of crowd to transmit news on Twitter", Columbia University, on EurekAlert, June 2016, read on 2026-12-23.
- Scientific American, "Pop Culture Pulsar", on the cover of *Unknown Pleasures*, read on 2026-12-23.
- The trial of the cover: HTML in Inter 500 at 56 px on two lines of 70 and Barlow Medium 1.408 (`google/fonts`) at 158.2 px, by the formula of ADR 0032, rendered in Chromium 159.0.8154.58 at scale 1. Its source is `source/cover-trial.mjs`, beside the image.

Not verified: the paper of Gabielkov and others, "Social Clicks" (2016), whose archive refuses an automated reader; how a deck of Monad is really passed on; any piece on paper.
