<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# fonts

The place of the open fonts (ADR 0033). Today it holds only the test that keeps every font
out of the repository, which is public: what a push publishes cannot be called back.

## Files

| File | What it holds |
| --- | --- |
| `fonts/fonts_test.go` | the guard, which refuses any font in the whole repository, and the tests that hold it |

## How it works

- **It reads the whole repository,** `../monados/` and the root too, as ADR 0028 asks: each
  file that Git tracks or would add, never one it ignores. Git gives the root, so the guard
  still reads everything if this folder moves.
- **A file that Git lists and the disk no longer has** is read from the index, which is what
  Git will commit: the commit would publish it.
- **It knows a font by its content, never by its name:** `http.DetectContentType` of the
  standard library has the signatures of TrueType, OpenType, collections, WOFF, WOFF2 and
  Embedded OpenType. Four of them are plain letters, such as `OTTO`, so a file counts only
  if it also holds a zero byte, as every one of those formats does and a text does not.
- **A font written as base64 text counts too:** a page, a script or a data file can hold
  one. The guard looks for the five ways a font starts in base64, where such a text begins,
  and for sixteen characters in all: the twelve bytes of the header of TrueType and
  OpenType, the shortest. A document that quotes the start of a font has fewer.
- A written `\n` and a character in percent form, such as `%2C`, end in a letter or a digit,
  so the expression names them. The guard searches the plain bytes first: the expression
  alone takes 2 s on the repository, and the whole test 0.1 to 0.2 s.
- **Git starts with a closed environment,** two variables that shut out the settings of the
  machine and nothing else. Git sets `GIT_DIR` by itself in a hook, an alias or
  `git rebase --exec` of a linked worktree: a test that inherits it writes in the index of
  the real repository.
- **It lives here, not in `../tools/checks/`:** the list of the fonts that may enter, its
  schema and the only reader of both will stay in one slice (principle 1).

## The tests

- They run in `task test:unit`, and in CI on each pull request, with no filter by path. Use
  the task, never `go test` by hand: Go keeps the result of a test and does not see the
  files outside the module, so it answers `(cached)` to a new font in `../monados/`. The
  task runs with `-count=1`.
- They need `git`, and a checkout: outside a repository they fail. A linked worktree and one
  of a bare repository both work.
- When the guard is red, take the file out before the push. If a commit of the branch holds
  it already, take that commit out too: a later commit that removes it leaves the font in
  the history.

## What it does not see

- A font inside an archive or a PDF, or cut into pieces.
- A font as base64 text right after another escape that ends in a letter or a digit, such as
  a written `\t`; with a slash written `\/` in its first sixteen characters; or in another
  encoding, such as hexadecimal.
- Type 1, Apple's `true`, and Embedded OpenType as text.
- A font staged, with another file in its place on the disk; and one that an earlier commit
  of the branch holds.

The review of a change looks for them.

## Open points

- The four families are not here yet. They enter with their list, their licences and the
  check before the push: increment 2 of finding 6 of
  `.ai-docs/reports/reviews/2026-12-23-design-open-fonts.md`. Until then the guard allows no
  font at all.
- No test holds these, each tried alone on 2026-12-23: the two variables of the closed
  environment, since with no `HOME` Git already finds no settings of the user, and those of
  the system need the administrator to change them; the search of the plain bytes, which
  only saves time; the stop when Git or a read fails; and the message.
