# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Seed one fault at a time in the tokens of the space, and name the tests that fail.

python3 faults.py ARMORER BIN BROWSER [START]: the folder armorer/ to copy, a folder with
tokens.test and generate built from it, and the folder of the pinned browser. With START,
only the faults whose name starts so. Four processes at most, each with a cap of 4 GB and
120 s: a fault that meets it is seen.
Two runs have no fault, "none" and "code: none": they must be green, or the copy is wrong.
A fault in the data writes the generated files again before the tests, so that the check
of the generated files is not what sees it; one in the style sheet does not, and only the
browser is asked. The code is compiled again for a fault in it.
"""

import json
import os
import re
import shutil
import subprocess
import sys
import tempfile
from collections.abc import Callable, Iterator
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

ROOT, BIN, BROWSER = (Path(text).resolve() for text in sys.argv[1:4])
ONLY = sys.argv[4] if len(sys.argv) > 4 else ""
OWN = "io.github.andreaaazo.armorer"
SHEET, VIEWS = "generated/armorer.css", "generated/armorer.views.json"
RESOLVER, SCHEMA = (
    "tokens/armorer.resolver.json",
    "tokens/extensions.schema.json",
)
GROUPS = ("edge", "page", "space", "target", "window")
FILES = (
    "space.tokens.json",
    "context/product.tokens.json",
    "medium/narrow.tokens.json",
    "medium/sheet.tokens.json",
    "medium/slide.tokens.json",
    "medium/cover.tokens.json",
)
QUICK = "Test(Tokens|Modifiers|Role|Names|Changelog|Each|Extensions|Official|Lengths|Distances|Text|The|Readme|Sheet|Descriptions|Measures)"
MAIN, VALUES = "cmd/generate/main.go", "internal/css/values.go"
CAP = (
    *("systemd-run", "--user", "--scope", "-q"),
    *("-p", "MemoryMax=4G", "-p", "MemorySwapMax=0", "timeout", "120", "nice"),
)
Edit = Callable[[Path], None]


def data(name: str, change: Callable[[dict], object]) -> Edit:
    def edit(root: Path) -> None:
        file = json.loads((root / name).read_text())
        change(file)
        (root / name).write_text(json.dumps(file, indent=2) + "\n")

    return edit


def swap(name: str, old: str, new: str, place: int | None = None) -> Edit:
    def edit(root: Path) -> None:
        parts = (root / name).read_text().split(old)
        if len(parts) < 2 or place is None and len(parts) != 2:
            raise ValueError(f"{name}: {old!r} stands {len(parts) - 1} times")
        cut = (place or 0) + 1
        (root / name).write_text(
            old.join(parts[:cut]) + new + old.join(parts[cut:])
        )

    return edit


def at(file: dict, path: tuple[str, ...]) -> dict:
    for part in path:
        file = file[part]
    return file


def leaves(node: dict, path: tuple[str, ...]) -> Iterator[tuple[str, ...]]:
    if "$value" in node:
        yield path
        return
    for name, child in node.items():
        if not name.startswith("$"):
            yield from leaves(child, (*path, name))


def seed_tokens() -> Iterator[tuple[str, Edit]]:
    for name in FILES:
        file = json.loads((ROOT / "tokens" / name).read_text())
        where = f"tokens/{name}"
        for group in (group for group in GROUPS if group in file):
            for path in leaves(file[group], (group,)):
                yield from seed_token(where, name, path, at(file, path))
        if set(file) - {"$schema"} <= set(GROUPS):
            yield (
                f"file: {name} not named",
                data(RESOLVER, lambda held, own=name: forget(held, own)),
            )


def seed_token(
    where: str, name: str, path: tuple[str, ...], token: dict
) -> Iterator[tuple[str, Edit]]:
    said = f"{name} {'.'.join(path)}"

    def change(what: str, turn: Callable[[dict], object]) -> tuple[str, Edit]:
        return (
            f"token: {said}: {what}",
            data(where, lambda file: turn(at(file, path))),
        )

    value = token["$value"]
    if isinstance(value, dict):
        near = 0.5 if value["unit"] == "px" else 0.0625
        for step in (-near, near):
            yield change(
                f"{step:+}",
                lambda held, by=step: held["$value"].update(
                    value=held["$value"]["value"] + by
                ),
            )
        other = {"px": "rem", "rem": "px"}[value["unit"]]
        yield change(other, lambda held: held["$value"].update(unit=other))
    else:
        yield change("dotted", lambda held: held.update({"$value": "dotted"}))
    yield change("no words", lambda held: held.pop("$description"))
    yield (
        f"token: {said}: absent",
        data(where, lambda file: at(file, path[:-1]).pop(path[-1])),
    )
    if "$extensions" not in token:
        yield change(
            "a list",
            lambda held: held.update(
                {"$extensions": {OWN: {"media": ["wide"]}}}
            ),
        )
        return
    media = token["$extensions"][OWN]["media"]
    lists = {
        f"without {medium}": [other for other in media if other != medium]
        for medium in media
    } | {
        "with slide": [*media, "slide"],
        "in another order": media[::-1],
        "misspelt": ["wide", "narow", "sheet"],
        "empty": [],
    }
    for what, held_list in lists.items():
        yield change(
            f"media {what}",
            lambda held, own=held_list: held["$extensions"][OWN].update(
                media=own
            ),
        )
    yield change("no media", lambda held: held.pop("$extensions"))


def forget(file: dict, name: str) -> None:
    for part in (*file["sets"].values(), *file["modifiers"].values()):
        lists = (
            [part["sources"]]
            if "sources" in part
            else part["contexts"].values()
        )
        for sources in lists:
            sources[:] = [own for own in sources if own["$ref"] != name]


def seed_document() -> Iterator[tuple[str, Edit]]:
    space = {"$ref": "#/sets/space"}

    def move(file: dict, place: int) -> None:
        file["resolutionOrder"].remove(space)
        file["resolutionOrder"].insert(place, space)

    yield (
        "document: the space after the medium",
        data(RESOLVER, lambda f: move(f, 5)),
    )
    yield (
        "document: the space after the context",
        data(RESOLVER, lambda f: move(f, 4)),
    )
    yield (
        "document: narrow says 74 rem",
        swap(RESOLVER, "75 rem", "74 rem", 0),
    )
    yield (
        "document: product in brand too",
        data(
            RESOLVER,
            lambda file: file["modifiers"]["context"]["contexts"][
                "brand"
            ].append({"$ref": "context/product.tokens.json"}),
        ),
    )


def seed_schema() -> Iterator[tuple[str, Edit]]:
    schema = json.loads((ROOT / SCHEMA).read_text())

    def walk(node: object, path: tuple) -> Iterator[tuple[tuple, object]]:
        if isinstance(node, dict):
            for name, child in node.items():
                if path or name != "$schema":
                    yield (*path, name), child
                    yield from walk(child, (*path, name))
        elif isinstance(node, list):
            for place, child in enumerate(node):
                yield (*path, place), child

    for path, _ in walk(schema, ()):
        yield (
            f"schema: no {'/'.join(map(str, path))}",
            data(
                SCHEMA, lambda file, own=path: at(file, own[:-1]).pop(own[-1])
            ),
        )
    items = ("properties", OWN, "properties", "media", "items", "enum")
    yield (
        "schema: poster",
        data(SCHEMA, lambda file: at(file, items).append("poster")),
    )


def seed_words() -> Iterator[tuple[str, Edit]]:
    for name in ("README.md", "CHANGELOG.md"):
        text = (ROOT / name).read_text()
        pattern = r"`-?-?(?:edge|page|space|target|window)[.-][a-z.]+`"
        seen: dict[str, int] = {}
        for found in re.findall(pattern, text):
            place = seen.get(found, 0)
            seen[found] = place + 1
            for what, new in (("gone", "it"), ("misspelt", found[:-1] + "s`")):
                yield (
                    f"words: {name}: {found} {place + 1} {what}",
                    swap(name, found, new, place),
                )
    for old, new in (
        ("56 rem, `window.seam`", "55 rem, `window.seam`"),
        ("23 rem,", "24 rem,"),
        ("From 75 rem", "From 74 rem"),
        ("under 75 rem, 75 times", "under 74 rem, 75 times"),
        ("is 1200 CSS pixels", "is 1199 CSS pixels"),
        ("alone, in product.", "alone, in brand."),
        ("margin: 48px;", "margin: 47px;"),
        ("(width >= 75rem)", "(width >= 74rem)"),
        ("(width >= 75rem)", "(width > 75rem)"),
        ("(width >= 75rem)", "(width < 75rem)"),
        ("@media screen and (width >= 75rem)", "@media (width >= 75rem)"),
        ('  [data-context="product"] {', "  :root, [data-context] {"),
        ("--page-names: 25rem", "--page-margin: 25rem"),
        ('  [data-context="product"] {', '  section[data-context="product"] {'),
        ('  [data-context="product"] {', "  [data-context] {"),
        ("Under\n  56 rem", "From\n  56 rem"),
        ("Under 23 rem", "From 23 rem"),
        ("From 75 rem", "Under 75 rem"),
        ("`--space-group`, `--space-part`", "`--space-part`, `--space-group`"),
        (
            "`--space-within`, `--space-next`",
            "`--space-next`, `--space-within`",
        ),
        ("for `wide`, `narrow` and `sheet`", "for `wide` and `sheet`"),
        (
            "for `wide`, `narrow` and `sheet`",
            "for `wide`, `narrow` and `slide`",
        ),
        ("`page.*` is for", "`page.*` is good for"),
        ("`target.least`", "`target.size`"),
        ("`edge.*`", "`edges.*`"),
        ("`motion.leave`", "`motion.left`"),
        ("say so in `media`", "say so in `medium`"),
        ("`space.next` is\n`--space-next`", "`space.part` is\n`--space-next`"),
    ):
        yield f"rule: {old} to {new}", swap("README.md", old, new)
    for old, new in (
        ("of 75 rem or more; ", "of 74 rem or more; "),
        ("for `wide`, `narrow` and `sheet`", "for `slide` and `cover`"),
        ("The member `media`", "The member `medium`"),
        ("`tokens/extensions.schema.json`", "`tokens/extension.schema.json`"),
        ("`tokens/generated/armorer.css`", "`tokens/armorer.css`"),
    ):
        yield f"words: CHANGELOG.md: {new}", swap("CHANGELOG.md", old, new)


def seed_sheet() -> Iterator[tuple[str, Edit]]:
    text = (ROOT / "tokens" / SHEET).read_text()
    name = f"tokens/{SHEET}"
    lines = [
        found
        for found in re.finditer(r"\n +--(\w+)-[\w-]+: ([^;]+);", text)
        if found[1] != "color"
    ]
    for found in lines:
        line, head = text[: found.start()].count("\n") + 2, found[0].strip()
        near = re.sub(
            r": ([\d.]+)",
            lambda number: f": {float(number[1]) + 0.5:g}",
            found[0],
        ).replace("dashed", "solid")
        for what, new in (("absent", ""), ("near", near)):

            def edit(root: Path, own: re.Match = found, by: str = new) -> None:
                (root / name).write_text(
                    text[: own.start()] + by + text[own.end() :]
                )

            yield f"sheet: line {line}: {head} {what}", edit
    for what, old, new in (
        ("under 74", "(width < 75rem)", "(width < 74rem)"),
        ("under 75, with 75", "(width < 75rem)", "(width <= 75rem)"),
        ("in every medium", "@media screen and (width", "@media (width"),
        (
            "a leaked seam",
            "    --target-least",
            "    --window-seam: 56rem;\n    --target-least",
        ),
        (
            "a leaked colour",
            "    --target-least",
            "    --colour-x: red;\n    --target-least",
        ),
    ):
        yield f"sheet: {what}", swap(name, old, new)


def seed_code() -> Iterator[tuple[str, Edit]]:
    for name in ("window.seam", "window.stack"):
        yield f"code: no {name}", swap(MAIN, f', "{name}"', "")
        yield f"code: wider {name}", swap(MAIN, f'"{name}"', f'"{name[:-1]}"')
        yield f"code: narrower {name}", swap(MAIN, f'"{name}"', f'"{name}."')
    yield (
        "code: the sheet holds no window",
        swap(MAIN, '"window.seam"', '"window."'),
    )
    for group in GROUPS:
        yield f"code: views, no {group}.", swap(MAIN, f' "{group}.",', "")
        yield (
            f"code: views, {group}",
            swap(MAIN, f' "{group}.",', f' "{group}",'),
        )
        yield (
            f"code: views, {group}.a",
            swap(MAIN, f' "{group}.",', f' "{group}.a",'),
        )
    for new in ("window.seam", "window.stack", "page.widest", ""):
        yield (
            f"code: Width {new!r}",
            swap(MAIN, 'Width: "window.wide"', f'Width: "{new}"'),
        )
    yield (
        "code: narrow undrawn",
        swap(
            MAIN,
            "{coverName, slideName}, perm",
            "{coverName, slideName, narrowName}, perm",
        ),
    )
    yield (
        "code: the sections before the blocks",
        swap(
            "internal/css/css.go",
            "\tblocks, err := sheet.blocks(held)\n",
            "\t_, err = sheet.sections(media[sheet.Screen])\n"
            "\tif err != nil {\n\t\treturn nil, err\n\t}\n\n"
            "\tblocks, err := sheet.blocks(held)\n",
        ),
    )
    old = '\tif sheet.Narrow == "" {\n\t\treturn "", nil'
    for new in (
        'sheet.Width == ""',
        'sheet.Narrow == "" || sheet.Width == ""',
        "false",
    ):
        yield (
            f"code: takeWidth {new}",
            swap(VALUES, old, old.replace('sheet.Narrow == ""', new)),
        )


def seed_pairs() -> Iterator[tuple[str, Edit]]:
    table = "tokens/space_test.go"
    whole, narrow = "space.tokens.json", "medium/narrow.tokens.json"
    for file, path, size, unit, row, new, words in (
        (
            whole,
            "page.margin",
            3.5,
            "px",
            '"page.margin": "3.5rem"',
            "3.5px",
            (),
        ),
        (
            whole,
            "page.widest",
            60,
            "rem",
            '"page.widest": "90rem"',
            "60rem",
            (),
        ),
        (
            whole,
            "window.seam",
            40,
            "rem",
            '"window.seam":  "56rem"',
            "40rem",
            ("56 rem,", "40 rem,"),
        ),
        (
            whole,
            "window.seam",
            80,
            "rem",
            '"window.seam":  "56rem"',
            "80rem",
            ("56 rem,", "80 rem,"),
        ),
        (
            whole,
            "window.stack",
            56,
            "rem",
            '"window.stack": "23rem"',
            "56rem",
            ("23 rem,", "56 rem,"),
        ),
        (
            whole,
            "space.group",
            3.75,
            "rem",
            '"space.group": "3.5rem"',
            "3.75rem",
            (),
        ),
        (
            narrow,
            "page.names",
            30,
            "rem",
            '"page.names": "20rem"}',
            "30rem",
            (),
        ),
        (
            narrow,
            "page.margin",
            2,
            "rem",
            '"page.margin": "1.125rem"',
            "2rem",
            (),
        ),
        (
            "context/product.tokens.json",
            "page.names",
            33,
            "rem",
            'lengths["page.names"] = "20rem"',
            "33rem",
            (),
        ),
    ):

        def edit(
            root: Path,
            file: str = file,
            path: str = path,
            value: dict = {"unit": unit, "value": size},
            row: str = row,
            new: str = new,
            words: tuple[str, ...] = words,
        ) -> None:
            data = json.loads((root / "tokens" / file).read_text())
            at(data, tuple(path.split(".")))["$value"] = value
            (root / "tokens" / file).write_text(json.dumps(data, indent=2))
            swap(table, row, re.sub(r'"[^"]*"(\}?)$', rf'"{new}"\1', row))(root)
            if words:
                swap("README.md", *words)(root)

        yield f"pair: {file} {path} {new}, with its row", edit


def seeds() -> Iterator[tuple[str, Edit]]:
    for part in (
        seed_tokens,
        seed_document,
        seed_schema,
        seed_words,
        seed_sheet,
        seed_code,
        seed_pairs,
    ):
        yield from part()


def run(root: Path, *command: str) -> tuple[int, str]:
    done = subprocess.run(
        [*CAP, *command],
        cwd=root,
        env={
            **os.environ,
            "GOMAXPROCS": "1",
            "PATH": f"{BROWSER}:{os.environ['PATH']}",
        },
        stdout=subprocess.PIPE,
        stderr=subprocess.STDOUT,
        text=True,
        check=False,
    )
    if done.returncode in {124, 137}:
        return (
            done.returncode,
            f"--- FAIL: stopped_by_the_cap_{done.returncode}",
        )
    return done.returncode, done.stdout


def failed(said: str) -> list[str]:
    found = re.findall(r"^--- FAIL: (\w+)", said, re.MULTILINE)
    return found or ["panic or no test"]


def judge(seed: tuple[str, Edit]) -> str:
    name, edit = seed
    with tempfile.TemporaryDirectory(dir=os.environ.get("TMPDIR")) as folder:
        root = Path(folder) / "monad/armorer"
        for part in ("tokens", "fonts"):
            shutil.copytree(
                ROOT / part,
                root / part,
                copy_function=os.link if part == "fonts" else shutil.copy,
            )
        for part in ("README.md", "CHANGELOG.md", "go.mod", "go.sum"):
            shutil.copy(ROOT / part, root / part)
        boot = "../monados/docs/benchmarks/boot.md"
        (root / boot).parent.mkdir(parents=True)
        shutil.copy(ROOT / boot, root / boot)
        if name.startswith(("code", "pair")):
            for part in ("cmd", "internal", "scripts"):
                shutil.copytree(ROOT / part, root / part)
        edit(root)
        if name.startswith("code"):
            status, said = run(
                root,
                *("go", "test", "-timeout", "60s"),
                *("./cmd/generate", "./internal/css"),
            )
            return f"{name}\t{'survived' if status == 0 else ' '.join(failed(said))}"
        if name.startswith(("token", "document", "file", "pair")):
            for made in (SHEET, VIEWS):
                done = subprocess.run(
                    [*CAP, BIN / "generate", root / "tokens", made],
                    capture_output=True,
                    check=False,
                )
                if done.returncode != 0:
                    return f"{name}\tgenerate stops: {done.stderr.decode().strip()}"
                (root / "tokens" / made).write_bytes(done.stdout)
        test, own = str(BIN / "tokens.test"), root / "tokens"
        if name.startswith("pair"):
            status, said = run(
                root,
                *("go", "test", "-timeout", "60s", "-skip", "Browser"),
                "./tokens",
            )
            return f"{name}\t{'survived' if status == 0 else ' '.join(failed(said))}"
        steps = [["-test.run", QUICK], ["-test.skip", QUICK]]
        if name.startswith(("sheet", "rule")):
            steps = [
                ["-test.run", "TestBrowser"],
                ["-test.skip", "TestBrowser"],
            ]
        if name.startswith("none"):
            steps = [[]]
        for step in steps:
            status, said = run(own, test, "-test.timeout", "60s", *step)
            if status != 0:
                return f"{name}\t{' '.join(failed(said))}"
    return f"{name}\tsurvived"


def main() -> None:
    chosen = [
        (name, lambda _: None)
        for name in ("none", "code: none")
        if name.startswith(ONLY)
    ]
    chosen += [seed for seed in seeds() if seed[0].startswith(ONLY)]
    results = []
    with ThreadPoolExecutor(int(os.environ.get("WORKERS", "4"))) as pool:
        for line in pool.map(judge, chosen):
            results.append(line)
            print(line, flush=True)
    lost = [line for line in results if line.endswith("\tsurvived")]
    print(f"\n{len(results)} runs, {len(lost)} with every test green")


if __name__ == "__main__":
    main()
