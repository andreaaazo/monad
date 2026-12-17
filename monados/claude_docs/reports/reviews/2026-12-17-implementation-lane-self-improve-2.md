<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of lane-self-improve, 2026-12-17

- Skill: /implementa
- Cost: $2.90 at list price, 10 min, 23 requests; claude-opus-5-5 requests 23, input 2964, cache writes 5 min 95895, cache writes 1 h 146291, cache reads 2273182, output 39005; first prefix 49559, peak context 170869.
- Commit of `HEAD`: `e07aa6a04a4e210bb6c381e64c1b3e1bf3a5d031`, branch
  `lane/self-improve`, with the uncommitted changes of the lane below this one. `landed`
  holds nothing its base lacks, so the lane was not refreshed.

## Agreed

- Findings 1 to 4 of `claude_docs/reports/reviews/2026-12-17-lane-self-improve-2.md`, two
  important and two minor, each with its fix; that report left nothing to decide.
- Level: normal, at effort `high`: a change of a skill and of `claude_docs/checks`, whose
  failure is silent ("The level of a run" of `claude_docs/critique.md`), as the
  coordinator named it.

## Points

Every point is done, and a two-way door: text and scripts in git. Each "red" is
`claude_docs/checks` in a fresh clone of the tree with that one piece taken out: exit 1,
with the cases named. Green is the same command in the working tree: nothing, exit 0.

| Point | What changed | Red without it |
| --- | --- | --- |
| 1 | `parse_items` keeps the N of each line `Count: N findings`, and `check_rows` fails when it differs from the rows read in the reply of that letter; a line with no N fails too; `Count M` is left out | the comparison taken out: four cases, a first table with no gravity, a number in bold, a critic A whose reply has no letter, a Count with no number. The exclusion of M taken out: two cases |
| 2 | `run_changed` keeps a fault whose line starts with a folder that holds a changed path | taken out: the planted `modules/zeta` is lost. Any folder named in the line instead: the planted `modules/zet` is kept, one too many |
| 3 | `critique_header_of` joins the continuation lines of an item, as `parse_items` does | taken out: the case of a line Plan that wraps before its count |
| 4 | the definition of `drop` in `/lead-coordina` holds its four uses | none: text |

- The case "a verdict on no finding" had an empty reply, so the new fault fired beside
  the one it tests: its reply now holds a minor finding of another number.
- Point 2 from end to end, in a clone: with a new `modules/zeta/default.nix`,
  `claude_docs/checks --changed` prints `modules/zeta: no doc in
  claude_docs/code/modules/`, exit 1.
- Point 1 on the real reports, its date lifted in a clone: three mismatches, the reports
  `implementation-cost-and-speed-of-the-skills` and its `-2` and `-3`, whose replies hold
  no table of the critic's shape. All are dated before the gate.
- Docs in line: `README.md`, `critique.md` and `skills/learning.md` of `claude_docs/`, and
  the drafts of ADRs 0111 and 0112, rewritten in place. No new ADR: no choice was made
  beyond the fixes agreed. `claude_docs/checks` has 2389 lines of 2800, `checks-cases` 690
  of 800.
- Lessons of the review applied, its rows 1, 2 and 3: each is a case above.

Seen, not agreed, not fixed, in the "Open points" of `claude_docs/skills/learning.md`: a
critic with a line Critic and no line Count; and the two findings of the critic below.

## Surface

None: nothing reaches a host.

## Rollout

None on a machine. The checks and the hook count in each lane once they are on its base;
the skill of the coordinator once it is on `main`.

## Tasks

- `task check`: "all checks passed!", exit 0. `task test:unit`: 95 of 95, exit 0. Both
  after the last change to the scripts; only Markdown changed after them.
- `task bash:check` of `tools/checks`, ShellCheck and shfmt on the whole repo: exit 0.
- Nothing of this is left to CI but the linters of the root, the same as above.

## Verified

- Verified: each row of "Points" and both findings of the critic, in clones; that
  `claude_docs/checks` prints nothing on the tree.
- Not verified: a real lane under the hook; a real mutation trial; a real coordinator on
  the definition of `drop`.

## Way back

Revert the change, or undo in the files of "Points" the lines its diff adds; nothing
outside git changes.

## Independent critique

- Level: normal, at effort `high`, because the change touches a skill and
  `claude_docs/checks`, whose failure is silent.
- Critic: `.claude/agents/critic.md`.
- Count: 2 findings: 2 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 98763
  tokens, 3 minutes, as its completion reports them.

### Brief

Find what is wrong. Each finding with evidence anyone can rerun.

The work: the uncommitted fixes of four findings in the git worktree /home/andreaaazo/Dev/monad/.claude/worktrees/self-improve (its folder monados/). The whole diff of this change, docs and ADRs included, is /home/andreaaazo/.claude/jobs/f9cb05d2/tmp/change.diff (about 270 lines); the state before of the files it touches is under /home/andreaaazo/.claude/jobs/f9cb05d2/tmp/before/; the state after is the worktree. Everything else uncommitted in the worktree was reviewed before and is not yours. No Nix code, no machine, no CI job: Claude's own checks, skills and docs of monados.

What was agreed: the section "Findings", 1 to 4, of claude_docs/reports/reviews/2026-12-17-lane-self-improve-2.md, each with its fix. Does the change do what was agreed, no less and no more?

The bar, read whole: claude_docs/principles.md; .claude/skills/revisiona/checklist.md, its "Scale of gravity" included; CLAUDE.md of monados. Then only the parts you need: claude_docs/README.md, claude_docs/critique.md, claude_docs/skills/learning.md, claude_docs/skills/coordinator.md, and ADRs 0111, 0112, 0114 and 0120 of claude_docs/decisions/.

Look first where a failure is silent: parse_report, parse_items, check_rows, check_critiques, critique_header_of and run_changed in claude_docs/checks; then the planted cases in claude_docs/checks-cases. Ask of each: does the fix hold on inputs its planted case does not hold, the real reports of claude_docs/reports/ included; was a check or a case lost or weakened; does it raise a false alarm on a truthful report written by the template of claude_docs/critique.md, or on a correct turn of a lane; which case fails when it is reverted.

Fidelity of the docs: for each path the change touched, read its doc before its code, write what the doc says the change does, then find where the code does otherwise. A doc that misleads the next session is a finding.

Settled by the user, not findings: one critic at the normal level; every item marked "Decided by: user" or "(the user decided)".

Rules: no WebFetch and no summary of the web; no long test, and do not run task check nor task test:unit; write nothing in the working tree nor in another worktree: each trial goes in a copy under a `mktemp -d`. One run of claude_docs/checks takes about 8 seconds. Be brief: at most the six findings that matter most, and stop after about six minutes.

Reply as your definition says: your tools first, then the table with its header `| # | Finding | Gravity | Evidence | Sure | Refuted by |`, the gravity one of blocking, important, minor, the most serious first, no unescaped pipe inside a cell; then the runner-up, what is right, and what you could not verify.

### Reply

- Given: the diff, the state before, the worktree, the four agreed findings and the bar. Not given: the author's verdict or any proof by the author. Nothing in the brief told me what to conclude.
- Tools: Read, Bash, WebSearch, Yield, SubagentHandback. I used only Bash and SubagentHandback.
- Result: the change does what findings 1 to 4 agreed, no less and no more. Nothing blocks. Both findings below are holes left beside the agreed fixes. Neither is a regression.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The mirror of finding 2 stays open: a lane that removes a slice with `git rm` ends its turn with the slice's docs left behind.** The faults start with the doc (`claude_docs/code/modules/keyboard.md: no slice`), not with the folder. One of them does name the folder, `modules/keyboard/`, but the fix matches only the start of the line. The doc-behind-code half is silent too, since `each_doc` takes its files from `git ls-files`, which a staged deletion leaves. `claude_docs/skills/learning.md` records only "a fault whose line names only its victim"; nothing there says that removing a slice passes. The landing, which runs the checks whole, still finds it. The agreed fix kept to the start of the line on purpose, so this needs an open point or a narrow rule for deleted paths, not a match on any folder named. | important: same class and same backstop as finding 2, which was rated important | `claude_docs/checks:1290` (`run_changed`) and the `ls-files` of `each_doc`. In a committed scratch copy: `git rm -rq modules/keyboard`, then `claude_docs/checks --changed` prints nothing, exit 0. `claude_docs/checks` prints three faults, exit 1: `keyboard.md: no slice`, `modules.md: keyboard has no slice`, `keyboard.md: names modules/keyboard/, which is missing`. With a plain `rm -r modules/audio`, `--changed` does block, through "changed, and its doc ... not". | reproduced | the same trial giving exit 1 from `--changed`, or a line of the docs that names this case |
| 2 | **In a mutation trial, a grave survivor can still vanish with no word, in both forms of finding 1.** `Count M` is left out of the comparison, so an important survivor numbered `**M1**`, or one in a table with no Gravity beside a table that has it, passes with no verdict. The exclusion was agreed, and `critique.md` states it, but the hole is not among the open points of `learning.md`, which name only a critic with no Count. ADR 0111 ("on a line Count whose findings are not the rows of its reply") and `claude_docs/README.md` ("equal ... to the rows of their replies") give the rule with no exception. The exclusion is also wider than it needs to be: the template writes `N findings ...; K killed`, and each killed mutant has a row, so N + K should equal the rows. Both planted M cases fit that (0+1=1, 1+1=2). | minor | `claude_docs/checks:1660`, `${letter} != M`. Two planted reports at full, with `- Count M: 1 finding: 0 accepted, 0 rejected, 0 to decide; 1 killed`, gave no fault on the survivor. Control: the same report with a bare `M1` gives "finding M1, important in its reply, has no row in the verdicts". | reproduced; that N + K fits every real trial is inferred | a fault printed on the `**M1**` report, or a truthful trial by the template where N + K differs from its rows |

- Runner-up, for the exclusion of M: the strongest case for leaving it out whole is that the one real line so far reads "8 mutants: 2 accepted ...; 6 killed", with no "N findings". A rule on N + K would ask for a stricter line than the trials have written. That report predates the gate, though, and the template now fixes the form. For `run_changed`, the strongest case for matching only the start of the line is the one the review gave: matching any folder named would catch every change under `claude_docs/code/modules/`. The case with `eta.md` guards that.

- Right as it is:
  - Finding 1, both forms: a bold number, and a table with no Gravity beside one that has it, now fail with a message that names the line Count.
  - Finding 2, end to end: a new `modules/zeta/default.nix` in a copy makes `--changed` print both `modules/zeta:` faults, exit 1.
  - Finding 3: the planted wrapped line Plan passes. Joining stops at a blank line, as in `parse_items`.
  - Finding 4: the definition of `drop` holds both new uses, and agrees with the start step and the close of a lane in the same `SKILL.md`. `coordinator.md` does not contradict it.
  - Each fix has a case that fails without it. Six mutants, all caught: the join removed, the folder match removed, the comparison removed, the exclusion of M removed, `no` read as 0, and the letter ignored.
  - No case is lost. "A verdict on no finding" changed its reply only so that the new fault does not fire beside the one it tests; it still tests its own.
  - No false alarm on truthful planted reports: a finding split into 1a and 1b, a Count that wraps after its number, and a second critic under `### Reply A` with rows numbered `1` and `A2`.
  - Real reports, with the date limit lifted in a copy: every mismatch is loud and dated before the gate. They are replies with no such table, critics with no letter, and one Count over two rounds. None would be a false alarm on a report written by today's template.
  - `claude_docs/checks` on a copy of the worktree: no output, exit 0, about 8 seconds.

- Could not verify:
  - That Claude Code loads the hook `lane-stop` in a real lane. I ran only the command it calls.
  - That real mutation trials will follow the template's count line: none has run under this gate.
  - I did not read the whole bar. Of `checklist.md` I read from inside "Scale of gravity" to the end, not its first 60 lines. Long lines of `principles.md` were cut at 400 characters. Of `claude_docs/README.md` and ADRs 0111, 0112 and 0114 I read only the changed or matching lines, and ADR 0120 only where other docs cite it.
  - As told, I did not run `task check` or `task test:unit`.

All trials ran in a `mktemp -d`, now deleted. I wrote nothing in the working tree.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted | rerun in a clone whose index drops `modules/keyboard/`: `--changed` prints nothing, exit 0; the whole checks print three faults, exit 1. Outside what was agreed, "only that path": an open point of `claude_docs/skills/learning.md` with its reason, and a line in the Critique of ADR 0112 | check: `--changed` on a slice removed with `git rm` |
| 2 | Accepted | rerun with two planted cases: `**M1**` left out gives nothing, a bare `M1` gives "has no row in the verdicts". The exclusion was agreed, so it stays: an open point of `claude_docs/skills/learning.md`; ADR 0111 and `claude_docs/README.md` now name the exception | check: N plus the killed mutants against the rows of a trial |

### Rebuttal

None: no finding was rejected.

## Sources

- The repo on `e07aa6a` with the changes of the lane, read on 2026-12-17: the review
  named above and the implementation before it; `claude_docs/principles.md`, the
  checklist of `/revisiona`, `claude_docs/critique.md`, `README.md` and
  `skills/learning.md` of `claude_docs/`, ADRs 0111, 0112, 0114 and 0120,
  `claude_docs/checks`, `claude_docs/checks-cases` and `/lead-coordina`.
- The trials, in clones under the job folder of this session, on 2026-12-17.
