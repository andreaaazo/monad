# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Change what a change adds to the contract, in one place and in two together.

faults.py <armorer> <an empty folder> <go> <a commit> [<a file of names>]

The faults of one place are those of the script of the words, the piece before, and one for each
name that a list of the reader holds. Those of two places change the schema and the reader in the
same way, so that the two still agree: a member more, less, or no longer asked for; one thing more
or fewer; another member in a thing. Then each fault that the agreement of the two alone has seen
is tried with each of the other side. Last come the six of the mutation trial. Nothing is written in <armorer>. Each run of the tests has a
ceiling of memory and of time. With a file of names, it tries those alone.
"""

import concurrent.futures
import copy
import importlib.util
import json
import pathlib
import queue
import re
import shutil
import subprocess
import sys

WORDS = (
    pathlib.Path(__file__).resolve().parents[2]
    / "2026-12-25-implementation-result-words/source/faults.py"
)
AGREE = "TestSchemaAndReaderAgree"
KINDS = ("things", "outcomes", "pairs", "answers")
LIMITS = {"things": (1, 3), "pairs": (2, 2), "answers": (1, 3)}
NAMED = 5
RECORDS = {"thing": "Things", "measured": "Pairs", "answered": "Answers"}
SHAPES = "internal/result/contract.go"
CHECKS = "internal/result/read.go"
TEXTS = "internal/result/words.go"


def loaded(path: pathlib.Path) -> object:
    """Give the script of the piece before, as a module."""
    about = importlib.util.spec_from_file_location("words", path)
    module = importlib.util.module_from_spec(about)
    about.loader.exec_module(module)
    return module


one = loaded(WORDS)


def constant(member: str) -> str:
    """Give the name that the reader has for a member."""
    return (
        "string(Things)"
        if member == "things"
        else f"member{member.capitalize()}"
    )


def shaped(source: str, kind: str, row: str, change: object) -> str:
    """Change one list, or one number, of the shape of a kind."""
    start = source.index(f"\t\t{kind.capitalize()}: {{\n")
    end = source.index("\n\t\t},\n", start)
    shape = source[start:end]
    found = re.search(
        rf"\b{row}:\s*(?:\[\]string\{{([^}}]*)\}}|(\w+))", shape, re.S
    )
    if found[2]:
        new = found[0].replace(found[2], str(change))
    else:
        held = [name.strip() for name in found[1].split(",") if name.strip()]
        new = f"{row}: []string{{{', '.join(change(held))}}}"
    return source[:start] + shape.replace(found[0], new, 1) + source[end:]


def names_of_lists(source: str) -> list:
    """Give one fault for each name that a list of the shapes holds."""
    found = []
    for kind in KINDS:
        for row in ("asks", "takes", "holds"):
            held = []
            shaped(
                source,
                kind,
                row,
                lambda all_, held=held: held.extend(all_) or all_,
            )
            found += [
                (
                    {
                        SHAPES: shaped(
                            source,
                            kind,
                            row,
                            lambda all_, out=out: [
                                each for each in all_ if each != out
                            ],
                        )
                    },
                    f"reader, {kind}: {row} without {out}",
                )
                for out in held
            ]
    return found


def of_members(schema: dict, source: str) -> list:
    """Give the faults that change a member of a kind in the schema and in the reader."""
    found = []
    records = schema["definitions"]
    every = {
        name: value
        for kind in KINDS
        for name, value in records[kind]["properties"].items()
    }
    for kind in KINDS:
        asked = records[kind]["required"]
        for name in every:
            new, reader = copy.deepcopy(schema), source
            record, called = new["definitions"][kind], constant(name)
            if name not in record["properties"]:
                record["properties"][name] = every[name]
                reader = shaped(
                    source, kind, "takes", lambda all_, c=called: [*all_, c]
                )
                words = f"takes {name} too"
            elif name in asked:
                record["required"].remove(name)
                reader = shaped(
                    source,
                    kind,
                    "asks",
                    lambda all_, c=called: [e for e in all_ if e != c],
                )
                reader = shaped(
                    reader, kind, "takes", lambda all_, c=called: [*all_, c]
                )
                words = f"no longer asks for {name}"
            else:
                del record["properties"][name]
                reader = shaped(
                    source,
                    kind,
                    "takes",
                    lambda all_, c=called: [e for e in all_ if e != c],
                )
                words = f"no longer takes {name}"
            found.append(
                (
                    {one.SCHEMA: json.dumps(new), SHAPES: reader},
                    f"both, {kind}: {words}",
                )
            )
    return found


def of_things(schema: dict, source: str) -> list:
    """Give the faults that change how many things a kind has, and what each holds, in both."""
    found = []
    for kind, limits in LIMITS.items():
        rows = zip(("fewest", "most"), ("minItems", "maxItems"), limits)
        for row, bound, limit in rows:
            for near in (limit - 1, limit + 1):
                new = copy.deepcopy(schema)
                new["definitions"][kind]["properties"]["things"][bound] = near
                reader = shaped(source, kind, row, near)
                found.append(
                    (
                        {one.SCHEMA: json.dumps(new), SHAPES: reader},
                        f"both, {kind}: {row} {near}",
                    )
                )
    runs = schema["definitions"]["measured"]["properties"]["runs"]
    answer = schema["definitions"]["answered"]["properties"]["answer"]
    missing = schema["definitions"]["thing"]["properties"]["missing"]
    values = {"runs": runs, "answer": answer, "missing": missing}
    for record, first in RECORDS.items():
        kinds = ("pairs", "outcomes") if record == "measured" else (first,)
        for member, value in values.items():
            new = copy.deepcopy(schema)
            held = new["definitions"][record]
            if member in held["properties"]:
                continue
            held["properties"][member] = value
            held["required"] = ["name"]
            held["oneOf"] = [
                {"required": [name]}
                for name in values
                if name in held["properties"]
            ]
            reader = source
            for kind in kinds:
                reader = shaped(
                    reader,
                    kind.lower(),
                    "holds",
                    lambda all_, m=member: [*all_, constant(m)],
                )
            found.append(
                (
                    {one.SCHEMA: json.dumps(new), SHAPES: reader},
                    f"both, {record}: holds {member} too",
                )
            )
    return found


def of_trial(schema: dict, sources: dict) -> list:
    """Give the six faults of the mutation trial, which passed every test, and one near them."""
    words, reader = sources[TEXTS], sources[CHECKS]
    faults = []

    def fault(called: str, new: dict | None, *edits: tuple) -> None:
        files = {} if new is None else {one.SCHEMA: json.dumps(new)}
        for name, before, after in edits:
            source = files.get(name, {TEXTS: words, CHECKS: reader}[name])
            if source.count(before) != 1:
                sys.exit(f"{called}: {before!r} does not stand once")
            files[name] = source.replace(before, after)
        faults.append((files, f"trial, {called}"))

    new = copy.deepcopy(schema)
    new["definitions"]["things"].setdefault("allOf", []).extend(
        new["allOf"][:2]
    )
    del new["allOf"][:2]
    nature = "func (result *Result) checkNature() error {\n"
    only = "\tif result.Kind != Things {\n\t\treturn nil\n\t}\n\n"
    fault(
        "M1, time and speed in things alone",
        new,
        (TEXTS, nature, nature + only),
    )
    new = copy.deepcopy(schema)
    del new["allOf"][-1]
    alone = "if len(result.all()) == 1 {"
    fault("M2, a title compares one thing", new, (TEXTS, alone, "if false {"))
    for left, right in (
        ("thing", "result.Thing == nil"),
        ("things", "result.Thing != nil"),
    ):
        new = copy.deepcopy(schema)
        rule = new["allOf"][-1]["if"]
        rule["anyOf"] = [e for e in rule["anyOf"] if e["required"] != [left]]
        near = f"if len(result.all()) == 1 && {right} {{"
        fault(f"M2, but where it stands in {left}", new, (TEXTS, alone, near))
    new = copy.deepcopy(schema)
    records = new["definitions"]
    line = {"allOf": [{"$ref": "#/definitions/line"}], "type": "string"}
    line["description"] = "zz"
    quoted = line | {"not": {"$ref": "#/definitions/quoted"}}
    records["answers"]["properties"]["measure"] = line
    for name in ("name", "said", "short"):
        records["answered"]["properties"][name] = quoted
    nouns = "func (result *Result) nouns() []text {\n"
    none = "\tif result.Kind == Answers {\n\t\treturn nil\n\t}\n\n"
    fault("M3, answers may compare", new, (TEXTS, nouns, nouns + none))
    start = words.index("func (result *Result) checkFigures()")
    loop = "\tfor _, thing := range result.all() {\n"
    first = words.index(loop, start)
    each = (
        "\tfor index := range result.Things {\n\t\tthing := placed{Thing: "
        "&result.Things[index], field: at(string(Things), index)}\n"
    )
    source = words[:first] + each + words[first + len(loop) :]
    faults.append(
        ({TEXTS: source}, "trial, M4, the figures of an outcome's name")
    )
    fault(
        "M5, figures looked for beside the words of a canvas alone",
        None,
        (TEXTS, "\t\tresult.checkFigures(),\n", ""),
        (
            TEXTS,
            "err = result.Words.check(result.Unit)",
            "err = cmp.Or(result.checkFigures(), result.Words.check(result.Unit))",
        ),
    )
    fault(
        "M6, a name beside the one before alone",
        None,
        (CHECKS, "taken && owner != thing", "taken && owner == thing-1"),
    )
    return faults


def of_words(words: str) -> bool:
    """Say whether a fault changes only what a person reads."""
    return words.endswith((" with zz", "description: other words"))


def tried(fault: tuple, copies: queue.Queue, go: str) -> str:
    """Run the tests on one fault, and name those that see it.

    The agreement of the two sides is asked apart, once the rest has not seen the fault.
    """
    files, words = fault
    folder = copies.get()
    right = {name: (folder / name).read_text() for name in files}
    tests = "../as-it-is.test"
    try:
        for name, source in files.items():
            (folder / name).write_text(source)
        if set(files) != {one.SCHEMA}:
            tests = "../broken.test"
            built = one.under_ceiling(
                [go, "test", "-c", "-o", "broken.test", "./results"], folder
            )
            if built.returncode:
                return f"{words}: does not build"
        for stage in (
            ("-test.skip", f"{AGREE}|{one.SLOW}"),
            ("-test.run", AGREE),
            ("-test.run", one.SLOW),
        ):
            run = one.under_ceiling(
                [tests, "-test.timeout=60s", *stage], folder / "results"
            )
            if run.returncode:
                break
    finally:
        for name, source in right.items():
            (folder / name).write_text(source)
        copies.put(folder)
    said = run.stdout + run.stderr
    seen = sorted(set(re.findall(r"^--- FAIL: (\w+)", said, re.M)))
    for sign, meaning in (
        ("test timed out", "never ends"),
        ("panic: runtime error", "panics"),
        ("error parsing regexp", "no pattern"),
    ):
        seen += [meaning] if sign in said else []
    if run.returncode in (124, 137):
        seen.append("stopped at the ceiling")
    return f"{words}: {', '.join(seen) or ('fails' if run.returncode else 'MISSED')}"


def placed(armorer: pathlib.Path, trial: pathlib.Path, go: str) -> queue.Queue:
    """Lay one copy of what the tests read for each process."""
    copies = queue.Queue()
    for worker in range(one.WORKERS):
        folder = trial / str(worker)
        folder.mkdir()
        for name in ("go.mod", "go.sum", "README.md", "CHANGELOG.md"):
            shutil.copy(armorer / name, folder)
        for name in (one.READER, "results"):
            shutil.copytree(armorer / name, folder / name)
        subprocess.run(
            [go, "test", "-c", "-o", "as-it-is.test", "./results"],
            cwd=folder,
            check=True,
        )
        copies.put(folder)
    return copies


def main() -> None:
    """Try each fault, after the code as it is."""
    armorer, trial = (pathlib.Path(name).resolve() for name in sys.argv[1:3])
    go, commit = sys.argv[3:NAMED]
    copies = placed(armorer, trial, go)
    old = subprocess.run(
        ["git", "show", f"{commit}:./{one.SCHEMA}"],
        cwd=armorer,
        capture_output=True,
        text=True,
        check=True,
    ).stdout
    text, shapes = (
        (armorer / name).read_text() for name in (one.SCHEMA, SHAPES)
    )
    schema = json.loads(text)
    if not tried(({one.SCHEMA: text}, "no fault"), copies, go).endswith(
        "MISSED"
    ):
        sys.exit("The tests fail with no fault: nothing here would prove one.")
    every = one.of_schema(json.loads(old), schema)
    for path in sorted((armorer / one.READER).glob("*.go")):
        name = f"{one.READER}/{path.name}"
        added = one.added_lines(armorer, commit, name)
        every += one.of_reader(name, path.read_text(), added)
    every = [({name: source}, words) for name, words, source in every]
    every += names_of_lists(shapes)
    every += of_members(schema, shapes) + of_things(schema, shapes)
    sources = {name: (armorer / name).read_text() for name in (CHECKS, TEXTS)}
    every += of_trial(schema, sources)
    if len(sys.argv) > NAMED:
        names = pathlib.Path(sys.argv[NAMED]).read_text().splitlines()
        every = [fault for fault in every if fault[1] in names]
    alone = {True: [], False: []}
    with concurrent.futures.ThreadPoolExecutor(one.WORKERS) as pool:
        answers = pool.map(lambda fault: tried(fault, copies, go), every)
        for fault, said in zip(every, answers):
            print(said, flush=True)
            agreed = said.endswith(f": {AGREE}OnEveryBrokenMember")
            if agreed or said.endswith("MISSED") and not of_words(fault[1]):
                alone[one.SCHEMA in fault[0]].append((fault, agreed))
        pairs = [
            (left | right, f"{first} + {second}")
            for (left, first), only in alone[True]
            for (right, second), other in alone[False]
            if (only or other) and not set(left) & set(right)
        ]
        print(f"{len(every)} faults, then {len(pairs)} pairs", flush=True)
        for said in pool.map(lambda fault: tried(fault, copies, go), pairs):
            print(said, flush=True)


if __name__ == "__main__":
    main()
