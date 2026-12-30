<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The critique of the title of a result, from its data, 2026-12-30

Word for word, but for the paths of the machine.

## Brief

**The work.** The worktree you are in, folder `armorer/`: the last commit of the branch `worktree-title-from-the-data`, `7ce98715` (`git show 7ce98715`, `git diff 7ce98715~1 7ce98715`). Its message is not the final one. It is increment 2 of `.ai-docs/reports/designs/2026-12-29-result-title-from-the-data.md`, "Plan": nobody types the title of a result any more, the data puts it together, and `title` and `claims.most` leave the contract.

**The request, translated from the user's session:** "The title of a result put together by the data, in place of the list of forbidden words, so that a false sentence cannot be written. No free text beats a better sound. Two opposite titles without their conditions are the exact fault this work is for; what gives way is never the condition. The 13 titles carry the user's signature, so the table keeps the signed text beside the new one, word for word. `most` goes out with its check."

**The bar, file by file.** `.ai-docs/principles.md`, whole; `.claude/skills/revisiona/checklist.md`; ADR 0156, with 0103, 0118, 0152 and 0153; the docs of the paths: `.ai-docs/code/internal/result.md` with its parts, `.ai-docs/code/results.md` with its parts, `.ai-docs/topics/design/data/contract.md`; "A result as data" of `README.md`.

**The question.** Find what is wrong. Each finding with evidence that anyone can rerun. The fidelity of the docs too: read the doc of each path first, write what it says the change does, then find where the code does otherwise. Above all:
- What did the old checks see that no test sees now, beside typed titles? Cases were taken out of `refused.jsonl`, `taken.jsonl`, `found.jsonl`, `pieces.jsonl` and `verdicts.jsonl`, tests out of `text_test.go`, `agree_test.go`, `false_test.go`, `random_test.go`: find one that held something else too.
- What is printed: give the reader real and strange results, and find a title that is false, that cannot be read, or that differs from what the slide of the same result says.
- What in the docs, in `README.md`, in the schema or in a comment still speaks of a typed title, of its pair, or of `most`; and what the text says now that is not so.

**What is known already, and is no finding:** the 54 texts by hand of the register can still lie, and a person reads them in `results/generated/texts.md`; a result of two things with no `words` has its measure for a title; no program draws a page; rows 78 to 90 wait for the user; `source/faults.py` of `.ai-docs/reports/reviews/2026-12-29-implementation-title-from-the-data/` is there, and its report is not written yet.

**Rules of this machine.** Work in a copy of your own, made with `mktemp -d` inside `<scratch>`, and remove it at the end. Go is `mise exec -- which go`, asked from `armorer/`; it needs no network. Every run of tests, or of a program that may not end: `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 nice timeout 120 <command>`, one at a time. No long run: a minute or two each. Never open `../assets/`, nor write anywhere in the worktree, nor touch other worktrees. No WebFetch.

**The reply:** each finding with its gravity by the scale of the checklist, its evidence and how sure it is; then what you tried and found right. At most 900 words.

## Reply

- Given: the brief, commit `7ce98715`, the files of the bar. Not given: the user's own words (only a translation), the fault results. The brief's "known already" list was used as scope, not as a verdict. I read `refused.jsonl` as a parsed list of its removals, and long rows of the other data cut.
- Tools: Read, Bash, WebSearch, SubagentHandback. Only Bash was used. Trials ran in a scratch copy, now removed. The unit tests of `results`, `internal/result` and `cmd/generate` pass on the commit.

Paths are under `<repo>/armorer/`.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The title of a yes or a no is false on published results.** `Title()` falls back to the measure, and the measure of `answers` is often a statement. "Another IPv6 link-local address on another network" is the title where all three systems answered no. "False clock on the network refused" is printed where NixOS default did not refuse it. "Data that shrinks to a third, the program is not killed" is the title both with a swap disk (yes, yes) and without (NixOS: no). That is one title for two different outcomes, with no condition: close to the fault the user named. ADR 0156 ("it is true"), `contract.md:32` ("which claims nothing") and `words.md` ("A page with its measure for a title is true") are wrong here. The printed text is the same as before this commit, since `answers` never took a title. What is new is the claim that it is safe, and that nobody can now type a better one. These measures are also outside the table that a person is told to read. Fix: give this title its conditions and a form that does not assert, or decide it with the user. | blocking: it breaks a choice of the user and driver 1 | `internal/result/title.go:15`. I printed `Title()`, `things` and `conditions` for each of `publishedResults()` | reproduced | a rule that the measure of `answers` cannot be a statement, or the user accepting these titles |
| 2 | **The test of repeated titles skips the ones that repeat.** ADR 0156 says `TestPublishedResultsAreToldApart` "wants no title said twice". The test leaves out each title equal to its measure. Two are said twice: "RAM of the kernel tables" (with and without swap, 27.44 against 27.64 and 21.33 against 30.93) and the "not killed" one of finding 1. The design admits that measures of the memory share a label; the ADR, and row 5 of the report ("No title of a published result is said twice"), do not. | important: a false proof in an accepted ADR | `results/monados_test.go:93`, `if title != one.measure`. Counting the titles of `publishedResults()` gives 2 duplicates | reproduced | a count with no duplicate |
| 3 | **The general test's check for a phrase that denies can go blind, and nothing sees it now.** `deniedByHand` moved from `title_test.go` to `slide_test.go`. The deleted `TestAFalseTitleIsSeen` was the only test that showed it a denial. With `no\|not\|never` replaced by nonsense words, the old suite fails ("two is not [slower\|faster]: got \"\", want \"it denies its two words\""). The new suite is green, and stays green with the check switched off. `random.md` promises "A check that stops looking is seen too". The listed cases still hold the reader and the schema, so only the independent check is lost. Fix: one false phrase in `false_test.go`. | important: a test missing at its level | `results/slide_test.go:23` and `:51`; both changes run on the new tree, the first also on `7ce98715~1` | reproduced | a test that turns red with that regexp blinded |
| 4 | **`breaks()` has six rules, and two docs still say seven.** `random.md:45`: "breaks one of those seven rules", a few lines after "six of them". `unheld.md:73`: "past the seven of `breaks()`". | minor | the six cases of `breaks()` in `results/given_test.go` | verified | a seventh case |
| 5 | **`README.md` still speaks of the typed pair.** Line 602: "A bracket or a brace marks what the data fills", though no bracket is filled any more; the schema says the same at line 538. Line 640: "that a phrase turns its two words round", though a phrase has one `{word}`. The bullet on titles lists "any other result" without `answers`, pairs or a missing result, so finding 1 is not visible to who writes one. | minor | the lines cited | verified | a text whose brackets the reader fills |
| 6 | **"Nor do they name a thing" now opens its own bullet** in `README.md`, so "they" has lost its subject (`phrase` and the three of `words`). | minor | `README.md`, the bullet after "as \"scaffold\"" | verified | none |
| 7 | **Dead code:** the field `without` of `spot`, and its branch in `laid()`. Its only user was the "Most" case that was removed. | minor in effect, though principle 5 forbids it | `results/text_test.go:42`, `:282`; no `spot{…}` sets it | verified | a use |
| 8 | ADR 0156 says the general test "is shown five false ones"; `titleSlips()` has six. `results.md:140` says the test holds the "number" of the signed titles; it holds their texts. | minor | `results/false_test.go`, `results/agree_test.go` | verified | none |
| 9 | `results.md:30` still lists "each pair of a title with each unit" and "every kind, word and pair". The working tree already has the fix, uncommitted. | minor | `git diff 7ce98715 -- .ai-docs/code/results.md` | verified | the fix in the final commit |

- Runner-up: the typed title. For three things, outcomes and trends it said a result, where eight of the 13 signed titles are now labels. It could also say "measured only once". It still loses on driver 1: its closed list let false titles through.

Right as it is:
- Composed titles agree with the slide of the same result: same word, phrase and names. Tried: a rise, equal levels, a share, a huge difference, a comma in a name, one run, a missing result.
- No two composed titles of the published results are the same, and each has its conditions.
- Typed `title` in all five kinds, and `most`, are refused by name, with a case each.
- The 13 signed texts stand word for word in the data and again in the test.
- The trend cases that held another point beside `most` stay, without it. The removed `verdicts.jsonl` rows test `most` alone; the two ice rows remain.
- Which units are a time or a rate is still tried, now on a phrase.
- Blinding the general test's list of speed words passes before and after: not a loss of this commit.
- ADRs 0118 and 0152 point to 0156 for their lines on titles.
