<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The bar of a review

What a principal reviewer checks beyond the principles. `/revisiona` walks it whole,
`/progetta` designs so that it finds nothing, and the critic of each skill judges by it.
It does not repeat `.ai-docs/principles.md`: read that first. It holds how software
fails, never a fact of this project: the paths, parts, deployments and workflows are in
the docs of `.ai-docs/`. A fact of a tool or a framework added here names its source
as a file at the version the project pins and the text to search for in it, never a
line number, which moves at each update; verify it before you cite it, as
`.ai-docs/sources.md` says.

## The two halves

At the full level, `/revisiona` gives each of its two critics one half of these sections,
as this table says; both get the "Scale of gravity" and `.ai-docs/principles.md`. A
new section takes its row here.

| Section | Half |
| --- | --- |
| Reversibility and blast radius | first |
| Configuration and composition | first |
| State and data | first |
| Start and storage | first |
| Deployment and update | first |
| Services | second |
| Security | second |
| Dependencies and cost | second |
| Tests | second |
| Design system | first |
| What is seen | second |

## Reversibility and blast radius

- Name the door of each change, by principle 17: a two-way door is decided fast and
  left to the tests; a one-way door without what principle 17 asks for (its migration
  plan, its backup, its test before the release, the approval of the user) is blocking.
- A change that drops data or state, or stops keeping it, is a one-way door even when
  the diff is one line: what is lost at the next start or the next release does not come
  back with a revert.
- Blast radius: the deployments it reaches, what stops if it is wrong (start, access,
  login, network, the service itself, data), and what would tell the owner.
- One change, one increment: a diff that holds two steps that could ship apart, each
  green and reverted alone, is split into one pull request each, so a revert takes back
  one step and a reviewer holds one idea.

## Scale of gravity

- Blocking: it breaks the build, the start or the release of a deployment; it loses or
  exposes data (a one-way change without its plan, a secret where others can read it, a
  port opened without need); it breaks a principle, a design characteristic or a
  decision of the user; a check fails.
- Important: it works today, but fails on another system, at the next update, or
  silently: a setting that another one overrides, a test missing at the level that would
  catch it, an option not verified, a doc outside `.ai-docs/` or a generated page out
  of line.
- Minor: names, order, clarity, a fact of `.ai-docs/` out of line that meets no gravity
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
- A deprecated or renamed option, interface or dependency: the warnings of the build and
  of the tools stay empty (principle 15).
- Code that re-derives what a dependency computes, such as the order or the defaults it
  applies, reads every input that dependency reads, or its doc names those it leaves out.
- A claim that nothing does something (creates a folder, sets a mode, retries) is read in
  each program that acts there, down to the one that runs it, never only in the code that
  calls it.

## State and data

- What the change writes, and where: state that must outlive a restart or an update is
  kept where the project keeps it; what is kept and what is not is the choice its doc
  records, and what is kept, logs included, has its retention.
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
  not undone by a rollback: test the way back before the release.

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

## Services

- A new service or long-running process: does it run with privilege without need? Read
  its hardening, the sandbox and the limits its platform offers, against the
  documentation of that platform at its pinned version.
- Its order: what it waits for and what it starts; it waits only for what it needs.
- A port is opened only on purpose.

## Security

- Each surface the change adds answers a need and a threat, by principle 16.
- A secret never enters a place that others can read: the repository, a build artifact,
  an image, the logs.
- Input from outside (a request, a file, a message) is validated where it enters and
  encoded where it is used; every action checks who may do it, where the user cannot
  bypass the check.
- A new privilege, role, permission or capability: each widens what the code that holds
  it can do.
- A new source of code or binaries (a registry, a base image, a step of CI), or a key
  the build or the deployment trusts: each runs code with the privileges of what
  consumes it. The threat model belongs to
  `/security-analizza`: name it when a finding needs one.

## Dependencies and cost

- A setting chosen for speed, size or power names its benchmark, or is marked not
  measured with its source, by principle 18.
- A dependency that a rule of the project forbids, direct or pulled in by another one.
- A dependency that adds build time in CI, and wherever else it is built: name what it
  costs, and whether a cached artifact exists.
- What ships grows with each dependency added: name what it pulls in.
- A change that relies on how a dependency behaves today holds after the update of it
  that the project already waits for (an open pull request named in its docs or its
  README), or says what breaks then in the steps that update follows.

## Tests

- Which test fails when the change is reverted? None means the change is not tested
  (principle 4).
- A test that only CI runs, among the long tests, is named as such, with its job.
- A refusal or a check of a value is tested with a value just past its edge, not only
  with one far from it, and on both sides: what does not reach a limit is never written as
  if it did, and what reaches it never as if it fell short.
- A function that returns a list, a map or bytes it keeps returns a copy: a test changes
  what it got, then asks again.
- An assertion compares with the value its spec or decision states, written as a
  literal, never with the constant or the expression the code under test reads.
- A test that evaluates a configuration sees only the conditions its fixture meets: it
  runs on each value of the settings that gate what it checks, or names the ones it does
  not see.
- A test that stands in for a real condition (a print, a setting of the browser, a device)
  is compared once with the real one, and names what it cannot see.
- A fixture never gives the value that the fault would give: a test that compares results
  cannot tell them apart, so it asks who set the value, or uses another one.
- A test that counts its cases compares which they are too: a case that stands twice in the
  place of another keeps the count.
- A test that compares a text with the data goes both ways, from the data to the text and
  back, and reads where each name stands: the entry that speaks of it, its heading, as
  "Removed", and the newest one when there are two. Two texts that show one value are
  compared with each other too: each can be true alone, and differ in its decimals.
- A test that looks an entry up, by its name, its place or a value it holds, says which one
  is missing: a panic stops the program, and hides the tests that had not ended.
- A random test proves only what its generator can type: each case found by hand is typed by
  the generator too, and the test fails when a part leaves it.
- A test that ends something while it works, as a context or a process, also sets by hand the
  moment before the part that waits knows it: an order that only a busy machine gives is
  never left to a clock.
- A check that reads the output of another command fails when that command fails: what a
  failed download gives has a SHA-256 too.
- A check that is moved or removed keeps what it proved before, or the change says what
  it gives up and where else it is proved.
- A change that adds to what a test reads, as a line of a changelog, seeds again the faults
  that test caught there: what is added can make it pass.
- A test that trusts a tool as its judge, as a validator whose updates merge by
  themselves, is run once with each rule it relies on switched off in a copy of that tool:
  a rule that can go with every test green gets a fault of its own.

## Design system

- A token has a name by the grammar of the system, the strictest type its format offers, a
  value in each theme and mode, and a description (principle 3). A literal visual value in
  a component (a colour, a size, a duration, an easing) where a token exists, or should,
  is a fault.
- A published name is read by who has the package alone: it says its use, never its size or
  its value unless a decision names the exception, means one thing in the whole package, and
  is true in every state and medium that its description lists.
- The description of a token is true in every medium that draws with it, or names those
  where it holds: it is read against the signed drawing of each. So is a rule that a page
  gives for every medium, against the values of its tokens in each and the examples of the
  other pages: where one breaks it, the rule names that case.
- Two published sentences never claim opposite things of one thing: each one written or
  changed, a description, a `why`, a line of `README.md` or of `docs/`, is read beside every
  other that has its noun.
- A component reads semantic or component tokens, never a primitive; a primitive that
  changes moves every token that aliases it, and the change names them.
- The tokens are data in the format and version the project pins; the code reads what is
  generated from them, rewritten whole and in line byte for byte (principles 9 and 12).
- A relation that a description promises between tokens (the same as another, the
  strongest of a group, another role by its name) is compared by a test of its own: a
  table of the values changes with the value.
- A theme or a mode is complete: each semantic token has a value in each, and each pair of
  foreground and background it allows meets principle 21 in each.
- The names and meanings of tokens and the interfaces of components are published
  interfaces of the system: a rename, a removal or a change of meaning is a one-way door
  for each product built against them, with its deprecated alias, its migration and its
  version (principle 17).
- A change to a token's name, value or meaning has its line in the changelog of the
  system, in the same change.
- A limit that a design accepts, and that whoever uses the system can meet, is written in
  the doc they read, in the same change.
- A rule that a doc gives to copy is tried as its reader copies it: each value taken from
  its words and none added by hand, after a value of their own, beside the other rules that
  the doc gives, on a page with no attribute and in a section with one, in another place than
  ours, as another folder or another origin, and on the medium as it comes by default, as a
  page printed without its grounds. What then fails without a word is in that
  doc, and a number it gives as an example is worked out from the rule by a test.
- What a doc says that a class does is tried on each element that a page would put it on,
  alone and beside a common reset, with the longest word in the smallest window.
- A schema that others read is compiled by a validator of another language, as its readers
  have it by default, each time the schema changes.
- A component is complete: its anatomy, variants, sizes and every state, each rendered in
  each theme and covered by a reference image. Its states are declared once, as data with
  real content, and its renders, its reference images, its tests and the showcase read
  that one list (principles 9 and 12).
- A screen uses the components of the system; what it needs that the system lacks goes to
  the system, never a variant made on one screen.

## What is seen

`/revisiona` checks that each proof below is in the change; the look itself is judged
on its renders by `/direzione-critica` and its visual critic, whose crit `/consegna`
requires.

- A change to what is seen comes with its renders, before and after, side by side, at the
  size of use and at each scale factor; its reference images change in the same change,
  each change of image looked at (principle 19).
- The renders are the same on each run of the same commit, and the reference images are
  made where the tests compare them (`.ai-docs/craft.md`, "Renders").
- Contrast of text and of the parts of controls, per theme and mode, by the method and
  level principle 21 pins, computed and never judged by eye.
- Render and verify every supported combination of theme, context, medium (a window,
  paper, the PDF of a slide), platform preferences and explicit user preferences,
  including automatic mode. Verify that the actual resolved values match the expected
  design tokens for each combination and that override precedence is respected.
  Token-level validation alone is insufficient.
- A change of a theme or of `color-scheme`, or a rule for what the browser draws by itself,
  is rendered on every link and control, at rest, pressed, focused and disabled, in the
  states that can meet, as pressed on a disabled one, and on each ground a role puts under
  them, as highlighted words and a filled button, on the page and in a section of the other
  theme, on paper without the grounds and with them, under a dark theme the browser
  imposes, and under forced colours, on the screen and on paper.
- Focus is visible and never hidden, its order follows the order of reading, and every
  action works from the keyboard.
- The name, role, value and state of each control reach the accessibility interface of
  each platform, read in a test.
- Text scales to the largest size the platform offers without loss; the layout holds at
  the smallest window, with the longest content.
- A part that takes its size from what is around it is drawn too in a parent that stretches
  it, in one narrower than it needs, in one as wide as its content (a flex row,
  `fit-content`), and with a margin of the product on its elements.
- What opens over a page is seen after it opened too: after a scroll, a resize and at the
  largest text in the narrowest and in the lowest window, with every entry reached, and all
  of its text read, by the keyboard.
- Motion: durations and easings from the tokens, a purpose for each, and a reduced
  variant; nothing flashes.
- A default of `.ai-docs/crit.md` has its reason from the brief (principle 20).
- A typeface, an image, an icon or a sound ships with its licence for that use, recorded.
- What the agency never does is blocking (`.ai-docs/agency.md`): a deceptive pattern, a
  form copied from a reference, a typeface, image, icon or sound without its licence.
