# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""False pieces, each refused: python3 -m unittest test_pieces, from this folder."""

import copy
import unittest

import pieces as P

CASES = P.GIVEN["cases"]
FALSE = {
    "the medians swapped": (
        "up",
        "slide",
        "1,291 MiB/s, not 395",
        "395 MiB/s, not 1,291",
    ),
    "the wrong reason": (
        "up",
        "slide",
        "No run of disko is as fast.",
        "The runs of the two mix.",
    ),
    "a reason that wins": (
        "mixed",
        "slide",
        "The runs of the two mix.",
        "monados wins.",
    ),
    "a condition denied": (
        "up",
        "slide",
        "With a simulated NVMe",
        "Not only with a simulated NVMe",
    ),
    "a condition left out": ("up", "slide", ", in a virtual machine", ""),
    "the claim turned": ("up", "slide", "faster", "slower"),
    "the statistic left out": (
        "up",
        "sheet",
        "the median of the 3",
        "one of the 3",
    ),
    "a cover with its names swapped": (
        "down",
        "cover",
        "monados 357, disko 540",
        "monados 540, disko 357",
    ),
    "a cover without its measure": ("down", "cover", " to write apps", ""),
    "a cover of three of nothing": (
        "down",
        "cover",
        "Median of 3 runs",
        "Median of 3",
    ),
}


def said(html, old, new):
    """The rows of a text run on, so that a sentence is found wherever its row ends."""
    flat = html.replace("<br>", " ")
    if old not in flat:
        raise AssertionError(f"{old!r} is not in the piece")
    return flat.replace(old, new)


class Pieces(unittest.TestCase):
    def test_a_false_piece_is_refused(self):
        for name, (key, kind, old, new) in FALSE.items():
            with self.subTest(name):
                d = CASES[key]
                html = P.placed(d, kind, tail=P.end(kind))
                P.checked(d, said(html, old, old), kind)
                with self.assertRaisesRegex(
                    ValueError, "not those of its reading"
                ):
                    P.checked(d, said(html, old, new), kind)

    def test_words_that_no_reading_gave_are_refused(self):
        d = CASES["up"]
        tried = next(
            copy.deepcopy(one)
            for one in d["tries"]["slide"]
            if one["claim"] == "896 MiB/s"
        )
        tried["proof"] = tried["proof"].replace(
            "No run of disko is as fast.", "Here monados always wins."
        )
        with self.assertRaisesRegex(ValueError, "not those of its reading"):
            P.finding(d, "slide", tried, tail=P.end("slide"))

    def test_a_piece_with_no_room_says_what_does_not_fit(self):
        d = copy.deepcopy(CASES["down"])
        d["tries"]["cover"] = [
            {**one, "claim": "1,234,567"}
            for one in d["tries"]["cover"]
            if one["proof"][0].startswith("less")
        ]
        with self.assertRaisesRegex(
            P.NoRoom, "the claim '1,234,567' is .* px wide"
        ):
            P.placed(d, "cover")

    def test_the_last_row_is_never_one_word(self):
        for kind, tokens in P.KIND.items():
            for d in P.GIVEN["every"]:
                for tried in d["tries"][kind] if kind != "cover" else []:
                    rows = P.wrap(tried["proof"], tokens)
                    self.assertTrue(len(rows) == 1 or " " in rows[-1])


if __name__ == "__main__":
    unittest.main()
