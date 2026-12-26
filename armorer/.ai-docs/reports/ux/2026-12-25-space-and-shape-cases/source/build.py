# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import json
import pathlib
import re
import sys

import fragments
import landing
import pipeline
import reference
import server
import settings
import tokens

HERE = pathlib.Path(__file__).resolve().parent
SHEETS = ["fonts", "colour", "reset", "type", "paint", "marks"]
EXAMPLE = "Fictitious examples, made only to compare rules. Not the design of any product or component: every real design starts from its own problem."
MODULES = [fragments, landing, pipeline, reference, server, settings, tokens]
CALL = re.compile(r"\{\{\s*([a-z_]+)(?:\s+(.*?))?\s*\}\}", re.DOTALL)


def fill(text):
    def called(match):
        name, rest = match.group(1), match.group(2)
        arguments = [part.strip() for part in rest.split("|")] if rest else []
        written = next(
            getattr(module, name) for module in MODULES if hasattr(module, name)
        )
        return fill(written(*arguments))

    return CALL.sub(called, text)


def page(case):
    head, body = (HERE / f"pages/{case}.html").read_text().split("\n---\n", 1)
    facts = json.loads(head.split("-->\n", 1)[1])
    links = "\n".join(
        f'<link rel="stylesheet" href="../fixed/{name}.css">' for name in SHEETS
    )
    return f"""<!doctype html>
<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->
<html lang="en" data-context="{facts["context"]}">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{facts["title"]}</title>
{links}
<script src="../fixed/signs.js"></script>
<script src="../fixed/set.js"></script>
<script src="../fixed/case.js"></script>
<script src="../layers.js"></script>
</head>
<body data-case="{case}" data-views="{" ".join(facts["views"])}" data-hold="{fragments.escape(json.dumps(facts["hold"]))}">
<p class="example">{EXAMPLE}</p>
{fill(body).strip()}
</body>
</html>
"""


def main(arguments):
    checked = "--check" in arguments
    stale = []
    for source in sorted((HERE / "pages").glob("*.html")):
        target = HERE / "cases" / source.name
        text = page(source.stem)
        if checked and (not target.exists() or target.read_text() != text):
            stale.append(target.name)
        elif not checked:
            target.write_text(text)
    if stale:
        sys.exit(f"not in line with pages/: {', '.join(stale)}; run build.py")


main(sys.argv[1:])
