# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
import pathlib
import re
import shutil
import subprocess
import sys

FILES = [f"internal/dtcg/{name}.go" for name in ("tokens", "read", "resolve")]
FILES += ["internal/css/css.go", "internal/css/old.go", "internal/views/views.go"]
FILES += ["cmd/generate/main.go"]
CODE = ["./internal/dtcg", "./internal/css", "./internal/views", "./internal/roles"]
CODE += ["./cmd/generate"]
NEAR = [
    (" == ", " != "),
    (" != ", " == "),
    (" && ", " || "),
    (" || ", " && "),
    ("!", ""),
    (" == 0", " == 1"),
    ("true", "false"),
    ("false", "true"),
    (", root)", ', "")'),
    ("property(", "class("),
    ("token.Path", "token.Alias"),
    ("token.Alias", "token.Path"),
    ("sheet.Ground", "sheet.Ink"),
    ("sheet.Ink", "sheet.Ground"),
    ("parts.Ground", "parts.Ink"),
    ("parts.Ink", "parts.Ground"),
    ("&parts.Roles, &parts.Printed", "&parts.Roles"),
    ("&parts.Roles, &parts.Printed", "&parts.Printed"),
    ("continue", "break"),
    ("slices.Sorted(", "slices.Collect("),
    ("omitempty", "string"),
    ("old[name][0]", "name"),
]
GONE = re.compile(
    r"\s*(continue|slices\.Sort\(|styles\.leave|\w+(\[[^=]*\]|\.\w+)* = "
    r"|\*list = |own\.Rules\[.*\]\.Selector = )"
)


def added(module, base, file):
    whole = set(range(19, len((module / file).read_text().split("\n")) + 1))
    if not (base / file).exists():
        return whole
    lines = subprocess.run(
        ["diff", "-U0", base / file, module / file], capture_output=True, text=True, check=False
    ).stdout
    seen = set()
    for hunk in re.finditer(r"^@@ -\S+ \+(\d+)(?:,(\d+))? @@", lines, re.M):
        first = int(hunk[1])
        seen |= set(range(first, first + int(hunk[2] or 1)))
    return seen


def changes(line):
    for before, after in NEAR:
        for found in re.finditer(re.escape(before), line):
            if before != "!" or line[found.end()] != "=":
                yield line[: found.start()] + after + line[found.end() :]
    for found in re.finditer(r'"(?:[^"\\]|\\.)+"', line):
        if "`json" not in line:
            yield line[: found.end() - 1] + 'zz"' + line[found.end() :]
            yield line[: found.start()] + '""' + line[found.end() :]
    asked = re.match(r"(\s*if (?:.*; )?)(.*) \{$", line)
    if asked:
        yield f"{asked[1]}({asked[2]}) || true {{"
        yield f"{asked[1]}({asked[2]}) && false {{"
    if GONE.match(line) and not line.endswith("{"):
        yield re.sub(r"^\s*[^=]*? = ", "\t_ = ", line) if " = " in line else ""
    if re.match(r"\s*return .*\berr$", line):
        yield re.sub(r"\berr$", "nil", line)
    if re.match(r"\s*return fmt\.Errorf\(.*\)$", line):
        yield re.sub(r"return (fmt.*)$", r"_ = \1; return nil", line)
    if re.match(r"\s*case \w", line):
        named = re.findall(r"\w+", line)[1:]
        for name in named:
            left = [other for other in named if other != name] or ['"zz"']
            yield f"\tcase {', '.join(left)}:"


def faults(module, base):
    listed = []
    for file in FILES:
        lines = (module / file).read_text().split("\n")
        for number in sorted(added(module, base, file)):
            line = lines[number - 1] if number <= len(lines) else ""
            if line.strip() and not line.strip().startswith("//"):
                near = dict.fromkeys(changes(line))
                listed += [(file, number, change) for change in near if change != line]
    return listed


def failed(folder):
    ran = subprocess.run(
        ["go", "test", "-buildvcs=false", "-vet=off", "-timeout", "60s", *CODE],
        cwd=folder, capture_output=True, text=True, check=False,
    )
    named = sorted(set(re.findall(r"^--- FAIL: (\w+)", ran.stdout, re.M)))
    if ran.returncode and not named:
        return ["PANIC" if "\npanic: " in ran.stdout else "DOES NOT BUILD"]
    return named


def main():
    module, base, scratch = (pathlib.Path(name).resolve() for name in sys.argv[1:4])
    first, last = (int(name) for name in sys.argv[4:6])
    folder = scratch / f"from-{first}"
    shutil.rmtree(folder, ignore_errors=True)
    shutil.copytree(module, folder, ignore=shutil.ignore_patterns(".*", "node_modules"))
    already = failed(folder)
    if already:
        sys.exit(f"red with no fault: {', '.join(already)}")
    listed = faults(module, base)
    print(f"{len(listed)} faults")
    for index, (file, number, change) in list(enumerate(listed))[first:last]:
        text = (folder / file).read_text()
        lines = text.split("\n")
        lines[number - 1] = change
        (folder / file).write_text("\n".join(lines))
        named = ", ".join(failed(folder)) or "SURVIVES"
        print(f"{index} {file}:{number} {change.strip()} | {named}", flush=True)
        (folder / file).write_text(text)
    shutil.rmtree(folder)


main()
