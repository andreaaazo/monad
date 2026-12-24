<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Critique of the design of the reader of the type tokens, 2026-12-24

The brief and the reply of the critic, word for word. The verdicts are in
`.ai-docs/reports/designs/2026-12-24-type-token-reader.md`.

The decisions of this work had the numbers 0033 to 0042 when this was written. They shipped as 0093 to 0102, in the same order.

## Brief

Judge a design before it is built. Work in /home/andreaaazo/Dev/monad/.claude/worktrees/type-foundations-landscape (the project is its folder `armorer/`; paths below are from there unless absolute).

The work: the draft at /home/andreaaazo/.claude/jobs/7d294e8a/tmp/reader/critic/draft.md, read whole. Its evidence (a prototype, the default branch, the signed tokens, the text of the format, the scripts) is listed in /home/andreaaazo/.claude/jobs/7d294e8a/tmp/reader/critic/README.md.

The request, as the user gave it: `/progetta .ai-docs/reports/systems/2026-12-24-type-foundations.md 1`, that is, design the first increment of the plan of that report: "`internal/dtcg` reads `fontFamily`, `fontWeight`, `dimension` and `typography`, and keeps `$extensions` whole. The official schemas are already in the default branch." The form of the tokens is signed by the user and is not to be reopened; only how the code reads them is in question. A design only: no code of the project is written in this step.

The bar, read each one before you judge:
- `CLAUDE.md`
- `.ai-docs/principles.md`, whole
- `.claude/skills/revisiona/checklist.md`, whole
- `.ai-docs/code/internal/dtcg.md`, whole
- the ADRs in force of the area: `.ai-docs/decisions/0023-*.md`, `0022-*.md`, `0024-*.md`, `0037-*.md`, `0042-*.md`
- the signed design: `.ai-docs/reports/systems/2026-12-24-type-foundations.md` (its sections on tokens, tests and plan) and its `source/tokens/`

The question: find what is wrong. Each finding with evidence anyone can rerun. Does the design do what was asked, no less and no more? Does each claim hold on its source or in its trial? Is an option missing, or one dismissed without the criterion it loses on? Does the prototype do what the draft says, and is there an input it takes or refuses wrongly? Would the plan, followed as written, leave the default branch green?

Rules: read only; change no file of the repo or of the evidence folder (copy what you change into a new folder of your own under /home/andreaaazo/.claude/jobs/7d294e8a/tmp/reader/critic/). No `WebFetch`, no long test (each command under a minute, at most six processes at once). Never open the code, tests or data of `apca-w3` or of `SAPC-APCA`. Never read `../assets/`. Forge calls only to read. Do not launch other agents.

Reply with your findings, the gravest first, each with: its gravity by the scale of the checklist, the claim or choice it attacks, the evidence (path and line, or the command and its output), how sure you are, and the smallest fix. Then what you checked and found right, in a few lines. If nothing is wrong at a level, say so rather than fill it.

## Reply

- Given: the draft, its evidence folder, the bar (principles, checklist, dtcg doc, ADRs 0022, 0023, 0024, 0037, 0042) and the signed report with its tokens. Not given: the author's verdict. From the forge I read nothing. I could not check that `3d1dd03` is still the head of the default branch: git outside this worktree is refused.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback.
- One slip of mine: I ran `seeds.py .` in the evidence folder. It rewrote `fault/type.tokens.json` with the unseeded text, then stopped because `trialbin` was given as a relative path. That file is scratch, and the script rewrites it at each run. Everything else I changed is in `/home/andreaaazo/.claude/jobs/7d294e8a/tmp/reader/critic/mine/`.

Paths starting with `union/`, `main/` or `spec/` are under `/home/andreaaazo/.claude/jobs/7d294e8a/tmp/reader/`.

**Blocking: none found.** The prototype does the increment asked for. As it stands: ready with fixes (1 to 3).

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | **`Resolve` hands out the document's own memory, so one caller can corrupt every later view.** This attacks G4 ("the bytes of the file come back from `Resolve`, in each view") and Choice 2. Until now `Token` held only values that cannot be changed from outside. `Extensions` (`[]byte`) and `FontFamily` (`[]string`) are now shared with the loaded document, with aliases and with styles that name the family. `Canonicalize`, `Compact`, `Indent` and `Format` of `jsontext.Value` write in place. The CSS and JSON writers of increments 3 and 5 are the natural callers. The draft does not mention it. | important | `union/armorer/internal/dtcg/read.go:182` and `resolve.go:102`. Go 1.27.5, `encoding/json/jsontext/value.go:146`: `*v = append((*v)[:0], e.s.Buf...)`. My trial (`critic/mine/critic_test.go.txt`, `TestCriticShare`) resolves, canonicalizes one token's extensions, sets `family[0]="Evil"`, then resolves again. Before: `{ "z.z":1.50, "a.a":2 } [Inter serif]`. After: `{"a.a":2,"z.z":1.5}:2 } [Evil serif] alias [Evil serif]`. The extensions are no longer valid JSON. | reproduced | A second `Resolve` that returns the file's bytes after the first result was changed |
| 2 | **No test holds G3 in the consumers.** The draft says a rule that names a style is refused as "path that names no color", and that `ramp` refuses an end that is no colour. Its own Tests section gives `contrast` and `ramp` only "the tests of today, moved to `Value`, same values". The 60 broken conditions are all in `internal/dtcg`; `mutate.py` never touches the consumers. This is the fault that made the draft reject option A. | important | In `critic/mine/u2` I replaced the check in `pairs.go` with `color, _ := token.Value.(dtcg.Color); colors[token.Path] = color`, and let `ramp` accept a non-colour end as black. `go test ./internal/contrast ./internal/ramp ./tokens ./cmd/...`: all `ok`. With that edit a rule on `type.body` measures `Lc:106.04… holds=true`, the exact fault Choice 1 cites against A. The compiler does not catch it, since the one-value-discarded form compiles. No `Typography`, `FontWeight` or `Dimension` appears in the tests of either package. | reproduced | A test in the plan that fails under either edit |
| 3 | **An invalid weight word is reported as an unused feature.** This attacks Choice 4 ("a text: `Unsupported` … valid word or not"). It contradicts G2 ("a fault is refused for its own reason, an unused feature by its name") and ADR 0023 ("each fault with a kind of its own, each unused feature as unsupported"). It also contradicts the pattern beside it: `readSpace` gives `InvalidValue` for an unknown colour space and `Unsupported` for a known, unused one. The draft gives no reason. | important | `union/armorer/internal/dtcg/read.go:48-49`, against `color.go:135-138`. Format, "Font weight" (`spec/types.md:108`): other strings, "including ones that differ only in case, are invalid and MUST be rejected". The suite has two fixtures for this rule alone, `format/negative/fontWeight/fontWeight-unknown-string.json` ("super-bold") and `fontWeight-wrong-case.json` ("BOLD"). Both rows end as `Unsupported`, so they do not follow the purpose each fixture states. `"Bold"`, `"400"` and `"{a"` all give `Unsupported … fontWeight as a text`. | reproduced | A recorded reason why this differs from the colour spaces |
| 4 | **An alias of a style loses the style's extensions in silence, and the draft does not name the cost.** The rule is stated ("An alias does not take the extensions of its target"), but G4 promises a refusal where they would be dropped. ADR 0037 plans an alias for each renamed role. Such an alias resolves to a full `Typography` with no ink, figures or trim. No signed token does this today. | minor now, important when the first alias of a style enters | `"a":{"$value":"{b}"}` with `b` a style with extensions gives `Path:a … Alias:b Extensions:null`, no error. | reproduced; its effect on the later writers is inferred | A sentence in the draft that a consumer must follow `Alias` for them |
| 5 | **"A fault inside a value has the path of the part: `type.body.fontSize.unit`" is true for some kinds only.** `MemberType`, `MissingMember` and `UnknownMember` give the owner as path and the member as detail. | minor | `read.go:74`, `:144`, `:150`, `:164`; the prototype's own rows, such as "unit as a number": `Path: "one", Detail: "unit"`. The author's seed prints `MemberType … at type.body: lineHeight`. | verified | None |
| 6 | **The plan leaves out a doc whose code changes.** `internal/contrast/pairs.go` gains a rule and a new error text, but the plan lists only `dtcg.md` and `design.md`. `CLAUDE.md`: "A change to the code rewrites the doc of its path, in the same change". | minor | `main/armorer/.ai-docs/code/internal/contrast.md`, "What would let a pair pass in silence is refused by name", does not say that a path of another type is refused. | verified | The doc already saying so |
| 7 | **The reason for refusing a family as a text does not cover the list.** The draft refuses the text because a forgotten brace would become a font. In a list the same mistake is accepted, and the draft is silent on it. The format allows it, so accepting is defensible. | minor | `["primitive.family.inter"]` resolves as a font. `["{Inter","Inter}"]` is accepted by a test of the prototype, "fonts with one brace". | reproduced | None |
| 8 | **The option tables do not use all the declared weights.** "Reversible 10" has no column in Choice 1. "Consistent" is empty for C. Choice 2 compares two criteria of five. | minor | Draft lines 33 to 42 and 83 to 88. | verified | None |

**Smallest fixes**
1. Clone `Extensions` and each `FontFamily`, the one inside a `Typography` included, where `Resolve` and `Declared` return them. Add a test that changes one result and resolves again.
2. Add one case to `pairs_test.go` (a rule whose token is a style, and one whose ground is) and one to `generate_test.go` (an end that is a weight). Name both in the Tests section.
3. Keep the format's list of weight words: a listed word is `Unsupported`, any other text `InvalidValue`. Change the two rows first, then the counts: own fault becomes 59 of 147. If the author keeps one kind for both, narrow G2 and record the reason.
4. Say in the draft and in `dtcg.md` that a consumer reads the extensions of an alias through `Alias`.
5. Correct the sentence on paths.
6. Add `contrast.md` to the plan.
7. One sentence: a list holds names as written, and the known-family test of increment 2 catches a path.
8. Fill the columns, or drop the weights.

- **Runner-up: the strongest case for the option not chosen.** This is option A in a safer form that the table omits: `Value` unexported, read through `token.Color() (Color, bool)` and one accessor per type. Old readers of `token.Color` fail to compile, as with B. The accessor can return a copy, which closes finding 1 by construction. It loses to B on five accessors against one interface, and on tests in other packages that build tokens by literal. I would still choose B with the clones, but the table should compare B with this form, not only with a public field per type.

**Right as it is**
- Scope: the four types and `$extensions`, nothing of increments 2 to 5. The signed form is not reopened.
- Signed tokens: rerun, "30 views, 390 styles, 0 faults".
- Suite counts: 43 rows changed, own fault 39 to 57, accepted 2 to 11, all recomputed from the manifests.
- Default branch: the prototype passes `go vet`, the shared lint ("0 issues") and every test but `fonts`, which needs git. The generated folder is byte-identical in the two trees. I did not run `task generate:check` itself.
- Mutations: 57 killed, one ends in a panic or timeout (so 58 seen), one survives in `Write` and one does not apply, as the draft says.
- Random tokens: 659 taken, none invalid for the official schema.
- Seeds: each of the six faults is refused at the right place.
- The type rule of an alias: the two passages of the format do disagree as quoted, and the suite's `reference-type-mismatch.json` supports the stricter reading for a token's own type.
- Cycles, a part that names its own style, a part that names a style, and an alias through an untyped token all end in a clear refusal. I found no panic.
- `internal/dtcg` and `internal/ramp` are the same in this worktree and in the copy of the default branch.
- No ADR: ADR 0037 already records that the reader takes the four types and keeps `$extensions`, and ADR 0023 foresaw both. The doors are two-way.
- Not checked: the claims on `exhaustive` and the sum-type directive, and that the CSS branch and this one fail to build together. I read only that `css.go:283` uses `token.Color`.
