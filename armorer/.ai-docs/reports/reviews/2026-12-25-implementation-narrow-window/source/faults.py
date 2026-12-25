# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Change alone each part of the narrow window that was written, and say which test sees it.

faults.py SOURCE BASE SCRATCH RUN KIND: SOURCE is armorer/ with the change on it, BASE the commit
it starts from, SCRATCH a new folder, RUN a program that runs a command in a folder with the pinned
tools, RUN FOLDER COMMAND, and KIND is code or words. The faults of the code come from the lines
that the diff adds; those of the words take away each word of the four texts that a reader follows,
one at a time.
"""

import os
import re
import shutil
import subprocess
import sys
from collections.abc import Iterator
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
from queue import Queue

Fault = tuple[str, str, str]

WORKERS = 4
PARTS = (
    "cmd",
    "internal",
    "scripts",
    "tokens",
    "README.md",
    "CHANGELOG.md",
    "go.mod",
    "go.sum",
    "mise.toml",
    "mise.lock",
)
CODE = ("cmd/generate/main.go", "internal/css/values.go")
PACKAGES = ("./internal/css", "./cmd/generate", "./tokens")
DOCUMENT = "tokens/armorer.resolver.json"
VIEWS_SCHEMA = "tokens/armorer.views.schema.json"
TEXTS = (
    ("README.md", "| `medium` | ", " |\n"),
    (VIEWS_SCHEMA, '"description": "A slide takes', '",\n'),
    (DOCUMENT, '"description": "What the view', '"\n'),
    ("CHANGELOG.md", "- The choice `medium`", "\n- The measures"),
    ("CHANGELOG.md", "- `wide`, of the choice", "\n\x00"),
)
NEAR = {
    " == ": [" != "],
    " && ": [" || "],
    " || ": [" && "],
    "sheet.Width": ["sheet.Narrow", "sheet.Paper"],
    "sheet.Narrow": ["sheet.Paper", "sheet.Screen", "sheet.Width"],
    "sheet.Screen": ["sheet.Paper", "sheet.Narrow", "sheet.Default"],
    "changed[0]": ["changed[len(changed)-1]"],
    "ErrViews": ["ErrForm"],
    "narrowName": ["paperName", '""', "slideName"],
    "paperName": ["narrowName", '""'],
}
BY_HAND = (
    (
        "the refusal asked before knowing that something changed",
        "internal/css/values.go",
        "\t\tif len(changed) == 0 {\n\t\t\tcontinue\n\t\t}\n\n"
        '\t\tif medium == sheet.Narrow && sheet.Width == "" {\n',
        '\t\tif medium == sheet.Narrow && sheet.Width == "" {\n',
    ),
    (
        "the refusal for two values or more",
        "internal/css/values.go",
        'if medium == sheet.Narrow && sheet.Width == "" {',
        'if medium == sheet.Narrow && sheet.Width == "" && len(changed) > 1 {',
    ),
    (
        "the values that a narrow window changes dropped",
        "internal/css/values.go",
        'if medium == sheet.Narrow && sheet.Width == "" {\n',
        'if medium == sheet.Narrow && sheet.Width == "" {\n\t\t\tcontinue\n',
    ),
    (
        "one context alone changes a value unseen",
        "internal/css/values.go",
        "if medium == screen || held",
        'if medium == screen || context != "loud" && context != "cave" && held',
    ),
    (
        "a colour that a narrow window changes dropped",
        "internal/css/css.go",
        'if sheet.Narrow != "" && ',
        'if sheet.Width != "" && ',
    ),
    (
        "a narrow window left out before the writer",
        "cmd/generate/main.go",
        "{coverName, slideName}",
        "{coverName, narrowName, slideName}",
    ),
    (
        "M1: a document with no narrow window accepted",
        "cmd/generate/main.go",
        "\tcontent, err := sheet.Write(permutations)",
        "\tif !slices.ContainsFunc(permutations, func(shown dtcg.Permutation) bool {\n"
        "\t\treturn shown.Input[mediumName] == narrowName\n\t}) {\n"
        '\t\tsheet.Narrow = ""\n\t}\n\n'
        "\tcontent, err := sheet.Write(permutations)",
    ),
    *(
        (
            f"M2: {group} of a narrow window left out of {file}",
            "cmd/generate/main.go",
            "\treturn slices.ContainsFunc(groups, ",
            f"\tif file == {file} && medium == narrowName {{\n"
            f'\t\tgroups = append(groups, "{group}")\n\t}}\n\n'
            "\treturn slices.ContainsFunc(groups, ",
        )
        for group in ("layout.", "mark.")
        for file in ("viewsName", "sheetName")
    ),
    *(
        (
            f"M3: the refusal for {kind} alone",
            "internal/css/values.go",
            'if medium == sheet.Narrow && sheet.Width == "" {',
            'if medium == sheet.Narrow && sheet.Width == "" && '
            f"{sign}strings.ContainsAny("
            'held[medium][sheet.Default][changed[0]], "0123456789") {',
        )
        for kind, sign in (("lengths", ""), ("lines", "!"))
    ),
    (
        "M4: the width asked for with no narrow window, and kept",
        "internal/css/values.go",
        'if sheet.Narrow == "" || sheet.Width == "" {\n\t\treturn "", nil\n\t}\n',
        'if sheet.Width == "" {\n\t\treturn "", nil\n\t}\n\n'
        '\tif sheet.Narrow == "" {\n\t\tkept := make(media)\n'
        "\t\tfor medium, contexts := range held {\n"
        "\t\t\tkept[medium] = make(map[string]values)\n"
        "\t\t\tfor context, shown := range contexts {\n"
        "\t\t\t\tkept[medium][context] = maps.Clone(shown)\n\t\t\t}\n\t\t}\n\n"
        "\t\theld = kept\n\t}\n",
    ),
    (
        "M5: the contexts that follow the theme named first",
        "internal/css/css.go",
        "\tblocks, err := sheet.blocks(held)\n\tif err != nil {\n\t\treturn nil, err\n\t}\n\n"
        "\tcontexts := media[sheet.Screen]\n\n"
        "\tsections, err := sheet.sections(contexts)\n\tif err != nil {\n"
        "\t\treturn nil, err\n\t}\n",
        "\tcontexts := media[sheet.Screen]\n\n"
        "\tsections, err := sheet.sections(contexts)\n\tif err != nil {\n"
        "\t\treturn nil, err\n\t}\n\n"
        "\tblocks, err := sheet.blocks(held)\n\tif err != nil {\n\t\treturn nil, err\n\t}\n",
    ),
    (
        "M6: the same colour from another token in a narrow window",
        "internal/css/css.go",
        "\tif sheet.Narrow != "
        '"" && !reflect.DeepEqual(media[sheet.Narrow], media[sheet.Screen]) {',
        "\t_ = reflect.DeepEqual\n\n"
        '\tif sheet.Narrow != "" && !maps.EqualFunc(media[sheet.Narrow], media[sheet.Screen], '
        "func(narrow, screen themes) bool {\n"
        "\t\treturn maps.EqualFunc(narrow, screen, func(shown, other view) bool {\n"
        "\t\t\treturn maps.EqualFunc(shown, other, sameColor)\n\t\t})\n\t}) {",
    ),
    *(
        (
            f"B2: the change of wide under {heading}",
            "CHANGELOG.md",
            "- `wide`, of the choice",
            f"### {heading}\n\n- `wide`, of the choice",
        )
        for heading in ("Removed", "Fixed")
    ),
    *(
        (
            f"B2: another line that says {width}",
            "CHANGELOG.md",
            "\n### Changed\n\n",
            f"\n### {heading}\n\n- `narrow`, of the choice `medium`, is a window under\n"
            f"  {width}.\n\n### Changed\n\n",
        )
        for width, heading in (("60 rem", "Changed"), ("75 rem", "Fixed"))
    ),
    (
        "a narrow window that takes the file of a sheet",
        DOCUMENT,
        '"narrow": [],',
        '"narrow": [{"$ref": "medium/sheet.tokens.json"}],',
    ),
    ("no narrow window in the document", DOCUMENT, '"narrow": [],', ""),
    (
        "a narrow window by default",
        DOCUMENT,
        '"default": "wide"',
        '"default": "narrow"',
    ),
    (
        "no narrow window in the schema of the views",
        VIEWS_SCHEMA,
        '"narrow",',
        "",
    ),
    (
        "no narrow window in the schema of the pairs",
        "tokens/contrast.schema.json",
        '"narrow",',
        "",
    ),
    (
        "a view of a narrow window called wide",
        "tokens/generated/armorer.views.json",
        '"medium": "narrow"',
        '"medium": "wide"',
    ),
)


def added(source: Path, base: str, file: str) -> Iterator[tuple[int, str]]:
    """Give the number and the text of each line that the diff adds."""
    command = ["git", "diff", "-U0", "--relative", base, "--", file]
    diff = subprocess.run(
        command, cwd=source, capture_output=True, text=True, check=True
    ).stdout
    number = 0
    for line in diff.splitlines():
        if start := re.match(r"@@ -\S+ \+(\d+)", line):
            number = int(start[1])
        elif line.startswith("+") and not line.startswith("+++"):
            yield number, line[1:]
            number += 1


def of_line(line: str) -> Iterator[str]:
    """Give the line with one part of it changed, each part and each near one."""
    for old, news in NEAR.items():
        for found in re.finditer(re.escape(old), line):
            for new in news:
                yield line[: found.start()] + new + line[found.end() :]
    for found in re.finditer(r'"([^"]*)"', line):
        new = f'"{found[1]}x"' if found[1] else '"."'
        yield line[: found.start()] + new + line[found.end() :]
        for word in re.finditer(r"\S+ ?", found[1]):
            place = found.start(1)
            yield line[: place + word.start()] + line[place + word.end() :]
    for joint in re.finditer(r"if (.+) (?:&&|\|\|) (.+) \{", line):
        for side in joint.groups():
            yield line[: joint.start(1)] + side + " {"


def code_faults(source: Path, base: str) -> Iterator[Fault]:
    """Give the faults of the lines of code that the diff adds."""
    for file in CODE:
        lines = (source / file).read_text().splitlines(keepends=True)
        for number, line in added(source, base, file):
            before, after = (
                "".join(lines[: number - 1]),
                "".join(lines[number:]),
            )
            for changed in dict.fromkeys(of_line(line)):
                name = f"{file}:{number} {changed.strip()}"
                yield name, file, f"{before}{changed}\n{after}"
    for name, file, old, new in BY_HAND:
        text = (source / file).read_text()
        if old not in text:
            message = f"{file} does not hold {old!r}"
            raise ValueError(message)
        yield name, file, text.replace(old, new, 1)


def word_faults(source: Path) -> Iterator[Fault]:
    """Give each text with one word less, and with each number one more and one less."""
    for file, start, end in TEXTS:
        text = (source / file).read_text() + "\x00"
        first = text.index(start) + (len(start) if start[0] == "|" else 0)
        last = text.index(end, first)
        for word in re.finditer(r"\S+\s*", text[first:last]):
            left, right = (
                text[: first + word.start()],
                text[first + word.end() :],
            )
            around = " ".join(text[first:last][: word.end()].split()[-4:])
            changes = [""]
            if digits := re.search(r"\d+", word[0]):
                changes += [
                    word[0].replace(digits[0], str(int(digits[0]) + step))
                    for step in (-1, 1)
                ]
            for new in changes:
                name = f"{file} «{around}» -> {new.strip() or 'gone'}"
                yield name, file, (left + new + right).rstrip("\x00")


def main() -> int:
    """Seed each fault in a copy and print what caught it."""
    source, base = Path(sys.argv[1]).resolve(), sys.argv[2]
    scratch, run, kind = Path(sys.argv[3]).resolve(), sys.argv[4], sys.argv[5]
    faults = (
        code_faults(source, base) if kind == "code" else word_faults(source)
    )
    folders: Queue[Path] = Queue()
    for index in range(WORKERS):
        folder = scratch / str(index)
        folder.mkdir(parents=True)
        for part in PARTS:
            if (source / part).is_dir():
                shutil.copytree(source / part, folder / part)
            else:
                shutil.copy(source / part, folder / part)
        folders.put(folder)
    binary = str(scratch / "tokens.test")
    subprocess.run(
        [run, str(source), "go", "test", "-c", "-o", binary, "./tokens"],
        check=True,
    )

    def tried(
        folder: Path, file: str, only: str = "."
    ) -> subprocess.CompletedProcess[str]:
        command = [
            run,
            str(folder),
            "go",
            "test",
            "-skip",
            "Browser",
            *PACKAGES,
        ]
        place = folder
        if not file.endswith(".go"):
            command = [binary, "-test.skip", "Browser", "-test.run", only]
            place = folder / "tokens"
        return subprocess.run(
            command,
            cwd=place,
            env={**os.environ, "GOMAXPROCS": "2"},
            capture_output=True,
            text=True,
            check=False,
        )

    def seed(fault: Fault) -> tuple[str, str]:
        name, file, content = fault
        folder = folders.get()
        kept = (folder / file).read_text()
        (folder / file).write_text(content)
        ran = tried(
            folder, file, "Changelog|ReadersOf" if kind == "words" else "."
        )
        if kind == "words" and not ran.returncode:
            ran = tried(folder, file)
        (folder / file).write_text(kept)
        folders.put(folder)
        output = ran.stdout + ran.stderr
        failed = sorted(
            set(re.findall(r"^--- FAIL: (\w+)", output, re.MULTILINE))
        )
        if "[build failed]" in output:
            return "no build", name
        if ran.returncode and not failed:
            message = f"{name} does not run: {output[:400]}"
            raise RuntimeError(message)
        return (
            "caught" if failed else "MISSED"
        ), f"{name} | {', '.join(failed)}"

    for file in ("main.go", "README.md"):
        ran = tried(folders.queue[0], file)
        if ran.returncode:
            message = f"the unchanged copy fails: {ran.stdout[:400]}"
            raise RuntimeError(message)
    with ThreadPoolExecutor(WORKERS) as pool:
        results = list(pool.map(seed, faults))
    for state, name in results:
        if kind == "code" or state != "caught":
            print(f"{state} | {name}".rstrip(" |"))
    states = [state for state, _ in results]
    print(
        f"{kind}: {states.count('caught')} caught, {states.count('MISSED')} missed, "
        f"{states.count('no build')} do not build, of {len(states)}"
    )
    return 0


if __name__ == "__main__":
    sys.exit(main())
