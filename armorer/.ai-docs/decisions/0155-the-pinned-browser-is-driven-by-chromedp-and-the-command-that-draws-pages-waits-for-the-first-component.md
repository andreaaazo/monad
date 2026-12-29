<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0155. The pinned browser is driven by chromedp, and the command that draws pages waits for the first component

- Status: Accepted
- Supersedes: 0140
- Date: 2026-12-29
- Area: `armorer`
- Decided by: the manager session, on the user's delegation: the user asked that day to take what already exists rather than write our own, and why a design system holds a command that draws pages

## Context

- ADR 0140 chose a client of the protocol of the browser written here, and a command, `render`, on it. The client is on the default branch: 392 lines that two tests use, of the style sheet and of the faces. The command was written on 2026-12-29 and did not enter.
- **The reason that rejected `chromedp` there was wrong.** It says that "the lint refuses any import but the standard library (ADR 0020)". ADR 0020 says nothing of imports. The rule of the lint came with `c306a345`, no user decided it, and it spares the tests, where a library is already in use. A list of allowed imports is changed by a line: it is no reason to write a client.
- **The command has nothing to draw:** "no component and no page exists" (`.ai-docs/reports/designs/2026-12-25-render-command.md`, "Goals").
- The trial: `.ai-docs/reports/reviews/2026-12-29-implementation-browser-on-chromedp.md`.

## Drivers

1. A page that lacks a part or throws never looks right, and nothing goes to the network or to the desktop of who runs the tests (principles 11, 16).
2. What exists comes before what we write (principle 8), and nothing stays without a present use (principle 10).
3. Few new parts to trust and to update (principles 10, 14).

## Options

| Option | The guarantees | What exists first | New parts |
| --- | --- | --- | --- |
| Status quo: the client written here | all, each with its test | no: 392 lines, and the protocol is ours to follow | none |
| `chromedp` 0.24.8, through its pipe (chosen) | all, once we wrote four things that the library leaves to who uses it: the crash of a page, a page that goes elsewhere, the last tab, an exception with no object | yes: 224 lines are left, those four, the switches and the words | three modules |
| `puppeteer-core` through its pipe | the same faults to write (its types only, not tried) | yes | Node, a lock and a rule of updates |

## Decision

- Chosen: `internal/browser/` on `github.com/chromedp/chromedp`, and only what a test uses today. The size of the paper, the sheet, the height and the scale of the window go out: the command alone needed them.
- **`cmd/render/`, its task and its pages wait for the first component,** whose images they would compare. What ADR 0140 says of how a page is drawn is where that work starts.
- **0.24.8 and not the latest:** 0.25.0 was four days old, and the repository waits seven days before a new version of a tool. Renovate brings the next.
- **The lint keeps its list, with a rule of its own for this package.** The list says which package may import what: it is no ban on libraries.
- Why it wins: on driver 2, by 168 lines and a protocol that someone else follows. It loses on driver 3, accepted: the three modules enter the tests alone, and nothing that Armorer gives to a reader imports them.
- **What is lost:** an event that the library cannot decode is a line of its log and no fault, where the client written here stopped; and a fault that comes after the last command on a page, before the next `Open`, is not said.
- Details: `.ai-docs/code/internal/browser.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| The client written here | driver 2 | in the trial the tests of the style sheet and of the faces passed on both with no change, in the same time; on 32 pages old and new differ on five, each explained in the report | the library lost a guarantee that a page of ours needs |
| `puppeteer-core` | driver 3 | `LaunchOptions.ts`, 25.4.0, read for ADR 0140 | a second engine had to be driven |
| The command now | driver 2 | the design, "Goals" | a component was there |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The library is before version 1, and an update changes its interface | a pull request of its own, so that its red holds back no other tool; its types move with it alone | the rules of `../.github/renovate.json`, applied to nine names by the code of Renovate itself, by hand; the tests of the package run on each update |
| Its types come from a newer protocol than the browser, 161 against 159, and an event of a new shape is dropped with no fault | the tests run on the pinned browser, and on each update of either | `TestBrowserNamesWhatFailsInAPage` is red when a fault of a page is not heard; the 24 commands that the tests made 0.25.0 send are all in the protocol that the pinned browser serves, with their parameters, by hand |
| What was learned for the command is lost | the design, and "Open points" of the doc of the package | none: a hope |

## Confirmation

- The tests of `internal/browser/`, one for each guarantee, and the two that use it. The rule `armorer-browser` of the lint refuses any other library there, and `armorer` this one elsewhere.
- None sees a command that enters before a component: the review reads this ADR.

## Critique

- `.ai-docs/reports/reviews/2026-12-29-implementation-browser-on-chromedp.md`. The strongest objection: a page whose own script throws stopped the whole test program, and named nothing, where the client written here said the file and the line. True, and mended with its test; the claim that nothing was lost was too wide, and "What is lost" now says what is.

## Consequences

- Whoever adds a library to a package of Armorer writes its line in that list, with the reason in the doc of the package.
- The increments 2 and 3 of the design are not built until there is a component.

## Revisit when

- The first component is built, or the library stops being kept.
