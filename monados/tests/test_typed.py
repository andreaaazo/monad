# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import unittest
from pathlib import Path
from tempfile import TemporaryDirectory
from typing import TYPE_CHECKING

import typed

if TYPE_CHECKING:
    from collections.abc import Callable

README = """# A page

## One

```bash
nh os test 'github:<owner>/stable?dir=monados' --hostname <host>
```

A `word`, and a file:

```nix
{ }
```

```bash
sudo reboot
```

## Two

```bash
rm <file>
```

```bash
one
two
```
"""


def refusal(act: Callable[..., object], *given: object) -> str:
    try:
        act(*given)
    except AssertionError as refused:
        return str(refused)
    return ""


class Typed(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.readme = Path(folder.name, "README.md")
        self.readme.write_text(README, encoding="utf-8")

    def written(self, section: str, words: dict[str, str]) -> list[str]:
        return typed.written(str(self.readme), section, words)

    def test_the_commands_of_a_section_get_the_words_as_they_are(self) -> None:
        words = {
            "github:<owner>/stable?dir=monados": "git+file:///here?dir=monados",
            "<host>": r"web\1",
        }
        self.assertEqual(
            self.written("One", words),
            [
                "nh os test 'git+file:///here?dir=monados' --hostname web\\1",
                "sudo reboot",
            ],
        )

    def test_a_word_or_a_block_it_does_not_know_is_refused(self) -> None:
        for section, words, left in (
            ("One", {"<host>": "web"}, "github:<owner>"),
            ("Two", {"<file>": "web"}, r"one\ntwo"),
        ):
            with self.subTest(section=section):
                said = refusal(self.written, section, words)
                self.assertIn(left, said)

    def test_a_server_names_the_commands_that_are_wanted(self) -> None:
        said = "it runs\n  nh os switch\nthen\n  sudo a\n  sudo a\n sudo b\n"
        typed.says_next(said, "nh os switch", "sudo a")
        for wanted in ((), ("nh os switch",), ("sudo a", "nh os switch")):
            with self.subTest(wanted=wanted):
                told = refusal(typed.says_next, said, *wanted)
                self.assertIn("['nh os switch', 'sudo a', 'sudo a'], not", told)


if __name__ == "__main__":
    unittest.main()
