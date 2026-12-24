<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Brief of the motion language of Armorer, 2026-12-23

- Skill: /strategia-definisci
- Commit: `2cb4866822578b2592a8d0097135b9c5558d7b65` (Monad)

## Summary

- Problem: nothing says what may move in Monad's work, why, for how long, and what is left when it stops. Each component would choose for itself.
- Proposition: **in Monad's work, what moves is what changed.**
- Idea: **The field holds, one line moves.** Its test: stop it anywhere, it still reads.
- Level: normal: every later skill builds on a brief, and no shipped platform changes.
- Signed off by the user on 2026-12-23.

## The request

As the user gave it: `/strategia-definisci .ai-docs/reports/research/2026-12-23-landscape-motion-design-systems.md`. The research compared nine guides, twelve scales and ten dialogs, and the user took three choices on it (ADR 0036): one set of durations and curves by role, dosed by context; with reduced motion, movement and scale go and a short fade stays; a chart does not move between two states for now.

The problem behind it: a set of durations says how long, never whether. Without a rule for what may move, the set would only make needless motion uniform. The brief serves the technical readers of Monad's work, and whoever builds a Monad artefact. If it succeeds, a reader who sees something move can trust that something changed, and a builder can say of any motion whether it stays.

*Reduced motion* is the setting of the operating system by which a person asks for less movement. A *curve* is how a change is spread over its time. A *cut* is a change made in one frame: it is no motion.

| Part of the request | Verdict | Evidence |
| --- | --- | --- |
| One set, dosed by context | holds: the user's decision; this brief says what the dose changes ("Architecture of the brand") | ADR 0036 asks it: "the brief says what the dose changes, the duration, the curve or how often motion appears" |
| Main has three purposes: show a change, guide attention, explain how parts connect | the first holds whole. The other two are served only through a change: attention goes to what changed, and a connection shows in where a thing comes from | Main, `596:861`; the insight below; the user decided, "To decide" |
| The answer to an action, which seven of nine guides name, is a fourth purpose | does not hold: it is the first one, when the reader causes the change | the research, finding 1 |
| Character is a purpose of its own | does not hold, but for one moment in Brand | the user, below; Main refuses what is "Decorative without conceptual or functional purpose" (`596:823`) |
| Motion only matters where things move | does not hold: covers, slides and A4 pages stay still, and speak the same language as pictures | the user, below; the motion reference of Main (`618:1356`) is a still poster |

| Question | Answer of the user, 2026-12-23 |
| --- | --- |
| What should stay with a person who used a Monad page or interface? | A signature moment: in Brand one moment to remember; in Evidence and Product motion goes unnoticed, and only makes a change clearer |
| May the artwork, the lines and the monogram, move on the web? | Once, then still: on arrival the lines gather into the monogram, within 5 seconds. With reduced motion it is still and complete from the start |
| Where does anything move from the start, beside web pages and interfaces? | Nothing else: covers, slides and PDF stay still |
| What do we take from the reference "Motion behavior", the poster KEEP GOING? | Motion in a still image: intervals that close up tell speed and direction with no animation |

## Audience and insight

People, by Strategic Foundations (`596:198`): technical leads, engineering and hiring managers; founders and deep-tech teams; developers, researchers and technical communities. And whoever builds a Monad artefact: today the owner.

Tasks and context, assumed from the touchpoints: checking a result; reading documentation; choosing a run in a list and seeing what became of it; meeting Monad for the first time, on a computer or a phone.

Insight: **what moves is hard to miss, even at the edge of the view; a change whose own signal is covered is hard to find.** So a movement is a strong word, and a page that says it for nothing has none left for the change that matters.

- Hard to miss: beside a task, people missed less than 2% of the icons that moved; of those that changed colour they missed 6% near and 25% at the edge of the view (Bartram, Ware and Calvert, 2003; 12 students, told to watch for them).
- Hard to find: in photographs that alternated with a blank of 80 ms, a change in a secondary part of the scene took 10.9 s to find on average; with the blank removed, 0.9 s (Rensink, O'Regan and Clark, 1997; ten people in each experiment). The blank covered the "localized motion signals" of the change.
- What travels costs the most: "Traveling motions ... are substantially more distracting than anchored motions", by ratings on a scale of five; the task, reading a text or playing, changed the ratings less than the authors expected (Bartram and others).
- Against it: those 0.9 s are a cut, so a change that is alone is seen with no animation. And Bartram's paper reports that "it may not be motion per se that attracts attention, but rather the appearance of a new object". So motion is not there to be noticed: it earns its place when it says where a thing came from and what it became.
- **Assumed**: that on a page other movements cover a change as the blank did; that Monad's readers lose what changed in the interfaces they use, and trust more a page where only changes move. The study that would test it: people say what changed after an update, in the same view with and without other motion. The user deferred every study with people.

## Positioning

- For: technical readers who judge work by its evidence.
- Frame of reference: the sites and tools of engineering-led brands, and the pages where they prove their work.
- Point of difference: the words are there from the first frame, one thing moves once, and then the page is still.
- Reason to believe: the main artwork is a movement told by still lines. "If the lines move, each fold should remain clear when paused" (`707:78`).

Measured on 2026-12-23: the first window of each page, in Chromium 159 at 1440 × 900, a frame each half second with nobody touching it. The number is the share of the window that changes between 5 and 13.5 s after the page has loaded.

| Home page | Its words | Still changing | With reduced motion |
| --- | --- | --- | --- |
| Cloudflare | at once, but for its menu, there after 1 s | 0 | 0 |
| Teenage Engineering | at once | 0 | 0 |
| Linear | whole after 1 s; at rest from 3.5 s | 0 | 0 |
| GitHub | typed, whole after 3 s | 0.1% | 0 |
| Vercel | at once | 0.4%: a light around its mark | 0 |
| Oxide | at once | 6.2% | 5.6% |
| Modal | at once | 12.7% | 0 |
| Stripe | at once | 30.3% | 0 |
| Raycast | they fade in | not comparable: two frames in that time | 0 |
| Monad, proposed | at once | 0 | 0 |

- Reading: of these nine, those with a moment to remember make the words wait for it (Linear, GitHub, Raycast) or never let it end (Stripe, Modal, Oxide). Cloudflare and Teenage Engineering come to rest, with no such moment. Vercel is the nearest: words at once, and one small light that does not stop. None of the nine has the words at once, one moment, and then rest: that is Monad's place.
- Of nine pages that prove, seven are at rest after 5 s, and five of them never move: the posts of Linear and Cloudflare, an article of Distill, Dan Luu, a paper on arXiv. Those of Stripe and Vercel settle before. Gwern's toolbar folds itself away, and Ciechanowski's watch runs because it is the subject, with too few frames to compare. So the category already agrees that proof stands still.
- Limits: nine pages chosen by hand, one load of each, on a machine with no graphics card, which makes heavy pages slow; the first window only; what appears on scrolling was not measured. Two pages were left out: Nothing, covered by a dialog, and the front page of Quanta, neither a brand nor a proof.

## Platform of the brand

Unchanged, from Strategic Foundations. Purpose: "I build because I enjoy turning difficult ideas into working systems that people genuinely use." What each trait asks of motion:

- **Ambitious, not status-seeking**: one moment that is hard to make and easy to read, never a show.
- **Precise, not inflexible**: a movement starts and ends at places that mean something, and answers at once.
- **Curious, not trend-driven**: the signature comes from the artwork, never from an effect of the year.
- **Serious, not closed**: nothing bounces, and every answer is felt.
- **Confident, not boastful**: a thing moves once. It does not ask to be looked at again.

Principles of the voice, as they bind motion: "Motion With Meaning" (`596:861`): "Use motion to show a change, guide attention or explain how parts connect. The meaning should stay clear when motion stops." "Luxury Through Restraint" (`596:851`): "Reserve the strongest accent for the detail that deserves the most attention."

## Architecture of the brand

One brand over all (ADR 0005). Products and modules share the one set of durations and curves, and vary neither. A token names the role of a motion, never a component, a product or a number. **The dose changes how often a thing moves, how long and how far, never the curve**: the curve is the voice, the dose its volume.

| Context | Dial of Main, Quiet to Energetic | What may move | How long | How far |
| --- | --- | --- | --- | --- |
| Evidence | 2 | only the answer to an act of the reader; data changes in one frame | the shortest step of the set | it does not travel |
| Product | 3 | the answer to an act, and what the system changed by itself: a run that ended, an error | up to 300 ms | up to one line of the text, 28 px |
| Brand | 5 | as Product, and the signature, once | as Product; the signature has its own duration | as Product; the signature stays inside the artwork |

Brand differs from Product by two things only: the signature, and still pictures that tell a movement. Its menus answer as those of Product (the user decided). Main puts the whole brand at 5 of 7 from Static to Kinetic: that energy is in the pictures. When two contexts want different things, Evidence wins (the user decided).

## The idea

**The field holds, one line moves.** Its test: **stop it anywhere, it still reads.**

- Fact: in the artwork a field of parallel lines fills the ground, and only where they pass through the initials do they bend: "Parallel lines shape both the monogram and the open field" (`707:78`). The same text asks that "each fold should remain clear when paused", and Main asks of all motion that "The meaning should stay clear when motion stops" (`596:861`).
- Reading: one line that changes is seen because the others do not. The stillness around a movement is what gives it its meaning.
- Form, as direction: the field is all that did not change, and it holds still, readable as before. The line is what changed: it moves alone, in place, once. In a still picture the line is the one out of its place, and the intervals tell the way: they close up where the movement goes.
- The signature follows it: the field of lines is whole from the first frame, and only the lines that make the monogram gather.
- The test covers more than a pause: a person who asked for less motion, a printed page, a slide, a cover, a screenshot. *Reads* means three things in any frame: what is changing can be named; no word shows through another word; what arrives has its words from its first frame, never an empty box.
- What the routes vary: what carries the change (a rule that draws itself, an interval that closes, a light that passes along a line), the curves and the steps, the signature, and how a still picture tells a movement.

The third column is the swap test (`.ai-docs/crit.md`): would it fit another brand as well?

| Idea | Says what may move | Monad's own | Says how it looks | Serves still media | One idea with colour and type |
| --- | --- | --- | --- | --- | --- |
| The field holds, one line moves (chosen by the user) | yes | its chain, from the artwork; the line alone would suit a careful brand | in part: a field and one line | yes: one line out of its place | yes: "hold the field, light the crest" and "one thing rises" |
| Stop it anywhere, it still reads | no | no: any careful animator could say it | no: it is a demand on each frame | yes, best of all | no |
| Everything is drawn by a line | no | yes | yes | yes | in part |
| Things have weight | no | no: any system with springs says it, and ADR 0036 took curves | yes | no | no |
| Nothing moves | yes | no | yes | yes | no |

- The second was the first choice of the draft, and lost on its own columns: it does not answer the problem, which is whether a thing may move. It stays as the test, and as principle 4.
- "Everything is drawn by a line" would draw a menu fifty times a day.
- "Nothing moves" is not beaten by evidence: a change that is alone is seen as a cut. It loses to choices of the user, ADR 0036 and the signature.
- The cost of the first: three languages now say almost the same sentence, and "line" is an image. In an interface the line may be a panel, a row or a mark.

## Principles of the product

1. **One change moves over the whole view moves.** When one thing changes, it moves and the rest holds. When everything changes, as with a new page, a theme or a new set of data, there is nothing to follow: it is a cut. Settles: sections that fade in as the page scrolls, lists that arrive one line after the other, pages that slide. It costs an entrance that many sites use to look alive.
2. **In place over from afar.** A thing changes where it is; if it arrives, it comes from what caused it, by a short way. Settles: a panel that crosses the window, a dialog that grows from a point.
3. **Nothing moves while nothing changes over a sign of life.** Settles: the spinner, the shimmer of an empty page, the dot that pulses, what plays by itself. A wait is said in words, with its measure when it has one and the time passed when it has none. It costs the reassurance of something that turns (the user decided).
4. **Every frame reads over a soft entrance.** What carries words arrives whole and opaque, from its first frame. Only what holds no words and covers none may fade: the veil behind a panel, a border, a mark, a fill, or words over empty ground together with all that is theirs. Settles: the dialog that fades in over the text of the page, the box that comes first and fills later. It costs the softness that nearly every library ships (the user decided).
5. **The reader's hand over the animation.** An act is answered in the next frame, and never waits for a motion to end; a new act takes over the one that runs. What leaves is never slower than what came. The more often a motion is met, the shorter: what a key moves, the focus and the text typed are cuts. Settles: 400 ms of elegance on a menu opened fifty times a day.

"Moves" means any change spread over more than one frame: of place, size, shape, colour or opacity. "Changes" means that the content or a state is different afterwards: a page that loads or scrolls has not changed.

**The signature is the one exception to the proposition**, granted by the user: it plays when a page opens, and nothing has changed. It serves the third purpose of Main, to explain how parts connect: the monogram is made of the lines of the field. It obeys principles 4 and 5, and any act of the reader, a scroll, a key or a click, takes it to its last frame.

Principle 4 was tried on 2026-12-23, `2026-12-23-motion-language/panel.png`: a dialog that opens in 200 ms over a page, stopped at its first frame, at 10%, at half and at its end. The one that fades mixes its words with those of the page at half its time. The one that arrives whole reads in each frame, and with reduced motion only its veil fades.

![Three rows of four frames: the dialog that fades, the one that arrives whole, and the same with reduced motion](2026-12-23-motion-language/panel.png)

## Accessibility target

The pins of ADR 0006, read again on 2026-12-23: WCAG 3, Editor's Draft of 9 December 2026; APCA, `apca-w3` 0.1.9; ARC Gold. The licence of `apca-w3` was settled by the user in ADR 0006. APCA and ARC say nothing of motion, so its values are Armorer's own, adopted by the user:

| Requirement | Value of Armorer | Where it comes from |
| --- | --- | --- |
| No visual motion longer than 5 seconds (WCAG 3, developing) | 5 s at most for the signature, 300 ms for everything else. No loop. The exception for "essential" motion is never used | WCAG 3; the user; eight of ten dialogs open in 115 to 300 ms |
| Trigger warning, for flashing, motion over 5 s and pseudo-motion (WCAG 3, developing) | none is shown. The first two are never made; the third is the open risk of the next row | WCAG 3 |
| Pseudo-motion, "static content on the page that gives the user the perception or feeling of motion" (WCAG 3, exploratory) | **an open risk**: no source separates a picture that tells a movement from one that seems to move. A still picture tells it by positions and intervals. The field of lines stays in Brand, and never under words that are read. If a person says that it seems to move, a calmer picture takes its place | the agency; the term is read again at each draft |
| Visual stimulation "from combinations of density, color, movement, etc. can be reduced or turned off" (WCAG 3, exploratory) | not met yet: only the movement can be turned off, by reduced motion. The density of the field is read again with the foundations | WCAG 3 |
| Flashing (WCAG 3, developing) | nothing flashes, and nothing blinks; the caret of a text field is the platform's | `.ai-docs/craft.md` |
| Single flash (WCAG 3, exploratory) | not taken yet. It measures with the contrast of WCAG 2, which Armorer does not use. A theme changes only when the reader or the system asks | WCAG 3 |
| Reduced motion | the setting is followed as soon as it changes. Movement and scale go; what principle 4 lets fade does so in at most 200 ms, and the rest is a cut; the signature is its last frame from the start | ADR 0036; Primer keeps 200 ms |
| No meaning by motion alone (principle 21) | what a movement says is also in the picture at rest, and in the name, the state or a message that assistive technology reads | principle 21 |
| Contrast on the way | the contrast of words is measured at rest; on the way, the three rules of "reads" hold | the agency; no source found |

## Success criteria

Checked at each `/direzione-critica` of motion work and at the sign-off of `/sistema-progetta`, on frames taken at named times and on the page itself.

1. **What moves is what changed**: in each sequence, every pixel that differs between two frames belongs to the one thing that changed, to its veil, or to what it pushes aside. Exceptions: the signature, and nothing else.
2. **At rest it rests**: with nobody touching the page and nothing under way, no pixel changes by more than 8 levels of 255 from 5 s after the load; on a page of Evidence or Product, from the load itself. The signature starts by the load. Seen by `source/rest.mjs`, which takes a frame each half second, and `source/rest.py`, which takes the first instant as its last argument. Today Cloudflare passes at 5 s and Stripe fails.
3. **Stop it anywhere**: each motion is stopped at its first painted frame, at 10, 25, 50 and 75% of its time. In every one the words of what arrives are present and whole, and none shows through another. A critic with an empty context, shown one frame of the middle, names what is changing and what it becomes. The check has to fail Material's dialog, an empty shape at 50 ms, and Primer's with reduced motion, which lets the page show through.
4. **In place**: what arrives or leaves travels at most one line of the text, 28 px, and not at all in Evidence; elsewhere what exists before and after may go from its old place to its new one.
5. **The reader's hand**: in a test, a key or a click given during each motion takes effect in the next frame, and one given during the signature takes it to its last frame. No motion but the signature lasts more than 300 ms; none leaves more slowly than it came; what a key moves, the focus and the text typed never move.
6. **A wait**: each state of waiting says in words what is awaited, with its measure or the time passed; between two updates of those words 0 pixels change.
7. **Less motion**: with the setting on, in every component and page, 0 changes of place or size over time, no fade longer than 200 ms, and criterion 3 again.
8. **One voice, three doses**: every duration and curve in the source is a token; at most four durations beside the signature, and three curves (it arrives, it leaves, it moves). The same act, in Evidence, Product and Brand side by side, shows the dose of "Architecture of the brand"; the critic, with no label, tells Evidence from Product, and calls them one hand. The numbers are the agency's: the smaller scales of the research hold three steps.
9. **The signature**: it plays once in a visit, that is until the tab closes, on the opening page only; it is over within 5 s from the load; the words of the page are whole from the first frame; its last frame is the artwork of Main, unchanged. The critic, shown its strip with no name, says what it remembers and whether it could belong to another brand.
10. **In each still medium**: on a cover at 390 px, a slide at 1280 px and a page of A4, the critic names what changed, the direction, and where the movement is fastest. The owner and the critic are asked whether the picture seems to move: a yes takes the calmer picture.
11. **By eye**: the owner watches every motion on the computer and on a phone, at their own speed. After a task in Evidence and one in Product they say what changed, then whether they noticed a motion: the first answer is right, and the second is no. Until then the feel is not seen (principle 19).
12. Later, when the user allows studies with people: the test of "Audience and insight".

## Level references

Kept in `~/.local/share/armorer/references/` (the user decided), each with its origin, date and SHA-256; all seen on 2026-12-23. A motion is kept as a strip of its frames. No form of them is copied.

| Medium | Ordinary | Good | Excellent | Where the jump lies |
| --- | --- | --- | --- | --- |
| A moment of the brand, on the web | `motion-home-github`: the page is empty, then its title types itself | `motion-home-stripe`: the words at once and an artwork with a character, that never ends; `motion-home-linear`: at rest after 3.5 s, its words late | missing | from words that wait, to words or rest, to both with a moment to remember |
| A change in an interface | `motion-landscape-dialog-material-web`: an empty shape at 50 ms, and the same with less motion asked | `motion-landscape-dialog-radix-themes`: 5 px of way, its own words whole at 50 ms, and with less motion asked whole at once; otherwise the page shows through | missing | from a show, to an answer, to an answer that reads in every frame |
| A page that proves | `type-danluu`: a still page, that answers nothing | `motion-landscape-guide-sp-fund`: each example waits for the reader to start it | `motion-figure-distill`: the drawing changes with the reader's hand, in the same instant | from still, to shown on request, to answered |
| A movement in a still picture | `type-cover-cloudflare`: a stock scene that tells none | `motion-owner-behaviour` (`618:1356`): the intervals close up, and one reads speed and direction | `motion-still-marey`: a pelican in flight, about 1882: one bird at several instants of one flight, overlapping, and the way between them can be measured | from none, to a direction, to a movement one could measure |
| A specification of motion | `motion-landscape-guide-antd`: values with no number | `motion-landscape-guide-atlassian`: durations and curves by use | `motion-landscape-guide-sp-fund`: each property on a stage, with its rule | from words, to roles, to roles one can see |

Two are missing after twenty pages and ten dialogs. `/direzione-esplora` looks for them before it draws a route; until one is found, its column "Where the jump lies" is the level asked.

## Mandatories

- The three choices of ADR 0036, and the four answers above (the user decided).
- The monogram artwork is respected: the signature ends on it, unchanged, and nothing is laid over it (the user decided). It stays outside the repository, which is public: its frames go in `~/.local/share/armorer/routes/`.
- In Main the artwork is a picture, not lines that can be moved. A moving one has to be made for the web, and its last frame compared with Main's. It is kept outside the repository, as the artwork, and added to a site when the site is published; the repository holds its duration, its curve and its rule (the user decided).
- The violet keeps its one meaning (ADR 0005): it is not lit to say "look, I moved".
- Colour, faces and sizes come from their own decisions: ADRs 0007, 0018, 0029 to 0032. The foundations of the type and of the space are not signed yet: the routes work on the pages of type route C.
- Glow and gradients in artwork only (`707:79`).
- Tokens in DTCG 2025.10: `duration`, `cubicBezier`, `transition`. The engine refuses them today, and needs an increment of its own.
- Desk research only (the user decided).

What is supported: as `.ai-docs/topics/design.md`, "What is supported", with these additions.

| What | Values |
| --- | --- |
| Platforms | motion on web pages and software interfaces in a browser, checked in Chromium 159; PDF, slides and covers still (the user decided) |
| Modes | motion as designed, and reduced motion by the setting of the system. No switch of Armorer's own |
| Speed of the display | 60 Hz the floor; no value counts frames |

## Deliverables and sign-offs

1. This brief: signed by the user.
2. `/direzione-esplora`: three routes of motion, each from its own lever, on one same content: an opening in Brand with its signature; a page that proves, where a note opens; a list of runs in Product, where one is chosen, one is loading and one fails, and a dialog opens; a cover, a slide and a page of A4 that tell a change while still. Each route as strips of frames, and as a page the owner opens in the browser, with the setting on and off. The user chooses one: ADR.
3. `/sistema-progetta`: the foundations of motion of the route: durations, curves, their roles, the dose, the reduced variant, as tokens. Signed: ADR.
4. `/direzione-critica` at the full level on the foundations, before any build.

## Non-goals

- The monados shell and any one application (the user decided).
- Data that moves between two states (ADR 0036), and springs (ADR 0036).
- Animated covers, video, and transitions between slides (the user decided).
- The values of the durations and the curves: they are the routes' and the foundations'. This brief sets only their ceilings.
- Sound, vibration, and gestures that drag.
- A new mark. Icons that move.
- Studies with people.

## To decide

| Question | Recommendation | Answer of the user, 2026-12-23 |
| --- | --- | --- |
| The idea: "The field holds, one line moves", or "Stop it anywhere, it still reads" | the first: it says what may move, comes from the artwork, and makes one idea with colour and type; the second stays as its test | the first |
| How does a panel with words arrive over a page? | whole, from its first frame: only what holds no words and covers none fades. The fade of ADR 0036 is kept for that | whole |
| May a thing move to guide attention or explain a connection, when nothing has changed? | no: both are served through a change. What is lost: a diagram that moves to explain itself, a button that calls | only with a change |
| What does the dose change? | how often, how long and how far, by the table of "Architecture of the brand"; Brand is Product and the signature | as recommended |
| Where is the moving artwork kept? | outside the public repository, as the artwork; the repository holds its duration, its curve and its rule | outside |
| How is a wait shown? | in words, with its measure or the time passed; no spinner | words and measure |
| The values for what WCAG 3 leaves open, and the open risk that a still field of lines seems to move | adopt them all | adopted |
| Sign-off of the brief | sign | "Yes, I sign it" |

Proposals of `.ai-docs/skills/learning.md`, from the lessons of the critique:

| Proposal | Where | Fault it would have caught | Answer of the user |
| --- | --- | --- | --- |
| "- Criteria tried: before the critic, run each success criterion that can already run, with the tool it names, on a case that should pass and on one that should fail; the brief names both cases." | `.claude/skills/strategia-definisci/SKILL.md`, "Role and bar" | The fade the user had chosen failed the test of the idea; a criterion passed the very dialog it was written against; another named a tool that could not check it; the first one failed on the signature (findings 1, 2, 6 and 11) | yes; written in this run |
| "- Shown, not claimed: beside each clause of the insight stands the sentence of its study that says it, or "assumed"; the chosen idea stands in the table of alternatives, scored on the same columns." | the same place | The insight said more than its studies, and the chosen idea was not in its own comparison (findings 4 and 5); both classes were `held:` already, in the brief of the type and in the landscape of the motion | yes; written in this run |

## Independent critique

- Level: normal, because a brief is built on by every later skill and changes no shipped platform.
- Critic: `.claude/agents/critic.md`.
- Count: 15 findings: 15 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 174,290 tokens, 3 minutes.
- The brief and the reply, word for word: `.ai-docs/reports/briefs/2026-12-23-motion-language/critique.md`. The critic read the draft; the insight, the positioning, the dose, the idea, the principles, the target and the criteria were written again after it.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: principle 4 says what may fade, and the user chose it | Primer with reduced motion, at 50 and 100 ms: "Rails" shows through "My Dialog". `panel.png`: the panel that fades fails, the one that arrives whole passes | `bar:` "Criteria tried", in "To decide" |
| 2 | Accepted: the signature is named as the one exception, with its purpose, and criterion 1 exempts it by name | the draft: "a page that loads or scrolls has not changed", and "Exceptions: 0" | `bar:` the same line |
| 3 | Accepted: the request says what becomes of the other two purposes, and the user chose it | Main, `596:861` | `held:` `CLAUDE.md`, "the file wins: say so" |
| 4 | Accepted: the insight says what was found, the rest is marked assumed, and the contrary line is quoted | `bartram2.txt`: "instructed to simply indicate detection", "smaller than anticipated", "it may not be motion per se" | `bar:` "Shown, not claimed", in "To decide"; "Evidence before opinion" was already `held:` in the brief of the type |
| 5 | Accepted: the table scores the chosen idea, and the recommendation changed. The user chose the critic's runner-up | on its own columns the first choice failed four of five | `bar:` the same line; "An argued choice" of `.ai-docs/README.md` was already `held:` in the landscape |
| 6 | Accepted: the stops start at the first painted frame, with two dialogs the check has to fail | Material's dialog: empty at 50 ms, its words there at 100 ms, of 500 | `bar:` "Criteria tried" |
| 7 | Accepted: criteria 5, 6, 8, 10 and 11 cover how often, the wait, the dose, the speed in a still and what goes unnoticed | the draft's criteria named none of them | `held:` `.claude/skills/strategia-definisci/SKILL.md`, "Full cover" |
| 8 | Accepted: the table has how often, how long and how far for each context, and the user accepted that Brand is Product and the signature | ADR 0036, "Revisit when" | `held:` ADR 0036, "the brief names what the dose changes" |
| 9 | Accepted: an open risk with who looks, what is asked and what takes its place; the row on visual stimulation is there | `guidelines_terms_pseudo-motion.md`, `..._visual-stimulation.md` | `held:` `.claude/skills/strategia-definisci/SKILL.md`, "Observable success" |
| 10 | Accepted: every page measured again between 5 and 13.5 s; Raycast and Ciechanowski not comparable; Vercel placed; "of these nine" | `rest.json`: Raycast has 2 frames in that time, the other home pages 16 or 17. Cloudflare's menu is there from 1 s | `work:` heavy pages on a machine with no graphics card |
| 11 | Accepted: `rest.py` takes the first instant, the tolerance is written, and the signature starts by the load | `rest.py ... 0` finds the change of Stripe's post, 1.43%, that 5 s hides | `bar:` "Criteria tried" |
| 12 | Accepted: asked, and the user keeps it outside the repository | ADR 0004 | `work:` an artwork that has to move and may not be published in the repository |
| 13 | Accepted: any act takes the signature to its last frame, in the principles and in criterion 5 | | |
| 14 | Accepted: the two references are looked for before a route is drawn | | |
| 15 | Accepted: the pelican is described as it is; the poster is said to tell speed and direction, no more; the fifth principle is gone, since ADR 0036 holds it | | |

No finding was rejected, so nothing was sent back.

## Sources

- Personal Brand → Main, read through the Figma MCP on 2026-12-23: Strategic Foundations `596:198`, Visual Alignment `596:3077`, `707:37`, `707:78`, `707:79`, Color Specification `579:1150`, the motion reference `618:1356`.
- `.ai-docs/reports/research/2026-12-23-landscape-motion-design-systems.md`, of the same day, its numbers and quotes checked again there; `.ai-docs/reports/briefs/2026-12-23-type-language.md`; ADRs 0003 to 0007, 0018, 0024, 0029 to 0036.
- R. A. Rensink, J. K. O'Regan and J. J. Clark, "To See or Not to See: The Need for Attention to Perceive Changes in Scenes", Psychological Science 8(5), 1997.
- L. Bartram, C. Ware and T. Calvert, "Moticons: detection, distraction and task", International Journal of Human-Computer Studies 58(5), 2003, in the copy of the authors. Its sentence on new objects reports Hillstrom and Yantis, 1994, which was not read.
- WCAG 3, Editor's Draft of 9 December 2026, `w3c/wcag3` at `7f9e9c33ed3a`, the group "Animation and movement".
- The pages of "Positioning", each opened in Chromium 159 on 2026-12-23. In `2026-12-23-motion-language/source/`: `pages.json` their addresses, `rest.mjs` and `rest.py` the measure, `rest.json` its result; `panel.mjs` and `panel.html` the trial of principle 4.
- É.-J. Marey, the chronophotograph of a pelican, about 1882, public domain, Wikimedia Commons, "Marey - birds.jpg".

Not verified: whether staggered entrances help to follow a change (Chevalier, Dragicevic and Franconeri, 2014, find "a negligible, or even negative, impact" on tracking; only the abstract was read); what appears on scrolling on the pages measured; how any of this feels at 60 Hz and above.
