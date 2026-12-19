<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0012. The home has one file per topic, and a folder only for a topic with a file that is not a module

- Status: Accepted
- Date: 2026-12-18
- Area: `modules/home`
- Decided by: user

## Context

- The home slice holds Git and bash today, and will hold dozens of programs, each with its
  settings and its state. The owner doubted the layout: "un file per argomento ma poi
  diventa pieno di file".
- The layout of a slice is one file per topic, named after the topic and not the program
  (the user decided, `claude_docs/code/modules.md`). A topic here is a job of the person:
  the shell, the terminal, the editor.
- Analysis: `claude_docs/reports/designs/2026-12-18-structure-of-the-home.md`.

## Drivers

1. Modular, Orthogonal (principle 1): a program is added or removed in one place.
2. Transparent, Explicit (principle 6): the place of a program is found without a search.
3. Essential, and consistent with the other slices (principles 10 and 13).

Constraints, choices of the user on 2026-12-18:

- The settings are written in Nix, through the options of home-manager; a native file only
  where home-manager has no module, or where the configuration is code.
- The source of the programs the owner writes lives outside the home.
- A tool has one configuration, which the server will use too, "con impostazioni diverse",
  if needed; today only the workstation uses the home.

## Options

| Option | Modular | Found without a search | Essential and consistent |
| --- | --- | --- | --- |
| Status quo: one file per topic, with no rule for a file that is not a module | one file; a Lua file or an image has no place (verified) | by the job; a program between two needs a choice | the layout of every slice (verified) |
| One file per topic, and a folder for a topic with a file that is not a module | one file or one folder | the same | the same layout, with one exception |
| One file per program | one file | by the name, with no choice; home-manager keeps 409 files and 29 folders so (`modules/programs/` at `e101d9a`, verified) | dozens of files of a few lines (inferred); against the name of the topic |
| Folders by area (`terminal/`, `desktop/`, `dev/`) | one file | two choices: an editor is of the terminal and of development | a level no slice has (verified) |

## Decision

- Chosen: one file per topic; a topic with a file that is not a module, as a configuration
  in Lua or an image, is the folder `modules/home/<topic>/`, whose `default.nix` is the
  module of the topic, with the file beside it.
- Why it wins: the files grow with the jobs, 15 to 25 for the programs of `README.md`
  (inferred), and not with the programs; and it is the layout of every slice. It loses on
  driver 2 to one file per program: accepted, since the owner prefers fewer files.
- Details: `claude_docs/code/modules/home.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | no place for a file that is not a module | no topic ever had one |
| One file per program | driver 3 | the list of programs of `README.md` | the topics came to hold programs with no job in common |
| Folders by area | drivers 2 and 3 | an editor fits two areas | the topics were too many to read in one list |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A topic becomes a bag of programs | a topic is a job, never a kind (`tools`, `cli`, `packages`) | a hope: the review reads it |
| The server cannot take a topic whole | a program of the terminal and one of the screen never share a topic | a hope until that role exists |

## Confirmation

- None: what a job is, and which programs serve it, is a judgment no check can make. The
  review of a change to the home reads it against this ADR.

## Critique

- `claude_docs/reports/designs/2026-12-18-structure-of-the-home.md`, "Independent
  critique". Strongest objection, its finding 1: the folder changes a layout the user
  decided, and nobody had asked. It went to the user, who chose it.

## Consequences

- In the folder of a topic `default.nix` is a module, not an index as in the folder of a
  slice: a topic has one module, so an index would list one line.
- When the server turns the home on, the topics it uses get their switch and the settings
  that differ, and no file moves.

## Revisit when

- A second role turns the home on.
