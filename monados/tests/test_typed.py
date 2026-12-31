# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import subprocess  # ruff: ignore[S404]  # bash is a program.
import unittest
from pathlib import Path
from tempfile import TemporaryDirectory
from typing import TYPE_CHECKING
from unittest import mock

import typed

if TYPE_CHECKING:
    from collections.abc import Callable

README = """# A page

## One

```bash
nh os test 'github:<owner>/stable?dir=monados' --hostname <host>
```

A `word`, a `cp <host> here`, and a file:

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


SERVER = """#!/usr/bin/env bash
read -r -t 0.5 early
printf '%s' "$early$1"
printf '%s' '[alice@web:~]$ '
read -r typed
echo "$typed"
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

    def test_a_command_inside_a_sentence_is_read_by_its_kind(self) -> None:
        self.assertEqual(
            typed.written(
                str(self.readme), "One", {"<host>": "web"}, r"`(cp [^`]*)`"
            ),
            ["cp web here"],
        )

    def test_a_word_or_a_block_it_does_not_know_is_refused(self) -> None:
        for section, words, left in (
            ("One", {"<host>": "web"}, "github:<owner>"),
            ("Two", {"<file>": "web"}, r"one\ntwo"),
        ):
            with self.subTest(section=section):
                said = refusal(self.written, section, words)
                self.assertIn(left, said)

    def test_who_enters_types_only_once_the_server_has_spoken(self) -> None:
        folder = self.readme.parent
        server = folder / "server"
        server.write_text(SERVER, encoding="utf-8")
        heard = folder / "heard"
        late = 'tee() { sleep 0.3; command tee "$@"; }; '
        for words in ("disks: whole\n", ""):
            with self.subTest(words=words):
                heard.write_text("[alice@web:~]$ ", encoding="utf-8")
                enters = typed.at_login(
                    f"bash {server} '{words}'", "web", str(heard)
                )
                run = ("bash", "-o", "pipefail", "-c", late + enters)
                said = subprocess.check_output(  # ruff: ignore[S603]  # The test writes it.
                    run, text=True
                )
                self.assertEqual(said, f"{words}[alice@web:~]$ exit\n")

    def test_a_server_that_never_asks_is_red_with_what_it_said(self) -> None:
        with mock.patch.object(typed, "PROMPTED", 0.5):
            enters = typed.at_login(
                "sh -c 'echo disks: whole; read -r typed; echo $typed'",
                "web",
                str(self.readme.with_name("heard")),
            )
        run = ("bash", "-o", "pipefail", "-c", enters)
        entered = subprocess.run(  # ruff: ignore[S603]  # The test writes it.
            run, check=False, stdout=subprocess.PIPE, text=True
        )
        self.assertEqual(entered.returncode, 124)
        self.assertEqual(entered.stdout, "disks: whole\nexit\n")

    def test_a_server_names_the_commands_that_are_wanted(self) -> None:
        said = "it runs\n  nh os switch\nthen\n  sudo a\n  sudo a\n sudo b\n"
        typed.says_next(said, "nh os switch", "sudo a")
        for wanted in ((), ("nh os switch",), ("sudo a", "nh os switch")):
            with self.subTest(wanted=wanted):
                told = refusal(typed.says_next, said, *wanted)
                self.assertIn("['nh os switch', 'sudo a', 'sudo a'], not", told)

    def test_a_server_holds_its_part_and_what_the_test_names(self) -> None:
        store = f"/nix/store/{'a' * 32}-"
        host = f"{store}etc-monad-hosts-web-host.nix"
        person = f"{store}etc-monad-people-alice-person.nix"
        secret = f"{store}trial.sops.json"
        own = (host, f"{host}.drv", person, f"{person}.drv")
        typed.holds_its_part("\n".join((*own, host)), "web")
        typed.holds_its_part(
            "\n".join((*own, secret)), "web", "trial.sops.json"
        )
        for held in (
            (),
            own[1:],
            (host, person),
            (*own, secret),
            (*own, f"{store}host.nix"),
            (*own, f"{store}etc-monad-hosts-attic-host.nix.drv"),
            (*own, f"{store}source/people/bob/person.nix"),
            (*own, f"{store}source/monados/flake.nix"),
        ):
            with self.subTest(held=held):
                self.assertIn(
                    "the server holds",
                    refusal(typed.holds_its_part, "\n".join(held), "web"),
                )

    def test_what_a_command_said_is_told_also_when_it_fails(self) -> None:
        client = mock.Mock()
        client.execute.return_value = (0, "\x1b[1msaid\x1b[0m\r\n")
        self.assertEqual(typed.typed(client, "word", "nh"), "said\n")
        client.execute.return_value = (1, "\x1b[1mwhy\x1b[0m\r\n")
        self.assertEqual(refusal(typed.typed, client, "word", "nh"), "why\n")
        client.execute.assert_called_with(mock.ANY, timeout=None)

    def test_the_password_stays_out_of_a_command_that_a_log_keeps(self) -> None:
        self.assertNotIn("a word", typed.at_the_pc("a word", "nh"))


if __name__ == "__main__":
    unittest.main()
