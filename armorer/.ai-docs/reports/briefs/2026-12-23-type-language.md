<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Brief of the type language of Armorer, 2026-12-23

- Skill: /strategia-definisci
- Commit: `0b104c486d6757e5c52dad715058ae1f651652d2` (Monad)

## Summary

- Problem: Monad has four open families and no rule for them: nothing says what is large, what is small, and which face speaks when. The type of Main is a template that the owner has rejected.
- Proposition: **in Monad's work the proof is as easy to read as the claim.**
- Idea: **Nothing sinks, one thing rises.**
- Level: normal: every later skill builds on a brief, and no shipped platform changes.
- Signed off by the user on 2026-12-23.

## The request

As the user gave it: `/strategia-definisci .ai-docs/reports/research/2026-12-23-landscape-open-source-typefaces.md`. The research chose Barlow and Literata to replace DIN Next W1G and Tiempos Text (ADR 0028), and left to "the type brief" their roles, weights, sizes and spacing.

The problem behind it: a list of fonts is not a type language. Each touchpoint named in Strategic Foundations (`596:198`: portfolio, CV and application package, GitHub and documentation, social media, decks, software interfaces) would choose its own sizes. It serves the technical readers of Monad's work, and whoever builds a Monad artefact. If it succeeds, any artefact takes its type from one set of roles, and a reader can check a result as easily as read it.

| Part of the request | Verdict | Evidence |
| --- | --- | --- |
| Four families are the right set | user's decision: Barlow, Literata, Inter and JetBrains Mono stay | The better practice: put Barlow to the test in the routes. Its shapes stand as near to Inter as those of DIN Next W1G (overlap 0.807 against 0.805; DINish 0.739), and its project has had no commit since 2020 (the research, findings 3 and 11). So title and text must differ by size, weight and space, not by face alone |
| Main says how the type is used | does not hold: the owner rejects the whole of it | "Nothing of Figma's typography must be looked at … It was a template." The page is not opened again; no value of it is in this brief |
| The minimum size is settled | settled in this run by the user | 18 px for everything read; 16 px at weight 500 or more for short text of interfaces; 12 px only for bylines and footers |
| A typeface with a small x-height needs a larger size | no, at 18 px | ARC's 18 px assumes an x-height of 9 px. All four reach it at 18 px: Barlow at 17.6, Literata at 17.7, Inter at 16.6, JetBrains Mono at 16.4. None reaches it at 16 px |

| Question | Answer of the user, 2026-12-23 |
| --- | --- |
| When contexts conflict, which one wins? | Evidence |
| What remains of Main's text styles? | Nothing: "Typography we redo from zero, as a design agency, correct, precise, serious, really well made." |
| Minimum size? | "18 px, and 16 px in Product" |
| How much serif? | "Passages only": Literata where a person speaks; the running text stays in Inter |
| Is Barlow to be proven in the routes? | No: "The four stay" |
| Which references set the level? | The images of Visual Exploration under Controlled Performance, "leaning to Intelligent Exploration", "but always respect the main reference photo" |
| Which media from the start? | Web on computer and phone; PDF and CV in A4, on screen and also printed; presentations and social covers; software interfaces |
| Is the image labelled "typography" (`606:59`) a reference? | No, excluded |

"The main reference photo" is the monogram artwork, `704:10` and `707:37` (the user confirmed).

## Audience and insight

People, by Strategic Foundations: technical leads, engineering and hiring managers, "looking for evidence of technical depth, ownership, judgment, execution"; founders and deep-tech teams; developers, researchers and technical communities, "looking for useful knowledge, transparent reasoning, authentic technical work, and well-documented decisions". And whoever builds a Monad artefact: today the owner.

Tasks and context, assumed from the touchpoints: judging a benchmark or a case study; scanning a CV in minutes; reading documentation; meeting a cover in a feed, on a phone.

Insight, **assumed**: **experienced technical readers go past the summary to the figures, the results and the method; and pages set what qualifies those, the sample, the unit, the interval, the limit, smaller than the text around it.** So the reader who judges hardest checks in the text that is hardest to read.

- They go past the summary: evidence from another field. In a survey of 260 students and researchers of biological sciences, the figures and the text of the results were ranked the two most important sections by the most experienced, the methods rose from last to third (H = 43.77, d.f. = 4, P < 0.001), and the abstract fell (H = 24.36, P < 0.001) (Hubbard and Dunbar, 2017). Limits: one university; what people say of themselves; 3 of 88 researchers advised skipping the methods. An eye-tracking pilot saw the most fixations on the methods, with seven graduate students of one to five years of research, and counts not corrected for the length of each section (Mahanama and others, 2022): a hint, no more.
- What qualifies is set smaller: measured on 2026-12-23. On eleven sites with a page that shows proof, legends, notes, tables or code are smaller than the running text on nine, and equal on two ("Positioning"). Method sections are not smaller: Nature sets them as the rest. The images the owner chose do the same: beside a title about seven times the text, the notes are small and pale.
- Not shown by either: that hiring managers and technical leads read as those researchers do; that the smaller size makes them miss what qualifies a result; that proof at reading size raises trust. The study that would test all three, a task test (find the sample size and the limits in two settings of one case study), is deferred by the user with every study with people.

So the design should not shrink what qualifies a result in order to look clean: it should raise the one thing that matters, and keep the rest at the size of reading.

## Positioning

- For: technical readers who judge work by its evidence.
- Frame of reference: the pages they read, from scientific journals and technical blogs to the sites of engineering-led brands.
- Point of difference: the proof is never set smaller than the text, on the cover as in the report.
- Reason to believe: the main artwork is made of one material. The initials are not drawn on top of the field: they are its own lines, changed where they pass. "Parallel lines shape both the monogram and the open field" (Visual Alignment, `596:3077`).

Two axes, measured by computed style in Chromium 159 at 1440 px on 2026-12-23. The **jump**: the largest text over the running text, which is the size most used in paragraphs. The **proof**: over the same running text, the smallest size that carries at least 100 characters of legends, notes, tables or code; navigation, footers and citation blocks are left out.

| Page that shows proof | Text, px | Largest | Jump | Proof, px | Proof |
| --- | --- | --- | --- | --- | --- |
| arXiv, HTML | 16 | 27.2 | 1.7 | legend 16 | 1.00 |
| PLOS ONE | 13 | 26 | 2.0 | legend 13 | 1.00 |
| Gwern | 20 | 50 | 2.5 | legend 18 | 0.90 |
| Nature, web | 18 | 36 | 2.0 | legend 16 | 0.89 |
| Cloudflare, blog | 16 | 42 | 2.6 | code 14 | 0.88 |
| GitHub README | 16 | 32 | 2.0 | code 13.6 | 0.85 |
| Stripe, two engineering posts | 18 | 56 | 3.1 | legend 15 | 0.83 |
| Quanta | 16 | 40 | 2.5 | legend 13 | 0.81 |
| Dan Luu, input lag | 16 | 18.7 | 1.2 | code 13; its tables 16 | 0.81 |
| Vercel, an engineering post | 18 | 48 | 2.7 | code 13 | 0.72 |
| Distill | 20 | 56 | 2.8 | legend 13 | 0.65 |
| Monad, proposed | 18 or more | | set by the routes, by context | 18 or more | 1.00 |

On their home pages the brands jump further: Stripe 3.5, Vercel 4.6, and Linear 4.0, whose post had no proof to measure; the owner's reference `617:1318` about 7. Reading: a brand that is bold at home grows quiet where it proves, and shrinks the proof as well. The two pages that keep the proof at the size of the text are plain documents. Monad takes the space between: a brand, with its proof at full size.

## Platform of the brand

Unchanged, from Strategic Foundations. Purpose: "I build because I enjoy turning difficult ideas into working systems that people genuinely use." The five traits, and what each asks of type:

- **Ambitious, not status-seeking**: what rises is a result or a name, never a slogan.
- **Precise, not inflexible**: figures that line up, a unit that never leaves its number, one scale; each context doses it.
- **Curious, not trend-driven**: this is where the lean to Intelligent Exploration ("Curious, inventive, independent, approachable") enters: a bold jump and an unexpected composition in Brand, never letters bent, cut or hidden where they must be read.
- **Serious, not closed**: sentences in sentence case, and a serif voice where a person speaks.
- **Confident, not boastful**: a claim is said once; its limits are set at the same size.

Principles of the voice, as they bind type: "Precision Before Spectacle: Give each element a purpose. Use alignment, spacing and type to show what matters first and how the details relate"; "Luxury Through Restraint: Use precise typography and generous space"; "Evidence Over Decoration".

## Architecture of the brand

One brand over all (ADR 0005). Products and modules share the four families and the one scale; they vary their words, never a face. The language varies by context only. A token names the role of a text, never a family, a size or a product.

| Context | Dials (Visual Alignment) | What it asks of type |
| --- | --- | --- |
| Brand | sparse 3, energetic 5, expressive 6 | the title or the name rises; the largest jump, few words, the most space |
| Evidence | dense 5, quiet 2, functional 2 | the result rises, with the comparison that gives it meaning; the proof stays at the size of the text |
| Product | density 4, quiet 3, interface 6 | the current task rises; the smallest jump |

When two contexts want different things from one role, Evidence wins (the user decided).

## The idea

**Nothing sinks, one thing rises.**

- Fact: in the main artwork one field of lines covers the whole image, and the initials are those same lines, changed where they pass: "Narrow gaps bring a ridge forward. Wider gaps let it recede into the dark" (`596:3077`); "Let the darker intervals separate each crest" (`707:37`).
- Reading: emphasis is not something laid on top. It is the same material, changed in one place, with a quiet interval around it.
- Form, as direction: the text is an even field, on one rhythm, where nothing that a reader needs to check a claim falls under the size of reading. In each view at most one element comes forward, by its size, and a quiet space separates it, as the dark interval does the crest. Its fellow for colour is "Hold the field, light the crest" (ADR 0005): the violet mark sits beside the same element.
- "Sinks" means: smaller, paler or further from its claim than its use asks. A byline and a footer prove nothing; they may be small.
- "A view" is what is seen at once at the size of use: a window, an A4 page, a slide, a cover. "One thing" is one text, or one result with the comparison that gives it meaning: two medians side by side are one thing. When a title and a result meet in a view, the result rises, unless the title states it.
- What the routes vary: the face, weight and width of line of what rises, Barlow or Inter; the ratio of the scale and the size of the jump in each context; the rhythm; where notes sit (beside, under, between); how a figure and its unit are drawn.
- The swap test (`.ai-docs/crit.md`: would it fit another brand as well?): the line alone would suit any careful publisher. Its chain would not: it comes from Monad's artwork and works with its colour. The runner-up, "The face says who speaks", fits as well any system with a sans, a serif and a monospace, such as IBM Plex, and says nothing of size and space. The user chose the first ("To decide").

| Alternative it beat | Nothing sinks | One thing rises | Why it lost |
| --- | --- | --- | --- |
| Large title, tiny text, as in the owner's references | no | yes | it breaks the 18 px the user set, and hides the proof; its jump is kept |
| One size for everything, as Dan Luu | yes | no | the result is not found first |
| Many levels, as Geist's ten headings | no | no | a catalogue: any page may pick any size |
| The face says who speaks, the runner-up | not said | not said | a stranger could repeat it, and it uses all four families; but it organizes the faces, not size and space. Kept as principle 3 |

## Principles of the product

1. **The proof at reading size over a page that looks clean.** Settles: a legend, a note, a unit, a table or a block of code that wants to go small to save room. When room is short, words are cut or moved, never shrunk. It costs longer pages.
2. **One thing rises over a level for everything.** Settles: a title, three figures and a quote that all want to be large. In a view at most one element takes the largest size; the others tell their rank by place, space and words.
3. **The face says who speaks over the face sets a mood.** Settles: monospace used to look technical, a serif used to look elegant. Barlow names things. Inter explains them, and holds the measured values in text and tables, in figures of equal width. Literata carries a passage where a person speaks: a quote, a thesis, an opening, a judgement (the user decided). JetBrains Mono carries what a machine reads or prints, letter by letter: code, commands, identifiers. The words, the marks and the structure say it too, never the face alone.
4. **Size and space over weight, capitals and boxes.** Settles: a bold line, a tracked line of capitals or a tinted box added to make something stand out.
5. **One scale dosed by context over a scale per context.** Settles: Product asking for a compact scale of its own, Brand for sizes made for one cover. The 16 px of Product is a step of the one scale, open only to the short text of its controls.

## Accessibility target

The pins of ADR 0006, read again on 2026-12-23: WCAG 3, Editor's Draft of 9 December 2026; APCA, `apca-w3` 0.1.9; ARC Gold, Public Beta Draft of 12 March 2023. The licence of `apca-w3` was settled by the user in ADR 0006.

Sizes, all at the size of use (the user decided):

| Text | Minimum |
| --- | --- |
| Everything that is read: text, results, methods, legends, notes, tables, code, headings | 18 px |
| The same, in a page of A4 | 12 pt, that is 16 px at 100% |
| Short text of interfaces, in Product only: menus, buttons, fields | 16 px, weight 500 or more |
| Secondary text that proves nothing, such as bylines and footers | 12 px |

- "Size of use" is the size at which a person meets the text. On a canvas that is scaled, the minimum is scaled back: on a slide of 1920 px seen in a window of 1280, 18 px are 27 px of the canvas; on a cover of 1200 px seen on a phone at 390, 56 px.
- ARC's two pages differ, 18 px and 16 px: this closes the open point of ADR 0006. The 18 px of its main page hold but in two places, which follow the 16 px of its test page: the short text of controls in Product, though ARC counts menus and fields as fluent, and a page of A4, where 12 pt is also what the UK government asks of print. There the x-height of 9 px is missed: Inter reaches 8.7. User's decision; the better practice is 18 px there too.
- At 12 px ARC's test page allows sub-fluent text, but its lookup table gives no value under 14 px for text that says something. So text under 14 px takes the value of the 14 px row, with no reduction: Lc 100 at weight 400 or 500, 90 at 600, 75 at 700. A small and pale byline is not possible.
- Proof is fluent text: it never takes the reduction that ARC allows to secondary text.
- Text larger than 36 px stays at Lc 90 or less (ARC Gold), with the role `text.display` that the colour foundations already hold.
- Each family passes ARC's Font Weight Test before its first use; the colour pairs, measured at 18 px, are measured again at each size and weight the foundations set.

Contrast is APCA alone. APCA says nothing of line length, line height or margins; ARC names white space with no value; WCAG 3 leaves "[values to be determined]" for blocks of text and text style. So the values are Armorer's own (the user decided). Where WCAG 2.2 had a number for the same thing, that number is taken and named as its source: WCAG 2.2 is no target of the project, and its contrast formula is not used.

| Requirement of WCAG 3 | Value of Armorer | Where the number comes from |
| --- | --- | --- |
| Line length | at most 80 characters, 45 to 75 the aim; on a phone, what fits | WCAG 2.2, 1.4.8; `.ai-docs/craft.md` |
| Line height | 1.5 or more in a text of three lines or more; titles and labels may be tighter, while no letters touch | WCAG 2.2, 1.4.8 |
| Block margin | the space between paragraphs at least 1.5 times the line spacing | WCAG 2.2, 1.4.8 |
| Inline margin | at least the size of the text, on each side, at every width | the agency; no source found |
| Typeface | the four families, each only in its role | principle 3 |
| Font size | the table above | the user; ARC Gold |
| Font width | the normal width only: no condensed, no stretched | the agency |
| Text decoration | underline for links only; no shadow, outline or gradient on text | WCAG 3, "Hue not relied on"; `707:79` keeps glow in the artwork |
| Letter spacing | that of the font or looser up to 24 px; tighter only above | `.ai-docs/craft.md` |
| Capitalization | sentence case; capitals only in names and acronyms | the agency |
| Hyphenation | none at the end of a line | the agency |
| Alignment | to the start, never justified | WCAG 2.2, 1.4.8 |
| Text appearance not relied on | what a face or a size says is in the markup too: headings, quotes, code and tables as such, on the web and in a tagged PDF | WCAG 3 |
| Text size adjustable | to 200% with nothing lost, and one column at 320 px | WCAG 3; WCAG 2.2, 1.4.10 |
| Text style adjustable | the reader's own spacing (line 1.5, paragraph 2, letter 0.12, word 0.16) loses nothing | WCAG 2.2, 1.4.12 |

## Success criteria

Checked at each `/direzione-critica` of type work and at the sign-off of `/sistema-progetta`.

1. **Nothing sinks, in size**: in the source of each render, no text of a result, method, unit, sample, limit, legend, note, table or code is under its minimum; under 16 px there is only secondary text that proves nothing. Exceptions: 0.
2. **Nor in tone**: each text of proof meets the contrast of fluent text at its size and weight, with no reduction.
3. **Nor in distance**: the unit, the sample and the limits of a result are in its view; its method is there, or one link or one page away.
4. **One thing rises**: in each view at most one element, as defined above, takes the largest size; a critic with an empty context, shown the render alone, names that element as the first thing seen.
5. **The proof is found**: in each Evidence render, the same critic names the result, its unit, the sample, the limits and where the method is.
6. **The face says who speaks**: in the source, 0 texts in Literata outside a quote, a thesis, an opening or a judgement, each marked as such; 0 in JetBrains Mono that are not code, a command or an identifier; with all faces replaced by one, quotes and code are still told apart.
7. **One scale**: every size of every render of a route is a step of one scale, and a page uses at most six. Six is the agency's number: of the pages measured, the three with the fewest sizes use 4, 5 and 6.
8. **The target holds**: every value of "Accessibility target", at 320, 390 and 1440 px, and with the text at 200%.
9. **In each medium**: in a PDF, the sizes read from the file are at or above the minimum of A4, and its tags are there; one page is printed and looked at by the owner; a slide is judged at 1280 px wide, a cover at 390.
10. Later, when the user allows studies with people: the task test of "Audience and insight".

## Level references

Kept in `~/.local/share/armorer/references/` (the user decided), each with its origin, date and SHA-256; all seen on 2026-12-23. The images of the owner set the level and the intent; no form of them is copied.

| Medium | Ordinary | Good | Excellent | Where the jump lies |
| --- | --- | --- | --- | --- |
| A page that proves | `type-danluu`: the table at the size of the text, in the browser's face, lines across the whole window | `type-distill-figure`: a calm line length and a clear figure, its legend at 13 px of 20, in grey | `type-gwern-design`: notes and legends at 18 to 20 px, a table of contents that shows the argument; its justified lines are not taken | from data left raw, to a composed page whose proof sinks, to one whose proof does not |
| A title in a brand composition | `type-ciechanowski-watch`: the site's name (44.8 px) louder than the article's (38.4) | `type-stripe-home`: one sentence, its second half in a second tone | `type-owner-composition` (`617:1318`) and "Meet Optikka" in `type-owner-intelligent-exploration` (`729:790`): one title, a jump of about seven, and space | from two things that rise, to one, to one that owns the space around it |
| A document page, A4 | `type-arxiv-page`: figures, then legends that name them and say no more | missing | `type-nature-page`: each legend opens with the result in bold, then gives the sample and the interval; its size, about 7 pt, is not taken | from a legend that labels to a legend that proves |
| A figure or result | `geist-typography`: ten headings named by their size, their use left blank | `type-atlassian-metric`: numbers have a style of their own | `type-owner-evidence` (`618:1344`): large, light figures on ruled lines, one level under the title; its tiny justified text is not taken | from sizes, to a role for numbers, to numbers composed with their comparison |
| An interface | `space-live-cloudscape-table`: 14 px everywhere, bold labels | `type-linear-app`: rank by tone and place, at 10 to 15 px | `govuk-table`: a table at reading size with rules and no boxes | from one small size, to a clear rank, to a rank that is also readable |
| A type specification | `geist-typography` | `carbon-type-sets`: sets by use | `atlassian-typography`: roles with rules, and what not to do | from a catalogue to roles with rules |
| A cover in a feed | `type-cover-cloudflare`: a line of capitals, a bold title, a stock scene | `type-cover-github`: the name rises alone; its figures fall to about 8 px at 390 | missing | from three things that compete to one that rises |
| A deck | `type-deck-ordinary`: centred, one bold weight | missing | missing | |

What is missing is found before the first crit of that medium.

## Mandatories

- Four families: Barlow, Inter, Literata, JetBrains Mono; Inter for all running text, Literata only for passages where a person speaks: quotes, theses, openings, judgements (the user decided). No file of DIN Next W1G or Tiempos (ADR 0028).
- Nothing typographic from Figma: neither the Typography page nor the type specimens of the UI Kit nor `606:59` (the user decided).
- The main reference photo, the monogram artwork, is respected: type never covers the initials or the crests, and never imitates the lines (the user decided).
- The colour route Paper and hairline (ADR 0007) and its foundations (ADR 0018): every word in ink, the violet a mark beside what matters. Glow and gradients in artwork only.
- `tnum`, the figures of equal width, are asked for by name in Barlow and Literata. Barlow has no arrows. A straight "l" and an "I" look alike in Barlow and Inter: an identifier is set in JetBrains Mono.
- Desk research only; no trial of a product before the routes (the user decided).

What is supported:

| What | Values |
| --- | --- |
| Platforms | web pages and software interfaces in a browser, checked in Chromium 159; PDF in A4, on screen and printed; slides of 1920 × 1080; covers of 1200 × 630 |
| Window widths | 320 px, the floor; 390, a phone; 1440, a computer |
| Scale factors | 1 and 2 |
| Themes and modes | as the colour language: Brand dark; Evidence and Product in light and dark; no high-contrast mode (the user decided) |
| Densities | one |
| Locales | English |
| Gamut | sRGB |

GitHub sets a README in its own faces: there only the order of things and the images carry this language.

## Deliverables and sign-offs

1. This brief: signed by the user.
2. `/direzione-esplora`: three typographic routes, each from its own lever, on one same content at the size of use: a page that proves, on computer and phone; an opening in Brand; a list with its settings in Product; a page of the CV in A4; a slide; a cover. The user chooses one: ADR.
3. On the sign-off, in the same change: the ADRs of this brief, which win on two lines, "the type and the UI kit specimens" of ADR 0004 and "the file still wins on their roles, sizes and spacing" of ADR 0028; and `CLAUDE.md`, its copy `AGENTS.md` and `.ai-docs/topics/design.md`, which still send every session to the type of Main.
4. `/sistema-progetta`: the type foundations of the route: roles, scale, weights, line heights, letter spacing and the space around text, as tokens; the colour pairs measured again at those sizes; the fonts brought in by their own increment (ADR 0028). Signed: ADR.
5. `/direzione-critica` at the full level on the foundations, before any build.

## Non-goals

- The monados shell and any one application (the user decided).
- A new mark, or a wordmark drawn from the type.
- The whole system of space, shape and motion: here only the space that belongs to text. A separate research on space, not yet in the repository, draws its unit from line heights of the rejected type: it waits for the foundations of this brief.
- New families, other scripts, the condensed widths of Barlow.
- Studies with people; printing beyond an office printer (the user decided on the media).

## To decide

| Question | Recommendation | Answer of the user, 2026-12-23 |
| --- | --- | --- |
| The idea: "Nothing sinks, one thing rises", or "The face says who speaks" | the first: it organizes size, space and contrast, and comes from the artwork; the second stays as principle 3 | the first |
| Is "the main reference photo" the monogram artwork, `704:10` and `707:37`? | yes | yes |
| The minimum of text in an A4 page: a PDF does not adapt to its window, and 18 px are 13.5 pt at 100% | 12 pt, that is 16 px at 100%: the minimum of ARC's test page for running text, and that of the UK government for print. 13.5 pt keeps the rule of 18 px whole, and holds a quarter less: with margins of 20 mm and a line height of 1.5, a page of Inter holds 354 words against 466 | 12 pt |
| The values for the requirements that WCAG 3 leaves open | adopt them all | "Why WCAG 2.2? We said only and solely APCA, no? If so, adopt them all." Adopted: contrast stays APCA alone, and WCAG 2.2 only lends numbers for what APCA does not measure; ARC was searched for its own that day, and gives none |
| `README.md` says that Main's specimens are "a starting point", which is no longer true | replace the line with: "Barlow sets titles, Inter text and labels, Literata the passages where a person speaks, JetBrains Mono code, commands and identifiers. All four have an open licence. Their sizes, weights and spacing are designed for Armorer." | yes; written in this run |
| Sign-off of the brief | sign | "Yes, I sign it" |

Proposal of `.ai-docs/skills/learning.md`, from the lesson of findings 5 and 9:

| Proposal | Where | Fault it would have caught | Answer of the user |
| --- | --- | --- | --- |
| "- Full cover: each term that the idea or a principle defines, and each medium that the mandatories name, has the success criterion that would fail it." | `.claude/skills/strategia-definisci/SKILL.md`, "Role and bar" | The draft defined "sinks" as smaller, paler or further, and checked only the size; it named A4, slides and covers, and checked only windows (findings 5 and 9) | yes; written in this run |

## Independent critique

- Level: normal, because a brief is built on by every later skill and changes no shipped platform.
- Critic: `.claude/agents/critic.md`.
- Count: 13 findings: 12 accepted, 0 rejected, 1 to decide; 0 withdrawn after the rebuttal. Cost: 185,037 tokens, 2 minutes.

### Brief

Read first: /home/andreaaazo/Dev/monad/.claude/worktrees/open-source-typefaces/armorer/CLAUDE.md. Then the bar, each file whole, all under /home/andreaaazo/Dev/monad/.claude/worktrees/open-source-typefaces/armorer/: .ai-docs/principles.md, .ai-docs/agency.md, .ai-docs/crit.md, .ai-docs/critique.md, "Type" and "Contrast" of .ai-docs/craft.md, .claude/skills/strategia-definisci/SKILL.md, README.md, .ai-docs/topics/design.md, and the ADRs in force of the area `design` in .ai-docs/decisions/ (0003 to 0007, 0009 to 0014, 0018, 0024, 0025, 0028; the register is .ai-docs/decisions/README.md).

The work: a draft creative brief, /home/andreaaazo/.cache/armorer-research/2026-12-23-type-brief/draft/draft.md. It is not in the repository yet. The answers of the user in "To decide" and the section "Independent critique" are missing on purpose. An earlier signed brief, for its form: .ai-docs/reports/briefs/2026-12-19-colour-language.md.

The request as the user gave it: `/strategia-definisci .ai-docs/reports/research/2026-12-23-landscape-open-source-typefaces.md`. During the run the user answered:
- When contexts conflict, Evidence wins.
- On what remains of the text styles of Main, word for word: "Allora nulla della tipografia di Figma deve esssere guardata, quella non va bene e non rispecchia nulla. Era un template. Nono guardare completamente e non accedervi piu alla pagina. Proprio no. La tipografia la rifacciamo da 0 noi da design agency, corretta, precisa seria proprio fatta bene."
- Minimum size: 18 px, and 16 px in Product: everything read is 18 px or more; only in interfaces, short text (menus, buttons, fields) goes to 16 px at weight 500 or more; below, down to 12 px, only secondary text such as bylines and footers.
- Serif: passages only, where a person speaks (quotes, theses, openings, judgements); running text stays in Inter.
- Families: the four stay fixed (Barlow, Literata, Inter, JetBrains Mono); roles, scale, weights and spacing are redone from zero.
- References, word for word: "Vedi dentro il Figma sotto Visual Exploration nella categoria Controlled Performance, tendente al Intelligent Exploration. Li vedi le immagini come referenze. Ma rispetta sempre la foto principale e di riferimento."
- Media from the start: web on computer and phone; PDF and CV in A4, on screen and also checked printed; presentations and social (16:9, covers); software interfaces. The monados shell stays out.
- The Figma image labelled "typography" (606:59): excluded.

The evidence, in /home/andreaaazo/.cache/armorer-research/2026-12-23-type-brief/: sources/ (the pages and papers read; hd.txt is Hubbard and Dunbar, eye.txt the eye-tracking pilot, wcag3-ed.txt, arc.txt, arc-vrc.txt, wcag22.html, govuk.html, legge.html), out/pages.json, out/pages2.json, out/pages3.json, out/owid.json (computed styles of the pages of "Positioning"), scripts/measure.mjs (how they were measured), figma/ (images of the Figma frames read today). The level references are in /home/andreaaazo/.local/share/armorer/references/, each .png with a .txt of its origin.

The question: does the brief hold? Is the insight true and not obvious, the proposition single, each principle a real trade-off, each success criterion observable, and does the brief ask what was asked, no less and no more? Check the numbers and quotes against the evidence, and the idea, principles and criteria against the accessibility target, the mandatories and the answers of the user. Find what is wrong. Each finding with evidence anyone can rerun, its gravity (blocking, important, minor) and the fix you would make.

By words only: no WebFetch, no long test, nothing written in the working tree. Do not open the Figma file, and do not read ../assets/.

### Reply

- Given: the draft `/home/andreaaazo/.cache/armorer-research/2026-12-23-type-brief/draft/draft.md` ("draft" below), the request and the user's answers as relayed, the bar, the evidence folder and the references. Not given: the live Figma file, or the author's verdict. I read ADRs 0003 to 0007, 0018 and 0028 whole, and the other design ADRs only by search. This reply runs past 400 words because no important finding is dropped.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback.

Verdict: the brief does not hold yet. No finding is blocking; ten are important. The scope, the proposition and most numbers are sound. The insight, the artwork chain and three criteria are not.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The insight joins two different things.** Its first half is about the *methods section* and the results. Its second half is about *legends, notes and code*. No source says experienced readers value the fine print, and no measurement shows methods set smaller. "Smallest" is also false, because other text on those pages is smaller than the proof. The draft omits that academics ranked methods only 3rd of six. The eye-tracking readers had 1 to 5 years of experience, and their fixation counts are not normalised by section length. Fix: mark the whole insight **assumed** and narrow it, e.g. "experienced readers go to the figures, results and methods; pages often set what qualifies them smaller". | important | draft:45-49; `sources/hd.txt`, "3rd most important section on average"; `sources/eye.txt:71-73,104`; `out/pages.json`: Quanta legend 13, other text 10 and 9; Nature legend 16, other text 14 to 12 | verified | A source on how readers use legends or notes, or a measurement of methods set smaller |
| 2 | **The market gap is partly made by the sample.** Every page with proof is an article, a document or a README; every page with a high jump is a home page. So "no page measured has both" compares genres, not competitors. Two rows also break the draft's own definition of proof ("legends, notes, tables or code"). Dan Luu is scored 1.00 on tables while his code is 13 px of 16 (0.81), so the count is eight smaller and two equal. Linear is "none", yet the probe found 753 characters of caption-class text at 18 px, which is all the 18 px text the draft uses as its running text; most of its text is 15 px. Fix: compare like with like (a case study or engineering post of Stripe, Linear or Vercel), apply one rule per row, and correct "seven" and "three". | important | draft:48, 60-80; `out/pages.json`: danluu `code [13, 895]`, linear-home `figure [18, 753]`, sizes 15: 1109 and 18: 753 | reproduced | Evidence pages of those brands measured with a jump under 3 |
| 3 | **The idea reverses its own artwork.** Visual Alignment says "Narrow gaps bring a ridge forward. Wider gaps let it recede", and the draft's reason to believe says the initials are lines "brought closer". The idea then reads emphasis as the same material "given more room", rising "by size and by space". The quote "each fold should remain clear when paused" also drops its condition, "If the lines move". Fix: derive "rises" from the artwork as it is (one material, a local change of density), or say that the space comes from "generous space" in Luxury Through Restraint. | important | draft:58, 110-112; `figma/alignment.png`, text under "Controlled Performance" | verified | A frame saying that wider gaps bring the form forward |
| 4 | **Principle 2 and criterion 2 fail the project's own Evidence case.** `README.md` asks for "a result and the comparison that gives it meaning", with two medians side by side, but criterion 2 allows only one element at the largest size. "View" is undefined (window, page, slide?), and nothing says whether the title or the result takes the largest size in Evidence. Fix: define "view" and "element", let a compared set count as one, and name what rises in each context. | important | draft:126, 171, 101; `README.md:27,47` | verified | A definition under which two equal medians pass |
| 5 | **"Sinks" is defined as smaller, paler or further, but only size is checked.** A pale legend at 18 px, or a method moved to the last page, passes criterion 1. Fix: add a check for paler (the text role allowed for proof) and for further (proof in the same view as its claim, or one step away). | important | draft:113, 170 | verified | A criterion that covers tone and distance |
| 6 | **Criterion 4 cannot fail for Literata, and the user's rule is lost.** All of an author's prose is "the words of a person". The user's list (quotes, theses, openings, judgements; running text stays in Inter) appears nowhere. Fix: put that list in principle 3, the mandatories and criterion 4. | important | draft:31, 127, 173, 197 | verified | The list elsewhere in the draft |
| 7 | **The role of JetBrains Mono contradicts itself.** Principle 3 and criterion 4 allow only the exact words of a machine, "code, commands, identifiers". The README line proposed to the user gives it "code and **exact values**". A measured value such as "12.4 ms" is right by one and a fault by the other, and results are the centre of this brief. Fix: name one face for results and values, and use the same words in all three places. | important | draft:127, 173, 239 | verified | A statement that measured values are machine words |
| 8 | **The target claims ARC Gold without saying where the user's sizes miss it.** ARC lists primary menus and text entered in fields as *fluent*. Its main page asks 18 px and a 9 px x-height for content text, which the draft says no family reaches at 16 px. Only the test page's 16 px allows the Product size. For 12 px, the pinned contrast table has no passing size: its smallest entry is 14 px, even at Lc 105. The user's sizes stand. Fix: state that Product follows the test page's 16 px (closing the open point of ADR 0006), that the 9 px x-height is missed there, and how 12 px text is judged. | important | draft:24, 133-145; `sources/arc.txt:340,354-370`; `sources/arc-vrc.txt:113,119` and its "APCA Contrast Lookup Table" | verified | An ARC line that exempts menus and fields, or a table row for 12 px |
| 9 | **Print, PDF, slides and covers have no success criterion.** The user asked for A4 "also checked printed". Criterion 6 covers only 320, 390 and 1440 px and 200% text, and criterion 1 counts "computed styles", which a PDF, a print or a cover image does not have. Fix: add a check per medium: PDF font sizes in points, one printed page looked at, a slide at 1280, a cover at 390. | important | draft:34, 170, 175, 208 | verified | A criterion naming these media |
| 10 | **Rejecting Main's typography is carried only to `README.md`.** `CLAUDE.md` still says Main defines "the type" and that "the file wins". ADR 0028 says the file "still wins on their roles, sizes and spacing". `design.md` still tells sessions what to read on the Typography page. The next skill would bring back what the user refused. Fix: list these changes under "Deliverables", with an ADR that wins on those lines of 0004 and 0028, plus `CLAUDE.md`, its copy `AGENTS.md`, and `design.md`. | important | `CLAUDE.md:14-20`; ADR 0028, line 73; `.ai-docs/topics/design.md:221-222`; draft:239 | verified | The draft naming these updates |
| 11 | Principle 5 "settles: Product asking for its own smaller type", yet the user gave Product its own 16 px. Fix: say that 16 px is a step of the one scale, allowed only for short interface text. | minor | draft:129, 140 | verified | none |
| 12 | "The main reference photo" is *read as* the monogram artwork, then listed as "the user decided". Fix: ask it in "To decide". | minor | draft:37, 199 | verified | The user's confirmation |
| 13 | The target omits WCAG 3's core requirement "Text appearance not relied on" (meaning carried by text style must also be programmatically determinable), which principle 3 depends on. Fix: add it, with semantic markup for quotes and code as its proof. | minor | `sources/wcag3-ed.txt:1234-1240`; draft:147-164 | verified | none |

Three more minor findings are left out: "at most six" sizes has no source; "sends most CVs to a second page" has no evidence; the user's "such as bylines and footers" became a closed list.

- Runner-up: "The face says who speaks" as the idea. The draft drops it because it "organizes the faces, not size and space". But it is the one candidate tied to these four families, a stranger can repeat it, and it uses the user's serif rule directly. "Nothing sinks, one thing rises" would suit any careful publisher with any fonts, so it is weaker on the swap test, which the draft never runs. Run that test on both and write down the result.
- Right as it is:
  - Proposition: single, and about what the reader can do.
  - Principles 1, 3 and 4: real trade-offs, each with a losing side.
  - Survey figures: H = 43.77, H = 24.36, 260 people and 3 of 88 match the source.
  - Other measured sizes in "Positioning": they match the JSON files; Nature's 16 px legend is in `out/pages3.json`.
  - x-height sizes (17.6, 17.7, 16.6, 16.4) and overlaps: Literata, Inter, JetBrains Mono and the overlaps match the research report; I did not find Barlow's 17.6 in the lines I searched.
  - Canvas arithmetic: 27 px and 56 px are right.
  - Dials, purpose, audience and voice quotes: they match the Figma captures.
  - WCAG 2.2, 1.4.8, UK government 12 point, and Legge and Bigelow 1.4 mm: quoted correctly.
  - Reference images: every `type-*.png` matches its SHA-256.
  - Scope: the monados shell, `606:59` and new families are correctly out, and no typographic value from Main appears.
  - A4 minimum: rightly left to the user, since 12 pt would relax the 18 px rule.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted | `sources/hd.txt`: academics rank the methods "3rd most important section on average"; the pilot's readers had "one to five years". The insight is narrowed to what qualifies a result, says that method sections are not smaller, and is marked assumed whole | held: `.claude/skills/strategia-definisci/SKILL.md`, "Evidence before opinion" |
| 2 | Accepted | All pages measured again with one rule, and engineering posts of Stripe and Vercel added: legends at 15 px of 18, code at 13 of 18, jumps of 3.1 and 2.7. Dan Luu is 0.81, by its code. Nine sites of eleven set the proof smaller. The post of Linear had no legend, note, table or code to measure; the home pages keep only their jump | work: the sample compared articles with home pages |
| 3 | Accepted | `596:3077` reads as the critic says. The chain now says one material, changed in one place, and takes the quiet interval from `707:37`: "Let the darker intervals separate each crest" | work: a quote read against its sense |
| 4 | Accepted | `README.md`, "Proposed first trial": "Set the two medians side by side". "View" and "one thing" are defined, a compared set counts as one, and the table of contexts says what rises | work: a term used before it was defined |
| 5 | Accepted | Criteria 2 and 3 now check tone and distance | bar: "Full cover", in "To decide" |
| 6 | Accepted | The list of the user is in principle 3, the mandatories and criterion 6 | work: an answer of the user shortened |
| 7 | Accepted | Measured values are set in Inter with figures of equal width, or in the face of what rises; JetBrains Mono keeps code, commands and identifiers, in the principle, the criterion and the line of `README.md` | work: two lines written apart |
| 8 | Accepted | `sources/arc-vrc.txt`: "Minimum font size 12px" for sub-fluent text, and a lookup table that marks 12 px for non-content text only. The brief names where the 9 px x-height is missed, and takes the 14 px row with no reduction for text under 14 px | held: `.claude/skills/strategia-definisci/SKILL.md`, "One contract" |
| 9 | Accepted | Criterion 9 checks a PDF, a printed page, a slide and a cover | bar: "Full cover", in "To decide" |
| 10 | Accepted | `CLAUDE.md`, ADR 0028 and `.ai-docs/topics/design.md` read as the critic says; the changes are step 3 of "Deliverables and sign-offs" | held: `.ai-docs/README.md`, "A decision changed" |
| 11 | Accepted | Principle 5 says that 16 px is a step of the one scale | |
| 12 | To decide | Only the user knows which photo is meant: asked, and confirmed | |
| 13 | Accepted | "Text appearance not relied on" is in the table of values | |

The three minor points the critic left out are accepted too: six sizes is marked as the agency's number, the second page of a CV became a measure of words, and "such as bylines and footers" is open again. The runner-up went to the user, with the swap test of both.

No finding was rejected, so nothing was sent back.

## Sources

- Personal Brand → Main, read through the Figma MCP on 2026-12-23: Strategic Foundations `596:198`, Visual Alignment `596:3077`, Color Specification `579:1150`, `707:79`, `707:37`, `704:10`, `704:11`, `597:4500`, Intelligent Exploration `729:790`, and seven of the eight references of Controlled Performance.
- `.ai-docs/reports/research/2026-12-23-landscape-open-source-typefaces.md`; `.ai-docs/reports/briefs/2026-12-19-colour-language.md`; ADRs 0003 to 0007, 0018, 0025, 0028.
- Hubbard and Dunbar, "Perceptions of scientific research literature and strategies for reading papers depend on academic career stage", PLoS ONE 12(12), e0189753, 28 December 2017.
- Mahanama and others, "Multidisciplinary Reading Patterns of Digital Documents", ETRA 2022, arXiv 2205.08475v1.
- WCAG 3, Editor's Draft of 9 December 2026; WCAG 2.2, W3C Recommendation of 12 December 2024.
- ARC, its main page and its test page "Visual Readability Contrast", Public Beta Draft of 12 March 2023, read on 2026-12-23.
- UK government, "Accessible communication formats", read on 2026-12-23: "a minimum 12 point text size".
- Legge and Bigelow, "Does print size matter for reading? A review of findings from vision science and typography", Journal of Vision, 2011: at 40 cm, text is read at full speed from an x-height of 1.4 mm.
- The pages of "Positioning", each opened in Chromium 159 on 2026-12-23. Our World in Data was measured too and left out: it has no single size of running text.

Not verified: how hiring managers read a case study, for which only opinions were found; the inline margin, which has no source; the sizes at which a cover is met in each feed.
