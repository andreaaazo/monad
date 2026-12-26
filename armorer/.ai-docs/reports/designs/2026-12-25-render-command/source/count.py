# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Count what the scripts of the reports that name a browser do, by their words.

python3 -I count.py REPORTS: the folder .ai-docs/reports.
"""

import pathlib
import re
import sys

BROWSER = re.compile(
    "chrom(e|ium)|puppeteer|playwright|headless", re.IGNORECASE
)
WORDS = {
    "name the browser of the machine": "/snap/|chromium-browser"
    "|/usr/bin/(chromium|google-chrome)|[^a-z]chromium[^a-z/]",
    "name the pinned browser": "chrome-headless-shell",
    "draw an image": "screenshot|captureScreenshot",
    "print a PDF": "print-to-pdf|printToPDF",
    "read or measure the page": "dump-dom|enable-logging|Runtime.evaluate"
    "|getBoundingClientRect|getComputedStyle",
}

scripts = [
    text
    for path in pathlib.Path(sys.argv[1]).rglob("*")
    if path.suffix in {".py", ".sh", ".js", ".mjs"}
    and "2026-12-25-render-command" not in path.parts
    if BROWSER.search(text := path.read_text(encoding="utf-8"))
]
print(
    f"scripts: {len(scripts)}, {sum(text.count('\n') for text in scripts)} lines"
)
for does, words in WORDS.items():
    print(f"{does}: {sum(1 for text in scripts if re.search(words, text))}")
