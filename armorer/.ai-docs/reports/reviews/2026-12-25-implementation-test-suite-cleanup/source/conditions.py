# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Change each condition of the new tests alone, and name what they no longer tell.

python3 conditions.py COPY AUDIT PATCH

COPY, AUDIT and PATCH as in `faults.py`. A changed condition is held when the tests turn red with no
fault, or when a fault that they saw passes. One that does neither is printed as FREE.
"""

import os
import subprocess
import sys

copy, audit, patch = sys.argv[1:4]
here = os.path.dirname(os.path.abspath(__file__))
sys.argv = ["", copy, audit, patch, os.devnull, "0"]
sys.dont_write_bytecode = True
sys.path.insert(0, here)
import faults  # noqa: E402

T, V, S, H, F = (
    "tokens/tokens_test.go",
    "tokens/views_test.go",
    "tokens/sheet_test.go",
    "tokens/schema_test.go",
    "fonts/fonts_test.go",
)
CHANGES = [
    (T, "if times > 0 {", "if times > 1 {"),
    (T, "if times > 0 {", "if times < 0 {"),
    (T, "if times < 0 {", "if times < -1 {"),
    (T, "if times < 0 {", "if times == 0 {"),
    (
        T,
        "unread[fmt.Sprint(permutation.Input)]++",
        "unread[fmt.Sprint(permutation.Input)] = 1",
    ),
    (
        T,
        "unread[fmt.Sprint(shown.input())]--",
        "unread[fmt.Sprint(shown.input())] = 0",
    ),
    (H, "if refusal != nil {", "if false {"),
    (F, "if refusal != nil {", "if false {"),
    (V, "if choice == nil {", "if false {"),
    (
        V,
        'if heading, isHeading := strings.CutPrefix(link[1], "#"); isHeading {',
        'if heading, isHeading := strings.CutPrefix(link[1], "#"); isHeading && false {',
    ),
    (
        V,
        'if !strings.Contains(strings.ToLower(readme), "# "+words+"\\n") {',
        "if false {",
    ),
    (
        V,
        'strings.ToLower(readme), "# "+words+"\\n")',
        'strings.ToLower(readme), words+"\\n")',
    ),
    (
        V,
        'strings.ToLower(readme), "# "+words+"\\n")',
        'strings.ToLower(readme), "# "+words)',
    ),
    (
        V,
        'strings.Contains(strings.ToLower(readme), "# "',
        'strings.Contains(readme, "# "',
    ),
    (V, 'strings.ReplaceAll(heading, "-", " ")', "heading"),
    (
        V,
        r"`\]\(([^)]+)\)`).FindAllStringSubmatch(readme, -1)",
        r"`\]\(([^)#]+)\)`).FindAllStringSubmatch(readme, -1)",
    ),
    (
        V,
        r"`\]\(([^)]+)\)`).FindAllStringSubmatch(readme, -1)",
        r"`\]\(([^)]+)\)`).FindAllStringSubmatch(readme, 12)",
    ),
    (
        V,
        '\tif len(found) == 0 {\n\t\tt.Fatal("README.md links to nothing")',
        '\tif false {\n\t\tt.Fatal("README.md links to nothing")',
    ),
    (S, 'strings.Contains(selector, ":") && ', ""),
    (S, ' && !strings.HasPrefix(selector, "@")', ""),
    (S, 'strings.SplitSeq(rule[1], ",")', 'strings.SplitSeq(rule[1], ";")'),
    (
        S,
        "selector = strings.TrimSpace(selector)",
        'selector = strings.Trim(selector, " ")',
    ),
    (
        S,
        '\tslices.Sort(found)\n\n\tif got := strings.Join(found, ", "); got != selectors',
        '\tif got := strings.Join(found, ", "); got != selectors',
    ),
    (S, "`([^{};]+)\\{`", "`([^{};\\n]+)\\{`"),
    (S, "`([^{};]+)\\{`", "`(?m)^([^{};]+)\\{`"),
    (S, "got != selectors {", 'got == "" {'),
]
# The faults that each file sees, by `faults.py`.
SEEN = {
    T: "V01 V05 V07 V08 V11",
    V: "L01 L06 L13 L90 L91 L92 L94 L95 L96 H03 N11",
    S: "S01 S08 S12 S13 S14 S16 S21 H02",
    H: "E03",
    F: "E05",
}
FAULTS = {fault[0]: (fault[3], fault[2]) for fault in faults.FAULTS}


def tests():
    ran = subprocess.run(
        [
            *faults.runner.TOOL,
            "test",
            "-count=1",
            "-vet=off",
            "-run",
            "Views|Readme|Edges",
            "./tokens",
            "./fonts",
        ],
        cwd=os.path.join(copy, "armorer"),
        capture_output=True,
        text=True,
    )
    out = ran.stdout + ran.stderr
    if "[build failed]" in out or "[setup failed]" in out:
        return None
    return {
        line.split()[2]
        for line in out.splitlines()
        if line.startswith("--- FAIL")
    } | ({"panic"} if "panic:" in out else set())


def seeded(edits, regen):
    kept = {}
    try:
        for edit in edits:
            faults.runner.apply(kept, edit)
        return tests()
    finally:
        for path, content in kept.items():
            if content is None:
                os.path.exists(path) and os.remove(path)
            else:
                open(path, "wb").write(content)


git = ["git", "-C", copy]
subprocess.run([*git, "checkout", "--quiet", "--", "."], check=True)
subprocess.run([*git, "apply", patch], check=True)
base = {
    name: seeded(*FAULTS[name])
    for names in SEEN.values()
    for name in names.split()
}
for file, old, new in CHANGES:
    path = os.path.join(copy, "armorer", file)
    text = open(path, encoding="utf-8").read()
    assert text.count(old) >= 1, (file, old)
    open(path, "w", encoding="utf-8").write(text.replace(old, new, 1))
    clean, verdict = tests(), "FREE"
    if clean is None:
        verdict = "does not build"
    elif clean:
        verdict = "red with no fault: " + ", ".join(sorted(clean))
    else:
        for name in SEEN[file].split():
            if base[name] != seeded(*FAULTS[name]):
                verdict = "changes what is told of " + name
                break
    open(path, "w", encoding="utf-8").write(text)
    print(
        f"{file} | {old.strip()!r} -> {new.strip()!r} | {verdict}", flush=True
    )
subprocess.run([*git, "checkout", "--quiet", "--", "."], check=True)
