<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of the faces of the text, 2026-12-25

- Skill: `/revisiona`, empty, for the changes of the work.
- Commit: `114f0b76`, in the worktree `type-style-sheet`, over the default branch at `debb0a9b`. The default branch gained one commit since, #362, an update of mise: nothing that touches this work.
- The report of its author: `.ai-docs/reports/reviews/2026-12-25-implementation-type-styles.md`.
- **The author of the code and the writer of this review are the same session.** So the judgment rests on two critics that started with an empty context.
- Started by the session `manager-sessioni-claude`, on the user's delegation. It raised the level, and asked three questions, answered below.

Words used here. *A face*: one `@font-face` rule, which gives a page a font under a name. *A substitute*: a font of the machine that holds the place of a face until it arrives. *The base*: the line that letters stand on. *Another origin*: a page and its files on two hosts, or two ports. *CSP*, a content security policy: the header by which a site says what its pages may load.

## Verdict

- **Ready with fixes.** Nothing blocks, no name has to change, and nothing uses the file yet. But five important findings stand: a real site can lose two faces, or all four, and the page looks right to who made it.
- Level: full, raised by the manager session: a one-way door from 1.0.0, and 377 lines that nobody but their author had read. First review of this code; the design had its own.
- **For `/consegna` this is not a change of what is seen,** so it needs no `/direzione-critica`. No page links the file, and `armorer.css` and the resolved views keep the same bytes (`cmp` with the default branch). `.ai-docs/reports/reviews/2026-12-24-implementation-data-step-role.md` is the precedent. The classes of increment 2 will be one.

### The three questions

| Question | Answer |
| --- | --- |
| A page with `fonts.css`, its folders and nothing else: do the four faces load, and does the right substitute stand for a missing one? | They load, over HTTP and from the disk, each text in its own. A missing file gives the right substitute, but for one case: **where Inter is installed, Chrome draws that Inter** (finding 2) |
| Which mistake of who copies the sheet passes in silence? | A strict server (1), a wrong address and a missing file (2), another origin, a policy, the sheet pasted in a page (4), `Inter Variable` in a page (6), the first name alone (7), a face of one's own beside these (9). A weight or an italic that is not there is told already |
| Do the address and the names hold with increments 2 and 3 and with `Inter Variable`? | Yes. The two drafts apply over this commit, and no name changes. **The two names are meant** (ADR 0133, and ADR 0135 of the branch of the views), **and told to a program, not to a page** (6) |

## Findings

Gravity by the "Scale of gravity" of the checklist. All were tried again here, in the browser that the project pins; `source/trial.py` repeats most of them.

1. **JetBrains Mono and Literata never load from a server that follows the standard of addresses to the letter.** Important. Reproduced; critic A, and the author as a minor one. `fonts/fonts.css:44,56`.
   - The two addresses hold `[` and `]`, and the browser sends them as they are. The web server of the JDK, `jwebserver` 25, answers 400, and Tomcat 11 refuses them by default. The page draws Courier New and Times New Roman, as wide as the faces, beside a right Barlow and a right Inter.
   - Fix: write `%5B` and `%5D` in the two addresses; the files keep the names of their origin. `TestTheFacesTakeTheFilesOfTheList` decodes an address before it looks it up. `.ai-docs/code/fonts.md` says "write the address in quotes", which is not enough: correct it.
   - Tried: all four load from the JDK, from Python and from the disk; Vite 8.4.6 and webpack 5.114.4 make the same files from both forms. Not tried: esbuild.
   - Not chosen: other names for the files, since each has the name of its origin; a line of `README.md` alone, since who meets the fault does not know which server stands in front.
2. **A page that lost its faces says nothing, and what `README.md` advises does not see it.** Important; principle 11, no silent fallback. Reproduced; both critics and the author. `README.md:83-91`.
   - **Who has Inter installed sees a right page, and their readers do not.** With its file missing, refused or at a wrong address, Chrome 159 draws the installed Inter, not `Inter fallback`. It is so on this machine, and may well be on a designer's. CSS Fonts 4 says that it "must not occur"; while the file is on its way the substitute does stand.
   - `README.md` says "wait for the faces before you save one to a file", and gives no means. The usual ones answer yes: with no file at all `document.fonts.ready` resolves and `document.fonts.check()` is true.
   - It says so for a slide and a cover alone, because of the width of Inter. But any file keeps the substitutes for ever: with the fonts 4 s late, 5 PDFs of 5 held no face here, and an A4 sheet did in 2 of the 4 runs of critic B.
   - Fix: `README.md` gives the check, for every page and before any file is saved, and names the case of the installed Inter. Tried as a reader would copy it, on eleven cases:

     ```js
     const faces = ["500 1em Barlow", "1em Inter", '1em "JetBrains Mono"', "1em Literata"];
     const found = await Promise.all(faces.map((face) => document.fonts.load(face)));
     if (found.some((face) => face.length === 0)) throw new Error("no fonts/fonts.css");
     ```

     It goes on with every file, over HTTP and from the disk. It stops with each file missing in turn, with none, with a wrong address, with the sheet apart from its folders, with another origin and with a policy. The empty list matters: with a wrong address nothing is refused.
   - A test compares its families and its weights with the tokens, both ways. `.ai-docs/code/fonts.md` takes the case of the installed font.
   - The item is long already: it becomes a section, "Fonts in a web page", beside "Colours in a web page", where who writes a page looks.
3. **The letters jump down when a face arrives.** Important; critic B, and the author as a minor one. Reproduced. `fonts/fonts.css:14-18,27-38,47-50,59-63`; seen in `2026-12-25-type-faces/faces-arriving.png`.
   - The substitutes have the width of the faces and not their heights. In a window the base of `type.name` moves by 9 px, that of a title of 58 px by 4 and of 30 px by 2, that of a heading, a voice and a code by 1. On a slide: the name by 18, a title and a code by 4, a heading by 3, a voice by 1. Inter does not move. A paragraph with code in it is 143 px tall, then 140, so all that follows moves too.
   - Fix: `ascent-override`, `descent-override` and `line-gap-override`, native in Chrome 87, Firefox 89 and Safari 27.3. Each is the height inside the face, over its `size-adjust`. With them every base above moves by 0, and so does the paragraph.

     | Substitute | `ascent-override` | `descent-override` | `line-gap-override` |
     | --- | --- | --- | --- |
     | Barlow | 103.1% | 20.6% | 0% |
     | Inter, 100 to 599 | 92.3% | 23% | 0% |
     | Inter, 600 to 900 | 96.9% | 24.1% | 0% |
     | JetBrains Mono | 102% | 30% | 0% |
     | Literata | 100.6% | 26.3% | 0% |

   - **What stays:** the box of a claim still grows by 2, 3 and 5 px at 58, 98 and 138, since `text-box` reads the height of the capitals, which no rule can set. It grows up to its proof, never over it. One line in `.ai-docs/code/fonts.md`.
   - `source/fonts.css`, beside this report, is the sheet with fixes 1 and 3, as it was tried.
4. **From another origin, or under a policy, all four faces are refused, and `README.md` does not say it.** Important by critic A, minor by critic B; taken as important, since "A limit that a design accepts, and that whoever uses the system can meet, is written in the doc they read". Reproduced; both, and the author. `README.md:83-84`.
   - Fix: one line. The origin of the page, or the header `Access-Control-Allow-Origin`; allowed by `font-src`; linked or bundled, never pasted in a page, where the addresses would start from the page.
5. **No test loads a face, and the test that holds most of the sheet is a second copy of it.** Important; critic B. Reproduced. `fonts/faces_test.go:19`.
   - The same wrong value written in both places leaves every test green. Of six tried, one takes three faces away: `format("woff3")`. The others: a `size-adjust` of 79%, a name of a font that nobody has, a sans for the code, `block` for `swap`, a weight of 900 for JetBrains Mono.
   - Fix: one test in the pinned browser, that a page with the sheet loads the four faces. It is the one that finding 2 gives to a reader, so the same words are tried. It catches the first of the six.
   - Not taken from the critic: the width of the substitutes in the same test. It depends on the fonts of the machine that runs it, and nothing may (principle 6). The other five go into `.ai-docs/code/tokens/unheld.md`, with the heights of finding 3.
   - The command that renders, on its way in another work, opens the pinned browser for the tests: once it is in the default branch, start it from there.
6. **Two names for Inter, and nobody tells a page.** Minor today, important once the views hold the styles; critic A, and the author. Reproduced. `README.md:84,92-94`.
   - The JSON file will say `Inter Variable`, the name inside the font, and the sheet says `Inter`. A page that takes its styles from the JSON file gets another font, with no error.
   - Fix now: "In a page Inter is `Inter`, never `Inter Variable`". **With the views,** in their work: the sentence that their design already plans ("the JSON file does both by itself") and that their draft lacks, and in the row of `fontFamily` that the name is for a program that loads the files.
7. **`README.md` never shows the family whole.** Minor; critic A. Reproduced: with `"Barlow"` alone and its file missing, the title is drawn in the default serif of the browser.
   - Fix now: one example, `font-family: "Inter", "Inter fallback", sans-serif`. **With increment 2:** its section names both links. It is in `.ai-docs/topics/design/type.md`, since neither draft does.
8. **Nothing said whether the names of the font files are promised.** Minor; critic A. ADR 0133, "Consequences". To decide, and decided: below.
   - Fix: `README.md` says it to a page (take the folder whole, name the sheet alone) and to a program with no page (the names may change; the four that the styles take are in `fonts/fonts.css`, all of them in `fonts/fonts.json`; each change is a line of `CHANGELOG.md`). ADR 0133 has it already.
9. **A face of one's own, named `Inter`, beside these, is mixed with them.** Minor; critic A. Reproduced, before and after the link: one at 400 takes the running text, and 500 and 600 stay ours. `README.md:88` says "instead": add "never beside it".
10. **On a plain screen of Linux, where letters are fitted to whole pixels, the text in Inter is 95 to 96% of its substitute,** not 99 to 101. Minor; critic B. Measured again on three texts: 96.4, 95.0 and 94.7% at 18 px, 104.0 to 104.6% for the words in 600 on a sheet, and 100 without the fitting. The doc names the condition; it takes the result too. The widths stay as they are: they are right wherever letters stand on parts of a pixel.

### To decide

- **What is promised from 1.0.0 inside `fonts/`** (finding 8). Asked: the address of the sheet and the names of its fonts alone, recommended, or the names of the files too. **Answered on 2026-12-25 by the manager session on the user's delegation: the first.** With a condition, now in the fix: a program with no page loads a file by its name, so it is told the same. The user confirms it before 1.0.0. ADR 0135 of the views was read for a promise against it: none. It ties a style to the family inside a file, and its draft of `README.md` names `fonts/barlow/Barlow-Medium.woff2` as the file of today.
- **A line for the bar of this skill.** Waits for the yes of the user in person, so it is not written, and it does not hold this work back. `.claude/skills/revisiona/checklist.md`, "Design system", after "A rule that a doc gives to copy is tried as its reader copies it":

  > - A file that a product copies and serves is tried as it will be served: from another origin, behind a content policy, by a server that refuses an address its standard does not allow, and with each of its parts late and missing. What then fails without a word is in the doc that the product reads.

  It would have caught findings 1, 2, 3 and 4. Recommended: add it. Its case for `/revisiona eval` cannot be seeded yet: the fault goes into a commit that has the fixes.

## Doors

- **One-way from 1.0.0: the address `fonts/fonts.css` and the names of its fonts.** The plan is in ADR 0133 and ADR 0011: an alias for one major version. The yes of the user is asked in `.ai-docs/topics/design/type.md`, and now covers the names of the files, which are not promised.
- None of the ten fixes changes a promised name. The rest is a two-way door: nothing is released, and no page links the file.

## Since the last review

- `.ai-docs/reports/reviews/2026-12-25-design-type-styles.md`, of the design: findings 8 and 11, the two for this increment, are fixed. The two one-way things are in `.ai-docs/code/fonts.md`, and the three lines of `fonts/` name the sheet.
- `.ai-docs/reports/reviews/2026-12-25-implementation-type-styles.md` said "not verified: a page seen while its fonts arrive over a slow network". Findings 2 and 3 are what that shows.

## Checks

- On `114f0b76`, for the whole repository: the fast checks, with `cmp` and `git diff --check`, green; `task test:unit` green, 337 of 337.
- `check_commit` of `.ai-docs/code/fonts.md`, on a fresh copy of the commit: its tests pass, and the 4 tags and the 28 files are those of their origins.
- The drafts of increments 2 and 3 still apply over the commit.

## Independent critique

- Level: full, because the change publishes an address and names, a one-way door; the manager session asked for the code to be read.
- Critic: `.claude/agents/critic.md`, two at once, each with one half of the checklist.
- Count A: 7 findings: 7 accepted, 0 rejected, 0 to decide; no rebuttal. Cost: 148,743 tokens, 5.3 minutes.
- Count B: 6 findings: 6 accepted, one of them with another fix in part; 0 rejected, 0 to decide; no rebuttal. Cost: 155,118 tokens, 11.5 minutes.
- Author: findings 1 to 4 and 6 were written before either reply arrived, 1 and 3 as minor.
- Briefs and replies, word for word: `.ai-docs/reports/reviews/2026-12-25-type-faces/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted: finding 1 | run again on the JDK's server: 400 for the two raw addresses, 200 with `%5B`; four faces in the browser with the fix; both bundlers run again | `bar:` the line under "To decide" |
| A2 | Accepted: finding 2 | run again: `ready` resolves and `check()` is true with no file; the installed Inter is drawn; the check stops on each case | `bar:` the same line |
| A3 | Accepted: finding 4 | run again: another origin, a policy, the sheet pasted in the page | `bar:` the same line |
| A4 | Accepted: finding 6 | run again: `"Inter Variable"` in a page with the sheet gives the generic font. Line 243 of the design of the views plans the sentence, its draft lacks it | `work:` two branches that write the same `README.md` |
| A5 | Accepted: finding 7 | run again for the name alone. No line of `README.md` in either draft names `fonts.css` | |
| A6 | Accepted: finding 9 | run again in both orders, at 500 and 600 too, which the critic had inferred | |
| A7 | Accepted: finding 8 | no line of ADR 0133 named the files | |
| B1 | Accepted: finding 2 | as A2 | `bar:` the same line |
| B2 | Accepted: finding 3 | measured again in 18 cases; with the three rules 15 move by 0, and the three claims by 2, 3 and 5 px | `bar:` the same line, "late" |
| B3 | Accepted: finding 2 | run again: 5 PDFs of 5 with no face | `held:` `.claude/skills/revisiona/checklist.md`, "The description of a token is true in every medium that draws with it": the advice named two media of three |
| B4 | Accepted, with another fix in part: finding 5 | run again: five faults, and a sixth of the author, all green. The width of a substitute cannot be tested without the fonts of the machine | `held:` the same file, "A test that stands in for a real condition … is compared once with the real one, and names what it cannot see" |
| B5 | Accepted: finding 4 | as A3 | |
| B6 | Accepted: finding 10 | measured again on nine styles and three texts | |

## Sources

- The change, its docs, ADRs 0011, 0028, 0033, 0097, 0123, 0133 and 0134, at `114f0b76`; the drafts of increments 2 and 3; the design of the views, its ADR 0135, its review and its draft, on the branch `worktree-type-resolved-views` at `3c277bfd`, not merged.
- CSS Fonts 4, editor's draft, branch `main` of `w3c/csswg-drafts`, `css-fonts-4/Overview.bs`, "matching a platform font with the same name must not occur", read with `curl` on 2026-12-25.
- MDN browser-compat-data, branch `main`, `css/at-rules/font-face.json`, the same day.
- Tomcat 11, "The HTTP Connector", `relaxedPathChars`, `https://tomcat.apache.org/tomcat-11.0-doc/config/http.html`, the same day.
- The heights inside the fonts, and of the Liberation fonts of this machine, with fontTools 4.61.1.
- Tools: Chrome headless shell 159.0.8154.112, Go 1.27.5 and Ruff as pinned; `jwebserver` of OpenJDK 25, Python 3.14, `pdffonts`; Vite and webpack as critic A installed them, in a scratch folder. The font that drew a text was asked of the browser, `CSS.getPlatformFontsForNode`, which tells a font of the page from one of the machine.
- The Figma file was read at the start of this work, the same day, and says nothing on how a face reaches a page. Its pages on type stay closed (ADR 0029).
- Not verified: Firefox, Safari, Windows, macOS and a phone; the real Arial, Times New Roman and Courier New, whose heights should be those of the Liberation fonts; whether another browser draws an installed font for a missing file.
