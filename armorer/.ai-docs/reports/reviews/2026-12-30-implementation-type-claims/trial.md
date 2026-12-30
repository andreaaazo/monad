<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The mutation trial of the claims, word for word

By a general-purpose subagent with an empty context, 2026-12-30: 153,359 tokens, 12.1 minutes. `<repo>` and `<scratch>` stand for the paths of the machine.

## The brief

> You run a mutation trial on a change of the project Armorer. You did not write it. You change nothing in the worktree of the work: only your own copy.
>
> The worktree of the work, with changes that are not committed yet: `<repo>/armorer`. Read first there `CLAUDE.md`, then the whole diff (`git diff HEAD -- .`, and the new files `tokens/claim_test.go` and `tokens/testdata/browser/claims.js`). The change makes a claim, a measured value in large type, take its size from the proof beside it and from its column: `internal/css/styles.go`, `internal/css/sheet.css.tmpl`, `cmd/generate/main.go`, `tokens/generated/armorer.css`, `internal/browser/browser.go`, and in `README.md` the page to copy of "Text in a web page" with the section "A claim beside its proof".
>
> Your copy: make it with `mkdir -p <scratch>/armorer && rsync -a --exclude .ai-docs <repo>/armorer/ <scratch>/armorer/`. Before each command in it, `. <scratch>/../trialenv.sh`, which puts the pinned Go and the pinned browser in PATH.
>
> Make four to six small faults, one at a time, each put back before the next: a value changed, a condition inverted, an element left out. Choose those that a person could make in good faith and that would hurt a page or its reader: think of what the tests may not look at. At least one in `README.md`, in the page or in what the section tells a reader, and at least two in the code of `internal/css`. After a fault in the code or in the tokens, write the sheet again, as a developer would: `go run ./cmd/generate tokens generated/armorer.css > /tmp-file && mv` it onto `tokens/generated/armorer.css`, with the temporary file inside `<scratch>`. After a fault in `internal/css` do not edit the literal of its test.
>
> On each fault run the tests, with this ceiling and never without it: `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 nice timeout 120 go test -timeout 100s ./internal/css/ ./internal/browser/ ./cmd/... ./tokens/`. One at a time, never two together. If it runs out of time, run the packages one by one.
>
> Do not read `.ai-docs/reports/`, and do not ask me which faults I tried. Do not use the network. Write no path of this computer in your reply: say `<repo>` and `<scratch>`.
>
> Reply with a table: for each fault the file and the line, what you changed from what to what, why it would hurt, the test that failed with the first line of its message, or "survived". For each survivor say what the page would then do, seen or worked out, and which test you would write. Then say in two lines what you did not try.

## The reply

> Paths are relative to `armorer/`. Six faults, one at a time, each put back before the next.
>
> **The work changed under me.** After my first copy, `README.md`, `tokens/claim_test.go` and `tokens/example_test.go` were edited in the worktree. I ran all six faults on both states. Lines and results below are those of the newer one, which still equalled the worktree at the end. With no fault the tests pass on both, once `../monados/docs/benchmarks/boot.md` stands beside the copy: `README.md` links to it, and the copy does not take it.
>
> | # | File and line | From → to | Why it would hurt | Result |
> | --- | --- | --- | --- | --- |
> | 1 | `internal/css/styles.go:63` | `clamp(1em, (%s) / %s, %s)` → `min((%s) / %s, %s)`: the lower limit left out as useless | With `align-items` on `.result`, which the README warns of, the claim vanishes instead of falling to the size of the text | **Failed, by the literal alone:** `TestWriteGivesEachStyleAClass`, `styles_test.go:146: got /*` (then the whole sheet). `./tokens/` is green |
> | 2 | `internal/css/styles.go:188-189` | in `limits`, the case `text-wrap-mode` → `wrap` left out | With no `text-fit` (Firefox, Safari) a value too wide stays on one line and leaves its column | **Failed, by the literal alone:** same test, same first line. `./tokens/` is green |
> | 3 | `internal/css/styles.go:185` | `medium != sheet.Paper` → `medium == sheet.Screen` | In a narrow window with no `text-fit` the claim loses the limit of its column | **Failed twice:** the literal, and the 5 runs of `TestAClaimIsWholeAndNeverTallerThanItsProof` with no `text-fit`: `claim_test.go:92: in narrow, 1199 px: {Context:evidence Name:type-claim-2 Value:−51% Column:320 Height:40.59375 …}: want a height of …` |
> | 4 | `README.md:434` → `436` | `break-inside: avoid` moved from `.result` to `.value` | I expected the proof to be cut between two sheets | **Survived, but harmless** (below) |
> | 5 | `README.md:447, 449, 513` | `.type-proof` moved from `.result` to the `<p>` of the proof, in the page and in its sentence | The class then counts the lines of whatever text is around the pair | **Survived on the first state. Failed on the newer:** `TestReadmeNamesTheRulesOfItsPage`, `example_test.go:92: README.md or its page does not put .type-proof on .result` |
> | 6 | `README.md:512` | "With no box a claim has the size of its number, whatever stands beside it." → "With no box a claim still shrinks to the lines beside it, but not to its column." | A reader leaves `.value` out, believing the claim still follows its proof | **Survived** |
>
> **Survivors**
>
> - **6, a real one.** Seen at 1200 px with no `.value`, beside a proof of two lines:
>   - `.type-claim-3` is 68.6 px high and `.type-claim-4` 96.6, where the box gives 41.1. Both are taller than their proof.
>   - The claim also starts at the left edge of its column. "7.34 s" ends 310 px from its proof, not 14.
>   - Test to write: in `claims.js`, draw a pair with the claim outside `.value`, ask in a wide window for the signed size of its class, and hold the sentence of the README to it.
> - **4, no fault in effect.** I printed 120 pairs with proofs of 2, 3, 4 and 5 lines and with the text of the README; none was cut.
>   - On the first state, with the rule left out altogether, 4 to 10 of 120 were cut, except beside two lines.
>   - On the newer state none was cut even with no rule (3 and 4 lines, and the text of the README). It seems that `container-type: size` on paper already keeps the row whole in the pinned browser; I did not try others.
>   - Worked out, not run: only the name of the rule in the page is held, since the test measures before the sheets are split. Test to write: print the pairs and check that a claim, the first line and the last of its proof are on one sheet.
>
> **Held only by a literal or by words**
>
> A developer who makes fault 1 or 2 on purpose rewrites the literal, and then nothing else fails.
>
> - **1.** Seen, with `align-items: center` on `.result`: 18 px with the right sheet, 0 px with the fault, so no claim at all. Test: that same page in the browser, asking for the size of the proof.
> - **2.** Seen on paper with no `text-fit` and the spacing of a reader, with `+1,234 MiB/s`, which the README allows: the claim runs 55 px over the text of its proof.
>   - At 320 px, `+12,345,678 MiB/s`, longer than the README allows, makes the page 399 px wide.
>   - `checkPaper` returns early when there is a `reader`. Test: keep there the check of the column.
>   - With the right sheet that same allowed value breaks on two lines on paper, and stands above and below a proof of three lines. The README says this only of a wider value.
> - **5.** The new check holds the words and the markup, not what is drawn. The page as given looks the same with the fault, since `.type-body` and `.type-proof` have one size and one line. Seen elsewhere:
>   - inside a `.type-voice`, `.type-claim-2` beside two lines is 36.9 px high and not 40.6;
>   - inside a `.type-heading`, `.type-claim-3` beside two lines is 44.8 and not 41.1, taller than its proof.
>   - Test: draw the pairs of `claims.js` inside a `.type-voice` and a `.type-heading` too.
>
> **Not tried:** `internal/browser/browser.go`, the constants 0.7 and 7.4 of `cmd/generate/main.go`, the template, the table and the other sentences of the README.
> Nor a real Firefox or Safari, a browser with no `text-box`, a sheet other than the default one, Brand, or a proof of one line.
