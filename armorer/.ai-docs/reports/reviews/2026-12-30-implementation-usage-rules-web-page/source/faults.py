# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import collections
import pathlib
import re
import subprocess
import sys

BLOCK = re.compile(r"(?s)```.*?```")


def faults(text):
    counts = collections.Counter()
    blocks = [one.span() for one in BLOCK.finditer(text)]

    def outside(start):
        return not any(first <= start < last for first, last in blocks)

    def named(kind, words):
        counts[kind, words] += 1
        return kind, re.sub(r"\s+", " ", words), counts[kind, words]

    for one in re.finditer(r"`[^`\n]+`", text):
        if outside(one.start()):
            for part in re.finditer(
                r"[A-Za-z]{2,}(?=[^A-Za-z]*`$)|\d+(?=[^\d]*`$)", one.group()
            ):
                at = one.start() + part.end()
                extra = "7" if part.group().isdigit() else "x"
                yield named("code", one.group()), text[:at] + extra + text[at:]
                break
    for one in re.finditer(
        r"(?<![\w`#./-])\d[\d.,]*\d|(?<![\w`#./-])\d(?![\w`])", text
    ):
        if outside(one.start()):
            near = re.sub(r"\s+", " ", text[one.start() : one.end() + 12])
            yield (
                named("number", near),
                text[: one.end()] + "7" + text[one.end() :],
            )
    for one in re.finditer(r"\]\(([^)]*)\)", text):
        if outside(one.start()):
            words = text[text.rindex("[", 0, one.start()) : one.start()]
            yield (
                named("link", words),
                text[: one.end() - 1] + "x" + text[one.end() - 1 :],
            )
    for one in re.finditer(r"(?m)^(?:- .*(?:\n +.*)*|\| .*)\n", text):
        if outside(one.start()):
            yield (
                named("item", re.sub(r"\s+", " ", one.group())[:60]),
                text[: one.start()] + text[one.end() :],
            )
    for one in BLOCK.finditer(text):
        yield (
            named("block", one.group()[:40]),
            text[: one.start()] + text[one.end() :],
        )
    for one in re.finditer(r"(?m)^#+ .*$", text):
        if outside(one.start()):
            yield (
                named("heading", one.group().replace(" in a web page", "")),
                text[: one.end()] + "x" + text[one.end() :],
            )


def main():
    root, page, first, last = (
        pathlib.Path(sys.argv[1]),
        sys.argv[2],
        sys.argv[3],
        sys.argv[4],
    )
    shard, shards = int(sys.argv[5]), int(sys.argv[6])
    tests = {
        "tokens": "^("
        + "|".join(pathlib.Path(sys.argv[7]).read_text().split())
        + ")$",
        "docs": ".",
    }
    path = root / "armorer" / page
    whole = path.read_text(encoding="utf-8")
    start = whole.index(first)
    end = whole.index(last) if last else len(whole)
    try:
        for index, (name, fault) in enumerate(faults(whole[start:end])):
            if index % shards != shard:
                continue
            path.write_text(
                whole[:start] + fault + whole[end:], encoding="utf-8"
            )
            seen = []
            for package, wanted in tests.items():
                run = subprocess.run(
                    [
                        str(root / f"{package}.test"),
                        "-test.run",
                        wanted,
                        "-test.timeout",
                        "20s",
                    ],
                    cwd=root / "armorer" / package,
                    capture_output=True,
                    text=True,
                    check=False,
                )
                seen += re.findall(r"(?m)^--- FAIL: (\w+)", run.stdout)
                if run.returncode and not seen:
                    seen.append("panic")
            print(*name, " ".join(sorted(seen)) or "-", sep="\t", flush=True)
    finally:
        path.write_text(whole, encoding="utf-8")


main()
