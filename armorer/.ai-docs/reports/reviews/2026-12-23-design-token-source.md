<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of design-token-source, 2026-12-23

- Skill: /revisiona
- Commit: `98b3c4e` in the worktree `.claude/worktrees/colour-token-source`; the default branch read at `031a006`.
- Reviews: `.ai-docs/reports/designs/2026-12-23-token-source.md`, with the change of the same commit to `.ai-docs/topics/design.md`.

## Verdict

- **Ready with fixes.** No finding is blocking. Eight are important, each with its fix and the check that proves it.
- The mechanism is sound: the values, the sizes, the hashes and the refusals were reproduced by three readers. What is weak is what guards the names, the brand colours and the words after the first merge.
- Level: full, as the design it reads: a published token interface is added, and there is a one-way door. This is the first review of the work.

## Findings

Gravity by the "Scale of gravity" of the checklist. A role is a token that says what a colour is for; a primitive holds the colour. "The exact map" is the design's literal table of every token. "The trial" is the author's scratch copy; each fault below was seeded in a copy of it, and "green" means that every unit test and `generate:check` pass.

Where each one is fixed:

| Work | Findings |
| --- | --- |
| Pull request 1, the mechanism | 9, 14 |
| Pull request 2, the data | 1 to 8, 10, 12, 13, 15 |
| Pull request 3, the official schemas | 11 |
| None: a remark on the report | 16 |

1. **Nothing holds the rule on the brand colours any more** ("Tests", "Dropped from design -2").
   - The user decided that a brand colour is aliased only where its card names the use (ADR 0010, `.ai-docs/topics/colour.md`). Design -2 had a test for it. This design drops it because "the exact map already says it", and also removes the sentences that said it from the descriptions.
   - The map changes together with a new role. A role `color.text.link` on Signal Violet, with its row and its changelog line, is green.
   - Fix: the test comes back as a literal of its own, on the six views: Signal Violet serves `color.mark.node`; Flux Blue `color.border.structure`; Void Black `color.surface.page` and `color.mark.ring`; Paper White and Resonance Ember nothing. Not left to `constraints.json` of increment 4: roles could enter before it.
   - Check: the same fault fails that test. Tried.
   - Important. Reproduced. Found by the author of the review.

2. **The changelog test looks one way only** (Choice 6).
   - It asks that each role is in the changelog, never that each name in the changelog still exists. A role removed from the themes and from the map is green. So is a rename that adds the new name and leaves the old one under "Added".
   - "No test can tell" a removed role is false. "The six points" 2 of `.ai-docs/reports/designs/2026-12-21-dtcg-mechanism.md` already said that a test can compare names.
   - Fix: each `color.` name of the changelog is a role, or stands under "Removed". A rename is then written as a removal and an addition; `.ai-docs/code/tokens.md` says so. A line edited in place, which erases the old name, stays for the review.
   - G5 says "no name enters", but a primitive may: it becomes "no role enters or leaves".
   - Check: both faults fail the test. Tried.
   - Important. Reproduced. Found by critics A and B.

3. **The grammar test takes a hue word as a role** ("Tests").
   - ADR 0009: "a name never holds a hue word". The expression accepts any lowercase word after six of the eight categories, so `color.text.violet` passes. The refused example `color.hue.violet` fails only because `hue` is no category.
   - Fix: a second test refuses a colour word in any part of a role, with `color.text.violet` among the refused names. Not a closed list of roles in the expression: it would be a second copy of the map, edited with it.
   - A colour word missing from that list stays for the review.
   - Check: the renamed role fails it. Tried.
   - Important for critic A, minor for critic B. Reproduced. Found by critics A and B.

4. **The meaning of a role can be reversed in silence, and the design says otherwise** ("No test holds the three others").
   - In the dark file, "never violet" became "always violet": green. So did the description of `context`, "Brand is light".
   - The trial's change named "role description deleted" did not delete one: it turned the token into a group. So the count of 41 hides that the words of roles and contexts were never tried.
   - Fix: a test that each role has the same description in light and in dark, which holds on the signed files, so an edit to one theme fails. The words that no test holds are named whole in `.ai-docs/code/tokens.md`: a role changed in both themes, the Brand overrides, the sets and the modifiers, the primitives.
   - Not a literal or a digest of each text: it would only repeat what the diff already shows.
   - Check: the edit to one theme fails it. Tried; the edit to both stays green, as said.
   - Important. Reproduced. Found by critic B.

5. **A modifier or a set can lose its description** (G4, "Tests").
   - With every description of the sets and the modifiers deleted, everything is green. Principle 3 asks that a check fails, and ADR 0025 asks that `theme` names its fallback.
   - Fix: a test reads the resolver document as JSON and asks a description of each set and each modifier, and the word `light` in the one of `theme`.
   - Check: the deletion fails it, and so does "then dark" in place of "then light". Tried.
   - Important. Reproduced. Found by the author.

6. **The test against measures does not read the groups** (Choice 7).
   - The design writes a description for the chromatic group. "Each at 28% of the maximum" there is green: the reader gives tokens, not groups.
   - Fix: the test walks every description of `primitive.tokens.json` as JSON. A measure in words ("a quarter of the maximum chroma") has no digit, and stays for the review; the doc says so.
   - Check: the fault fails it. Tried.
   - Important. Reproduced. Found by critic B.

7. **A line that ADR 0024 asks for is missing** (Choice 6, Plan 2).
   - Its "Consequences": "The descriptions of the primitives lose their measures, with a line in the changelog." The design moves the cleaning here and names no such line.
   - Fix: the first entry says it, as "their descriptions say the intent, never a measure". Not left out as moot: an ADR in force would then need another ADR to change that line.
   - Check: `/revisiona` of the change; no test.
   - Important. Verified. Found by critics A and B.

8. **Choice 7 goes past the answer of the user.**
   - The question said that the five brand descriptions lose only their derived sentence. The design also removes "(Figma, Color Specification)" from Signal Violet, and files it under that answer.
   - Asked of the user: remove it, or leave it? Recommendation: remove it, since the origin of a token goes to the generated provenance (ADR 0024). Answer, on 2026-12-23: remove it.
   - Settled: the text of Choice 7 stands.
   - Important. Verified. Found by the author.

9. **`dtcg.Write` writes black for an alias, and keeps the last of two equal paths, with no word** (Choice 4).
   - An alias read alone has colour 0, 0, 0. Choice 2 refuses it as an end for that reason, and `Write` does not (principle 11).
   - No caller gives it either today, so it is minor.
   - Fix: `Write` refuses both by name, with a test for each.
   - Check: tried; both are refused, and the generated file does not change.
   - Minor. Reproduced. Found by critic B and the author, who had judged it important.

10. **The plan forgets five lines of docs.**
    - "Commands" of `CLAUDE.md` and `AGENTS.md`: the row "the docs" says "none", and `/implementa` runs it after a change to what is generated; the row "the fast checks" does not name the generated tokens.
    - Three that design -2 had planned: the rule of the changelog in `.ai-docs/code/tokens.md`; the "Version" line of `.ai-docs/topics/design.md`, which names the file; the changelog in `README.md`.
    - Fix: they join pull request 2.
    - Check: `/revisiona`, by the fidelity of the docs.
    - Minor. Verified. Found by critic A and the author.

11. **The one-way door can ship alone** (Choice 8).
    - Without the two schemas and their tests, the data is green. They are 3,842 of the 6,004 lines, and the only thing a revert cannot undo. The checklist says that two such steps are split, and the design does not weigh it.
    - Fix: a third pull request, `test(armorer): validate the tokens with the official schemas`, with the schemas, their two tests, their licence, the pattern that keeps Biome out of them, and `.ai-docs/sources.md`. The test that every token file on disk is known stays in the second.
    - Cost: for one pull request the files are read by our reader alone, which the official suite already proves (ADR 0023).
    - Minor. Reproduced. Found by critic A.

12. **The place of the generated file in the resolver document is not argued.**
    - The design makes it the second source of the set `primitive`. ADR 0024 says that the document "lists the generated set", which reads as a set of its own.
    - Fix: keep it, and write the reason in `.ai-docs/code/tokens.md`: a set of its own would add an entry to the order and change no colour, since a token in two sets is refused either way.
    - Minor. Verified. Found by the author.

13. **The name of the task is not argued** (Choice 4).
    - The other modules name this pair `docs` and `docs:check`, and `.ai-docs/code/scripts.md` says that the names here are theirs.
    - Fix: keep `generate`, since tokens are not documentation, and say it in `.ai-docs/code/scripts.md`, with why the root has no such task: the root has only names that every module can share, and its `check` already runs the comparison.
    - Minor. Verified. Found by critic A.

14. **"RFC 8785 fixes the form" says too much** (Choice 4, Pre-mortem 2).
    - It fixes the order of the members, the text and the numbers. Its form has no white space: the indent comes from the encoder of Go.
    - What is left: an update of Go could move the indent. `generate:check` would then fail on that pull request, and the task repairs it.
    - Fix: the doc comment of `Write` and `.ai-docs/code/internal/dtcg.md` claim only that.
    - Minor. Verified in `go doc`; that the indent could move is inferred. Found by critic A.

15. **G2 claims more than its check does.**
    - Paper's chroma changed by 0.000001 leaves `generate:check` green, because the steps are rounded. The exact map fails.
    - Fix: `.ai-docs/code/tokens.md` says that the check holds the steps, and the map the ends.
    - Minor. Reproduced. Found by critic B.

16. **Choices 2 and 8 have no Risk,** which "An argued choice" of `.ai-docs/README.md` asks for.
    - Finding 11 answers for the second. For the first, the risk is a package that grows with each rule; ADR 0024 names what would ask for a second one.
    - Minor. Verified. Found by the author. Nothing to change in the code.

Right as it is, tried and not broken:

- The signed values, the roles in the six views and the defaults.
- The generator never reads its own output.
- Both hashes, and the licence, as the origin gives them today.
- Keep a Changelog 1.1.0.
- The first pull request alone is green, with 502 lines.
- The runner-up of both critics, a Go test in place of the script, loses on principle 14, as the design says.

## Doors

- **One-way: the two official schemas in a public repository.** Approved twice by the user (ADR 0023). Its plan, its test and its backup are stated, and hold. With finding 11 it ships alone.
- Every other change is two-way: 0.x, no reader, no release (ADRs 0011, 0012).

## Since the last review

This design had none. The findings that `.ai-docs/reports/reviews/2026-12-21-design-colour-token-source-and-resolver.md` left to this increment:

| # | State |
| --- | --- |
| 1, the changelog | in part: finding 2 |
| 3, 10, 12, 16, 17, 18, 21, 23, 25, 26 | answered |
| 11, the grammar | in part: finding 3 |
| 19, the origin of the schemas | answered |

Since the design, the default branch moved by two commits. One removed the old logo and brand book, and changed the introduction of `README.md` and a block of `../REUSE.toml`. The plan still holds: the sentence it changes and the block it extends are there.

## Checks

Not applicable: no code changed.

## Independent critique

- Level: full, because the design adds a published token interface and holds a one-way door.
- Critic: `.claude/agents/critic.md`, twice: A with the first half of the checklist, B with the second.
- Count A: 8 findings: 8 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 142,534 tokens, 2.8 minutes.
- Count B: 7 findings: 7 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 167,693 tokens, 2.7 minutes.
- Author: 7 notes, written before the first reply arrived. Findings 1, 5, 8, 12 and 16 are the author's alone.
- The briefs and the replies, word for word: `.ai-docs/reports/reviews/2026-12-23-design-token-source/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted: finding 2 | rerun with `color.text.violet`: green; with the second direction, red | `held:` `.ai-docs/reports/designs/2026-12-21-dtcg-mechanism.md`, "The six points", 2 |
| A2 | Accepted: finding 3 | the same run; ADR 0009, read | `held:` `.claude/skills/revisiona/checklist.md`, "Tests": "a value just past its edge". The third review with this class: next rung, the second line below |
| A3 | Accepted: finding 7 | ADR 0024, "Consequences", read | `bar:` the first line below |
| A4 | Accepted: finding 10 | `CLAUDE.md`, "Commands"; `/implementa`, "Write and prove" | `work:` |
| A5 | Accepted: finding 11 | rerun without the schemas and their tests: green | `held:` the checklist, "One change, one increment" |
| A6 | Accepted: finding 13; the name stays | the `Taskfile.yml` of monados and of the maps, read | `work:` |
| A7 | Accepted: finding 14 | `go doc encoding/json/jsontext.Value.Canonicalize` | `work:` |
| A8 | Accepted: finding 10 | design -2, Plan 2, read | `bar:` the first line below |
| B1 | Accepted: finding 4 | rerun: green in one theme and in both; with the fix, red in one | `held:` `.claude/skills/progetta/SKILL.md`, "one that no test holds is said in the report" |
| B2 | Accepted: finding 2 | rerun: green; with the fix, red | as A1 |
| B3 | Accepted: finding 6 | rerun: green; with the fix, red for the group, green in words | as B1 |
| B4 | Accepted: finding 7 | as A3 | as A3 |
| B5 | Accepted: finding 3 | rerun with `color.mark.violet`: green | as A2 |
| B6 | Accepted: finding 9 | own trial, before the reply | `held:` `.ai-docs/principles.md`, principle 11 |
| B7 | Accepted: finding 15 | rerun: the check is green, the map is red | `work:` |

Two proposals, asked of the user on 2026-12-23. Both added to `.claude/skills/progetta/SKILL.md`:

| Where | The line | What it would have caught |
| --- | --- | --- |
| "Role and bar" | "A design that replaces an earlier one keeps each check and each doc change of it, and each consequence of its ADRs, or names what it drops; for a dropped check, it seeds the fault that check caught and names the test that now fails." | findings 1, 7 and 10. Finding 1 is the second of its class: `.ai-docs/reports/reviews/2026-12-22-design-dtcg-mechanism.md`, finding 4 |
| "Give its tests" | "Each example a test refuses differs from an accepted one in one part alone." | finding 3 |

No case of `.ai-docs/evals/` for either: they test the two reviews, and this review caught both faults.

### Rebuttal

None: no finding was rejected.

## Sources

All read on 2026-12-23.

- The design, the engine, design -2 and its review, the design of the mechanism, at `98b3c4e`; ADRs 0009, 0010, 0011, 0013, 0023, 0024 and 0025.
- `origin/main` at `031a006`: `README.md`, `../REUSE.toml`, `../CONTRIBUTING.md`.
- The trial of the design, copied: Go 1.27.5 through mise, `scripts/generate --check`. 15 faults were run on it, with and without the fixes above.
- By the critics, at their origin: the two schemas and `LICENSE.md` of DTCG at `882ebd6716ab`, `config.rb` of Keep a Changelog, the tags of `google/jsonschema-go`.

Not verified:

- The three pull requests as such: only the first was run alone; the second was run without the schemas, and with none of the changes to the docs.
- The strict lint on the tests that the fixes add: they ran, but were not linted.
- That the encoder of Go keeps its indent from one version to the next.
