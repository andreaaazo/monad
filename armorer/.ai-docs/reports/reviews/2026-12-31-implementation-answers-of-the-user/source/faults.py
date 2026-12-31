# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Plants one fault at a time and names the tests that fail.

Run from a scratch copy of armorer/, with monados/ linked beside it:
python3 faults.py quote|network. It writes in the copy, and puts each file back.
"""
import re
import subprocess
import sys

QUOTE = [
("tokens/type.tokens.json","in one paragraph: a quote","in some paragraphs: a quote"),
("tokens/type.tokens.json"," A quote alone may have more than one.",""),
("tokens/medium/cover.tokens.json","A quote alone may","A thesis alone may"),
("tokens/medium/slide.tokens.json","A quote alone may have more","A quote alone may not have more"),
("tokens/medium/sheet.tokens.json","two paragraphs of a quote in Literata","two paragraphs in Literata"),
("tokens/space.tokens.json","over a quote of several paragraphs in Literata","over paragraphs in Literata"),
("tokens/space.tokens.json","stand two lines apart","stand three lines apart"),
("tokens/space.tokens.json","One line: the next of the same kind. Two paragraphs or two items of a list in Inter","One line: the next of the same kind. Two paragraphs or two items of a list in Inter or Literata"),
("docs/space.md","over a quote of several\n  paragraphs","over paragraphs in\n  Literata"),
]

NETWORK = [
("results/monados.json",'"whole": "{word} to upload"','"whole": "{word} to upload a file"'),
("results/monados.json","to a far server on a simulated line","to a far server"),
("results/monados.json","to a far server on a simulated line","to a far server on a real line"),
("docs/slide.html","to upload with monados","to upload a file with monados"),
("docs/slide.html","<title>Faster to upload with","<title>Faster to upload a file with"),
("docs/slide.html","on a simulated line, in","in"),
("docs/sheet.html","to upload with monados","to upload a file with monados"),
("docs/sheet.html","on a simulated line, in","in"),
("docs/cover.html","<title>Faster to upload with","<title>Faster to upload a file with"),
("docs/results.md",'"whole": "{word} to upload"','"whole": "{word} to upload a file"'),
("docs/results.md","to a far server on a simulated line","to a far server"),
("results/generated/texts.md","| faster to upload |","| faster to upload a file |"),
]

SETS = {
    "quote": (QUOTE, ["./tokens/"], "ThePageOf|OnlyAQuote|Space|Type"),
    "network": (
        NETWORK,
        ["./docs/", "./cmd/...", "./results/"],
        "Slide|Canvas|Cover|Sheet|Published|Shows|Generated|Texts|Listed",
    ),
}

def failed(packages, tests):
    ran = subprocess.run(
        ["go", "test", "-count=1", "-timeout", "60s", *packages, "-run", tests],
        capture_output=True, text=True, check=False,
    )
    return ran.returncode, sorted(set(re.findall(r"^--- FAIL: (\S+)", ran.stdout, re.M)))

faults, packages, tests = SETS[sys.argv[1]]
print("no fault:", *failed(packages, tests), flush=True)
for path, old, new in faults:
    with open(path) as file:
        whole = file.read()
    assert old in whole, (path, old)
    with open(path, "w") as file:
        file.write(whole.replace(old, new, 1))
    code, names = failed(packages, tests)
    with open(path, "w") as file:
        file.write(whole)
    print("red  " if code else "green", path, repr(new[:48]), *names, flush=True)
