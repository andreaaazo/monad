<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design

The facts of today of the design of <PROJECT>, each with the ADR that decided it
(`.ai-docs/agency.md`). Each section is written by the skill named in it, in the turn
of its sign-off, and left out until then.

## What is supported

- Written by `/strategia-definisci` from the mandatories of the brief, completed by
  `/sistema-progetta`. The renders, the tests and the audits read this one list. A row
  gives its values, or the file of the project that holds them once the code does.

| What | Values |
| --- | --- |
| Platforms the project ships to, each at its pinned version | |
| Themes and modes | |
| Densities | |
| Scale factors | |
| Window classes | |
| Locales, and the longest among them | |
| Gamut | |

## Engagement

- One row per gate of "Sign-offs" of `.ai-docs/agency.md`, written by the skill that
  asks it. A gate the brief does not ask for reads "not in the brief".

| Gate | Asked by | Signed on | ADR | Report |
| --- | --- | --- | --- | --- |
| The brief | `/strategia-definisci` | | | |
| The route | `/direzione-esplora` | | | |
| The identity | `/brand-disegna` | | | |
| The name | `/copy-scrive` | | | |
| The foundations of the system | `/sistema-progetta` | | | |
| Each component, until it is built | `/sistema-progetta` | | | |
| The structure of each experience, until it is built | `/ux-progetta` | | | |
| The latest release | `/consegna` | | | |

## Platform of the brand

- By `/strategia-definisci`: its purpose, its personality, the principles of its voice.

## Architecture of the brand

- By `/strategia-definisci`: how the products and parts under the brand relate, what each
  shares and what it may vary.

## Principles of the product

- By `/strategia-definisci`: each trade-off, "this over that".

## Accessibility target

- By `/strategia-definisci`: the dated version of WCAG 3, the version of APCA and the
  level of its readability criterion; whether the user checked the licence of APCA for
  this use, and when; each value WCAG 3 leaves to be determined, with its source
  (`.ai-docs/craft.md`, "Contrast").

## Level references

- By `/strategia-definisci`: for each medium, the origin and the date of each reference
  and where the jump between them lies; and the one folder, outside the repo, that holds
  their images.

## Direction

- By `/direzione-esplora`: the route the user chose, and its idea.

## Identity

- By `/brand-disegna`: the mark, its lockups, clear space and minimum sizes, and where
  its masters live.

## System

- By `/sistema-progetta`: the format of the tokens and its version, the grammar of names,
  the version of the system, its consumers, and its model of contribution.

## Voice

- By `/copy-scrive`: the voice and its tone, the glossary, the names, and the hierarchy
  of messages.

## Open points
