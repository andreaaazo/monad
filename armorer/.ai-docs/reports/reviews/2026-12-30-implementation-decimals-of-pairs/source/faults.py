# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Changes each value, call and sign of the lines that a diff adds to a Go file, one at a time.

usage: faults.py list <diff> <file>          the faults, one a line, numbered
       faults.py make <diff> <file> <number> the file with that fault, on the standard output

The diff has any number of lines of context. One that the file does not follow is refused.
"""

import re
import sys

NEAR = [
    (r"\boneMore\b", ["0", "2*oneMore"]),
    (r"\bmin\(", ["max("]),
    (r"\bmax\(", ["min("]),
    (r"(?<![<>=!:])<(?!=)", ["<=", ">"]),
    (r"\+(?!=)", ["-"]),
    (r":= 0\b", [":= 1", ":= 2"]),
    (r"\breading\.mostPlaces\(\)", ["0", "(reading.mostPlaces()-1)", "(reading.mostPlaces()+1)", "DIFFERENCES"]),
    (r"(?<=, )most\)$", ["0)", "most-1)", "most+1)", "mostDigits)", "DIFFERENCES)"]),
    (r"(?<=< )most\b", ["0", "DIFFERENCES"]),
    (r"\bdigitsOf\(levels\)", ["0*digitsOf(levels)", "(digitsOf(levels)-1)", "(digitsOf(levels)+1)", "(most+0*digitsOf(levels))"]),
    (r"(?<=return )(digits|most)$", ["0", r"\g<0> - 1", r"\g<0> + 1"]),
    (r"(?<=range )reading\.Result\.all\(\)", ["reading.Result.all()[:1]", "reading.Result.all()[1:]"]),
    (r"(?<=range )exact\(thing\.Runs\)", ["exact(thing.Runs[:min(1, len(thing.Runs))])", "exact(thing.Runs[min(1, len(thing.Runs)):])"]),
    (r"\bplaces\(run\)", ["0*places(run)", "(places(run)-1)", "(places(run)+1)"]),
    (r"(?<=max\()most, ", ["0, "]),
    (r"\blevels, _ :=", ["_, levels :="]),
]
OLD = """

func (reading *Reading) differencePlaces() int {
	most := 0
	_, runs := reading.numbers()

	for _, run := range runs {
		most = max(most, places(run))
	}

	return most
}
"""


def added(diff, name, text):
    """The numbers, from one, of the lines that the diff adds to the file."""
    lines, inside, at = [], False, 0
    for line in open(diff, encoding="utf-8").read().split("\n"):
        if line.startswith("diff --git "):
            inside = False
        elif line.startswith("+++ "):
            inside = line.endswith("/" + name)
        elif inside and line.startswith("@@"):
            at = int(re.search(r"\+(\d+)", line).group(1))
        elif inside and line[:1] in ("+", " "):
            if text[at - 1] != line[1:]:
                sys.exit(f"faults.py: line {at} of {name} is not the one of the diff")
            if line.startswith("+"):
                lines.append(at)
            at += 1
    if not lines:
        sys.exit(f"faults.py: the diff adds no line to {name}")
    return lines


def faults(diff, path):
    text = open(path, encoding="utf-8").read().split("\n")
    for number in added(diff, path.split("/")[-1], text):
        line = text[number - 1]
        if line.lstrip().startswith("//"):
            continue
        for pattern, news in NEAR:
            for found in re.finditer(pattern, line):
                for new in news:
                    new = found.expand(new) if "\\g" in new else new
                    new = new.replace("DIFFERENCES", "reading.differencePlaces()")
                    yield number, line[: found.start()] + new + line[found.end() :]


def main():
    todo, diff, path = sys.argv[1:4]
    every = list(faults(diff, path))
    if todo == "list":
        for index, (number, line) in enumerate(every):
            print(f"{index}\t{number}\t{line.strip()}")
        return
    number, line = every[int(sys.argv[4])]
    text = open(path, encoding="utf-8").read().split("\n")
    text[number - 1] = line
    whole = "\n".join(text)
    sys.stdout.write(whole + OLD if "differencePlaces" in whole else whole)


main()
