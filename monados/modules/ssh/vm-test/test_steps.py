# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import sys
import unittest
from pathlib import Path
from tempfile import TemporaryDirectory

sys.path.append(str(Path(__file__).resolve().parents[2] / "awake/vm-test"))
sys.path.append(str(Path(__file__).resolve().parents[3] / "tests"))

import steps

README = Path(__file__).resolve().parents[3] / "installer/README.md"
PAGE = README.read_text(encoding="utf-8")
MADE_UP = "\n```bash\nsudo made-up\n```\n"
HEADINGS = (
    f"\n## {steps.SEEN}\n",
    "\n### Somebody Saw My Password\n",
    "\n### Somebody Saw the Passphrase of the Disks\n",
)


class EachCommandOfThePageHasItsTest(unittest.TestCase):
    def typed_here(self, page: str) -> list[str]:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        readme = Path(folder.name, "README.md")
        readme.write_text(page, encoding="utf-8")
        return steps.typed_here(str(readme), "alice")

    def refusal(self, page: str) -> str:
        try:
            self.typed_here(page)
        except AssertionError as refused:
            return str(refused)
        return ""

    def test_the_six_of_the_password_are_typed_here(self) -> None:
        commands = self.typed_here(PAGE)
        self.assertEqual(
            [it.split()[0] for it in commands],
            ["sudo", "cd", "mkpasswd", "mkpasswd", "systemctl", "sudo"],
        )

    def test_a_new_one_is_refused_wherever_it_stands(self) -> None:
        for heading in HEADINGS:
            with self.subTest(heading=heading):
                self.assertEqual(PAGE.count(heading), 1)
                page = PAGE.replace(heading, heading + MADE_UP)
                self.assertIn("sudo made-up", self.refusal(page))

    def test_one_that_another_test_types_is_there_once(self) -> None:
        command = "sudo cryptsetup -v luksChangeKey <disk>"
        again = f"{command}\n   ```\n\n   ```bash\n   {command}"
        for name, page in (
            ("gone", PAGE.replace(command, "sudo -k true")),
            ("twice", PAGE.replace(command, again)),
        ):
            with self.subTest(name):
                self.assertIn(
                    "test-disks-passphrase types one", self.refusal(page)
                )


if __name__ == "__main__":
    unittest.main()
