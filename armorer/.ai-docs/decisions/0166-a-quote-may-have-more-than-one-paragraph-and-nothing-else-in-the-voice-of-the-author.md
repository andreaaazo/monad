<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0166. A quote may have more than one paragraph, and nothing else in the voice of the author

- Status: Accepted
- Date: 2026-12-31
- Area: `design`
- Decided by: user

## Context

- ADR 0096, of the user, calls `type.voice` "the one paragraph where the author speaks". ADR 0081, of the user too, speaks of "a quotation of several paragraphs in Literata", and so did the words of `space.group` and `space.part`. The description of `type.voice` said nothing of it, so who has the package alone found two rules or none.
- **This ADR wins on that line of ADR 0096.** The rest of it stands, and so does ADR 0081.

## Drivers

1. A quote is given as it was said or written: cut to one paragraph, or joined into one, it says something else (inferred, as the reason behind the user's yes).
2. One voice, heard once: the larger serif is noticed because there is little of it (inferred, from "one thing rises", ADR 0030).
3. A rule on one token stands in its description (ADR 0141).

## Options

| Option | A quote stays whole | Little of the voice | The words agree |
| --- | --- | --- | --- |
| Status quo: one paragraph, always | no | yes | no: two distances speak of paragraphs |
| **A quote alone may have more** (chosen) | yes | yes: a thesis, an opening and a judgement keep one | yes, once the three descriptions say it |
| Any text in the voice may have more | yes | no: a page of prose could be set in it | yes |

## Decision

- Chosen (the user decided, 2026-12-31): a quote may have more than one paragraph. A thesis, an opening and a judgement have one.
- Two paragraphs of a quote stand `space.group` apart, two lines, and a title over them `space.part`, four, by ADRs 0079 and 0081. No value changes. A title over one paragraph in the voice stands at `space.group`, as over any text.
- Why it wins: it is the one option that meets the three drivers.
- Details: `.ai-docs/topics/design/type.md`, "The roles"; `.ai-docs/topics/design/space.md`, "The tokens".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | drivers 1 and 3 | the words of `space.group` and `space.part` before this change | no quote were ever longer than a paragraph |
| Any text in the voice | driver 2 | ADR 0096 keeps one size for all that is read but this one | a page of prose by the author were asked for: it asks for a role of its own |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A long quote fills a page with the voice | none: how long is left to who writes | a hope |
| Two paragraphs of a quote look like two texts | two lines between them, the least that ADR 0079 asks of Literata, and four over them | `TestThePageOfSpacePartsTwoTextsAsTheirFacesAsk`, in every medium |

## Confirmation

- `TestOnlyAQuoteInLiterataHasMoreThanOneParagraph`: the three descriptions, in every view, and no other token that speaks of paragraphs in Literata.

## Critique

- `.ai-docs/reports/reviews/2026-12-31-implementation-answers-of-the-user.md`, by one critic with an empty context. It found no fault in the choice. The strongest finding here: `docs/space.md` still gave two lines in Literata to lists and proofs, which that voice may not hold. Accepted: it speaks of the paragraphs of a quote alone. The first driver named a principle that does not say it, and is marked as inferred now.

## Consequences

- A page to copy with a quote of several paragraphs does not exist yet. Who draws the first one looks at it.

## Revisit when

- A text of the author that is no quote needs a second paragraph.
