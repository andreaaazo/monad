<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of design-css-and-json-outputs, 2026-12-23

- Skill: /revisiona
- Commit: `b8a198b` in the worktree `.claude/worktrees/token-outputs`; the default branch read at `ef248d1`.
- Reviews: `.ai-docs/reports/designs/2026-12-23-css-and-json-outputs.md` ("the design"), with ADRs 0038 and 0039 and the change of the same commit to `.ai-docs/topics/design.md`.

## Verdict

- **Ready with fixes.** No finding is blocking. Six are important, each with its fix and the check that proves it.
- The values, the JSON, the schema and the pinned browser hold. What is weak is what the new CSS does beside the CSS of a product: the design said that it "loses nothing", and the signed form did better in three cases.
- Level: full, as the design it reads: a published token interface is added. This is the first review of the work.

## Findings

Gravity by the "Scale of gravity" of the checklist. Lc is the contrast of APCA: 0 is unreadable. "The trial" is the author's scratch copy, corrected here and run on the token files of `ef248d1`. "Tried" means in it, in Chrome headless shell 159.0.8154.112.

Where each one is fixed:

| Work | Findings |
| --- | --- |
| Pull request 1, the CSS | 1 to 7, 9 to 13 |
| Pull request 2, the JSON | 8 |
| This change, in ADRs 0038 and 0039 | the words of 1, 2, 3, 4, 5 and 14 |

1. **One common line of a product cancels the choice of the reader, and makes a Brand page unreadable** (Choice 3, "What it costs").
   - The colours follow `color-scheme`, and that rule sits in a layer. A rule outside the layers wins. With `:root { color-scheme: light dark }` in a product, a reader who chose dark gets the light page on a light system: ADR 0025 puts that choice first. A Brand page draws dark ink on Void Black: Lc 0. The signed CSS draws both right, at Lc 96 and 97.
   - Four forms, tried on the same cases. Each cell is the Lc of the text, or what it draws:

     | Case | Signed | Signed, with `color-scheme` | The design | Protected |
     | --- | --- | --- | --- | --- |
     | Dark chosen, the line above | 96 | 96 | the light page | 96 |
     | A Brand page, the line above | 97 | 97 | **0** | 97 |
     | A light section inside Brand (finding 2) | 97 | 97 | **0** | 97 |
     | A box of the product with its own `color-scheme: light`, on a dark page | 96 | 96 | **0** | **0** |
     | A card set at `:root` from a role, in a dark section | **0** | **0** | 95 | 95 |
     | The same card in a Brand section | **0** | **0** | 95 | 95 |

   - Fix, the user's choice: the protected form, whole in `.ai-docs/reports/reviews/2026-12-23-design-css-and-json-outputs/armorer.css`.
     - `color-scheme` is `!important` where the reader chose, and where a context fixes it. In a layer, that is the native way to hold a value against the CSS outside it. The automatic page stays free, so a product may still ask for one theme.
     - The scheme of Brand stands in the layer of the theme, after the two themes. Among important rules the first layer wins, so in its own layer it would lose to a theme on the same element.
   - What stays: the fourth row. `README.md` says that a product changes the theme of a part with `data-theme`, never with `color-scheme`. The reason of the `!important` goes in `.ai-docs/code/internal/css.md` (principle 6).
   - Check: the browser test adds the line of the product on a page with light, dark, Brand, and light with Brand. The CSS of the design fails it, and so does each `!important` left out. Tried.
   - Important. Reproduced. Found by critic A.

2. **A theme section inside Brand was readable, and no longer is** (Choice 4, "A context").
   - Brand writes only the 2 roles that differ from dark. So a light section inside it turns 27 roles to light and keeps Void Black: Lc 0. ADR 0018 does not support that nesting, and names it as a risk whose only guard is a check that does not exist yet. The design does not say that the misuse got worse.
   - Fix, with finding 1: Brand writes each role that differs from the default context: 29. It is `Plan`'s form, which Choice 4 rejected because its fault would be "quieter". The browser test hears that fault too: without its scheme, 33 native fields are wrong.
   - The CSS becomes 97 lines and 5.0 kB, against 66 and 3.4: the dark values of Brand are written twice, in a generated file.
   - Check: a theme section inside Brand keeps the colours and the ground of Brand. With only 2 roles it fails. Tried. A native field there follows its own section, and stays readable.
   - Important. Reproduced. Found by critic A.

3. **In the dark theme an empty native field falls below the accessibility target** (Choice 3; ADR 0038, "It loses nothing").
   - Chromium keeps the same grey for a placeholder in both schemes. On the dark field it is at Lc 21, against 72 on the white one. The edge of the field is at Lc 36 on the page, 37 in Brand: ADR 0006 asks 45 of a graphical object. The user had approved dark fields without being told.
   - With the ground, the edge and the placeholder taken from the roles, the same field gives 60 and 49 in dark, 76 and 59 in light. Tried.
   - Fix, the user's choice: the CSS styles no control. `README.md` says which roles a field takes, `surface.raised`, `border.control` and `text.placeholder`, and an open point of `.ai-docs/topics/design.md` waits for the component.
   - Rejected: a rule for `::placeholder` in the CSS, which gives 53 and leaves the edge at 36; native fields always light, which undoes the user's choice of the same day.
   - Check: the render of finding 6 shows an empty field, native and from the roles.
   - Important. Reproduced. Found by critic B.

4. **The browser can stop the update of every other tool** (Choice 5, Pre-mortem 1).
   - The design joins it to the one pull request of all the tools, names that failure, and only softens the test. It never compares a group apart, though `../.github/renovate.json` keeps the actions and the workflow of Renovate apart for this reason.
   - Fix: in the rule that lifts the release age, `groupName` "test browser" and `groupSlug` "test-browser", placed after the rule "dependencies". The relock rule still matches, by its file. In "Rollout", the signal to go back becomes: its own pull request stays red.
   - Check: a dry run of Renovate gives the branch `renovate/test-browser`. Tried with 44.257.9 and the rules of the repository. Not tried: the relock in that branch.
   - Important. Reproduced. Found by critic B.

5. **The cost in CI is wrong in the design, and in the question the user answered** (Choice 5, "To decide" 2; ADR 0039).
   - "70 to 90 s" to set up a job came from a run with an empty cache. With a full one it is 13 to 26 s; with an empty one, 58 to 94 (two runs of each, 23 December).
   - The key of that cache is the hash of every `mise.toml` and `mise.lock`. So each update of the browser empties it, once on its pull request and once on `main`, in four jobs that run side by side: about a minute more for each. Three of them, Checks, Commits and Lockfiles, never start the browser.
   - Chrome had 16 stable releases from 2 October to 17 December. The design counted that a third of them have no package to download, so about one update a week. The tools already empty the cache more often: 11 merges from 10 to 23 December.
   - The choice of the user stands: a job of its own would still spend 13 s or more on a test of 0.3 s.
   - Fix: ADR 0039 says these numbers, done in this change. Pull request 1 writes the setup time of its first run with a full cache in `.ai-docs/code/scripts.md`. Not a `schedule` for the browser: it would delay its security fixes to save a minute.
   - Check: that number, beside the 13 to 26 s of today.
   - Important. Verified on the runs `51278122410`, `51389969431`, `51354052978` and `51355038889`. Found by critics A and B, and the wrong number by the author of the review.

6. **The render shows one corner of what changes** ("Goals"; Plan 1).
   - One image: a dark system, scale 1, no Brand, no light page, no section. The change paints `:root` in all of them. Principle 19 asks each theme and scale, beside the version replaced, and the plan asks for no render.
   - G1 says that the combinations "draw" the colours; its proof reads computed values. The pixels were compared once, on the 35 primitives.
   - Fix: pull request 1 brings, before and after, the page light, dark and Brand, and a page with a Brand and a theme section, at scales 1 and 2, with the command that makes them, for `/direzione-critica`. G1 is read as "computes".
   - Check: the crit of pull request 1 has those images.
   - Important. Verified. Found by critic B and the author of the review.

7. **The CSS does not say that it is generated** (Choice 4, "The header").
   - ADR 0024, "Risks", a decision of the user: a generated file "says it is generated". The design leaves the line out by principle 7, and never names that ADR.
   - Fix: a third tag in the licence header, which principle 7 allows: `SPDX-FileComment: Generated by task generate from the tokens: never edited by hand.` SPDX 2.3 defines it for a header, in its Annex H and in 8.12.
   - Check: the literal sheet of `internal/css` holds it. Tried: the generator writes it, and the licence check does not name the file.
   - Minor. Verified. Found by critic A and the author of the review.

8. **The faults that prove the schema are written nowhere** (G5, Choice 7).
   - "19 of 19" cannot be run again: neither the design nor the trial lists them.
   - Fix: the test of pull request 2 takes this list, each a change of one part of the real file. Tried today: 31 of 31 refused.
     - The file: no `$schema`, another `$schema`, no description, a description that is no text, no views, a member more.
     - The views: a theme missing, a theme more, a context missing, a context more, a view with no role.
     - The names: a primitive, a capital, `$root`, `color` alone.
     - A colour: another colour space, none, no components, no HEX, a member more, two components, four.
     - The numbers: a lightness of 1.0001 and of -0.0001, a chroma of -0.0001, a hue of 360 and of -0.0001, a hue `none`.
     - The HEX: in small letters, without `#`, with alpha.
   - Minor. Reproduced. Found by critic A.

9. **"A limit of a minute" does not end a stopped browser** (Plan 1).
   - The context kills the first process, then Go waits for its children, and a browser has several. With a limit of 1 s and a child of 8 s, the call ends after 8.0 s; with `cmd.WaitDelay` of 1 s, after 2.0.
   - Fix: `WaitDelay` beside the limit, and the message names the browser.
   - Minor. Reproduced on a shell, inferred for the browser. Found by critic B.

10. **Nothing keeps the browser away from the network** ("Surface").
    - The design rests on one trace, and the browser will change every week.
    - Fix: the test passes `--host-resolver-rules=MAP * ~NOTFOUND`, a switch of Chromium at the pinned tag. No name then resolves. Tried: a public page gives `ERR_NAME_NOT_RESOLVED`, and our page still reads. It does not stop a call to a bare address: `.ai-docs/code/scripts.md` says so.
    - Minor. Reproduced. Found by critic B.

11. **`../CONTRIBUTING.md` will be wrong** (Plan 1).
    - "Setup" names Linux, Git, mise and Nix, and "The rest is pinned". The browser also needs libraries of the system, as `libnss3`, `libgbm1` and `libasound2`: its own `deb.deps` lists them.
    - Fix: one sentence in "Setup", and the row "Test" of "When a Check Fails".
    - Minor. Verified. Found by critic A.

12. **The exception to the release age touches a rule of the CI** (Plan 1).
    - ADR 0023 of `../monados/claude_docs/decisions/`, invariant 3, the user's: "every pin moves by Renovate, under one release age". The user decided this exception after it, so it wins.
    - Fix: `../monados/claude_docs/topics/ci/renovate.md`, already in the plan, names the exception as one to that invariant.
    - Minor. Verified. Found by critic B.

13. **Sentences of the design that `/implementa` must not follow.**
    - Pre-mortem: that the old audits read only `rgb()` is "written in the plan". It is not. Fix: an open point in `.ai-docs/code/internal/css.md`.
    - Rollout: without the browser, "the test stops and names it". On a developer's machine, mise installs what is missing at the first command of Armorer (reproduced); only CI turns that off. Fix: the docs say that.
    - Choice 5: a colour compared "as numbers", and a field "darker than its text". The trial compared text and one exact grey. Tried here for the field: of 30 faults, the tests beside the tokens catch 28. The other two, `only` left out and the eighth digit, stay with the literal sheet. The colours are still compared as text.
    - Choice 5: `cdp.mjs` is refused as "a second language", and the page of the test is JavaScript too. The reason is the runtime, Node.
    - Sources: `mdn/browser-compat-data` and the readme of Renovate's datasource have no commit.
    - Minor. Verified. Found by the author of the review; the fourth by critic A.

14. **ADR 0038 gave the user a choice of the design.** The six views, all written, are Choice 6, and no question named them. Fixed in this change. Minor. Verified. Found by the author of the review.

Two trials ended well, and need nothing. A changed hash stops the install, and leaves nothing. A folder of "Chrome for Testing" that appeared in the home of the user during the design is not of this browser: neither a run nor a stop at start creates it, and the package has no crash handler.

### To decide

| Question | Recommendation | Answer of the user, on 2026-12-23 |
| --- | --- | --- |
| Finding 1 and 2. Keep the approved form with its protections, go back to the signed blocks with `color-scheme`, or leave the design as it is? | the approved form, protected: it fails one case of the six, the blocks two, and those two cannot be protected | the approved form, protected |
| Finding 3. Native fields: said in `README.md`, a rule for the placeholder, or always light? | `README.md` and an open point | `README.md` and an open point |
| Proposal. A line in `.claude/skills/progetta/SKILL.md`, after "Then argue against it": "A choice that replaces a signed or shipped form runs both, the misuses and the unsupported cases included, and names each case the old one gets right and the new one does not." | add it: it would have caught findings 1, 2 and 3 | added |

No case of `.ai-docs/evals/` for that line: it binds the design, and the review caught its faults.

## Doors

None is one-way: 0.x, no reader and no release (ADRs 0011 and 0012). Before the first persistent consumer, the names, the attributes, the layers and the shape of the JSON are asked again, as the design says.

## Since the last review

This design had none. Since it was written, the default branch received the token source (`ef248d1`): pull request 1 can start. Outside `.ai-docs/`, `.claude/` and `.agents/`, its `armorer/` is the one the trial used. The corrected trial gives the same CSS and the same JSON on it, byte for byte. Two tests fail there, as expected: those of `cmd/generate`, written for one argument, and the literal sheet of `internal/css`, written for the form before the fixes.

## Checks

Not applicable: no code changed.

## Independent critique

- Level: full, because the design adds a published token interface.
- Critic: `.claude/agents/critic.md`, twice: A with the first half of the checklist, B with the second.
- Count A: 7 findings: 7 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 159,943 tokens, 2.8 minutes.
- Count B: 7 findings: 7 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 119,370 tokens, 3.9 minutes.
- Author: 8 notes, found before a reply was read, but written down after reply A arrived. The author of the review also wrote the design, in the same session: findings 1 to 4 come from the critics alone.
- The briefs and the replies, word for word: `.ai-docs/reports/reviews/2026-12-23-design-css-and-json-outputs/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted: finding 1 | rerun on four forms of the CSS, the table there | `bar:` the line added to `/progetta` |
| A2 | Accepted: finding 2 | the same run | as A1 |
| A3 | Accepted: finding 5. The cadence was in the question, "about one a week", not in the design | `scripts/ci/cache-key`; four runs of CI; the releases of Chrome | `held:` `.ai-docs/principles.md`, principle 18 |
| A4 | Accepted: finding 8 | searched: no list; 31 faults run | `work:` |
| A5 | Accepted: finding 7 | ADR 0024, "Risks", read | `work:` |
| A6 | Accepted: finding 11 | `deb.deps` of the package | `work:` |
| A7 | Accepted: finding 13 | the design, Choice 5 and Plan 1 | `work:` |
| B1 | Accepted: finding 3 | measured again: 21.4 and 36.5, with APCA checked on black and white | as A1 |
| B2 | Accepted: finding 4 | dry run of Renovate, a branch apart | `held:` `.claude/skills/progetta/SKILL.md`, "Every option, now" |
| B3 | Accepted: finding 6 | the folder of the design holds one image | `held:` `.ai-docs/principles.md`, principle 19. The earlier one, of 2026-12-20, was of another class: a page cut short |
| B4 | Accepted: finding 9 | rerun: 8.0 s, and 2.0 with the delay | `work:` |
| B5 | Accepted: finding 10 | the switch read at the tag, and tried | `work:` |
| B6 | Accepted: finding 5 | `../.github/workflows/ci.yml`: four jobs with the modules | as A3 |
| B7 | Accepted: finding 12 | the ADR, read | `work:` |

### Rebuttal

None: no finding was rejected.

## Sources

All read on 2026-12-23.

- The design, its folder, ADRs 0006, 0018, 0024, 0025, 0038 and 0039 at `b8a198b`; `origin/main` at `ef248d1`, by the API of the forge.
- `../.github/renovate.json`, `../.github/workflows/ci.yml`, `../.github/actions/setup/action.yml`, `../scripts/ci/cache-key`, `../CONTRIBUTING.md`; ADR 0023 and `topics/ci/renovate.md` of monados.
- CI: the runs named in finding 5. The pull requests of Renovate merged from 23 November.
- Chrome: the VersionHistory API of Google, stable for Linux; Chromium at tag 159.0.8154.112, `services/network/public/cpp/network_switches.cc`.
- SPDX 2.3: `chapters/file-tags.md` and `chapters/file-information.md` of `spdx/spdx-spec` at `v2.3`.
- mise: `docs/dev-tools/backends/http.md` at v2026.12.9, .10 and .11, the same text. The trials ran with 2026.12.11; the repository pins 2026.12.10.
- Renovate 44.257.9, a dry run on a scratch repository.

Not verified:

- The relock in the branch of the browser, and the browser in CI.
- The setup time with the browser in the cache.
- The protected form in Firefox and Safari, and as an image: only its computed values were read.
- The strict lint on the tests that the fixes add.
