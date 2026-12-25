# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Change what the trend adds to the contract, in one place and in two together.

faults.py <armorer> <an empty folder> <go> <a commit> [<a file of names>]

The faults of one place are those of the scripts of the two pieces before. Those of two places
change the schema and the reader in the same way, so that the two still agree: a member more, less,
or no longer asked for, in each kind; each limit and each rule of a trend; and each rule of the
contract lifted from each of the five kinds, one kind at a time; and the six of the mutation trial.
Then each fault that the agreement of the two alone has seen is tried with each of the other side.
Nothing is written in <armorer>.
Each run of the tests has a ceiling of memory and of time. With a file of names, it tries those
alone.
"""

import concurrent.futures
import copy
import importlib.util
import json
import pathlib
import subprocess
import sys

BEFORE = (
    pathlib.Path(__file__).resolve().parents[2]
    / "2026-12-25-implementation-result-kinds/source/faults.py"
)
OWN = ("claims", "marks", "series", "source")
ONLY = "internal/result/trend.go"
NOTHING = {"not": {}}
LINE = {"allOf": [{"$ref": "#/definitions/line"}], "type": "string"}


def loaded(path: pathlib.Path) -> object:
    """Give the script of the piece before, as a module."""
    about = importlib.util.spec_from_file_location("kinds", path)
    module = importlib.util.module_from_spec(about)
    about.loader.exec_module(module)
    return module


kinds = loaded(BEFORE)
one = kinds.one
kinds.KINDS = ("things", "outcomes", "pairs", "answers", "trend")


def whole(node: object, records: dict, instead: dict) -> object:
    """Write out each reference, and put another schema in place of some."""
    if isinstance(node, list):
        return [whole(inner, records, instead) for inner in node]
    if not isinstance(node, dict):
        return node
    called = node.get("$ref", "")
    if isinstance(called, str) and called:
        path = called.removeprefix("#/definitions/").split("/")
        if path[-1] in instead:
            return instead[path[-1]]
        for name in path:
            node = (records if name == path[0] else node)[name]
        return whole(node, records, instead)
    return {key: whole(inner, records, instead) for key, inner in node.items()}


class Both:
    """The faults that change the schema and the reader together."""

    def __init__(self, schema: dict, sources: dict) -> None:
        """Keep the right schema and the right files of the reader."""
        self.schema, self.sources, self.found = schema, sources, []

    def add(self, words: str, new: dict | None, *edits: tuple) -> None:
        """Keep one fault: the schema, and each edit of a file of the reader."""
        files = {} if new is None else {one.SCHEMA: json.dumps(new)}
        for name, before, after in edits:
            source = files.get(name, self.sources[name])
            if source.count(before) != 1:
                sys.exit(
                    f"{words}: {before!r} stands {source.count(before)} times"
                )
            files[name] = source.replace(before, after)
        self.found.append((files, words))

    def without(self, kind: str, instead: dict) -> dict:
        """Give the schema where one kind has another schema in place of some."""
        new = copy.deepcopy(self.schema)
        records = self.schema["definitions"]
        new["definitions"][kind] = whole(records[kind], records, instead)
        return new

    def lifted(self, kind: str, *rules: int) -> dict:
        """Give the schema where some rules of the top do not hold for one kind."""
        new = copy.deepcopy(self.schema)
        for rule in rules:
            other = {"properties": {"kind": {"const": kind}}}
            new["allOf"][rule] = {"anyOf": [other, new["allOf"][rule]]}
        return new

    def of_kind(self, kind: str) -> None:
        """Lift each rule of the contract from one kind."""
        const = kind.capitalize()
        records = self.schema["definitions"]

        def early(function: str, value: str, gives: str) -> tuple:
            head = f"func (result *Result) {function}() {gives} {{\n"
            stop = (
                f"\tif result.Kind == {const} {{\n\t\treturn {value}\n\t}}\n\n"
            )
            return kinds.TEXTS, head, head + stop

        def never(call: str) -> tuple:
            source = self.sources[kinds.TEXTS]
            start = source.index("func (result *Result) checkWords()")
            before = source[start : source.index("\n}\n", start)]
            after = before.replace(
                call,
                f"func() error {{ if result.Kind == {const} {{ return nil }}; return {call} }}()",
            )
            if before == after:
                sys.exit(f"{call} does not stand in checkWords")
            return kinds.TEXTS, before, after

        free = {"type": "string"}
        bare = {key: records["rule"][key] for key in records["rule"]}
        del bare["anyOf"]
        loose = copy.deepcopy(records["title"])
        loose["properties"] = {"holds": LINE, "unclear": LINE}
        for words, new, *edits in (
            (
                "words that compare",
                self.without(kind, {"judges": NOTHING}),
                early("nouns", "nil", "[]text"),
            ),
            (
                "words that compare or count",
                self.without(kind, {"claims": NOTHING}),
                never(
                    "refuseTyped(claimed, append(result.told(), result.Words.phrases()...))"
                ),
            ),
            (
                "brackets and braces",
                self.without(kind, {"places": NOTHING}),
                early("checkPlaces", "nil", "error"),
            ),
            (
                "backquotes",
                self.without(kind, {"quoted": NOTHING}),
                (
                    kinds.CHECKS,
                    "\terr := refuseQuoted(thing.names())\n",
                    "\tvar err error\n",
                ),
                (
                    kinds.CHECKS,
                    "\t\terr := thing.check(form.holds)\n",
                    f"\t\terr := thing.check(form.holds)\n\t\tif err == nil && result.Kind != "
                    f"{const} {{\n\t\t\terr = refuseQuoted(thing.names())\n\t\t}}\n",
                ),
            ),
            (
                "the unit",
                self.without(kind, {"unit": LINE}),
                early("checkUnit", "nil", "error"),
            ),
            (
                "the values of a list",
                self.without(
                    kind,
                    {
                        "better": free,
                        "statistic": free,
                        "digits": {"type": "integer", "minimum": 0},
                    },
                ),
                (
                    kinds.CHECKS,
                    "\tdigits := result.Digits\n",
                    f"\tif result.Kind == {const} {{\n\t\treturn nil\n\t}}\n\n"
                    "\tdigits := result.Digits\n",
                ),
            ),
            (
                "a rule that asks something",
                self.without(kind, {"rule": bare}),
                (
                    kinds.CHECKS,
                    "result.checkWords, result.Rule.check,",
                    "result.checkWords, func() error {\n\t\t\tif result.Kind == "
                    f"{const} && result.Rule != nil && result.Rule.Apart != nil &&\n"
                    "\t\t\t\t!*result.Rule.Apart && result.Rule.Percent == nil && "
                    "result.Rule.Least == nil {\n\t\t\t\treturn nil\n\t\t\t}\n\n"
                    "\t\t\treturn result.Rule.check()\n\t\t},",
                ),
            ),
            (
                "time and speed",
                self.lifted(kind, 0, 1),
                early("checkNature", "nil", "error"),
            ),
            (
                "better and worse",
                self.lifted(kind, 2, 3),
                (
                    kinds.TEXTS,
                    "\tswitch result.Better {\n",
                    f'\tif result.Kind == {const} {{\n\t\tpairs = append(pairs, "better|worse", '
                    '"worse|better")\n\t}\n\n\tswitch result.Better {\n',
                ),
            ),
            (
                "a title that compares nothing",
                self.lifted(kind, 4),
                early("comparesNothing", '""', "string"),
            ),
            (
                "the words of a title",
                self.without(kind, {"title": loose}),
                early("checkTitle", "nil", "error"),
            ),
            (
                "the figures",
                None,
                early("checkFigures", "nil", "error"),
            ),
            (
                "one name twice",
                None,
                (
                    kinds.CHECKS,
                    "\treturn refuseShared(names)\n",
                    f"\tif result.Kind == {const} {{\n\t\treturn nil\n\t}}\n\n"
                    "\treturn refuseShared(names)\n",
                ),
            ),
        ):
            self.add(f"both, {kind}: free of {words}", new, *edits)

    def limits(self) -> None:
        """Move each limit of a trend by one, both ways."""
        records = self.schema["definitions"]
        trend = ("trend", "properties")
        claimed = ("claimed", "properties")
        for path, bound, limit, name, before in (
            (
                (*trend, "series"),
                "minItems",
                1,
                kinds.SHAPES,
                "fewest: 1, most: mostSeries",
            ),
            ((*trend, "series"), "maxItems", 4, ONLY, "mostSeries  = 4"),
            ((*trend, "marks"), "minItems", 2, ONLY, "fewestMarks = 2"),
            (
                (*claimed, "series"),
                "minItems",
                1,
                ONLY,
                "len(claims.Series) == 0",
            ),
            ((*claimed, "series"), "maxItems", 3, ONLY, "mostClaims  = 3"),
            ((*claimed, "ends"), "minimum", 3, ONLY, "leastAtEnds = 3"),
        ):
            held = records
            for key in path:
                held = held[key]
            if held[bound] != limit:
                sys.exit(f"{path} {bound} is {held[bound]}")
            for near in (limit - 1, limit + 1):
                new = copy.deepcopy(self.schema)
                node = new["definitions"]
                for key in path:
                    node = node[key]
                node[bound] = near
                after = before.replace(str(limit), str(near), 1)
                if "==" in before:
                    after = f"len(claims.Series) < {near}"
                self.add(
                    f"both, {'/'.join(path)}: {bound} {near}",
                    new,
                    (name, before, after),
                )

    def of_trend(self) -> None:
        """Take out each rule that only a trend has, or make it narrower."""

        def changed(change: object) -> dict:
            new = copy.deepcopy(self.schema)
            change(new["definitions"])
            return new

        for asked, line in (
            (
                "phrase",
                '\t\t{name: memberPhrase, there: result.Phrase != ""},\n',
            ),
            ("rule", "\t\t{name: memberRule, there: result.Rule != nil},\n"),
            (
                "statistic",
                '\t\t{name: memberStatistic, there: result.Statistic != ""},\n',
            ),
        ):
            self.add(
                f"both, a claim asks for no {asked}",
                changed(
                    lambda all_, asked=asked: all_["trend"]["dependencies"][
                        "claims"
                    ].remove(asked)
                ),
                (ONLY, line, ""),
            )
        for asked in ("ends", "series"):
            line = f"\tcase claims.{asked.capitalize()} == nil:\n"
            guard = {
                "ends": [
                    (
                        "!claims.Ends.IsInt() ||",
                        "claims.Ends != nil && !claims.Ends.IsInt() || claims.Ends != nil &&",
                    )
                ],
                "series": [
                    (
                        "len(claims.Series) == 0 ||",
                        "claims.Series != nil && len(claims.Series) == 0 ||",
                    )
                ],
            }[asked]
            self.add(
                f"both, a claim with no {asked}",
                changed(
                    lambda all_, asked=asked: all_["claimed"][
                        "required"
                    ].remove(asked)
                ),
                (ONLY, line, "\tcase false:\n"),
                *((ONLY, before, after) for before, after in guard),
            )
        part = "!claims.Ends.IsInt() || "
        self.add(
            "both, ends with a fraction",
            changed(
                lambda all_: all_["claimed"]["properties"]["ends"].update(
                    type="number"
                )
            ),
            (ONLY, part, ""),
        )
        twice = "slices.Contains(claims.Series[:index], name)"
        self.add(
            "both, a series claimed twice",
            changed(
                lambda all_: all_["claimed"]["properties"]["series"].pop(
                    "uniqueItems"
                )
            ),
            (ONLY, twice, "false"),
        )
        self.add(
            "both, a series of nulls alone",
            changed(
                lambda all_: all_["series"]["properties"]["runs"].pop(
                    "contains"
                )
            ),
            (
                kinds.CHECKS,
                "!slices.ContainsFunc(thing.Runs, (*Number).measured)",
                "len(thing.Runs) == 0 && (*Number).measured(nil) == false",
            ),
        )
        self.add(
            "both, a mark with no full form",
            changed(lambda all_: all_["mark"].pop("required")),
            (
                ONLY,
                'if result.Marks[index].Full == "" {',
                'if false && result.Marks[index].Full == "" {',
            ),
        )
        self.add(
            "both, a mark asks for its short form",
            changed(lambda all_: all_["mark"]["required"].append("mark")),
            (
                ONLY,
                'if result.Marks[index].Full == "" {',
                'if result.Marks[index].Full == "" || result.Marks[index].Mark == "" {',
            ),
        )
        for form, line in (
            (
                "full",
                '\t\t{field: field + "/" + memberFull, words: mark.Full},\n',
            ),
            ("mark", '\t\t{field: field + "/mark", words: mark.Mark},\n'),
        ):
            self.add(
                f"both, {form} of a mark may compare",
                changed(
                    lambda all_, form=form: all_["mark"]["properties"][
                        form
                    ].pop("not")
                ),
                (ONLY, line, ""),
            )
        self.add(
            "both, the source may not compare",
            changed(
                lambda all_: all_["trend"]["properties"]["source"].update(
                    {"not": {"$ref": "#/definitions/judges"}}
                )
            ),
            (
                kinds.TEXTS,
                "\tnouns := append([]text{\n",
                "\tnouns := append([]text{\n\t\t{field: memberSource, words: result.Source},\n",
            ),
        )
        null = {"type": "null"}
        self.add(
            "both, a null among the runs of a thing",
            changed(
                lambda all_: all_["runs"].update(
                    items={"anyOf": [all_["runs"]["items"], null]}
                )
            ),
            (kinds.TEXTS, r"`^/series/\d+/runs/\d+$`", r"`/runs/\d+$`"),
        )
        for more, kept in (
            ("short", "Short"),
            ("missing", "Missing"),
            ("answer", "Answer"),
        ):
            value = {"type": "boolean"} if more == "answer" else LINE
            holds = (
                []
                if more == "short"
                else [
                    (
                        kinds.SHAPES,
                        "holds:  []string{memberRuns},\n\t\t\tfewest: 1, most: mostSeries",
                        f"holds:  []string{{memberRuns, member{kept}}},\n"
                        "\t\t\tfewest: 1, most: mostSeries",
                    )
                ]
            )
            kind = "*bool" if more == "answer" else "string"

            def let_in(
                all_: dict, more: str = more, value: dict = value
            ) -> None:
                all_["series"]["properties"][more] = value

            self.add(
                f"both, a series has {more} too",
                changed(let_in),
                (
                    ONLY,
                    '\tRuns []*Number `json:"runs"`\n',
                    f'\tRuns []*Number `json:"runs"`\n\t{kept} {kind} `json:"{more}"`\n',
                ),
                (
                    kinds.CHECKS,
                    "Runs: one.Runs, Code: one.Code}",
                    f"Runs: one.Runs, Code: one.Code, {kept}: one.{kept}}}",
                ),
                *holds,
            )

    def of_trial(self) -> None:
        """Plant again the six faults of the mutation trial, which passed every test."""
        loop = "\tfor _, series := range result.all() {\n"
        self.add(
            "trial, M1, as many values as the first series",
            None,
            (ONLY, loop, f"\tmarks = len(result.Series[0].Runs)\n{loop}"),
        )
        gaps = r"`^/series/\d+/runs/\d+$`"
        self.add(
            "trial, M2, a gap at the first ten marks alone",
            None,
            (kinds.TEXTS, gaps, r"`^/series/\d/runs/\d$`"),
        )
        new = copy.deepcopy(self.schema)
        new["definitions"]["trend"]["properties"]["rule"] = {
            "allOf": [{"$ref": "#/definitions/rule"}],
            "description": "zz",
            "not": {"required": ["least"]},
        }
        last = "\treturn result.checkClaims()\n"
        self.add(
            "trial, M3, a trend has no least",
            new,
            (
                ONLY,
                last,
                "\tif result.Rule != nil && result.Rule.Least != nil {\n\t\treturn refuse("
                'ErrMember, memberRule+"/"+memberLeast, "", leaveItOut)\n\t}\n\n'
                + last,
            ),
        )
        new = copy.deepcopy(self.schema)
        series = {"$ref": "#/definitions/series"}
        new["definitions"]["outcomes"]["properties"]["thing"] = series
        self.add(
            "trial, M4, an outcome has gaps",
            new,
            (kinds.TEXTS, gaps, r"`^/(series/\d+|thing)/runs/\d+$`"),
        )
        self.add(
            "trial, M5, a gap is a zero",
            None,
            (
                ONLY,
                loop,
                f"{loop}\t\tfor index, run := range series.Runs {{\n\t\t\tif !run.measured() "
                "{\n\t\t\t\tseries.Runs[index] = new(Number)\n\t\t\t}\n\t\t}\n\n",
            ),
        )
        measured = "\tmeasured := []text{{words: result.Measure}, {words: result.Unit}}\n"
        self.add(
            "trial, M6, a phrase types the figure of a mark",
            None,
            (
                kinds.TEXTS,
                measured,
                f"{measured}\tfor index := range result.Marks {{\n\t\tmeasured = append(measured, "
                "result.Marks[index].texts(memberMarks)...)\n\t}\n",
            ),
        )


def main() -> None:
    """Try each fault, after the code as it is."""
    armorer, trial = (pathlib.Path(name).resolve() for name in sys.argv[1:3])
    go, commit = sys.argv[3 : kinds.NAMED]
    copies = kinds.placed(armorer, trial, go)
    old = subprocess.run(
        ["git", "show", f"{commit}:./{one.SCHEMA}"],
        cwd=armorer,
        capture_output=True,
        text=True,
        check=True,
    ).stdout
    text = (armorer / one.SCHEMA).read_text()
    schema = json.loads(text)
    right = ({one.SCHEMA: text}, "no fault")
    if not kinds.tried(right, copies, go).endswith("MISSED"):
        sys.exit("The tests fail with no fault: nothing here would prove one.")
    sources = {
        f"{one.READER}/{path.name}": path.read_text()
        for path in sorted((armorer / one.READER).glob("*.go"))
    }
    every = one.of_schema(json.loads(old), schema)
    for name, source in sources.items():
        added = one.added_lines(armorer, commit, name)
        every += one.of_reader(name, source, added)
    every = [({name: source}, words) for name, words, source in every]
    shapes = sources[kinds.SHAPES]
    every += [
        fault
        for fault in kinds.names_of_lists(shapes)
        if fault[1].startswith("reader, trend")
    ]
    every += [
        fault
        for fault in kinds.of_members(schema, shapes)
        if fault[1].startswith("both, trend")
        or fault[1].split()[-2] in OWN
        or fault[1].split()[-1] in OWN
    ]
    both = Both(schema, sources)
    both.limits()
    both.of_trend()
    both.of_trial()
    for kind in kinds.KINDS:
        both.of_kind(kind)
    every += both.found
    if len(sys.argv) > kinds.NAMED:
        names = pathlib.Path(sys.argv[kinds.NAMED]).read_text().splitlines()
        every = [fault for fault in every if fault[1] in names]
    alone = {True: [], False: []}
    with concurrent.futures.ThreadPoolExecutor(one.WORKERS) as pool:
        answers = pool.map(lambda fault: kinds.tried(fault, copies, go), every)
        for fault, said in zip(every, answers):
            print(said, flush=True)
            agreed = said.endswith(f": {kinds.AGREE}OnEveryBrokenMember")
            missed = said.endswith("MISSED") and not kinds.of_words(fault[1])
            if len(fault[0]) == 1 and (agreed or missed):
                alone[one.SCHEMA in fault[0]].append((fault, agreed))
        pairs = [
            (left | right, f"{first} + {second}")
            for (left, first), only in alone[True]
            for (right, second), other in alone[False]
            if only or other
        ]
        print(f"{len(every)} faults, then {len(pairs)} pairs", flush=True)
        for said in pool.map(
            lambda fault: kinds.tried(fault, copies, go), pairs
        ):
            print(said, flush=True)


if __name__ == "__main__":
    main()
