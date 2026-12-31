<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of six names and of what a version promises, 2026-12-31

- Skill: `/revisiona`
- Commits: `feat(armorer): give six names the word for what they are for`, then `docs(armorer): say what a version promises`, on the branch `worktree-armorer-names-and-promise`, over the other work of the day.
- The fixes of the findings below ship in the same two commits, by order of the session `manager-sessioni-claude`, for the user.

Words used here. The *promise*: the section "What a version promises" of `README.md`. The *confirmed text*: choice 6 of `.ai-docs/reports/designs/2026-12-30-what-a-version-promises.md`, to which the user said yes on 2026-12-31. A *claim*: the big number of a result.

## Verdict

- **Ready with fixes, and the fixes are made here.** The six names are changed as asked, nothing seen changes, and the generator holds the three final names.
- **What failed was the promise.** It had words that the user never read, one of them false, and a test that let the list say more than they signed. It has the confirmed text now, and no other word.
- **Three sentences are missing from the confirmed text, and only the user can add them:** "To decide". The third must be settled before 1.0.0.
- Four findings of the critics are important and eighteen minor; none is blocking.
- Level: full, because a published token is renamed and a one-way door gets its text. First review of this work.

## Findings

1. **The promise does not say which version another meaning, a removal or another value asks for.** (`README.md`)
   - ADRs 0011 and 0099, the user's, say it: a removal or another meaning is a major version, another value of a style of the text a minor one, another colour a patch. Who has the package alone reads "a name changes only with a major version" and "everything else may change in any version".
   - Nobody is led to lean on a thing that is not so: the list says less than we do. So the text stays, and the sentence is a question: 1 of "To decide".
   - Important, verified. Critics A and B.
2. **What a claim asks of the box around it is a one-way door by ADR 0133, and the promise leaves it out.** (`README.md`; ADR 0170 said that 0133 leaves "nothing" open)
   - A later version could ask for another box, and each copied page would draw its claims at another size, with no error.
   - Fix: ADR 0170 says it. The sentence is a question: 2 of "To decide".
   - Important, verified; the breakage is inferred. Critic A.
3. **The list could say more than the user signed, or contradict itself, with every test green.** (`docs/promise_test.go`)
   - Four faults passed: `tokens/contrast.json` promised beside the shapes; a font file among the addresses; one more choice on a second line; an attribute and a choice said to be free.
   - Fix: `TestAVersionNamesOnEachSideWhatTheUserSigned` holds each name between backticks on both sides, as many times as it stands there. The four are red now.
   - Important, reproduced. Critic B.
4. **The section had words that the user never confirmed.** (`README.md`)
   - Three were ours: that any name may change before 1.0.0; that a page puts `armorer.paper` in order with its own layers, which is false, since a page writes its rules inside it; and what an old name gives in the files of the tokens.
   - Fix: all three are gone. The last one is a question: 3 of "To decide".
   - Minor. Critic A found the false one; the author found the others, by reading the section beside the confirmed text.
5. **A test stopped the program where it had to fail,** when `docs/web.md` had no layer to copy. It fails with the name now. Minor. Critic B, and the author.
6. **A right change went red:** the item of the choices on two lines. It is read whole now. Minor. Critic B.
7. **"Change only with a break" could be turned round unseen.** `TestTheReadmeNamesTheRolesThatCannotChangeTheirName` reads those words too. The other sentences of the promise are words, and `.ai-docs/code/tokens/unheld.md` names them. Minor. Critics A and B.
8. **`TestTheWebPageNamesTheFillWhoseLabelMissesOnPaper` compared a sentence.** It compares the property and its numbers now, and the doc of the tests names it. Minor. Critic B.
9. **The changelog did not say what became of the class and of the properties.** It says `type-name` and `--edge-gap` now. Minor. Critic B.
10. **`docs/program.md` sent a program to a font file by its name, and did not say that the name may change.** It says it. Minor. Critic B.
11. **ADR 0169 left out ADR 0132,** which has a rule for `data.row.height`. Added, in its line of the register too. Minor. Critics A and B.
12. **ADR 0170 had five faults:** 168 "steps" that are 168 primitives; "five" tests that were six; two ADRs that wait for the user, 0122 and 0125, not named; three names called final with no word on the break that the list allows; and no line on the sentence of the list that the exception of ADR 0135 would change. Fixed. Minor. Critics A and B.
13. **`.ai-docs/code/docs.md` said that a heading may change "until 1.0.0",** and the promise says in any version. Minor. Critic B.
14. **No way is written for a member of the views that changes its name.** `.ai-docs/code/tokens/old-names.md` counts it now among those not tried, and ADR 0170 has the risk. Minor, inferred. Critic B.
15. **The numbers of the first report could not be run again.** Its folder has the script now. Minor. Critic B.
16. **Two files that `README.md` sends a program to are on neither side of the list:** `fonts/fonts.json` and `tokens/extensions.schema.json`. So they may change in any version, as ADR 0170 says. The second waits for the user with ADR 0123. Minor. Critic A.
17. **`data.plot-small` says a size, and driver 2 of ADR 0105 refuses one.** So does its sibling `data.run-small`. The user chose the name; ADR 0169 says so now. Minor. The author, by a line that the checklist got today.

## Doors

- **The promise is one-way from 1.0.0,** and the user signs that version. Until then it is two-way, and so are the six names: no version is published.

## To decide

Each is a sentence for the promise, word for word. None is in `README.md`, by order of the session `manager-sessioni-claude`: the user was not there to read them. Recommended: yes to the three.

1. After the first paragraph: **"A name is taken away, or given another meaning, only with a major version too. A new name, or another value in a style of the text, comes with a minor version; any other value may change with a patch."** It is what ADRs 0011 and 0099 decided. Without it the promise says less than we do.
2. In the list: **"What a claim asks of the box around it: a `container-type`, and `.type-proof`."** It is what ADR 0133 calls one-way. Without it the promise says less than we do.
3. After the paragraph on the names that cannot have two: **"In the files of the tokens an old name gives the value alone. What a token has in `$extensions`, as the ink of a style, is at the new name."** ADR 0162 wanted the list to say it. **To decide before 1.0.0: from then on, without it the promise is too wide.** It says that an old name "works", and for who reads the files of the tokens an old style would have no ink. Today nothing is false: no version and no old name exist.

## Since the last review

- `.ai-docs/reports/reviews/2026-12-30-published-names.md`, findings 4, 5, 6, 8, 9 and 10: done, by the names that the user chose.

## Checks

- **`task check` of the whole repository, and `task test:unit` of `armorer/`:** green, on the two commits over the main of today, with all the other work of the day in it. The fifteen packages of Go, those that open the browser among them. Only the lines of this section and of the one of the other report were written after.
- **`lint:commits` on the whole history and the title of each commit:** green, and both are signed. The numbers of the ADRs, each once; `CLAUDE.md` and `AGENTS.md` alike.
- **The old names, searched again in all of `armorer/` but its reports and ADRs:** 173 lines in 41 files before, 13 in four after, all on purpose. Nine are in the changelog, two among the names that a test refuses, two are notes of history.
- **The first commit alone:** the tests of `docs/`, `tokens/` and `cmd/generate/` are green.
- **Left to the push and to CI:** the unit tests of the rest of the repository, and the locks.

## Independent critique

- Level: full, because a published token is renamed.
- Critic: `.claude/agents/critic.md`, twice, with an empty context: A with the first half of the checklist, B with the second half.
- Count A: 9 findings: 9 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 220,058 tokens, 3.2 minutes.
- Count B: 13 findings: 13 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 163,469 tokens, 3.5 minutes.
- The briefs and the replies, word for word: `.ai-docs/reports/reviews/2026-12-31-names-and-promise/critique.md`. No critic read the fixes, by the answer of the manager session. The author of the work wrote this review too, in one session.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1, B2 | Accepted, important: finding 1. The fix is a sentence for the user | ADRs 0011 and 0099, "Decision", beside the section | `held:` `.ai-docs/README.md`, "A decision changed": ADR 0170 named the line of ADR 0011, and did not ask what the list leaves unsaid of it |
| A2 | Accepted, important: finding 2. The fix is a sentence for the user | ADR 0133, "Consequences"; `100cqh` and `1lh` in the style sheet | `work:` ADR 0170 closed ADR 0133 from its names alone, and "Consequences" was not read beside the list |
| B1 | Accepted, important: finding 3 | the four faults: green before, red now | `held:` `.claude/skills/revisiona/checklist.md`, "A test that compares a text with the data goes both ways": the new test read one item of the list and not both sides |
| A3 | Accepted: finding 16 | both files are in "Foundations" of `README.md` | |
| A4 | Accepted: finding 4 | `docs/web.md` writes rules inside that layer | |
| A5, A7, A8, B8 | Accepted: finding 12 | ADRs 0122, 0125, 0135 and 0162, read | |
| A6, B4 | Accepted: finding 7 | "change in any version" planted: red now | |
| A9 | Accepted: findings 11 and 12 | 133, 22 and 13 values in the three files of the primitives | |
| B3, B5, B6, B7 | Accepted: findings 5, 6, 8 and 13 | the layer renamed in a copy: a failure with a name | |
| B9, B10, B11 | Accepted: findings 11, 9 and 10 | read | |
| B12, B13 | Accepted: findings 14 and 15 | the script, run again | |

### Rebuttal

None: no finding is rejected.

## Sources

Read or run on 2026-12-31:

- The two commits, their design and report; ADRs 0011, 0038, 0099, 0105, 0118, 0131 to 0133, 0135, 0150, 0161, 0162, 0169 and 0170; the principles and the checklist, with the lines that it got today; the docs of each path.
- Tools, as pinned: Go 1.27.5, Chrome Headless Shell 159.0.8154.112. Python 3, from the machine.

Not verified: the page of a product that takes the package, since none exists; the ways to keep two of an attribute, of a member or of an address.
