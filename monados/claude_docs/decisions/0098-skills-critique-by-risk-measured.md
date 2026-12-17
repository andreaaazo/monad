<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0098. Every skill acts as a role, holds its bar, stays free of the facts of the code, gets the critique its risk asks for, keeps its proofs on disk, and is measured on seeded faults (supersedes 0087, 0089)

- Status: Superseded by 0100
- Supersedes: 0087, 0089
- Date: 2026-12-16
- Area: `claude_docs`
- Decided by: Claude, approved by user

## Context

ADR 0089 gave every run of a skill an independent critique. A review of the skills on
2026-12-16 found that it applied the most process to everything: a change that went
through every skill started up to seven subagents and their rebuttals, where one critic
had cost 230,374 tokens and 13 minutes and its rebuttal 243,482. It found too that the
proofs of `/implementa` lived only in the conversation, that "ready" had no rule, and
that the counts said how often a critic was right but never what it missed. The user
agreed to the eight changes it proposed. The analysis:
`claude_docs/reports/studies/2026-12-16-risk-levels-and-evals.md`. This ADR merges
ADRs 0087 and 0089 with them, since the reports of implementations and evaluations
widen the kinds of 0087; each choice of the user keeps its mark.

## Drivers

1. Independence where a fault costs most, from "Verifiable" and "Rigorous" of
   `README.md` and principle 11: a fault is found before it reaches a machine, by a
   reader that did not make the work.
2. Cost in proportion to the risk, from principles 10 and 18.
3. Value measured, from principle 18: what each reader finds, and what it misses.
4. Work that outlives its session, from "Reproducible" and principle 9: what the next
   skill needs is on disk, once.

Constraints of the user: at most three subagents in a run, each at effort `medium`; no
`WebFetch`; a skill starts only when the user starts it; no hooks of Claude Code (ADR
0086).

## Options

| Option | Independence | Cost | Measured | Outlives the session |
| --- | --- | --- | --- | --- |
| Status quo, ADR 0089: the whole critique in every run | everywhere, the same depth for a doc as for a disk (verified on the skills of 2026-12-16) | up to seven subagents in one change, with rebuttals; one critic 230,374 tokens, 13 minutes (verified, study of ADR 0089) | how often a critic is right, never what it missed (verified, `critique.md` of 2026-12-16) | the proofs of a test only in the conversation (verified, `/implementa` of 2026-12-16) |
| Levels by risk, proofs on disk, seeded faults | the full critique where the checklist names a one-way door or what stops or opens a machine; one critic elsewhere; none where nothing that runs changes; `/consegna` sets the level again from the change (verified, `critique.md`) | none at the light level, one subagent at the normal, as today at the full (verified) | a count for every subagent, and the recall of the reviewer and each critic on seeded faults, at the normal and the full level, most of which no task finds (reproduced on 2026-12-16) | the report of an implementation holds its proofs, and `/consegna` reads it (verified) |
| The user names the level of every run | as good as each choice (inferred) | one more decision in every run, none when the user names nothing (inferred) | as the levels | as the levels |
| One critic in every run, with no `Plan`, halves or auditors | everywhere, shallow where depth pays: the last dimensions of an audit went shallow in one context (study of ADR 0089); no level to misjudge (inferred) | one subagent in every run (verified) | the counts only | as the status quo |

## Decision

- Chosen: levels by risk, proofs on disk, seeded faults.
- Why it wins: it wins on cost, where a light run spends no subagent and a normal one a
  third of the full; on the measure, since the evaluation says what each reader missed
  at each level; and on outliving the session. It keeps the independence of the status
  quo at the full level, where a fault costs most. It loses on independence at the
  light level, which is accepted because a light run changes nothing a machine, the ISO
  or the pipeline runs, and because `/consegna` sets the level again before it ships.
- What ADRs 0087 and 0089 decided, and stays:
  - Each analysis keeps its whole report in
    `claude_docs/reports/<kind>/YYYY-MM-DD-<subject>.md`, of a kind for each analysing
    skill and `studies`; a study is kept when the user asks for it, or when it leads to
    an ADR, whose Context links it in one line. A report is a photo of its date (the
    user decided): it names the commit of `HEAD` it read, is never rewritten, moved or
    renamed, and is in English, while its skill answers in Italian. The latest of a
    subject is the baseline of the next analysis; the checks leave reports out of the
    limits and of the paths named, and still ask for the SPDX header.
  - The critic in `.claude/agents/critic.md`, which may use only `Read`, `Grep`, `Glob`,
    `Bash` and `WebSearch`; up to three subagents in a run, each at effort `medium` (the
    user decided).
  - Every source read at its origin and pinned version, as `claude_docs/sources.md`
    says, and no `WebFetch` in any skill or in the critic (the user decided); `Agent`
    out of `/consegna` and `/spiega`.
  - One structure for every skill (`disable-model-invocation: true`, a role and its
    bar, no option an ADR rejected), and the same precedence in each skill that
    proposes or judges a choice; the roles of `claude_docs/skills.md`; the bar of a
    role in a file of its skill; every new test seen to fail; a new skill named
    `<job>-<verb>`, the skills of before keeping their names (the user decided); a skill
    added or restructured only when the user asks, and a miss written into its bar in
    the same turn (the user decided).
  - No fact of the code in a skill or an agent (the user decided); each critique kept
    whole in the report of its work (the user decided).
- What changes:
  - Each run has a level, light, normal or full, set at its start by "The level of a
    run" of `claude_docs/critique.md`, raised when the work shows more, and set again
    by `/consegna` from the change, the higher of the two winning; the severity of an
    incident sets it for `/sre-indaga`. `/revisiona` of the code runs at the full level,
    or when the user asks.
  - The report of an implementation, `implementation-<subject>` in `reviews/`, holds the
    proof of each test, what was not verified, the way back and the critique.
    `/consegna` reads it, and stops on a latest review that says "not ready", and on a
    change of monados at the full level with no review, whoever made it; a change of the
    pipeline gets its full critique from the critic of `/devops-implementa`.
  - The verdict of a review follows from its findings, by a rule in the "Scale of
    gravity" of the checklist; an open point the review writes itself does not lift it.
  - A design is planned in increments, each a pull request that is green and reverted
    alone; `/progetta` starts from the problem and its measurable goals, asks the user
    what no doc settles, and sets the level again once the doors are known.
  - Only the rejected findings of gravity blocking or important go back to a critic.
  - Every subagent has a count, and leaves a skill after five runs in which it ran and
    gave nothing.
  - `claude_docs/evals/` seeds faults on a fixed commit; `/revisiona eval` and
    `/revisiona eval normal` measure the recall of the reviewer and of each critic, the
    reviewer alone giving the light level; a miss that can be seeded becomes a case.
  - The precedence of the skills is the same text but for its third item, and the two
    halves of the checklist are a table: `claude_docs/checks` compares both.
  - `critic.md` sets no `permissionMode`: auto mode, `acceptEdits` and
    `bypassPermissions` ignore it ("Permission modes" of
    `code.claude.com/docs/en/sub-agents.md`, read on 2026-12-16), and default mode
    already asks before a command outside the allow rules.
- Details: `claude_docs/critique.md`; which skill starts which subagent at each level:
  `claude_docs/skills.md`; the kinds of report: `claude_docs/README.md`; the
  evaluation: `claude_docs/evals/README.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | cost | a change of docs paid as much as a change of the disks: up to seven subagents in one change | the evaluation showed that the light and normal levels miss what the full level finds |
| The user names every level | a rule that holds without a choice | a run with no name has no level; the user may still name one, and it wins | the rules of the levels proved wrong more often than the choices of the user |
| One critic in every run | independence where depth pays | the study of ADR 0089: the last of many dimensions went shallow in one context | the evaluation showed two halves find no more than one critic, or the levels proved set too low despite `/consegna` |
| `permissionMode: plan` on the critic | holds nothing in the modes that matter | ignored under auto mode, `acceptEdits` and `bypassPermissions` ("Permission modes" of `sub-agents.md`; "How auto mode handles subagents" of `permission-modes.md`, both read on 2026-12-16) | Claude Code applied it under auto mode |
| `permissionMode: dontAsk` on the critic | the critic reruns its evidence | `dontAsk` denies each call that would prompt (the table of modes of `permission-modes.md`, read on 2026-12-16), and with no allow rules (ADR 0086) that is each command of Bash; ignored under auto mode as any `permissionMode` | the repo kept allow rules for the read-only commands of a critic |
| A seventh kind of report, for implementations | essential only, for one file a run | `reviews/` already held the critique of an implementation (ADR 0089) | the reports of implementations needed a baseline of their own |
| `/consegna` proves each test again | cost, for a proof made once | a proof is a revert in a scratch copy and a run of `test:unit` for each test, which `/implementa` already did | a report of an implementation proved wrong |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A run gets a level too low, and a fault passes | the rules name what forces the full level; between two levels the higher; the level is raised when the work shows more; `/consegna` sets it again from the change; the light level excludes a test that loses an assertion; the user can name a level | `claude_docs/checks` fails on a critique from 2026-12-17 on with no level of its own, a level quoted in a reply included, proven on planted faults on 2026-12-16; that the level is right is a hope, which `/consegna` and the user read again |
| The two halves drift from the checklist | a table of the sections, in the checklist | `claude_docs/checks` fails on a section with no row, a row with no section, a row named twice, a half that is neither first nor second, and an empty half, with no false alarm on a heading in a code block, proven on planted faults on 2026-12-16 |
| The precedence of one skill drifts, or is dropped | the same text in each skill that proposes or judges, the others listed in `claude_docs/checks` | `claude_docs/checks` fails on a text that differs from the one most skills hold, on a skill not listed with none, and on a listed skill with one, with no false alarm on a third item that wraps, proven on planted faults on 2026-12-16 |
| A critique with findings and no verdicts passes | the count of each subagent, and its level, in the list before the first subsection | `claude_docs/checks` fails when one critic of two counts findings and the report has no verdicts, proven on a planted fault on 2026-12-16 |
| An evaluation is spoiled, its answers read before the findings | the answers in their own file, opened after the findings, never in the brief of a critic; the README the reviewer reads holds no count and no hint; the reviewer writes its findings before it waits for the critics | none by the harness: a hope; the report says when the reviewer opened the answers, and when a reply came first |
| A minor finding is rejected wrongly, and not argued again | the reply of the critic stays whole beside its verdict; by the scale, a minor finding changes nothing a machine does | `claude_docs/checks` fails on a verdict with no evidence |
| A proof in the report of an implementation is wrong | the critic gets the diff, never the proofs, and reruns what it needs; `/consegna` runs `task verify` | `task verify` runs the tests again; the red half of a proof is not run again: a hope |
| The critic is wrong with confidence, or the author dismisses a right finding | each verdict reruns the evidence; a rejection needs counter-evidence; the brief and the reply are kept whole | `claude_docs/checks` fails on a row with no verdict or no evidence |
| The critic writes through Bash | in auto mode the classifier checks each of its actions and its report; in default mode a command outside the allow rules asks the user | "How auto mode handles subagents" of `permission-modes.md`, read on 2026-12-16; under `acceptEdits` or `bypassPermissions` only its words: a hope |
| A skill names a fact of the code again | a check | `claude_docs/checks` fails on a path of the code, an option, a host, a workflow or a line number in `.claude/`, proven on planted faults on 2026-12-16 (ADR 0089) |
| The levels save less, or miss more, than expected | the count and the cost of each critique; the evaluation at the normal and the full level | the count line of each report, and each report of `/revisiona eval` against the one of the same level before it |

## Confirmation

- `claude_docs/checks`: the level of each critique from 2026-12-17 on, its verdicts and
  their evidence; the precedence of the skills; the two halves of the checklist; the
  skills and agents free of the facts of the code.
- `/revisiona eval` and `/revisiona eval normal`: the recall of the reviewer and of each
  critic on the seeded faults; their first runs are the baseline. The counts of five
  runs of each skill in which a subagent ran confirm it there, or take it out.

## Critique

- `claude_docs/reports/studies/2026-12-16-risk-levels-and-evals.md`, "Independent
  critique": 14 findings, all accepted. The strongest: the author set the level of its
  own work, and nothing downstream set it again, so a one-way door written down as
  normal shipped with no review. It ended with `/consegna` setting the level again from
  the change and keeping the higher, `/progetta` setting it again once its doors are
  known, and a change of monados at the full level stopped without a review, whoever
  made it.

## Consequences

- A light run starts no subagent; a normal one, one critic; a full one, as ADR 0089.
- `/revisiona` of the code runs at the full level or when the user asks, so the same diff
  is no longer read by three critics in every change; a change the user makes by hand
  at the full level needs one review before it ships.
- A change ships from a new session: its proofs are in the report of its implementation.
- Each evaluation costs one review at its level.

## Revisit when

- An evaluation shows that the critics find nothing the reviewer misses, or that a
  level misses what a higher one finds.
- The counts of five runs of a skill say a subagent there gives nothing.
- Claude Code applies `permissionMode` under auto mode, or documents a field that keeps
  the rules of a skill past its turn.
