# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Plants one fault at a time and names the tests that fail.

Run from a scratch copy of armorer/, with monados/ linked beside it:
python3 faults.py pages. It writes in the copy, and puts each file back.
"""
import re
import subprocess
import sys

PAGES = [
    ('docs/slide.html', '<h1>97% faster</h1>', '<h1>98% faster</h1>'),
    ('docs/slide.html', '<h1>97% faster</h1>', '<h1>97% quicker</h1>'),
    ('docs/slide.html', 'to upload with monados than', 'to upload using monados than'),
    ('docs/slide.html', 'No run of NixOS is as fast.</p>', 'No run of NixOS was as fast.</p>'),
    ('docs/slide.html', 'not 151. No run of NixOS is as fast.</p>', 'not 151.</p>'),
    ('docs/slide.html', 'the median of the 3.</p>', 'the median of the 4.</p>'),
    ('docs/slide.html', 'Each line is a run, from', 'Each mark is a run, from'),
    ('docs/slide.html', 'on a simulated line, in', 'on a line, in'),
    ('docs/slide.html', 'in a virtual machine.</p>', 'in a machine.</p>'),
    ('docs/slide.html', '0&nbsp;Mbit/s, more is better</span>', '0&nbsp;Mbit/s, less is better</span>'),
    ('docs/slide.html', '298&nbsp;Mbit/s, not', '298 Mbit/s, not'),
    ('docs/sheet.html', '<h2>97% faster</h2>', '<h2>97% slower</h2>'),
    ('docs/sheet.html', 'to upload with monados than', 'to upload using monados than'),
    ('docs/sheet.html', '<h3>How it was measured</h3>', '<h3>How it is measured</h3>'),
    ('docs/sheet.html', '<h3>The conditions</h3>', '<h3>Conditions</h3>'),
    ('docs/sheet.html', 'the median of the 3.</p>', 'the mean of the 3.</p>'),
    ('docs/sheet.html', 'on a simulated line, in', 'in'),
    ('docs/sheet.html', '0&nbsp;Mbit/s, more is better</span>', '0&nbsp;Mbit/s</span>'),
    ('docs/sheet.html', '<h2>Not clear</h2>', '<h2>Unclear</h2>'),
    ('docs/sheet.html', 'The runs of the two mix.</p>', 'The runs mix.</p>'),
    ('docs/sheet.html', 'the median of the 10.</p>', 'the median of the 9.</p>'),
    ('docs/sheet.html', 'Right after another name, in', 'After another name, in'),
    ('docs/sheet.html', '0&nbsp;ms, less is better</span>', '0&nbsp;ms, more is better</span>'),
    ('docs/cover.html', '<h1>97%</h1>', '<h1>96%</h1>'),
    ('docs/cover.html', 'faster to upload:<br>', 'faster to send:<br>'),
    ('docs/cover.html', 'monados: 298&nbsp;Mbit/s,<br>', 'monados: 299&nbsp;Mbit/s,<br>'),
    ('docs/cover.html', 'NixOS: 151&nbsp;Mbit/s</p>', 'nixos: 151&nbsp;Mbit/s</p>'),
    ('docs/cover.html', '3 runs, far server, VM', '4 runs, far server, VM'),
    ('docs/cover.html', '3 runs, far server, VM', '3 runs, VM'),
    ('docs/cover.html', '3 runs, far server, VM', 'far server, 3 runs, VM'),
    ('docs/cover.html', '0, lowest first</span>', '0, highest first</span>'),
    ('docs/cover.html', '0, lowest first</span>', '0</span>'),
    ('docs/results.md', '"whole": "{word} to upload"', '"whole": "{word} to send"'),
    ('docs/results.md', '"long": "in a virtual machine"', '"long": "in a machine"'),
    ('docs/results.md', '"long": "to a far server on a simulated line"', '"long": "to a far server"'),
    ('docs/results.md', '"said": "the NixOS default", "short": "NixOS"', '"said": "the NixOS default", "short": "Nix"'),
    ('docs/results.md', '[298.2, 297.3, 301.1]', '[299.2, 297.3, 301.1]'),
    ('docs/cover.md', 'the words at zero,** "10 runs"', 'the words at zero,** "9 runs"'),
    ('docs/cover.md', 'the words at zero,** "10 runs"', 'the words at zero,** "10 tries"'),
    ('results/monados.json', '"whole": "{word} to upload"', '"whole": "{word} to send"'),
]

SETS = {
    "pages": (
        PAGES,
        ["./docs/"],
        "TestACanvasSaysWhatTheReaderOfItsResultSays|TestTheSlideShowsTheResultOfItsPage"
        "|TestTheRunsOverTheZeroOfACoverAreInTheWordsOfTheReader",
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
