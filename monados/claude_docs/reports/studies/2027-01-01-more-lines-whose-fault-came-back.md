<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# More lines of the skills whose fault came back, 2027-01-01

- Skill: none; the session `manager-monados` asked for it.
- Commit read: `748e6f5d`.

## Summary

- The manager had said yes to 40 lines since 2026-12-31, by the delegation of ADR 0218. They were measured as the user had
  measured those before: a line goes in once its fault came back in two works, read at their source.
- 24 have two cases: 23 are written, and one is a case to seed. Two with one case are written by the manager's word, so 25 lines
  in 22 places. Two were said already, one is dropped, 11 wait.
- Two came after the critique, with two cases each: who takes a package away (41) lengthens a line of the checklist, and a day with
  the gate off (42) is one of `/manager-gestisci`, which a second critic read.
- Nine came in the evening, by the manager's word (44 to 52): one has two cases, eight have one. Six are written word for word,
  47 and 51 as the third critic asked, and 52 joins a line that was there. So 36 lines are written, of 52. A third critic read them.
- Each line with its cases, and each that waits: `source/2027-01-01-more-lines-whose-fault-came-back/lines.md`.

## How a line was judged

- As in `2026-12-31-lines-whose-fault-came-back.md`. A pull request still open counts as a source, and is marked.
- A case that only its cure shows, or whose class a reader infers, does not count: its line waits.
- No line that was in a bar is taken out or made weaker: that is the user's alone (`claude_docs/skills/learning.md`).

## What was joined

| Lines | Where | What is lost |
| --- | --- | --- |
| a restored copy undoes a revocation (2); a revocation is tried with who has not heard (15) | the checklist, "Security", one line | nothing |
| what another wrote is hostile until a yes (32); a value of one stops no work of another (38) | the same, one line | nothing |
| a fact that more kinds share (37) | the line on the kind of machine | nothing |
| a line to type is typed by a test (23) | `/implementa`, the line on a step run around the code | nothing |
| the parts left out of a check (21); the linters and the tests of the whole tree (40) | `/implementa`, the line that runs the checks | "why each may stay out": the checks stay due whole |
| a sentence that promises a state (52) | the checklist, "State and data", the line that was there on saved data | nothing: "is saved" and the failed write stay in it |
| a read whose failure stopped the run is a check (7) | the checklist, the line on a check that is moved | nothing |

- Two were widened to hold both of their cases: what a unit gives (22) names what it may write too, and what a machine still asks of the
  network (1) names a pinned source beside an address.

## The weight

| File | Words before | Words after |
| --- | --- | --- |
| the checklist | 2998 | 3588 |
| `/implementa` | 1822 | 2054 |
| `/progetta` | 2644 | 2699 |
| `/perf-analizza` | 3151 | 3191 |

- No file has a budget of words for these. The checklist is at 299 lines of 300: its table
  of the two halves has two rows in place of nine, with the same sections.

## What is not proved

- No line was seen to catch its fault: `/revisiona eval` has no case yet. The cases of each line are its seeds.
- A line holds only where somebody asks for it: on 2027-01-01 #664 and #713 each broke an installation that a test in a machine shows,
  `/implementa` had the line on such tests, and the merge, with the `Gate` off, did not ask for them.
- Many cases are of `modules/folder/`, written in two days: of a revocation (2, 15), of what root hands over (19), of what others
  write (32, 38). A line may say more of that part than of software.

## To decide

- The 12 lines with one case, the manager session, on the user's delegation: (7) and (24) go in, (12) is said already, the others wait.
  After its critique, (9) and (36) wait too.
- The nine of the evening (44 to 52), the manager session too, on the same delegation.

## Independent critique

- Level: normal, because it changes the skills, whose failure is silent.
- Critic: `.claude/agents/critic.md`.
- Count: 7 findings: 6 accepted, 1 rejected, 0 to decide; 1 withdrawn after the rebuttal. Cost: 187109 tokens, 3 minutes.

### Brief

You are the independent critic of a change to the skills of the project monados, docs of Claude alone. The work: the last commit of the branch `docs/lines-of-the-skills`, `git show docs/lines-of-the-skills` in the git worktree `<repo>` (project folder `monados/`). Change nothing in it. You are given no opinion of its author.

The request, as its giver wrote it: "write the lines for the skills that were approved since 2026-12-31 [...]. Three duties: a line that says what another already says is joined with it, and you tell me which; a line too narrow to ever fire again is proposed to me as dropped, with why; no file goes past its words. The seed cases named there go in the set of /revisiona's evals." Then, on the questions of the author: "Two cases of each line in different works, read at their source; of those with one case, the list with the case and I say. No line of a bar goes out; what is past the words stays out of the new ones. No ADR 0277: 0218 says it. (17) is there, (27) dropped." The approved lines, numbered: `<home>/.local/state/monad/skills-lines.md`.

Read first, whole: `CLAUDE.md`; the four skills that the change touches, as they stand after it (`.claude/skills/revisiona/checklist.md`, `implementa/SKILL.md`, `progetta/SKILL.md`, `perf-analizza/SKILL.md`); `claude_docs/skills.md` and `claude_docs/skills/learning.md`; `claude_docs/README.md` ("Writing", "Limits", "Reports"); the ADR 0218; the report of 2026-12-31, `claude_docs/reports/studies/2026-12-31-lines-whose-fault-came-back.md`, which set the measure. The bar: those, `claude_docs/principles.md` and the "Scale of gravity" of the checklist.

The question: find what is wrong. Each finding with evidence anyone can rerun. In particular:
- Fidelity of the table `source/2027-01-01-more-lines-whose-fault-came-back/lines.md`: open at least twelve rows of "Written" of your choice and the ones you doubt most, at the source they cite (the reports, the ADRs, `git show`, `mise exec -- gh pr view <n>`, reading only), and say where a case does not show the fault of its line, where the two are one work, or where a wide wording joins two classes. Say too where a line that waits has a second case that the author missed.
- Each line as written: ambiguous, false, impossible to follow, contradicted by another line of the same skill or of `CLAUDE.md`, or already said there; what a join or a wider wording lost or changed against the approved text; whether it is in the place that reaches who needs it.
- Anything taken out or made weaker in a bar that was there before.
- What the report and `claude_docs/skills.md` say against what the diff does: counts, words, budgets, the rows of "Escapes".

Write nothing in the worktree, run no build and no test, and never touch ~/.ssh, ~/.config or ~/.cache. Reply as your definition says, in at most 400 words.

### Reply

- Given: the commit, the request, the approved lines, the bar. Not given: the sessions where the lines arose, or any trial. No verdict of the author reached me.
- Tools: Read, Bash, WebSearch (unused), SubagentHandback.

No finding is blocking. Over 400 words, so that no important finding is dropped.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | Line 9 ("proves who made it fail") has one case. Its second, #611, is benchmarks green with nothing measured: the class of line 29, which cites the same PR as its first case. | important | `lines.md` rows 9 and 29; `gh pr view 611`: "A probe that breaks reads as a gain: no busy program and a silent false clock both passed" | verified | another work where a failure came from the wrong cause |
| 2 | Line 36 has one case, and its PR is still open (#708). The other is a trap already handled: the doc notes the driver's 300 s, and the same commit sets 90 back. By the report's own rule, a case that only its cure shows does not count. | important | `code/modules/boot/wide.md:44`; `git show dcb9eca3`, `DefaultDeviceTimeoutSec = lib.mkForce 90` | verified | a test that was green because of the 300 s |
| 3 | Line 26 has one case. The fault of #590 was a link that stopped every exchange. "Takes it from them" appears there only as the guard of its cure. Line 10 waits for exactly that reason. | important | `gh pr view 590`: a link "in the place of a file of the other devices, still stops the folder"; `folder/program.md:31` | verified on PR and doc; its branch history not read | a version of #590 that deleted the file |
| 4 | The new `/implementa` sentence allows "a run of some parts", where the bar asked for the fast checks and the unit tests, whole. That loosens a gate, which is the user's alone, while the report says nothing is weaker. The colon also makes "the linter is at 0" read as a reason to leave a part out. | important | `implementa/SKILL.md`, last bullet of "Write and prove"; `learning.md`, "What Claude applies alone" | wording verified, effect inferred | wording that keeps the whole run due before handover |
| 5 | Row 21/40 says "a new file broke four tests". Two of the four came from #687, which adds no file, so the clause "a file new or moved" misses them. #711 and #715 are also one work's fault, #685. | important | `git show --stat 54334b739` (three files edited); bodies of #711 and #715 | verified | a file added by #687 |
| 6 | "What is lost: nothing" is incomplete: line 9 lost "a blip passes it too", and no row says so. | minor | `skills-lines.md` (9) against the checklist | verified | none |
| 7 | The `/progetta` row of "Escapes" still says "a line proposed", though this commit writes that line. `0f203388d` updated such rows. | minor | `skills.md:114` | verified | none |

One minor finding dropped: row 14 pairs a design with the PR that implements it, where #556 names a leftover limit.

- **Fix for 1 to 3:** move 9, 26 and 36 to "Waiting", or ask the manager session. The counts become 22 written and 15 waiting.
- **Fix for 4 and 5:** "Run both whole. A part run alone before that proves only itself: name what it left out." This also covers an edited file.

- **Runner-up:** keep 9, 26 and 36, since each is short, general and has one real case or hazard. It loses to the giver's explicit rule: two cases, and of those with one, "the list with the case and I say".

**Right as it is**
- **Cases that hold at their source:** rows 2/15, 3, 4, 5, 8, 19, 22, 23, 29, 30, 33, 35, 37 and 39. For 33, the devops critique, 6, confirms the gates stood on 17 December.
- **Row 21 alone:** #649 and B2 of the disk cut are two works.
- **Waiting lines:** I searched for second cases of 24 and 34 and found none; the others I did not search.
- **Counts:** 25 written in 22 places, one seed, one already there, one dropped and 12 waiting make 40.
- **Words:** the eight counts of "The weight" match `wc -w`; `skills.md` is at exactly 1600, the report at 549, the checklist at 299 lines.
- **Escapes:** `/devops-implementa` from 1 to 3 matches #670 and #688, both reds left by #663.
- **Old lines:** the diff deletes none from a bar; finding 4 is the only loosening I found.
- **Places:** each checklist line sits in a section its critic reads; (17) is there word for word.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: (9) waits | #611, read again: its class is that of (29) | `work:` a case taken for two |
| 2 | Accepted: (36) waits | `dcb9eca3` sets the 90 s back in the commit that names them | `work:` the same |
| 3 | Rejected | `924fdc482` and its parent, on the branch of #590: `Left` left out a link in the place of a file that the others have | |
| 4 | Accepted: both stay due whole, and a part proves only itself | the last line of "Write and prove" | `held:` `claude_docs/skills/learning.md`, a gate is not made weaker |
| 5 | Accepted: the row names three tests and #685 alone | #711 and #715 | `work:` a count |
| 6 | Accepted by the first: (9) is not written | | |
| 7 | Accepted: the row says "a line" | `claude_docs/skills.md` | |

### Rebuttal

Finding 3 is withdrawn: line 26 stays. I read `924fdc482` and its parent. In the parent, `Left()` left out every link into `/nix/store/` without looking at what the others hold; the commit adds that look and says why: "left out, it would take that from them". The fault was in code, not only in its cure. I read the test but did not run it.

Cite `924fdc482` in row 26, since #590's body shows only the guard. With 9 and 36 moved: 23 written, 14 waiting.

### The second critique, of line 42

- Level: normal. Critic: the same agent, started apart.
- Count: 5 findings: 5 accepted, 0 rejected, 0 to decide. Cost: 90253 tokens, 2 minutes.
- The line was written again on 1 to 5, and the manager session said yes to the new words.

| # | Finding, shortened | Gravity | What changed |
| --- | --- | --- | --- |
| 1 | the merge turned on at the opening enters at once: #551, in 22 seconds | important | no merge is turned on while the gate is off |
| 2 | one run of the default branch tries neither the ISO nor the benchmarks | important | what runs only after a merge is run once, by name |
| 3 | "nothing enters until it ends" goes against ADR 0190 | important | taken out |
| 4 | nobody is said to take the gate off or put it back | important | the user's yes, and this session |
| 5 | the lockfiles, the commits and the title are left out | minor | "every job that the gate needs" |

- The list of CI holds what the two cases needed (trial, by the derivations that `tests/changed.nix` compares): #664 and #713 each
  change `installer-workstation` and `installer-server`, and #713 leaves `home` and `desktop` as they were.

### The third critique, of lines 44 to 52

- Level: normal. Critic: the same agent, started apart.
- Count: 7 findings: 6 accepted, 1 rejected, 0 to decide. Cost: 104794 tokens, 2 minutes.

| # | Finding, shortened | Gravity | Verdict |
| --- | --- | --- | --- |
| 1 | ten runs of a test in a machine cannot be done where only CI runs such tests | important | accepted: where this machine is not given, the handover names the runs |
| 2 | "two works joined" reaches who has one work, not `/manager-gestisci`, which has both | important | accepted: that part is in `/manager-gestisci`, "Deliver" |
| 3 | 51 has one case for each of its parts, not two | minor | accepted |
| 4 | 52 is not word for word | minor | accepted |
| 5 | who approved the nine is not said | minor | accepted |
| 6 | 45 and 46 show a guard or a precaution, not a fault | minor | accepted: each row says so |
| 7 | `flake:check` is no name of "Commands" | minor | rejected: it is a task of `Taskfile.yml`, and the fast checks run it |

## Sources

- The reports, ADRs, commits and pull requests that the table names, read on 2027-01-01 with git and `gh` 2.108.0.
- Not verified: no trial was run again.
