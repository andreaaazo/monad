<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The survivors in the Go code, one by one

Each fault below was seeded in the code by `faults.go` and made no test of the whole suite fail. *Equivalent* means that nothing anyone can observe changes, for the reason given; *real* means that a test could see it, and none does. Each reason was read in the code at `e673e84e`, and no tool proves it.

| Fault | Where | Change | Kind | Why |
| --- | --- | --- | --- | --- |
| K024 | `internal/dtcg/read.go:116` | number changed: `0` → `1` | equivalent | the slice is set to its length again by the decoding that follows |
| K086 | `internal/contrast/orders.go:21` | number changed: `1e-9` → `1.01e-09` | equivalent | a tolerance for rounding, moved by a hundredth of itself: no gap of any file lies there |
| K143 | `internal/contrast/contrast.go:50` | comparison moved: `<` → `<=` | equivalent | the two differ only when the contrast is exactly the least one, which no pair of bytes gives |
| K179 | `internal/dtcg/decode.go:85` | number changed: `2` → `3` | equivalent | only the order of the turns counts, not their numbers |
| K206 | `internal/oklch/oklch.go:41` | comparison moved: `<=` → `<` | equivalent | the two differ only when a channel is exactly the tolerance away from the edge |
| K208 | `internal/dtcg/read.go:275` | statement left out: `continue` → `nothing` | equivalent | the member that is missing was named already, and that refusal comes first |
| K228 | `internal/views/views.go:84` | refusal swallowed: `fmt.Errorf("order the views: %w", err)` → `nil` | equivalent | putting in order what was just written as JSON cannot fail |
| M0074 | `internal/contrast/contrast.go:45` | comparison moved: `>` → `>=` | equivalent | when the two luminances are equal the contrast is 0 by either way |
| M0085 | `internal/contrast/contrast.go:64` | comparison moved: `<` → `<=` | equivalent | at the threshold itself the amount added is 0 |
| M0094 | `internal/contrast/least.go:44` | number changed: `1` → `2` | equivalent | the sign alone chooses the infinity, not the number |
| M0101 | `internal/contrast/least.go:52` | number changed: `0` → `1` | equivalent | the numbers of a refusal are read by nobody: the error is |
| M0102 | `internal/contrast/least.go:52` | number changed: `0` → `1` | equivalent | the numbers of a refusal are read by nobody: the error is |
| M0352 | `internal/contrast/pairs.go:77` | number changed: `0` → `1` | real | a least contrast between 0 and 1 for what is no text is let in or refused at another edge; the schema holds the edge |
| M0420 | `internal/css/css.go:142` | refusal swallowed: `fmt.Errorf("fill the style sheet: %w", err)` → `nil` | equivalent | filling a fixed template with a value of its own type cannot fail |
| M0501 | `internal/css/css.go:364` | number changed: `1` → `2` | equivalent | any negative precision writes the shortest number |
| M0515 | `internal/css/css.go:392` | number changed: `0` → `1` | equivalent | the loop above has just refused the lists that are not equal, so any of them is the first |
| M0590 | `internal/css/values.go:245` | number changed: `0` → `1` | real | a line one pixel wide or less would no longer be a width; no token of ours has one |
| M0592 | `internal/css/values.go:252` | number changed: `1` → `2` | equivalent | any negative precision writes the shortest number |
| M0595 | `internal/dtcg/color.go:17` | number changed: `64` → `65` | equivalent | every size but 32 is read as 64 |
| M0605 | `internal/dtcg/color.go:58` | number changed: `1` → `2` | equivalent | the sign alone chooses the infinity, not the number |
| M0612 | `internal/dtcg/color.go:72` | number changed: `0` → `1` | equivalent | the fault was added just above, so the number is thrown away with the file |
| M0615 | `internal/dtcg/color.go:90` | number changed: `0` → `1` | equivalent | the slice is set to its length again by the decoding that follows |
| M0633 | `internal/dtcg/color.go:114` | number changed: `1` → `2` | equivalent | the sign alone chooses the infinity, not the number |
| M0672 | `internal/dtcg/decode.go:69` | refusal swallowed: `errNull` → `nil` | equivalent | the decoder refuses a function that read nothing, so a null is refused all the same |
| M0726 | `internal/dtcg/document.go:195` | statement left out: `continue` → `nothing` | real | of two invalid references in one document, another one may be named; the document is refused either way |
| M0762 | `internal/dtcg/document.go:268` | statement left out: `continue` → `nothing` | equivalent | the reference was refused already, and that refusal comes first |
| M0821 | `internal/dtcg/dtcg.go:190` | refusal swallowed: `&Error{Kind: Read, File: name, Err: closing}` → `nil` | equivalent | closing a file that was only read does not fail, and no test can make it |
| M0864 | `internal/dtcg/open.go:139` | comparison moved: `<` → `<=` | real | no test leaves out the first file of the document, only later ones |
| M0865 | `internal/dtcg/open.go:139` | number changed: `0` → `1` | real | no test leaves out the first file of the document, only later ones |
| M0884 | `internal/dtcg/permutations.go:41` | arithmetic swapped: `*` → `/` | equivalent | the room set aside for a list, not its content |
| M0896 | `internal/dtcg/read.go:67` | number changed: `0` → `1` | equivalent | the slice is set to its length again by the decoding that follows |
| M0948 | `internal/dtcg/read.go:243` | number changed: `0` → `1` | equivalent | the fault was added just above, so the number is thrown away with the file |
| M0950 | `internal/dtcg/read.go:247` | number changed: `0` → `1` | equivalent | the fault was added just above, so the number is thrown away with the file |
| M1142 | `internal/dtcg/write.go:50` | refusal swallowed: `&Error{Kind: InvalidValue, File: name, Err: err}` → `nil` | equivalent | putting in order what was just written as JSON cannot fail |
| M1158 | `internal/oklch/oklch.go:23` | number changed: `1e-9` → `1.01e-09` | equivalent | a tolerance for rounding, moved by a hundredth of itself: no colour of any file lies there |
| M1161 | `internal/oklch/oklch.go:26` | number changed: `0.0031308` → `0.003162108` | equivalent | between the two limits the two curves differ by 0.002 of a byte, and no byte changes (200,001 values tried) |
| M1162 | `internal/oklch/oklch.go:31` | number changed: `3` → `4` | equivalent | a fourth byte that nobody reads: the writer names the three |
| M1166 | `internal/oklch/oklch.go:41` | comparison moved: `>=` → `>` | equivalent | the two differ only when a channel is exactly the tolerance away from the edge |
| M1185 | `internal/oklch/oklch.go:81` | comparison moved: `<=` → `<` | equivalent | at the limit itself the two curves give the same byte |
| M1285 | `internal/ramp/ramp.go:77` | comparison moved: `<=` → `<` | equivalent | at the peak itself both sides give the peak |
