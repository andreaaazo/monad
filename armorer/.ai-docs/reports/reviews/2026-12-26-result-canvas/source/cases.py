# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""The results of the findings of this review, one per line, for try.go.txt.

Two programs build one image: make in 38, 39 and 41 s, cargo in 25, 24 and 26. cargo is the faster.
"""

import json


def result(
    runs=((38, 39, 41), (25, 24, 26)), names=("make", "cargo"), **members
):
    whole = {
        "kind": "things",
        "measure": "Time to build the image, median",
        "unit": "s",
        "better": "less",
        "each": {"one": "build", "many": "builds"},
        "statistic": "median",
        "conditions": [{"long": "on a laptop with 8 cores", "short": "laptop"}],
        "rule": {"apart": True, "percent": 10},
        "phrase": "in the time to build the image",
        "title": {"holds": "cargo builds the image [slower|faster]"},
        "things": [
            {"name": name, "runs": list(one)}
            for name, one in zip(names, runs, strict=True)
        ],
        "words": words(
            "{word} {unit} to build the image", "{word} time to build the image"
        ),
    }
    whole.update(members)
    return whole


def words(
    difference,
    whole,
    pair=("less", "more"),
    ways=("short", "long"),
    verb="there is",
):
    return {
        "words": list(pair),
        "ways": list(ways),
        "verb": verb,
        "difference": difference,
        "percent": whole,
        "whole": whole,
    }


def show(finding, says, whole):
    print(json.dumps({"label": f"{finding}: {says}", "result": whole}))


def named(text):
    return words("{word} {unit} " + text, "{word} " + text)


def titled(text):
    return result(title={"holds": text})


COUNT = {
    "unit": "wakeups",
    "measure": "Wakeups in ten minutes at rest",
    "phrase": "in the wakeups at rest",
    "title": {"holds": "cargo wakes up [more|less]"},
}

for text in (
    "time with make",
    "time that make takes",
    "time to build without cargo",
):
    show(1, f"words, {text!r}", result(words=named(text)))
show(1, "phrase", result(phrase="in the time that make takes"))

show(2, "basis", result(basis="the median of 5 builds in a row"))

for text in (
    "Compared with cargo, the image is built [slower|faster]",
    "Unlike cargo, the image is built [slower|faster]",
    "Before cargo, the image was built [slower|faster]",
    "Without a network, or cargo, the image is built [slower|faster]",
):
    show(3, "title", titled(text))

show(
    4,
    "a unit that multiplies",
    result(
        ((3, 3, 3), (6, 6, 6)),
        unit="times",
        measure="Space on the disk, against the source",
        phrase="in the space on the disk",
        title={"holds": "cargo takes [more|less] space"},
        words=words(
            "{word} {unit} the size of the source", "{word} space on the disk"
        ),
    ),
)
for text in (
    "Builds with cargo fail to end [slower|faster]",
    "Builds with cargo stop being [slower|faster]",
    "cargo failed to be [slower|faster]",
):
    show(5, "title", titled(text))

for text in (
    "in the time to start with no network",
    "in the time to start without a network",
    "in the time to read a file, not in cache",
    "in the response times of the server",
    "in the time to scaffold a project",
):
    show(6, f"phrase, {text!r}", result(phrase=text))
show(6, "title", titled("The scaffold of cargo is built [slower|faster]"))
show(6, "title", titled("cargo has [longer|shorter] build times"))

show(7, "two levels written alike", result(((48, 49.41, 50), (47, 48.9, 51))))

show(8, "a full stop", result(words=named("time to read a file.")))
show(
    8,
    "two spaces",
    result(words=words("{word}  {unit} to read", "{word}  time to read")),
)

show(
    9,
    "the unit twice",
    result(
        ((2, 2, 2), (20, 21, 22)),
        **COUNT,
        words=words(
            "{word} {unit} at rest", "{word} wakeups at rest", ("fewer", "more")
        ),
    ),
)
show(
    9,
    "the unit is a preposition",
    result(
        ((47, 49, 50), (20, 21, 22)),
        unit="in",
        measure="Rain in a day",
        phrase="in the rain in a day",
        title={"holds": "cargo is [higher|lower]"},
        words=words(
            "{word} rain in a day", "{word} rain in a day", ways=("low", "high")
        ),
    ),
)

show(
    10,
    "the verb",
    result(
        ((400, 410, 420), (405, 411, 425)),
        unit="MiB/s",
        better="more",
        measure="Speed to copy a disk, median",
        phrase="in the speed to copy a disk",
        title={"holds": "cargo copies a disk [faster|slower]"},
        words=words(
            "{word} {unit} to copy a disk",
            "{word} to copy a disk",
            ("slower", "faster"),
            ("slow", "fast"),
            "there are",
        ),
    ),
)
show(
    10,
    "the ways",
    result(
        ((47, 49, 50), (20, 21, 22)),
        unit="MiB",
        measure="Memory at rest, median",
        phrase="in the memory at rest",
        title={"holds": "cargo takes [more|less] memory"},
        words=words("{word} {unit} at rest", "{word} memory at rest"),
    ),
)

HONEST = result(names=("disko without LUKS2", "disko with LUKS2"))
HONEST["things"][0]["short"], HONEST["things"][1]["short"] = "plain", "LUKS2"
HONEST["title"] = {
    "holds": "disko with LUKS2 is [slower|faster] than disko without LUKS2"
}
show(11, "two honest names", HONEST)
