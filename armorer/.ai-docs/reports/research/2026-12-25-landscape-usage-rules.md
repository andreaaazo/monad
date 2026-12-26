<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Research of how design systems deliver their usage rules, 2026-12-25

- Skill: /ricerca-analizza
- Commit: `0aa66843` in the worktree `.claude/worktrees/regole-ricerca`.
- Looks outside. Its twin looks inside: the inventory of Armorer's own rules, by a parallel session, in `.ai-docs/reports/plans/`. The numbers cited from it are those it gave on 2026-12-25 after its own critique; the critic of this report read the earlier ones.
- Builds on `2026-12-25-landscape-design-systems-completeness.md`, which counted components, pages for them and `llms.txt`: not counted again here.

## Summary

- **The question:** where do mature design systems keep the rules of use (when yes, when no, with what), in what format, what is generated, and how does a rule become final? Landscape, normal level.
- **All 16 publish their rules of use.** In 14 they are on a web site; in two I found them only as a Markdown file in the repository. In 12 they live in another repository or platform than the components. Nine also publish their reasoning, seven of them away from the page of the rule.
- **In the four systems where I compared two copies, the copies disagree:** Primer, Atlassian and Flexoki in a text for agents, USWDS in one colour of 522. Of the 14 systems whose pipelines could be read, one fails when values shown in its rules go stale: Oxide's, for eight colours.
- **«11 projects of 12» does not hold on this set.** Nine write rules in Markdown or MDX, five keep values in JSON, four do both.
- **On agents, one test compares forms:** at Atlassian a server reached 80% of the system's context and a single file 30%. It is a vendor's, on a large system.
- **Four models** come out, with when each is worth it and when it breaks. The choice is left to the design that reads the two reports.

## Questions

| What must we learn? | What waits on it |
| --- | --- |
| Where does each kind of thing live, and what is public? | What leaves the working documents, and what stays |
| What is the format, and what is generated? | Whether a rule is written once or twice |
| What does a page of rules hold, and what does a machine check? | The form of a finished rule |
| Is there a site, when was it born, what does it cost? | Whether a site comes first, later or never |
| How does a rule become final, and change? | The states a rule shows to its reader |
| What serves people and agents together, and what is proven? | Whether anything is written for agents alone |
| How do systems with several media do it? | How one rule serves web, print, slides and programs |

The user's question, in their words of 2026-12-25: «Dove mettere cosa quando fare questo ecc... i componenti okay, ma poi? serve anche un qualcosa per definire le regole no? come fanno i big design systems?»

## Method

- **Terms.** *Value*: a colour, a measure, a duration; its named form is a *token*. *Rule of use*: when yes, when no, where, with what. *Component*: a part, as a button. *Pattern*: how parts solve one task. *Reasoning*: why it was decided so. *CMS*: a program where pages are written in a browser and kept in a database. *Drift*: two copies of one fact that no longer agree. *Twin*: the same page served as plain text. *Port*: the palette carried to another program. *Agent*: an AI tool that writes code. *MCP server*: a service an agent asks. *`llms.txt`*: a plain index of a site, for agents.
- **The 16.** The ten asked for: Carbon, GOV.UK, Polaris, Primer, Material 3, Fluent 2, Atlassian, Spectrum, USWDS, GNOME. Two of a city and a foundation: Helsinki, Codex (Wikimedia). Four small: elementary, with one person committing in the last 12 months; Oxide, with three; Flexoki, one author; Catppuccin, a community around one palette.
- **For the second medium**, also the GOV.UK brand guidelines, the IBM Design Language and the GitHub Brand Toolkit. Google's DESIGN.md is a format, not a system.
- **Read** on 2026-12-25: the public repositories, cloned; the pages as served, and 12 of them seen as images; the npm packages of Primer and Atlassian. `source/counts.py` makes the counts of pages, tokens and drift; `counts.txt` holds its output.
- **Limits.**
  - Five sources are closed: the sites of Polaris, Material and Fluent, the repository of Primer's site, and Flexoki's page. What they are made of is known only where the page says it.
  - Drift was looked for in four systems, where two copies were seen. In the other 12 it was not looked for, so nothing here says they have none.
  - "Last 12 months" counts commits and their authors, without merges and bots, not hours. No system publishes what its site costs.
  - "Not found" means not in the repositories and pages read. For a closed site that is a few pages.
  - Swiss Confederation and Rosé Pine were opened and left out: their rules were not read. No reader took part.

## Evidence

### Where each thing lives

| System | Rules of use | Components and values | Reasoning, public |
| --- | --- | --- | --- |
| Carbon | the site, in a CMS since 2026-09-30 | repository `carbon` | 10 decision records, `docs/decisions` |
| GOV.UK | repository `govuk-design-system` | repository `govuk-frontend` | discussions; "Research on this component" on 26 of 37 pages |
| Polaris | `shopify.dev`, source closed | source closed; the old repository is archived | not found |
| Primer | the site, source closed since 2025-07; token rules in `primitives` | repositories `react`, `primitives` | 11 records in `primitives`, 27 in `react`, `contributor-docs/adrs` |
| Material 3 | `m3.material.io`, source closed | one repository per platform | not found |
| Fluent 2 | the site, source closed; 163 `BestPractices.md` beside the code | repository `fluentui` | 84 files of proposals, `rfcs` |
| Atlassian | in each package: `usage.mdx`, `*.docs.tsx`, `docs/ai/*.md` | the same package | not found |
| Spectrum | Spectrum Hub, a web platform; a JSON copy in `spectrum-design-data` | several repositories | 25 files of proposals, `docs/proposals` |
| USWDS | repository `uswds-site` | repository `uswds` | discussions and a repository of proposals |
| GNOME | repository `hig-www` | repository `libadwaita` | issues and merge requests |
| Helsinki | `site/` of one repository | `packages/` of the same | not found |
| Codex | `codex-docs` of one repository | packages of the same | 13 records, on the site itself |
| elementary | repository `hig` | other repositories | not found |
| Oxide | `design.md`, root of the package | the same package | not found |
| Flexoki | one page of its author's site | repository `flexoki` | "Why?", on the page |
| Catppuccin | `docs/style-guide.md` | repository `palette` | not found |

### Format, generation and checks

| System | Rules written in | Values written in | Generated, or checked |
| --- | --- | --- | --- |
| Carbon | CMS; MDX until 2026-09-30 | TypeScript | a `.md` twin of each page |
| GOV.UK | Markdown | Sass | examples are the real components; HTML validated, moved pages must redirect |
| Polaris | closed | closed | a `.md` twin of each page |
| Primer | MDX, by its own page | JSON5 | `DESIGN_TOKENS_SPEC.md`, from the tokens |
| Material 3 | closed | Sass, in the web library | not found |
| Fluent 2 | closed; Markdown beside the code | TypeScript | the site shows live examples |
| Atlassian | MDX and TypeScript | TypeScript | agent guides, token list and `DESIGN.md`, from the TypeScript |
| Spectrum | web platform; JSON copy | JSON | the JSON is synced from the site, by hand start |
| USWDS | Markdown, YAML | Sass, and a copy in YAML for the site | `llms.txt` is written by hand; an issue open since 2026-09-04 asks to generate it |
| GNOME | reStructuredText | Sass | the build fails on errors of form |
| Helsinki | MDX | JSON | live components in the pages |
| Codex | Markdown | JSON | live components in the pages |
| elementary | Markdown | Sass | hosted by GitBook, which adds `.md`, `llms.txt` and an MCP server |
| Oxide | Markdown | CSS, its colours computed from a few base numbers in JSON | one block of eight colours in `design.md`; **CI fails when it is stale**. Its other tables are typed by hand |
| Flexoki | closed; its README in Markdown | Markdown tables and one file per program | not found |
| Catppuccin | Markdown | JSON | ports, from the palette |

### The page, the path and the upkeep

| System | A page of rules | States shown | People and commits, last 12 months |
| --- | --- | --- | --- |
| Carbon | "When to use" on 39 of 43, "When not to use" on 33; median 1,580 words (archived) | Draft, Preview candidate, Preview, Stable | 20 and 45, until archived |
| GOV.UK | "When to use" on 37 of 37, "When not to use" on 25; median 623 | Trial, Stable | 24 and 531 |
| Polaris | use cases, then the interface | "Deprecated", on 22 pages of the old site | closed |
| Primer | Overview, Guidelines, Accessibility; Do and Don't images | Experimental, Ready, Deprecated | closed |
| Material 3 | Overview, Specs, Guidelines, Accessibility; Do and Don't images; button 2,484 words | not found | closed |
| Fluent 2 | Types, Behavior, Layout, Accessibility, Content; button 1,318 | "Preview" label | closed |
| Atlassian | Examples, Code, Usage, Changelog; Do and Don't images; button 1,605 | Early Access, Beta, General Availability, Intent to Deprecate, Deprecated | closed; a public mirror |
| Spectrum | page and `.md` twin; median 833 words in the copy | not found | closed |
| USWDS | "When to use" and "When to consider something else" on 48 of 48 components | Proposal, Development, Released (Experimental, Stable, Use with caution), Deprecated | 11 and 123 |
| GNOME | "When to use" on 14 of 35 patterns, median 264 words | none found | 3 and 6 |
| Helsinki | "Principles" on 42 of 43, median 395 | Draft, Beta, Stable, Accessible, Deprecated; a label on 34 pages of components | 11 and 276 |
| Codex | "When to use" on 39 of 39, and under it what to avoid on 18 at least; Do and Don't; median 1,016 | not found | 42 and 181 |
| elementary | 33 pages, median 286 words | none found | 1 and 1 |
| Oxide | one file, 4,109 words, ends with Do and Don't | none found | 3 and 53 |
| Flexoki | one page, 1,623 words, with a table from role to colour | versions 1.0 and 2.0 | 1 author of the palette; 251 commits in all, a third by the author |
| Catppuccin | one file, 2,996 words, tables from role to colour | none found | 16 commits, 10 by one person |

### What is measured on agents

| Source | Task and sample | Result | Against |
| --- | --- | --- | --- |
| "Evaluating AGENTS.md", arXiv 2602.11988 v3, 2026-09-29 | issues of real repositories, several agents | context files do "not generally improve task success rates", cost "over 20%" more; their instructions "are well followed" | about code, not design |
| "On the Impact of AGENTS.md", arXiv 2601.20404 v2, 2026-03-30 | 10 repositories, 124 pull requests | median time 28.64% less, output tokens 16.58% less | measures speed, not quality; disagrees with the first on cost |
| Vercel, 2026-01-27 | new Next.js functions | no docs 53%; a skill 53%; a skill the agent is told to use 79%; an index in `AGENTS.md` 100% | the vendor's own test; sample not given |
| Atlassian, 2026-06-15 | a log-in screen in its own code | **context of the system reached:** none 5%, MCP 80%, skill 80%, `DESIGN.md` 30%. Tokens, in millions: 4.20, 3.75, 4.43, 7.21. Minutes: 6:19, 5:01, 5:23, 6:46 | the vendor's own; "should not be seen as conclusive", its words; its guidance is 2.5 MB |
| Ahrefs, 2026-05 | 137,210 domains | 97% of the `llms.txt` found had no request in a month | sites of every kind; its clients |
| Adobe, `hub-mcp-eval.yml` | 15 scenarios on Spectrum's rules | the 12 weekly runs on record were all skipped | the test exists; no result is public |

## Findings

**1. In 12 of 16 the rules live in another repository or platform than the components; in four they share one.**
- Observed: Atlassian, Helsinki, Codex and Oxide keep both together. Primer does both: pages apart, token rules inside the tokens. All 16 are public to read, and 14 are a web site. Patterns and the guide to words sit with the rules, not with the code, wherever I saw them: patterns at GOV.UK, USWDS, GNOME, Helsinki and Carbon; words at Atlassian, Codex, GNOME, elementary and Spectrum.
- Read: the rules are a product of their own, finished and public. Neither place is the norm of small systems: of the four small ones, one keeps them together and three apart.

**2. Nine systems publish their reasoning, and seven of them only away from the page of the rule.**
- Observed: decision records in Carbon, Primer and Codex; proposals in Fluent and Spectrum; discussions, issues or proposals in USWDS and GNOME. Two put some of it on the page: GOV.UK, with "Research on this component" on 26 of 37, and Flexoki, with a short "Why?". The titles of the records of Carbon, Primer and Codex name engineering choices; Primer's on contrast is the nearest to a rule of use.
- Read: the usual reader gets the rule, and the papers stay elsewhere. The two exceptions show the form that can stay: a few lines of why, beside the rule.

**3. Nine of 16 write rules in Markdown or MDX, five keep values in JSON, four do both: Primer, Helsinki, Codex, Catppuccin.**
- Observed: the claim to verify was «11 of 12». Of the 12 whose source is known, nine are in Markdown or MDX; the others are Carbon (CMS), Spectrum (web platform) and GNOME (reStructuredText). Values are more often in Sass, TypeScript or CSS (nine) than in JSON (five); one keeps them in Markdown and one is closed. YAML holds the source of the values in none of the 16; USWDS has a copy in it, for its site.
- Read: text in Git is the common form, not a law, and two large systems left it: Carbon went from MDX to a CMS in 2026, and Spectrum's new site is on a web platform. Which 12 the claim counted is not known, so it is not proven wrong on its own set.

**4. In the four systems where two copies of a rule or value were compared, the copies disagree; in three, one of the two is a text for agents.**
- Observed: Primer's guide, written by hand and addressed to an agent, says `--bgColor-*-emphasis` "MUST pair" with `--fgColor-onEmphasis`; its generated file says `fg.default` for attention, "due to yellow contrast". Both ship in one package. Atlassian's `llms-tokens.txt`, served on the day, differs from its package 20.17.0 in 111 of the 112 colours compared; the page warns that its values "are examples". In one Atlassian package `subtle` is for "secondary actions" in one file and "tertiary" in another. Flexoki's `.cursorrules` still describes the palette before version 2.0. USWDS copies its colours by hand into its site: one of 522 differs, `gray-90`.
- Read: a copy by hand can be kept, as USWDS nearly does with a team. The text written again for agents fared worst, perhaps because fewer people reread it. It should be generated or not exist.

**5. Of 14 systems whose pipelines could be read, one fails when values shown in its rules go stale: Oxide's, for one block of eight colours.**
- Observed: `design-md:check` runs in `ci.yml` and compares that block of `design.md` with the CSS. The tables of type sizes, corners and breakpoints in the same file are typed by hand and not checked, and no rule is. The file dates from 2026-08-25 and has one commit. Fluent's pipeline fails on stale generated files of its interfaces, not of rules; Atlassian's is closed. Others avoid the copy: GOV.UK shows real components and says "Avoid using screenshots"; Helsinki and Codex put live components in the page.
- Read: the check is cheap, but young and partial: a trace of the idea, not proof that it holds over time. It could cover the values in a text, never the sense of a sentence.

**6. "When to use" is a usual heading in five of the seven systems whose pages were counted; four of the five also say when not.**
- Observed: "When to use" on all 37 components of GOV.UK, 48 of USWDS and 39 of Codex, on 39 of 43 of Carbon and 14 of 35 of GNOME. When not: a heading on 25 of 37 at GOV.UK, 33 of 43 at Carbon, "When to consider something else" on 48 of 48 at USWDS; at Codex a list or a sentence, "Avoid using Button when", on at least 18 of 39, counted by reading. In GNOME no such heading. Helsinki and elementary use other headings. Median length goes from 264 words (GNOME) to 1,580 (Carbon). Right and wrong examples, marked as such: Primer, Atlassian, Material, Fluent, Carbon (31 files) and Codex (29).
- Read: the shape to expect is: what it is, when, when not and what instead, how, right and wrong, access.

**7. Machines check the form of the page, and in the user's code the values and some "use this, not that"; I found none that checks a "when".**
- Observed: pages are checked for valid HTML and links at GOV.UK, for links and access at USWDS, for errors of the build at GNOME. Five systems publish a linter, a program that reads the user's code: Carbon, Primer, Atlassian, Polaris, Fluent. Atlassian's has `ensure-design-token-usage`, `no-deprecated-apis` and `no-html-button`, which refuse a raw value, an old name and a bare button.
- Read: the inventory counts 271 rules in Armorer: 28 refuse or fix the work of who uses it, and 127 are only a sentence. That many rules are only sentences is normal. The sentence must then be easy to find.

**8. In the five systems where both births could be dated, the repository or file of the rules is 9 to 47 months younger than that of the code.**
- Observed: GOV.UK 9 months, USWDS 14, Carbon 28, Primer 43 from its first CSS; Oxide 47, for a file and not a repository. An earlier home elsewhere would shorten these times: they are upper bounds. Upkeep differs by two orders: 531 commits by 24 people at GOV.UK, one commit by one person at elementary, whose guide sends readers to GNOME for the "sections that have not yet been written".
- Read: in these five the rules came out after the code. A site can be left alone and still stand, at the price of its gaps.

**9. States belong to components: seven systems show them today, and in the pages read none gives one to a single rule.**
- Observed: Carbon four, GOV.UK two, Primer three, Atlassian five, Helsinki five, USWDS four phases with their steps, Fluent a label; Polaris's old site marked 22 pages "Deprecated". GOV.UK moves a component from Trial to Stable after six months with no negative feedback; USWDS leaves a proposal open for 45 days at least. Changes are dated on the page: a `changelog.yml` for each of GOV.UK's 37 components, 166 files with 851 entries at USWDS, 48 of them on guidance. A part that leaves is announced first: Atlassian removes nothing "without a clearly announced deprecation period". In GNOME, elementary, Oxide and Catppuccin no state was found.
- Read: long paths serve many contributors. For one person, two states and a dated line for each change may be enough. The inventory marks each rule of Armorer as final, provisional or in review; no source read here offers a model for a state on a single rule.

**10. Five sources measure something about agents; one compares ways of giving a design system, and there the server did best and the single file worst.**
- Observed: of the 16, nine serve plain text or an index for agents. In seven I found none that is kept up: GOV.UK, Material, GNOME, Helsinki, Codex, Catppuccin, and Flexoki with its old `.cursorrules`. In Atlassian's test the server and the skill reached 80% of the system's context against 30% for `DESIGN.md`; the server used half the tokens of the file, and less time. The two papers disagree on cost, and neither finds more tasks solved. In Vercel's test an index always in view beat a skill the agent had to choose to open. Adobe's test has no public result, and its format has a field for agents that 0 of 58 files fill.
- Read, proven little: agents do follow instructions they are given (the first paper); whether they open what they must look for is one vendor's test. On demand beats all at once when the guidance is large: again one vendor's, at 2.5 MB. Whether that holds for a few hundred rules is not known. **Fashion until measured:** `llms.txt`. Of those found by Ahrefs, 97% had no request in a month, and no source read measures one on a design system.

**11. Systems with several media do one of three things: split by medium inside a subject, split into two sites, or state one rule across media. Rules made for slides are almost absent.**
- Observed, inside a subject: GOV.UK's brand guide has one file of colours, each with its `uses` (web, app, social, print, chart, map), and each page draws only its own. A comment in that file says "CMYK and Pantone are only defined where the colour is approved for print use". Colour, type and logo have pages by medium.
- Observed, two sites: IBM separates one design language, with posters and business cards among its examples, from its implementations; GitHub and Helsinki keep brand and product apart.
- Observed, one rule: Atlassian's `DESIGN.md` is for "product UI, slides, charts, dashboards", and gives one background to "every standalone surface", "email, slides, exported documents" among them. That is the one rule on slides I found; GitHub's page on presentations is a paragraph and a template "For GitHub Staff only". GNOME and elementary serve programs, and keep rules apart from the toolkit.
- Read: a rule can be said once by role, with the medium as a property of the value. For slides there is little to copy.

**12. Three of the four small systems keep their rules of use in one text.**
- Observed: Oxide 4,109 words, Catppuccin 2,996, Flexoki 1,623 on one page. Catppuccin adds two files for who ports the palette. Flexoki and Catppuccin give a table from role to colour, and others carry it to dozens of programs. elementary has 33 pages, hosted for free by a third party.
- Read: one text works at this size. Armorer has 271 rules by the inventory; at 20 words each, my guess, that is over 5,000 words, past the longest of the three.

### The four models

What sets them apart is one thing: **where the only copy of a rule is written.** They can be joined, if each rule still has one home. Material, Polaris and Fluent's site are in none: their source is closed.

| | A. In the data | B. One text | C. A text for each subject, in Git | D. On a web platform |
| --- | --- | --- | --- | --- |
| The rule is | a field of the token or part | a section of one file | a file of its own: beside the part, or in a place of its own | an entry in a CMS |
| Seen at | Primer's tokens, Atlassian's `*.docs.tsx`, GOV.UK brand colours | Oxide, Catppuccin, Flexoki | beside the part: Atlassian's `usage.mdx`, Fluent's `BestPractices.md`; apart: GOV.UK, USWDS, GNOME, elementary, Helsinki, Codex | Carbon, Spectrum |
| Generated from it | the guide, the site, the text or server for agents | nothing, or little | the site; examples and values drawn from the code | the site, copies for code and agents |
| Its strongest case | one source feeds people, agents and every medium; the measured server of Atlassian is fed this way | Flexoki's values, rules and why fit one page; the smallest teams read chose it | the most used: 8 of the 14 systems placed; holds examples, history and, at GOV.UK, a state for each file | Carbon left files in Git for it in 2026; *who writes needs no Git* |
| Worth it when | a rule belongs to one named thing, and several outputs need it | few rules, few writers | rules join several things, need examples, and have many readers | many write, and not in Git |
| Breaks when | the rule is about a composition of many things: Primer keeps a guide by hand beside its data, and the two disagree | *it outgrows one reading; it goes stale unseen, as Flexoki's copy did* | values are typed again in the page, as in one colour at USWDS; gaps stay open, as at elementary | the code needs the rules back: Adobe syncs a copy from its site, started by hand |
| *For one person* | *one text to keep, but a schema and a generator to build and maintain* | *the least to build; the split comes later, if it grows* | *cheap to write; a site is extra work, or a free host as elementary does* | *no site to build; an account or a service to keep, and rules out of the code's history* |
| *Several media* | *a field for the medium, as GOV.UK's `uses`* | *a part for each medium; the text grows with them* | *a page or a part for each medium, as GOV.UK* | *as C* |

The cells in *italics* are my reading: no source read measures them. Where a rule sits beside its part or apart is a choice inside C: beside, it changes in the same commit; apart, a rule that joins several parts has a place.

## Opportunities

From the findings, for the design that will choose. They hold for more than one model, and none is an order of work.

1. **Give each rule one home by its kind** (findings 1, 4 and 12): a rule on one value and a rule that joins several things need not live in the same form.
2. **Do not type a value twice: draw it, or fail when it is stale** (findings 4 and 5). Oxide shows the mechanism, on eight colours only.
3. **Test the form on an agent before adding one for agents** (finding 10). The blind trial of the inventory, where 22 of 156 choices broke a signed rule, is a starting line: run it again on the new form, against a server or an index if the rules grow.
4. **Show the state and the date of a rule where the rule is read** (finding 9).
5. **Make the medium a property** (finding 11), so that web, print, slides and programs share a rule and differ only in what differs.
6. **Decide the site apart from the texts** (finding 8): models A, B and C can start without one; D is one.

**One-way doors,** for whichever model is chosen: a public address, since others link to it (GOV.UK's build asks a redirect for each page that moves); the name of a field or a file that others read from the package; and moving the rules to a platform, which takes them out of the history of the repository.

**A constraint for all four:** nothing outside `.ai-docs/` may name it or point to it (`CLAUDE.md`, ADR 0002). A finished rule must carry its own short why. No source read here does otherwise with papers it keeps private.

## Open questions

- **Which form does a person find faster?** Nothing read measures it. A test of tasks with three to five people who build a page, a sheet and a slide with the finished rules would.
- **Which form makes an agent follow a rule better, on a system of this size?** One file, files by subject and a server have never been compared at a few hundred rules in what was read. The blind trial of the inventory, repeated on two forms with the same tasks and several runs of each.
- **What does the upkeep cost in hours?** Only the teams know: a short interview with the keepers of two small systems.

## To decide

Nothing is asked. The request keeps the choice of the model for the design that follows, which reads this report and the inventory; no ADR leaves open a choice that belongs here.

## Independent critique

- Level: normal, because a design is built on this landscape.
- Critic: `.claude/agents/critic.md`.
- Count: 17 findings: 17 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 146,992 tokens, 6.5 minutes.
- Brief and reply, word for word: `2026-12-25-landscape-usage-rules/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted | the page of 2026-06-15 read again: the column is there. It is now in the table, in finding 10 and in the Summary. | held: `.claude/skills/ricerca-analizza/SKILL.md`, "with what in it speaks against the finding" |
| 2 | Accepted | both abstracts read again. The title now says the count; "proven" is kept to what each source shows. | held: `.claude/skills/ricerca-analizza/SKILL.md`, "The title of a finding and each line of the Summary say only what was observed" |
| 3 | Accepted | one pair of marks, lines 96 and 107, and the tables below them typed by hand. Findings 5, model B and opportunity 2 say so. | work: the script was read, the file it fills was not searched for its marks |
| 4 | Accepted | 34 `tabs.mdx` with a label, and the five states in `StatusLabelTooltip.js`. Every other "not found" of the column was searched again: Polaris's old site marks 22 pages. | held: `.claude/skills/ricerca-analizza/SKILL.md`, "after a search of every page read" |
| 5 | Accepted | the table has nine. Finding 2 names the two that keep some reasons on the page. | held: `.claude/skills/ricerca-analizza/SKILL.md`, "is tested against each row of the evidence" |
| 6 | Accepted | the lines were read one by one: at least 18 of 39. Finding 6 says how they were counted. | held: `.claude/skills/ricerca-analizza/SKILL.md`, "is checked on each option, seen" |
| 7 | Accepted | `DESIGN.md`, lines 1015 and 1347. Finding 11 has the third way, one rule across media. | held: `.claude/skills/ricerca-analizza/SKILL.md`, "that set is searched again" |
| 8 | Accepted, with another fix | the evidence holds. The request asks for four models at most, and beside the part or apart is the same file with the same upkeep: it is now a choice inside C, with who does each, and the closed systems are named. | work: the models of this report |
| 9 | Accepted | each cell without a source is now in italics as a reading; the free host is said. | held: `.claude/skills/ricerca-analizza/SKILL.md`, "Observation apart from reading" |
| 10 | Accepted | a row "Its strongest case" for all four; opportunity 6 no longer rules out D. | work: the choice belongs to the next design |
| 11 | Accepted | 14. | none owed, minor |
| 12 | Accepted | 27 in `primer/react`, counted again. | none owed, minor |
| 13 | Accepted | 31 and 29 files, counted again. | none owed, minor |
| 14 | Accepted | the sentence is gone; the age and the one commit are said. | none owed, minor |
| 15 | Accepted | the rule of the count is in Method; a third of the commits are the author's. | none owed, minor |
| 16 | Accepted | five systems, in the title; the caveat is under Observed. | none owed, minor |
| 17 | Accepted | "rules of use"; the comment is called a comment; "twin" and "port" are defined, "seed" is gone. | none owed, minor |

No line of a skill is proposed: each lesson was already written where it is cited.

## Sources

Read on 2026-12-25, at the commit or version named.

- **Carbon:** `carbon-design-system/carbon` `ea5518fc`; `carbon-website` `5e9cd1da`, archived; `carbondesignsystem.com`, button of 2026-10-15, component checklist and lifecycle.
- **GOV.UK:** `alphagov/govuk-design-system` `8887eebf`; `govuk-frontend` `62070ee7`; `govuk-brand-guidelines` `e7848bf`.
- **Polaris:** `Shopify/polaris-react-archive` `3f7954ae`; `shopify.dev/docs/api/polaris`.
- **Primer:** `primer/design` `87f799f2`, archived; `primer/primitives` `4f2d11ba`; `@primer/primitives` 11.10.1; `primer.style`, button, documentation and component status.
- **Material 3:** `m3.material.io`, buttons; `material-components/material-web` `86a9ab8`.
- **Fluent 2:** `fluent2.microsoft.design`, button; `microsoft/fluentui` `2a7b620d`.
- **Atlassian:** `atlassian.design`, button, release phases, `llms-tokens.txt`, `DESIGN.md` 0.0.7; the public mirror `atlassian-frontend-mirror` `ef32f63b`; `@atlaskit/tokens` 20.17.0; its blog of 2026-06-02 and 2026-06-15.
- **Spectrum:** `spectrum.adobe.com`; `adobe/spectrum-design-data` `c4256ad4`.
- **USWDS:** `uswds/uswds-site` `af13d80f`; `uswds/uswds` `5775d507`.
- **GNOME:** `Teams/Design/hig-www` `97028ea`; `GNOME/libadwaita`.
- **Helsinki:** `City-of-Helsinki/helsinki-design-system` `e683b19`. **Codex:** `wikimedia/design-codex` `de7fa3d`.
- **Small:** `elementary/hig` `bdd2cdb`; `oxidecomputer/design-system` `77ab1b54`; `kepano/flexoki` `8d723ba` and `stephango.com/flexoki`; `catppuccin/catppuccin` `d09787d`, `catppuccin/palette`.
- **Other media and formats:** `ibm.com/design/language`; `brand.github.com`; `google-labs-code/design.md` `326ec86`.
- **Agents:** arXiv 2602.11988 v3 and 2601.20404 v2, abstracts; Vercel, 2026-01-27; Ahrefs, on data of 2026-05.
- **Linters on npm:** `stylelint-plugin-carbon-tokens` 5.1.0, `@primer/stylelint-config` 13.6.1, `@atlaskit/eslint-plugin-design-system` 16.23.3, `@shopify/stylelint-polaris` 16.0.7, `@fluentui/eslint-plugin` 1.20.0.
- **Images** of 12 pages of rules, `rules-<system>-2026-12-25.png` with their origin, in the folder of references that `.ai-docs/topics/design.md` names.

**Not verified:** which 12 projects the claim «11 of 12» counted; what the closed sites are written in; that Spectrum Hub runs on Adobe's own platform, which its code suggests; the two arXiv papers beyond their abstracts; Oxide's check, read and not run; the linters of Carbon, Primer, Polaris and Fluent beyond their descriptions.
