# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Seed faults in the styles of the text, one at a time, and say which test catches each.

faults.py SOURCE SCRATCH RUN PART: SOURCE is armorer/ with the change, SCRATCH a new folder,
RUN a program that runs a command in a folder with the pinned tools, RUN FOLDER COMMAND, and
PART is members, each member of each style alone; rules, a value that is wrong together with
its signed row, so the signed table is left out; words, the sentences; or code.
"""

import json
import re
import shutil
import subprocess
import sys
from collections.abc import Callable, Iterator
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
from queue import Queue
from typing import Any

Data = dict[str, Any]
Edit = Callable[[str], str]
Fault = tuple[str, str, Edit]

KEY = "io.github.andreaaazo.armorer"
WORKERS = 2
CAP = "systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0".split()
CAP += ["timeout", "120"]
STOPPED = (124, 137)
WIDE = "tokens/type.tokens.json"
NARROW = "tokens/medium/narrow.tokens.json"
SHEET = "tokens/medium/sheet.tokens.json"
SLIDE = "tokens/medium/slide.tokens.json"
COVER = "tokens/medium/cover.tokens.json"
PRODUCT = "tokens/context/product.tokens.json"
BRAND = "tokens/context/brand.tokens.json"
FILES = (WIDE, PRODUCT, BRAND, NARROW, SHEET, SLIDE, COVER)
PRIMITIVES = "tokens/primitive.tokens.json"
DOCUMENT = "tokens/armorer.resolver.json"
EXTENSIONS = "tokens/extensions.schema.json"
SPACE = "tokens/space.tokens.json"
PAIRS = "tokens/contrast.json"
MOVING = "tokens/motion/moving.tokens.json"
THEMES = ("tokens/theme/light.tokens.json", "tokens/theme/dark.tokens.json")
INKS = (
    "disabled",
    "display",
    "inverse",
    "link",
    "placeholder",
    "primary",
    "secondary",
)
SIGNED = "TestTokensAreTheSignedOnes"


def data(change: Callable[[Data], object]) -> Edit:
    """Change the data of a JSON file."""

    def edit(content: str) -> str:
        held = json.loads(content)
        change(held)
        return json.dumps(held, indent=2, ensure_ascii=False) + "\n"

    return edit


def text(old: str, new: str) -> Edit:
    """Replace a text that a file holds once, whatever its line breaks."""
    pattern = r"\s+".join(re.escape(word) for word in old.split(" "))

    def edit(content: str) -> str:
        changed, count = re.subn(pattern, lambda _: new, content)
        if count != 1:
            message = f"{old!r} is there {count} times"
            raise ValueError(message)
        return changed

    return edit


def at(held: Data, path: str) -> Data:
    """Give what a path of a file holds."""
    for name in path.split("."):
        held = held[name]
    return held


def styles_in(held: Data, path: str = "type") -> Iterator[tuple[str, Data]]:
    """Give each style of a file with its path."""
    for name, value in at(held, path).items():
        if not name.startswith("$"):
            here = f"{path}.{name}"
            if "$value" in value:
                yield here, value
            else:
                yield from styles_in(held, here)


def put(path: str, name: str, new: object) -> Edit:
    """Change one member of the value of a style, a length by its number alone."""

    def change(held: Data) -> None:
        style = at(held, path)["$value"]
        if isinstance(style[name], dict) and isinstance(new, int | float):
            style[name]["value"] = new
        else:
            style[name] = new

    return data(change)


def ink(path: str, new: str) -> Edit:
    """Change the ink of a style."""
    return data(lambda held: at(held, path)["$extensions"][KEY].update(ink=new))


def member_faults(source: Path) -> Iterator[Fault]:
    """Change each member of each style alone, up and down, and take each away."""
    others = {
        "fontFamily": [
            f"{{primitive.family.{name}}}"
            for name in ("barlow", "inter", "jetbrains-mono", "literata")
        ],
        "fontWeight": [
            f"{{primitive.weight.{name}}}"
            for name in ("regular", "medium", "semibold")
        ],
    }
    held_by = {
        "figures": ("proportional", "tabular"),
        "ink": tuple(f"color.text.{name}" for name in INKS),
        "ligatures": (),
        "trim": (),
        "wrap": (),
    }
    for file in FILES:
        for path, style in styles_in(json.loads((source / file).read_text())):
            for name, value in style["$value"].items():
                if name in others:
                    news = [new for new in others[name] if new != value]
                else:
                    number = (
                        value["value"] if isinstance(value, dict) else value
                    )
                    news = [round(number + step, 5) for step in (0.001, -0.001)]
                for new in news:
                    yield f"{path} {name} {new}", file, put(path, name, new)
                if isinstance(value, dict):
                    other = "px" if value["unit"] == "rem" else "rem"
                    yield (
                        f"{path} {name} in {other}",
                        file,
                        data(
                            lambda held, path=path, name=name, other=other: at(
                                held, path
                            )["$value"][name].update(unit=other)
                        ),
                    )
            for name, value in style["$extensions"][KEY].items():
                yield (
                    f"{path} without {name}",
                    file,
                    data(
                        lambda held, path=path, name=name: at(held, path)[
                            "$extensions"
                        ][KEY].pop(name)
                    ),
                )
                for new in held_by[name]:
                    if new != value:
                        yield (
                            f"{path} {name} {new}",
                            file,
                            data(
                                lambda held, path=path, name=name, new=new: at(
                                    held, path
                                )["$extensions"][KEY].update({name: new})
                            ),
                        )
            up, _, last = path.rpartition(".")
            yield (
                f"{path} with no words",
                file,
                data(
                    lambda held, path=path: at(held, path).pop("$description")
                ),
            )
            yield (
                f"{path} gone",
                file,
                data(lambda held, up=up, last=last: at(held, up).pop(last)),
            )
    primitives = json.loads((source / PRIMITIVES).read_text())["primitive"]
    for group, news in (
        ("family", [["Arial", "serif"]]),
        ("weight", [401, 499, 501, 599]),
    ):
        for name in primitives[group]:
            if name.startswith("$"):
                continue
            path = f"primitive.{group}.{name}"
            yield (
                f"{path} with no words",
                PRIMITIVES,
                data(
                    lambda held, path=path: at(held, path).pop("$description")
                ),
            )
            for new in news:
                yield (
                    f"{path} {new}",
                    PRIMITIVES,
                    data(
                        lambda held, path=path, new=new: at(held, path).update(
                            {"$value": new}
                        )
                    ),
                )


def longer_lines(held: Data) -> None:
    """Give a pixel more to the line of the text, and to each style that has it."""
    sizes = {
        path: style["$value"]["fontSize"]["value"]
        * (16 if style["$value"]["fontSize"]["unit"] == "rem" else 1)
        for path, style in styles_in(held)
    }
    lines = {
        path: round(size * at(held, path)["$value"]["lineHeight"])
        for path, size in sizes.items()
    }
    for path, size in sizes.items():
        if lines[path] == lines["type.body"]:
            line = round((lines[path] + 1) / size, 4)
            at(held, path)["$value"]["lineHeight"] = line


def longer_distances(held: Data) -> None:
    """Make the four distances longer together, so that they still agree."""
    for name in ("within", "next", "group", "part"):
        held["space"][name]["$value"]["value"] *= 1.5


def rule_faults(source: Path) -> Iterator[Fault]:
    """Give the values that are wrong even when their signed row says the same."""
    small = ("body", "code", "data", "label", "proof", "strong", "voice")
    for file, size, line in (
        (WIDE, 1.0625, 1.647),
        (SHEET, 15, 1.6667),
        (SLIDE, 26, 1.5385),
        (COVER, 55, 1.2727),
    ):
        held = dict(styles_in(json.loads((source / file).read_text())))
        for name in small:
            if f"type.{name}" in held:
                yield (
                    f"{file} {name} too small, at {size}",
                    file,
                    data(
                        lambda held, name=name, size=size, line=line: (
                            held["type"][name]["$value"].update(
                                lineHeight=line
                            ),
                            held["type"][name]["$value"]["fontSize"].update(
                                value=size
                            ),
                        )
                    ),
                )
    for file, line in ((WIDE, 1.4444), (SHEET, 1.4375), (SLIDE, 1.4722)):
        for name in small[:-1]:
            yield (
                f"{file} {name} on tight lines, {line}",
                file,
                put(f"type.{name}", "lineHeight", line),
            )
    for file in FILES:
        for path, style in styles_in(json.loads((source / file).read_text())):
            for step in (0.02, -0.02):
                line = round(style["$value"]["lineHeight"] + step, 4)
                yield (
                    f"{file} {path} on a line of no whole pixel, {line}",
                    file,
                    put(path, "lineHeight", line),
                )
            now = style["$extensions"][KEY]["ink"]
            for new in ("primary", "display", "secondary"):
                if now != f"color.text.{new}":
                    yield (
                        f"{file} {path} in the ink {new}",
                        file,
                        ink(path, f"color.text.{new}"),
                    )
            if "claim" in path:
                step = (
                    0.0625
                    if style["$value"]["fontSize"]["unit"] == "rem"
                    else 1
                )
                for new in (step, -step):
                    size = style["$value"]["fontSize"]["value"] + new
                    yield (
                        f"{file} {path} at {size}",
                        file,
                        put(path, "fontSize", size),
                    )
    for file in (WIDE, SHEET, SLIDE, COVER):
        yield f"{file} on lines of a pixel more", file, data(longer_lines)
    for file in (SPACE, SHEET, SLIDE, COVER):
        yield (
            f"{file} with distances of a longer line",
            file,
            data(longer_distances),
        )
    for file, name, size in (
        (COVER, "type.claim.unclear", 158),
        (COVER, "type.claim.unclear", 157.9),
    ):
        yield f"{file} {name} at {size}", file, put(name, "fontSize", size)
    for name in ("body", "heading", "label", "strong", "voice"):
        yield (
            f"{name} tighter than its face",
            WIDE,
            put(f"type.{name}", "letterSpacing", -0.01),
        )
    for name, weights in (
        ("label", ("regular", "semibold")),
        ("strong", ("regular", "medium")),
    ):
        for weight in weights:
            yield (
                f"{name} at the weight {weight}",
                WIDE,
                put(
                    f"type.{name}",
                    "fontWeight",
                    f"{{primitive.weight.{weight}}}",
                ),
            )
    yield (
        "a family written as a value",
        WIDE,
        put("type.body", "fontFamily", ["Inter", "sans-serif"]),
    )
    yield (
        "a weight written as a value",
        WIDE,
        put("type.body", "fontWeight", 400),
    )
    yield (
        "a face that the project does not ship",
        PRIMITIVES,
        data(
            lambda held: held["primitive"]["family"].update(
                arial={"$description": "A face.", "$value": ["Arial", "serif"]}
            )
        ),
    )
    yield (
        "Barlow by another name",
        PRIMITIVES,
        data(
            lambda held: held["primitive"]["family"]["barlow"].update(
                {"$value": ["Barlow Condensed", "sans-serif"]}
            )
        ),
    )
    yield (
        "a style in a theme",
        THEMES[0],
        data(lambda held: held.update(type={"$type": "typography"})),
    )
    yield (
        "styles with no type",
        WIDE,
        data(lambda held: held["type"].pop("$type")),
    )
    yield (
        "a style named by its size",
        WIDE,
        data(lambda held: held["type"].update(small=held["type"]["body"])),
    )
    for new in (27, 29):
        yield (
            f"the farthest line of a motion starts at {new}",
            MOVING,
            data(
                lambda held, new=new: held["motion"]["line"]["start"]["3"][
                    "$value"
                ].update(value=new)
            ),
        )
    rules = json.loads((source / PAIRS).read_text())["rules"]
    for index, rule in enumerate(rules):
        if rule["use"] not in ("text", "spot"):
            continue
        name = f"the pairs of {rule['token']} at {rule.get('weight')}"
        yield (
            f"{name} gone",
            PAIRS,
            data(lambda held, i=index: held["rules"].pop(i)),
        )
        for new in (400, 500, 600, 700):
            if new != rule.get("weight"):
                yield (
                    f"{name} at {new}",
                    PAIRS,
                    data(
                        lambda held, i=index, new=new: held["rules"][i].update(
                            weight=new
                        )
                    ),
                )
        for ground in rule["on"]:
            yield (
                f"{name} not on {ground}",
                PAIRS,
                data(
                    lambda held, i=index, ground=ground: held["rules"][i][
                        "on"
                    ].remove(ground)
                ),
            )


def in_words(path: str, old: str, new: str) -> Edit:
    """Change the words of a token, and fail when they do not hold the old ones."""

    def change(held: Data) -> None:
        token = at(held, path)
        if old not in token["$description"]:
            message = f"{path} does not say {old!r}"
            raise ValueError(message)
        token["$description"] = token["$description"].replace(old, new)

    return data(change)


def word_faults(source: Path) -> Iterator[Fault]:
    """Change each name and number of each sentence that is told to a reader."""
    readme = (source / "README.md").read_text()
    changes = (source / "CHANGELOG.md").read_text()
    starts = (
        ("README.md", readme, "The styles of the text"),
        ("README.md", readme, "Three texts"),
        ("README.md", readme, "Selected text"),
        ("CHANGELOG.md", changes, "The styles of the text"),
        ("CHANGELOG.md", changes, "`color.text.primary` and"),
        ("CHANGELOG.md", changes, "The primitives under"),
        ("CHANGELOG.md", changes, "The member"),
    )
    for file, content, start in starts:
        begin = content.index("\n- " + start)
        ending = re.search(r"\n(- |\n)", content[begin + 3 :])
        end = begin + 3 + (ending.start() if ending else 0)
        item = content[begin:end]
        for found in re.finditer(
            r"`[^`]+`|\d+(?:\.\d+)?|\]\([^)]+\)|\b(?:two|three|four|one|third|"
            r"thirds|Product|Brand|wide|cover|slide|narrow|sheet|A4|larger|"
            r"never|not|APCA|Lc|no)\b",
            item,
        ):
            for new in replacements(found.group()):
                here, there = begin + found.start(), begin + found.end()
                yield (
                    f"{file}, {start!r}: {found.group()} as {new}",
                    file,
                    lambda _, content=content, here=here, there=there, new=new: (
                        content[:here] + new + content[there:]
                    ),
                )
    described = [
        (file, path, style["$description"])
        for file in FILES
        for path, style in styles_in(json.loads((source / file).read_text()))
    ]
    described += [
        (
            file,
            f"color.text.{name}",
            json.loads((source / file).read_text())["color"]["text"][name][
                "$description"
            ],
        )
        for file in THEMES
        for name in ("disabled", "display", "primary")
    ]
    for file, path, words in described:
        for found in re.finditer(
            r"color\.[a-z.]+[a-z]|\d+|\b(?:two|three|four|never|state)\b", words
        ):
            for new in replacements(found.group()):
                yield (
                    f"{file} {path}: {found.group()} as {new}",
                    file,
                    in_words(path, found.group(), new),
                )
    for old, new in (
        ("Product and Brand have", "Product has"),
        ("Product and Brand have", "Evidence and Brand have"),
        ("a larger title", "a smaller title"),
        ("In a wide window, Product", "In a narrow window, Product"),
    ):
        yield (
            f"the document: {old} as {new}",
            DOCUMENT,
            text(old, new),
        )


def other(name: str) -> list[str]:
    """Give another name of the same kind that exists too, for a name that has one."""
    pairs = {
        "context": "theme",
        "medium": "motion",
        "color.text.disabled": "color.text.placeholder",
        "color.text.display": "color.text.secondary",
        "color.text.primary": "color.text.secondary",
        "--color-text-display": "--color-text-secondary",
        "--color-text-placeholder": "--color-text-disabled",
        "--color-action-destructive-pressed": "--color-action-primary-pressed",
        "tokens/armorer.resolver.json": "tokens/contrast.json",
        "tokens/context/": "tokens/theme/",
        "tokens/extensions.schema.json": "tokens/constraints.schema.json",
        "tokens/medium/": "tokens/motion/",
        "tokens/type.tokens.json": "tokens/primitive.tokens.json",
        "type.body": "type.proof",
        "type.claim.3": "type.claim.4",
        "type.title": "type.heading",
    }
    return [pairs[name]] if name in pairs else []


def replacements(word: str) -> list[str]:
    """Give what stands for a word: a near one of its kind."""
    if word.startswith("]("):
        return [word[:-1] + "x)", *(f"]({one})" for one in other(word[2:-1]))]
    if word.startswith("`"):
        return [word[:-1] + "x`", *(f"`{one}`" for one in other(word[1:-1]))]
    if word.startswith("color."):
        return ["color.text.link", ""]
    if re.fullmatch(r"\d+(\.\d+)?", word):
        step = 0.1 if "." in word else 1
        return [f"{float(word) + step:g}", f"{float(word) - step:g}"]
    near = {
        "one": "two",
        "two": "three",
        "three": "four",
        "four": "three",
        "third": "quarter",
        "thirds": "fifths",
        "Product": "Evidence",
        "Brand": "Evidence",
        "wide": "narrow",
        "narrow": "wide",
        "cover": "slide",
        "slide": "cover",
        "sheet": "slide",
        "A4": "A3",
        "larger": "smaller",
        "never": "always",
        "not": "also",
        "no": "a",
        "APCA": "WCAG",
        "Lc": "ratio",
        "state": "link",
    }
    return [near[word]]


def code_faults(source: Path) -> Iterator[Fault]:
    """Give the faults of the generator, of the table, of the document and the schema."""
    main = "cmd/generate/main.go"
    for name, after in (
        ("sheetName", '"window.seam"'),
        ("viewsName", '"edge."'),
    ):
        yield (
            f"the styles enter the file of {name}",
            main,
            text(f"typePrefix, {after}", after),
        )
        yield (
            f"a group almost called type leaves the file of {name}",
            main,
            text(f"typePrefix, {after}", f'"type", {after}'),
        )
    least = "internal/contrast/least.go"
    row = [0, 0, 0, 90, 75, 70, 60, 60, 0]
    old = ", ".join(map(str, row)) + "}}"
    for index, number in enumerate(row):
        for new in {number + 1, max(number - 1, 0)} - {number}:
            near = [*row[:index], new, *row[index + 1 :]]
            yield (
                f"the row of 16 px: {near}",
                least,
                text(old, ", ".join(map(str, near)) + "}}"),
            )
    for size in (15, 17):
        yield (
            f"the row of 16 px at {size}",
            least,
            text("{16, [...]", f"{{{size}, [...]"),
        )
    held = json.loads((source / DOCUMENT).read_text())
    yield (
        "the styles after the choices",
        DOCUMENT,
        data(
            lambda held: held["resolutionOrder"].append(
                held["resolutionOrder"].pop(
                    held["resolutionOrder"].index({"$ref": "#/sets/type"})
                )
            )
        ),
    )
    yield (
        "the styles out of the order",
        DOCUMENT,
        data(
            lambda held: held["resolutionOrder"].remove({"$ref": "#/sets/type"})
        ),
    )
    for modifier in ("context", "medium"):
        for name, files in held["modifiers"][modifier]["contexts"].items():
            for index, file in enumerate(files):
                yield (
                    f"{name} without {file['$ref']}",
                    DOCUMENT,
                    data(
                        lambda held, m=modifier, n=name, i=index: held[
                            "modifiers"
                        ][m]["contexts"][n].pop(i)
                    ),
                )
    schema = json.loads((source / EXTENSIONS).read_text())

    def places(node: Data, path: tuple[str, ...]) -> Iterator[tuple[str, ...]]:
        for name, value in node.items():
            yield (*path, name)
            if isinstance(value, dict):
                yield from places(value, (*path, name))

    for place in places(schema, ()):

        def drop(held: Data, place: tuple[str, ...] = place) -> None:
            for name in place[:-1]:
                held = held[name]
            held.pop(place[-1])

        yield f"the schema without {'/'.join(place)}", EXTENSIONS, data(drop)
    for old, new in (
        ('"^color', '"color'),
        ('+$"', '+"'),
        ("[a-z0-9]", "[a-zA-Z0-9]"),
        ("[a-z0-9]+)+$", "[a-z0-9]*)+$"),
        (")+$", ")*$"),
        ('"minProperties": 1', '"minProperties": 0'),
        ('"minProperties": 1', '"minProperties": 2'),
    ):
        yield f"the schema: {new} for {old}", EXTENSIONS, text(old, new)


def main() -> int:
    """Seed each fault in a copy that passes whole, and give the tests that see it."""
    source, scratch, run, part = (
        Path(sys.argv[1]),
        Path(sys.argv[2]),
        sys.argv[3],
        sys.argv[4],
    )
    faults = list(
        {
            "members": member_faults,
            "rules": rule_faults,
            "words": word_faults,
            "code": code_faults,
        }[part](source)
    )
    if len(sys.argv) > 5:
        share, shares = map(int, sys.argv[5].split("/"))
        faults = faults[share::shares]
    folders: Queue[Path] = Queue()
    for number in range(WORKERS):
        folder = scratch / f"copy-{number}"
        shutil.copytree(source, folder)
        folders.put(folder)
    for link in re.findall(
        r"\]\(\.\./([^)#]+)", (source / "README.md").read_text()
    ):
        (scratch / link).parent.mkdir(parents=True, exist_ok=True)
        shutil.copy(source.parent / link, scratch / link)
    only = {
        "members": f"{SIGNED}|Description|Described|OfficialSchemas|Extensions",
        "rules": "Style|Claim|Text|Lines|Heading|Ink|Face|Line|Kind|Grammar|Pair|"
        "Extensions|Described|TypesIts",
        "words": "Reader|Readme|Changelog|Description|Claim|Described|Same|Ink",
        "code": ".",
    }[part]
    skip = "Browser|TestPairsAreTheSignedOnes" + (
        f"|{SIGNED}" if part == "rules" else ""
    )
    program = scratch.resolve() / "tokens.test"
    subprocess.run(
        [*CAP, run, str(source), "go", "test", "-c", "-o", str(program)]
        + ["./tokens"],
        check=True,
    )
    held_data = [*CAP, str(program), "-test.timeout", "60s"]
    subprocess.run(
        [*held_data, "-test.run", only, "-test.skip", skip],
        cwd=scratch / "copy-0" / "tokens",
        check=True,
    )
    held_code = ["go", "test", "-timeout", "60s", "-skip", skip]
    held_code += ["./internal/contrast", "./cmd/generate"]
    if part == "code":
        subprocess.run(
            [*CAP, run, str(scratch / "copy-0"), *held_code], check=True
        )

    def seed(fault: Fault) -> tuple[bool, str]:
        name, file, edit = fault
        folder = folders.get()
        try:
            held = (folder / file).read_text()
            (folder / file).write_text(edit(held))
            if file.endswith(".go"):
                command = [*CAP, run, str(folder), *held_code]
                place = folder
            else:
                command = [*held_data, "-test.run", only, "-test.skip", skip]
                place = folder / "tokens"
            tries = [command]
            if part == "members":
                tries = [[*held_data, "-test.run", SIGNED], command]
            for command in tries:
                ran = subprocess.run(
                    command,
                    cwd=place,
                    capture_output=True,
                    text=True,
                    check=False,
                )
                if ran.returncode:
                    break
            (folder / file).write_text(held)
        finally:
            folders.put(folder)
        output = ran.stdout + ran.stderr
        failed = sorted(set(re.findall(r"^--- FAIL: (\w+)", output, re.M)))
        if ran.returncode in STOPPED:
            return True, f"capped | {name} | status {ran.returncode}"
        if ran.returncode and not failed:
            return True, f"stops  | {name} | {output.strip()[:160]!r}"
        seen = "caught" if failed else "MISSED"
        return bool(failed), f"{seen} | {name} | {', '.join(failed)}"

    count = 0
    with ThreadPoolExecutor(WORKERS) as pool:
        for caught, row in pool.map(seed, faults):
            count += caught
            print(row.rstrip(" |"), flush=True)
    print(f"{count} caught of {len(faults)}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
