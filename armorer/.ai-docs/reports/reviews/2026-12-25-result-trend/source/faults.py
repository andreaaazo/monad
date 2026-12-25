# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Change what the review of the trend added, and cut each of its loops short.

faults.py <armorer> <an empty folder> <go> <a commit> [<a file of names>]

It adds four lists to those of the script of the piece, which it runs whole: the ten faults that
the second critic planted and no test saw; each loop of what the piece wrote, read to its first
item alone, to its first two and to its last; each name compared in any case; and the three rules
that the review added, lost, moved or widened, in the schema and in the reader together.
Nothing is written in <armorer>. Each run of the tests has a ceiling of memory and of time.
"""

import copy
import importlib.util
import pathlib
import re

BEFORE = (
    pathlib.Path(__file__).resolve().parents[2]
    / "2026-12-25-implementation-result-trend/source/faults.py"
)
LOOP = re.compile(
    r"^(\t+)for (\w+)(?:, (\w+))? := range ([\w.()]+(?:\([\w.]*\))?) \{\n", re.M
)
FILES = ("internal/result/trend.go", "internal/result/words.go")


def loaded(path: pathlib.Path) -> object:
    """Give the script of the piece, as a module."""
    about = importlib.util.spec_from_file_location("trend", path)
    module = importlib.util.module_from_spec(about)
    about.loader.exec_module(module)
    return module


trend = loaded(BEFORE)
TREND, TEXTS = trend.ONLY, trend.kinds.TEXTS


class Reviewed(trend.Both):
    """The faults of the piece, and those of its review."""

    def of_trial(self) -> None:
        """Add the lists of the review after the trial of the piece."""
        super().of_trial()
        self.of_critic()
        self.of_loops()
        self.of_names()
        self.of_rules()

    def of_critic(self) -> None:
        """Plant again the ten faults that no test saw."""
        where = "\tif result.Kind == Trend {\n\t\twhere"
        for words, *edit in (
            (
                "the third name is not looked up",
                TREND,
                "case !slices.Contains(names, name):",
                "case index < 2 && !slices.Contains(names, name):",
            ),
            (
                "twice is looked for only next to it",
                TREND,
                "slices.Contains(claims.Series[:index], name)",
                "index > 0 && claims.Series[index-1] == name",
            ),
            (
                "a title types a figure of the source",
                TEXTS,
                where,
                f"\tnamed = append(named, text{{words: result.Source}})\n{where}",
            ),
            (
                "a title types a figure of the basis",
                TEXTS,
                where,
                f"\tnamed = append(named, text{{words: result.Basis}})\n{where}",
            ),
            (
                "ends a hair over a whole number",
                TREND,
                "!claims.Ends.IsInt() ||",
                "claims.Ends.Denom().BitLen() < 20 && !claims.Ends.IsInt() ||",
            ),
            (
                "the first and the last series alone have a value for each mark",
                TREND,
                "\t\tif len(series.Runs) != marks {",
                "\t\tif series.field != at(memberSeries, 1) && len(series.Runs) != marks {",
            ),
        ):
            self.add(f"critic B, {words}", None, tuple(edit))
        new = copy.deepcopy(self.schema)
        names = new["definitions"]["claimed"]["properties"]["series"]
        del names["items"]["type"]
        self.add("critic B, a claim names a yes", new)

    def of_loops(self) -> None:
        """Read each loop to its first item, to its first two, and to its last."""
        for name in FILES:
            source = self.sources[name]
            for loop in LOOP.finditer(source):
                tabs, first, second, over = loop.groups()
                if over in {"extremes", "shapes()"}:
                    continue
                line = source.count("\n", 0, loop.start()) + 1
                place = "position" if first == "_" else first
                head = f"{tabs}for {place}{f', {second}' if second else ''} := range {over} {{\n"
                for words, leaves in (
                    ("its first item", "> 0"),
                    ("its first two", "> 1"),
                    ("its last", f"!= len({over})-1"),
                ):
                    stop = f"{tabs}\tif {place} {leaves} {{\n{tabs}\t\tcontinue\n{tabs}\t}}\n\n"
                    text = (
                        source[: loop.start()]
                        + head
                        + stop
                        + source[loop.end() :]
                    )
                    self.found.append(
                        ({name: text}, f"{name}:{line}: read to {words}")
                    )

    def of_names(self) -> None:
        """Let each name compared pass in any case."""
        source = self.sources[TREND]
        call = re.compile(r"slices\.(Contains|Index)\(([\w.\[\]:]+), (name)\)")
        for found in call.finditer(source):
            line = source.count("\n", 0, found.start()) + 1
            kind, names, name = found.groups()
            loose = (
                f"slices.{kind}Func({names}, func(one string) bool "
                f"{{ return strings.EqualFold(one, {name}) }})"
            )
            text = source[: found.start()] + loose + source[found.end() :]
            self.found.append(({TREND: text}, f"{TREND}:{line}: in any case"))

    def of_rules(self) -> None:
        """Lose, move and widen the three rules of the review, on both sides."""
        apart = "\tif !*result.Rule.Apart {\n"
        most = (
            "result.Kind != Trend || result.Claims != nil && result.Claims.Most"
        )
        one_series = "result.Claims.Most && len(result.Series) == 1"
        claims = "\tclaims := result.Claims\n\tif claims == nil {\n\t\treturn nil\n\t}\n"

        def changed(change: object) -> dict:
            new = copy.deepcopy(self.schema)
            change(new["definitions"]["trend"]["allOf"])
            return new

        def unsaid(rules: list) -> None:
            """Refuse the word where most is false, and not where it is absent."""
            del rules[1]["if"]["properties"]["claims"]["required"]

        def never(rules: list) -> None:
            """Refuse the word also where the claim says it."""
            rules.append(rules[1]["else"])

        def freely(rules: list) -> None:
            del rules[1]["else"]

        def alone(rules: list) -> None:
            """Let one series alone change most."""
            del rules[1]["then"]

        def always_two(rules: list) -> None:
            """Ask for two series in each trend that claims."""
            rules[0]["then"]["properties"]["series"] = {"minItems": 2}

        def in_unclear(rules: list) -> None:
            title = rules[1]["else"]["properties"]["title"]["properties"]
            title["unclear"] = title["holds"]

        def free(rules: list) -> None:
            """Ask for runs apart with no claims too."""
            rules[0] = rules[0]["then"]

        def one_word(old: str, instead: str) -> object:
            def change(rules: list) -> None:
                title = rules[1]["else"]["properties"]["title"]["properties"]
                title["holds"]["not"]["pattern"] = title["holds"]["not"][
                    "pattern"
                ].replace(old, instead)

            return change

        for words, change, *edits in (
            (
                "a claim lets its ends mix",
                lambda rules: rules.pop(0),
                (TREND, apart, "\tif false {\n"),
            ),
            (
                "runs apart also with no claims",
                free,
                (
                    TREND,
                    claims,
                    "\tclaims := result.Claims\n\tif result.Rule != nil && !*result.Rule.Apart {\n"
                    '\t\treturn refuse(ErrChoice, memberRule+"/"+memberApart, "false", '
                    '"write true")\n\t}\n\n\tif claims == nil {\n\t\treturn nil\n\t}\n',
                ),
            ),
            (
                "runs apart asked only with no least",
                lambda rules: rules[0].update(
                    {
                        "if": {
                            "properties": {
                                "rule": {"not": {"required": ["least"]}}
                            },
                            "required": ["claims"],
                        }
                    }
                ),
                (
                    TREND,
                    apart,
                    "\tif !*result.Rule.Apart && result.Rule.Least == nil {\n",
                ),
            ),
            (
                "a title says most freely",
                freely,
                (TEXTS, most, "true"),
            ),
            (
                "one series alone changes most",
                alone,
                (TREND, one_series, "false && len(result.Series) == 1"),
            ),
            (
                "two series in each trend that claims",
                always_two,
                (TREND, one_series, "len(result.Series) == 1"),
            ),
            (
                "a title never says most",
                never,
                (TEXTS, most, "result.Kind != Trend"),
            ),
            (
                "most refused in unclear too",
                in_unclear,
                (
                    TEXTS,
                    '\tif title.Holds == "" {\n',
                    "\tif result.Kind == Trend && (result.Claims == nil || !result.Claims.Most) &&"
                    " utmost.MatchString(title.Unclear) {\n\t\treturn refuse(ErrTyped, memberTitle+"
                    '"/unclear", "most", leaveItOut)\n\t}\n\n\tif title.Holds == "" {\n',
                ),
            ),
            (
                "most refused only in small letters",
                one_word("[Mm][Oo][Ss][Tt]", "most"),
                (
                    TEXTS,
                    'edge + "most" + edgeEnd',
                    'edge + "(?-i:most)" + edgeEnd',
                ),
            ),
            (
                "most refused inside another word",
                one_word("(^|", "(^|.|"),
                (
                    TEXTS,
                    'edge + "most" + edgeEnd',
                    '"(^|.)((?i)" + "most" + edgeEnd',
                ),
            ),
        ):
            self.add(f"review, both, {words}", changed(change), *edits)
        self.add(
            "review, both, most refused in every kind",
            self.everywhere(),
            (
                TEXTS,
                most,
                "result.Claims != nil && result.Claims.Most",
            ),
        )
        new = copy.deepcopy(self.schema)
        unsaid(new["definitions"]["trend"]["allOf"])
        self.add("review, schema, most said where the claim is silent", new)

    def everywhere(self) -> dict:
        """Refuse the word in the title of each kind."""
        new = copy.deepcopy(self.schema)
        rule = new["definitions"]["trend"]["allOf"][1]
        for kind in ("things",):
            new["definitions"][kind]["allOf"] = [copy.deepcopy(rule["else"])]
        return new


trend.Both = Reviewed

if __name__ == "__main__":
    trend.main()
