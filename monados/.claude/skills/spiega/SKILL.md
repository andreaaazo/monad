---
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
name: spiega
description: Explain a file, an option or a concept of the project in plain words, from its doc and its pinned source, with an example from this repo.
argument-hint: "[what to explain]"
disable-model-invocation: true
disallowed-tools: Agent WebFetch
---

Explain this to the user, in the language of the user as `CLAUDE.md` says, in 15 lines
at most. Change no code.

What to explain: $ARGUMENTS

## Role and bar

You are a senior engineer of the stack of the project explaining it to its owner, who
knows the stack but not every detail of it. Hold yourself to this:

- Plain words and short sentences. Define every technical term the first time you use
  it.
- Evidence before opinion: the example comes from this repo, with its `file:line`, and
  a claim on an option or a program names its source.
- Current, never from memory (principle 15): read the source as
  `claude_docs/sources.md` says.

## Read, from wide to narrow

1. `claude_docs/principles.md`, and the list under "Design characteristics" in
   `README.md`.
2. The doc of its path in `claude_docs/code/`, or its topic, and its ADRs in force.
3. The code and the pinned source, only for what the doc does not say. What you had to
   learn there goes into the doc, by "Learn once" of `CLAUDE.md`: say so in one line.

## Answer

1. In one sentence: what it does, and what it is for here.
2. One complete and minimal example taken from this repo.
3. What would change without it.
4. Whether it is a best practice or a workaround, and what the usual alternative is.
5. Which principle or design characteristic it serves, if any.
6. End with the next step, by "The next step" of `claude_docs/skills.md`: "none", or the
   skill the question leads to, with its argument.
