<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The critique of the words of the results, to read, 2026-12-29

Word for word, but for the paths of the machine.

## Brief

**The work.** The worktree you are in, folder `armorer/`, and `../REUSE.toml`: what is not committed on the branch `worktree-title-from-the-data`, over the commit 1bcd0c94 (`git status`, `git diff HEAD`, and each new file). It is increment 1 of `.ai-docs/reports/designs/2026-12-29-result-title-from-the-data.md`, "Plan": the table of the texts that a person typed of the results of monados, generated from the register, to be read before a title prints them.

**The request, translated from the user's session:** "Make the reading real: the design says where the 54 texts are shown together, in one table that is generated, so that a new one is seen in the diff." The 54 are 23 phrases, 24 conditions in short and 7 names.

**The bar, file by file.** `.ai-docs/principles.md`, whole; `.claude/skills/revisiona/checklist.md`; ADR 0156, with 0141, 0118 and 0152; the docs of the paths: `.ai-docs/code/cmd.md`, `.ai-docs/code/scripts.md`, `.ai-docs/code/internal/register.md`, `.ai-docs/code/internal/roles.md` for the model it follows, `.ai-docs/code/results.md` with `results/unheld.md`, `.ai-docs/overview.md`.

**The question.** Find what is wrong. Each finding with evidence that anyone can rerun. The fidelity of the docs too: read the doc of each path first, write what it says the change does, then find where the code does otherwise. Does it do what was asked, no less and no more? Put yourself in the place of who reads the diff of the page after a change of the register: what false text would they not see, or be told wrongly? Break the register, the page, the script and the code, and see what stays green.

**What is known already, and is no finding:** that a person reads a row is a hope, and it is written so; the phrases of a page and the shorter ones of a cover are left out on purpose; the title itself is the next increment; the entries of monados are copies with a date; the file `source/faults.py` under `.ai-docs/reports/reviews/2026-12-29-implementation-words-of-the-results/` is there, and its report is not written yet.

**Rules of this machine.** Work in a copy of your own, made with `mktemp -d` inside `<scratch>`, and remove it at the end. Go is `mise exec -- which go`, asked from `armorer/`; it needs no network. Every run of tests, or of a program that may not end: `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 nice timeout 120 <command>`, one at a time. No long run: a minute or two each. Never open `../assets/`, nor write anywhere in the worktree, nor touch other worktrees. No WebFetch.

**The reply:** each finding with its gravity by the scale of the checklist, its evidence and how sure it is; then what you tried and found right. At most 800 words.

## Reply

- Given: the brief, the uncommitted work over 1bcd0c94, the design, ADR 0156, the bar. Not given: the author's report. I did not read ADRs 0118, 0141 and 0152 whole, nor run linters or `task check`. No verdict of the author was in the brief.
- Tools: Read, Bash, WebSearch, SubagentHandback. Trials ran in a scratch copy, now removed.

No blocking finding. Verdict: ready with fixes.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **The page and `README.md` promise more than they show.** The opening says "Armorer writes these words ... on a slide, a sheet and a cover". The phrases of a cover are `percent` and `difference`, which are not on the page. `README.md` says that `words` "stand together to be read", and `words` holds those two as well. Leaving them out is your choice; not telling the reader is the fault, since only `register.md` and `unheld.md` say so. Someone who changes a cover phrase sees no row change and has been told that all is there. Fix: one sentence in the opening and in `README.md`. | important | `cmd/generate/main.go`, `textsOpening`; `README.md:596-598`; `spoken.go`, `proofs()`. Of the 23 phrases, 21 are never whole on any published cover ("less wait at boot", not "less wait for the passphrase at boot"). I set the `difference` of "Game save, read after that" to `{word} {unit} saved`: the page is byte-identical, and `go test ./cmd/generate ./results` is green | reproduced | a line on the page or in `README.md` that names what is left out |
| 2 | **7 of the 54 texts are printed on no slide, sheet or cover, and nothing says so.** They are the short conditions "memory free", "no swap", "swap", "simulated card" and "simulated radio", and the names `fast` and `saving`. The opening is false of them. So is "the 54 that end in a title" (`unheld.md`): by ADR 0156 a result with no canvas sentence has its measure for a title, so 47 end in one today. `TestTextsAreThoseThatACanvasSays` goes only from canvas to page, where the checklist asks for both ways. It counts 24 and 7 rows, and never asks whether each was met. Fix: collect the rows met, list the 7 by name as a literal, and correct the texts. | important | I matched each row against all 126 covers: 0 hits for these 7, at least 1 for the others. A sheet passes the same `checkCanvas()`. I then set "memory full", "real radio", and "swapping" for "no swap", and regenerated: `internal/register`, `cmd/generate` and `results` are all green | reproduced | a published slide, sheet or cover with one of the 7 |
| 3 | **The page never names a study, and drops the study without a word.** It tells the reader to read each row "with the page of its study in front of you", but no row says which study. `places()` ranges over `register.Conditions` and discards the key, then `slices.Compact` merges tables of the same name. So a condition given to a wrong study can change nothing in the diff, which is what the page exists to show. Table names are unique today, so the merge is latent; the missing study is not. The literal test fixes the merge as right ("Day", in both kitchen and garden). Fix: write the study with its table. | important | `register.go`, `places()` and `conditions()`. I added a table "Boot" with "VM" to the study `memory`: page byte-identical. I moved "Speed" from `network` to `boot`: page byte-identical | reproduced | a page that differs after either edit |
| 4 | **`register.md` claims a guard that is only partly there.** It says that the rule of the names is written twice, and that `TestTextsAreThoseThatACanvasSays` "holds the two together". The test reads the canvas name (`cells[0]`) and uses the column name as its key; it never reads "On a page". If `Says()` changes, that column shows names that a page no longer prints. Other tests may see the change of `Says()`, but not that this page is stale. Fix: compare the column with a page piece, or narrow the sentence. | important | `texts_test.go`, `ofCover()`. With `if false {` in place of the condition in `Says()` (`page.go:428`), `go test -run Texts ./results` is green | reproduced | that command red |
| 5 | **The order of the conditions is not on the page,** though it is the order in which the coming title ends ("no AES, VM"). Only `says.json` sees it, for the pieces it lists. A line in "Open points" is enough. | minor | I reversed the two of "Laptop, NVMe": page identical, `TestPublishedResultsSayWhatIsListed` red | reproduced | a changed page |
| 6 | **The list of what is left out is incomplete.** `register.md` says that what the page leaves out "has its name in the type `held`". `ways`, `percent` and `difference` are not there: they are inside `result.Words`, and are decoded and dropped. `ways` is named nowhere in the doc, though a slide prints it ("No run of one NVMe is as low."). A field added to `result.Words`, `Forms` or `Thing` would be dropped in the same way, against "is not left out unseen". | minor | `register.go`, `held`; `spoken.go`, `reason()` | verified; the future field is inferred | a mention of `ways` in the doc |

- Runner-up, one row for each published title: it would show study, order, unit and only what is printed, and so close 2, 3 and 5. It loses on what must be read again: 126 rows, not 54.

**Right as it is:**

- The baseline is green in the copy: `internal/register`, `cmd/generate`, `results`.
- The counts are right: 23, 24, 7 and 126.
- "Slower" for a lower value is true today: each measure with slower and faster has the unit MiB/s or Mbit/s.
- The script splits folder and file correctly, and its list is held against the files on disk.
- A change to a short condition does show in the diff of the page, as asked.
- Scope: nothing of increment 2 has entered.
- `REUSE.toml` covers the new folder.

Main files: `<repo>/armorer/internal/register/register.go`, `<repo>/armorer/results/texts_test.go`, `<repo>/armorer/cmd/generate/main.go`.
