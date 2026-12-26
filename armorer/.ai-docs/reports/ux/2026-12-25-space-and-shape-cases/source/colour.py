# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import pathlib
import re
import sys

DECIDED_BY_A_SOLUTION = re.compile(r"^\s*--(space|edge|page|target|window)-")
HEAD = """/* SPDX-FileCopyrightText: 2026 Andrea Zorzi */
/* SPDX-License-Identifier: AGPL-3.0-or-later */
@layer armorer, fixed;
"""

sheet = pathlib.Path(sys.argv[1]).read_text()
body = sheet.split("*/", 1)[1].lstrip()
lines = [
    line for line in body.splitlines() if not DECIDED_BY_A_SOLUTION.match(line)
]
text = "\n".join(lines)
empty = re.compile(r"\n[^\n{};]*(?:,\n[^\n{};]*)*\{\s*\}\n")
while empty.search(text):
    text = empty.sub("\n", text)
text = re.sub(r"\n{3,}", "\n\n", text)
pathlib.Path(sys.argv[2]).write_text(HEAD + text.rstrip() + "\n")
