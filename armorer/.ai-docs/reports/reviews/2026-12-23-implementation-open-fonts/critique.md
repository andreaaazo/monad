<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the open fonts, increment 1, 2026-12-23: the trial

A part of `.ai-docs/reports/reviews/2026-12-23-implementation-open-fonts.md`. It holds, word for word, the brief and the reply of the mutation trial. The verdicts are in the report.

## Brief M

You run a mutation trial on a test that guards a public repository against fonts. Its job: no font file, commercial above all, may reach a push. Your job: make four to six small faults in it that a careless edit could make, each alone (a value changed, a condition inverted or dropped, an element left out, a call replaced by a like one), run the unit tests on each, and tell which test failed or that the fault survived.

Your own copy is the clone `/home/andreaaazo/.claude/jobs/fe8f21ec/tmp/mutation/repo`. Work only there: write nothing anywhere else, never in `/home/andreaaazo/Dev`. The change under trial is its last commit: `armorer/fonts/fonts_test.go`, one file, which holds both the guard (the functions at its end) and the tests that hold it.

Read first, in the clone: `armorer/CLAUDE.md`, `armorer/.ai-docs/principles.md`, "Tests" of `armorer/.claude/skills/revisiona/checklist.md`, finding 1, 3, 6 and 9 of `armorer/.ai-docs/reports/reviews/2026-12-23-design-open-fonts.md`, then the file.

Run the tests from `armorer/` with `MISE_TRUSTED_CONFIG_PATHS=/home/andreaaazo/.claude/jobs/fe8f21ec/tmp scripts/test`. Restore the file after each fault (`git checkout -- .`). To seed a fault in the repository instead, any file that starts with the bytes `wOF2` counts as a font; remove it afterwards.

Choose the faults you think are the likeliest to survive and the most harmful: a font that would then pass in silence. Prefer faults in the guard to faults in its tests. Beside the faults, say in at most three remarks what else you saw wrong: a font the guard should see by its own words and does not, a false alarm, a state of the repository where it breaks. Each with the command that shows it.

Rules: no `WebFetch`, no long test, no command over a minute, no push, no privileges. Do not fix anything.

Return, in English:

| # | Fault (the exact change) | Result: the test that failed and its message, or "survived" | What a survivor would let through |
| --- | --- | --- | --- |

Then the remarks, numbered R1 to R3, each with its command and output.

## Reply M

**Verdict: all six reported faults survived.** I picked them as the likeliest survivors. The fixtures never show the guard a quoted base64 text, an OpenType-flavoured WOFF or WOFF2, a file over 512 bytes, or an untracked font in an untracked folder.

- **How each was run:** alone, with `scripts/test` from `armorer/`, then restored. The unmodified guard is green.
- **How each survivor was proved:** I seeded a font in the clone. The unmodified guard refused it (`fonts_test.go:27: … holds a font`, FAIL). With the fault, the same seed gave `ok`.
- **Seeds:** a real free font, `/usr/share/fonts-comic-neue/woff2/ComicNeue-Regular.woff2`, whose first bytes are `wOF2OTTO`. Only fault 6 used a hand-made header.

All faults are in `armorer/fonts/fonts_test.go`.

| # | Fault (the exact change) | Result | What a survivor would let through |
| --- | --- | --- | --- |
| 1 | Line 171, the class before the start: `[^0-9A-Za-z+/]` → `[\s,]` | survived | Every font in a quoted string, such as `{"font": "d09GMk9U…"}` in JSON or JavaScript. This is the case of finding 3 again. The only row with a quote is "start of a font alone", which wants `false`; no row wants `true` for a quoted font. |
| 2 | Line 171, the class after the start loses its digits: `[0-9A-Za-z+/]{3}` → `[A-Za-z+/]{3}` | survived | Every base64 WOFF2 or WOFF with OpenType (CFF) outlines. `wOF2OTTO` encodes to `d09GMk9U…`, with a `9` in the three characters checked. The WOFF and WOFF2 fixtures only use `\x00\x01`, which gives `gAB`. |
| 3 | Line 163, only the start of each file is read: `holdsFont(readListed(t, root, name))` → `holdsFont(readListed(t, root, name)[:min(512, len(readListed(t, root, name)))])` | survived | Any font inside a page or style sheet after byte 512 (seed: a 600-character comment, then the `@font-face` source). Every fixture is shorter than 512 bytes. |
| 4 | Line 160, one option added: `"--others", "--exclude-standard"` → `"--others", "--directory", "--exclude-standard"` | survived | Every font in a new folder not yet added (seed: `armorer/new-fonts/a.woff2`). Git then lists the folder, not its files. It would be seen again once tracked. The only untracked fonts in the fixtures sit at the root. |
| 5 | Line 171, `=` added to the class before the start: `[^0-9A-Za-z+/]` → `[^0-9A-Za-z+/=]` | survived | A font right after an equals sign: `FONT=d09GMk9U…` in `.env`, ini, properties or shell files. It is an easy slip, since `=` belongs to base64. |
| 6 | Line 181, the edge of the zero byte: `bytes.IndexByte(content, 0) >= 0` → `> 0` | survived | An Embedded OpenType file whose first byte is zero, meaning its size is a multiple of 256, about 1 in 256. The fixture starts with `\x01`, so its first zero is at index 1, just past the edge. |

**Other faults screened**

Caught:
- By `TestEachFontIsFound`:
  - `os.Lstat` → `os.Stat`
  - `return nil` for a file missing from the disk
  - `--cached` dropped
  - `--exclude-standard` dropped
- By `TestEachFontIsFound` and `TestGitSeesNothingOfTheMachine`: `--others` dropped.
- By `TestEachFontIsFound` and `TestTheRepositoryHoldsNoFont`: `ls-files` run from `folder` instead of `root`.

Survived, but weaker:
- `GIT_CONFIG_NOSYSTEM=1` dropped. I did not try its effect, since that needs `/etc/gitconfig`.
- `GIT_CONFIG_GLOBAL` dropped. By my reading this changes nothing, because `HOME` is not passed to Git either.
- `+/` dropped from the class after the start. By my reading no real font is lost.
- `t.Errorf` → `t.Logf` on line 27. This turns the whole guard off, but the design already says that no test holds its assertions on the real files.

**Remarks, on the unmodified guard**

Run from the root of the clone, with `MISE_TRUSTED_CONFIG_PATHS` exported and `W=/usr/share/fonts-comic-neue/woff2/ComicNeue-Regular.woff2`.

**R1. A whole font passes in silence when an escape ending in a letter or digit comes just before it.** The guard wants a character outside base64 there, but the `n` of a written `\n`, or the `C` of `%2C`, counts as base64. The design's list of what the guard does not see does not name this.

```
{ printf '{"font": "\\n'; base64 -w0 "$W"; printf '"}\n'; } > armorer/seed.json; armorer/scripts/test 2>&1 | grep fonts; rm armorer/seed.json
ok  	github.com/andreaaazo/monad/armorer/fonts	0.205s

{ printf 'src: url("data:font/woff2;base64%%2C'; base64 -w0 "$W"; printf '")\n'; } > armorer/seed.css; armorer/scripts/test 2>&1 | grep fonts; rm armorer/seed.css
ok  	github.com/andreaaazo/monad/armorer/fonts	0.133s
```

The first is what a JSON writer makes of a text with a line break before the font. The second form occurs in a percent-encoded SVG inside a style sheet; I also tried that whole form, and it passes too.

**R2. False alarm: a plain text that starts with `OTTO` is taken for a font.** This is the same kind of fault as finding 9, which was fixed only for Embedded OpenType. "Otto" is the Italian for eight, and a name. The zero-byte condition covers only `application/vnd.ms-fontobject`.

```
echo 'OTTO is eight in Italian.' > armorer/note.txt; armorer/scripts/test 2>&1 | grep fonts; rm armorer/note.txt
    fonts_test.go:27: armorer/note.txt holds a font: take it out before you push, since what is public cannot be called back
FAIL	github.com/andreaaazo/monad/armorer/fonts	0.169s
```

**R3. The guard breaks when a tracked folder has been replaced on disk by a file and the change is not staged.** `Lstat` then answers "not a directory", which is not `fs.ErrNotExist`, so the guard stops at that file and never reads the index. It is loud, not silent, but the message does not say what to do.

```
rm -r armorer/tokens && echo x > armorer/tokens; armorer/scripts/test 2>&1 | grep fonts; rm armorer/tokens; git checkout -- .
    fonts_test.go:163: lstat /home/andreaaazo/.claude/jobs/fe8f21ec/tmp/mutation/repo/armorer/tokens/neutral_test.go: not a directory
FAIL	github.com/andreaaazo/monad/armorer/fonts	0.104s
```

**State left:** the clone is clean at `17903a0`, every seed is removed, and the five test packages are `ok`. Nothing was fixed, committed or pushed.
