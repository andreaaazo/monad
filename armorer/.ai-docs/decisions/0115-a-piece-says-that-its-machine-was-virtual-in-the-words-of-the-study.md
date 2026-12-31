<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0115. A piece says that its machine was virtual, in the words of the study

- Status: Accepted
- Date: 2026-12-24
- Area: `design`
- Decided by: the session `manager-sessioni-claude`, to which the user delegated the answer that day

## Context

- Its number was 0045 until 2026-12-24, when it met the default branch.
- The first two rounds of the data foundations wrote the conditions from the names of the columns: "on a desktop with NVMe". The doc of that study, `../monados/docs/benchmarks/disks.md`, says that the disks are simulated, in a virtual machine, and that "Only the difference has a meaning". The words were false on every page, slide and cover of the disks. Found while the third round was made: `.ai-docs/reports/systems/2026-12-24-data-foundations-3.md`, "The words of the conditions".
- A page and a slide have room for the whole sentence. A cover has two rows for its proof and its conditions, and each word there costs covers.

## Drivers

1. A piece met alone is true, from ADR 0103: a cover is the piece most often seen alone.
2. A claim is never stronger than its runs, from ADR 0103.
3. As many real results as can have a cover.

## Options

| Option | True alone | Not stronger than its runs | Covers, of 77 results |
| --- | --- | --- | --- |
| Status quo: "desktop" | no | no: a reader thinks of a real desktop | 68 |
| "desktop, VM" on every cover (chosen) | yes | yes | 62 |
| The machine said on pages and slides, not on covers | no, on the piece that travels furthest | no | 68 |

## Decision

- Chosen: a condition is written in the words of the doc that says how the result was measured. For the disks: "on the simulated NVMe of a desktop, in a virtual machine", and on a cover "desktop, VM". The same for boot, memory and cable: "in a virtual machine", "VM".
- Why it wins: on drivers 1 and 2. It costs six covers; each of the six still has its slide and its A4 page.
- Details: `.ai-docs/topics/design/data/contract.md`; the test of its sentence, of the foot of an image and of the canvases: `.ai-docs/code/internal/result.md`, "How the verdict is held". No code refuses a piece that leaves out a condition, which wins on that line of "Confirmation": ADR 0171.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | drivers 1 and 2 | the doc of the study | the disks were measured on real machines |
| Not on covers | driver 1 | the count, made with and without the word | a cover never travelled without its page |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| "VM" is not known to every reader | the slide and the page say "in a virtual machine" | none on the cover itself: a hope |
| The next study writes its conditions from a name again | the line in `/sistema-progetta`, and the words of the conditions in one table beside the extraction | none: a person reads the doc of the study |

## Confirmation

- None in the project yet: the increment "The contract" brings the results with their conditions. That a piece leaves out a condition is refused by the reading; that a condition is true is read by a person.

## Critique

- `.ai-docs/reports/crits/2026-12-30-docs-slide.md`, "ready with fixes", on the first piece built. The strongest finding on this decision is 1, important: the disks were read again beside their study, the network was not. Its upload sends no file, and its line is simulated. The new words wait for the user.

## Consequences

- The covers of the composition of the media say "3 runs, desktop" with no "VM": its work is told.

## Revisit when

- monados measures its disks on real machines.
