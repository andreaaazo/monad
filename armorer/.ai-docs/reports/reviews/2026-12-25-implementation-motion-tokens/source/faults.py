# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Seed the faults of form that a list of values cannot give, one at a time.

python3 faults.py BEFORE AFTER [START]: two copies of armorer/, without and with the
change; with START, only the faults of form whose name starts so.
First the guard, the lists, the order and the files, each fault with the tests that fail.
Then the type of each top group taken away or changed, on BEFORE with the old test of the
types and on AFTER with every test: what the old one alone refuses would be lost.
"""

import json
import re
import shutil
import subprocess
import sys
import tempfile
from collections.abc import Callable
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

BEFORE, AFTER = Path(sys.argv[1]), Path(sys.argv[2])
COPIED = ("cmd", "internal", "scripts", "tokens")
SINGLE = ("go.mod", "go.sum", "CHANGELOG.md", "README.md")
MAIN, TESTS = "cmd/generate/main.go", "tokens/tokens_test.go"
MOTION = "tokens/motion_test.go"
ONLY = sys.argv[3] if len(sys.argv) > 3 else ""
RESOLVER = "tokens/armorer.resolver.json"
STILL, MOVING = "motion/still.tokens.json", "motion/moving.tokens.json"
CONSTANT = "motion/constant.tokens.json"
CALL = r"(\tpermutations, err = leaveOutChoice\(.*?\n\t\}\n\n)"
Edit = Callable[[Path], None]


def swap(name: str, old: str, new: str, count: int = 1) -> Edit:
    def edit(root: Path) -> None:
        text = (root / name).read_text()
        if text.count(old) != count:
            sys.exit(f"{name}: {old!r} stands {text.count(old)} times")
        (root / name).write_text(text.replace(old, new))

    return edit


def nth(name: str, pattern: str, new: str, place: int) -> Edit:
    def edit(root: Path) -> None:
        text = (root / name).read_text()
        found = list(re.finditer(pattern, text, re.DOTALL))[place]
        (root / name).write_text(
            text[: found.start()] + new + text[found.end() :]
        )

    return edit


def data(name: str, change: Callable[[dict], object]) -> Edit:
    def edit(root: Path) -> None:
        file = json.loads((root / name).read_text())
        change(file)
        (root / name).write_text(json.dumps(file, indent=2) + "\n")

    return edit


def files(choice: str, value: str, names: list[str]) -> Edit:
    return data(
        RESOLVER,
        lambda file: file["modifiers"][choice]["contexts"].update(
            {value: [{"$ref": name} for name in names]}
        ),
    )


def order(names: list[str]) -> Edit:
    return data(
        RESOLVER,
        lambda file: file.update(
            resolutionOrder=[{"$ref": f"#/{name}"} for name in names]
        ),
    )


def motion(name: str, change: Callable[[dict], object]) -> Edit:
    return data(f"tokens/{name}", lambda file: change(file["motion"]))


def again(path: str, name: str) -> Edit:
    parts = path.split(".")
    source = json.loads((AFTER / f"tokens/{CONSTANT}").read_text())
    for part in parts:
        source = source[part]
    kind = {"line": "dimension", "fade": "transition"}[parts[1]]

    def change(file: dict) -> None:
        for part in parts[:-1]:
            file = file.setdefault(part, {})
        file[parts[-1]] = {"$type": kind, **source}

    return data(f"tokens/{name}", change)


def later(root: Path) -> None:
    text = (root / MAIN).read_text()
    call = re.search(CALL, text, re.DOTALL)
    drop = "\tpermutations = slices.DeleteFunc(permutations, isUndrawn)\n\n"
    (root / MAIN).write_text(
        text.replace(call[1], "", 1).replace(drop, drop + call[1])
    )


PLACE = "\t\t\treturn maps.Equal(other.Input, input) &&\n\t\t\t\treflect.DeepEqual(other.Tokens, permutation.Tokens)\n"
FORM: dict[str, Edit] = {
    "none": lambda _: None,
    "guard: not called for the sheet": nth(MAIN, CALL, "", 0),
    "guard: not called for the views": nth(MAIN, CALL, "\t_ = document\n\n", 1),
    "guard: called for the sheet after its undrawn views": later,
    "guard: compares the inputs alone": swap(
        MAIN,
        PLACE,
        "\t\t\treturn maps.Equal(other.Input, input) && reflect.DeepEqual(0, 0)\n",
    ),
    "guard: compares the tokens alone": swap(
        MAIN,
        PLACE,
        "\t\t\treturn maps.Equal(input, input) &&\n"
        "\t\t\t\treflect.DeepEqual(other.Tokens, permutation.Tokens)\n",
    ),
    "guard: compares the theme alone": swap(
        MAIN,
        "maps.Equal(other.Input, input) &&",
        "other.Input[themeName] == input[themeName] &&",
    ),
    "guard: compares all but the context": swap(
        MAIN,
        "maps.Equal(other.Input, input) &&",
        'other.Input[themeName] == input[themeName] && other.Input["medium"] == input["medium"] &&',
    ),
    "guard: compares all but the medium": swap(
        MAIN,
        "maps.Equal(other.Input, input) &&",
        'other.Input[themeName] == input[themeName] && other.Input["context"] == input["context"] &&',
    ),
    "guard: compares how many tokens": swap(
        MAIN,
        "reflect.DeepEqual(other.Tokens, permutation.Tokens)",
        "len(other.Tokens) == len(permutation.Tokens) && !reflect.DeepEqual(input, nil)",
    ),
    "guard: keeps full by name": swap(
        MAIN, "usual := defaultOf(document, name)", 'usual := "full"'
    ),
    "guard: keeps reduced": swap(
        MAIN, "usual := defaultOf(document, name)", 'usual := "reduced"'
    ),
    "guard: keeps every view": swap(
        MAIN, "return kept, nil", "return permutations, nil"
    ),
    "guard: leaves the choice in the input": swap(
        MAIN,
        "\t\t\tpermutation.Input = withoutChoice(permutation.Input, name)\n",
        "",
    ),
    "guard: asks the kept views alone": swap(
        MAIN,
        "for _, permutation := range permutations {\n\t\tinput",
        "for _, permutation := range kept {\n\t\tinput",
    ),
    "guard: changes the input of its caller": swap(
        MAIN, "\tinput = maps.Clone(input)\n", ""
    ),
    "guard: says nothing of the default": nth(
        MAIN, r"\tif len\(kept\) == 0 \{.*?\n\t\}\n\n", "", 0
    ),
    "list: motion with no dot": swap(MAIN, '= "motion."', '= "motion"'),
    "list: motion with no dot, in the views alone": swap(
        MAIN,
        "viewsName: {primitivePrefix, motionPrefix}",
        'viewsName: {primitivePrefix, "motion"}',
    ),
    "list: the sheet reads the list of the views": nth(
        MAIN,
        r"resolveRoles\(dir, sheetName\)",
        "resolveRoles(dir, viewsName)",
        0,
    ),
    "list: only the lines of the motion": swap(
        MAIN, '= "motion."', '= "motion.line."'
    ),
    "list: the sheet does not name the motion": swap(
        MAIN,
        "sheetName: {primitivePrefix, motionPrefix}",
        "sheetName: {primitivePrefix}",
    ),
    "list: the views do not name the motion": swap(
        MAIN,
        "viewsName: {primitivePrefix, motionPrefix}",
        "viewsName: {primitivePrefix}",
    ),
    "files: Evidence moves": files("context", "evidence", [MOVING]),
    "files: Evidence names none": files("context", "evidence", []),
    "files: Product is still": files("context", "product", [STILL]),
    "files: Product names none": files("context", "product", []),
    "files: Product names still last": files(
        "context", "product", [MOVING, STILL]
    ),
    "files: Product names still first (as signed)": files(
        "context", "product", [STILL, MOVING]
    ),
    "files: Brand names no dose": files(
        "context",
        "brand",
        ["theme/dark.tokens.json", "context/brand.tokens.json"],
    ),
    "files: reduced names none": files("motion", "reduced", []),
    "files: reduced moves": files("motion", "reduced", [MOVING]),
    "files: full moves everyone": files("motion", "full", [MOVING]),
    "files: the default is reduced": data(
        RESOLVER,
        lambda file: file["modifiers"]["motion"].update(default="reduced"),
    ),
    "files: motion has no default": data(
        RESOLVER, lambda file: file["modifiers"]["motion"].pop("default")
    ),
    "order: motion before medium": order(
        [
            "sets/primitive",
            "sets/constant",
            "modifiers/theme",
            "modifiers/context",
            "modifiers/motion",
            "modifiers/medium",
        ]
    ),
    "order: motion before context": order(
        [
            "sets/primitive",
            "sets/constant",
            "modifiers/theme",
            "modifiers/motion",
            "modifiers/context",
            "modifiers/medium",
        ]
    ),
    "order: constant first": order(
        [
            "sets/constant",
            "sets/primitive",
            "modifiers/theme",
            "modifiers/context",
            "modifiers/medium",
            "modifiers/motion",
        ]
    ),
    "tokens: a start of still written by hand": motion(
        STILL,
        lambda group: group["line"]["start"]["1"].update(
            {"$value": {"unit": "px", "value": 1}}
        ),
    ),
    "tokens: still gives a width": motion(
        STILL,
        lambda group: group["line"].update(
            width={"$description": "x", "$value": "{motion.line.rest.1}"}
        ),
    ),
    "tokens: moving lacks leave": motion(
        MOVING, lambda group: group.pop("leave")
    ),
    "tokens: still lacks leave": motion(
        STILL, lambda group: group.pop("leave")
    ),
    "tokens: a fourth line": motion(
        MOVING,
        lambda group: group["line"]["start"].update(
            {
                "4": {
                    "$description": "x",
                    "$value": {"unit": "px", "value": 28},
                }
            }
        ),
    ),
    "tokens: an event nobody signed": motion(
        MOVING,
        lambda group: group.update(
            hover=dict(group["arrive"], **{"$description": "x"})
        ),
    ),
    "tokens: leave with no words": motion(
        MOVING, lambda group: group["leave"].pop("$description")
    ),
    "tokens: leave with no type": motion(
        MOVING, lambda group: group["leave"].pop("$type")
    ),
    "tokens: the starts of still with no type": motion(
        STILL, lambda group: group["line"].pop("$type")
    ),
    "tokens: a colour in the file of the motion": data(
        f"tokens/{MOVING}",
        lambda file: file.update(
            color={
                "$type": "color",
                "text": {
                    "primary": {
                        "$description": "x",
                        "$value": "{primitive.brand.void-black}",
                    }
                },
            }
        ),
    ),
    "tokens: a slide with a motion": data(
        "tokens/medium/slide.tokens.json",
        lambda file: file.update(
            motion=json.loads((AFTER / f"tokens/{MOVING}").read_text())[
                "motion"
            ]
        ),
    ),
    "tokens: the width again in still": again("motion.line.width", STILL),
    "tokens: the short fade again in still": again("motion.fade", STILL),
    "tokens: the ends again in still": again("motion.line.rest", STILL),
    "tokens: the short fade again in moving": again("motion.fade", MOVING),
    "tokens: the short fade in the doses alone": lambda root: [
        again("motion.fade", STILL)(root),
        again("motion.fade", MOVING)(root),
        motion(CONSTANT, lambda group: group.pop("fade"))(root),
    ],
    "words: README, a motion by another name": swap(
        "README.md", "`motion.leave`", "`motion.close`"
    ),
    "words: README, one motion not named": swap(
        "README.md", "`motion.line.clearance`\n  the space", "the space"
    ),
    "words: README, the ends not named": swap(
        "README.md", " and `motion.line.rest.*`", ""
    ),
    "words: README, less motion takes full": swap(
        "README.md", "`reduced` of `motion`", "`full` of `motion`"
    ),
    "words: README, of another choice": swap(
        "README.md", "of `motion`:", "of `medium`:"
    ),
    "words: README, Evidence moves": swap(
        "README.md", "Product and Brand", "Evidence and Brand"
    ),
    "words: README, Brand is not said to move": swap(
        "README.md", "Product and Brand", "Product"
    ),
    "words: the document, less motion takes the moving dose": swap(
        RESOLVER, "takes the still dose", "takes the moving dose"
    ),
    "words: the document, another value": swap(
        RESOLVER, "reduced takes the still", "full takes the still"
    ),
    "words: README said in other words, no fault": swap(
        "README.md",
        "The motion of a change is data",
        "How a change moves is data",
    ),
    "words: changelog, less motion by default": swap(
        "CHANGELOG.md", "none made, full.", "none made, reduced."
    ),
    "words: changelog, product by default": swap(
        "CHANGELOG.md", "none made, evidence.", "none made, product."
    ),
    "tests: a cut may last": swap(
        MOTION, "(lasts == 0) == isCut", "lasts != 0 || isCut"
    ),
    "tests: the short fade may be a cut": swap(
        MOTION, "(lasts == 0) == isCut", "lasts == 0 || !isCut"
    ),
    "tests: the nearest line rests anywhere": swap(
        MOTION, "return near == width", "return near <= width"
    ),
    "tests: the changelog read without motion": swap(
        TESTS,
        "(?:choice|color|layout|mark|motion)",
        "(?:choice|color|layout|mark)",
    ),
    "tests: the descriptions read without motion": swap(
        TESTS, "`(color|layout|mark|motion)(", "`(color|layout|mark)("
    ),
    "tests: half a millisecond under zero": swap(
        MOTION, "motion.Duration >= 0", "motion.Duration > -0.1"
    ),
    "tests: a wait under zero": swap(
        MOTION, "motion.Delay == 0", "motion.Delay <= 0"
    ),
    "tests: lines that cross": swap(MOTION, "near > 0", "near != 0"),
    "tests: any primitive is a curve": swap(
        MOTION, '"{primitive.curve."', '"{primitive."'
    ),
    "tests: a curve by half its name": swap(
        MOTION, '"{primitive.curve."', '"{primitive.curve"'
    ),
    "tests: a length under zero": swap(
        MOTION, "length.Value > 0", "length.Value != 0"
    ),
    "tests: the README read by any other name": swap(
        MOTION, "token == name ||", "token != name ||"
    ),
    "tests: the README read by the start of a name": swap(
        MOTION,
        "isGroup && strings.HasPrefix",
        "(isGroup || true) && strings.HasPrefix",
    ),
    "tests: one token with no type is enough": swap(
        TESTS, "return []members{group}", "return nil"
    ),
    "tests: a motion of any depth is a name": swap(
        TESTS, r"motion\.([a-z]+|line", r"motion\.([a-z.]+|line"
    ),
    "tests: a line of any number is a name": swap(
        TESTS, r"(rest|start)\.[1-3]", r"(rest|start)\.[0-9]"
    ),
}


def tested(source: Path, edit: Edit, packages: list[str], only: str) -> str:
    with tempfile.TemporaryDirectory() as folder:
        root = Path(folder)
        for each in COPIED:
            shutil.copytree(source / each, root / each)
        for each in SINGLE:
            shutil.copy(source / each, root / each)
        edit(root)
        done = subprocess.run(
            ["go", "test", f"-run={only}", *packages],
            cwd=root,
            capture_output=True,
            text=True,
            check=False,
        )
    if "[build failed]" in done.stdout:
        return "does not build: " + done.stderr.split("\n")[1]
    failed = sorted(
        set(re.findall(r"^--- FAIL: (\w+)", done.stdout, re.MULTILINE))
    )
    if done.returncode and not failed:
        return "stops: " + done.stdout[:200]
    return ", ".join(failed)


def types() -> dict[str, tuple[str, str, str | None]]:
    faults = {}
    for path in sorted((BEFORE / "tokens").rglob("*.tokens.json")):
        name = path.relative_to(BEFORE).as_posix()
        if "generated/" in name or "testdata/" in name:
            continue
        for group, value in json.loads(path.read_text()).items():
            if isinstance(value, dict) and "$type" in value:
                for kind in (
                    None,
                    "color",
                    "dimension",
                    "duration",
                    "fontFamily",
                    "number",
                ):
                    if kind != value["$type"]:
                        faults[f"{name}: {group} is {kind or 'not typed'}"] = (
                            name,
                            group,
                            kind,
                        )
    return faults


def typed(name: str, group: str, kind: str | None) -> Edit:
    def change(file: dict) -> None:
        file[group].pop("$type")
        if kind:
            file[group]["$type"] = kind

    return data(name, change)


BOTH = ["./cmd/generate", "./tokens"]
FORM = {name: edit for name, edit in FORM.items() if name.startswith(ONLY)}
with ThreadPoolExecutor(4) as pool:
    ran = pool.map(lambda edit: tested(AFTER, edit, BOTH, ""), FORM.values())
    for fault, seen in zip(FORM, ran, strict=True):
        print(f"{fault}: {seen or 'NO TEST FAILS'}", flush=True)

    kinds = {} if ONLY else types()
    old = pool.map(
        lambda one: tested(
            BEFORE, typed(*one), ["./tokens"], "TestEachFileTypesItsGroups"
        ),
        kinds.values(),
    )
    new = pool.map(
        lambda one: tested(AFTER, typed(*one), BOTH, ""), kinds.values()
    )
    lost = [
        fault
        for fault, was, now in zip(kinds, old, new, strict=True)
        if was and not now
    ]
    print(
        f"types: {len(kinds)} faults, refused by the old test and by none now: {lost or 0}"
    )
