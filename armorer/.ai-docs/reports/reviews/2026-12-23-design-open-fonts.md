<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of the design of the open fonts, 2026-12-23

- Skill: /revisiona
- Commit: `64bb34f`, in the worktree `.claude/worktrees/open-fonts`; the default branch is at `bf58af6`.
- Reviews: `.ai-docs/reports/designs/2026-12-23-open-fonts.md`, with ADR 0033 and the change of the same commit to `.ai-docs/topics/design.md`.

## Verdict

- **Ready with fixes.** No finding is blocking. Four important ones stand, each with a fix that was tried and the check that proves it.
- The list holds: three readers fetched the 28 files and the four tags at their origin, and every hash agrees. What is weak is the test that guards the door, and the door itself, which is written as advice.
- Level: full. This is the first review of the work.

## Findings

Gravity by the "Scale of gravity" of the checklist. The *guard* is the test that refuses any font outside the list. The *index* is what Git will put in the next commit. The *trial* is a copy of the prototype of the design; each fault below was run on it.

| Where it is fixed | Findings |
| --- | --- |
| Increment 1, the guard | 1, 3, 9, 12, 13 |
| Increment 2, the fonts | 2, 4, 10, 11 |
| This commit | 5, 7, 8 |
| The order of the work | 6 |

1. **The test can replace the index of the real repository, and stay green** ("Tests", "Each stray is found"; "Surface").
   - The test makes a small repository with `git init` and `git add`. Its Git inherits the environment. Where `GIT_DIR` is set, those commands act on the repository it names.
   - Git sets that variable by itself in a hook, in an alias and in `git rebase --exec`, when they run in a linked worktree, which is how every work here is made (ADR 0017). The index then holds the few files of the test, and the next commit deletes the rest: "1908 files changed, 261822 deletions" (critics A and B).
   - "Surface" says that the test starts Git "only to list and read": false. Principle 6 asks that nothing depend on the environment.
   - The same gap lets a global ignore of `*.bin` turn the test red.
   - Fix: Git starts with a closed environment: `PATH`, `GIT_CONFIG_GLOBAL` set to the null device, `GIT_CONFIG_NOSYSTEM=1`, and nothing else. Not a list of variables to remove: a new one would pass.
   - Check: a new test sets `GIT_DIR` and `GIT_INDEX_FILE` to a decoy repository, and asks that it stays as it was. Tried: green with the fix, red without; the global ignore no longer matters; the strict lint passes.
   - Not blocking: the repository has no such hook, and nothing here runs the tests from one.
   - Important. Reproduced. Found by critics A and B, and the author.

2. **The door is advice, not a gate** ("The door", steps 3 to 7).
   - The check against the origin prints `WRONG` and still exits 0: a person has to count 32 lines.
   - Only step 6 is joined to the push. Step 5 compares with `origin/main` without fetching it.
   - The tests read the disk, while the push publishes the commit. A font staged, then covered on disk by a text, passes; so does a wrong font staged under a listed name. "With nothing else in the working tree" has no command.
   - No step says who runs it, or where. The branch of the worktree holds several commits, so its count is never 1. The one commit exists only in the checkout of the user, after the squash of `/consegna`, whose first block pushed with nothing run on that commit.
   - Fix: `.ai-docs/code/fonts.md` holds this block, and `/consegna` gives it to the user as the end of its first block, after the commit:

     ```bash
     git fetch origin main &&
       [[ $(git rev-list --count origin/main..HEAD) == 1 ]] &&
       [[ -z $(git status --porcelain) ]] &&
       (cd armorer/fonts && <the check against the origin>) &&
       task verify &&
       git push --set-upstream origin HEAD
     ```

     Both loops of the check go into one group, which ends with `| awk '{ print } /^ok / { ok++ } END { exit !(ok == 32 && NR == 32) }'`.
   - Not a guard that reads each file from the index too: the clean tree already makes the disk, the index and the commit the same.
   - Check: tried in Bash and in zsh. The real list exits 0; a false commit, or a line missing from the list, exits 1. In a toy repository the block stops on a red check, a file staged with other bytes, a new file and a second commit.
   - Important. Reproduced; that `/consegna` pushed first is verified in its text. Found by critics A and B, and the author.

3. **The guard sees less text than the design says** (Choice 8, "What the guard does not see").
   - "The guard also looks at the start of each base64 text inside a file". It looks only right after `;base64,`. A whole Barlow Bold passes as a string of JavaScript or JSON, and in a page with a space or a new line after the comma.
   - The threat is a commercial font, and the push cannot be undone.
   - Fix: the guard looks for the five ways a font starts in base64, `AAEAA`, `T1RUT`, `d09GM`, `d09GR` and `dHRjZ`, each where a base64 text begins and followed by three more of its characters. It searches the plain bytes first, and runs the expression only on a hit.
   - `.ai-docs/code/fonts.md` names what still passes: an archive, a PDF, Type 1, Apple's `true`, Embedded OpenType as text, and a font cut into pieces.
   - Check: a row of the table for each form. Tried: JavaScript, JSON, YAML, two pages and a wrapped text are red; no false alarm in the trial; 0.07 s as before. The expression alone took 2 s.
   - Important. Reproduced. Found by critics A and B.

4. **The command that checks the merge does not run** ("Rollout").
   - `task armorer:test:unit` prints `task: Task "armorer:test:unit" is internal`. The design names two checks after the merge, and this is the one of the guard and the hashes.
   - Fix: `task --dir armorer test:unit`, from the root.
   - Check: tried; five packages are `ok`.
   - Important. Reproduced. Found by critic A.

5. **"The only released version whose figures line up" is false** (Choice 1, ADR 0033).
   - Barlow 1.403, of 2018-04-07, has them too, each as wide as in 1.408, in the 18 styles. It was missing from the options.
   - 1.408 still wins: it is later, and its notes fix two faults, the caron of Ľ (issue 34) and the space between L and T (issue 37).
   - Settled in this commit: ADR 0033 says "the latest released", and weighs 1.403. The design stays as it was written.
   - Important for critic A, minor for critic B. Reproduced. Found by critics A and B, and the author.

6. **The guard and the fonts can ship apart** ("Plan").
   - The checklist asks for two pull requests when each step is green and reverted alone. ADR 0028 says that the fonts enter alone.
   - "Rollout" tells the owner to revert the pull request when a holder objects. That revert would take the guard away too.
   - "A guard with no list would be written twice" is false. Alone, on the repository with no font, it is green with 205 lines. The second pull request changes one argument, from no list to the list.
   - Fix, in this order:
     1. `test(armorer): refuse every font in the repository`: the guard, its tests, `.ai-docs/code/fonts.md` and the row of the Map. A two-way door, at the normal level.
     2. `feat(armorer): add the four open font families`: the rest of the plan. The one-way door, at the full level.
   - Cost: one more pull request.
   - Check: each is green alone. Tried for the first; its lint asks only for a shorter directive.
   - Minor, as finding 11 of `.ai-docs/reports/reviews/2026-12-23-design-token-source.md`. Reproduced. Found by the author; critic A held one increment to be sound.

7. **The design does not say that no signed render shows the fault of 1.422** (Choice 1).
   - The signed route turns on the tabular figures only in its tables and its dates, which are in Inter. The cost of 1.408 does show, at 390 px.
   - Asked of the user: confirm 1.408, or go back to 1.422? Recommendation: 1.408, for each later use, from a tag, with one opening of the door. **Answer, on 2026-12-23: 1.408 confirmed.**
   - **The question held an error of this review.** It said that no figure in Barlow stands in a column of the route, and that its results stand alone. In the CV and on the page of the product they stand in pairs, one above the other: 7.34 s and 15 s, 83 ms and 35 ms. They are set with the plain figures, and the rule of craft on data would ask for the tabular ones.
   - The error weighed against 1.408, so the answer stands: the right fact is one more reason for it. Critic A had read the same from the style sheet; the renders show otherwise.
   - For the foundations of the type: whether those pairs take the tabular figures.
   - Settled in this commit: ADR 0033 records the confirmation.
   - Minor. Verified in `route.css`, `cv.html` and `product.html` of the route, and on their renders. Found by critic A, in its runner-up.

8. **The two comparisons had no source** (`.ai-docs/README.md`, "Reports").
   - The user chose partly on them, and the foundations of the type will need them again.
   - Settled in this commit: `.ai-docs/reports/designs/2026-12-23-open-fonts/source/README.md` holds the commands.
   - Check: run as written, in 8 s; both images are equal to the committed ones, pixel for pixel.
   - Important for critic A, minor for the author. Reproduced. Found by both.

9. **The guard takes some plain texts for a font** (Choice 8).
   - The standard library knows Embedded OpenType by two letters alone, `LP` as the characters 35 and 36. A note with them there is refused.
   - Fix: that type counts only when the file also holds a zero byte, which its format has and a text does not.
   - Check: a row of the table with such a text. Tried.
   - Minor. Reproduced. Found by critic A.

10. **The check against the origin is wrong for an annotated tag,** which has an object of its own in place of the commit.
    - The four tags of today have none, but Literata 3.102 does: a right list would print `WRONG`.
    - Fix: ask `git ls-remote` for `refs/tags/<tag>` and `refs/tags/<tag>^{}`, and take the last line.
    - Check: tried on Literata 3.102 and on the four of today.
    - Minor. Reproduced. Found by critic B.

11. **Two files with the same last name would hide one another** ("What no test holds").
    - The design says so and accepts it. Principle 11 asks to refuse it, at the cost of one condition.
    - Fix: the test fails when the name is already in the list, with a case for it.
    - Minor. Verified. Found by critic B.

12. **`go test` run by hand can miss a new font.**
    - Go keeps the result of a test, and does not see the files outside the module: a font added to `monados/` still gave `ok (cached)`. The task is safe, since it runs with `-count=1`.
    - Fix: `.ai-docs/code/fonts.md` says to use the task.
    - Minor. Reproduced. Found by the author.

13. **The place of the guard is not argued on principle 1** (Choice 8).
    - A test of Armorer reads the whole repository, so a font in `monados/` fails there. The design rejects `../tools/checks/` for its cost alone, and both critics call that weak.
    - Fix: keep the place, which ADR 0033 records, and write the reason in `.ai-docs/code/fonts.md`: the list, its schema and the only reader of both stay in one slice. The message says `armorer/fonts/fonts.json`, whole, for those who work in `monados/`.
    - Minor. Verified. Found by the author, and by critics A and B in their runners-up.

Right as it is, tried and not broken:

- The four families and nothing of DIN Next W1G or Tiempos; no weight is fixed, and no closed choice is opened.
- The 28 hashes, the four tags and the total of 2,907,221 bytes.
- The files of Inter at the commit are those of its 4.1 release archive.
- The tabular figures: whole in 1.408, broken in 1.422 as the design says.
- No Reserved Font Name in the four licences; their holders are the ones planned for `REUSE.toml`.
- The tests run in CI on each pull request, with no filter by path.
- The fonts fit in the image of monados.

## Doors

- **One-way: the 24 fonts and 4 licence texts, in a public repository.** It opens at the push of increment 2. The user approved the exact list, and confirmed Barlow in this run. It has its plan and its test; finding 2 makes them a gate. It needs no backup, since nothing of the user is changed.
- Every other change is a two-way door. With finding 6 the guard ships before, alone.

## Since the last review

None: this is the first review of this design.

## Checks

Not applicable: no code changed.

## Independent critique

- Level: full, because the push publishes files that cannot be called back.
- Critic: `.claude/agents/critic.md`, twice: A with the first half of the checklist, B with the second.
- Count A: 8 findings: 8 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 136,890 tokens, 3.3 minutes.
- Count B: 7 findings: 7 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 142,639 tokens, 3.3 minutes.
- Author: 8 notes, written before the first reply arrived. Findings 6 and 12 are the author's alone. One note was dropped as trivial: the check against the origin needs two outside hosts, not four.
- The briefs and the replies, word for word: `.ai-docs/reports/reviews/2026-12-23-design-open-fonts/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted: finding 1 | own trial, before the reply: the index of another repository was replaced; with the fix it was not | `held:` `.ai-docs/principles.md`, principle 6 |
| A2 | Accepted: finding 5 | rerun on the 18 styles of 1.403: one width each, equal to 1.408 | `bar:` the second line below |
| A3 | Accepted: finding 3 | rerun: the three files pass; with the fix, red | `bar:` the second line below |
| A4 | Accepted: finding 4 | rerun: the task is refused as internal | `bar:` the second line below |
| A5 | Accepted: finding 8 | the folder, listed; the images made again | `held:` `.ai-docs/README.md`, "Reports" |
| A6 | Accepted: finding 9 | rerun: the note is refused; with the fix it passes. `net/http/internal/sniff.go` of Go 1.27.5 | `work:` |
| A7 | Accepted: finding 2, with the clean tree and not the index | rerun: `ok`; `git status --porcelain` shows it | as B2 |
| A8 | Accepted: finding 2 | `/consegna`, "Into the checkout of the user" and "Report", read | as B3 |
| B1 | Accepted: finding 1 | as A1; the global ignore, own trial | as A1 |
| B2 | Accepted: finding 2 | rerun: the wrong font staged under a listed name passes | `bar:` the first line below: the test joined to the push reads the commit that is pushed |
| B3 | Accepted: finding 2 | rerun: `WRONG`, then exit 0 | `bar:` the first line below |
| B4 | Accepted: finding 3 | rerun: the page with a space passes; with the fix, red | as A3 |
| B5 | Accepted: finding 10 | rerun: 3.102 has two lines, the commit in the second | `work:` |
| B6 | Accepted: finding 5 | as A2 | as A2 |
| B7 | Accepted: finding 11 | the function of the prototype, read | `held:` `.ai-docs/principles.md`, principle 11 |

Two proposals, asked of the user on 2026-12-23. Both added:

| Where | The line | What it would have caught |
| --- | --- | --- |
| `.claude/skills/consegna/SKILL.md`, "Report" | "A door that opens at the push, such as a file of others in a public repository, has that test in the first block instead, after the commit and joined to the push by `&&`" | finding 2 |
| `.claude/skills/progetta/SKILL.md`, "Role and bar" | "Each command the report gives was run as it is written there; each claim of what a check sees, or that something is the only one, was tried with one case outside it." | findings 3, 4 and 5, and the false sentence of finding 1. The class came back: `.ai-docs/reports/reviews/2026-12-23-design-token-source.md`, finding 4 |

No case of `.ai-docs/evals/` for either: they test the two reviews, and this review caught both faults.

### Rebuttal

None: no finding was rejected.

## Sources

All read on 2026-12-23.

- The design, ADR 0033 and the change to the topic, at `64bb34f`; ADRs 0017, 0019, 0028, 0029, 0031 and 0032; the skills `/implementa` and `/consegna`; route C of the direction of the type language.
- The prototype of the design, copied: Go 1.27.5 through mise, the tests, and the strict lint of Go.
- `jpt/barlow`: the list of releases, the notes of 1.403 and 1.408, issues 34 and 37, the 18 TTF of `v1.403` at `63e5c860b95e`; 1.301 and 1.400 in Medium and SemiBold.
- The tags of `googlefonts/literata`; the 28 files at their origin, fetched again.
- Go 1.27.5, `net/http/internal/sniff.go`.
- Chromium with the kit of the type language, `apca-w3` 0.1.9 and `colorparsley` 0.1.8, for the two images.

Not verified:

- The block of finding 2 as a whole, with `task verify` and a real push: its parts were run apart, and its order in a toy repository.
- The second increment on top of the first: each was run alone.
- The rendering on Windows, on macOS and on paper, as in the design.
