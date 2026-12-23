<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Decisions

The register of the ADRs of the project: one line for each, in the order they were
written. A line is only ever added, never changed: the status of an ADR is in its file,
and a new decision that replaces an old one says so in its own line. Read from the top,
this is the history of the project.

| ADR | Date | Area | Decision |
| --- | --- | --- | --- |
| [0001](0001-adopt-the-harness.md) | <YYYY-MM-DD> | `.ai-docs` | What Claude knows of the project lives in `CLAUDE.md`, its copy `AGENTS.md`, and `.ai-docs/`, kept by Claude alone, and the skills act as the roles of an engineering company, hold their bar, and get the critique their risk asks for |
| [0002](0002-nothing-outside-the-harness-points-to-ai-docs.md) | <YYYY-MM-DD> | `.ai-docs` | Nothing outside `CLAUDE.md`, `AGENTS.md`, `.claude/` and `.ai-docs/` names or points to `.ai-docs/` or what it holds, and a change inside it is described by what changes; words only |
| [0003](0003-the-design-work-follows-a-design-agency.md) | <YYYY-MM-DD> | `design` | The design work follows the roles of a design agency on the Double Diamond, is judged on renders by a crit and an independent visual critic, and holds to OKLCH, WCAG 3 and contrast by APCA |
| [0004](0004-the-figma-file-main-defines-the-brand-and-is-read-first.md) | 2026-12-19 | `design` | The Figma file Personal Brand → Main defines the brand, and every session reads it first through the Figma MCP, named without its link, and stops when the MCP or the file is not available |
| [0005](0005-the-colour-language-holds-the-field-and-lights-the-crest.md) | 2026-12-19 | `design` | The colour language holds the field and lights the crest: one owned hue spent by rank, one meaning for the violet per view, states below the signal, one brand with no product colour |
| [0006](0006-the-accessibility-target-is-wcag-3-editors-draft-apca-0-1-9-and-arc-gold.md) | 2026-12-19 | `design` | The accessibility target is WCAG 3 at its Editor's Draft of 9 December 2026, contrast by APCA 0.1.9 at ARC Gold with both colour exchange rules, and Lc 45 for focus indicators and graphical objects |
| [0007](0007-the-colour-language-follows-the-route-paper-and-hairline.md) | 2026-12-20 | `design` | The colour language follows the route Paper and hairline: paper under Paper White, structure in Flux Blue hairlines, ink text, one ringed violet node at the joint |
| [0008](0008-the-tokens-are-dtcg-2025-10-data-in-the-repository-the-only-source.md) | 2026-12-20 | `design` | The tokens are DTCG 2025.10 data in the repository, the only source, and code and Figma Variables are generated from them |
| [0009](0009-token-names-say-the-role-color-category-role-state.md) | 2026-12-20 | `design` | Token names say the role, `color.<category>.<role>[.<state>]`, over primitives named by brand label, lightness and hue |
| [0010](0010-the-colour-foundations-derive-the-neutrals-from-void-and-paper-under-one-rule.md) | 2026-12-20 | `design` | The colour foundations derive the neutrals from Void Black and Paper White under one rule, and give 26 roles in light, dark and the Brand context |
| [0011](0011-armorer-is-0-x-until-a-product-uses-it-then-names-change-only-through-a-deprecated-alias.md) | 2026-12-20 | `design` | Armorer is 0.x until a product uses it; from 1.0.0 a name changes only through a deprecated alias kept for one major version |
| [0012](0012-the-first-persistent-consumer-figma-or-code-moves-armorer-to-1-0-0.md) | 2026-12-20 | `design` | The first persistent consumer, Figma or code, moves Armorer to 1.0.0, and the sync to Figma keeps each variable's identity across updates and renames |
| [0013](0013-the-grammar-of-names-gains-a-variant-slot-and-one-token-per-state.md) | 2026-12-20 | `design` | The grammar of names gains a variant slot and one token per state, `color.<category>.<role>[.<variant>][.<state>]` |
| [0014](0014-the-revised-colour-foundations-keep-data-quiet-and-give-selection-its-forms.md) | 2026-12-20 | `design` | The revised colour foundations keep data quieter than the result, give selection, disabled, placeholder and highlighted text their forms, and are proven on every combination; supersedes 0010 |
| [0015](0015-the-four-families-are-committed-from-the-owners-installed-originals.md) | 2026-12-20 | `design` | The four families enter the repository from the owner's installed originals, each with its version and hash, under the owner's licences |
| [0016](0016-a-work-gets-at-most-two-reviews-and-two-crits-and-ready-with-fixes-ends-one-with-important-findings.md) | 2026-12-20 | `.claude/skills` | A work gets at most two reviews and two crits, the second on the fixes, then the user decides; "ready with fixes" ends one with only important findings |
| [0017](0017-each-work-lives-in-its-own-worktree-and-consegna-brings-it-squashed-into-the-checkout-of-the-user.md) | 2026-12-20 | `.claude/skills` | Each work lives in its own worktree, where Claude commits as the user; `/consegna` merges the default branch into it, resolves the conflicts there, and brings it squashed into the checkout of the user, who commits and opens the pull request |
| [0018](0018-the-third-colour-foundations-are-measured-where-the-reader-meets-them.md) | 2026-12-20 | `design` | The colour foundations, third round, are measured where the reader meets them: at 18 px, in every combination and nesting the system supports, and on the pages as rendered; supersedes 0014 |
| [0019](0019-the-fonts-are-published-alone-after-checks-on-the-machine-of-the-user.md) | 2026-12-21 | `design` | The four families are published alone, in an increment of their own, after their hashes and licences are checked on the machine of the user before the push; supersedes 0015 |
| [0020](0020-armorer-code-is-written-in-go.md) | 2026-12-21 | `armorer` | Armorer's code, from its token resolver on, is written in Go |
| [0021](0021-the-renders-of-a-report-stay-in-the-repository-beside-it.md) | 2026-12-21 | `.ai-docs` | The renders of a report stay in the repository beside it, each at its size of use and never twice |
| [0022](0022-in-armorer-go-a-doc-comment-is-the-description-principle-7-allows.md) | 2026-12-21 | `armorer` | In Armorer's Go, a doc comment is the description principle 7 allows, and no other comment is written |
| [0023](0023-armorer-is-one-go-module-its-tokens-data-resolved-by-a-dtcg-subset-the-official-suite-proves.md) | 2026-12-21 | `armorer` | Armorer is one Go module: its tokens are data in `armorer/tokens/`, resolved by a strict DTCG subset in `internal/dtcg` that the official schemas and test suite prove |
| [0024](0024-the-colour-engine-generates-what-a-signed-rule-derives-and-keeps-every-decision-authored.md) | 2026-12-21 | `design` | The colour engine generates what a signed rule derives, keeps every decision authored in DTCG, checks roles by constraints, and writes their provenance apart; supersedes 0008 |
| [0025](0025-the-resolver-defaults-to-the-evidence-context-and-to-light-which-yields-to-the-reader-and-the-system.md) | 2026-12-21 | `design` | The resolver defaults to the `evidence` context and to `light`, which yields to the reader's choice, then to the system's |
| [0026](0026-every-mise-toml-that-pins-go-shuts-out-the-go-settings-of-the-machine.md) | 2026-12-21 | `armorer` | Every `mise.toml` that pins Go shuts out the Go settings of the machine, and the root sets none |
| [0027](0027-the-go-modules-shut-out-eleven-settings-and-keep-the-tools-of-mise-first-in-the-path.md) | 2026-12-22 | `armorer` | The Go modules shut out eleven settings of the machine, and keep the tools of mise first in the `PATH`; wins on the list of 0026 |
| [0028](0028-the-title-and-serif-families-are-open-again-and-only-openly-licensed-fonts-enter-the-repository.md) | 2026-12-23 | `design` | DIN Next W1G and Tiempos are no longer fixed and none of their files enters the repository; their replacements have an open licence read at its origin, Barlow and Literata go to the type brief, and Inter and JetBrains Mono stay; supersedes 0019 |
| [0029](0029-the-type-of-main-is-a-template-and-no-source-and-armorer-designs-its-type-from-zero.md) | 2026-12-23 | `design` | The type of Main is a template and no source, never opened: Armorer designs its type from zero with Barlow, Inter, Literata and JetBrains Mono; wins on a line of 0004 and on one of 0028 |
| [0030](0030-the-type-language-lets-nothing-sink-and-raises-one-thing.md) | 2026-12-23 | `design` | The type language lets nothing sink and raises one thing: the proof stays at reading size, and in a view one element rises |
| [0031](0031-armorer-sets-its-own-values-for-the-text-requirements-wcag-3-leaves-open.md) | 2026-12-23 | `design` | Armorer sets its own values for the text requirements WCAG 3 leaves open, and its minimum sizes: 18 px, 16 in controls, 12 pt in A4, 12 px for secondary text |
| [0032](0032-the-type-language-makes-no-claim-bigger-than-its-proof.md) | 2026-12-23 | `design` | The type language makes no claim bigger than its proof: a claim is as tall as the two, three or four lines that prove it, and stands beside them |
| [0033](0033-the-open-fonts-enter-as-whole-families-from-the-tags-of-their-projects-with-barlow-at-1-408.md) | 2026-12-23 | `design` | The open fonts enter as whole families from the tags of their projects, byte for byte, with Barlow at 1.408 for its figures, and a test refuses every other font in the repository; wins on a line of 0028 |
