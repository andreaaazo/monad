<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The bar of a review

What a principal reviewer checks beyond the principles. `/implementa` and `/revisiona`
walk it whole, `/progetta` designs so that it finds nothing, and each critic judges by it.
It does not repeat `claude_docs/principles.md`: read that first. It holds how software
fails, never a fact of this project: the paths, parts, deployments and workflows are in
the docs of `claude_docs/`. A fact of a tool or a framework added here names its source
as a file at the version the project pins and the text to search for in it, never a
line number, which moves at each update; verify it before you cite it, as
`claude_docs/sources.md` says.

## The two halves

At the full level, each of the two critics of a skill gets one half of these sections,
as this table says; both get the "Scale of gravity" and `claude_docs/principles.md`. A
new section takes its place here.

| Half | Sections |
| --- | --- |
| first | Reversibility and blast radius; Configuration and composition; State and data; Start and storage; Deployment and update |
| second | Services; Security; Dependencies and cost; Tests |

## Reversibility and blast radius

- Name the door of each change, by principle 17: a two-way door is decided fast and
  left to the tests; a one-way door without what principle 17 asks for (its migration
  plan, its backup, its test before the release, the approval of the user) is blocking.
- A change that drops data or state, or stops keeping it, is a one-way door even when
  the diff is one line: what is lost at the next start or the next release does not come
  back with a revert.
- Blast radius: the deployments it reaches, what stops if it is wrong (start, access,
  login, network, the service itself, data), and what would tell the owner.
- A message is tried in each state that shows it: what it says was done or will happen is
  true there, and each step it asks for exists, works and loses nothing it warns of, the
  one that loses the least first.
- A value that a person must replace, in a command, a host or a person, is one that the
  program refuses, never one that works.
- A "Revisit when" of an ADR in force that the work, or what it measured, makes true is put
  to the user, with what the decision costs now.
- A mitigation that another work brings, not yet in the default branch, is a prerequisite of
  the increment that leans on it, never of its docs alone.
- One change, one increment: a diff that holds two steps that could ship apart, each
  green and reverted alone, is split into one pull request each, so a revert takes back
  one step and a reviewer holds one idea; so is one past 1000 changed lines, tests
  included and generated files left out.

## Scale of gravity

- Blocking: it breaks the build, the start or the release of a deployment; it loses or
  exposes data (a one-way change without its plan, a secret where others can read it, a
  port opened without need); it breaks a principle, a design characteristic or a
  decision of the user; a check fails.
- Important: it works today, but fails on another system, at the next update, or
  silently: a setting that another one overrides, a test missing at the level that would
  catch it, an option not verified, a doc outside `claude_docs/` or a generated page out
  of line.
- Minor: names, order, clarity, a fact of `claude_docs/` out of line that meets no gravity
  above; nothing that changes what a deployment does.
- In a design, a detail that only the code settles, as a name, a flag or an exit code, is
  minor when the design names the test of its increment that catches it.
- Each finding says how sure it is: verified (on the source, with its path and line),
  reproduced (in a scratch copy, with the command), or inferred (by reasoning only, with
  what would verify it).
- The verdict follows from the findings, never from a feeling, for a design and a change
  alike: "not ready" while a blocking finding stands or a finding left "To decide" is
  unanswered; "ready with fixes" while an important finding stands, each with its fix and
  the check that proves it, which the author makes with no new review; "ready"
  otherwise, with the minor findings listed. An important finding with no fix goes to
  "To decide"; one written as an open point of its doc with its reason, by the author or
  the user, no longer stands.

## Configuration and composition

- One setting defined in two places: which one wins, and by what rule of the framework
  that merges them. A conflict that fails at build or start is right; a definition
  dropped without a word, because another one overrides it, is a fault. Find who defines
  it by the means the doc of its path names.
- An option that each of its givers must set fails when one does not: a type with an
  empty value, as `nullOr`, gives that value without a word (nixpkgs `lib/modules.nix`,
  `emptyValue`).
- An option, new or changed, that tunes the machine by a person's answer names where the PC
  was searched for that fact, in vain, and a number before and after on its most common
  case, never one for each answer: without either it breaks principle 19.
- What a change adds, moves, renames, leaves out or writes later, as an option, a field, a
  file or a program, names every reader of it, found by a search of the code, the tests, the
  docs and the steps a person follows; a design puts each in the files of its increment.
- A deprecated or renamed option, interface or dependency: the warnings of the build and
  of the tools stay empty (principle 15).
- A file, unit or path that upstream ships is verified in the output of the pinned
  package: its build may move it or leave it out.
- Code that re-derives what a dependency computes, such as the order or the defaults it
  applies, reads every input that dependency reads, or its doc names those it leaves out.
- A claim that nothing does something (creates a folder, sets a mode, retries) is read in
  each program that acts there, down to the one that runs it, never only in the code that
  calls it.
- A change that adds an effect to a setting writes it in the description of that setting,
  from which its docs are generated: a person reads there what turning it on does.

## State and data

- What the change writes, and where: state that must outlive a restart or an update is
  kept where the project keeps it; what is kept and what is not is the choice its doc
  records, and what is kept, logs included, has its retention.
- Each sentence that promises a state ("is written", "starts from now on", "is installed", "is
  saved") comes after the sync that makes it true; a cut in the second after it finds it true,
  and a failed write stops it.
- A record kept on more than one disk is tried from the disk that went out while it was true:
  what it says there is old.
- A step that puts one copy over another is tried with each of the two as the newer, and
  keeps what it replaces.
- A write over a file that a person may be editing is tried with an edit at each of its steps.
- What a rule leaves out of a state that is given or kept is tried where that state already
  holds it: left out, it reads as deleted.
- A record that a later run or a message trusts, as a place, a count or a note: read at its
  source what it holds when it is written, and void it once what it describes changes.
- A command that calls a state whole reads each way in which it is not, or its help names
  those it cannot see.
- The identifiers that kept data or other systems depend on (record keys, user IDs,
  public IDs) keep their values from one release to the next. A change that renumbers or
  reuses them gives the kept data to other owners or makes it unreadable: the doc of the
  state says where it is kept.
- A change to the format of kept data, or to a setting that fixes that format, without
  its migration, is a one-way door.

## Start and storage

- A change to how the program starts, or to where and how it keeps its data (storage,
  encryption, the schema of a database): can every deployment still start and reach its
  data? Name the test that shows it; when only the long tests do, in CI before the
  release, say so.
- What the code derives from where it runs (the platform, its version, its features)
  must hold everywhere it may run, where the feature is missing too.
- A change to the way back itself (what deploys, the migrations, the release channel) is
  not undone by a rollback: test the way back before the release, through two updates with
  no restart between, and through the start after it acted.
- A step that formats, wipes or enrolls, run again on what is already there, changes
  nothing or stops: name what guards it, and what only the disk or the copy it writes over
  still holds.
- A check that reads who used a disk by what is on it is tried on a disk with an earlier life,
  and on one whose first sector does not read.
- A guard for a device that goes missing is tried with the device dead while the system
  ran, not only absent at its start: what survives records the death, and may start
  without it.
- A program that changes a system in steps is cut between them and run again, after a restart
  too: what the first run left may still be open, half written, counted as done, or come
  back in another order.
- A limit or a wait inside another ends first, its stops included, with its own message: say
  what happens between the two, and stop a trial there.
- A part that one kind of machine needs and every machine runs: say what its failure stops on
  the others, and test it there.

## Deployment and update

Read on every change that reaches a deployment, for what no test covers of its update
from one release to the next.

- How the release reaches its users and takes effect: a deployment (at once, rolling, at
  a restart, by a migration), a published version its users adopt, or a store rollout;
  and what runs while the old and the new version coexist.
- What the update restarts, and in which order: a part restarted while others depend on
  it interrupts them. Say whether the update rolls with no downtime, and what users see
  while it applies.
- A rollback needs the previous release where it deploys from; a change to what is kept
  says how far back it reaches. Where no rollback exists (a store, a published package),
  say what stands for it: a fix forward, a withdrawn version.
- An update that writes where data already exists (a file, a key, a table) says whether
  it overwrites, fails or merges.
- An element added to a declared list on a system already deployed, as a disk, moves
  nothing that the ones already there use: compare what the system gets before and after.
- A program that compares what is declared with what is there is tried with more there than
  declared, as after a rollback: it neither calls that a fault to mend, nor takes it away.

## Services

- A new service or long-running process: does it run with privilege without need? Read
  its hardening, the sandbox and the limits its platform offers, against the
  documentation of that platform at its pinned version.
- Its order: what it waits for and what it starts; it waits only for what it needs.
- What stops it: when a device, a mount or a unit it depends on disappears, name each unit
  that stops with it, generated ones too. Try each way it ends: a stop while it works, an
  exit 0, and what it depends on killed, closed or mute.
- A job that a timer starts is judged against each command that works on the same resource,
  started while it runs: which one waits, stops or is refused, and the test that shows it.
- A program that waits for another to end before it acts reads its whole rule again at the
  end, and holds what it waited on until it has acted: what began meanwhile is neither cut
  nor judged by the old look.
- A rule that waits for more than one answer, as two servers that agree, is tried with one
  fault that takes them all: redundancy counts only what fails apart.
- A port is opened only on purpose.

## Security

- Each surface the change adds answers a need and a threat, by principle 16.
- Revoking a reader of data encrypted with a shared key rotates that key, or says what the
  reader can still open: the history it saw, and each value written after.
- A revocation is tried with a member that has not heard of it, with the revoked one acting
  first, and with a copy or a version from before it brought back: the steps say which one
  wins, and a test shows that what was revoked stays out.
- A secret never enters a place that others can read: the repository, a build artifact,
  an image, the logs.
- Input from outside (a request, a file, a message) is validated where it enters and
  encoded where it is used; every action checks who may do it, where the user cannot
  bypass the check.
- What another device or server wrote is hostile until a person says yes: name each program
  that reads, evaluates or follows it before that yes, its user, its network, and what else
  it can read. After it too, each date, name, size, count and kind of entry in it is tried at
  its limits: it stops no work of another, and ends as a line on who wrote it.
- Two readers of the same file, as a program and a configuration, read it by the same rule:
  one file is tried that each reads in another way.
- What root hands over, by a path, a socket or a file, goes through no folder that another
  user owns or writes.
- A line that the owner is told to type, with a name that another device or person chose,
  quotes it for the shell, and is tried with one that holds a command.
- What a machine still asks of the network once it has what it needs, as an address or a
  pinned source, is named, with who may answer.
- A step where a person lets in a key, an account or a reader, or erases a disk or a stick,
  shows which one before it asks, so that they can compare it with its source; it is tried
  with two that share a name.
- A new privilege, role, permission or capability: each widens what the code that holds
  it can do.
- A new source of code or binaries (a registry, a base image, a step of CI), or a key
  the build or the deployment trusts: each runs code with the privileges of what
  consumes it. The threat model belongs to
  `/security-analizza`: name it when a finding needs one.

## Dependencies and cost

- A setting chosen for speed, size or power names its benchmark, or is marked not
  measured with its source, by principle 18.
- A user's report cited as evidence names its version; a later one by the same person, or
  at the pinned version, is looked for first.
- A dependency that a rule of the project forbids, direct or pulled in by another one.
- A dependency that adds build time in CI, and wherever else it is built: name what it
  costs, and whether a cached artifact exists.
- A file or a check that a machine builds for itself names the programs that make it, and
  each place that builds it without a network holds them all: read every one, not only the
  first that fails. A change that takes a package away reads them again, since it may be all
  that held one there, and is green on the test that builds there.
- What ships grows with each dependency added: name what it pulls in.
- A change that relies on how a dependency behaves today holds after the update of it
  that the project already waits for (an open pull request named in its docs or its
  README), or says what breaks then in the steps that update follows.

## Tests

- Which test fails when the change is reverted? None means the change is not tested
  (principle 4).
- A test that only CI runs, among the long tests, is named as such, with its job.
- A refusal or a check of a value is tested with a value just past its edge, not only with
  one far from it, and with a right one at the edge, taken to its end: refusals alone pass a
  rule made too strict.
- A rule with exceptions is tried with a wrong one: each names exactly what it excepts, and
  fails once the facts no longer need it.
- An assertion compares with the value its spec or decision states, written as a
  literal, never with the constant or the expression the code under test reads.
- A test of what the code writes (a setting, a hook, a unit) compares it whole, as a
  literal: a filter or one picked field lets the rest change unseen.
- A test that evaluates a configuration sees only the conditions its fixture meets: it
  runs on each value of the settings that gate what it checks, or names the ones it does
  not see.
- A test of what a machine gets runs on the kind of machine it is for, a real one when it
  is for real hardware, and on each form of the opposite of each fact the code reads: "not
  only recent cards" is both no such card and an old one. A fact that more kinds share is
  compared on each: compared on one, the others lose it unseen.
- A test that sends a command outside the machine it tests, as to the monitor of QEMU,
  asserts its answer: dropped, a refusal shows only as a timeout.
- A rule the change sets for later work, such as how a fixture is built, is written into
  the open points that send each later increment it binds: that increment follows them,
  not the rule.
- A fixture never gives the value that the fault would give: a test that compares results
  cannot tell them apart, so it asks who set the value, or uses another one.
- A fixture, a stand-in or a random story holds every state the real one can bring, each
  kind of line included, and those that the code drops: no test sees what it leaves out.
- A measure asserts its reference too: a probe that reads nothing, or a default that already
  has our setting, turns it red.
- A machine of a test smaller than the real one names what grows with size, as a journal, a
  table or a cache, and its limit counts it.
- A test of what each copy of a mirror holds reads each copy, or a place with no mirror: the
  good copy, or the resync, hides the bad one.
- A guard that keeps something closed is tested opening again too, by the step its message
  names.
- A check that is moved or removed keeps what it proved before, or the change says what
  it gives up and where else it is proved: a read whose failure stopped the run is such a
  check.
- A test that replaces a step of what it tests (a key, an enrollment, a mount) proves
  nothing of that step: the report names each step it replaces.
- A test in a virtual machine fixes what the timing of its machine would decide, as the
  size of the extents a cached write leaves, checks the room left on a disk it fills, and
  waits, with a limit, for what comes on its own, by words that nothing said before: one
  green run proves none of them.
- A unit test fixes what the scheduler would decide: goroutines that wake at one instant of
  a fake clock run in no order, so the one that changes what the program reads waits for it
  first, as with `synctest.Wait`; one green run does not show it.
