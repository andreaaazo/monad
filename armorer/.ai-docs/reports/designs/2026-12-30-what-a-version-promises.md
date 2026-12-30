<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of what a version promises, and of how an old name lasts, 2026-12-30

- Skill: /progetta, on findings 1 and 2 of `.ai-docs/reports/reviews/2026-12-30-published-names.md`
- Commit: `d772c9ad`, main.
- ADR 0162 records it. ADR 0011, the user's, stays; ADR 0162 wins on one line of it, and only once the user confirms the list.

## Summary

- **A changed name stays as a second name of the same token, in its place:** an alias marked `$deprecated` in the token file, `--old: var(--new);` beside each line of the new property, `:is(.new, .old)` for a style, and the same entry in every view. Today no name is old, and the three generated files stay the same bytes.
- **What a version promises is a short list in `README.md`,** a proposal that waits for the user. Where: `internal/dtcg/`, `internal/css/`, `internal/views/`, `cmd/generate/`, `tokens/armorer.views.schema.json`, `README.md`, `docs/`. Three increments, two before 1.0.0. The draft of the first is whole and tried, in `2026-12-30-what-a-version-promises/source/`.
- Level: **full**, by "The level of a run" of `.ai-docs/critique.md`: a published interface, and doors that close with 1.0.0.

An *old name* is one that a major version changed, and that still works until the next one. The *new name* is the one to take in its place. An *alias* is a token whose value is the name of another, in braces. A *view* is one choice of theme, context, medium and motion.

## Goals

The problem: ADR 0011 promises that from 1.0.0 a changed name works for one more major version. The generator refuses `$deprecated` on every token, and stops on an alias of a style. So the first wrong name after 1.0.0 breaks every product, or stays for ever. And nothing says which names are promised: read to the letter, 168 `primitive.*` are.

| Goal | How it is told | On the draft |
| --- | --- | --- |
| Each promised token can change its name, and the old one gives what the new one gives, in the CSS and in each view | `TestEachNameOfTodayCanBecomeOld`: a copy of the real `tokens/`, 92 names of 95 aged at once | green |
| A page built on the old names is drawn the same, also where it sets them | `source/prove.py`, in the pinned browser | 0 of 8640 elements differ, twice |
| With no old name nothing changes | `TestGeneratedFilesAreInLine` | the same bytes |
| Who reads a file learns that a name is old, and what to take | `TestWriteGivesAnOldNameWhatTheNewOneGives`; `TestChangelogNamesTheRoles` | green; a mark with no line in the changelog is red |
| A wrong old name is refused by name, never written | `TestLoadRefusesTokenFileByItsFault`, `TestResolveRefusesAnAliasOfAnOldName`, `TestRunRefusesFaultsAndWritesNothing` | green |
| A reader of `README.md` knows what stays | the list of choice 6 | written, and waits for the user |

**The request, held up to the facts.**

- **"An alias marked `$deprecated`" holds, and an alias alone is not enough.** An alias takes the value of its target and not its `$extensions` (`.ai-docs/code/internal/dtcg.md`), so worked out again it is another thing. Tried, with the extensions copied: `.type-code` loses `overflow-wrap` and what it takes from the text around it, `.type-strong` four rules, `.type-claim-*` its fit to the box, `page.margin` its growth (18 px for 31 at 1000), and `window.*` would be published. Without them, both writers stop on an ink with no name. Colours and plain lengths come out right.
- **"In the CSS" holds for all but three roles.** The sheet draws with `color.surface.page`, `color.text.primary` and `color.text.display`: `docs/web.md` tells a product to set the two inks. If one changed its name, who sets the old one would no longer reach what the sheet draws (3624 of 8640 elements differ, tried). CSS has no way to follow two names (choice 4).
- **"The layers `armorer` and `armorer.paper`" are promised, but an alias of a layer cannot exist:** Cascade 5 gives a layer one name and one place in the order. So for these two a change is a break, with its migration.
- **ADR 0011 excepts nothing, the list excepts `primitive.*` and others.** That is a change of a decision of the user: it waits for them.
- **ADR 0011 asks a major version for the rename itself.** SemVer 2.0.0 (item 7), GOV.UK Frontend and Carbon deprecate in a minor one and remove in the next major one. **The better practice is theirs:** a product learns of the new name earlier, and a major version only takes away. It is the user's decision and it stays, confirmed by the manager session.
- **"A test that the alias resolves", of ADR 0011,** is the first goal, and stronger: every real name is tried before the day it is needed.
- **A change of meaning is a new name.** An old name cannot hold the old meaning and be a second name of the new one.

Asked to the manager session, which answers on the user's delegation, 2026-12-30: how the CSS says that a name is old (choice 2), and the three of "To decide".

## Non-goals

- **No old name in the product today.** The tests make their own.
- **No check of when an old name must go** (choice 5): nothing can before 3.0.0.
- **No code for a second name of a choice, an attribute, a font, a file or a member of a result:** none has changed. Each has a written way (choice 7).
- **No tool that rewrites the code of a product:** there is no product.
- **A name that goes with nothing in its place** is refused by the reader today. It learns to keep one the day it happens; the schema of the views takes it already.
- **The names themselves:** the work `names-before-one` changes some, and other findings of the review wait for the user.

## Choices

Weights, in this order: 1. what a product draws does not change (principle 17); 2. a fault is loud and early (principle 11); 3. the least to keep (principle 10); 4. what exists already, before what we invent (principle 8).

### 1. What an old name is in the token file

| Option | Drawn the same | A fault is loud | To keep | Exists |
| --- | --- | --- | --- | --- |
| Status quo: refused | **no way back** | yes | nothing | – |
| `$deprecated: true` | yes, by choice 2 | no: what to take is not said | a boolean | Design Tokens format 2025.10 |
| **An alias, and words that name its target in braces** (chosen) | yes, by choice 2 | yes: words that name another are refused | one line for each name | the format; Primer writes the same |
| A file of old and new names beside the tokens | yes | a second source to hold in line | a file, a schema, a reader | Primer, `removed.json`; Atlassian, `rename-mapping` |
| Our own key in `$extensions`, as `replacedBy` | yes | yes | a key that no other tool reads | Spectrum, `lifecycle.replacedBy` |

- **Chosen:** `"old": {"$value": "{new}", "$deprecated": "Use {new}."}`. The reader takes `$deprecated` only on a token whose whole value is an alias, with words that hold that name between braces. All else is `Unsupported … $deprecated`: `true`, `false`, no words, no braces, another name, a value of its own, a group. A number is `MemberType`, as today.
- **Why it wins:** one source, in the member that the format made for it, with the example that the format itself gives ("Please use {button.activeBorder} instead."). It costs a second writing of one name; the reader holds the two together.
- **Nothing may name an old name,** in use or old: `Unsupported at type.live: an alias of the old name type.old`. So there is no chain, and to take one away breaks no other token. Spectrum says the same: "The target token SHOULD NOT itself be deprecated".
- **No version in the words:** by ADR 0011 each old name goes with the next major version, so a number would be a copy to keep in line. The changelog has it.
- **Rejected:** `true` would win if the words were free; the file, with a tool that reads it alone; our key, if the format had none.
- **Risk:** the format lets an old token be marked by its group; ours refuses that. The first group that changes name marks each token. **Confirmation:** the rows on `$deprecated` of `TestLoadRefusesTokenFileByItsFault`; `false`, an empty text and a number were tried by hand.

### 2. How the style sheet holds it

| Option | Drawn the same | To keep | Size today |
| --- | --- | --- | --- |
| Status quo: the alias as one more token | **no:** see "The request" | nothing | – |
| The old name with a copy of the values and rules | until a product sets one of the two: then they part (inferred) | the writer copies five things | grows by a whole style |
| One block, `--old: var(--new)` on `:root, [data-context]` | **no:** 144 of 8640 differ where a product sets old names on `:root` | least | – |
| **`--old: var(--new);` beside each declaration, `:is(.new, .old)` in each selector** (chosen) | yes, set or read | one small file, `internal/css/old.go` | none |
| An alias of CSS itself | none exists, for a property or for a class | – | – |

- **Why it wins:** it alone draws the same when a product **sets** the old name at a place and the sheet the new one: each place that gives the new one gives the old one again. The one block was my first choice; the `Plan` subagent was right, and the browser said so.
- **What does not hold, and is said:** a product that sets the *new* name on a part, and reads the *old* one there, gets the value of the root, since `var()` is worked out where the line stands. So a name is changed everywhere at once: a sentence of the migration in the changelog.
- **`:is()` keeps the weight:** a class for a class. An old and a new name with one property, as `data.run-small.gap` and `data.run.small.gap`, write nothing. `window.*` writes nothing, as today.
- **The mark.** The manager session first chose a list of the old names in the comment at the head of the sheet, unless principle 7 does not cover it. It does not: "The only exceptions are the license header and directives". So **no comment**. The line says it by itself: `--color-old: var(--color-new)`. The list in the head stays a proposal for the user, below.
- **Rejected:** the copy would win if old and new had to differ, which is a change of meaning and wants a new name. **Risk:** a selector with `:is()` is new to the tests that read the sheet: the five of "The first rename".
- **Confirmation:** `TestWriteReadsTheNewNameInAnOldOne`, `TestWriteGivesAnOldStyleTheRulesOfTheNewOne`, `TestEachNameOfTodayCanBecomeOld`.

### 3. How the views say it

| Option | A lookup by the old name works | A program learns it is old | Shape of today |
| --- | --- | --- | --- |
| Status quo: closed schema, no member | yes | **no**, and to add it after 1.0.0 is a major version | same |
| **A member at the root, `deprecated`: {old name: words}, absent when none is** (chosen) | yes | yes, once | same bytes |
| The same, always there, `{}` today | yes | yes, with no question if it is there | changes today, for a case that does not exist |
| A mark in each entry of each view | yes | yes, 30 times for each name | an entry of colour takes a member that is no colour |

- The old name holds the same object as the new one in each view. The words are those of the token file: one source. In the schema they are any text, so that a name with nothing in its place needs no new shape.
- **Why it wins:** Primer and Atlassian publish one map too. It loses on "always there": a program asks whether the member is there; the description of the schema tells it.
- **Rejected:** always there, by the manager session's choice; it would win if some name were old in most versions. In each entry, on size and on shape. **Confirmation:** `TestWriteGivesAnOldNameWhatTheNewOneGives`, `TestViewsSchemaTakesOldNames`, five rows of `TestViewsSchemaRefusesEachFault`.
- **`roles.md` leaves old names out:** it is the list to choose from.

### 4. The three roles that the sheet draws with

| Option | A page is read | To keep |
| --- | --- | --- |
| Status quo: nobody says it | text with no contrast, and no error | nothing |
| **The generator refuses an old name for them** (chosen) | the rename stops here, with its reason | `ErrOld`, one check |
| A sentence in `docs/web.md` | a fault with no sign, against principle 11 | a sentence |
| The sheet reads the old one first, `var(--old, var(--new))` | who sets the *new* one on a part is not heard, since the sheet gives the old one too (inferred) | a second form of each rule |

- **Why it wins:** it alone is loud. It costs three names that are final from 1.0.0, unless a design of that day finds a way. The names are the fields that the sheet already has, `Ground` and the inks, so `internal/css` still names no role of Armorer.
- **Rejected:** the double reading would win if the sheet declared neither on `:root`: then the fallback would do. That is another sheet. **Confirmation:** `TestWriteRefusesAnOldNameThatThePageCannotFollow`.

### 5. Who holds the time of an old name

| Option | Too early | Too late | To keep today |
| --- | --- | --- | --- |
| Status quo | nobody | nobody | nothing |
| **The mark is tied to "Deprecated" in the changelog; the check of when comes with the first release after 1.0.0** (chosen) | a name listed as deprecated and gone is not seen until then | nothing can be late before 3.0.0 | three lines in `changelog_test.go` |
| The whole check now, on the headings of the releases | seen | seen | 12 cases on headings that do not exist |

- **Why it wins:** there is no release heading yet, a rename comes at 2.0.0 at the earliest, and its old name goes at 3.0.0. ADR 0099 left its own check to the first release too. **What the check must refuse,** so that nobody works it out again: an old name still there in a release of a greater major than the one of its line; one gone in the same major as its line, or with no line; a line "Deprecated" in a minor version or a patch.
- **Rejected:** all now, the choice of the `Plan` subagent; it wins the day the first heading is written. **Risk:** it is forgotten; it is an open point of `.ai-docs/topics/design.md`. **Confirmation:** `TestChangelogNamesTheRoles`, tried three ways: a mark with no line is red, with its line green, **a line with no token green: the hole left.**

### 6. What a version promises

| Option | A product can rely on it | We can still change the rest | Exists |
| --- | --- | --- | --- |
| Status quo: each name (ADR 0011) | yes | **no:** 168 steps of the palette, the files of ours | – |
| **A short list in `README.md`, all else named as outside** (proposed) | yes | yes | SemVer item 1 asks for it |
| The manager session's list, with no address | the content and not where it stands | yes | – |
| A machine-made list of each name | yes | yes | the views and the sheet are that list already |

The text, in the words that `README.md` would get after "Use it":

> **What a version promises**
>
> From 1.0.0, a name in this list changes only with a major version, and the old one works until the major version after it. The changelog says, under "Deprecated", what to take in its place.
>
> - The names of the tokens, except `primitive.*`.
> - In the style sheet: the properties, the classes, `data-theme` and `data-context`, and the layers `armorer` and `armorer.paper`.
> - The shape of the views and of a result, as their schemas give it.
> - The families that `fonts/fonts.css` defines.
> - The choices `theme`, `context`, `medium` and `motion`, and their values.
> - The addresses `tokens/generated/armorer.css`, `tokens/generated/armorer.views.json`, `tokens/armorer.views.schema.json`, `tokens/armorer.resolver.json`, `results/result.schema.json` and `fonts/fonts.css`.
>
> A layer cannot have two names, and `color.surface.page`, `color.text.primary` and `color.text.display` cannot either: these change only with a break that the changelog explains.
>
> Everything else may change in any version: `primitive.*`; the sets of the resolver, and how the token files are cut; the layers `armorer.theme` and `armorer.context`; `tokens/contrast.json`, `tokens/constraints.json` and `tokens/rules/`; `results/monados.json` with its schema, and `results/generated/`; the list of the roles; the names of the font files; `cmd/` and `internal/`; the pages of `docs/`, their headings, and the classes of the code to copy.

- **Why it wins:** it is the smallest text with which both sides know. **Two things to know before a yes:** `docs/program.md` sends a program to a font file by its name (`fonts/barlow/Barlow-Medium.woff2`), which ADR 0133 leaves out; and a slide takes its values from `tokens/medium/`, so the promise there is the resolver document, that names the files.
- **Confirmation:** none; a list in words is held by review. The tests hold the names themselves, in the changelog.

### 7. The kinds that are no token

Written ways, with no code now (principle 10).

| Kind | The way back | Sure |
| --- | --- | --- |
| a value of `context`, or of `motion` | two values over the same files | tried: the sheet and the views come out with both, equal |
| a value of `medium` | the same (ADR 0078), **and `isUndrawn` of `cmd/generate` names the old one,** or the sheet stops: `uneven views` | tried: then the sheet is the same bytes |
| a value of `theme` | none is needed: the words are of CSS | – |
| `data-theme`, `data-context` | both attributes in each selector | inferred |
| a layer | none: a break, with its migration | verified, Cascade 5 |
| a member of a result | both shapes, `oneOf` (ADR 0118) | inferred |
| a font family; an address | a second `@font-face`; a file that sends to the other, or written twice | inferred |

## Conflicts

- **The promise against the least to keep:** the promise wins where 1.0.0 closes the door (the member of the views, the three roles); the least wins for the rest (choices 5 and 7).
- **A mark that is seen in the sheet against principle 7:** the principle wins, since it is the user's.

## Pre-mortem

1. **"We changed a name, and `task check` went red in ten places nobody told us of."** It held: "The first rename", in the plan, lists them, and the doc of `tokens/` gets it.
2. **"A product changed half its page to the new name, and a part went back to the colours of the root."** It holds, by how `var()` works: the changelog says to change a name everywhere at once.
3. **"The old name was still there in 4.0.0."** It can happen until the check of choice 5 is built: it is an open point that names what it must refuse.

## Doors and blast radius

- **No door closes before 1.0.0, which the user signs.** Until then each choice is a two-way door, with no product and no deployment.
- With 1.0.0 three close:
  1. **The three roles are final.** Before: whoever wants another name gives it now. After: a design of its own. Test: `TestWriteRefusesAnOldNameThatThePageCannotFollow`.
  2. **The member `deprecated` of the views.** Before: it enters the closed schema in increment 1. After: a change is a major version. Test: `TestViewsSchemaTakesOldNames`.
  3. **The list.** To add a name later is easy; to take one away is a major version. No backup: a name cannot be unpublished.
- If it is wrong, a page of a product loses a colour or a style when it updates: nothing tells the owner, since we get no signal from products. That is why the faults stop the generator.

## Surface

None: nothing listens, runs or keeps data.

## Data and code

One product line. The data says which names are old, and what takes their place; the code names none of them, but for the paths that `cmd/generate` already has.

## Tests

All run on the user's machine, in `task test:unit`, but the last.

| Test | Level | Confirms |
| --- | --- | --- |
| `TestLoadRefusesTokenFileByItsFault`, 7 rows on `$deprecated`; `TestSuiteFixturesEndAsExpected`, unchanged | unit | 1 |
| `TestResolveGivesAnOldNameTheValueOfTheNewOne`, `TestResolveRefusesAnAliasOfAnOldName` | unit | 1 |
| `TestWriteReadsTheNewNameInAnOldOne`, `TestWriteGivesAnOldStyleTheRulesOfTheNewOne` | unit | 2 |
| `TestWriteRefusesAnOldNameThatThePageCannotFollow` | unit | 4 |
| `TestWriteGivesAnOldNameWhatTheNewOneGives`; `TestViewsSchemaTakesOldNames`, and rows in the refusals and the descriptions | unit | 3 |
| `TestRunRefusesFaultsAndWritesNothing`, 2 rows more: an old name not there, or with another value, in one view | unit | 1, 2 |
| `TestEachNameOfTodayCanBecomeOld` | unit, on a copy of the real tokens | 1, 2, 3 |
| `TestChangelogNamesTheRoles` | unit | 5 |
| `source/prove.py`, once more on the built code, by hand | browser | 2 |

**The checks that ran, whole.** `python3 source/faults.py . <scratch> 0 22`, then `22 44`; `python3 source/prove.py . <scratch>`, from `armorer/`, with `go` of `mise`. Each script lays `source/draft.diff` over a copy.

- **44 faults seeded in the draft, 44 found by a test.** An earlier run of the kept script proved less than it said: two tests, and some of the schema, were red with no fault, since the copy lacked files. It now stops when the draft is red by itself. Earlier rounds let some live: they led to more rows, and to code taken away.
- **The browser:** 63 properties and 13 classes in 14 sections, at 1400, 1000 and 600 px, on screen and on paper, 16 computed properties each; 8 names changed. 0 of 8640 differ, read or set. **Against my first form: 144. Against an old name for an ink: 3624.**
- **The tests of the draft:** 124 pass in the packages of code; in `tokens/` and `docs/` 256 pass, and 3 fail only because the copy has no `../monados`. **48 that open a browser did not run there:** they are for main.
- **The linters say 39 things of the draft:** seven functions are too complex, and lines are too long. The draft proves the design; `/implementa` splits `Write` of the views, `checkMembers` and `checkOldNames`.
- **`names-before-one` (`fc10f7ba`) laid over the draft:** its code, tests and data apply whole, its three generated files are the bytes it signed, and the same tests pass. Both change `cmd/generate/main_test.go`, `docs/docs_test.go` and `tokens/tokens_test.go`, in other lines: who comes second rebases.
- **No test holds:** the words of the list; that a changelog line with no token is a fault (choice 5); the written ways of choice 7.

## Plan

1. **The way back** (`feat(armorer): keep an old name for one major version`), before 1.0.0. `source/draft.diff` has all but the docs.
   - `internal/dtcg/`: `tokens.go` takes `$deprecated` by `isOldName`; `dtcg.go` and `read.go` give `Token.Deprecated`; `resolve.go` refuses an alias of an old name.
   - `internal/css/`: `old.go`, new; `css.go` calls it, with `ErrOld`. `internal/views/views.go`: the member, and the second name.
   - `cmd/generate/main.go`: `checkOldNames` on each view before any is left out, since an old name can miss in a medium alone; the list of the roles leaves old names out.
   - `tokens/armorer.views.schema.json`: `deprecated`, with its description. `CHANGELOG.md`: the member, under "Added". `docs/program.md`: one sentence on it.
   - The tests above, and two helpers, `resolve` in `tokens/tokens_test.go` and `permutations` in `docs/docs_test.go`, that hand over the names in use: without them one old style breaks 41 tests.
   - Docs: `.ai-docs/code/internal/dtcg.md` ("Refused as `Unsupported`"), `css.md`, `views.md` ("The schema"), `roles.md`; `.ai-docs/code/cmd.md`; `.ai-docs/code/tokens.md` ("The changelog", and "The first rename", new); `.ai-docs/topics/design.md`, open points; `.ai-docs/topics/design/type.md` and `composition.md`, where they say that the reader refuses `$deprecated`.
   - **The first rename must also touch,** tried with one old name of each kind: the paths written in `cmd/generate/main.go`, and five tests that read the text of the sheet: `TestPagesNameClassesThatAreThere`, `TestTwoClassesTakeFromEveryOther`, `TestEachStyleOfAPageHasAClass`, `TestSheetHoldsTheRolesAndTheLengthsAlone`, `TestBrandWritesEveryRoleButTheOneTheWebPageNames`. A new name must not stand inside the old one, but as its `$root`.
2. **The list** (`docs(armorer): say what a version promises`), after the user's yes, before 1.0.0. `README.md`: the section, and item 5 of "What comes next" loses what it answers. `docs/web.md` and `docs/program.md`: one line that sends there, and "It may still change" of the views goes. ADR 0162: the list from proposed to accepted.
3. **When an old name must go,** with the first release after 1.0.0: the check of choice 5 in `tokens/changelog_test.go`.

Each is green and reverted alone. 2 does not need 1 to be true, but promises what 1 builds: this order.

## Rollout

- Nothing is deployed, and no version is published. After 1: `task generate` changes no file, and `task check` is green. After 2: the section is read on the page of the repository. To go back: revert the commit.
- Old and new names live together from the major version that changes one to the next: that is the design.

## To decide

Answered by the manager session on the user's delegation, 2026-12-30. **The first and the third are for the user to see before they sign 1.0.0.**

1. **Three colour names become final with 1.0.0: `color.surface.page` (the ground of the page), `color.text.primary` (its text) and `color.text.display` (its large text).** Every other name can still change later, with the old one that keeps working. These three cannot. Whoever wants one of them called otherwise does it before 1.0.0. Recommended: the generator refuses an old name for them, instead of a sentence in the docs. **Answer: refuse.**
2. **The member `deprecated` of the views:** optional and absent today, or always there, or in each entry. Recommended: optional. **Answer: optional.**
3. **The list of what a version promises, with the addresses of the files or without.** Recommended: with. **Answer: with, as a proposal; the user confirms it.**

**A proposal for the user, not counted on:** the names that are old, listed in the comment at the head of `armorer.css`. It would tell who opens the file, and it asks for one more exception to principle 7.

## Independent design

One `Plan` subagent designed the same change alone (117k tokens, 17 minutes). It agrees on the alias, on `:is()`, on the map at the root of the views, on the list with the addresses, and on keeping ADR 0011.

- **Taken from it:** the line beside each declaration, for my one block; the refusal for the three roles; the check that an old name stands wherever the new one does; two names with one property; the trial on each real name; free words in the schema; the helpers of the tests in the same increment; no version in the words.
- **Not taken:** words of any kind (they can name the wrong token: choice 1); the old names in the licence header, as an SPDX comment (principle 7); the check of when, now (choice 5); a name with nothing in its place, now (a case that does not exist).
- **Its trials, against its own draft:** 92 names aged, the sheet byte for byte; 44 tests of `tokens/` red, 7 with the helper; a medium with two names stops both writers when it is a canvas.

## Independent critique

- Level: full, because a published interface changes and three doors close with 1.0.0.
- Not run here: the two critics of `/revisiona` read this design, and ADR 0162 is `PENDING` until then.

## Sources

Read or run on 2026-12-30:

- Design Tokens format 2025.10, at the commit `882ebd67` of `design-tokens/community-group`: `design-token.md` ("Deprecated"), `aliases.md`, `groups.md`, `terminology.md`; its schema `format.json`.
- SemVer 2.0.0, items 1, 7 and 8. CSS Cascade 5, layers; CSS Values and Variables, by what the pinned browser did.
- `@primer/primitives` 11.10.1: `src/tokens/removed.json`, `src/platforms/deprecatedJson.ts`, `src/transformers/jsonDeprecated.ts`. `@atlaskit/tokens` 20.17.0: `rename-mapping`, `replacement-mapping.js`. `adobe/spectrum-design-data` 4.28.1: the evolution policy, `token.json`. Carbon 11.123.0, `docs/guides/versioning.md`. GOV.UK Frontend 6.6.0, `docs/contributing/versioning.md`. Style Dictionary 5.8.1, `createPropertyFormatter.js`.
- The Figma file of the brand, by its page IDs, read only: nothing in it bears on this.
- Of the repository: the review, ADRs 0011, 0012, 0023, 0078, 0099, 0117, 0118, 0120, 0133, 0135, 0160, and the docs of each path of the plan. Go 1.27.5; `chrome-headless-shell` 159.0.8154.112.

**Not verified:** another browser than the pinned one; how the developer tools of a browser show an old name; the 48 browser tests on the draft; two names for an attribute, a family, an address or a member of a result.
