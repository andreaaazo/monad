<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Research of which signs and densities people read without mistakes, 2026-12-25

- Skill: /ricerca-analizza
- Commit read: `2b5e8635`; the blind crit at `ba0b37c0`, the internal crit at `5f356ac4`.
- A plan. Nobody has been asked anything yet, and no answer is assumed.
- For the afternoon, "Before every session" and "The afternoon" are enough.

## Summary

- **The question:** which signs and which density let people read a screen quickly and without mistakes. It covers what the two crits of 2026-12-25 left open.
- **Mode:** plan. The user runs the sessions and brings back the notes.
- **What was learnt:**
  - Of the 18 conclusions of the blind crit, nine are measured, four are aesthetic judgments and five need people.
  - Six tests cover those five and four more points left open: density, tables on a phone, the look of a press, and settings at a large text. Three tests fit in one afternoon with three acquaintances. The other three need other people, or a phone.
  - Ten conclusions need no test: a measure settles them.
- **Level:** light, a plan of research (`.ai-docs/critique.md`), so no critic read it.

## Questions

In order of how much each answer changes the rules. *R* is a rule of "Proposed direction" in the blind crit. A letter with a number, as D1, is a rule of today in the internal crit. The *bracket* is a small mark like "(" beside what is chosen, and the *bar* a thick line on one of its edges.

| # | Question | What waits on it | When |
| --- | --- | --- | --- |
| 1 | What is on top? | R1, D1, D2, D6: the look of every menu, dialog and window. "No shadow" was signed by the user | afternoon |
| 2 | Do more rows, and fewer boxes, help to find an answer? | R7, R2, S5, S6: a second density. One density was signed by the user | eight people |
| 3 | On a phone, does a table stay a table? | R8: one kind of table or two | five people, a real phone |
| 4 | What can I use here? | R6, B4: the edge of what is disabled, and the look of what is only read | afternoon |
| 5 | Which one is chosen? | R5, B3: the bracket or the bar, and the look of a press | afternoon |
| 6 | Does it hold for someone with low vision? | it can stop a form chosen by any other test | one or two people |

## Method

- **People do something, and we count mistakes.** They point, or answer a question that has one right answer. Nobody is asked which drawing they like: that says nothing about reading.
- **Each person sees every form,** in an order that changes from person to person, because one learns from the first picture.
- **The decision is written before the first session.** The thresholds below are ours. Change them before the first person, never after.
- **A tie is an answer.** It means that the difference does not show at this size. The choice is then made on a measure or by the eye of the user, and is written down as such.
- **Consent.** Each person hears what is written down and may stop at any time. No photo and no recording. A person is P1, P2 and so on. Write the setting used, such as "text at 200%", never a condition of health.

### What a test this small cannot say

- **That a form works for everybody.** If three people of three get it right, the true share could still be as low as 37%. With five it is 55%, with eight 69% (our arithmetic, 95% on one side).
- **That there is no problem.** A problem that one person in three meets is missed by all three people 30% of the time, and by all five 13%.
- **How much faster a form is.** Nielsen Norman Group advises 20 people for a number, and gives a margin of 27% with ten. Test 2 says only which form is faster, not by how much.
- **What strangers do.** Acquaintances are kind, often alike, and may know the project.
- **What happens after a month of use.** Everything here is a first meeting.
- **That a form meets WCAG.** That is measured, not asked.
- **Which form is more beautiful, or more Monad.**

So a small test is good at throwing a form out and weak at proving one right. A difference that reaches a threshold of tests 3, 4 or 5 may still be chance. It is enough to choose between two forms that both work, not to say that one is better.

## Evidence

### No people needed: the measure is enough

The numbers come from the two crits and were not measured again here.

| Conclusion | The measure | Rule |
| --- | --- | --- |
| A layer erases nothing outside itself | today's rules erase 35 of 128 words at one menu, the other two solutions none | R3, D3 |
| A ground or a shadow alone never tells a layer or a state | with forced colours, the high-contrast mode of the system, both vanish | R1, B7 |
| Dashes do not mark what is behind a dialog | what is truly disabled and what is only out of reach are drawn the same | D4 |
| The page behind a dialog recedes, and no word is lost | contrast of its text by APCA: Lc 27.9 and 10.5 in one solution, 54.8 and 52.0 in another | R1 |
| One layout does not serve every page | 0 px are left for the text in a pane of 600 px | G6 |
| The jump at 1200 px goes | the text moves by 246 px and gets narrower while the window grows | G5 |
| A table to compare takes the width it needs | 1412 px of table in a box of 1328, beside empty page | G2, finding 3 |
| Large text does not break a dialog | at 200% the title breaks inside its words in all three solutions | R9 |
| A row under the pointer and a chosen row differ | today they have the same ground | B6 |
| 44 px under a finger, less with a mouse | WCAG 2.2 asks 24 px at AA, or enough room, and 44 at AAA | R7, S8 |

### No people needed: it is taste

Corners (C1, C2), how recognisable a sign is, and the empty side of a wide page (G3). For corners, three tests on 7.1 million people found differences under 1%, none significant (`.ai-docs/reports/research/2026-12-25-landscape-space-and-shape.md`). Three acquaintances cannot find more. The user chooses.

## Findings

The guide. The words to say are given here in English. The same words in Italian, with the sheet for the notes, are in `~/.local/share/armorer/research/2026-12-25-space-and-shape-people/`, outside the repo.

### Before every session

Say:

> "I am testing some drawings, not you. There are no silly answers. I write down what you point at, with a number instead of your name. I take no photos and record nothing. You can stop whenever you like. Is that all right?"

Then say only the words written here. Do not nod, explain or help. If someone asks, say: "What would you do if I were not here?" At the end of each session ask: "Was there a moment when you were not sure?"

### The afternoon: tests 1, 4 and 5

Three acquaintances who have not seen the project, one at a time, at your computer. It should take about ten minutes each (our estimate: try it once on yourself). The order is 1, 5, 4.

**Test 1. What is on top?**

- **They see:** 18 pictures, each for one second, then a blank screen. There are two scenes, two windows that overlap and a menu open over a dialog, in three forms. Each is shown in light, in dark, and in dark with the screen at its lowest brightness.
- **Say, once:** "You will see a picture for one second. Then point at where the thing in front of everything else was."
- **Count:** the wrong answers for each form, "I don't know" included. That is 18 answers for each form.
- **A form passes** with 0 mistakes. With one, show it to two more people: it passes if they make none. With two, it is out.

| Answer | Rule |
| --- | --- |
| A form with no shadow passes | "No shadow" stays, and that form is the one. If two pass, the user chooses by eye |
| Only the form with a shadow passes | "No shadow" goes back to the user, who signed it. A shadow is then a second sign, never the only one |
| No form passes | No rule is chosen: draw again |

**Test 5. Which one is chosen?**

- **First, without people:** if the bracket touches the focus ring or the line of a row, the bar wins. Then only the bar is shown, for the last row of the table below.
- **They see:** six pictures, each for one second: a list, a row of tabs and a group of choices, each with the bracket and with the bar. In every picture one item is chosen, another is under the pointer, one has the keyboard focus and one is held down.
- **Say, once:** "One of these is the one in use now. Point at where it was."
- **Count:** the mistakes for each mark, out of nine, and what was taken for the chosen one.

| Answer | Rule |
| --- | --- |
| One mark has at least two mistakes fewer | That mark means "chosen" everywhere |
| A smaller difference | A tie: the user chooses by eye |
| The item held down is taken for the chosen one twice or more | The look of a press is drawn again |

**Test 4. What can I use here?**

- **They see:** three pictures of a page with ten buttons, four of them disabled, and three fields, all disabled. The edge of what is disabled is dashed and as strong as a live one, dashed and dimmed, or solid and dimmed. Then two pictures of a page with eight values: four can be changed and four can only be read. Those have a line under them, or are plain text. There is no time limit.
- **Say, for the first three:** "Point at every button that would do something if you pressed it now." Then: "Point at every place made for writing."
- **Say, for the last two:** "Point at everything you could change on this page."
- **Count:** the mistakes, both what was pointed at wrongly and what was missed. That is 39 answers for each edge and 24 for each look of a value.

| Answer | Rule |
| --- | --- |
| One edge has at least three mistakes fewer than each of the others, and not because of one person alone | That edge is the one for "disabled" |
| A smaller difference | A tie: the user chooses by eye between the two dimmed edges. The strong dashed one is out, because it is as loud as what works. The solid one needs a second sign in forced colours |
| One look of a value has at least two mistakes fewer | That look means "only to read" |
| A smaller difference | Plain text: it adds no sign |

### Other days: tests 2, 3 and 6

**Test 2. Do more rows, and fewer boxes, help?**

- **Who:** eight people who use dense tools every week, such as spreadsheets, consoles or lists of issues. With a mouse, for about 12 minutes each.
- **They see:** two tables of 40 runs they can scroll, one at the height of today's row and one compact. Then two dashboards, one with a box around each group and one with a line and space.
- **Say, for each table:** "Which run on the disk Nova took the longest?" and "How many runs failed on 12 December?"
- **Say, for each dashboard:** "Which group has a number that got worse?"
- **Count:** the seconds from the end of your question to the answer, and the mistakes.
- **Order:** half of the people start with the compact table, and half with the boxes. Each form is shown with each set of data equally often.

| Answer | Rule |
| --- | --- |
| At least seven of eight are faster with the compact table, and make no more mistakes in total | A second density for tables and tools is proposed to the user, who signed one |
| Anything else | One density stays, and "more rows help" is not used as a reason |
| At least seven of eight are faster with the boxes, and make no more mistakes in total | A box is allowed around a group on a dashboard |
| Anything else | A line and space, with no box: fewer signs |

With no real difference, seven or more of eight would still happen about once in 28 times.

**Test 3. On a phone, does a table stay a table?**

- **Who:** five people, with a real phone in their hand.
- **They see:** two tables of 11 rows and 8 columns that answer to the finger. One keeps its columns and is cut at the side, with a sign that says so. The other turns each row into a record, a small block with all its values.
- **Say, for each:** "Which disk is the fastest at writing, and which comes second?" and "The run of 12 December went wrong. Start it again."
- **Say, at the end of each:** "Was there anything in this table that you could not see at first? What?"
- **Count:** the right answers for each question and each form, and the taps that hit the wrong thing.

A difference of one person is a tie.

| Answer | Rule |
| --- | --- |
| Each form wins one question, by two people or more | Two kinds of table, as R8 says |
| One form wins one question and does not lose the other | That form alone: one rule fewer |
| A tie on both | One form alone, chosen by the user by eye |
| Anyone does not know that columns were out of sight | The sign of the cut is drawn again |

**Test 6. Does it hold for someone with low vision?**

- **Who:** one person, better two, who enlarge the text, zoom or use high contrast every day. On their own device, with their own settings.
- **They see:** the forms that won tests 1, 4 and 5, with no time limit. Then a page of settings in two layouts: the name beside its control, and the name above it.
- **Say:** the same words as in tests 1, 4 and 5. Then, for each layout: "Make the screen stay on for ten minutes."
- **Count:** what they finish alone, what they touch by mistake, and what is out of their sight.

| Answer | Rule |
| --- | --- |
| They cannot use a form | It never becomes the only one: take the form that came second, or draw again |
| They can | It proves nothing for others, and the form goes on |

### What the drawings must contain

They are made from zero in the project that follows, not taken from the prototypes.

- **One difference at a time.** The forms of one test differ in that form alone: same words, same sizes, same places.
- **The right answer moves** from picture to picture, so that nobody learns where it is.
- **Invented, plain content,** in the language of the people, with no name of Monad and no letter or name that tells the forms apart.
- **Test 1:** at most three forms. One has no shadow, and one is the same form with a shadow. Each window has a title of one word.
- **Tests 1 and 5:** a page that shows a picture for one second, then goes blank until a key is pressed.
- **Test 2:** pages that work: they scroll, with no search and no sorting. Two sets of data equally hard, and a window of the same size for everyone.
- **Test 3:** a page that answers to touch on a real phone, with two sets of data.
- **Test 6:** real pages, not pictures, so that the person's own settings apply.
- **A sheet with the order for each person and the right answers,** kept out of their sight.

### What comes back

One line for each answer: person, test, form, picture, right or wrong, what they pointed at, seconds for test 2, and their words when they say something. The notes stay in the folder named above, outside the repo.

## Opportunities

- How might we tell what is on top with the fewest signs that still work at a glance? (test 1)
- How might we show more rows only where they help? (test 2)
- How might we make "disabled", "only to read" and "chosen" three signs that nobody mixes up? (tests 4 and 5)

## Open questions

Left out on purpose, to keep this short.

| Question | Why not now | The study that would answer |
| --- | --- | --- |
| Do names on the seam, the vertical line shared by names and values, help to find a result? | both crits already keep the seam to pages that prove something | the same page with and without it, eight people, as in test 2 |
| Is a still group clear with space alone, with no line? | a third form would make test 2 longer | add it to test 2 if the difference between box and line is small |
| In a long form, is a wrong field found and mended faster with a box around each object? | the two readers were near the middle, and it needs a form that works | people asked to mend the third disk of four, in both |
| Do people try to use the page behind a dialog? | it needs a working dialog and a real task | count the clicks outside the dialog |
| Does a table of today's height tire people less over a day? | no short test can say | use over weeks |

## To decide

None. `.ai-docs/topics/design.md` allows only desk research "unless the owner asks". This plan was asked for on the user's behalf, and it starts nothing. The first session is the user's to start, and by starting it the user accepts the thresholds.

## Independent critique

- Level: light, so no critic, as `.ai-docs/critique.md` says of a plan.

## Sources

- The blind crit, `.ai-docs/reports/crits/2026-12-25-design-systems-space-and-shape-alternatives.md`, at `ba0b37c0`: "What kind of conclusion each one is", "To decide", "Proposed direction", "Compared with the internal crit".
- The internal crit, `.ai-docs/reports/crits/2026-12-25-design-systems-space-and-shape-foundations-3.md`, at `5f356ac4`: the register of the 33 rules and what only people can say.
- `.ai-docs/reports/research/2026-12-25-landscape-space-and-shape.md`, at `2b5e8635`: "For and against each rule of today", "Open questions".
- Nielsen Norman Group, read with `curl` on 2026-12-25: "Why You Only Need to Test with 5 Users", 2000-03-19, and "Quantitative Studies: How Many Users to Test?", 2006-06-26.
- WCAG 2.2, success criteria 2.5.5 and 2.5.8, `https://www.w3.org/TR/WCAG22/`, read on 2026-12-25.

Not verified:

- The times of the sessions, which nobody has tried.
- Whether the drawings of the two crits, at one second, are too easy or too hard: try the page on one person first, and do not count that person.
- The measures quoted from the two crits.
