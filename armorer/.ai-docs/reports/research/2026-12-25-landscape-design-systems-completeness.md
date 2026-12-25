<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Research of what makes design systems complete, 2026-12-25

- Skill: /ricerca-analizza
- Commit: `79da9d3d` in the worktree `.claude/worktrees/design-systems-landscape`.
- Part 2 of two. Part 1, on colours, is `2026-12-25-landscape-design-systems-colour.md`.
- Builds on the landscapes of 2026-12-23 on type, space and shape, motion, icons and data: their numbers are cited here, not counted again.

## Summary

- **The question:** beyond colour, what do the largest design systems have, what does Armorer have, and what is missing, in order of value? Landscape, normal level.
- **The foundations are signed.** Six kinds of token are in 10 or more of 12 packages: type, space, corners, shadows, curves, durations. Armorer has signed four and refused two, corners and shadows. What it has built are the colours and the measures of a canvas.
- **The components are not.** Sixteen kinds are in 11 or more of 13 systems. Armorer has built none; it has signed one whole, the table, and the place and edges of two more, the dialog and the menu.
- **Around the components:** all 11 sites read give each component a page, five hold a guide to the words, and seven of 14 serve an `llms.txt`. Armorer has none of the three. What a component must have, and how the first three are tested, is already written, in its skill and in the plan of the data.
- **Deferred:** the owner has put off the trials on a product. This report orders the rest without them, and lists apart what waits.

## Questions

| What must we learn? | What waits on it |
| --- | --- |
| What does nearly every system have? | What Armorer cannot do without once it has a product |
| What has Armorer signed already? | What is left to its plans, and not counted as missing |
| What is missing, and what is its value? | The order of the next works, and the skill of each |
| What do large systems have for a reason Armorer lacks? | What to leave out |

## Method

- **Terms.** *Foundation*: a choice every page takes, as type or space. *Component*: a part with its states and its behaviour, as a select. *Pattern*: how several parts solve one task, as a form with its errors. *Lifecycle*: the stages a component passes, from trial to removed. *MCP server*: a service through which an AI agent asks a system for its parts and rules.
- **The systems.** Those of part 1, with Radix Primitives, a set of behaviours with no look, in place of Radix Colors. Tokens: the packages of 12. Components: 13 lists. Patterns: the seven systems whose source has a section for them.
- **Counted.** `source/kinds.py` looks in the packages for one real name of each kind of token. `source/parts.py` sorts the names of the pages, or of the packages, of components and patterns into kinds; `parts.json` holds the lists and `parts.py -v` shows which name fell in which kind.
- **Read.** Lifecycles, contribution, accessibility and versioning, as source in the public repositories, or on the page.
- **The order of value is mine.** First what something already signed waits for; then what more of the systems have. What the owner has deferred is listed apart.
- **Coming, not missing.** What a signed plan of Armorer already holds is marked *coming*.
- **Deferred.** `.ai-docs/topics/design.md`, "Inputs to the brief", of 2026-12-19: "The owner deferred product trials and implementation choices", and the foundations come "before applying them to any product (the user decided)". Nothing read here says that this has changed.
- **Limits.**
  - A list says that a page exists, not how good the component is. A part with no page of its own is not seen: Carbon's text area is in its text input, GOV.UK's link in its styles.
  - Polaris is read from its archive: its dialogs had already moved elsewhere. Material and Apple publish guides that were not read; Material counts by its web components, in maintenance today.
  - Atlassian's page of patterns gave no text to the reader, so it is not among the seven.
  - Figma kits were not opened. No reader took part.

## Evidence

### Foundations: the kinds of token twelve packages publish

| Kind | Systems of 12 | Not in | Armorer |
| --- | --- | --- | --- |
| Type | 12 | | coming: 11 roles, signed; the reader is built |
| Space | 11 | Material | coming: 16 tokens, signed; the measures of a canvas are built |
| Corners | 11 | GOV.UK | refused: edges are square, and no token holds a radius (`design/space.md`) |
| Shadows | 10 | GOV.UK; Carbon, whose `$shadow` is a colour | refused outside the artwork: a line says what covers |
| Curves | 10 | Spectrum, GOV.UK | coming: two |
| Durations | 10 | Spectrum, GOV.UK | coming: arrive, leave, fade, the lines |
| Widths where a page changes | 7 | Material, Fluent, Atlassian, Spectrum, Cloudscape | coming: `window.*`, three |
| Layers, as `z-index` | 5 | Material, Carbon, Atlassian, Spectrum, Tailwind, GOV.UK, Cloudscape | none |

### Components: the kinds in the lists of 13 systems

| In | Kinds |
| --- | --- |
| 13 | checkbox, radio, select or combobox, form field with its label, help and error |
| 12 | button, text field, tabs |
| 11 | menu, dialog, tooltip, message in the page, progress, spinner, badge or tag, table, accordion |
| 9–10 | text area, switch, slider, date, breadcrumb, popover, link, side navigation, pagination, card, avatar |
| 7–8 | toast, skeleton, list, key and value, divider, tree |
| 4–6 | file upload, search, steps, drawer, empty state, code, chart, parts for AI |

Charts are in four lists (USWDS, GitLab, shadcn/ui, Cloudscape), and in a package apart in four more systems (Carbon, Fluent, Polaris, Spectrum): eight.

What Armorer has for a component, each signed and *coming* unless said:

| Part | What is signed | Where |
| --- | --- | --- |
| Comparison, trend, results table | whole, with their states | `design/data.md`, ADRs 0107, 0108, 0110 |
| Dialog and menu | where each opens, what stands behind, the edge, the scroll | `design/space.md`, ADRs 0084, 0089, 0091 |
| Edges and targets | rest, pointer, pressed, off; 44 px at least | `design/space.md`, ADRs 0079, 0092 |
| What moves and what is cut | a row, a message, an answer that opens; the words of a wrong field, of a row removed and of a wait | `design/motion.md` |
| Icons | a closed list of 18, four signs of state, which may stand alone | `icons.md` |
| Links and native controls | their colours, as rules to copy: built | `README.md` |

**When the first of the 16 is built.** Of the six works that are coming, the data alone builds one: the results table, the sixth of its eight increments. It waits for the comparison, the fourth, which waits for the colour of the step, built, for the measures and for the contract of a result. So three increments stand before it. The plans of the type, the space, the motion, the icons and the composition build none. The other 15 are in no increment; of the dialog and the menu the frame is signed.

### Patterns: seven systems with a section for them

| Pattern | In | Armorer |
| --- | --- | --- |
| Forms and validation | Carbon, GOV.UK, USWDS, GitLab, Primer, Cloudscape | none; the message of a wrong field has its motion |
| Navigation | Carbon, GOV.UK, GitLab, Primer, Cloudscape | none; the top bar of a site has its place (ADR 0086) |
| Loading; empty states; messages | Carbon, GitLab, Primer, Cloudscape | none as a page; the signs of state, the lines of a message and the words of a wait are signed |
| Deleting | Carbon, GitLab, Cloudscape; by name Polaris too, whose page gives only its label and icon | the colours of the confirmation, and the words of a row removed |
| Onboarding and new features | GitLab, Primer, Polaris, Cloudscape | none |
| Errors | GOV.UK, Primer, Cloudscape; inside common actions in Carbon | none; the data pieces refuse by name what they cannot draw |
| Search and filter | Carbon, GitLab, Cloudscape | none |
| Working with AI | GitLab, and a section of its own in Cloudscape; a guideline in Carbon; parts in Spectrum and shadcn/ui | none |

### Around the component

| System | When it is done | Accessibility | Change and removal |
| --- | --- | --- | --- |
| Carbon | a checklist of design, code, tests, docs and kit; Draft, Preview candidate, Preview, Stable | a page for each of 43 components; a public status of automatic and manual tests, with JAWS, VoiceOver and NVDA | semantic versions; a script of migration where teams must change |
| Primer | Experimental, Alpha, Beta, Stable, Deprecated, Removed, each with its criteria | no violation of axe and a manual review before Alpha; a public status | a notice first; removal at least one month after it is announced |
| GOV.UK | useful, unique; then usable, consistent, versatile; Trial, Stable | a strategy; WCAG 2.2; to be shown to work "with a representative sample of users, including those with disabilities" | semantic versions; a breaking change needs evidence |
| GitLab | define, design, build, document; a core and an extended layer | a checklist on WCAG 2.2; its conformance report, by Deque, is of the product and not of the system | for the design kit: four levels of impact, and at least one milestone deprecated |
| USWDS | not found | a page of guidance for 44 components and manual tests for 44 | "GOVERNANCE.md" has its standards still to fill |
| Atlassian | labels Beta, Caution, Deprecated in the list | WCAG 2.1 AA | scripts of migration in the token package |
| Spectrum 2 | not found | by behaviour, on the ARIA patterns | 1053 of 2724 tokens marked deprecated |
| **Armorer** | **what a component must have is written, in the skill `/sistema-progetta`: states, keyboard, words, tests; who judges a need, too; no stage** | **target signed: APCA at ARC Gold, 18 px, 200%; measured on tokens. For the data, tests of the names a screen reader gets, and a trial by hand, *coming*** | **the rule is signed (ADRs 0011, 0012, 0099); no version released** |

### What the consumer reads, and what an agent reads

| What | In | Armorer |
| --- | --- | --- |
| A site with a page for each component | Carbon, GOV.UK, USWDS, GitLab, Primer, Polaris, Spectrum, shadcn/ui, Cloudscape, Atlassian, Radix: the 11 sites read | a README; a description on each of the 32 colour roles |
| A guide to the words | Carbon, GitLab, Primer, Polaris, Atlassian; GOV.UK sends to the style guide of its government | a voice in the brief, and rules for the sentence of a result, of a removal and of a wait |
| `llms.txt`, a map of the docs for agents | Carbon, USWDS, Spectrum, shadcn/ui, Cloudscape, Atlassian, Fluent; not at Primer, Tailwind, GOV.UK, Material, Radix, nor at Polaris, which sends to a page | none |
| An MCP server | Carbon, Spectrum, Atlassian, Primer, shadcn/ui | none |
| `AGENTS.md` at the root | 7 of the 16 GitHub repositories of Sources: `carbon`, `primitives` of Primer and of Radix, `uswds`, `react-spectrum`, `fluentui`, Cloudscape's `components` | in the repository, for who builds Armorer |
| Rules of the tokens written for agents | Primer: "Never use raw values", with a table of what pairs with what | the pairs are data, in `tokens/contrast.json` |

## Findings

**1. Six kinds of token are in 10 or more of 12 packages, and Armorer has signed four of them.**
*Observed:* type, space, corners, shadows, curves and durations. Armorer refuses corners and shadows, and has built the colours and the measures of a canvas.
*Read:* the foundations ask to be built, not thought again. A few choices are still open in their own docs: a dialog has two edges, one signed in the space and one in the motion; the opening picture waits for the owner; so does a slide in a chosen dark.

**2. Sixteen kinds of component are in 11 or more of 13 lists.**
*Observed:* eight of the 16 take or hold a choice: checkbox, radio, select, form field, button, text field, tabs, menu. The shortest list has 21 parts.
*Read:* this is the vocabulary a product is expected to have, not a list to build. The first trial of the README asks for little of it: a control that chooses a run, what shows when a run cannot load, and the comparison, which is coming.

**3. Four of the seven systems compared say in writing when a component is done or fit to enter.**
*Observed:* Carbon, Primer and GOV.UK publish criteria, and GitLab stages. Carbon's and Primer's ask for all the states, tokens only, tests of behaviour, of image and of accessibility, and the docs. Carbon adds that "not all published assets currently meet these requirements".
*Read:* Armorer asks as much of a component, in its skill: every state, the keyboard, the names, the words, an image and a test of each. The plan of the data turns it into tests. Two things are not there: a stage that tells a user what to expect, and the command that renders what is built, "none" in `CLAUDE.md`, which `/implementa` and the crit of what is built both read.

**4. Two systems hold a page of accessibility for nearly every component, and two a public status.**
*Observed:* Carbon has 43 pages and USWDS 44, with 44 manual tests; Carbon and Primer show the state of each review. GOV.UK writes: "Using the GOV.UK Design System in a service does not immediately make that service accessible."
*Read:* Armorer's target is stricter than theirs on contrast and size. Its plan of the data tests the names in CI and leaves the screen reader to the owner, by hand. No doc says where the result of that trial will stand, for who uses the piece.

**5. Forms are in six of the seven systems whose patterns could be read; loading, empty states and messages in four.**
*Observed:* the seven go from 3 groups of pages (USWDS) to 59 pages (Cloudscape). Atlassian has a page of patterns too, which gave no text.
*Read:* loading, empty, failed and answered are states of any view that waits for data. They can be designed once, on the first view, and that view is a product: deferred.

**6. Five of the 11 sites read hold a guide to the words, and a sixth sends to one.**
*Observed:* Carbon, GitLab, Primer, Polaris and Atlassian; GOV.UK sends to the style guide of its government. USWDS, Cloudscape, Spectrum, shadcn/ui and Radix: not found in what was read.
*Read:* Armorer has strict words for a result, a removal and a wait. A button, an error and an empty view have none, and they come with the first view.

**7. Seven of 14 systems serve a map of their docs for agents, and five an MCP server.**
*Observed:* the names are in the table; Primer also writes a guide of its tokens for agents.
*Read:* the colour brief assumes that the agents of the harness build with Armorer. What the others write by hand, Armorer has in part as data: a description and the measured pairs of each colour role. It has no word of what never to do, and nobody has seen an agent take the wrong role.

**8. Three systems publish a policy of semantic versions, and Spectrum keeps 1053 old tokens beside 1671 in use.**
*Observed:* Carbon, Primer and GOV.UK. Primer gives at least a month before a removal; GitLab, in its design kit, a milestone.
*Read:* Armorer has signed the same promise, and has no consumer to keep it to. A package has no value before the first one.

**9. GOV.UK asks two things of whatever wants to enter: is it useful, with evidence, and is it unique.**
*Observed:* GitLab parts what its team owns from what others own; GOV.UK has a working group and a backlog; USWDS names a ladder of contributors.
*Read:* with one owner, Armorer needs the two questions and not the bodies. Its own rule asks nearly the same, the view, the missing role and why the others fail, so nothing is missing here.

**10. All 11 sites read give each component a page.**
*Observed:* on Carbon, GitLab and Polaris the page of the button holds its use, its content and its accessibility; on USWDS its use and its accessibility; on GOV.UK its use and its research.
*Read:* this is the widest gap. What Armorer knows of the comparison, the trend and the table stands in `.ai-docs/`, which nothing outside may name (ADR 0002), so who uses a piece has no page to read. A site can wait for the first consumer; the page cannot, since it is how the first one learns when not to use the piece.

## Area by area

| Area | What most have | Armorer | Missing | Skill |
| --- | --- | --- | --- | --- |
| Typography | tokens, 12 of 12 | signed, *coming* | nothing | `/implementa` |
| Space | tokens, 11 of 12 | signed, *coming* | nothing | `/implementa` |
| Shape | corners, 11 of 12; shadows, 10 | refused, signed | which of its two edges a dialog takes | `/sistema-progetta` |
| Motion | times and curves, 10 of 12 | signed, *coming* | the owner's word on the opening picture | `/implementa` |
| Icons | sets of 150 to 4004 in nine systems (landscape of 2026-12-23) | 18 icons and four signs, signed, *coming* | nothing | `/implementa` |
| Data, composition | charts in 8 of 13 | signed, *coming* | nothing | `/implementa` |
| Components | 16 kinds, in 11 of 13 | three for data, *coming*; the frame of a dialog and a menu | the command that renders them; the controls, deferred | `/progetta` |
| Patterns | forms, in 6 of 7; loading, empty, messages, in 4 | the words and motion of a few | the states of a view, deferred | `/ux-progetta` |
| Accessibility | a page or a status for each component, in 3 | a strict target; tests and a trial by hand for the data, *coming* | where the result is written | `/a11y-analizza` |
| Documentation | a page for each component, 11 of 11; words, 5 | a README, a description of each role | the page of each component; one page for agents; the words of a control, deferred | `/sistema-progetta`, `/copy-scrive` |
| Tokens and versions | a policy, in 3 of 7; a package, in 12 | the policy, the changelog | a release, with the first consumer | `/devops-analizza` |
| Governance | criteria or stages, in 4 of 7 | what a component must have; who judges a need | a stage for each component | `/sistema-progetta` |

## Opportunities

In order of value. Building what is signed comes before all of them, and is not counted.

1. **The command that renders what is built** (finding 3). It reads "none", and `/implementa` and the crit of what is built both depend on it: the signed pieces for data meet both. No signed plan names it; it fits the increment of the comparison. `/progetta`.
2. **A page for each component, for who uses it** (findings 3, 4, 10): what it is for and when not to use it, its states, its words, what was tried on it, with which tool and on which day, and its stage: trial, stable or deprecated. The comparison, the trend and the table are the first, each with its page in the same increment. `/sistema-progetta` for the form of the page, then `/progetta`.
3. **One page for agents, generated from the tokens** (finding 7): for each role what it is for and what it pairs with. Try it first: one task, the same agent, with and without the page, counting raw values and wrong pairs. If nothing changes, leave it. `/progetta`.

**When the owner lifts the deferral of the trials on a product,** in this order: the brief of Product, which Armorer does not have (`/strategia-definisci`); the first view, with its control and its states while it loads, when it is empty and when it fails (`/ux-progetta`, with `/sistema-progetta` for the parts it lacks); its words (`/copy-scrive`).

**When something outside `armorer/` takes the tokens:** the first release, then a site (`/devops-analizza`).

**To leave out:** a catalogue of 40 components before a product asks; themes for other brands; illustrations; a kit for other frameworks; a process for outside contributors. A second density, high contrast and other languages are already set aside in `.ai-docs/topics/design.md`.

## Open questions

- Which of the 16 kinds does Monad need? Only a real product answers.
- Does a page for agents reduce the wrong roles they take? The trial of opportunity 3.

## To decide

Nothing was asked. The manager session, on the user's delegation, agreed on 2026-12-25 with the three opportunities and their order, the page for agents only after its trial. The README already orders what comes next, and the trials on a product are deferred by the owner: both stand until the owner changes them.

Two things are said, and not asked. Corners are in 11 of 12 systems and shadows in 10, and Armorer refuses both (`.ai-docs/topics/design/space.md`). And 16 kinds of component are in 11 or more of 13 systems, while the deferral keeps those of a product for later.

## Independent critique

- Level: normal, because the order of the next works is built on this landscape.
- Critic: `.claude/agents/critic.md`.
- Count: 24 findings: 24 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 205,535 tokens, 4.2 minutes.
- Brief and reply, word for word: `2026-12-25-landscape-design-systems-completeness/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted | the READMEs of both servers at the commits named. A search of the 12 file trees found no sixth. Five. | held: `.claude/skills/ricerca-analizza/SKILL.md`, "that set is searched again" |
| 2 | Accepted | `react.fluentui.dev/llms.txt` answers 200, `text/plain`. Seven, and Polaris is said. | held: `.claude/skills/ricerca-analizza/SKILL.md`, the same line |
| 3 | Accepted | `acr.md`: "This evaluation only refers to GitLab the product". Out of finding 4. | work: the limit stands in the report itself, and was not read |
| 4 | Accepted | "What comes next" of the README is a numbered order. The question is gone. | held: `.claude/skills/ricerca-analizza/SKILL.md`, "Each To decide names the ADR or the doc that leaves it open" |
| 5 | Accepted | `design.md`, "Inputs to the brief". Said in Method; what waits for a product is listed apart. | bar: proposal A |
| 6 | Accepted | the pieces for data are signed and come first. The order is redone. The page the critic would put first is mostly written already, in Phases 5 and 7 of `/sistema-progetta` and in the tests of the plan of the data, found while checking this row: what is left of it is opportunities 1 and 2. | bar: proposal B |
| 7 | Accepted | the docs named. The table "What Armorer has for a component" is new. | bar: proposal A |
| 8 | Accepted | the open points of `space.md`, `motion.md` and `composition.md`. Finding 1 names the three. | bar: proposal A |
| 9 | Accepted | "Proposed first trial" of the README: no button, no table. Finding 2 is corrected. | held: `.ai-docs/principles.md`, 15 |
| 10 | Accepted | the sum is now written system by system; the icons cite their landscape. | held: `.claude/skills/ricerca-analizza/SKILL.md`, "A count in a finding comes from that table" |
| 11 | Accepted | the ten titles and the Summary now say a count; the cost of adding late is gone, as a claim and as a criterion. | held: `.claude/skills/ricerca-analizza/SKILL.md`, "say only what was observed" |
| 12 | Accepted | finding 5 says it. | none owed, minor |
| 13 | Accepted | the brief of the colour, line 54: "assumed" is back. | none owed, minor |
| 14 | Accepted | `gh api` on the 16 repositories: 7, now a row. | none owed, minor |
| 15 | Accepted | "The roles" and "The next step" of `.ai-docs/skills.md`. The skills are corrected. | none owed, minor |
| 16 | Accepted | finding 10 is new, and opportunity 2 follows from it. | none owed, minor |
| 17 | Accepted | `gov-crit.md`, line 89. Said in finding 6. | none owed, minor |
| 18 | Accepted | `$project-easing: 0.15s ease-in-out`. Ten. | none owed, minor |
| 19 | Accepted | `$shadow` stands among the colours of the theme. Ten. | none owed, minor |
| 20 | Accepted | the four names are out of their kinds; still 16 kinds in 11 or more. | none owed, minor |
| 21 | Accepted | 44 files of tests in the tree. | none owed, minor |
| 22 | Accepted | `g-break.md`: "from the UI kit". Said. | none owed, minor |
| 23 | Accepted | `type.md`, "The roles". Eleven. | none owed, minor |
| 24 | Accepted | finding 7 and opportunity 3 say what lacks, and ask for the trial first. | none owed, minor |

**The proposals,** for "Role and bar" of `.claude/skills/ricerca-analizza/SKILL.md`:

- A, of rows 5, 7 and 8, and of rows 3 and 11 of part 1: "What the project has, lacks, refused or put off is read in the doc of each area, with its Open points, in the signed plans and in the skills, and the cell that says it cites its line." Answer: accepted word for word by the manager session on the user's delegation, 2026-12-25; it enters with the other lines collected, in a work of its own.
- B, of row 6: "An order of value is tested item by item against the criterion it states." Answer: left out by the manager session on the user's delegation, 2026-12-25: it would have caught one finding, which the critic caught, and each line weighs on every session.

### Rebuttal

None: no finding was rejected.

## Sources

All read on 2026-12-25 unless said.

- **Packages:** those of part 1, and `@carbon/type` 11.73.0, `@carbon/layout` 11.65.0, `@carbon/motion` 11.59.0.
- **Repositories,** with their commit: `carbon-design-system/carbon-website` `5e9cd1da` (component pages, patterns, component checklist, accessibility status, Carbon MCP) and `carbon` `ea5518fc` (versioning); `primer/design` `87f799f2` (component lifecycle, status, patterns, content), `primer/react` `4dca8fd2` (versioning, deprecating, MCP server), `primer/primitives` `4f2d11ba`; `alphagov/govuk-design-system` `8887eebf` (contribution criteria, lifecycle statuses, accessibility strategy) and `govuk-frontend` `62070ee7` (versioning); GitLab's `design.gitlab.com` `5785786c` (lifecycle, contributing, checklist, conformance report, breaking changes); `uswds/uswds-site` `af13d80f` and `uswds` `5775d507` (governance); `Shopify/polaris-react-archive` `3f7954ae`; `adobe/react-spectrum` `5b5b089c`; `microsoft/fluentui` `2a7b620d`; `shadcn-ui/ui` `3f0c4acd` (MCP server); `radix-ui/primitives` `7e6c9211`; `material-components/material-web` `86a9ab8b`; `cloudscape-design/components` `e564e9e0`.
- **Pages:** the list of components of Atlassian; `llms.txt` of 14 sites, `react.fluentui.dev` among them; Atlassian's `llms-a11y.txt` and `llms-content.txt`.
- **In the repository:** `README.md`; `CLAUDE.md`, "Commands"; the skills `/sistema-progetta` and `/implementa`; `.ai-docs/crit.md`; the plans of the six works, in `.ai-docs/reports/systems/2026-12-24-*`; `.ai-docs/topics/design.md`, `icons.md` and `design/{type,space,motion,composition,data}.md`; ADRs 0002, 0011, 0012, 0079, 0084, 0086, 0089, 0091, 0092, 0099, 0107, 0108, 0110; the landscapes of 2026-12-23.
- **Not verified:**
  - Material's and Apple's guides, Spectrum's site, and every Figma kit.
  - `llms.txt` of GitLab, behind a sign-in.
  - What the products of these companies use of what is listed.
  - The criteria of a finished component in Fluent, Cloudscape, Spectrum and shadcn/ui: not found in what was read.
