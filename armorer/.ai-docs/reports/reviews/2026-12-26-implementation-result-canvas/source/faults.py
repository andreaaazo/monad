# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Change what the canvases of a result add, one thing at a time, and name what sees it.

faults.py <armorer> <an empty folder> <go> <a commit> lines|planted|checks [<part> of <parts>]

It is the script of the fixes of the piece, with its 41 faults and its own: MOVED gives those whose
lines moved again their new place. PLANTED holds the faults of this piece: each a rule as it was
signed, or a little too narrow or too wide. "lines" changes each value, condition and name of the
lines written since the commit, "planted" gives all of the planted ones to the general test alone,
then to every test of results/ and to the listed cases, and "checks" switches off, one at a time,
the checks of the general test itself. A part takes one fault every so many, so that a run ends in a
few minutes. Nothing is written in <armorer>. Each run of the tests has a ceiling of memory and of
time.
"""

import importlib.util
import pathlib
import sys

FIXES = (
    pathlib.Path(__file__).resolve().parents[2]
    / "2026-12-26-implementation-result-piece-2/source/faults.py"
)
COUNTED = (
    "\tcase len(counts) > twoThings || "
    "!reading.judged() && len(reading.Groups) > twoThings:\n"
)
MOVED = {
    "where a result is missing the foot has no runs, as before": (
        "case slices.Min(counts) == slices.Max(counts):",
        "case len(counts) == len(reading.Groups) && "
        "slices.Min(counts) == slices.Max(counts):",
    ),
    "runs that differ are left out where nothing is compared, as signed": (
        COUNTED,
        "\tcase len(counts) > twoThings:\n",
    ),
    "runs that differ are said for want of a result alone": (
        COUNTED,
        "\tcase reading.uncompared() && len(reading.Groups) > twoThings || "
        "len(counts) > twoThings && reading.judged():\n",
    ),
    "runs that differ stand under each sentence": (
        COUNTED,
        "\tcase len(counts) != 0:\n",
    ),
    "a unit that is no time takes a capital": (
        "return is && !rate(result.Unit) &&",
        "return is && !rate(result.Unit) && times.MatchString(result.Unit) &&",
    ),
    "the sign of another time takes a capital": (
        "signs.MatchString(text)",
        "false",
    ),
    "a word that starts as the unit does keeps its letters": (
        "!unicode.IsLetter(next) && ",
        "",
    ),
}
FIXED = {
    "8, two full stops of its runs": (
        "closed(result.opens(result.made(group)))",
        'result.opens(result.made(group)) + "."',
    ),
    "1, a run too few of three is not told": (
        COUNTED,
        "\tcase !reading.judged() && len(reading.Groups) > twoThings:\n",
    ),
    "1, the runs of two are told twice": (
        COUNTED,
        "\tcase !reading.judged() || len(counts) > 1:\n",
    ),
    "1, the runs are told of three, one of them missing": (
        COUNTED,
        "\tcase len(reading.Groups) > twoThings:\n",
    ),
}
RUNS_OF = (
    "strconv.Itoa(second) + with + said.second, "
    "strconv.Itoa(first) + with + said.first,\n"
)
ALONE = "\tcase alone:\n\t\tsaid = closed("
FEW = "case !each && (alone || len(groups) == twoThings):"
MADE = "result.made(groups...)"
PAGE = "{Claim: claim, Proof: []string{above}, Zero: []string{foot}},"
EQUAL = "slices.Equal(piece.Label, other.Label) && slices.Equal(piece.Zero, other.Zero)"
OWN = "\tcase said.verdict.Why == Holds && !said.asShare:\n\t\treturn plain\n"
SHARED = "case len(counts) > twoThings || "
PLANTED = (
    (
        "spoken",
        "the numbers of runs of a slide change places",
        RUNS_OF,
        "strconv.Itoa(first) + with + said.second, "
        "strconv.Itoa(second) + with + said.first,\n",
    ),
    (
        "spoken",
        "the numbers of runs of a slide have no name, as signed",
        RUNS_OF,
        "strconv.Itoa(first), strconv.Itoa(second),\n",
    ),
    (
        "spoken",
        "the numbers of runs are named in the order of the data",
        RUNS_OF,
        "strconv.Itoa(first) + with + said.first, "
        "strconv.Itoa(second) + with + said.second,\n",
    ),
    (
        "spoken",
        "a cover has no colon before a value, as signed",
        'row := said.second + ": " + second + comma + said.first + ": " + first',
        'row := said.second + " " + second + comma + said.first + " " + first',
    ),
    (
        "spoken",
        "a cover with nothing that says how it was measured is written, as signed",
        "if len(count)+len(last) != 0 {",
        "if true {",
    ),
    (
        "spoken",
        "a cover whose unit alone says how it was measured is written",
        "if len(count)+len(last) != 0 {",
        "if len(count)+len(last)+len(first) != 0 {",
    ),
    (
        "spoken",
        "the zero of a slide stands beside a level that is none",
        "return group.Level.Sign() == 0",
        "return false",
    ),
    (
        "spoken",
        "a difference of shares is a share of them",
        "\treturn said.Result.apart(said.number)\n",
        "\treturn said.Result.Unit\n",
    ),
    (
        "spoken",
        "a difference in the unit takes the words of the study on a cover",
        OWN,
        "\tcase said.verdict.Why == Holds && !said.asShare:\n"
        "\t\treturn slices.Concat(plain, own)\n",
    ),
    (
        "spoken",
        "what is counted is less, and not fewer",
        "if words.Words[0] == fewer {",
        "if words.Words[0] == less {",
    ),
    (
        "spoken",
        "the way of a reason is that of the lower value",
        "said.more, said.word, said.way = more, words.Words[1], words.Ways[1]",
        "said.more, said.word = more, words.Words[1]",
    ),
    (
        "spoken",
        "two levels that are equal are less than the rule asks",
        "case said.verdict.change.Sign() == 0:",
        "case said.verdict.change.Sign() == 0 && said.verdict.Why == Holds:",
    ),
    (
        "spoken",
        "a rule that is met before rounding does not say so",
        "\t\tasked += said.rounding()\n",
        "\t\tasked += said.rounding()[:0]\n",
    ),
    (
        "spoken",
        "a slide reads its rule of a difference in the unit",
        "if said.asShare || said.Result.Unit != percent && "
        "verdict.from.Sign() != 0 {",
        "if said.asShare {",
    ),
    (
        "spoken",
        "a cover has five rows",
        "const mostRows = 4",
        "const mostRows = 5",
    ),
    (
        "spoken",
        "a cover has a full proof in three rows alone",
        "const mostRows = 4",
        "const mostRows = 3",
    ),
    (
        "spoken",
        "a typed name has no backquotes on a canvas, as signed",
        "\treturn thing.typed()\n}",
        "\treturn thing.Name\n}",
    ),
    (
        "spoken",
        "a canvas says a name as a sentence does",
        "\treturn thing.typed()\n}",
        "\treturn thing.says()\n}",
    ),
    (
        "spoken",
        "a canvas is written of one run",
        "case !reading.judged():",
        "case reading.uncompared():",
    ),
    (
        "spoken",
        "a canvas is written of the first two of three",
        "case len(reading.Groups) != twoThings:",
        "case len(reading.Groups) < twoThings:",
    ),
    (
        "spoken",
        "a slide says which way is better twice",
        'said.zeros(unit, ""),\n',
        "said.zeros(unit, wish),\n",
    ),
    (
        "spoken",
        "the second value of a share has no sign, as signed",
        '\tpair := said.value(&said.Groups[1]) + ", not " + first\n',
        '\tpair := said.value(&said.Groups[1]) + ", not " + '
        "strings.TrimSuffix(first, percent)\n",
    ),
    (
        "canvas",
        "a sheet has the headings of each other",
        '"How it was measured", "The conditions"}',
        '"The conditions", "How it was measured"}',
    ),
    (
        "canvas",
        "a page over a foot is taken with no foot",
        EQUAL,
        "slices.Equal(piece.Label, other.Label) && "
        "(len(other.Zero) == 0 || slices.Equal(piece.Zero, other.Zero))",
    ),
    (
        "canvas",
        "a page does not carry its foot",
        PAGE,
        "{Claim: claim, Proof: []string{above}, Zero: []string{foot}[:0]},",
    ),
    (
        "canvas",
        "a page with no foot has the sentence of one with a foot",
        "{Claim: claim, Proof: []string{alone}},",
        "{Claim: claim, Proof: []string{above, alone}[:1]},",
    ),
    (
        "canvas",
        "a piece in another order is taken",
        "slices.Equal(piece.Proof, other.Proof)",
        "len(piece.lost(other)) == 0 && len(other.lost(piece)) == 0",
    ),
    (
        "page",
        "beside a missing result a page alone does not say what its numbers are",
        ALONE,
        "\tcase alone && len(reading.Groups) > twoThings:\n\t\tsaid = closed(",
    ),
    (
        "page",
        "of one run a page alone does not say what its numbers are",
        FEW,
        "case !each && !alone && len(groups) == twoThings:",
    ),
    (
        "page",
        "two things of one run and more do not say it over a foot",
        FEW,
        "case !each && alone:",
    ),
    (
        "page",
        "three things of one run and more say it twice",
        FEW,
        "case !each:",
    ),
    (
        "page",
        "the numbers of one run and more stand in the order of the data",
        MADE,
        "result.taken(reading.counts()...)",
    ),
    (
        "page",
        "where each has one run a page alone with a basis claims in silence",
        'case each && !alone && result.Basis != "":',
        'case each && result.Basis != "":',
    ),
    (
        "page",
        "a unit that starts with per keeps its letters",
        "return is && !rate(result.Unit) &&",
        "return is &&",
    ),
    (
        "foot",
        "the numbers of a foot of three have no name",
        "\t\treturn reading.countNamed()\n",
        "\t\treturn reading.countAlone()\n",
    ),
    (
        "foot",
        "a foot of two says its numbers in the order of the data",
        SHARED,
        "case len(counts) == twoThings && !reading.judged() || "
        "len(counts) > twoThings || ",
    ),
    (
        "title",
        "a title may deny its two words",
        "word != nil {",
        "word != nil && false {",
    ),
    (
        "title",
        "a title says what is done without a thing",
        "if result.namesIn(found) {",
        "if result.namesIn(found) && false {",
    ),
    (
        "title",
        "what a title does without goes on to the two words",
        'if part[4] != "" {',
        'if part[4] != "" && false {',
    ),
    (
        "words",
        "a phrase may start with another word",
        "wordAlone    = regexp.MustCompile(`^\\{word\\} `",
        "wordAlone    = regexp.MustCompile(`\\{word\\} `",
    ),
    (
        "words",
        "a unit is joined to the word",
        "`^\\{word\\} (`",
        "`^\\{word\\} ?(`",
    ),
    (
        "words",
        "times passes behind a hyphen",
        "(fold|[` + hyphens + `](times|(third|quarter|fifth|tenth)s?))`",
        "(fold)`",
    ),
    (
        "words",
        "another apostrophe hides a word that denies",
        "n['‘’´ʼ′＇\\x60]t",
        "n['’]t",
    ),
    (
        "spoken",
        "the conditions of a result are written over",
        "\tlimits := make([]Forms, 0, 1+len(said.Result.Conditions))\n"
        "\tif said.words.When != nil {\n"
        "\t\tlimits = append(limits, *said.words.When)\n\t}\n\n"
        "\treturn append(limits, said.Result.Conditions...)\n",
        "\tif said.words.When != nil {\n"
        "\t\treturn slices.Insert(said.Result.Conditions, 0, *said.words.When)\n"
        "\t}\n\n\treturn said.Result.Conditions\n",
    ),
    (
        "spoken",
        "a cover has one form twice",
        "slices.CompactFunc(\n"
        "\t\t\t[][]string{own[0], plain[0], own[1], plain[1]}, slices.Equal[[]string],\n"
        "\t\t)",
        "[][]string{own[0], plain[0], own[1], plain[1]}",
    ),
    (
        "canvas",
        "the rows of a label may be cut elsewhere",
        "slices.Equal(piece.Label, other.Label)",
        'strings.Join(piece.Label, " ") == strings.Join(other.Label, " ")',
    ),
    (
        "canvas",
        "a claim is compared with no commas",
        "piece.Claim == other.Claim &&",
        'strings.ReplaceAll(piece.Claim, ",", "") == strings.ReplaceAll(other.Claim, ",", "") &&',
    ),
    (
        "canvas",
        "a claim is compared with one sign for two",
        "piece.Claim == other.Claim &&",
        'strings.ReplaceAll(piece.Claim, "+", "−") == strings.ReplaceAll(other.Claim, "+", "−") &&',
    ),
    (
        "canvas",
        "a proof is compared in any case",
        "slices.Equal(piece.Proof, other.Proof)",
        "slices.EqualFunc(piece.Proof, other.Proof, strings.EqualFold)",
    ),
    (
        "words",
        "rather than needs a plain space",
        "rather\\p{Zs}+than",
        "rather than",
    ),
    (
        "canvas",
        "a claim is compared by its length",
        "piece.Claim == other.Claim &&",
        "len(piece.Claim) == len(other.Claim) &&",
    ),
    (
        "canvas",
        "a claim is compared in any case",
        "piece.Claim == other.Claim &&",
        "strings.EqualFold(piece.Claim, other.Claim) &&",
    ),
    (
        "canvas",
        "the zero is compared by its length",
        "slices.Equal(piece.Zero, other.Zero)",
        "len(piece.Zero) == len(other.Zero)",
    ),
    (
        "spoken",
        "points are never said to be before rounding",
        "\tif verdict.byShare {\n",
        "\tif verdict.byShare && said.asShare {\n",
    ),
    (
        "words",
        "a word that denies in two needs a plain space",
        "fails\\p{Zs}+to",
        "fails to",
    ),
    (
        "words",
        "a part in words passes past a hyphen",
        "](times|(third|quarter|fifth|tenth)s?))`",
        "]times)`",
    ),
    (
        "words",
        "an amount in words passes",
        "denying = amounts + `|no|",
        "denying = `no|",
    ),
    (
        "words",
        "a phrase that denies passes",
        "\t\tresult.checkPhrases(),\n",
        "",
    ),
    (
        "words",
        "a space that does not break parts per from cent",
        "perCent = edge + `per\\p{Zs}?cent",
        "perCent = edge + `per ?cent",
    ),
    (
        "title",
        "a name that holds the word has no other name offered",
        "if standing(words, folded(word)) != nowhere &&",
        "if false && standing(words, folded(word)) != nowhere &&",
    ),
    (
        "foot",
        "a foot of three that are all missing stops the reader",
        '\tcase len(counts) == 0:\n\t\treturn ""\n'
        "\tcase slices.Min(counts) == slices.Max(counts):\n",
        "\tcase len(counts) != 0 && slices.Min(counts) == slices.Max(counts):\n",
    ),
)
CHECKS = (
    (
        "the order of the runs",
        "page",
        "\tfor _, place := range text.named {\n\t\tnamed = append(named, sizes[place])",
        "\tfor place := range text.named {\n\t\tnamed = append(named, sizes[place])",
    ),
    (
        "the numbers of runs by name",
        "canvas",
        'text.wants(" with " + name(text.Things[place]))',
        'text.takes(" with " + name(text.Things[place]))',
    ),
    (
        "what the numbers alone are",
        "page",
        '\tif text.alone && len(there) != 0 {\n\t\ttext.stops(" ")\n\t\ttext.made()\n',
        "\tif text.alone && len(there) != 0 && len(text.rest) == 0 {\n"
        '\t\ttext.stops(" ")\n\t\ttext.made()\n',
    ),
    (
        "the words of a canvas",
        "slide",
        'text.says(way == 0 || text.isSo(word, way > 0), "%q, and the values went the '
        'other way", word)',
        "_, _ = way, word",
    ),
    (
        "the reason of a slide",
        "slide",
        "\ttext.reason(from, into)\n",
        '\ttext.rest = ""\n',
    ),
    (
        "the decimals of a canvas",
        "slide",
        "\ttext.ends()\n\ttext.decimals()\n",
        "\ttext.ends()\n",
    ),
    (
        "the figure of a canvas",
        "slide",
        "\t\ttext.agrees(said, from, into)\n",
        "\t\t_, _ = from, into\n",
    ),
    (
        "where a claim ends",
        "slide",
        "text.says(slices.Contains(claims, claim), "
        '"a claim that ends elsewhere: %q", claim)',
        "_ = claims",
    ),
    (
        "how a cover was measured",
        "slide",
        "label.says(slices.Contains(whole.howMeasured(), label.whole), "
        '"not how it was measured")',
        "_ = whole.howMeasured()",
    ),
    (
        "the rows of a cover",
        "slide",
        'label.says(len(piece.Proof)+len(piece.Label) <= rowsOfACover, "a row too many")',
        "_ = rowsOfACover",
    ),
    (
        "a piece that leaves its words out",
        "canvas",
        "text.says(errors.Is(reading.Check(medium, &less), result.ErrPiece) != isForm,",
        "text.says(true || isForm,",
    ),
    (
        "a title that denies its words",
        "title",
        'text.says(!deniedByHand.MatchString(before+";"+after), '
        '"it denies its two words, or multiplies")',
        "_ = deniedByHand",
    ),
    (
        "which way is better, on a slide",
        "slide",
        'zero.wants(", " + wish)',
        'zero.takes(", " + wish)',
    ),
    (
        "a miss that the rule would take",
        "slide",
        "text.says(!text.asked(from, into), "
        '"two values as far apart as the rule asks")',
        "_ = text.asked(from, into)",
    ),
    (
        "one form twice",
        "slide",
        'all.says(!forms[form], "one form twice")',
        "_ = forms[form]",
    ),
    (
        "nobody reads a cover",
        "truth",
        '"cover": cover, ',
        '"cover": cover[:0], ',
    ),
    (
        "nobody reads a slide",
        "truth",
        '"slide": slide,',
        '"slide": slide[:0],',
    ),
    (
        "nobody reads a sheet",
        "truth",
        '"sheet": sheet,',
        '"sheet": sheet[:0],',
    ),
)


def loaded(path: pathlib.Path) -> object:
    """Give the script of the fixes, as a module."""
    about = importlib.util.spec_from_file_location("fixes", path)
    module = importlib.util.module_from_spec(about)
    about.loader.exec_module(module)
    return module


def main() -> None:
    """Give the script of the fixes the faults of this piece too, and run it."""
    fixes = loaded(FIXES)
    fixes.MOVED.update(MOVED)
    fixes.FIXES = PLANTED + tuple(
        (name, words, *FIXED.get(words, edits))
        for name, words, *edits in fixes.FIXES
    )
    fixes.CHECKS = CHECKS + fixes.CHECKS
    if sys.argv[6:]:
        part, _, parts = sys.argv[6].partition("/")
        first, every = int(part) - 1, int(parts)
        for name in ("faults_of", "planted"):
            whole = getattr(fixes.verdicts, name)
            setattr(
                fixes.verdicts,
                name,
                lambda *given, whole=whole: whole(*given)[first::every],
            )
    fixes.main()


if __name__ == "__main__":
    main()
