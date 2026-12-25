# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Change alone each value, condition, call and message that a change adds, and name the tests that fail.

faults.py COPY BASE [PART PARTS]

COPY is a scratch clone with the change committed, and BASE the commit before it. The faults come from
the added lines of the Go code that ships. Those that no pattern makes are in BY_HAND; `data` makes
those of the neutral rule and of its schema. GO_BIN is the folder of the pinned go. Each run of the
tests has 4 GB of memory and two minutes at the most, since a fault can make a loop with no end.
"""

import copy
import json
import os
import pathlib
import re
import subprocess
import sys

ROOT = pathlib.Path(sys.argv[1]).resolve() / "armorer"
BASE = sys.argv[2]
PART, PARTS = (int(word) for word in (sys.argv[3:5] or ("0", "1")))
CODE = [f"internal/ramp/{name}.go" for name in ("generate", "ramp", "rule")]
RULE, SCHEMA = "tokens/rules/neutral.json", "tokens/rules/neutral.schema.json"
SWAPS = {
    "<=": ("<", "=="),
    ">=": (">", "=="),
    "==": ("!=",),
    "!=": ("==",),
    "<": ("<=",),
    ">": (">=",),
    "&&": ("||",),
    "||": ("&&",),
}
NEAR = {
    "0.1": ("0.0999", "0.1001"),
    "1e-9": ("0.999e-9", "1.001e-9"),
    "360": ("359", "361"),
    "0": ("1",),
    "1": ("2",),
}
BY_HAND = [
    (
        "internal/ramp/generate.go",
        "append(steps, palette.Steps...)",
        "append(palette.Steps, steps...)",
    ),
    (
        "internal/ramp/ramp.go",
        "math.Round(value*parts) / parts",
        "math.Round(value/multiple) / parts",
    ),
    (
        "internal/ramp/ramp.go",
        "math.Round(value*parts) / parts",
        "math.Round(value*parts) / (1 / multiple)",
    ),
    (
        "internal/ramp/generate.go",
        "findEnds(rule.From, rule.To, declared)",
        "findEnds(rule.To, rule.From, declared)",
    ),
    (
        "internal/ramp/generate.go",
        "findEnds(palette.From, palette.To, declared)",
        "findEnds(palette.To, palette.From, declared)",
    ),
    (
        "internal/ramp/generate.go",
        "rule.From, rule.To))\n}",
        "rule.To, rule.From))\n}",
    ),
    (
        "internal/ramp/generate.go",
        "slices.Sort(steps)",
        "slices.Reverse(steps)",
    ),
    ("internal/ramp/generate.go", "	slices.Sort(steps)\n", ""),
    ("internal/ramp/generate.go", "slices.Compact(steps)", "steps"),
    (
        "internal/ramp/generate.go",
        "start.Hue, end.Hue = family.Hue, family.Hue",
        "start.Hue = family.Hue",
    ),
    (
        "internal/ramp/generate.go",
        "start.Hue, end.Hue = family.Hue, family.Hue",
        "end.Hue = family.Hue",
    ),
    (
        "internal/ramp/generate.go",
        "append(steps, palette.Steps...)",
        "palette.Steps",
    ),
    (
        "internal/ramp/generate.go",
        "		steps = append(steps, palette.Steps...)\n",
        "",
    ),
    (
        "internal/ramp/generate.go",
        "groups[index], Peak",
        "groups[index*0], Peak",
    ),
    (
        "internal/ramp/generate.go",
        "Peak: family.Peak",
        "Peak: palette.Families[0].Peak",
    ),
    (
        "internal/ramp/generate.go",
        '". "+family.Description',
        '". "+palette.Families[0].Description',
    ),
    (
        "internal/ramp/generate.go",
        'fmt.Errorf("%s: %w", rule.Group, refusal)',
        "refusal",
    ),
    (
        "internal/ramp/generate.go",
        'fmt.Errorf("%s: %w", rule.Group, refusal)',
        'fmt.Errorf("%s: %s", rule.Group, refusal)',
    ),
    (
        "internal/ramp/generate.go",
        "tokens = append(tokens, derived...)",
        "tokens = derived",
    ),
    (
        "internal/ramp/rule.go",
        "groups = append(groups, group)",
        "groups = append(groups[:0], group)",
    ),
    (
        "internal/ramp/rule.go",
        "math.Round(family.Hue)",
        "math.Floor(family.Hue)",
    ),
    (
        "internal/ramp/rule.go",
        "math.Round(family.Hue)",
        "math.Ceil(family.Hue)",
    ),
    ("internal/ramp/rule.go", ", json.RejectUnknownMembers(true)", ""),
    (
        "internal/ramp/rule.go",
        "	err = checkPaths(palette.From, palette.Group, palette.To)",
        "	err = nil",
    ),
    (
        "internal/ramp/rule.go",
        "	err = checkPaths(rule.From, rule.Group, rule.To)",
        "	err = nil",
    ),
    (
        "internal/ramp/rule.go",
        "palette.From, palette.Group, palette.To",
        "palette.From, palette.To, palette.Group",
    ),
    (
        "internal/ramp/rule.go",
        "rule.From, rule.Group, rule.To",
        "rule.To, rule.Group, rule.From",
    ),
    (
        "internal/ramp/rule.go",
        '	case start:\n		return refuse(ErrPath, "from")\n',
        "",
    ),
    (
        "internal/ramp/rule.go",
        '	case group:\n		return refuse(ErrPath, "group")\n',
        "",
    ),
    (
        "internal/ramp/rule.go",
        '	case end:\n		return refuse(ErrPath, "to")\n',
        "",
    ),
    (
        "internal/ramp/ramp.go",
        "math.Round(1 / multiple)",
        "math.Floor(1 / multiple)",
    ),
    (
        "internal/ramp/ramp.go",
        "parts := math.Round(1 / multiple)",
        "parts := 1 / multiple",
    ),
    (
        "internal/ramp/ramp.go",
        "math.Round(value*parts)",
        "math.Floor(value*parts)",
    ),
    (
        "internal/ramp/ramp.go",
        "math.Round(value*parts)",
        "math.Ceil(value*parts)",
    ),
    (
        "internal/ramp/ramp.go",
        "math.Round(value*parts)",
        "math.RoundToEven(value*parts)",
    ),
    (
        "internal/ramp/ramp.go",
        "math.Round(value*parts) / parts",
        "math.Round(value*parts) * multiple",
    ),
    (
        "internal/ramp/ramp.go",
        "1/math.Round(1/multiple) == multiple",
        "math.Mod(1, multiple) == 0",
    ),
]


def added():
    said = subprocess.run(
        ["git", "diff", "-U0", BASE, "HEAD", "--", *CODE],
        cwd=ROOT,
        capture_output=True,
        text=True,
        check=True,
    ).stdout
    file, number = "", 0
    for line in said.splitlines():
        if line.startswith("+++ b/armorer/"):
            file = line.removeprefix("+++ b/armorer/")
        elif start := re.match(r"@@ -\S+ \+(\d+)", line):
            number = int(start[1]) - 1
        elif line.startswith("+"):
            yield file, number, line[1:]
            number += 1


def listed():
    for file, number, line in added():
        code = line.split("//")[0]
        if not code.strip() or line.lstrip().startswith("//"):
            continue
        for found in re.finditer(
            r'<=|>=|==|!=|&&|\|\||(?<=\s)[<>](?=\s)|(?<![\w.%"])(?:\d+(?:\.\d+)?(?:e-\d+)?)(?![\w.])',
            code,
        ):
            word = found[0]
            quoted = (
                code[: found.start()].count('"') % 2
                or code[: found.start()].count("`") % 2
            )
            for other in () if quoted else SWAPS.get(word, NEAR.get(word, ())):
                yield (
                    file,
                    number,
                    line[: found.start()] + other + line[found.end() :],
                )
        for found in re.finditer(r'"([^"`]+)"', code):
            if not re.search(r"^\s+\"|`", code):
                yield (
                    file,
                    number,
                    line[: found.start(1)] + "other " + line[found.start(1) :],
                )
        for found in re.finditer(r'`json:"([^"]+)"`', code):
            yield file, number, line.replace(found[1], "other")
        if condition := re.match(r"(\s*)if (.*) \{$", code):
            for other in ("true", "false"):
                used = (
                    f"{condition[1]}if {other} && ({condition[2]}) {{"
                    if other == "false"
                    else f"{condition[1]}if true || ({condition[2]}) {{"
                )
                yield file, number, used


CAGE = [
    *("systemd-run", "--user", "--scope", "-q"),
    *("-p", "MemoryMax=4G", "-p", "MemorySwapMax=0", "timeout", "120", "nice"),
]


def go(*words):
    env = {
        **os.environ,
        "PATH": f"{os.environ['GO_BIN']}:{os.environ['PATH']}",
        "GOFLAGS": "",
        "GOENV": "off",
        "GOTOOLCHAIN": "local",
        "GOWORK": "off",
    }
    return subprocess.run(
        [*CAGE, "go", *words], cwd=ROOT, capture_output=True, text=True, env=env
    )


def caught():
    said = ""
    for packages in (["./internal/ramp"], ["./cmd/generate", "./tokens"]):
        done = go(
            "test", "-timeout", "60s", "-p", "2", "-skip", "Browser", *packages
        )
        said += done.stdout + done.stderr
        if done.returncode:
            break
    names = sorted(set(re.findall(r"^--- FAIL: (\S+)", said, re.M)))
    names += [
        word
        for word, sign in (
            ("DOES NOT BUILD", "[build failed]"),
            ("PANIC", "panic:"),
        )
        if sign in said
    ]
    if done.returncode in (124, 137):
        names.append("STOPPED BY THE CAGE")
    return " ".join(names) or "NOTHING FAILED"


def data():
    rule, schema = (
        json.loads((ROOT / file).read_text()) for file in (RULE, SCHEMA)
    )
    for name, values in (("chroma", (0.0002, 0.001)), ("hue", (0.02, 0.1))):
        for value in values:
            edited = copy.deepcopy(rule)
            edited["round"][name] = value
            yield RULE, f"round of {name} {value}", edited
    for name in ("chroma", "hue"):
        member = schema["properties"]["round"]["properties"][name]
        for key in member:
            for value in (
                None,
                *(
                    [member[key] * 0.98, member[key] * 1.02]
                    if key in ("minimum", "maximum")
                    else []
                ),
            ):
                edited = copy.deepcopy(schema)
                at = edited["properties"]["round"]["properties"][name]
                if value is None:
                    del at[key]
                else:
                    at[key] = value
                yield (
                    SCHEMA,
                    f"{key} of the round of {name} {'gone' if value is None else value}",
                    edited,
                )
    edited = copy.deepcopy(schema)
    del edited["properties"]["round"]["description"]
    yield SCHEMA, "description of the round gone", edited


def trials():
    for file, number, line in listed():
        text = (ROOT / file).read_text().split("\n")
        was = text[number].strip()
        text[number] = line
        yield file, f"{number + 1}: {was} -> {line.strip()}", "\n".join(text)
    for file, was, now in BY_HAND:
        text = (ROOT / file).read_text()
        if text.count(was) < 1:
            raise SystemExit(f"{file} does not hold {was}")
        yield (
            file,
            f"{was.strip()} -> {now.strip() or 'gone'}",
            text.replace(was, now),
        )
    for file, name, content in data():
        yield file, name, json.dumps(content, indent=2) + "\n"


if PART == 0:
    print(f"nothing: {caught()}", flush=True)
for file, name, text in list(trials())[PART::PARTS]:
    kept = (ROOT / file).read_text()
    try:
        (ROOT / file).write_text(text)
        print(
            f"{file} {' / '.join(name.split(chr(10)))}: {caught()}", flush=True
        )
    finally:
        (ROOT / file).write_text(kept)
