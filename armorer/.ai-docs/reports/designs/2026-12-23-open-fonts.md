<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of the open fonts, 2026-12-23

- Skill: /progetta
- Commit: `bf58af6`
- Replaces: point 4 of "Plan" of `.ai-docs/reports/systems/2026-12-21-colour-foundations.md`, "The fonts alone", with the steps of its "Governance and doors" and its row of "Tests".

## Summary

- 24 font files of Barlow, Inter, Literata and JetBrains Mono, and the licence text of each family, enter `armorer/fonts/<family>/`: 2,907,221 bytes, byte for byte as each project published them at the commit of a tag. `armorer/fonts/fonts.json` records the origin, tag, commit, licence and SHA-256 of each.
- One Go test compares each file with its SHA-256 and refuses any other font in the whole repository; `REUSE.toml` gives each family its holder and its licence.
- One pull request, the fonts alone. Its push is a one-way door. Level: full, by the rule "a one-way door".

## Goals

A *variable font* is one file that holds every weight of a family. *WOFF2* is the compressed form of a font that browsers read; *TTF* is the plain one. *Tabular figures* are digits of one width, so that numbers line up in a column; the OpenType feature `tnum` turns them on. The *SIL OFL* is the SIL Open Font License 1.1; a *Reserved Font Name* is a name that it lets the author keep from modified copies. *REUSE* is the specification, and the tool, that ask a holder and a licence for every file.

The problem, in the words of the user, translated: bring the files of the four open fonts into the repository, "each with its origin, commit, licence and SHA-256", with no file of DIN Next W1G or Tiempos. Until then no render can take its typefaces from the repository, as `.ai-docs/craft.md` asks, and the foundations of the type cannot start.

| Goal | Met when |
| --- | --- |
| G1. The four families are in the repository, and any weight can be chosen later | the 28 files of "The list" are there, and the test of the hashes is green |
| G2. Each file has its origin, commit, licence and SHA-256 | the schema takes the list and refuses each seeded fault; the check against the origin prints 32 lines `ok` |
| G3. No other font enters, DIN Next W1G and Tiempos first | a font placed anywhere in the repository turns `task test:unit` red |
| G4. The licence is right and complete | `reuse lint` is green, and red without an annotation or without the text |
| G5. Nothing is published before it is checked (ADR 0028) | both checks pass on the machine of the user before the push, and again in CI |

The request, part by part:

| Part | Holds | What the design does |
| --- | --- | --- |
| The four families, with origin, commit, licence and SHA-256 | yes | built here |
| No file of DIN Next W1G or Tiempos | yes, and a list alone does not hold it: a font outside the list would pass (reproduced) | the test reads the whole repository |
| It replaces point 4 of the plan of the colour foundations | yes. Of its steps, ADR 0028 dropped the 53 files and the two placeholder licences. The others stay: the fonts alone, before the renders; both checks before the push; CI repeats them | kept, each with its test |
| The weights come later | yes: whole families keep them open | no weight was asked |
| "Already decided" | yes, but ADR 0028 names the commit where Barlow's licence was read, `dc2940e2e04e`, and that version of Barlow has a fault that no report had seen (Choice 1) | the family stays; its version was asked |

Two questions were asked, both in "To decide": the version of Barlow, and the exact list of files.

## Non-goals

- **Weights, sizes, spacing, and which italic is used:** the foundations of the type.
- **`@font-face`, font tokens, renders, a package for products:** their own increments. Nothing reads the fonts yet but their tests.
- **Subsets, conversions, repairs:** the OFL allows them, but the files would no longer be those of the origin, which is what the list proves.
- **Barlow Condensed and Semi Condensed:** ADR 0031 speaks of the normal width.
- **Updates by a tool:** Choice 8.
- **Full ARC Gold and its Font Weight Test:** they wait for the foundations of the type (`.ai-docs/topics/design.md`, "Open points").

## Choices

Drivers, in order of weight: 1. what is published is certain (principle 17); 2. the fonts serve the signed form and the rules of craft; 3. each fact can be checked at its origin (principle 15); 4. essential (principle 10); 5. a failure is caught at the lowest level (principle 4).

The status quo is one for all the choices: no font in the repository, weighed in Choice 2.

Every trial ran on 2026-12-23 in a scratch copy, with the tools the project pins. "Verified" is read at the source, "reproduced" was run, "inferred" is neither.

### 1. Which version of Barlow

| Option | Certain | Serves the form and the craft | Checked at its origin |
| --- | --- | --- | --- |
| **1.408, tag `v1.408`, `b4726ddf9152` (chosen, the user decided)** | same licence text as the head (reproduced); its 18 TTF are byte for byte those Google Fonts serves (reproduced) | tabular figures of one width in the 18 styles (reproduced); lines a little longer than in the signed renders | a tag |
| 1.422, the head, `dc2940e2e04e`, what the signed renders used (status quo) | yes | **`tnum` broken in the 18 styles**: in Medium the ten digits are 526, 509, 528, 514, 520, 530, 514, 540, 530 and 512 units wide (reproduced) | a commit with no tag |
| 1.422, its tag, `697600fcece1` | yes | the same fault, and an uneven baseline in its web fonts (issue 53; verified) | a tag, whose files differ from the head's under the same version |
| 1.500, the branch `1.5`, `2ca33194d753` | yes | `tnum` repaired, but other vertical measures: 1172 and −472 against 1000 and −200 (reproduced by `Plan`), so every baseline moves | a branch never released |

- **Why it wins:** it is the only released version whose figures line up, and "Data uses tabular figures" is a rule of `.ai-docs/craft.md`. The author wrote of 1.422 "you're right, they broke" (issue 69, 2021), and repaired it only on the branch.
- **What it loses, on driver 2:** it is not what the user signed. Route C was rendered again with both versions; the renders with 1.422 are pixel for pixel the signed ones, so the comparison holds.
  - The heights are equal (capitals 700, x-height 509, line 1000 and −200), so the sizes of ADR 0032, 59, 99 and 139 px, stay.
  - A title is 1.7% longer, "7.34 s" 3.9% (computed with the kerning).
  - At 1440 px, in the CV and on the slide, each line breaks where it did, and the audit of the kit gives the same numbers.
  - **At 390 px the large result falls from 139 to 99 px**: with the margin of its script it needs 332.2 px, and it has 332. The render is below. ADR 0032 already leaves the narrow view to the foundations of the type, so they decide on it.
- **Also against it:** it lacks one character of 1.422, the superscript zero (issue 44). Its hinting, the instructions that fit a glyph to the pixels, is automatic, and users report uneven heights at 12 to 19 px on Windows and macOS (issues 65, 68 and 88); issue 88 says the same of 1.422. Not tried here.
- **Rejected:** 1.422 would win if no figure in Barlow ever stood in a column. 1.500 would win once released: "Revisit when" of ADR 0033.

![Evidence at 390 px, Barlow 1.422 on the left and 1.408 on the right](2026-12-23-open-fonts/evidence-390.png)

![Evidence at 1440 px, the same two versions](2026-12-23-open-fonts/evidence-1440.png)

### 2. Where the files come from

| Option | Certain | Checked at its origin | Essential |
| --- | --- | --- | --- |
| Status quo: no font in the repository | nothing published | nothing | renders cannot start |
| **The repository of each project, at the commit of a tag (chosen)** | the bytes the project published | one address for each file, made from the list | `curl` once |
| Google Fonts, `google/fonts` at `ba5b6e57f9ba` | Inter is another build, 4.001 `git-66647c0bb`; the metadata of JetBrains Mono name 2.305, the file is 2.211 (reproduced) | the recorded commit is not the one of the file | one origin for all |
| The release archives | yes | the archive has no commit; the request asks for one | one more hash, of the archive |
| The files installed on the machine | unknown origin; ADR 0028 left that way | no | no download |
| Submodules, Git LFS, a download in CI | yes | yes | Barlow's repository is about 549 MB; LFS and a download need the network at each run, which ADR 0015 already refused |

- **Why it wins:** the four commits are the ones the four tags name (`git ls-remote`, verified), so one rule and one command check every family.
- **The versions:** Inter 4.1, Literata 3.103 and JetBrains Mono 2.304 are the latest releases, and the ones the signed route used. Inter's files call themselves "4.001": the list records the tag, which the origin can confirm.
- **Rejected for JetBrains Mono:** its head, 2.305, was never released, and changes glyphs and measures. It would win once released, as it brings a variable WOFF2.

### 3. The format

| Option | Certain | Checked at its origin | Lowest level | Essential |
| --- | --- | --- | --- | --- |
| **WOFF2, and TTF for JetBrains Mono, whose tag has no variable WOFF2 (chosen)** | the bytes of the project | all 24 at a commit | Go's standard library cannot read inside a WOFF2 | 2.9 MB, and what a page loads |
| TTF for all (`Plan`'s choice) | the bytes of the project | **the italic of Inter is in no commit**, only in the release archive | a test can read the family and version inside each file | 6.2 MB with the same 24 fonts |
| WOFF2 for all, JetBrains Mono in its static web fonts | yes | yes | as the first | 16 files in place of 2 |
| WOFF2 for all, JetBrains Mono converted here | not the bytes of the project | no | as the first | a tool more |

- **Why it wins:** the request asks a commit for each file, and only this option gives it. In Barlow 1.408, Inter and Literata the WOFF2 draws the same glyphs with the same widths as the TTF (reproduced on every glyph), so nothing is lost.
- **What it loses:** a test that reads the name inside a font. It would catch a font put under a listed name with its hash changed in the list; the check against the origin catches the same, and also another build of the same version, which a name does not show.
- **Would win:** TTF, for a consumer that reads only TTF, such as a native program.

### 4. Which files

| Option | Files, bytes with the licences | Weights open | What it risks |
| --- | --- | --- | --- |
| **Whole families at normal width (chosen, the user decided)** | 24, 2,907,221 | yes, and the italics | 387,724 bytes of title italics that no signed rule uses |
| Without the italics of Barlow (`Plan`'s choice) | 15, 2,519,497 | yes | if a title needs one, the browser slants the letters, or the door opens again |
| Only those of route C | 5, about 1.1 MB | no: Barlow 500 and 600 fixed now | the foundations cannot compare |

- **Why it wins:** the door is what costs, not the bytes. With whole families the foundations choose any weight or italic without a second publication.
- **Would win:** the smaller list, if the bytes weighed more than a second opening of the door.

### 5. Where they live, and under which names

| Option | Cohesion (principle 1) | Essential |
| --- | --- | --- |
| **`armorer/fonts/<family>/`, each file with its name at the origin (chosen)** | a slice of its own: data, schema and test together | the list needs one name for a file, not two |
| `armorer/tokens/fonts/` | mixes the decisions of Armorer with the files of others, under another licence | the same |
| `assets/fonts/` at the root | `../assets/` is old and never read | the same |
| The same folder, with plain names in place of `Literata[opsz,wght].woff2` | the same | a second name for each file, to keep in line |

- **Risk:** brackets and commas in names. Reproduced: `task check`, `task test:unit`, `reuse lint` and Git take them; a page loads one from `url("…")` in quotes (`Plan`, Chromium 159). An unquoted name in a shell is a pattern: `.ai-docs/code/fonts.md` says so.

### 6. The record

| Option | Certain | Checked at its origin | Essential |
| --- | --- | --- | --- |
| **`fonts.json` with `fonts.schema.json`, as `tokens/rules/neutral.json` (chosen)** | refused when a part is missing or misshapen | the address of each file is made from the list | the pattern and the validator are already here |
| `SHA256SUMS`, with the origins in a page | the origin and the commit are prose | by hand | no schema, and `sha256sum` reads it |
| A `REUSE.toml` in each folder, with `SPDX-PackageDownloadLocation` | no hash | by hand | one tool for all, but only half of the record |
| One digest of the folder in the test, as the suite of DTCG has | says that something changed, not what | no | the shortest |
| An SPDX document | yes | yes | a tool that nothing else here needs |

- **What each family has:** `repository`, `version` (the tag), `commit`, `files` and `license`, both from the path at the origin to the SHA-256. The place here is made from the list: the name of the family, then the last part of the path. Nothing is written twice.
- **The licence and its holder are not in the list:** they are in `REUSE.toml`, which `reuse lint` reads; one fact has one place.
- **The keys are in American spelling**, `license`: the shared lint refuses the other in Go.

### 7. The licence of the files

| Option | Certain | Essential |
| --- | --- | --- |
| **`OFL-1.1-no-RFN`, four blocks in `../REUSE.toml` (chosen)** | says the name is free, which the four licence texts confirm: none declares a Reserved Font Name (verified) | one licence text, four blocks |
| `OFL-1.1`, as the replaced plan had | true, but silent on the name (SPDX 3.29.0) | the same |
| A `.license` file beside each font | `task annotate` writes one by itself, with the owner as holder and the AGPL as licence | 28 files more |

- The text is `../LICENSES/OFL-1.1-no-RFN.txt`, from `spdx/license-list-data` v3.29.0, SHA-256 `8eea8287e5876b539670cadb82e99f9a7afddec6f6730811be1daf25d2e9bcfd`.
- Each family also keeps the licence file of its project, since the OFL asks for its notice with each copy.
- `precedence = "override"` stays, as in the block of DTCG: without it REUSE takes sentences of three of the licence files for holders (reproduced).
- **A trademark is not a Reserved Font Name.** Inter, Literata and JetBrains Mono each declare one inside the file (reproduced). It changes nothing for files published as they are; a repaired font would need another name, or an answer on the mark first.

### 8. The checks

| Option | Certain: what it refuses | Lowest level | Essential |
| --- | --- | --- | --- |
| **A Go test in `armorer/fonts/`, with `reuse lint` (chosen)** | a changed byte, a missing file, a font anywhere in the repository, any stray file in a family's folder | unit, 0.07 s, in `task test:unit`: in `task verify` before the push, then in CI | no new tool, task or job |
| `reuse lint` alone (status quo) | not a font in an annotated folder, nor one after `task annotate`: it passes both (reproduced) | static | nothing to build |
| A script in `../tools/checks/scripts/` | the same | static, in `task check` | about 100 lines of the common frame of the scripts, with no tests of their own |
| Font extensions in `.gitignore` | hides the file, and a renamed one passes | none | one line, but a silent one |
| A hook before the push | the same as the test | not versioned, easy to skip | one more thing to install |
| Push rules of GitHub | would refuse before publication | only for private and internal repositories (verified by `Plan`) | not to be had here |

- **How the guard knows a font:** by its content, never its name: `http.DetectContentType` of the standard library has the signatures of TTF, OTF, WOFF, WOFF2, collections and Embedded OpenType. The guard also looks at the start of each base64 text inside a file, where a page can hold a font.
- **What it reads:** each file that Git tracks or would add (`git ls-files --cached --others --exclude-standard`), in the whole repository, `monados/` too, as ADR 0028 speaks of the repository. A file taken off the disk but still in the index is read from the index, since a commit would publish it.
- **False alarms:** none on the 1,905 files of the trial.
- **The origin is checked by a command, not by a test:** a test that needs four outside hosts fails for reasons that are not ours. The command is in "Plan"; it runs at the door and each time the list changes. A committed task would win if fonts changed often.
- **No update by a tool:** Renovate, the bot that updates the pins, cannot fetch the files or compute their hashes, and it would at once propose Barlow 1.422 in place of 1.408. A new version of a font changes the form, so it goes through the design skills.

### The list

What the user approved, exactly. Each file keeps its name in the folder of its family.

**`barlow`**: `https://github.com/jpt/barlow`, tag `v1.408`, commit `b4726ddf91525818e85e5fce111c285b9273d764`.

| Path at the origin | Bytes | SHA-256 |
| --- | --- | --- |
| `fonts/woff2/Barlow-Black.woff2` | 40276 | `a9be7a651c139ec21dcf33176c6b58afeac92c310122b2bcdd533a076592803a` |
| `fonts/woff2/Barlow-BlackItalic.woff2` | 42740 | `98e61134e1a43cf239e2893a6fcb7578ea54a8a127ae7f51b4c7ce2958d7df0b` |
| `fonts/woff2/Barlow-Bold.woff2` | 40640 | `4c34b1c957d21c0e06509eb14076793844250162a50f0c1022da5ed61a3fde0f` |
| `fonts/woff2/Barlow-BoldItalic.woff2` | 43328 | `303ac012d7fab98c6ddf9f96e5944b13e5c02ae6ee031fb742b87eee3a74fe77` |
| `fonts/woff2/Barlow-ExtraBold.woff2` | 40952 | `ced0ea84acb1d408631a54ed5e9adc3aa536124a4a1815c02b2cc109473dcccf` |
| `fonts/woff2/Barlow-ExtraBoldItalic.woff2` | 43548 | `ec4a13104251c58bb7f94218346cb02c5c3ea5da679c55fbc465890c2aa64875` |
| `fonts/woff2/Barlow-ExtraLight.woff2` | 38608 | `eee25a025951e6c942d2434253a70d413ff89134e7ff779808e8934675fde9c8` |
| `fonts/woff2/Barlow-ExtraLightItalic.woff2` | 42736 | `4a665bb91dedf628078e6d55f4bceab9f48124e23fc67a195cce61e8e471d8af` |
| `fonts/woff2/Barlow-Italic.woff2` | 43188 | `8bd3a182a2c98d2b8b6eed90a03d33c692371ce9f35fa6b7510339f518228d49` |
| `fonts/woff2/Barlow-Light.woff2` | 38876 | `d98188593ee1873184080b1cfb39db57324f50e491ceafd654490c050dd8f505` |
| `fonts/woff2/Barlow-LightItalic.woff2` | 43064 | `a55277e9e2a6df43ce293c41f2e8d1d332a60c13f4a7d263f1b53553241839e1` |
| `fonts/woff2/Barlow-Medium.woff2` | 39324 | `bd40dc261535106d6b53677b01323c37cf94e0410b64561d22ebc62c9ef54125` |
| `fonts/woff2/Barlow-MediumItalic.woff2` | 43360 | `db298e4e04a6f60e437f83fa0d295804d0e19a98f0fc2a9049fa470228530386` |
| `fonts/woff2/Barlow-Regular.woff2` | 39164 | `1a9f7be821cc0a9e4245e1324469b156305597ce7f39815f19b97467372d07c4` |
| `fonts/woff2/Barlow-SemiBold.woff2` | 40568 | `c75bcd2c9fe98fc4ee9c7b84375131640360a4a0a7d33c268e6a30bca6a539c0` |
| `fonts/woff2/Barlow-SemiBoldItalic.woff2` | 43412 | `9631e0d6381ac4bcd7517b984fcef4d87137934c0324f9d50c9a08c9d4e251ff` |
| `fonts/woff2/Barlow-Thin.woff2` | 38312 | `e564f9497ca06cba8cd5503e9a490d9ee14e8278d3de91cf8a559560e87af02d` |
| `fonts/woff2/Barlow-ThinItalic.woff2` | 42348 | `3d60dfa7537d4d8890a76d4664e077d270763842a373fe24f74e132b7de39e78` |
| `OFL.txt` | 4377 | `186d750eb496a4c17a76385f82be6aea2ac1cf2de074a811d63786cf374ea73f` |

**`inter`**: `https://github.com/rsms/inter`, tag `v4.1`, commit `e3a3d4c57d5ecc01453a575621882a384c1995a3`.

| Path at the origin | Bytes | SHA-256 |
| --- | --- | --- |
| `docs/font-files/InterVariable-Italic.woff2` | 387976 | `e564f652916db6c139570fefb9524a77c4d48f30c92928de9db19b6b5c7a262a` |
| `docs/font-files/InterVariable.woff2` | 352240 | `693b77d4f32ee9b8bfc995589b5fad5e99adf2832738661f5402f9978429a8e3` |
| `LICENSE.txt` | 4380 | `262481e844521b326f5ecd053e59b98c8b2da78c8ee1bdbb6e8174305e54935a` |

**`jetbrains-mono`**: `https://github.com/JetBrains/JetBrainsMono`, tag `v2.304`, commit `cd5227bd1f61dff3bbd6c814ceaf7ffd95e947d9`.

| Path at the origin | Bytes | SHA-256 |
| --- | --- | --- |
| `fonts/variable/JetBrainsMono-Italic[wght].ttf` | 308888 | `f115aaa12113718c02ce72864fe6823b87241bc23d3e44cf1220155f861063f2` |
| `fonts/variable/JetBrainsMono[wght].ttf` | 303144 | `662a196d58f1183bf2d77428b6d5283fe3f45161ab021bea4036bc98e5cac016` |
| `OFL.txt` | 4399 | `30f0c136e3c88e422d0791acd97238870f9054a9729bc34cf2ff0d4ed8cac4ad` |

**`literata`**: `https://github.com/googlefonts/literata`, tag `3.103`, commit `0c2761b727a1b3a7cffd313c37f0f5163dfc7a63`.

| Path at the origin | Bytes | SHA-256 |
| --- | --- | --- |
| `fonts/webfonts/Literata-Italic[opsz,wght].woff2` | 396760 | `ddfb5600779fccc34c8fc6ff32a1b60a04355e9ae00a230539d852de7e0eb4ee` |
| `fonts/webfonts/Literata[opsz,wght].woff2` | 396224 | `5e50643479bee69e0204164602f830502b0db42bbc29da83edc9980df17e34df` |
| `OFL.txt` | 4389 | `8742963604cd89dc81437811a850018fc03b2bfad686d7422c8235967c87614e` |

## Conflicts

- **Certainty against the smallest publication:** publishing whole families publishes more. Certainty wins: every file has the same licence and the same check, and the second opening of the door is what costs.
- **The signed renders against the rule of the figures:** the rule wins, by the choice of the user; the heights that ADR 0032 stands on do not change.
- **A check that never fails for outside reasons against one that sees the origin:** the first runs always, the second when the list changes.

## Pre-mortem

1. **A test is red, and someone makes it green by changing the hash.** The list then describes a file that is not the origin's, and every offline check passes. Changed: the message of the test says to take the file from its origin again, and each change of the list needs the 32 lines `ok`, which the review runs again.
2. **A commercial font was in the history before the guard ran.** Someone puts the fonts in a folder of a report to make its renders again, as the direction of the type language tells them to, and pushes by hand. Changed: the guard reads the files Git would add, before any `git add`, and the index; and the door asks for one commit. The rest is a hope: nothing on the server can refuse a push to a public repository.
3. **The chosen files do not serve what comes next:** the foundations miss the tighter 1.422, or a product needs TTF. Changed: the version was chosen by the user on renders of their own route, and whole families leave every weight open. A second opening uses the same list, test and command.

## Doors and blast radius

| Choice | Door | Why |
| --- | --- | --- |
| 1, 2, 3, 4: the files published | **one-way** | from the push of the branch they stay in clones, forks and pull requests, and in the history |
| 5, 6: place, names, the shape of the list | two-way until a product reads them; Armorer is 0.x with no consumer (ADR 0011) | a rename in one pull request |
| 7, 8: licence data, checks | two-way | a change of text or of a test |

The one-way door:

- **Migration plan:** the steps of "The door" in "Plan".
- **Backup:** none is needed: nothing is changed or deleted. The copy here is itself the backup of the origin.
- **Test before the release:** the tests of `armorer/fonts/` and `reuse lint`, on the machine of the user before the push; the check against the origin.
- **If a wrong file goes out:** delete the branch, remove the file, ask GitHub to purge it. This limits the harm and does not undo it.

What it reaches:

- **Every checkout** grows by 2.9 MB on 47.8 MB, and Git's packed history by about 2.6 MB (reproduced).
- **The image of monados holds the whole repository** (`../monados/flake-modules/installer.nix`, `repository = inputs.self.sourceInfo.outPath`). The last one published is 2,095,104,000 bytes, and a file of a GitHub release must be under 2,147,483,648: 52,379,648 are left. The fonts add at most 2.9 MB (inferred: no image was built). If one ever passed the limit, `task release:build` refuses it. That image grew by 14.7 MB in the two days before, without the fonts: a fact for monados, not of this design.
- **The tests of the whole repository:** a font added for monados turns the test of Armorer red until the list allows it, on purpose.
- **What would tell the owner:** the job Test of CI, by the name of the file.

## Surface

- Nothing listens, runs with a privilege, gets a permission or holds a secret.
- **It trusts four new origins, once:** the bytes come from four repositories on GitHub. The need: the fonts. The threat: a file changed at the origin or on the way, which a program then parses. The answer: the commit of a tag, and a SHA-256 written here; nothing downloads again after the door. Held by the test of the hashes. A font that was already harmful at the tag is not caught: Barlow's TTF are those of Google Fonts, and the other three come from their own makers (inferred to be enough).
- The test starts `git`, found in the `PATH`, on the files of the repository, only to list and read.

## Data and code

One deployment. The families, their origins and hashes are data, in `fonts.json`. What a font looks like, and that no other may enter, is fixed in the test.

## Tests

All in `armorer/fonts/fonts_test.go` but the last two. Each fault was seeded in the scratch copy and seen red.

| Test | Level | Where it runs | Confirms | Faults seen red |
| --- | --- | --- | --- | --- |
| Each file is the one recorded | unit | the user's machine before the push, CI | 1 to 4, 6 | one byte more in a font; one more in a licence text; a digest changed; a file missing; Barlow 1.422 under the name of 1.408 |
| The repository holds no other font | unit | the same | 8, G3 | a font in the kit of the type language; one renamed `.bin` in `monados/`; one after `task annotate`; one in a family's folder; one staged and taken off the disk; one inside a page; a line of the list missing |
| Each stray is found | integration, on a small Git repository made for the test | the same | 8 | each part of the command and each condition of the guard, taken away one at a time |
| Fonts are known by their content | unit | the same | 8 | a table: six signatures and a page with a font are taken; an image, an empty file and a page with an image are not |
| The schema takes the list, refuses each fault, describes each member | unit | the same | 6 | one fault for each member and each part of each pattern, each changing one part of the real list |
| `reuse lint` | static | `task check`: before the push, then CI | 7 | a family with no block; no licence text; an identifier with no text; a list with no `.license` |
| The check against the origin | by hand, with the network | at the door, and at each change of the list | 1, 2 | another tag, commit, path, repository or digest: each printed `WRONG` |

What was changed or deleted, one value at a time: 102 changes of the schema and 20 of the guard. What no test holds:

- In the schema, its own `$schema` line, which only editors read; and that a tag may start with a number of two digits: no family has one.
- In the test, its two assertions on the real files; the seeded faults show that they work.
- In `../REUSE.toml`, the name of a holder, `precedence`, and an identifier changed for another that the repository also has, such as the AGPL: `reuse lint` stays green (reproduced). The review reads those twelve lines against the licence files.
- `repository`, `version`, `commit` and the folders of a path: only the check against the origin.
- Two files of a family with the same last name: the list would keep one. None has.

What the guard does not see: a font inside an archive (reproduced: it passes) or a PDF; the old forms Type 1 and Apple's `true`, which the standard library does not know; Embedded OpenType inside a page; a font in a commit that a later one of the same branch removed.

## Plan

One increment, `feat(armorer): add the four open font families`. `Plan` proposed two, the guard first. One wins: the guard protects the push only when it runs before it, on the machine, and it does in both; and a guard with no list would be written twice.

| File | What it gets |
| --- | --- |
| `armorer/fonts/fonts.schema.json`, first | draft-07; `$schema` and `families` required, nothing else allowed; the four names as `propertyNames` and `required`; `definitions` for a family and a digest; the patterns: digest `^[0-9a-f]{64}$`, commit `^[0-9a-f]{40}$`, version `^v?[0-9]+\.[0-9]+$`, repository `^https://github\.com/[^/]+/[^/]+$`, a font `^[^/].*\.(ttf\|woff2)$`, a licence text `^[^/]+\.txt$`, exactly one; a description for each member |
| `armorer/fonts/fonts_test.go` | the tests above, in a package with no other code, in the manner of `armorer/tokens/neutral_test.go` |
| `armorer/fonts/fonts.json` | "The list", with sorted keys, as the lint of JSON asks |
| `armorer/fonts/{barlow,inter,jetbrains-mono,literata}/` | the 28 files |
| `armorer/fonts/fonts.json.license`, `fonts.schema.json.license` | as beside `neutral.json` |
| `REUSE.toml` | four blocks, `path = "armorer/fonts/<family>/**"`, with the holder of each licence file: `2017 The Barlow Project Authors (https://github.com/jpt/barlow)`, `2016 The Inter Project Authors (https://github.com/rsms/inter)`, `2020 The JetBrains Mono Project Authors (https://github.com/JetBrains/JetBrainsMono)`, `2017 The Literata Project Authors (https://github.com/googlefonts/literata)` |
| `LICENSES/OFL-1.1-no-RFN.txt` | the text of Choice 7, by its hash |
| `armorer/README.md`, "Foundations" | the files are in `fonts/`, each under the licence beside it |
| `armorer/CLAUDE.md` and `armorer/AGENTS.md`, the same bytes | the row `fonts/` in the Map |
| `.ai-docs/code/fonts.md`, new | what the folder holds; how a font changes; the command below; what the guard does not see; quotes around names with brackets |
| `.ai-docs/overview.md`, `.ai-docs/topics/design.md` | the row of `fonts/`; "Fonts: none is in the repository yet" goes |

No ADR is left to write: ADR 0033 is in the commit of this design. A prototype of the schema, the test and the annotations passed the whole `task check` and `task test:unit` of the trial, the strict lint of Go included.

The check against the origin, from `armorer/fonts/`, with the pinned `jq`:

```bash
jq -r '.families[] | "\(.commit) refs/tags/\(.version) \(.repository)"' fonts.json |
  while read -r commit tag repository; do
    [[ $(git ls-remote "${repository}" "${tag}") == "${commit}"* ]] &&
      printf 'ok %s\n' "${repository}" || printf 'WRONG %s\n' "${repository}"
  done
jq -r '.families[]
  | "\(.repository | sub("github.com"; "raw.githubusercontent.com"))/\(.commit)" as $origin
  | (.files + .license) | to_entries[]
  | "\(.value) \($origin)/\(.key | split("/") | map(@uri) | join("/"))"' fonts.json |
  while read -r digest url; do
    [[ $(curl -fsS "${url}" | sha256sum) == "${digest}"* ]] &&
      printf 'ok %s\n' "${url}" || printf 'WRONG %s\n' "${url}"
  done
```

The door, in order:

1. The user approved the list: "To decide", 2.
2. Download each file from its address of the list into a new, empty folder, never from the fonts of the machine, then copy it in.
3. The check against the origin prints 32 lines `ok` and none `WRONG`.
4. `/revisiona` reads the change before any push.
5. The branch holds one commit more than `origin/main`: `git rev-list --count origin/main..HEAD` prints 1.
6. `task verify`, on the machine of the user, on that commit, with nothing else in the working tree. It holds `reuse lint` and the test of the hashes.
7. Only then the push, joined to step 6 by `&&`. CI repeats both, then the merge.

## Rollout

- **How it takes effect:** with the merge. Armorer has no release and no consumer; the next image of monados carries the files, unused.
- **Old and new together:** nothing reads the fonts, so nothing has to agree.
- **After the merge**, on a fresh clone of `main`: `task armorer:test:unit` is green, and the check against the origin prints 32 lines `ok`. Both only read.
- **The signal to go back:** a `WRONG`; a holder who objects; an image of monados refused for its size. Then revert the pull request. It empties `main`, not the history.

## To decide

| # | Question | Recommended | Answer of the user, 2026-12-23 |
| --- | --- | --- | --- |
| 1 | Which Barlow enters: 1.408, whose figures line up, with lines a little longer and the large result one step smaller at 390 px; or 1.422, as in the signed renders, whose figures never line up? | 1.408 | **1.408** (ADR 0033) |
| 2 | The one-way door: does the user approve the publication, and of which files: whole families (24), without the italics of Barlow (15), or only those of route C (5)? | whole families | **whole families**: the 28 files of "The list" (ADR 0033) |

No line of a skill is proposed: no critic has read this design yet.

## Independent design

One `Plan` subagent designed the same change from the request and the bar alone.

- Plan: options the author did not have: Barlow 1.408; the guard in an increment of its own; a test that reads the names inside each font; fonts inside pages; push rules of GitHub; Renovate with a custom manager. Choices changed: Barlow from 1.422 to 1.408; the guard now sees a font inside a page and any stray file in a family's folder. Cost: 361,496 tokens, 10 minutes.

It agrees on the folder, the list with its schema, the Go test over the whole repository, `OFL-1.1-no-RFN` in `REUSE.toml`, Inter 4.1, Literata 3.103, JetBrains Mono 2.304, and no automatic update. Where it chose otherwise:

| Subject | `Plan` | Here | Why |
| --- | --- | --- | --- |
| Barlow | 1.408 | 1.408, changed | its fault in 1.422 was reproduced here before it was accepted; the author had only seen that the feature exists |
| Format | TTF | WOFF2, but for JetBrains Mono | the italic of Inter in TTF is in no commit. `Plan`'s reason on Barlow, other outlines in WOFF2, is true of 1.422 and not of 1.408 (reproduced) |
| Files | 15, no italic of Barlow | 24 | one opening of the door; the user chose |
| Names inside the fonts | a test reads them | the check against the origin | Choice 3 |
| `repository` fixed in the schema | yes | a pattern | a fact in two places; the check against the origin holds it |
| Increments | two, the guard first | one | "Plan" |
| Signatures | its own list, with Type 1 and Apple's | those of the standard library | a native mechanism before our own (principle 8); the commercial families named are sold as OTF, TTF and WOFF (inferred) |
| The guard over monados | asked to the user | said, not asked | ADR 0028 already speaks of the repository |

What it found against docs in force, verified here:

- `.ai-docs/reports/research/2026-12-23-landscape-open-source-typefaces.md` says that all the title families have tabular figures. It measured Barlow 1.408; the signed renders used 1.422.
- ADR 0028 says that neither Barlow nor Literata moves any more. Barlow's default branch does not; its branch `1.5` has 58 commits more, the last of 2024-08-10. ADR 0033 wins on that line.

One of its facts was out of date: it gave the size of the image of monados from the release before the last.

## Independent critique

Level: full, because the push publishes files that cannot be called back. The two critics of `/revisiona` read this design next; ADR 0033 is marked `PENDING` until then.

## Sources

All read on 2026-12-23.

- The repository at `bf58af6`: `CLAUDE.md`, `README.md`, `.ai-docs/` (overview, principles, sources, critique, craft, design, scripts, tokens), ADRs 0015, 0017, 0019 and 0028 to 0032, the checklist of `/revisiona`, `../REUSE.toml`, `../Taskfile.yml`, `../.github/workflows/ci.yml`, `../tools/checks/`, `../monados/flake-modules/installer.nix`, `../monados/scripts/release/build`.
- The Figma file *Personal Brand → Main*: Brand Foundations and Color Specification. Nothing there bears on font files.
- `jpt/barlow`: tags `v1.408` and `1.422`, the head, the branch `1.5`; issues 44, 53, 65, 68, 69, 71, 88 and 106.
- `rsms/inter` at `v4.1`, with its release archive; `googlefonts/literata` at `3.103`; `JetBrains/JetBrainsMono` at `v2.304` and its head `19371302b95d`.
- `google/fonts` at `ba5b6e57f9ba`: the files and metadata of the four families.
- `spdx/license-list-data` v3.29.0: `OFL-1.1`, `OFL-1.1-RFN` and `OFL-1.1-no-RFN`; their texts are the same.
- REUSE 6.3.0, its code and its run; Go 1.27.5, `net/http/internal/sniff.go` and `cmd/go/internal/test`; `github.com/google/jsonschema-go` v0.4.4.
- fontTools 4.61.1 for the tables of the fonts; Chromium with the tool of the kit of the type language, and `apca-w3` 0.1.9, for the renders.
- Read by `Plan` alone: the FAQ of the OFL, in `silnrsi/font-charis`; the documentation of GitHub on push rules and on removing data, `github/docs`.

Not verified:

- The rendering on Windows, macOS and paper, where Barlow has open reports on heights.
- The growth of a real image of monados.
- The law of trademarks: the design publishes the files as they are.
- The files of DIN Next W1G and Tiempos were never opened: the guard was tried with a free font under another name.
- Who made the four commits: none is signed (verified). What holds them is the tag in the repository of each project.
