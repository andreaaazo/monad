<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The critique of the implementation of structure-of-the-code-2b, 2026-12-30

Word for word, but for the paths of the machine.

## Brief

You are the independent critic of one change of Armorer, the design system in `armorer/` of the repository at <repo>.

Read first, in this order: `armorer/CLAUDE.md`; the bar: `armorer/.ai-docs/principles.md`, `armorer/.claude/skills/revisiona/checklist.md`, and the ADRs in force that the change touches, `armorer/.ai-docs/decisions/0035-*.md` and `0141-*.md`.

The work, not committed yet: `git diff HEAD` from the root of the worktree: `armorer/tokens/views_test.go`, `armorer/docs/docs_test.go`, `armorer/.ai-docs/code/docs.md`, `armorer/.ai-docs/code/tokens/tests.md`. What was agreed is proposal 2b of `armorer/.ai-docs/reports/plans/2026-12-30-structure-of-the-code.md`, "2b": two double tests go, and most of a third, which a test of `docs/` nearly repeats once it reads `README.md` too. The plan names three faults that are given up.

The question: "Find what is wrong. Each finding with evidence anyone can rerun." The fidelity of its docs too: read `armorer/.ai-docs/code/docs.md`, `armorer/.ai-docs/code/tokens/tests.md` and `armorer/.ai-docs/code/internal/views.md` first, write what they say that the tests hold of the links of `README.md` and of the table of the members of a style in `docs/program.md`, then find where the code does otherwise. Does the change do what was agreed, no less and no more? Which faults did the deleted tests see that no test sees now, beyond the three the plan names?

How to work: change nothing in the working tree. No WebFetch, no long test: nothing over two minutes. A trial goes in a copy that you make under <scratch>/crit5 (make it; copy `armorer/` there without `.ai-docs/reports`; a link named `monados` beside it to the `monados/` of the worktree makes the test of the links pass; `git show HEAD:<path>` gives the files before the change), each with a ceiling: `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 nice timeout 110 <command>`, one at a time, and `-timeout 100s` for `go test`. The tests read `README.md`, `docs/` and `tokens/` at run time, so a test program built once with `go test -c` runs on each fault from the folder of its package. Go is at <go 1.27.5>; set `GOWORK=off GOFLAGS=-buildvcs=false GOTOOLCHAIN=local`. In `./tokens` leave out the tests that open a browser, `-skip 'Browser|^TestAClaim|ThePageToCopy'`, and in `./docs` run only those of `docs_test.go` and `home_test.go`. golangci-lint is at <golangci-lint 2.16.0>, its configuration at `tools/checks/config/go/golangci.yml` of the worktree. In a scratch copy call `/usr/bin/python3 -I`, never `python3`. Never read `assets/`, nor `armorer/.ai-docs/reports/systems/2026-12-25-space-and-shape-alternatives`. Run git only inside this worktree, and only commands that read.

Return a table of findings, numbered, each with its gravity by "Scale of gravity" of the checklist (blocking, important, minor), how sure it is (verified, reproduced, inferred), the evidence with path and line or the command and its output, and the fix you would make. Then what you checked and found right, in a few lines, and what you could not check. If you find nothing wrong on a point, say so: do not fill the table.

## Reply

- Given: the uncommitted diff of four files, plan proposal 2b, the bar (principles, checklist, ADRs 0035 and 0141) and the docs. Not given: the author's verdict on the change, or the record of the author's own trials. The plan does hold earlier verdicts on the proposal; I tried its claims again instead of trusting them.
- Tools: Read, Bash, WebSearch, SubagentHandback. I used Bash and SubagentHandback only.

**What the docs say the tests hold (written before reading the code)**
- `docs.md`: every link of the pages and of `README.md` leads to a file, a folder or a heading that is there.
  - Refused: a web address, a link with a title, a heading with punctuation, and any form other than `[words](path)`.
  - Words that are a path are the path the link opens.
  - Not looked at: the slash at the end of a folder, and a `./` before a path. A comment in a block of code passes for a heading.
- `docs.md` on `docs/program.md`: the rows are the members of the schema, and the names of each row and of the text around are literals.
- `views.md`: `docs/program.md` is held sentence by sentence up to its styles. The styles are held by names and numbers.
- `tests.md`: for the styles in `docs/program.md`, it sends to `docs.md`.

## Findings

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **Two kinds of broken link in `README.md` were red and are now green. Neither the plan nor the docs names them.** (a) A slash before the path: ``[`fonts/`](/fonts/)`` or ``[`tokens/data.tokens.json`](/tokens/data.tokens.json)``. (b) A slash after a file: ``[`tokens/data.tokens.json`](tokens/data.tokens.json/)``. The plan accepts its losses because they "still open the right folder"; these do not. Armorer is a subfolder, and the root of the repository has no `fonts/` or `tokens/`. | important: a silent failure, and the checklist asks that a removed check "keeps what it proved before, or the change says what it gives up" | `armorer/docs/docs_test.go`: `follow` and `showsItsTarget` both use `path.Join`, which drops both slashes. For each fault, the tests at HEAD fail in `TestReadmeLinksToThePathsThatItShows`; with the change, the tests of `docs_test.go` and `home_test.go` and those of `tokens/` that read `README.md` or `docs/program.md` all pass. (a) slips through only for `README.md`: from a page in `docs/`, `/fonts/` becomes `docs/fonts`, which is not there. | Lost check: reproduced. That a web host opens these as dead links: inferred, no host was tried. | A test that turns red on either fault with the change applied |
| 2 | `docs.md` names two of the three losses that the plan gives up. The third is missing: a `README.md` where no link shows its path is no longer refused. After finding 1, its list of what is "not looked at" is short by two more. | minor: a fact of `.ai-docs/` | `armorer/.ai-docs/code/docs.md`, "The tests", first item, against "Given up on `README.md`" in the plan. Taking the backticks off every link of `README.md` is red at HEAD and green now. | reproduced | A line in the docs that says it |
| 3 | A stray `[` before a link hides a wrong path: ``[see [`tokens/data.tokens.json`](tokens/space.tokens.json)`` was red and is now green. The new pattern takes `see [` as part of the words, so they no longer start with a backtick, and no bracket is left for the "no `[words](path)`" check. `docs.md` says "in no other form". It takes a typing slip and a wrong target together. | minor | `link()` in `armorer/docs/docs_test.go`, `\[([^]]*)\]\(([^)]*)\)`; same trial as 1 | reproduced | The same fault turning red |

**Fixes**
1. In `follow`, build the target without cleaning it, and refuse a path that starts at the root:
   ```go
   target := path.Dir(name) + "/" + file

   if path.IsAbs(file) {
       t.Errorf("%s links to %s, which starts at the root", name, link)
   }
   ```
   Tried in the scratch copy: the untouched files pass, and (a) and (b) turn red. It also catches `[changelog](/CHANGELOG.md)`, which HEAD let through. The lint was not run on this fix. The alternative is to name both losses in `docs.md` and say why they are accepted, but they are broken links, so I would fix them.
2. Add to that item of `docs.md`: "that a link of `README.md` shows its path is not asked".
3. Let the words hold no `[`: `\[([^][]*)\]\(`. Not tried. Leaving it is defensible.

**How to rerun.** The script is `<scratch>/crit5/scripts/f.py`, run as `/usr/bin/python3 -I f.py <scratch>/crit5 0 40`. It plants each fault in a copy at HEAD (`old/`) and a copy with the change (`new/`), and prints which tests fail in each. An early run hit its time limit and left a fault in the old copy. I restored the file and ran the whole list again; only that clean run is reported.

- Runner-up: keep `TestReadmeLinksToThePathsThatItShows` (16 lines) and delete only the other two. It compares the text exactly, so it needs no list of exceptions and loses nothing. It still loses to the change plus fix 1: that keeps the links in one place and also covers links that show plain words.

**Right as it is**
- **Scope:** the three agreed tests and `isHeadingOf` go, `docs/` reads `README.md` by the name `index`, and the two docs that the plan names change. `go test -list` differs by exactly those three names: 201 to 198 in `tokens/`, and 21 in `docs/` both times. Nothing extra.
- **Size:** 78 lines of Go fewer net, where the plan says 77. That is not worth a finding.
- **Table of members:** `TestThePageOfAProgramNamesWhatOneMeets` sees a row out, twice, one more, renamed, badly spaced or emptied. I found one loss, and it takes two edits at once: a row named `rem` added while one `rem` leaves the text. I do not count it. I did not plant faults in the schema; from the code, a member more or less there is still seen.
- **Links of `README.md`:** still red for a missing file, a missing heading (its own or of another file), a web address, a title, a wrong or shortened path shown, `../armorer/…`, and no link at all.
- **Stricter than before:** a link by reference, and words after a path, are now refused in `README.md`. `docs.md` says so.
- **Harmless extra losses:** `tokens//x` and `tokens/../tokens/x` are no longer seen; both still open the right file.
- **Not new:** an empty address, `[changelog]()`, passes both before and after.
- **Shared data:** `pages(t)` makes a new map at each call, so adding `README.md` to it reaches no other test.
- **ADR 0035:** no doc comment was added. **ADR 0141:** its "Confirmation" is still true.
- **References:** outside `.ai-docs/reports/`, nothing in `.ai-docs/`, `.claude/`, `.github/` or `tools/` names a deleted test.
- **Checks:** golangci-lint 2.16.0 with the project's configuration gives 0 issues on `./tokens` and `./docs`. `go vet`, `gofmt` and `git diff --check` are clean. The tests of `tokens/` that need no browser pass, as do those of `docs_test.go` and `home_test.go`.

**Could not check**
- The browser tests, the slide tests of `docs/`, and `task check`: left out as the brief asks.
- How GitHub or another host opens the two links of finding 1.

The working tree is unchanged: `git status` shows only the author's four files.

Verdict by the scale: ready with fixes. Finding 1 is important and has a tried fix; the other two are minor.
