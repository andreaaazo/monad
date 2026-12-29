# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Usage: compare.py <folder of the reads>: what differs, text by text, between signed-X.json and built-X.json."""

import collections
import json
import pathlib
import sys

folder = pathlib.Path(sys.argv[1])
for signed in sorted(folder.glob("signed-*.json")):
    built = folder / signed.name.replace("signed-", "built-")
    one, two = json.loads(signed.read_text()), json.loads(built.read_text())
    words = collections.defaultdict(list)
    for item in two:
        words[item["text"], item["tag"]].append(item)
    missing, seen = 0, collections.defaultdict(list)
    for item in one:
        found = words[item["text"], item["tag"]]
        if not found:
            missing += 1
            continue
        other = found.pop(0)
        for part in item:
            if part not in ("ink", "text", "tag") and str(item[part]) != str(
                other[part]
            ):
                seen[part, str(item[part]), str(other[part])].append(
                    item["text"]
                )
    print(
        f"{signed.stem.removeprefix('signed-')}: {len(one)} texts, {missing} not matched"
    )
    for (part, before, after), texts in sorted(
        seen.items(), key=lambda pair: -len(pair[1])
    ):
        print(f"  {part}: {before} -> {after}: {len(texts)}, as {texts[0]!r}")
