# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import base64
import pathlib
import re
import subprocess
import sys
import tempfile
import time

from PIL import Image, ImageChops

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parent))
from pipe import Pipe

browser, bench = sys.argv[1], pathlib.Path(sys.argv[2]).resolve()
today = (bench / "after.css").read_text()
states = re.findall(r"^\s*(--color-state-\w+: light-dark\(.*\);)$", today, re.M)
assert len(states) == 4
kept = f"""<style>@media print {{ :root, [data-context="brand"] {{ {" ".join(states)} }} }}</style>"""
size = {"paperWidth": 20, "paperHeight": 11.25, "printBackground": True}
size |= dict.fromkeys(
    ("marginTop", "marginBottom", "marginLeft", "marginRight"), 0
)
pipe = Pipe(browser, tempfile.mkdtemp(dir=bench))
rows = []
for context in ("", "brand"):
    row = []
    for name, sheet, more in (
        ("before", "before", ""),
        ("today", "after", ""),
        ("kept", "after", kept),
    ):
        source = (bench / "crit" / sheet / "out" / "slide.html").read_text()
        if context:
            source, count = re.subn(
                r"<body\b", '<body data-context="brand"', source
            )
            assert count == 1
        source = source.replace("</body>", more + "</body>")
        path = bench / "crit" / sheet / "out" / f"slide-{name}{context}.html"
        path.write_text(source)
        target = pipe.call("Target.createTarget", url=path.as_uri())
        session = pipe.call(
            "Target.attachToTarget", targetId=target["targetId"], flatten=True
        )["sessionId"]
        time.sleep(0.8)
        pdf = path.with_suffix(".pdf")
        pdf.write_bytes(
            base64.b64decode(
                pipe.call("Page.printToPDF", session, **size)["data"]
            )
        )
        subprocess.run(
            [
                "pdftoppm",
                "-q",
                "-r",
                "48",
                "-png",
                "-singlefile",
                pdf,
                path.with_suffix(""),
            ],
            check=True,
        )
        row.append(Image.open(path.with_suffix(".png")).convert("RGB"))
    rows.append(row)
    apart = ImageChops.difference(row[0], row[2]).getbbox()
    print(
        "slide",
        context or "page",
        "with the four states set again, against before:",
        apart or "the same pixels",
    )
pipe.close()
width, height = rows[0][0].size
joined = Image.new("RGB", (width * 3 + 48, height * 2 + 24), "#8a8890")
for line, row in enumerate(rows):
    for number, picture in enumerate(row):
        joined.paste(picture, (number * (width + 24), line * (height + 24)))
joined.save(bench / "crit" / "slide.png", optimize=True)
