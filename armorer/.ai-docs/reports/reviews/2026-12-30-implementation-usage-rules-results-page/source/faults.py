# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

"""One fault at a time in docs/slide.html, and which test of docs/ sees it.

python3 -I faults.py <copy of armorer, with docs.test beside it> <shard> <shards>
"""

import pathlib
import re
import signal
import subprocess
import sys


def faults(text):
    """Each number made larger and smaller, each declaration and part taken out, each word changed."""
    head = text.index("<html")
    for one in re.finditer(r"(?<![\w#.-])\d+(?:\.\d+)?", text):
        if one.start() < head:
            continue
        whole = one.group()
        for near in (float(whole) * 1.1 + 1, float(whole) * 0.9 - 1):
            near = f"{near:.2f}".rstrip("0").rstrip(".")
            yield (
                f"{near} for {line(text, one)}",
                text[: one.start()] + near + text[one.end() :],
            )
    for one in re.finditer(r"(?m)^ +[a-z-]+: [^;{}]+;\n", text):
        yield (
            f"without {line(text, one)}",
            text[: one.start()] + text[one.end() :],
        )
    for one in re.finditer(r"(?m)^ +<(?:i|p|span|h1|title|link)\b.*\n", text):
        yield (
            f"without {line(text, one)}",
            text[: one.start()] + text[one.end() :],
        )
    for one in re.finditer(r"var\(--([a-z0-9-]+)\)", text):
        near = (
            "color-text-secondary" if "color" in one.group(1) else "mark-node"
        )
        if one.group(1) != near:
            yield (
                f"{near} for {one.group(1)} in {line(text, one)}",
                text[: one.start(1)] + near + text[one.end(1) :],
            )
    for one in re.finditer(r">([^<>\n]*[A-Za-z][^<>\n]*)<", text):
        yield (
            f"another word in {one.group(1)[:60]}",
            text[: one.end(1)] + " x" + text[one.end(1) :],
        )


def line(text, one):
    first = text.rfind("\n", 0, one.start()) + 1
    return text[first : text.index("\n", first)].strip()[:110]


def main():
    signal.signal(signal.SIGTERM, lambda *_: sys.exit(1))
    root = pathlib.Path(sys.argv[1])
    shard, shards = int(sys.argv[2]), int(sys.argv[3])
    path = root / "docs" / "slide.html"
    whole = path.read_text(encoding="utf-8")
    try:
        for index, (name, fault) in enumerate(faults(whole)):
            if index % shards != shard:
                continue
            path.write_text(fault, encoding="utf-8")
            run = subprocess.run(
                [
                    root / "docs.test",
                    "-test.run",
                    "Slide",
                    "-test.timeout",
                    "20s",
                ],
                cwd=root / "docs",
                capture_output=True,
                text=True,
                check=False,
            )
            seen = sorted(set(re.findall(r"(?m)^--- FAIL: (\w+)", run.stdout)))
            if run.returncode and not seen:
                seen = ["panic"]
            print(name, " ".join(seen) or "-", sep="\t", flush=True)
    finally:
        path.write_text(whole, encoding="utf-8")


main()
