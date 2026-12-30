# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import difflib
import posixpath
import re
import subprocess
import sys

BLOCK = re.compile(r"(?s)```.*?```")
LINK = re.compile(r"\]\([^)]*\)")


def addresses(text, folder):
    found = [
        LINK_TO.sub(r"\1", link) for link in LINK.findall(BLOCK.sub("", text))
    ]
    return [
        posixpath.normpath(posixpath.join(folder, one))
        if one[0] != "#"
        else one
        for one in found
    ]


LINK_TO = re.compile(r"\]\(([^)]*)\)")


def show(commit, path):
    if commit == "-":
        return open(path, encoding="utf-8").read()
    command = ["git", "show", f"{commit}:armorer/{path}"]
    return subprocess.run(
        command, capture_output=True, check=True, text=True
    ).stdout


def main():
    old = show(sys.argv[1], "README.md")
    old = old[
        old.index("## Colours in a web page\n") : old.index(
            "## A result as data\n"
        )
    ]
    new = show(sys.argv[2], "docs/web.md")
    new = new[new.index("## Colours\n") :]

    before, after = BLOCK.findall(old), BLOCK.findall(new)
    print(
        f"blocks of code: {len(before)} before, {len(after)} after, the same bytes: {before == after}"
    )

    before = LINK.sub("]", BLOCK.sub("", old)).split()
    after = LINK.sub("]", BLOCK.sub("", new)).split()
    print(
        f"words outside the blocks, with no address of a link: {len(before)} before, {len(after)} after"
    )

    links = [addresses(old, "."), addresses(new, "docs")]
    print(
        f"addresses of the links, from the root of armorer: {len(links[0])} before, {len(links[1])} after"
    )
    for line in difflib.unified_diff(*links, lineterm="", n=0):
        if line[0] in "+-" and line[:3] not in ("+++", "---"):
            print("  " + line)

    changes = difflib.SequenceMatcher(
        None, before, after, autojunk=False
    ).get_opcodes()
    same = sum(
        end - start for kind, start, end, _, _ in changes if kind == "equal"
    )
    print(f"the same words, in the same order: {same}\n")

    for kind, first, last, start, end in changes:
        if kind != "equal":
            print("after:", " ".join(before[max(0, first - 6) : first]))
            print("  was:", " ".join(before[first:last]) or "nothing")
            print("  is: ", " ".join(after[start:end]) or "nothing")


main()
