<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The usage rules of Armorer, one a line, 2026-12-25

Written by `source/count.py` from `source/rules.psv`, which also checks each reference.
The report beside this folder says what each word of "Held by" means, in "Gap".

## Colour

| # | Rule | ADR | Decided by, state | Held by | Outside | Also in | Agree |
| --- | --- | --- | --- | --- | --- | --- | --- |
| C1 | One violet node in a view, with one meaning: the result, the selection or the origin | 0005, 0007, 0018, 0103 | user, final | value: `color.mark.node` | whole: `tokens:color.mark.node` | colour, design, data | same |
| C2 | Violet is only ever the node: never a text, a fill, a button or a link | 0005, 0007 | user, final | data: `TestBrandColorsServeOnlyTheRolesTheirCardsName` | part: `tokens:color.focus.ring` | colour, design | same |
| C3 | No brand colour means error, warning, success or information | 0005 | user, final | data: `TestBrandColorsServeOnlyTheRolesTheirCardsName` | no | colour | same |
| C4 | Flux Blue draws structure alone: section rules, grids and axes, the frame of a cover, the lines that stay | 0007, 0061 | user, final | data: `TestBrandColorsServeOnlyTheRolesTheirCardsName` | whole: `tokens:color.border.structure` | colour, design, motion | same |
| C5 | Words are in ink; only the word that names a state takes the colour of the state | 0007, 0102 | user, final | data: `TestInkFollowsTheSizeAsSeen`, `TestTextHasTheContrastOfItsSize` | part: `tokens:type.label`; `tokens:type.strong` | colour, type | same |
| C6 | A link has the ink of the words around it and keeps its underline | 0036 | user, final | data: `TestBrowserGivesTheSignedColorsInEveryCombination` | whole: `README:199` | design | same |
| C7 | Copper and violet families are for artwork: no text, control or chart takes them | 0130 | manager, final | data: `TestNoRoleTakesAHueOfTheArtwork` | part: `tokens:primitive.brand.accent` | colour | same |
| C8 | A page or a program reads roles, never a primitive or a step | 0130, 0009 | user, final | given: `TestSheetHoldsTheRolesAndTheLengthsAlone`, `TestViewsHoldTheSignedColorsOfTheRolesAlone` | whole: `tokens:primitive`; `CHANGELOG` | colour, design | same |
| C9 | No product gets a colour, a hue or a face of its own: it varies content and name | 0005, 0030 | user, final | words | no | design | same |
| C10 | Ground and ink of a part are set together, or neither is | 0038 | user, final | words | whole: `README:115` | css.md | same |
| C11 | The state is told by its icon and its word, never by colour alone | 0018, 0048 | user, final | words | whole: `README:268`; `tokens:color.state.error` | colour, icons | same |
| C12 | The word of a state is at weight 500 or heavier | 0018, 0124 | user, final | data: `TestDescriptionsSayTheLightestWeightOfTheirText`, `TestPairsHaveTheWeightsOfTheStyles` | whole: `tokens:color.state.error` | code/tokens | same |
| C13 | Information is ink, with no hue | 0018 | user, final | data: `TestTokensAreTheSignedOnes` | whole: `tokens:color.state.info` | colour | same |
| C14 | A state has no ground of its own | 0080 | user, in revision | words | no | colour | same |
| C15 | A colour is never as strong as Signal Violet | 0005, 0130 | user, final | data: `TestSignalVioletIsTheOnlyStrongColor` | no | colour, design | same |
| C16 | Delete is ink with an error edge; its fill comes only while pressed or in its confirmation | 0007, 0130 | user, final | value: `color.action.destructive.pressed` | whole: `tokens:color.action.destructive.pressed` | colour, design | same |
| C17 | The primary action is an ink fill, one step nearer the page when hovered and one more when pressed | 0018 | user, final | data: `TestRolesKeepTheOrderTheirDescriptionsSay`, `TestGapsHold` | whole: `README:166`; `tokens:color.action.primary.hover` | colour | clash-3 |
| C18 | One choice is marked by the node, several by a check in ink, on the raised face | 0007, 0018 | user, in revision | value: `color.mark.node`, `color.surface.raised` | whole: `tokens:color.surface.raised` | colour | same |
| C19 | Focus is a 2 px ring of ink after a 2 px gap: outside a control, inside a row or a cell | 0018 | user, in revision | value: `color.focus.ring` | whole: `tokens:color.focus.ring` | colour | clash-2 |
| C20 | A ring of focus is never taken away | - | Claude, final | words | whole: `README:202` | tokens/unheld | same |
| C21 | Highlighted or selected text is in reverse, light on ink | 0018 | user, final | data: `TestBrowserGivesTheSignedColorsInEveryCombination` | whole: `README:145`; `tokens:color.surface.highlight` | colour | same |
| C22 | A disabled control loses its fill, dashes its edge and takes the disabled ink | 0018, 0083 | user, in revision | data: `TestBrowserGivesTheSignedColorsInEveryCombination` | whole: `README:187`; `tokens:color.text.disabled` | colour, space | same |
| C23 | A placeholder is a hint, never a plausible value and never the only label of its field | 0018 | user, final | value: `color.text.placeholder` | whole: `tokens:color.text.placeholder` | colour | same |
| C24 | The raised ground is for controls, hovered and selected rows and the plate of a figure, never under body text | 0018 | user, final | value: `color.surface.raised` | whole: `tokens:color.surface.raised` | colour | same |
| C25 | Body text, data and charts stand on the ground of the page | 0007 | user, final | value: `color.surface.page` | whole: `tokens:color.surface.page` | colour, design | same |
| C26 | The secondary ink is for axis titles, heads of tables, ticks and kickers, at weight 500 or heavier | 0018 | user, final | data: `TestPairsHaveTheWeightsOfTheStyles` | whole: `tokens:color.text.secondary` | colour, type | same |
| C27 | Text takes the primary ink up to 36 px as it is seen, the display ink over it | 0102 | user, final | data: `TestInkFollowsTheSizeAsSeen` | whole: `tokens:color.text.primary`; `tokens:color.text.display`; `README:92` | type | same |
| C28 | Text over 36 px stands on the page, never on the raised ground | 0018 | user, final | value: `color.text.display` | whole: `tokens:color.text.display` | code/tokens | same |
| C29 | A text has the contrast that ARC Gold asks for its size and weight, by APCA | 0006, 0034, 0124 | user, final | data: `TestPairsHold`, `TestTextHasTheContrastOfItsSize` | part: `README:283`; `tokens:color.text.display` | design, type, colour | same |
| C30 | A focus mark, an icon and each part of a drawing have Lc 45 or more against what is next to them | 0006, 0044 | user, final | data: `TestPairsHold` | part: `tokens:color.surface.highlight` | design, icons, data | same |
| C31 | A role stands only on the grounds where its pair was measured | 0018, 0024 | user, final | value: `contrast.json` | no | code/tokens | same |
| C32 | Close a confirmation of Delete before printing a page of Brand | 0126 | manager, provisional | told: `TestReadersOfTheStylesAreToldTheirNumbers` | whole: `README:284` | type, design | same |
| C33 | In forced colours the node, a bar, a highlight and a disabled control take the inks of the system | 0018 | user, final | data: `TestBrowserKeepsTheRulesOfTheReadmeInForcedColors` | whole: `README:222` | colour | same |
| C34 | What must keep its ground on paper asks for it by name | 0040 | user, final | data: `TestBrowserGivesTheSignedColorsInEveryCombination` | whole: `README:264` | css.md | same |
| C35 | One series takes the quiet grey of its own role; two to four go from the strongest to the faintest | 0018 | user, final | data: `TestGapsHold` | whole: `tokens:color.data.series`; `tokens:color.data.series.1` | colour, data | same |
| C36 | Each of several series has its label beside it, its marker, and a gap from its neighbours | 0018, 0103 | user, final | value: `color.data.series.1` | whole: `tokens:color.data.series.1` | colour, data | same |
| C37 | Past four series: small multiples, or one series against the rest | 0018, 0103 | user, final | value: `color.data.series.4` | whole: `tokens:color.data.series.4` | colour, data | same |
| C38 | Equal series take a hue only beside their marker and their name | 0131 | manager, provisional | words | no | colour, data | same |
| C39 | Glow and gradients stay in the artwork; logo, text, icons, controls, states and charts are flat | 0005 | user, final | words | part: `README:30` | design | same |
| C40 | An artwork starts from Void Black, keeps the violet for the crests and each halo near its line | 0005 | user, final | words | part: `README:30` | design | same |
| C41 | Where the edge of a native control is too faint, draw your own with the edge of a control | 0038 | Claude, final | words | whole: `README:210` | css.md | same |
| C42 | A part with an ink of its own sets its four states too | 0050 | Claude, final | told: `TestReadmeGivesAPartTheInkOfTheSheet` | whole: `README:293` | css.md | same |
| C43 | Your rules in a layer name `armorer` before them | 0038 | Claude, final | data: `TestBrowserGivesTheSignedColorsInEveryCombination` | whole: `README:118` | css.md | same |
| C44 | A variable or an inherited property that reads a role goes on the element that uses it | 0038 | Claude, final | words | whole: `README:121` | css.md | same |
| C45 | A role is never registered with `@property` | 0038 | Claude, final | words | whole: `README:126` | css.md | same |
| C46 | A native choice or progress bar takes the ink of the primary action, and on paper the one of the browser | 0038 | Claude, final | data: `TestBrowserKeepsTheRulesOfTheReadmeInForcedColors` | whole: `README:151` | css.md | same |

## Context, theme and medium

| # | Rule | ADR | Decided by, state | Held by | Outside | Also in | Agree |
| --- | --- | --- | --- | --- | --- | --- | --- |
| X1 | A view is Brand, Evidence or Product; evidence when nobody says | 0005, 0025 | user, final | given: `TestModifiersAreTheSignedOnes`, `TestBrowserGivesTheSignedColorsInEveryCombination` | whole: `README:28`; `README:404` | design | same |
| X2 | The theme is the choice of the reader, then the one of the system, then light | 0025, 0037 | user, final | given: `TestBrowserGivesTheSignedColorsInEveryCombination` | whole: `README:403`; `README:108` | design | same |
| X3 | The product keeps the theme the reader chose, from one visit to the next | 0006 | user, final | words | no | design | same |
| X4 | Brand is dark in both themes | 0018, 0038 | user, final | given: `TestBrowserGivesTheSignedColorsInEveryCombination` | whole: `README:109`; `README:415` | design, colour | same |
| X5 | Nothing goes inside a section of Brand: no theme and no other context | 0018 | user, final | words | whole: `README:111` | design | same |
| X6 | The theme is chosen with `data-theme`, never with `color-scheme` | 0038 | Claude, final | words | whole: `README:112` | css.md | same |
| X7 | On paper a dark page prints in light, and Brand keeps its black | 0040 | user, final | given: `TestBrowserGivesTheSignedColorsInEveryCombination` | whole: `README:262` | design | same |
| X8 | On paper the four states take the ink of the text | 0048, 0050 | user, final | given: `TestBrowserGivesTheSignedColorsInEveryCombination`, `TestPaperInksTheRolesTheReadmeNames` | whole: `README:266` | design, icons, colour | same |
| X9 | The PDF of a slide or a cover keeps the colours of its states | 0054 | user, final | data: `TestBrowserGivesTheSignedColorsInEveryCombination` | whole: `README:274` | icons, comp | same |
| X10 | What the work is read on decides the medium: a wide or narrow window, a sheet, a slide, a cover | 0053, 0122 | user, final | told: `TestReadersOfTheViewsAreToldEachChoice` | whole: `README:405` | design, type | clash-7 |
| X11 | A program finds a view by its whole input, never by its place | 0117 | manager, provisional | told: `TestViewsSchemaSaysHowAViewIsFound` | whole: `README:398` | views.md | same |
| X12 | A program takes light for a sheet; for a slide or a cover in a file, the theme of who makes it | 0117, 0040 | manager, provisional | told: `TestReadersOfTheTokensAreToldTheThemeOfASheet` | whole: `README:403` | views.md, design | same |
| X13 | Where the reader forces the colours of the system, a program takes those and no view | 0117 | manager, final | told: `TestReadmeTellsAProgramWhatTheFileCannot` | whole: `README:412` | views.md | same |
| X14 | Print a proof before a run of a large black field | 0040 | Claude, final | words | whole: `README:290` | css.md | same |
| X15 | A page of Brand gives its ground to the margins of the sheet, and keeps the margins | 0040 | Claude, final | words | whole: `README:279` | css.md | same |
| X16 | Colour, motion and sound never carry a meaning alone | - | Claude, final | words | part: `README:268` | principles, motion, colour | same |
| X17 | A page works from 320 px, with one column there and text to 200%, with nothing lost | 0031 | user, final | words | no | design, type | same |
| X18 | One density for every product | 0080 | user, in revision | words | no | design, space | same |
| X19 | Where two contexts want different things from a space or a text, Evidence wins | 0080, 0030 | user, in revision | words | no | design, space | same |

## Type

| # | Rule | ADR | Decided by, state | Held by | Outside | Also in | Agree |
| --- | --- | --- | --- | --- | --- | --- | --- |
| T1 | A text takes its style by what it is, never by how large it should look | 0094, 0097 | user, final | words | whole: `README:90` | type | same |
| T2 | `name` opens a page of Brand or a CV: a person or an idea | 0093, 0096 | user, final | value: `type.name` | whole: `tokens:type.name` | type | same |
| T3 | `title` names a whole: a page, a task, a work | 0093, 0096 | user, final | value: `type.title` | whole: `tokens:type.title` | type | same |
| T4 | `heading` names a part, a group or a row | 0093, 0096 | user, final | value: `type.heading` | whole: `tokens:type.heading` | type | same |
| T5 | A claim is only a value measured or verified, with its unit, sample and method, or what a slide decides | 0094, 0069 | user, final | value: `type.claim.2` | part: `tokens:type.claim.2`; `tokens:type.claim.3` | type | same |
| T6 | `voice` is the author in person, in one paragraph | 0030, 0096 | user, final | value: `type.voice` | part: `tokens:type.voice` | type | same |
| T7 | `proof` says what a claim rests on: what was measured, samples, conditions, limits | 0093, 0096 | user, final | value: `type.proof` | whole: `tokens:type.proof` | type | same |
| T8 | `body` is running text | 0093, 0096 | user, final | value: `type.body` | whole: `tokens:type.body` | type | same |
| T9 | `strong` marks the words a reader looks for inside a text | 0093, 0096 | user, final | value: `type.strong` | whole: `tokens:type.strong` | type | same |
| T10 | `label` names a small thing: a control, a column, a state, a byline | 0093, 0096 | user, final | value: `type.label` | whole: `tokens:type.label` | type | same |
| T11 | `data` holds figures to compare, each digit as wide as the next | 0093, 0096 | user, final | value: `type.data` | whole: `tokens:type.data` | type | same |
| T12 | `code` holds commands, paths and identifiers, with no ligatures | 0093, 0096 | user, final | value: `type.code` | whole: `tokens:type.code` | type | same |
| T13 | The step of a claim is chosen by the lines of its proof: two, three or four | 0032, 0096, 0097 | user, final | data: `TestClaimsHaveTheSizeOfTheirProof` | whole: `README:92` | type | same |
| T14 | A value whose proof has one line is no claim | 0101 | user, final | words | whole: `README:92` | type | same |
| T15 | A claim is never taller than its proof | 0032, 0094 | user, final | data: `TestClaimsAreNeverTallerThanTheirWordsSay` | whole: `tokens:type.claim.3` | type | same |
| T16 | A claim takes the least of its step and of the lines really beside it | 0101 | user, final | words | no | type | same |
| T17 | In a narrow window a claim has one size and stands over its proof, at most 28 rem wide | 0096, 0101 | user, final | data: `TestClaimsHaveTheSizeOfTheirProof` | part: `tokens:window.wide` | type | same |
| T18 | In a view one thing at most takes the largest size | 0030 | user, final | words | no | type, design | same |
| T19 | Two things compared are two claims of one size | 0032, 0066 | user, final | words | no | type, comp | same |
| T20 | No product sets a size of its own, nor asks a variant of a role | 0094 | user, final | words | part: `README:90` | type | same |
| T21 | The face says who speaks: Barlow names, Inter explains and holds what is measured, Literata is a person, JetBrains Mono a machine | 0030 | user, final | data: `TestTokensAreTheSignedOnes` | whole: `README:80`; `tokens:primitive.family.inter` | type, design | same |
| T22 | Emphasis comes from size and space, never from capitals, weight or boxes | 0030, 0031 | user, final | words | no | type, design | same |
| T23 | All that is read is at least 18 px, 12 pt on A4; the short text of a control may be 16 px at weight 500 | 0031, 0096 | user, final | data: `TestTextIsLargeEnoughToRead` | no | type, design | same |
| T24 | Text of 12 px is only for what proves nothing, as a byline; no style has it | 0031, 0096 | user, final | data: `TestTextIsLargeEnoughToRead` | no | type, design | same |
| T25 | A line of text has 80 characters at most, 45 to 75 the aim | 0031 | user, final | data: `TestAPageHoldsItsWidestText` | part: `README:322`; `tokens:page.measure` | design | same |
| T26 | Text of three lines or more has a line height of 1.5; a title may be tighter while no letters touch | 0031, 0095 | user, final | data: `TestLinesLeaveRoomToRead` | no | type, design | same |
| T27 | Text starts at one edge, is never justified and never hyphenated | 0031 | user, final | words | no | design | same |
| T28 | Only a link is underlined | 0031 | user, final | words | part: `README:199` | design | same |
| T29 | Up to 24 px no text is spaced tighter than its face | 0031 | user, final | data: `TestTextIsLargeEnoughToRead` | no | design | same |
| T30 | A claim grows with the text of the reader, up to the width of the page | 0096 | user, final | words | no | type | same |
| T31 | In a narrow window a table and a command are read whole, with no scroll to the side | 0098 | user, final | words | part: `tokens:window.seam`; `README:333` | type, data | same |
| T32 | The words are written before the size, and the setting changes none of them | 0094 | user, final | words | no | type | same |
| T33 | In a page the face is named `Inter`, whatever its files say | 0033 | Claude, final | words | whole: `README:83` | code/fonts | same |
| T34 | A size is judged as it is seen: a slide at two thirds, a cover at a third | 0102 | user, final | data: `TestInkFollowsTheSizeAsSeen` | whole: `README:92` | type | same |
| T35 | What a face or a size says is in the markup too | 0031 | user, final | words | no | design | same |
| T36 | A style keeps its own ink: only `label` and `strong` may take another, from a closed list | 0102, 0124 | user, final | data: `TestInkFollowsTheSizeAsSeen` | whole: `tokens:type.label`; `tokens:type.strong` | type | same |
| T37 | A claim has proportional figures, in a pair too | 0096 | user, final | data: `TestTokensAreTheSignedOnes` | no | type | same |
| T38 | The side margins are at least as wide as the text is high | 0031 | user, final | words | no | design | same |

## Space and shape

| # | Rule | ADR | Decided by, state | Held by | Outside | Also in | Agree |
| --- | --- | --- | --- | --- | --- | --- | --- |
| S1 | Half a line parts the parts of one thing, as a claim and its proof or a label and its field | 0083 | user, in revision | data: `TestDistancesAreCountedInLines` | whole: `README:321`; `tokens:space.within` | space | same |
| S2 | One line parts a thing from the next of its kind | 0083 | user, in revision | data: `TestDistancesAreCountedInLines` | whole: `README:321`; `tokens:space.next` | space | same |
| S3 | Two lines part a group from another | 0083 | user, in revision | data: `TestDistancesAreCountedInLines` | whole: `README:321`; `tokens:space.group` | space | same |
| S4 | Four lines part one part of the page from another | 0083 | user, in revision | data: `TestDistancesAreCountedInLines` | whole: `README:321`; `tokens:space.part` | space | same |
| S5 | No distance exists beside the four | 0083 | user, in revision | data: `TestRoleNamesFollowTheGrammar` | no | space | same |
| S6 | Around a group there is at least twice its widest inner gap, or a drawn line | 0081 | user, in revision | words | no | space | same |
| S7 | Space goes around what is tied, never inside it | 0080 | user, in revision | words | no | space | same |
| S8 | A line only where distance would say something false; a frame only for what is pressed, typed in or covers | 0080 | user, in revision | words | part: `tokens:edge` | space | same |
| S9 | At most four lines of alignment in a page of Brand or Evidence | 0080 | user, in revision | words | no | space | same |
| S10 | Names and claims end on one seam, and what is read starts on it | 0082, 0083 | user, in revision | value: `page.names` | whole: `tokens:page.names`; `tokens:window.seam`; `README:333` | space | same |
| S11 | The top bar of a site stands at the margin, never on the seam | 0086 | user, in revision | words | no | space | same |
| S12 | A page changes form at three widths: one column, then values stacked, then wide | 0087 | user, in revision | data: `TestReadmeGivesTheWidthsOfAWindow`, `TestAWindowStacksThenFoldsThenIsNarrow` | whole: `README:330`; `tokens:window.stack` | space, design | same |
| S13 | The place of the text in a page is no measure for a slide or a cover | 0088 | user, in revision | data: `TestTokensAreTheSignedOnes` | whole: `README:64` | space, comp | same |
| S14 | Over 90 rem the page is centred and grows no more | 0083 | user, in revision | value: `page.widest` | whole: `tokens:page.widest` | space | same |
| S15 | Corners are square; only the ring of a choice of one and the node are round | 0083 | user, in revision | words | no | space | same |
| S16 | No shadow outside the artwork: what covers is told by its edge and by blank space | 0080, 0084 | user, in revision | value: `edge.active` | part: `tokens:edge.active` | space | same |
| S17 | What covers stands on the ground of the page | 0084 | user, in revision | words | no | space | same |
| S18 | An edge is 1 px at rest and 2 px under the pointer, in error or over the page | 0092 | user, in revision | value: `edge.rest`, `edge.active` | whole: `tokens:edge.rest`; `tokens:edge.active` | space | clash-3 |
| S19 | What is pressed draws its line twice, with a gap | 0092 | user, in revision | value: `edge.gap` | whole: `tokens:edge.active`; `tokens:edge.gap` | space | clash-3 |
| S20 | A state is never told by a ground alone | 0092 | user, in revision | words | no | space | clash-3 |
| S21 | What answers a click or a touch is at least 44 by 44 px, but for a link in a sentence | 0079 | user, in revision | value: `target.least` | whole: `README:324`; `tokens:target.least` | space, icons | same |
| S22 | Two texts of more than one line stand apart by 250% of the single line of the face | 0079, 0085 | user, in revision | words | part: `tokens:space.group` | space | same |
| S23 | A title over its results stands two lines from them, four over paragraphs in Literata | 0085, 0090 | user, in revision | value: `space.group`, `space.part` | part: `tokens:space.part` | space | same |
| S24 | What covers blanks whole the rows it touches, and counts them again after a scroll | 0091 | user, in revision | words | no | space | same |
| S25 | Behind a dialog the text takes the disabled ink and the edges are dashed | 0084 | user, in revision | value: `edge.off`, `color.text.disabled` | part: `tokens:edge.off` | space | clash-1 |
| S26 | A dialog takes the place of what it is about, or the middle of the window when that is too short | 0089 | user, in revision | words | no | space | same |
| S27 | A menu hangs from the row of the first action, on the side with more room, and scrolls inside | 0089, 0091 | user, in revision | words | no | space | same |
| S28 | A dialog has one edge of 2 px and no veil | 0084 | user, in revision | value: `edge.active` | part: `tokens:edge.active` | space | clash-1 |
| S29 | A text that is read keeps its lines whole; a claim and a name are set by their letters | 0090 | user, in revision | value: `type.claim.3` | part: `schema:trim`; `tokens:space` | space, type | same |
| S30 | An edge that parts, answers or covers is a border or an outline, never a ground or a shadow alone | 0079, 0080 | user, in revision | words | part: `README:381` | space | same |
| S31 | The text size of `html` is never changed | - | Claude, final | words | whole: `README:336` | css.md | same |
| S32 | On paper the margin goes on the sheet, and the page has none | - | manager, provisional | told: `TestReadmeGivesTheMarginOfASheet` | whole: `README:338` | space | same |
| S33 | A value of your own goes on its context, inside the query of a wide window | 0121 | Claude, final | told: `TestReadmeNamesTheLengthThatAContextChanges` | whole: `README:345` | space, css.md | same |
| S34 | A media query on a width says `screen` | 0121 | Claude, final | data: `TestReadmeRulesHoldUnderTheseConditionsAlone` | whole: `README:331` | space | same |

## Motion

| # | Rule | ADR | Decided by, state | Held by | Outside | Also in | Agree |
| --- | --- | --- | --- | --- | --- | --- | --- |
| M1 | What moves is what changed: no spinner, no shimmer, no pulse, nothing on scroll | 0056 | user, final | words | part: `tokens:motion` | motion | same |
| M2 | A wait is said in words, with its measure or the time passed | 0056 | user, final | words | no | motion | same |
| M3 | One change is marked at a time, and a new act ends the one before; when several come at once the words say how many | 0058 | user, final | words | no | motion | same |
| M4 | The lines are for a row added, a result, a message, an answer that opens, a dialog, a thing removed | 0058 | user, final | value: `motion.arrive`, `motion.leave` | part: `README:67` | motion | same |
| M5 | Hover, press, focus, a menu, a tab, a filter, a new page or theme are cuts | 0056, 0058 | user, final | words | no | motion | same |
| M6 | What holds words arrives whole and never fades, but for words over empty ground; no word moves | 0056, 0059 | user, final | value: `motion.fade` | whole: `README:69`; `tokens:motion.fade` | motion | clash-4 |
| M7 | A change takes a whole transition by its name, never a time of its own | 0059 | user, final | value: `motion.arrive` | part: `README:67` | motion | same |
| M8 | Nothing lasts over 300 ms, 200 with less motion, but the signature, 5 s at most | 0057 | user, final | data: `TestMotionsStartAtOnceAndEndInTime` | no | motion | same |
| M9 | Product and Brand move; Evidence is still | 0056, 0060 | user, final | data: `TestReadmeListsWhoMoves` | whole: `README:74` | motion | same |
| M10 | Less motion follows the setting of the system, with no switch of our own | 0055, 0057, 0060 | user, final | data: `TestLessMotionIsTheDoseOfEvidence` | part: `README:76` | motion | same |
| M11 | A printed page, a slide and a cover never move | 0056 | user, final | words | whole: `README:77` | motion, comp | same |
| M12 | Where a line starts at its rest, one that passes is not drawn and one that stays fades in | 0060 | user, final | value: `motion.line.start.1`, `motion.fade` | whole: `README:75` | motion | same |
| M13 | A line keeps 4 px from any letter, icon, ring or edge that is not its own | 0059 | user, final | value: `motion.line.clearance` | whole: `README:72`; `tokens:motion.line.clearance` | motion | same |
| M14 | In a narrow space the three starts shrink together; with less room than the rest, no line | 0059 | user, final | value: `motion.line.start.3` | whole: `tokens:motion.line.start`; `tokens:motion.line.rest.3` | motion | same |
| M15 | The line that passes is ink, the one that stays is structure | 0061 | user, final | data: `TestBrandColorsServeOnlyTheRolesTheirCardsName` | whole: `tokens:color.mark.change`; `tokens:color.border.structure` | motion, colour | same |
| M16 | The lines close on the message, never on the wrong field; a change out of view is said where the reader is | 0058 | user, final | words | no | motion | same |
| M17 | The words say where a row came or went, with a link that brings it into view | 0060 | user, final | words | no | motion | same |
| M18 | What a motion says is in the words too, and reaches a screen reader | 0057 | user, final | words | no | motion | same |
| M19 | A chart does not move between two states of its data | 0055 | user, final | words | no | motion, data | same |
| M20 | No loop, no flash, no blink | 0057 | user, final | words | no | motion | same |
| M21 | Beside an open answer and round a dialog the three lines stay, in place of a shadow | 0058, 0061 | user, final | value: `motion.line.rest.1` | whole: `tokens:color.border.structure`; `tokens:motion.line.rest.1` | motion | clash-1 |
| M22 | The lines are borders, never grounds | 0058 | user, final | words | no | motion | same |
| M23 | The signature plays once in a visit, on the opening page of Brand | 0056, 0059 | user, final | words | no | motion | same |
| M24 | A field of lines stays in Brand, never under words that are read | 0057 | user, final | words | no | motion | same |
| M25 | An act of the reader is answered in the next frame, and what leaves is never slower than what came | 0056 | user, final | data: `TestWhatLeavesIsNeverSlowerThanWhatArrives` | part: `tokens:motion.leave` | motion | same |

## Icons

| # | Rule | ADR | Decided by, state | Held by | Outside | Also in | Agree |
| --- | --- | --- | --- | --- | --- | --- | --- |
| I1 | An icon enters only with a task: a state, an action that repeats, where something leads or its order | 0042 | user, final | words | no | icons | same |
| I2 | Its word stands beside it; only search and close may stand alone, in Product, where the word has no room | 0042 | user, final | words | no | icons | same |
| I3 | No icon on a menu entry, a title or a button that is there once | 0042 | user, final | words | no | icons | same |
| I4 | An icon has the ink of its word, in forced colours too, and is never violet | 0042, 0046 | user, final | words | no | icons, colour | same |
| I5 | An icon is 1 em, beside Inter at 400 or 500 only | 0046 | user, final | words | no | icons | same |
| I6 | An icon stands before its word; after it only what leads on, but in a column of numbers | 0045, 0052 | user, final | words | no | icons | same |
| I7 | An icon stands 0.4444 em from its word, and hangs where it opens a block | 0046, 0051 | user, final | words | part: `tokens:space.within` | icons | same |
| I8 | The four states have four signs: solid octagon, triangle, ring, low board; only the error is solid | 0045, 0049 | user, final | words | no | icons | same |
| I9 | Every other icon comes from one set, Atlassian's; no second set | 0041, 0043 | user, final | words | no | icons | same |
| I10 | No icon in Brand, and no logo of others: GitHub, LinkedIn and email are words | 0042 | user, final | words | no | icons | same |
| I11 | The control of an icon alone is at least 44 by 44 px, and no stroke is under 1.25 px | 0044 | user, final | words | part: `tokens:target.least` | icons | same |
| I12 | An icon that repeats its word is hidden from assistive technology; one that adds a meaning says it in words | 0044 | user, final | words | no | icons | same |
| I13 | An icon grows with its text to 200%, and leaves when there is no room for both | 0042, 0044 | user, final | words | no | icons | same |
| I14 | An icon has one meaning everywhere, and is named by it | 0042, 0047 | user, final | words | no | icons | same |

## Charts and tables

| # | Rule | ADR | Decided by, state | Held by | Outside | Also in | Agree |
| --- | --- | --- | --- | --- | --- | --- | --- |
| D1 | Every run is drawn, or its range written: a repeated result always shows its spread | 0103 | user, final | value: `data.run.thickness` | part: `README:366`; `result:/definitions/runs` | data | clash-6 |
| D2 | A claim, its step and its node come only where a stated rule says the result holds | 0103, 0110 | user, final | data: `TestEveryWordIsTrueOfWhatWasFound` | whole: `README:369`; `tokens:mark.node` | data | same |
| D3 | A comparison starts at zero | 0103 | user, final | value: `data.plot.height` | part: `tokens:data.plot.height` | data | same |
| D4 | A small difference gets a second drawing, never a cut scale | 0103 | user, final | words | no | data | same |
| D5 | A trend may leave zero, and says so in words | 0103 | user, final | words | no | data | clash-5 |
| D6 | A win, a loss and "not clear" have the same size, weight and place, but for a cover | 0103, 0109 | user, final | words | no | data | same |
| D7 | Runs are level lines from the lowest to the highest; in a trend, by date | 0104 | user, final | value: `data.run.thickness` | part: `README:366` | data | same |
| D8 | The step joins the two medians, or means, that the claim compares | 0104, 0105 | user, final | value: `data.step.thickness` | whole: `README:369`; `tokens:color.data.step` | data | same |
| D9 | A difference that misses the rule by size gets a short step that stops at what the rule asks | 0106 | user, final | value: `data.step.thickness` | whole: `README:369`; `tokens:data.step.thickness` | data | same |
| D10 | The value stands over its line, the name under the lowest run, the unit, the order and the better way at zero | 0104, 0114 | user, final | words | no | data | same |
| D11 | A legend only where a name has no room | 0103 | user, final | words | part: `tokens:color.data.series.1` | data | same |
| D12 | A grid only where the values are not written, in one direction | 0103 | user, final | words | no | data | same |
| D13 | One form in the text: a chart to judge, a table to find, a sentence for one or two values | 0103 | user, final | words | no | data | same |
| D14 | A chart has a short text with claim, unit and runs, and its data as a table, there or a step away | 0103 | user, final | words | no | data | same |
| D15 | No mark is faded with opacity | 0103 | user, final | words | no | data | same |
| D16 | One run and two outcomes take no claim | 0109 | user, final | data: `TestEveryWordIsTrueOfWhatWasFound` | no | data | same |
| D17 | A difference is said in per cent while it rounds under a hundred, from there in its unit | 0111 | user, final | data: `TestEveryWordIsTrueOfWhatWasFound` | no | data, comp | same |
| D18 | The difference of two shares is said in points | 0111, 0118 | user, final | refused: `TestReaderRefusesByName` | part: `README:497`; `result:/definitions/unit` | data | same |
| D19 | A chart says the same in grey | 0103 | user, final | words | part: `README:267` | data | same |
| D20 | A row of a table has a step and no node | 0107 | manager, final | words | no | data | same |
| D21 | Runs, step, zero and node have one role of colour each | 0105 | user, final | data: `TestGapsHold` | whole: `README:379` | data, colour | same |
| D22 | Step, zero and grid are drawn as borders | 0105 | Claude, final | words | whole: `README:381` | data, css.md | same |
| D23 | A run is a third of the text thick, and thinner only where runs are many | 0106 | user, final | data: `TestARunIsAThirdOfTheText` | whole: `tokens:data.run.thickness`; `tokens:data.run-small.thickness` | data | same |
| D24 | Everything is read without touching; interaction may only add | 0103 | user, final | words | no | data | same |
| D25 | A form that is not a bar, a line or a table says in one line how it is read | 0103 | user, final | words | no | data | same |
| D26 | In a README a chart is one image, light and dark, made for the narrowest column, its words in the text too | 0103 | user, final | words | no | data | same |
| D27 | A trend steps from the median of its first values to the one of its last, and the page writes the rule | 0108, 0112 | user, final | data: `TestReaderJudgesEachExample` | part: `README:443`; `result:/definitions/claimed` | data | same |
| D28 | On a row, an image or a cover a colon parts a name from its value | 0114 | user, final | words | no | data | same |
| D29 | Up to five runs every value is written where it has room; past that the level and the range | 0103 | user, final | words | no | data | same |
| D30 | The direction of a difference is a sign on a page and in a table, a word on a canvas | 0111 | user, final | words | no | data | same |

## A result as data

| # | Rule | ADR | Decided by, state | Held by | Outside | Also in | Agree |
| --- | --- | --- | --- | --- | --- | --- | --- |
| R1 | A result is one of five kinds, with the members of its kind and no other | 0110 | user, final | refused: `TestSchemaRefusesWhatLeavesTheContract` | whole: `README:433` | data, code/results | same |
| R2 | At most three things, and the first is the one the others are compared with | 0110 | user, final | refused: `TestSchemaRefusesWhatLeavesTheContract` | whole: `README:434` | data | same |
| R3 | A pair has as many runs of one as of the other, in the same order | 0107, 0110 | user, final | refused: `TestReaderRefusesByName` | whole: `README:437` | code/results | same |
| R4 | The runs of an outcome fall in two groups with nothing between | 0110 | user, final | refused: `TestReaderRefusesByName` | whole: `README:436` | code/results | same |
| R5 | A trend claims with a rule, a statistic and three values at least at each end | 0112 | user, final | refused: `TestSchemaRefusesWhatLeavesTheContract` | whole: `README:443` | data | same |
| R6 | "Most" is said only where the numbers give it | 0118 | manager, provisional | refused: `TestReaderRefusesByName` | whole: `README:444` | code/results | same |
| R7 | A result says what was measured, and the conditions it holds under | 0075, 0114 | user, final | refused: `TestSchemaRefusesWhatLeavesTheContract` | whole: `README:429`; `result:/definitions/conditions` | data, comp | same |
| R8 | A condition is written in the words of the document that says how it was measured, a virtual machine too | 0115 | manager, final | words | part: `README:519` | data | same |
| R9 | No text takes a word that compares: the runs say who wins | 0118 | manager, provisional | refused: `TestEachTextRefusesTheWordsThatTheDataSays` | whole: `README:453` | data | same |
| R10 | A condition or a phrase takes no half, all, every or most | 0118 | manager, provisional | refused: `TestEachTextRefusesTheWordsThatTheDataSays` | whole: `README:458` | data | same |
| R11 | A word of time only of a time, a word of speed only of a rate | 0118 | manager, provisional | refused: `TestTitleKnowsATimeAndARateByTheUnit` | whole: `README:466` | data | same |
| R12 | A title compares once, with a pair of words that its unit allows, the higher value first | 0118 | manager, provisional | refused: `TestReadmeListsThePairsThatATitleTakes` | whole: `README:472` | data | same |
| R13 | No title says best, worst, highest or lowest | 0118 | manager, provisional | refused: `TestEachTextRefusesTheWordsThatTheDataSays` | whole: `README:478` | data | same |
| R14 | Before its two words a title names only the thing compared, after them only the first | 0118 | manager, provisional | refused: `TestReaderRefusesByName` | whole: `README:479` | data | same |
| R15 | No figure is typed that the result does not hold | 0070, 0118 | user, final | refused: `TestReaderRefusesByName` | whole: `README:502` | data, comp | same |
| R16 | Every run is given, in the order measured; what has none says why | 0110, 0116 | user, final | refused: `TestSchemaRefusesWhatLeavesTheContract` | whole: `README:505` | code/results | same |
| R17 | A share has the unit %, and the measure says of what | 0118 | manager, provisional | refused: `TestReaderRefusesByName` | whole: `README:507` | data | same |
| R18 | The decimals are computed; typed ones that hide what was measured are refused | 0110, 0118 | manager, provisional | refused: `TestReaderRefusesByName` | whole: `README:508` | data | same |
| R19 | Two things never share a name | 0116, 0118 | user, final | refused: `TestReaderRefusesByName` | whole: `README:513`; `result:/definitions/name` | code/results | same |
| R20 | A result names its statistic, median or mean, and the rule by which a difference holds | 0110 | user, final | refused: `TestSchemaRefusesWhatLeavesTheContract` | whole: `result:/definitions/statistic`; `result:/definitions/rule` | data | same |
| R21 | Things and conditions have a short name for a cover | 0116 | user, final | value: `result.schema.json` | whole: `result:/definitions/short`; `result:/definitions/conditions/items/properties/short` | data | same |
| R22 | A bracket or a brace only marks what the data fills | 0116, 0118 | manager, provisional | refused: `TestSchemaRefusesWhatLeavesTheContract` | whole: `README:500` | code/results | same |
| R23 | The marks of a trend are in the order of time or of load | 0110 | user, final | words | whole: `README:522` | code/results | same |
| R24 | Two systems of monados are judged by runs apart and 10%, never by a limit between two dates | 0119 | manager, final | words | part: `result:/definitions/rule/properties/least` | data | same |
| R25 | A title for a result that does not hold is prose: a person reads whether it is true | 0118 | manager, provisional | words | whole: `result:/definitions/title` | data | same |

## Covers, slides, A4

| # | Rule | ADR | Decided by, state | Held by | Outside | Also in | Agree |
| --- | --- | --- | --- | --- | --- | --- | --- |
| K1 | A piece holds the whole claim or none: finding, comparison, unit, sample and limits | 0062 | user, final | words | part: `README:31` | comp | same |
| K2 | Proof or artwork, never both: a cover with a result has no artwork | 0062 | user, final | words | no | comp | same |
| K3 | Monad signs each piece; a deck and an A4 page carry the name of the owner too | 0062 | user, final | words | no | comp | same |
| K4 | What does not fit leaves in one order: the artwork, the shape, the method | 0062 | user, final | words | no | comp | same |
| K5 | One subject in a piece that proves | 0062 | user, final | words | no | comp | same |
| K6 | Claim, axis and name stay in one place from slide to slide | 0062, 0063 | user, final | value: `layout.margin`, `layout.thing` | no | comp | same |
| K7 | The claim starts at the left edge over its shape; its label is one column beside them | 0063, 0064 | user, final | value: `layout.thing` | part: `README:44`; `tokens:layout.thing` | comp | same |
| K8 | The label keeps one order: what against what, how many and how far, where from, whose | 0063 | user, final | words | no | comp | same |
| K9 | A thin line goes from the claim to the node and down to the two levels, four times as wide between them | 0064, 0067 | user, final | data: `TestMeasuresOfEachCanvasAddUp` | whole: `README:45`; `tokens:mark.tie` | comp | same |
| K10 | A claim names the difference its drawing measures; a number compared with nothing is no claim | 0070 | user, final | words | no | comp | same |
| K11 | "Not clear" has no node and no thick line, and on a cover stands on one row, smaller than a win | 0073, 0076 | user, final | data: `TestClaimsHaveTheSizeOfTheirProof` | part: `tokens:type.claim.unclear` | comp, type | same |
| K12 | An A4 page has a title over its findings, and two findings have claims of one size | 0066 | user, final | words | no | comp | same |
| K13 | The cover of a page with a result shows the value, what it is compared with, sample and conditions | 0100 | user, final | words | no | comp, type | same |
| K14 | A slide that decides shows its decision as a claim; the slide of a method keeps its title | 0069 | user, final | value: `type.claim.2` | part: `tokens:type.claim.2` | comp, type | same |
| K15 | A result in pairs is one line for each difference over a zero that means "no difference" | 0074, 0107 | user, final | words | no | comp, data | same |
| K16 | On a cover the condition comes before the statistic, and the other thing has its own name | 0075 | user, final | words | no | comp | same |
| K17 | On an opening the artwork takes the column of the thing and goes dark before the title | 0068 | user, final | words | no | comp | same |
| K18 | Invented work says "Sample: invented data" and is never published as work | - | user, final | words | no | comp | same |
| K19 | What follows from the seven measures is computed: gutter, axis, thick line | 0065 | user, final | data: `TestMeasuresOfEachCanvasAddUp` | whole: `README:46` | comp | same |
| K20 | A page whose text flows never takes the margin of a composed one | 0078 | user, final | words | whole: `README:49` | comp | same |
| K21 | The groups of a label stand one line apart, on a cover half a line | 0072, 0077 | user, in revision | value: `space.next`, `space.within` | no | comp, space | same |
| K22 | A canvas takes no measure of a page that flows | 0113, 0132 | Claude, final | data: `TestTokensAreTheSignedOnes` | whole: `README:55`; `schema:media` | comp, data | same |
| K23 | Three things, a yes or a no, and a single run each have no piece | 0110 | user, final | words | no | comp | same |
| K24 | The sentence of a piece comes from its data, and a person reads each once | 0070, 0114 | user, final | words | no | comp, data | same |
| K25 | A cover says at its zero in which order its runs stand | 0114 | user, final | words | no | comp, data | same |
| K26 | A brand work is the artwork whole, with the name in its quiet part and none on a phone | 0063 | user, final | words | no | comp | same |
| K27 | The initials stay inside the line pattern; the upper left is clear on the main display, the second has no mark | 0004 | user, final | words | no | figma | one |
| K28 | The line of a level is drawn as structure on a canvas, as the step on a page | 0106 | user, final | words | part: `tokens:color.data.step` | data | same |
| K29 | A value stands on its level, covers no run and is nearer to its own level than to any other | 0072 | user, final | words | no | comp | same |
| K30 | On a canvas two groups of runs are parted by one empty lane | 0072 | Claude, final | words | no | comp | same |

## Life of the system

| # | Rule | ADR | Decided by, state | Held by | Outside | Also in | Agree |
| --- | --- | --- | --- | --- | --- | --- | --- |
| G1 | Only the four open families; no other font enters the repository | 0028, 0033 | user, final | refused: `TestTheRepositoryHoldsNoOtherFont` | part: `README:80` | design, code/fonts | same |
| G2 | A need never becomes a local value: it names its view, the missing role and why the others fail | - | user, final | words | no | design | same |
| G3 | A copied rule of the README is checked again when the changelog names it | - | Claude, final | words | whole: `README:137` | code/tokens | same |
| G4 | From 1.0.0 a name changes only through an alias kept for one major version | 0011, 0012 | user, final | words | no | design | same |
| G5 | A changed size of a text is a minor version, a changed colour a patch | 0099 | user, final | words | no | design, type | same |
| G6 | A name says the role: never a hue, a size, a face or a product | 0009, 0013, 0097, 0105 | user, final | data: `TestRoleNamesFollowTheGrammar` | no | design | same |
| G7 | Each change to a name, a value or a meaning has its line in the changelog | 0011 | user, final | data: `TestChangelogNamesTheRoles`, `TestNewestReleaseSaysWhichNamesStand` | whole: `CHANGELOG`; `README:41` | code/tokens | same |

## Words

| # | Rule | ADR | Decided by, state | Held by | Outside | Also in | Agree |
| --- | --- | --- | --- | --- | --- | --- | --- |
| W1 | Technology is told by substance and evidence, never by slogans or superlatives | 0004, 0005 | user, final | words | no | design, figma | same |
| W2 | A technical claim stands on real data, code or measures; abstract images stay apart from charts | 0004, 0005 | user, final | words | no | design, figma | same |
| W3 | Everything is written in English | - | user, final | words | no | design | same |
