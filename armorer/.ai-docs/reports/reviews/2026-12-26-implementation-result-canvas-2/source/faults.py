# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Change what the fixes of the canvases add, one thing at a time, and name what sees it.

faults.py <armorer> <an empty folder> <go> <a commit> lines|planted|checks [<part> of <parts>]

It is the script of the canvases, with its 147 faults: MOVED gives those whose lines the fixes
changed their new place, each the same fault as before. FIXES are the findings of the review, each
undone, or made a little too narrow or too wide, with the six faults that the review planted.
"lines", "planted" and "checks" are those of that script; a fault is tried on the listed cases first,
and on the rest only while it is green. Nothing is written in <armorer>. Each run
of the tests has a ceiling of memory and of time.
"""

import importlib.util
import pathlib
import sys

CANVASES = (
    pathlib.Path(__file__).resolve().parents[2]
    / "2026-12-26-implementation-result-canvas/source/faults.py"
)
EMPTY = (
    "return slices.DeleteFunc(measured, "
    "func(items []string) bool { return len(items) == 0 })"
)
NAMED = 'if result.nameIn(found) != "" {'
FAILS = r"fail(s|ed)?\p{Zs}+to"
STOPS = r"stop(s|ped)?\p{Zs}+being"
LISTED = r"(?:[^,\[]|,\p{Zs}*(?i:or|and)[^,\[` + inWord + `])*"
BESIDE = r"`compared\p{Zs}+(?:with|to)|unlike|versus|vs`"
UNITS = "edge + `times|x|×|[` + inWord + `]*(fold|[` + hyphens"
LEAVES = "return rate(said.Result.Unit) && standing("
TOLD = 'names.Replace(strings.Join(proof[1:], " "))'
PLACED = "return refuse(ErrOther, titleHolds, other, instead)"
CLOSEST = "if len(out)+len(over) < len(lost)+len(added) {"
MOVED = {
    "a cover with nothing that says how it was measured is written, as signed": (
        EMPTY,
        "return measured",
    ),
    "a cover whose unit alone says how it was measured is written": (
        EMPTY,
        "return slices.DeleteFunc(measured, func(items []string) bool "
        "{ return len(items) == 0 && !rate(said.Result.Unit) })",
    ),
    "a title says what is done without a thing": (
        NAMED,
        'if result.nameIn(found) != "" && false {',
    ),
    "a phrase may start with another word": (
        r"wordAlone     = regexp.MustCompile(`^\{word\} `",
        r"wordAlone     = regexp.MustCompile(`\{word\} `",
    ),
    "an amount in words passes": (
        "denying = amounts + `|` + absence + `|cannot|`",
        "denying = absence + `|cannot|`",
    ),
    "times passes behind a hyphen": (
        "](times|(third|quarter|fifth|tenth)s?))`",
        "]((third|quarter|fifth|tenth)s?))`",
    ),
    "a word that denies in two needs a plain space": (FAILS, "fail(s|ed)? to"),
}
FIXED = {
    "5, a name out of its place is no title": (
        PLACED,
        PLACED.replace("ErrOther", "ErrTitle"),
    ),
}
FIXES = (
    (
        "words",
        "1, a phrase may name a thing",
        'if name := result.nameIn(places.Replace(phrase.words)); name != "" {',
        "if name := result.nameIn(places.Replace(phrase.words)); "
        'name != "" && false {',
    ),
    (
        "words",
        "C1, a thing may not be called as the place of the unit",
        'strings.NewReplacer(wordPlace, "", unitPlace, "")',
        'strings.NewReplacer(wordPlace, "")',
    ),
    (
        "words",
        "C1, a thing may not be called as the place of the word",
        'strings.NewReplacer(wordPlace, "", unitPlace, "")',
        'strings.NewReplacer(unitPlace, "")',
    ),
    (
        "title",
        "1, the first name of a thing alone is looked for",
        "\t\tfor _, name := range thing.names() {\n\t\t\tif name.words != ",
        "\t\tfor _, name := range thing.names()[:1] {\n\t\t\tif name.words != ",
    ),
    (
        "title",
        "1, the first thing alone is looked for",
        "string {\n\tfor _, thing := range result.all() {\n\t\tfor _, name := range "
        "thing.names() {\n\t\t\tif name.words",
        "string {\n\tfor _, thing := range result.all()[:1] {\n\t\tfor _, name := "
        "range thing.names() {\n\t\t\tif name.words",
    ),
    (
        "words",
        "1, the phrase of a page is not looked at",
        "return append(result.Words.phrases(), text{field: memberPhrase, "
        "words: result.Phrase})",
        "return result.Words.phrases()",
    ),
    (
        "spoken",
        "2, a slide does not say what a run is made of, as before",
        'result.Statistic+" of "+runs) + result.based()',
        'result.Statistic+" of "+runs)',
    ),
    (
        "title",
        "3, a title compares first with its own thing, as before",
        'if other := reading.comparedFirst(); other != "" {',
        'if other := reading.comparedFirst(); other != "" && false {',
    ),
    (
        "title",
        "3, a title compares after its two words with no thing",
        "comparedWith.FindAllStringSubmatch(before, -1)",
        "comparedWith.FindAllStringSubmatch(title+before[:0], -1)",
    ),
    (
        "title",
        "3, the first comparison alone is read",
        "comparedWith.FindAllStringSubmatch(before, -1)",
        "comparedWith.FindAllStringSubmatch(before, 1)",
    ),
    (
        "words",
        "3, a comma closes what a title does without, whatever follows",
        LISTED,
        r"[^,\[]*",
    ),
    (
        "words",
        "3, or alone goes on past a comma",
        r",\p{Zs}*(?i:or|and)[^",
        r",\p{Zs}*(?i:or)[^",
    ),
    (
        "words",
        "3, and alone goes on past a comma",
        r",\p{Zs}*(?i:or|and)[^",
        r",\p{Zs}*(?i:and)[^",
    ),
    (
        "words",
        "3, or in capitals closes",
        r"(?i:or|and)[^",
        r"(?:or|and)[^",
    ),
    (
        "words",
        "3, a word that starts as or does goes on",
        "(?i:or|and)[^,\\[` + inWord + `])*",
        "(?i:or|and)[^,\\[])*",
    ),
    (
        "words",
        "3, a comma that no word follows closes nothing",
        LISTED,
        r"[^\[]*",
    ),
    (
        "words",
        "3, compared to passes",
        BESIDE,
        BESIDE.replace("(?:with|to)", "with"),
    ),
    (
        "words",
        "3, compared with passes",
        BESIDE,
        BESIDE.replace("(?:with|to)", "to"),
    ),
    ("words", "3, unlike passes", BESIDE, BESIDE.replace("unlike|", "")),
    ("words", "3, versus passes", BESIDE, BESIDE.replace("versus|", "")),
    ("words", "3, vs passes", BESIDE, BESIDE.replace("|vs", "")),
    (
        "words",
        "3, compared with needs a plain space",
        BESIDE,
        BESIDE.replace(r"\p{Zs}+", " "),
    ),
    (
        "words",
        "4, a number of times is a unit, as before",
        "case multiplies.MatchString(result.Unit):",
        "case multiplies.MatchString(result.Unit) && false:",
    ),
    ("words", "4, times is a unit", UNITS, UNITS.replace("times|", "")),
    ("words", "4, x is a unit", UNITS, UNITS.replace("x|", "")),
    ("words", "4, the sign of times is a unit", UNITS, UNITS.replace("×|", "")),
    (
        "words",
        "4, tenfold is a unit",
        UNITS,
        UNITS.replace("fold|", ""),
    ),
    (
        "words",
        "4, a word that holds fold is no unit",
        UNITS,
        UNITS.replace("fold|", "fold[` + inWord + `]*|"),
    ),
    ("words", "C7, ten-times is a unit", "`]times)`", "`]zz)`"),
    (
        "words",
        "C3, what fails has the way out of what is not there",
        'case strings.HasPrefix(word, "fail"), strings.HasPrefix(word, "stop"):',
        "case false:",
    ),
    (
        "words",
        "C3, what stops has no way out",
        'case strings.HasPrefix(word, "fail"), strings.HasPrefix(word, "stop"):',
        'case strings.HasPrefix(word, "fail"):',
    ),
    (
        "words",
        "C3, every word has the way out of what is not there",
        "case !absent.MatchString(word):",
        "case false:",
    ),
    ("words", "5, fail to passes, as before", FAILS, r"fail(s|ed)\p{Zs}+to"),
    ("words", "5, fails to passes", FAILS, r"fail(ed)?\p{Zs}+to"),
    ("words", "5, failed to passes, as before", FAILS, r"fail(s)?\p{Zs}+to"),
    (
        "words",
        "5, stop being passes, as before",
        STOPS,
        r"stop(s|ped)\p{Zs}+being",
    ),
    ("words", "5, stops being passes", STOPS, r"stop(ped)?\p{Zs}+being"),
    (
        "words",
        "5, stopped being passes, as before",
        STOPS,
        r"stop(s)?\p{Zs}+being",
    ),
    (
        "words",
        "6, times has the way out of the others",
        'strings.HasSuffix(word, "times")',
        "false",
    ),
    (
        "words",
        "6, a word that ends in fold has the way out of the others",
        'strings.HasSuffix(word, "fold")',
        "false",
    ),
    (
        "words",
        "6, a phrase has no way out, as before",
        'and no amount"+reworded(found[2], "without a network"))',
        'and no amount")',
    ),
    (
        "spoken",
        "7, with both is of two equal levels alone",
        "if first == second {",
        "if first == second && said.verdict.change.Sign() == 0 {",
    ),
    (
        "words",
        "8, a phrase may end with a full stop, as before",
        'if strings.HasSuffix(phrase.words, ".") {',
        'if strings.HasSuffix(phrase.words, ".") && false {',
    ),
    (
        "words",
        "8, a phrase may hold no full stop",
        'if strings.HasSuffix(phrase.words, ".") {',
        'if strings.Contains(phrase.words, ".") {',
    ),
    (
        "words",
        "8, a phrase may hold two spaces, as before",
        "if severalSpaces.MatchString(phrase.words) {",
        "if severalSpaces.MatchString(phrase.words) && false {",
    ),
    (
        "words",
        "8, two spaces of two sorts pass",
        r"MustCompile(`\p{Zs}{2}`)",
        "MustCompile(`  `)",
    ),
    (
        "words",
        "8, three spaces alone are refused",
        r"MustCompile(`\p{Zs}{2}`)",
        r"MustCompile(`\p{Zs}{3}`)",
    ),
    (
        "spoken",
        "9, a cover says its unit twice, as before",
        LEAVES,
        LEAVES.replace("&&", "||"),
    ),
    (
        "spoken",
        "9, a cover leaves out a unit that starts with per",
        LEAVES,
        LEAVES.replace("return ", "return !"),
    ),
    (
        "spoken",
        "9, a unit in other spaces is not found in its claim",
        "standing(folded(told), folded(said.Result.Unit))",
        "standing(told, said.Result.Unit)",
    ),
    (
        "spoken",
        "C2, the name of a thing says the unit of a cover",
        TOLD,
        'strings.Join(proof[1:], names.Replace(" "))',
    ),
    (
        "spoken",
        "C2, no value says the unit of a cover",
        TOLD,
        'names.Replace("")',
    ),
    (
        "spoken",
        "C2, the name of the first thing says the unit",
        'strings.NewReplacer(said.first+": ", "", said.second+": ", "")',
        'strings.NewReplacer(said.second+": ", "")',
    ),
    (
        "spoken",
        "C2, the name of the second thing says the unit",
        'strings.NewReplacer(said.first+": ", "", said.second+": ", "")',
        'strings.NewReplacer(said.first+": ", "")',
    ),
    (
        "spoken",
        "9, a cover has the unit that one of its proofs leaves out in each",
        "if said.leavesRate(proof) {",
        "if slices.ContainsFunc(said.proofs(), said.leavesRate) {",
    ),
    (
        "title",
        "11, a thing whose name holds without is named again",
        'result.renamed(part[2], "say it by its "+',
        'result.renamed(part[2]+"zz", "say it by its "+',
    ),
    (
        "canvas",
        "12, a piece does not say what it adds, as before",
        "if len(added) != 0 {",
        "if len(added) != 0 && false {",
    ),
    (
        "canvas",
        "12, a piece says what it adds where nothing is left out alone",
        "if len(added) != 0 {",
        "if len(added) != 0 && len(lost) == 0 {",
    ),
    (
        "canvas",
        "12, the closest form is the one of which least is left out, as before",
        CLOSEST,
        "if len(out) < len(lost) {",
    ),
    (
        "canvas",
        "12, the closest form is the one to which least is added",
        CLOSEST,
        "if len(over) < len(added) {",
    ),
    ("words", "16, one space in fails to", FAILS, r"fail(s|ed)?\p{Zs}to"),
    (
        "words",
        "16, one space in stops being",
        STOPS,
        r"stop(s|ped)?\p{Zs}being",
    ),
    (
        "words",
        "16, one space in instead of",
        r"instead\p{Zs}+of",
        r"instead\p{Zs}of",
    ),
    (
        "words",
        "16, one space in a third",
        r"(a|one)\p{Zs}+(",
        r"(a|one)\p{Zs}(",
    ),
    (
        "title",
        "16, a name that the title does not say is to be another",
        "standing(folded(result.Title.Holds), words) != nowhere {",
        "true {",
    ),
)
MOVED_CHECKS = {
    "how a cover was measured": (
        "\t\tslices.Contains(whole.howMeasured(head.whole), label.whole),\n",
        "\t\tlen(whole.howMeasured(head.whole)) >= 0,\n",
    ),
}
CHECKS = (
    (
        "what a run is made of",
        "slide",
        '\ttext.stops("")\n\ttext.based()\n',
        '\ttext.stops("")\n\ttext.takes(" Each " + text.Each.One + " is " + '
        'text.Basis + ".")\n',
    ),
    (
        "a unit said twice",
        "slide",
        "strings.Count(claim, whole.Unit) == inNames {",
        "inNames >= 0 {",
    ),
    (
        "a unit that a name holds",
        "slide",
        "strings.Count(claim, whole.Unit) == inNames {",
        "strings.Count(claim, whole.Unit) == 0*inNames {",
    ),
    (
        "a title that compares first",
        "title",
        "\t\twhole.comparesFirst(before) ||\n",
        "",
    ),
    (
        "a list without a thing",
        "given",
        'strings.NewReplacer(", or ", " or ", ", and ", " and ").Replace(looksLike'
        "(title))",
        "looksLike(title)",
    ),
    (
        "a phrase that names a thing, of a result that the reader takes",
        "given",
        'case len(whole.namedIn(strings.Join(whole.phrases(), ";"))) != 0:',
        "case false:",
    ),
)


def loaded(path: pathlib.Path) -> object:
    """Give the script of the canvases, as a module."""
    about = importlib.util.spec_from_file_location("canvases", path)
    module = importlib.util.module_from_spec(about)
    about.loader.exec_module(module)
    return module


def put(faults: tuple, places: dict, at: int) -> tuple:
    """Give each fault the new place that is listed for it, by its words."""
    return tuple(
        (*fault[:2], *places.get(fault[at], fault[2:])) for fault in faults
    )


def until_red(tried: object) -> object:
    """Give the trial of a fault that stops at the first command that sees it."""

    def trial(fault: tuple, commands: dict, copies: object, go: str) -> str:
        ends = []
        for what in ("listed", "general", "results"):
            if what in commands:
                said = tried(fault, {what: commands[what]}, copies, go)
                ends.append(said.removeprefix(f"{fault[1]}: "))
                if not said.endswith("green"):
                    break
        return f"{fault[1]}: {', '.join(ends)}"

    return trial


def main() -> None:
    """Give the script of the canvases the faults of these fixes too, and run it."""
    canvases = loaded(CANVASES)
    older = canvases.loaded

    def fixes(path: pathlib.Path) -> object:
        module = older(path)
        module.tried = until_red(module.tried)
        return module

    canvases.loaded = fixes
    canvases.PLANTED = FIXES + put(canvases.PLANTED, MOVED, 1)
    canvases.CHECKS = CHECKS + put(canvases.CHECKS, MOVED_CHECKS, 0)
    canvases.FIXED.update(FIXED)
    canvases.main()


if __name__ == "__main__":
    main()
