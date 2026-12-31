<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Type

Which style a text takes, and how to set it, on a page, a slide, a sheet, a cover or in a program. A
style says what it is for in its description, in
[`tokens/type.tokens.json`](../tokens/type.tokens.json): here stands what joins several. A web page
takes them as [Text](web.md#text) says, and a program as
[The styles of the text](program.md#the-styles-of-the-text) does.

Nothing checks these rules on your work.

## Take a style, never a size

- **Choose a style by what the text is,** never by how large it should look.
- **No product has a size of its own,** and no style has a variant, as a large or a compact one.
- **Write the words first.** The size comes after them, and changes none.
- **Make a thing stand out by its size and by the space around it,** never by a heavier weight, a line
  of capitals or a box. A weight of 600 is for two texts alone: `type.strong`, for the words that its
  description names, and in a drawing the value over its level, in `type.data`.
- **The face says who speaks,** and never sets a mood:

| Face | Who speaks | Its styles |
| --- | --- | --- |
| Barlow | the name of a whole or of a part, and a claim | `type.nameplate`, `type.title`, `type.heading`, `type.claim.2`, `type.claim.3`, `type.claim.4`, and on a cover `type.claim.unclear` |
| Inter | what explains, a small name, and every other measured value | `type.proof`, `type.body`, `type.strong`, `type.label`, `type.data` |
| Literata | a person | `type.voice` |
| JetBrains Mono | a machine | `type.code` |

## Which style a name takes

The same name changes its style with its place:

| Where it stands | Its style |
| --- | --- |
| at the top of a page, in any medium | `type.title` |
| there, for a person or an idea, in Brand and in a CV | `type.nameplate` |
| over a text of its own, in a row too | `type.heading` |
| in a table or a list, or on a control | `type.label` |
| there, once it is chosen | `type.strong` |
| in a running text, where a reader looks for it | `type.strong` |
| in a drawing, at its level | `type.data` |
| anywhere, as a machine writes it: a path, a command | `type.code` |

Any other name in a running text keeps the style of the text, and so does the address of a source.

## A claim and its proof

- **Only what was measured or verified is a claim,** with its unit and its sample beside it, and its
  method there or one link away. On a slide that decides, the decision is one too. When a result holds,
  and how to say it, is in [A measured result](results.md).
- **The proof chooses the claim.** Count its lines, in `type.proof`, and in a window count them as a wide
  one draws them: two take `type.claim.2`, three `type.claim.3`, four or more `type.claim.4`. On a
  slide count the first part of the label alone: [Its measures](slide.md#its-measures). A value with one
  line of proof is no claim: it stays in the text, or in a table. "Not clear" is a claim as the others,
  and on a cover alone it has a style of its own, `type.claim.unclear`.
- **The style is the most that a claim takes, and it is never cut.** In a page whose text flows, draw it
  smaller where the lines really beside it are less tall, or its place less wide. On a slide it keeps its
  size, and what has no room opens the label: [Where each part stands](slide.md#where-each-part-stands).
- **Over its proof a claim has the size of two lines,** whatever their number. In a window that proof is
  at most 28 rem wide, so that it has two at least.
- **Two values compared are two claims of one size** in a page whose text flows and that does not draw
  them: both take the style of the shorter proof. With a drawing, and always on a cover, a slide or a
  sheet composed as one, the claim is one, their difference: [Say it](results.md#say-it).
- **One thing has the largest size** in what is seen at once: a window, a sheet, a slide or a cover. Two
  claims compared count as one, and two results on a sheet have claims of one size.
- **A claim has proportional figures,** in a pair too.

## A size as it is seen

- **Judge a size as its reader sees it:** a slide at two thirds, in a window of 1280 px, and a cover at a
  third, on a phone 390 px wide. The 36 px in the words of `color.text.primary` and of
  `color.text.display` are of that size.
- **All that is read has 18 px or more,** as ARC asks at its level Gold, so that a proof is as easy to
  read as its claim; and 12 pt or more on a sheet of A4, as the UK government asks of a document. Each
  style has them, and so must the words of a drawing or of a picture that you make smaller. The short
  words of a control that the operating system draws may have 16 px, at weight 500 or more.

## Set a text

- **A line of running text has 80 characters at most,** and 45 to 75 are the aim.
- **From three lines on, the line height is 1.5 or more,** but on a cover. A title, a heading or a
  label may be tighter, as long as no letters touch.
- **Running text starts at one edge.** Never justify it, and never break a word with a hyphen. The figures
  of a column end together, under the end of its name, and in a window a claim ends at the proof beside
  it.
- **Only a link is underlined.**
- **Quotation marks and apostrophes are curly in prose,** “ ” and ’, and straight in code, as in a
  command.
- **The margin at each side is at least the size of the running text.**
- **What a face or a size says, the structure says too,** to who does not see it: a title is a heading
  there, a quote a quote and a command code, in a page, in a program and in a PDF with tags.

## The ink of a style

Each style has an ink of its own, and keeps it. Two may take another, and no other than these:

| Style | The other inks |
| --- | --- |
| `type.label` | `color.text.secondary`, `color.text.disabled`, `color.text.inverse`, `color.state.error`, `color.state.warning`, `color.state.success`, `color.state.info` |
| `type.strong`, on the word that names a state | `color.state.error`, `color.state.warning`, `color.state.success`, `color.state.info` |

Two grounds ask for an ink whatever the style: a highlight, `color.text.inverse`, and an empty field,
for its hint, `color.text.placeholder`. Which one a thing takes is in [Colour](colour.md).
