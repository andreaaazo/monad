<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# fonts

The font files of the four families, byte for byte as their projects published them, the
style sheet that gives a page their faces, and the test that refuses every other font it knows
(ADR 0028, ADR 0033). The
repository is public: what a push publishes cannot be called back.

## Files

| File | What it holds |
| --- | --- |
| `fonts/<family>/` | the 24 fonts and the 4 licence texts, each with its name at the origin: `barlow`, `inter`, `jetbrains-mono`, `literata` |
| `fonts/fonts.json` | the list: for each family its repository, tag and commit, and the SHA-256 of each file by its path there |
| `fonts/fonts.schema.json` | the shape of the list, and the only four families it takes |
| `fonts/fonts.css` | the faces of a page, written by hand: four of the files, and a substitute for each family |
| `fonts/faces_test.go` | the tests of the faces |
| `fonts/fonts_test.go` | the tests of the files, of their licences and of the list, and the *guard*, which refuses any other font in the whole repository |

- `fonts/fonts.css` alone names the fonts, and no page of Armorer links it yet but the trials.
- WOFF2, the form browsers load; TTF for JetBrains Mono, whose tag has no variable WOFF2.
  Barlow is one file for each weight; the other three are variable, one file for all.
- The names of JetBrains Mono and of Literata hold brackets and commas. In a shell they are
  a pattern: quote them. In an address, write `%5B` and `%5D` for the brackets: a strict server, as
  the one of the JDK, answers 400 to the bare ones, and the face never loads (tried).
- **The two files of Inter call the family "Inter Variable"** (read with `fc-scan` 2.17), and the
  token says `Inter`: `fonts/fonts.css` gives a page the name of the token, the resolved views give a
  program the other (ADR 0135), and `README.md` tells it to one that reads neither. The other three
  have the name of their token. In a page with the sheet `Inter Variable` draws another font, with no
  error.
  - The name of a family is the name 16 of OpenType, or the name 1 where there is no 16.
    `Barlow-Medium.woff2` has `Barlow` in the first and `Barlow Medium` in the second. The older model
    of Windows reads the name 1: inferred, not tried.
  - Every file of Barlow calls itself `Barlow`: with another weight loaded alone, Qt 6.10.2 draws that
    one and reports 500 (tried on 2026-12-25). So a program must look at the font that is drawn.
  - Pango 1.57.0, and so GTK, finds none of the WOFF2 files and draws another font. Unpacked to TTF
    they are found, by the same names (tried on 2026-12-25).
- The place of a file here is made from the list: the name of the family, then the last
  part of the path at the origin. Two paths that end alike turn the test red.

## The faces of a page

- **A file of its own, by hand, that a page takes with a second link.** Inside `armorer.css` it would
  need a data file, its schema and a writer, and a product that hosts its fonts could not leave it out.
- **From 1.0.0 the address `fonts/fonts.css` is a one-way door, and so are the names of its fonts,**
  `Inter fallback` too, for who hosts the files alone (ADR 0133).
- It holds what a style takes and no more: the upright files, Barlow at 500, and the other three with
  every weight that their file declares. No signed style has an italic: of one a browser draws an
  imitation, as of a bolder Barlow, and `docs/web.md` says so. A style with a weight that no face has
  turns a test red.
- The addresses start from the folder of the file, so the families stay beside it, and the sheet is
  never pasted in a page. Another origin without its header, and a policy without `font-src`, refuse
  all four faces: `docs/web.md` says so.
- **A page is not told that it lost a face:** the console alone says so. With no file
  `document.fonts.ready` resolves, and `document.fonts.check()` is true. Where Inter is installed, Chrome 159 draws that one and not
  `Inter fallback`, though CSS Fonts 4 forbids it: the page looks right to its author alone. So
  `docs/web.md` gives a page the code that fails then, which reads the empty list too, since a wrong
  address of the sheet refuses nothing. It stops the script, not a browser that prints from its
  command line: that one writes the PDF in Liberation Sans and exits 0 (tried).
- **The text is drawn at once in a substitute** (`font-display: swap`), a font of the machine made
  wider or narrower by `size-adjust`, so that lines break about where they will. It is Arial, Times
  New Roman or Courier New, or the Liberation font of the same widths. `local()` finds a font by its
  full name, so the bold one has a rule of its own. With neither there, the family ends in a generic
  one.
- **Each `size-adjust` is a measure:** the width of texts in English, German and French in the face,
  over their width in the Liberation font, in the pinned browser without the fitting of letters to
  pixels. No rule has one where the two are as wide. On three texts more, at the sizes of a window and
  of a sheet, each face was from 99.2 to 101.2% of its substitute. A new version of a font asks for the
  measure again: no test does it. On a plain screen of Linux, where letters are fitted to whole
  pixels, Inter at 18 px is 95 to 96% of its substitute.
- **Each substitute is as tall as its face:** `ascent-override`, `descent-override` and
  `line-gap-override` are the heights inside the file of the face, over the `size-adjust` of the rule.
  Without them the letters jumped down when the face arrived, by 9 px in `type.nameplate`. The box of a
  claim still grows, by 2 to 5 px: `text-box` reads the height of the capitals, which no rule sets.
- **It holds for a page, not for a slide or a cover:** the letters of Inter get narrower up to 32 px, by
  the axis `opsz` of its file, so at 36 and 56 px Inter is 92 to 94% of its substitute; Literata is 98%.
  `size-adjust` has one value for every size. Who writes a slide to a file waits for the faces, as
  `docs/web.md` says; one shown on a screen changes its lines as Inter arrives.
- **The test compares the whole file, each line and its header:** a space that cannot be broken after
  `src:`, or a `*/` inside the header, takes a face away with nothing to see in the diff (tried).
- Not tried: Arial, Times New Roman and Courier New themselves, Windows, macOS, a phone, Firefox and
  Safari. They have each part by their documents (MDN, browser-compat-data, read on 2026-12-25).

## The licences

- All four have the SIL Open Font License 1.1, and none reserves its name:
  `OFL-1.1-no-RFN`. The holder of each is in `../REUSE.toml`, never in the list.
- Each family keeps the licence file of its project, since the licence asks for its notice
  with each copy. `precedence = "override"` stops REUSE from taking sentences of those
  files for holders.
- `reuse lint` does not see a wrong holder, a path one folder too wide, nor an identifier
  changed for another that the repository also has. A test does: the first line of the
  licence text ends with "Authors" and the repository of the list, the sentence of the
  licence comes right after it, so no reserved name stands between, and the block in
  `../REUSE.toml` repeats its holder. So a fork given as the origin is red too. A block added
  after the four, which would win over them, is for the review.
- Those files keep the space their projects left at the end of a line, which
  `git diff --cached --check` reports. Changing them would break their SHA-256.
- Inter, Literata and JetBrains Mono declare a trademark, which is not a reserved name. The
  files go out as they are; a corrected copy would first need an answer on its name.

## Changing a font

- A new version changes the form: it goes through `/sistema-progetta`, then through the
  door. No tool proposes one: it would offer Barlow 1.422, whose figures do not line up.
- Download each file from its address in the list, never from the fonts of a machine, into
  a new, empty folder; then change the list, the files and the block of `../REUSE.toml`.
- `fonts/fonts.css` names the files, so a new name of one turns its test red, and is a line of
  `CHANGELOG.md`, as `README.md` promises. The width and the heights of its substitute are measured
  again, and so are the two numbers of `TestAPageDrawsWithEachFile`.
- With a new Inter, read its name again:
  `fc-scan --format '%{family}\n' fonts/inter/InterVariable.woff2`. It stands in `facesIn` of
  `cmd/generate/main.go`, in `README.md`, in `docs/web.md`, in `docs/program.md` and in the literal
  of `tokens/views_test.go`. No test reads it from the file: the standard library of Go reads no WOFF2.
- A red SHA-256 means that the file is not the one of the list: take the file from its
  origin again. Changing the hash to make the test green hides the fault from every check
  but the one against the origin.

## The door

What is pushed stays in clones, forks and pull requests. So the last check is joined to
the push, on a fresh copy of the one commit that goes out, on the machine of the user.

The check against the origin, from the root of the repository, in Bash or zsh. It needs the
network, `curl` and the pinned `jq`, and only reads. It asks the four projects for the
commit of each tag, then for each file, and fails unless all 32 lines are `ok`: 4 tags and
28 files. The number changes with the list.

```bash
check_origin() (
  set -o pipefail
  cd armorer/fonts &&
    {
      jq --raw-output '.families[] | "\(.commit) \(.version) \(.repository)"' fonts.json |
        while read -r commit tag repository; do
          found=$(git ls-remote "${repository}" "refs/tags/${tag}" "refs/tags/${tag}^{}" |
            tail --lines=1)
          [[ ${found} == "${commit}"* ]] &&
            printf 'ok %s\n' "${repository}" || printf 'WRONG %s\n' "${repository}"
        done
      jq --raw-output '.families[]
        | "\(.repository | sub("github.com"; "raw.githubusercontent.com"))/\(.commit)" as $origin
        | (.files + .license) | to_entries[]
        | "\(.value) \($origin)/\(.key | split("/") | map(@uri) | join("/"))"' fonts.json |
        while read -r digest address; do
          found=$(curl --fail --silent --show-error "${address}" | sha256sum) &&
            [[ ${found} == "${digest}"* ]] &&
            printf 'ok %s\n' "${address}" || printf 'WRONG %s\n' "${address}"
        done
    } | awk '{ print } /^ok / { ok++ } END { exit !(ok == 32 && NR == 32) }'
)
```

The check of the commit, in the same shell. It runs the unit tests and the check against
the origin on a copy, which it then deletes:

```bash
check_commit() (
  copy=$(mktemp -d) &&
    trap 'rm -rf -- "${copy}"' EXIT &&
    git clone --quiet . "${copy}/commit" &&
    cd "${copy}/commit" &&
    export MISE_TRUSTED_CONFIG_PATHS=${copy} MISE_STATE_DIR=${copy}/state &&
    tools/checks/scripts/go/test armorer &&
    check_origin
)
```

The push, after the one commit, in the same shell. `/consegna` gives the three blocks to the
user, as the end of its first block, for a fix of an open pull request too:

```bash
git fetch --prune origin &&
  left=$(git status --porcelain --untracked-files=all) &&
  { [[ -z ${left} ]] ||
    { printf 'not in the commit:\n%s\n' "${left}" >&2 && false; }; } &&
  { [[ $(git rev-list --count HEAD --not --remotes=origin) == 1 ]] ||
    { echo 'not one new commit: squash them first' >&2 && false; }; } &&
  check_commit &&
  task verify &&
  git push --set-upstream origin HEAD
```

- One commit that GitHub does not have yet, at the first push and at each fix, since a font
  that a later commit removes stays in the history. `--prune` forgets the branches that
  GitHub no longer has: without it, a commit of a deleted branch would count as sent.
- Nothing left out of the commit: without `fonts_test.go`, whose tests would then not run,
  the fonts would go out with no guard, and CI would not see it.
- A fresh copy, since the tests read the disk and the push sends the commit. In the working
  tree the two can differ with no word from Git: when `git status` fails, when a file is
  marked `assume-unchanged`, or when a rule of the machine hides a font that the commit
  lacks. mise keeps its trust of the copy inside the copy, and it goes with it.
- `pipefail` makes a download that failed a fault: nothing has a SHA-256 too.
- `/revisiona` reads the change before the push, and runs `check_commit`.
- If a wrong file goes out: delete the branch, take the file out of its commit, never by a
  later one, and ask GitHub to purge it. This limits the harm and does not undo it.

## The guard

- **It reads the whole repository,** `../monados/` and the root too, as ADR 0028 asks: each
  file that Git tracks or would add, never one it ignores. Git gives the root and the place
  of this folder, so the guard still reads everything if the folder moves.
- **Inside the folder of a family only the files of the list may stand,** font or not.
  `reuse lint` gives the licence of the family to whatever lies there.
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
  schema and the only reader of both stay in one slice (principle 1).

## The tests

- They run in `task test:unit`, and in CI on each pull request, with no filter by path. Use
  the task, never `go test` by hand: Go keeps the result of a test and does not see the
  files outside the module, so it answers `(cached)` to a new font in `../monados/`. The
  task runs with `-count=1`.
- **Two open a page in the pinned browser** (`.ai-docs/code/internal/browser.md`), with a copy of this
  folder beside it. They take the link and the code from "Fonts" of `docs/web.md` alone,
  since "Text" has a page of its own, and run the code as a module, as it says. One wants it to go on,
  then draws an `&` with each face: its width and its right edge differ in all 24 files, so a missing
  file, a wrong address and the file of another font are each red (tried on the four). The other wants
  it to stop, with one face at a time out of the sheet, and then with files that hold no font: a missing
  one would prove nothing, since the browser package turns it into an error by itself.
- They need `git`, and a checkout: outside a repository they fail. A linked worktree and one
  of a bare repository both work.
- When the guard is red, take the file out before the push. If a commit of the branch holds
  it already, take that commit out too: a later commit that removes it leaves the font in
  the history.

## What the guard does not see

- A font inside an archive or a PDF, or cut into pieces.
- A font as base64 text right after another escape that ends in a letter or a digit, such as
  a written `\t`; with a slash written `\/` in its first sixteen characters; or in another
  encoding, such as hexadecimal.
- Type 1, Apple's `true`, a font drawn in SVG, a bitmap font such as PCF, and Embedded
  OpenType as text.
- A font staged, with another file in its place on the disk; and one that an earlier commit
  of the branch holds. The push above stops both: it takes one commit, and reads a copy of
  it.

The review of a change looks for them.

## Open points

- Barlow is drawn at uneven heights at 12 to 19 px on Windows and macOS, by three reports of
  its users (issues 65, 68 and 88), not tried here. No role of the type draws it under 21 px.
- Barlow Thin and ExtraLight hold the weights 250 and 275 inside, not 100 and 200. A page
  gives each file its weight by hand; a program that reads it from the file sees another
  one. No role of the type uses them: Barlow is 500 only (`.ai-docs/topics/design/type.md`).
- The blocks of the door have no test in the repository, and their faults were found by hand.
  Before the next change of a font they become a script of `scripts/`, with its task and its
  tests, as a work of its own (the user decided on 2026-12-24).
- No test holds these, each tried alone on 2026-12-23:
  - the tag, the commit and the folders of a path in the list: only the check against the
    origin does;
  - the line `$schema` of the schema itself, which only editors read, and a licence text of
    another kind than `.txt`;
  - one of the two refusals of a missing file, since the other still holds;
  - the two directives of REUSE in the test, without which `reuse lint` is green but takes its
    quotes for holders;
  - in the guard, the two variables of the closed environment, since with no `HOME` Git
    already finds no settings of the user, and those of the system need the administrator to
    change them; the search of the plain bytes, which only saves time; the stop when Git or
    a read fails; and the messages.
