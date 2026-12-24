<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Review of one ink in print, 2026-12-24

- Skill: `/revisiona`
- Commit: 0f7c07c, the four commits of the work since `0179696`
- Reviews: `.ai-docs/reports/reviews/2026-12-24-implementation-one-ink-in-print.md` and `2026-12-24-implementation-one-ink-in-print-2.md`
- Part: `2026-12-24-one-ink-in-print/critique.md`, the briefs and the replies of the two critics

## Verdict

- **Ready with fixes.** Nothing is blocking. The style sheet and the generator are right: nobody could break them. Four important findings stand: three in the words that `README.md` gives a product to copy, one in a test.
- Every fix below was built and tried together, in a scratch copy: the tests pass, and each fault they must catch is caught.
- Level: full, as the work: a pair of colours changes and a published name is added. This is the first review of the code.

## Findings

Gravity by the "Scale of gravity" of the checklist. *A layer*: a group of rules in CSS; a rule outside every layer wins over one inside. *The part*: a piece of a page with a ground and an ink of its own, the `.part` of `README.md`. *To leave the grounds out*: what a browser does when a person prints, unless they ask otherwise.

![Four prints with the grounds left out: a page by the README of now, then by the fix; a slide by the README of now, then by the fix](2026-12-24-one-ink-in-print/printed.png)

The upper half is the page, the lower one a navy part. From the left: a page by `README.md` as it is, then with the fix; the PDF of a slide by `README.md` as it is, then with the fix. Made by `source/print.py`, twice, with the same bytes.

1. **Printed as a browser prints, the rule of `.part` turns its states pale** (`README.md`, "On paper", the block `.part`).
   - The rule gives the states the ink of the part, and does not keep its ground. With the grounds left out, a white ink stands on white paper: the browser darkens it to `(171, 171, 171)`. Without the rule the states were `(21, 22, 28)`, and could be read. So who copies it makes a print worse.
   - The browser test cannot see it: it reads computed colours, and its part has a dark ink.
   - Fix: `print-color-adjust: exact` in the block, as `.filled` has it. White on navy then, with the grounds or without. The check: the browser test asks `exact` of `.part` on paper.
   - Important. Reproduced: first picture. Found by the author, before the replies.

2. **In a dark part `README.md` leads to states that cannot be read** (the same place).
   - "Where a PDF keeps the colours of the states, leave this rule out" gives a dark red, brown and green on navy: at most Lc −16.2 on the navy that critic A measured, where a word of state needs 60. The screen shows the same, and no line of `README.md` says that such a part sets its four states too. `.ai-docs/code/internal/css.md` says it, where no product reads.
   - Fix: take that sentence away, and say that the part sets its states beside its ink. The text is below.
   - Important. Reproduced: third picture. Found by both the author, before the replies, and critic A.

3. **The two rules to copy take away a state colour of the product, against what `README.md` promises.**
   - "A state colour that you set yourself prints as you set it", and a part gives its ink "but for one that you set yourself". Copied whole, the block wins over a state set on the same part, and the lines for a PDF win over one set on `:root`. The words ask to delete lines by hand, for the PDF alone; for the part they only describe something that does not happen.
   - The test covers only a child that sets its own error. With the state set on the part itself, nothing fails on paper.
   - Fix: both rules in a layer, `@layer armorer.paper`. A state of the product then wins, with nothing to delete. Critic A proposed `armorer.context`. It loses: written before the link, it changes the order of the layers, and a page that is all Brand loses its black, `(18, 19, 25)` in place of `(3, 3, 6)`, on the screen too. `armorer.paper` harms nothing there. Another name of the product would need a longer `@layer` line from who has one already.
   - Important. Reproduced: `source/print.py`, "a state of the part". Found by both critics; the implementation knew it, and mended it in words.

4. **Half of a new test can vanish, and all stays green** (`tokens/testdata/browser/page.js`, `lookWith`; `tokens/browser_test.go`, `checkInksOnPaper`).
   - The test counts 24 combinations, 12 of them with a product in a layer. With those 12 replaced by copies of the others the count is the same, and every test passes. They alone catch one real fault: the rule of print outside its layer, with which such a product loses its state colour.
   - Fix: the test also wants 12 combinations written in `@layer app`.
   - Important. Reproduced: `source/faults.py`. Found by critic B.

5. **The advice for the PDF of a slide is easy to follow wrongly** (`README.md`, "On paper").
   - "The lines that `:root` has for them" fits two places of `armorer.css`; the second is the rule of print, and copying it does nothing. The copy grows old when Armorer changes a colour. In a sheet shared with other pages it takes one ink away from them too. And a slide in a chosen dark gets the colours of the light theme, not those of its screen (ADR 0040).
   - Fix: the text below names the lines by `light-dark()`, the document of the slides, the light theme, and the changelog. `revert-layer`, which copies nothing, was tried: it works only in `armorer.context`, with the harm of finding 3.
   - Minor. Verified; that the copy grows old is inferred. Found by both critics.

6. **`README.md` uses "on a sheet" in "Foundations", and never says what a sheet is.** Fix: "and, for the four states, on paper (the choice `medium`)". Minor. Verified. Found by critic A.

7. **The rule of `.part` can be bound to colour printers with every test green.** Fix: a test holds the `@media` lines of the rules of `README.md` to a list. Minor. Reproduced: `source/faults.py`. Found by critic B.

8. **No doc said that the states are not measured on white paper,** where they stand once the grounds are left out. The result is good: Lc 104.8. Done in this run: `.ai-docs/code/tokens.md`. Minor. Reproduced. Found by critic B.

9. **The default branch moved, and two docs meet this work there.** For the merge of `/consegna`: one conflict, two rows of the table "What is supported" in `.ai-docs/topics/design.md`; and `.ai-docs/topics/design/motion.md`, "Open points", will be wrong: the writer of the style sheet takes three choices, and of `motion` and `medium` the second to be built says which goes last, so that is now `motion`. The tests pass on the merged tree. Minor. Reproduced at `d33ba74`. Found by the author.

### The text of the fixes

For findings 1, 2, 3 and 5, in "On paper". In place of the bullet on the PDF:

```markdown
- A PDF that a browser makes is a print too, that of a slide included: its states take the ink
  of the text. To keep their colours there, those of the light theme and of Brand, set them
  again in the document of the slides alone: after the link, inside `@layer armorer.paper` and
  `@media print`, on `:root` and `[data-context="brand"]`, with the four lines of `armorer.css`
  that hold `light-dark()`. Copy them again when the changelog changes one.
```

In place of the two sentences and the block of `.part`:

````markdown
A part of the page with a ground and an ink of its own, `--color-text-primary`, sets its four
states too, beside them: on a screen, and in a PDF that keeps their colours, those of the theme
cannot be read on a ground of the other scheme. On paper this rule keeps the ground, and gives
the ink to each state that the part does not set. Here `.part` is that part:

```css
@layer armorer.paper {
  @media print {
    .part {
      print-color-adjust: exact;
      --color-state-error: var(--color-text-primary);
      --color-state-info: var(--color-text-primary);
      --color-state-success: var(--color-text-primary);
      --color-state-warning: var(--color-text-primary);
    }
  }
}
```
````

`source/fixes.py <a copy of armorer/>` writes these and the tests of findings 1, 3, 4 and 7; `source/faults.py <that copy> <a folder>` seeds their six faults: each is caught. The lints of the repository did not run on them. The docs of the paths, `.ai-docs/code/tokens.md` and `.ai-docs/code/internal/css.md`, change with them.

Right as it is:

- The rule in the style sheet: its layer, its place, its selectors, `var()` and not a colour. No bent form passed the browser test, and the real PDF has the colours that the test reads.
- The generator: `narrow`, `slide`, a paper with a colour of its own and `medium` before `context` are refused by name. A fifth state left out of the sheet fails three tests.
- The twelve views, the pairs and the parts on paper are compared with signed literals. The browser test takes as long as before.
- One increment: `medium` and the rule of print need each other.

## Doors

| Change | Door | Plan |
| --- | --- | --- |
| `medium`, `wide`, `sheet`, and one ink for the states on paper | two-way today, one-way from 1.0.0 | ADRs 0050 and 0053 |
| The rules that `README.md` gives to copy | two-way today: no product links the sheet | the changelog |

Blast radius: this repository. Nothing is deployed, listens or is trusted that was not before.

## Since the last review

The review of the design, `.ai-docs/reports/reviews/2026-12-24-design-one-ink-in-print.md`: its findings 4 to 10 and 13 are in the code, and the others were settled there. Its finding 5, a part with its own ink, was mended in words, then by a block after the crit; findings 1, 2 and 3 here are what is still wrong in it. The six fixes of the crit are made.

## Checks

- The fast checks and the unit tests pass, on this branch. Only CI can show: the same on its own machine.
- On the tree merged with `origin/main`, the tests of `cmd/`, `internal/` and `tokens/` pass.

## Independent critique

- Level: full, as the work: a pair of colours changes and a published name is added.
- Critic: `.claude/agents/critic.md`, twice: A with the first half of the checklist, B with the second.
- Count A: 5 findings: 5 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 183,446 tokens, 3.6 minutes.
- Count B: 5 findings: 5 accepted, 0 rejected, 0 to decide; 0 withdrawn. Cost: 216,000 tokens, 4.2 minutes.
- Author: findings 1, 2 and 9 were in the draft before either reply. 1 and 9 are the author's alone. The author also wrote the code, in this session.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| A1 | Accepted: finding 2 | printed again: `source/print.py`, "slide" | `held:` `.claude/skills/revisiona/checklist.md`, "Design system": a limit that a user can meet is written in the doc they read |
| A2, B1 | Accepted: finding 3, with another layer than A2 proposes | printed again, with the state on the part and on `:root`; both layers tried before the link | `bar:` the first line below |
| B2 | Accepted: finding 4 | seeded again: green with half of the test gone, green with the real fault too | `bar:` the second line below |
| A3, B3 | Accepted: finding 5 | the two places read in `tokens/generated/armorer.css` | none owed |
| A4 | Accepted: finding 5; the part on the next increment is now in `.ai-docs/code/internal/css.md` | printed again: a chosen dark gets the light colours | none owed |
| A5 | Accepted: finding 6 | `README.md` read | none owed |
| B4 | Accepted: finding 8, done | measured again | none owed |
| B5 | Accepted: finding 7 | seeded again: green | none owed |

The runner-up of critic B, to print a slide with the medium `screen`: it gives the slide as its screen, a dark one too, and copies nothing. It needs a tool that drives the browser, so it does not serve who prints by the dialog. It is for the increment that brings `slide` to weigh.

### Proposals

Both are lines of `.claude/skills/revisiona/checklist.md`, written in this run on the yes of the user, 2026-12-24.

| Where | The line | What it would have caught | Answer of the user |
| --- | --- | --- | --- |
| "Design system" | "A rule that a doc gives to copy is tried as its reader copies it: after a value of their own, beside the other rules that the doc gives, and on the medium as it comes by default, as a page printed without its grounds." | findings 1 and 3, and P1 to P3 of the last implementation | add it |
| "Tests" | "A test that counts its cases compares which they are too: a case that stands twice in the place of another keeps the count." | finding 4 | add it |

No case of `.ai-docs/evals/` proves them yet: the project has none, and the first one sets its commit.

## Sources

- The code, the docs and ADRs 0018, 0040, 0048, 0050, 0053 and 0054, at 0f7c07c; `origin/main` at d33ba74.
- Tools: Go 1.27.5 and Chrome headless shell 159.0.8154.112, the pinned ones, through mise; the linters of `task --dir .. check`; Poppler and Pillow of the machine, for the prints. `source/print.py` takes the folder of `pipe.py`, in `.ai-docs/reports/crits/2026-12-24-one-ink-in-print/source/`.

Could not be verified: Firefox and Safari on the new layer; real paper; forced colours on Windows.
