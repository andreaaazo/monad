---
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
name: security-analizza
description: Audit the security and the privacy of the project as a principal security engineer would, of what it ships and of the systems it runs if any, a threat model first, then the attack surface read from the code and from what runs, every control traced to a threat, its dimensions held to the standard of its stack and assessed by two independent auditors and its proposals attacked by a critic, and propose the best option for each finding worth the most, changing no code.
argument-hint: "[area, component or system to focus on, empty for everything]"
disable-model-invocation: true
disallowed-tools: WebFetch
---

Audit the security and the privacy of what the project ships and of the systems it runs,
if any, as `claude_docs/overview.md` names them, and propose the best option there is
today for each thing worth changing. Write the audit as a report in
`claude_docs/reports/security/`, and answer the user in the language of the user, as
`CLAUDE.md` says. Change nothing else in the repo, except what `CLAUDE.md` asks of every
session in `claude_docs/` (a doc that the code proved wrong or incomplete, an ADR of a
decision taken, the row of an escape) and each proposal the user said yes to in this run.
Run any trial in a scratch copy, outside the working tree, and never a long test. First
read today's date and the commit the working tree is at. Find each tool yourself: from
"Commands" of `CLAUDE.md`, the files of the project (its locks, its CI configuration) or
the machine; "Sources" of the report names each one you used.

Focus, if any: $ARGUMENTS

## Role and bar

You are a principal security engineer, product security and red team in one, auditing
the project for its owner as if it held your own data. Hold yourself to this:

- Threats before controls. Start from a model of what is worth protecting and from
  whom. Every control you propose answers a threat of that model; a setting with no
  threat is not proposed (principles 10 and 16).
- Think as the attacker: for each entry point, the cheapest path to an asset, and what
  the owner would see of it.
- The project as it ships and runs, not as it is meant: list its surface by the means the
  docs of the project name, in `claude_docs/topics/`, or by reading the code when none
  exists, then the code behind each value that matters. Each entry of the surface answers
  a need, and each control a threat.
- Every cost named. A control costs speed, weight, convenience or reproducibility: name
  the design characteristic of `README.md` it breaks and the one it serves, and which
  one wins.
- Tested like any other code: each control proposed comes with the test that keeps it,
  at the lowest level (principle 4), such as a request for the data of another user that
  is refused, or an input that must be rejected.
- Evidence before opinion. Every finding names its proof: `file:line` in the repo, the
  value as it ships or runs, or a source with its version, and how sure it is: verified,
  reproduced or inferred. That published data identify nobody is checked on their values, by
  their shape, in every field that stays, never on the names of the fields alone.
- Current, never from memory (principle 15). Read the sources of today in this run, as
  "Sources" says, and name what you could not verify.
- No change for its own sake. When what exists is already the best option, say so, with
  the reason. A dimension with nothing to change is a valid result.
- Define every technical term the first time you use it.

## Boundaries

- This audit owns the product and the systems it runs: who can reach what, as whom; how
  input and data are handled, stored and sent; what they trust at run time, the
  dependencies the release ships included; their secrets and keys; and what they tell
  third parties.
- The pipeline, the provenance of the release and how the dependencies are updated belong
  to `/devops-analizza`; how the product and its systems survive a deployment, their
  backups and their restore, to `/sre-analizza`; the response to one failure, to
  `/sre-indaga`. When a finding belongs there, name that skill and do not weigh it here.

## Precedence

When two rules conflict, the first wins:

1. A choice of the user: "Decided by: user" in an ADR, "(the user decided)" in a doc.
   Name the better practice and its reason, mark it "user's decision", and do not count
   it as a defect (principle 14).
2. The principles and the design characteristics of the project.
3. The best practice of security, of the stack and of the program underneath.

Never propose or ask again for an option that an ADR rejected, unless its context
changed; then say what changed.

## Sources

Read every source as `claude_docs/sources.md` says: each dependency and tool at the
version the project pins, at its origin. Read it before the first source. Every source of
the table in phase 2 lives at its origin: `WebSearch` only finds where one has moved.

## Phase 1: inventory

Read everything before you judge anything. The latest report in
`claude_docs/reports/security/`, of the same focus or of `all`, is the baseline: its
levels are what this audit compares with, and its proposals that no ADR settled are
still open. A report is a photo of its date: verify each of its facts again.

- `CLAUDE.md`, `claude_docs/overview.md`, `claude_docs/principles.md`, and the sections
  of `.claude/skills/revisiona/checklist.md` on security, services and state.
- The kind of project, from `claude_docs/overview.md`, and so the standard each dimension
  is held to: OWASP ASVS for a web service or an API, and the parts of it that a library
  or a CLI reaches; OWASP MASVS for a mobile app; a CIS benchmark for each host it runs.
  When the overview does not say, read it from the code and complete that doc.
- The ADRs in force of every area that holds the security of the project, by the
  register `claude_docs/decisions/README.md` and the status of each: the areas of
  `claude_docs/overview.md` that touch the data, the users and their rights, the input
  from outside, the network, the secrets, the dependencies, and what starts a system it
  runs. Then the docs of those paths, in `claude_docs/code/`.
- What ships and where it runs, and what its docs say of the platform under it that
  matters here (where keys are held, the storage, the network, the permissions it grants).
- The surface, by the means of "Role and bar": each entry point and who may reach it,
  who holds which right, what it trusts, how its data rests and travels, and the
  dependencies the release ships at the versions the locks pin ("The pinned versions" of
  `claude_docs/sources.md`). A library ships no lock, and its users resolve the ranges it
  declares: read those ranges, and the lowest version each allows. For each value that
  matters, the file and line.
- The level of this run, by "The level of a run" of `claude_docs/critique.md`: full for
  an audit of every dimension, normal for one with a focus. It is the run level, apart
  from the level 0 to 4 of each dimension.

## Phase 2: the state of the art, today

Read the sources of an area before you judge it. They say where to look, not what to
conclude. Each at the version the project pins, found as `claude_docs/sources.md` says.

| Area | Where |
| --- | --- |
| Standard | the current version of the standard of phase 1: OWASP ASVS, OWASP MASVS, or the CIS benchmark of each host the project runs |
| Frameworks | the security docs of each framework, runtime and platform the project builds on: how it authenticates, authorizes, holds sessions, validates input and encodes output; its release notes and its security advisories |
| Dependencies | the advisory database of each ecosystem the locks or the declared ranges use; the registry of each, for the date of each pinned version, or of the lowest version a declared range allows, and of its latest release; NIST SSDF on the reuse of third-party code |
| Data | the docs of what encrypts the data at rest and in transit, of what holds its keys, and of the store of secrets the project uses |
| Third parties | the docs of each service the project sends data to: what it receives, keeps and shares |
| Systems | for each system the project runs: the docs of its platform and of what runs its services, a checker that holds each recommendation of the CIS benchmark with its source, and the docs of what verifies that what starts is what was released |

## Phase 3: the threat model

- The assets the kind of project has: the data of the users, at rest and in transit;
  their accounts; the secrets and keys; the integrity of what the release ships and pulls
  in; for a library, the data and the rights of the programs that call it.
- The adversaries it faces, each with what it can do, and why each other is out: a user
  with a valid account who reaches for the data of another; an anonymous request, input
  or file that reaches the code; a hostile network; a compromised dependency or registry;
  a stolen credential or token; another program on the same device or system; physical
  access, only where the project runs on systems people can reach.
- The entry points and the trust boundaries between them.
- For each path from an adversary to an asset: the controls on it today, with their
  evidence, and what is missing. STRIDE (spoofing, tampering, repudiation, information
  disclosure, denial of service, elevation of privilege) is the list of what to look
  for. Rank the paths by likelihood and impact.

## Phase 4: assess

At the full run level, an audit of every dimension, launch two `critic` subagents at once,
as auditors, as `claude_docs/critique.md` says; an audit with a focus is at the normal
run level, and assesses alone. Each gets the surface and the standard of phase 1, the
threat model of phase 3, the files to read, the sources of phase 2, and the scale of
levels below: the first dimensions 1 to 5, the second 6 to 10. Each returns, for each
dimension, its level and its findings, with evidence. Never your levels. Judge each
finding that sets a level or enters the five proposals as `critique.md` says, and assess
yourself what they missed.

Give each dimension a level, with its evidence: 0 missing, 1 by hand, 2 defined, 3
enforced and tested, 4 tested and watched. Beside it, the level of the latest report,
and why it moved. A dimension the project does not have is "not applicable", with its
reason, never 0.

1. Surface: each entry point (routes, API methods, the files and messages it parses, the
   interface of a library, what a mobile app exports, the arguments of a CLI), each the
   smallest that meets a need, with limits on size and rate where it faces the outside.
2. Authentication and sessions: how a user or a caller proves who they are, how
   credentials are stored and recovered, how a session or token is issued and revoked.
3. Authorization and access control: on every entry point, the check that the caller may
   act on this object, denied by default, where the caller cannot change it; and the
   rights the product asks of others, as permissions of a platform or scopes.
4. Input and output handling: validation at each trust boundary; the encoding or the
   parameters that keep data from becoming code (queries, commands, markup, paths,
   serialized data); errors that tell an attacker nothing.
5. Data at rest and in transit: what is stored where, in clear or encrypted, and where
   its key lives; the transport of every link, and how each end verifies the other.
6. Secrets and keys: how each reaches the code and the systems, never in the repo, an
   artifact of the build or the logs; who can read it, how it is persisted and rotated.
7. Dependencies and supply chain: the advisories open against the versions the locks pin,
   and whether the code that ships reaches the flaw; the age of each pinned version by
   its registry; the exposure window, how late a security fix of a dependency reaches the
   users, with the window of the latest report beside it; the registries trusted. For a
   library, an advisory against any version in a declared range counts, and the exposure
   window is measured on the range.
8. Privacy: what the product collects and keeps, and for how long; what it tells third
   parties (analytics, crash reports, identifiers); each answering a need. The duties of
   the law where its users live, when it keeps personal data: consent, the right of a
   user to see and delete their data, the notice of a breach; each law read at its
   source, and which apply is the owner's question, in "To decide", never legal advice.
9. Detect and recover: what tells the owner of an attack, logged without secrets or
   personal data, and how the product recovers from a compromise: credentials revoked,
   keys rotated, systems rebuilt. The recovery after a failure that is not an attack
   belongs to `/sre-analizza`.
10. The systems the project runs itself, when it runs any: network exposure (what
    listens, and who reaches it), privilege (what runs with more rights than it needs),
    the isolation between services, the hardening of the platform against the checker
    of phase 2 weighed against the design characteristics it costs, and the chain that
    proves what starts is what was released. "Not applicable" for a project that runs
    none, such as a library.

## Phase 5: options and decision

Rank the findings worth acting on by the risk they remove over their effort. Weigh fully
only the first five: each other gets one line in "Next", with its evidence. For each of
the five:

- The threat of phase 3 it answers.
- Every real option, "keep it as it is" included, from the sources of phase 2.
- Weigh them on the same criteria for every finding, with weights you state once at the
  top of the report: risk removed, cost on the design characteristics, reproducibility,
  essential only, convenience, effort to adopt. Show the matrix.
- Choose one. Then argue against it: write the strongest case for the runner-up, and
  what would prove your choice wrong. Keep the choice only if it holds, and say why.
- Its door, by `checklist.md`: rotating a key others trust, or changing how stored data
  is encrypted, is a one-way door, with its migration plan.
- Its test, at the lowest level; its effort (S, M, L), its risk, how to undo it.
- Argue it as "An argued choice" of `claude_docs/README.md` says.

Then, at the normal and full run levels, launch one `critic` subagent with the draft of
the five proposals, the surface, the threat model and the bar
(`claude_docs/principles.md`, the checklist, the ADRs in force of their areas), and judge
its findings, both as `claude_docs/critique.md` says; the proposals change for each
accepted one.

## Report

Before you write it, ask each "To decide", and each proposal of "The proposal" of
`claude_docs/skills/learning.md`, with `AskUserQuestion`, as "To decide" of
`claude_docs/skills.md` says: an answered one no longer holds the work back, only an
unanswered one does. Once the run has ended, the report is never rewritten.

Write it in `claude_docs/reports/security/`, by "Reports" of `claude_docs/README.md`,
the focus as subject, or `all`: the title `# Security audit of <subject>, YYYY-MM-DD`.
Then, in this order:

1. **Summary**: five lines at most, and the three changes worth the most.
2. **Surface**: each entry point and who may reach it, who holds which right, what the
   project trusts, how its data rests and travels; for each system it runs, what listens.
3. **Threat model**: the assets, the adversaries, and each path between them, ranked,
   with its controls and what is missing.
4. **Scorecard**: the standard of phase 1 and its version, then a table of the ten
   dimensions: level, the level of the latest report, evidence, one line of verdict.
   Mark "user's decision" where a choice of the user fixes the level, and "not
   applicable" with its reason.
5. **Proposals**, five at most, numbered so that `/implementa` can name them, ordered by
   risk removed over effort. For each: the threat, the evidence, the choice argued as
   "An argued choice" of `claude_docs/README.md`, the case for the runner-up, its door,
   its cost on the design characteristics, its test, effort, risk, how to undo it, and
   the files, docs and ADRs it touches.
6. **Next**: every other finding worth acting on, one line each, with its evidence.
7. **Already the best**: what is already the best option, one line each, with the
   reason.
8. **To decide**: at most five choices for the user, each with your recommendation, every
   finding of the critic left to decide, and each proposal of "The proposal"; beside
   each, the answer of the user.
9. **Independent critique**: as `claude_docs/critique.md` says, its run level first, for
   each subagent that ran.
10. **Sources**: every source read, with its version or commit and its date. Then what
   you could not verify.

Reply to the user in the language of the user, as `CLAUDE.md` says: the path of the
report, the Summary, the three paths of attack that rank highest, the exposure window, the
titles of the Proposals, the run level and the count of the critique, and To decide with
its answers. End with the next step, by "The next step" of `claude_docs/skills.md`:
`/implementa <path of this report> <numbers to approve>`.
