# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import ast
import re
import subprocess
import unittest
from collections import Counter
from pathlib import Path
from tempfile import TemporaryDirectory

SLICE = Path(__file__).resolve().parent / "slice"
MODULE = Path(__file__).resolve().parents[2]
CALL = re.compile(r"\b(\w+)\(")
RUN = re.compile(r"\b(testScript|passthru\.pieces)\b")
FILES = sorted(MODULE.glob("**/vm-test/*.py"))
LISTS = "".join(
    it.read_text(encoding="utf-8") for it in MODULE.glob("flake-modules/*.nix")
)
TESTS = [
    str(test.relative_to(MODULE))
    for test in MODULE.glob("**/vm-test/*.nix")
    if RUN.search(test.read_text(encoding="utf-8"))
]


def named(code: ast.AST) -> set[str]:
    return {
        name.id
        for name in ast.walk(code)
        if isinstance(name, ast.Name) and isinstance(name.ctx, ast.Load)
    }


def lent(file: Path) -> set[str]:
    return {
        name.name
        for test in file.parent.glob("*.py")
        if not test.name.startswith("test_")
        for line in ast.parse(test.read_text(encoding="utf-8")).body
        if isinstance(line, ast.ImportFrom) and line.module == file.stem
        for name in line.names
    }


def unrun(file: Path) -> set[str]:
    code = ast.parse(file.read_text(encoding="utf-8")).body
    steps = {
        step.name: named(step)
        for step in code
        if isinstance(step, ast.FunctionDef)
    }
    asked = {
        name
        for test in file.parent.glob("*.nix")
        for name in CALL.findall(test.read_text(encoding="utf-8"))
    }.union(
        lent(file),
        *(named(it) for it in code if not isinstance(it, ast.FunctionDef)),
    )
    left = set(steps)
    while found := asked & left:
        left -= found
        asked = set().union(*(steps[name] for name in found))
    return left


def bound(statement: ast.stmt) -> set[str]:
    match statement:
        case ast.FunctionDef(name=name) | ast.ClassDef(name=name):
            return {name}
        case ast.Assign(targets=targets):
            return {it.id for it in targets if isinstance(it, ast.Name)}
        case ast.AnnAssign(target=ast.Name(id=name)):
            return {name}
        case _:
            return set()


def bound_again(file: Path) -> set[str]:
    code = ast.parse(file.read_text(encoding="utf-8")).body
    given = Counter(name for statement in code for name in bound(statement))
    return {name for name, times in given.items() if times > 1}


def log(took: str, limit: str) -> str:
    return (
        f"\x1b[2m[0.00s]\x1b[0m Test will time out and terminate in {limit}.0"
        " seconds\n"
        "\x1b[2m[0.00s]\x1b[0m \x1b[1m\x1b[32mrun the VM test script\x1b[0m\n"
        "\x1b[2mmonados # [    1.0] a byte that is no text: \0\x1b[0m\n"
        "\x1b[2m[9.99s]\x1b[0m monados: (finished: waiting for the VM to finish"
        " booting, in 9.99 seconds)\n"
        f"\x1b[2m[{took}s]\x1b[0m (finished: run the VM test script, in {took}"
        " seconds)\n"
        "\x1b[2m[999.00s]\x1b[0m (finished: cleanup, in 0.01 seconds)\n"
    )


class EachStepRuns(unittest.TestCase):
    def test_the_script_of_a_test_reaches_each_step(self) -> None:
        self.assertTrue(FILES)
        for file in FILES:
            with self.subTest(file=str(file.relative_to(MODULE))):
                self.assertEqual(unrun(file), set())

    def test_a_script_gives_each_name_one_meaning(self) -> None:
        for file in FILES:
            with self.subTest(file=str(file.relative_to(MODULE))):
                self.assertEqual(bound_again(file), set())

    def test_the_list_holds_each_test(self) -> None:
        self.assertTrue(TESTS)
        self.assertEqual([it for it in TESTS if f"../{it}" not in LISTS], [])


class KeepsRoom(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.log = Path(folder.name) / "-it's a.log"

    def room(self, *arguments: str) -> tuple[int, str]:
        run = subprocess.run(
            [SLICE, "--room", *arguments],
            capture_output=True,
            check=False,
            cwd=self.log.parent,
            text=True,
        )
        self.assertEqual(run.stdout, "")
        return run.returncode, run.stderr

    def says(self, text: str) -> tuple[int, str]:
        self.log.write_text(text, encoding="utf-8")
        return self.room(self.log.name)

    def test_a_test_may_take_nine_tenths_of_its_limit(self) -> None:
        for took, limit in (
            ("0.41", "900"),
            ("801.00", "900"),
            ("810.99", "900"),
            ("817.22", "1200"),
            ("270.00", "300"),
        ):
            with self.subTest(took=took, limit=limit):
                self.assertEqual(self.says(log(took, limit)), (0, ""))

    def test_one_that_takes_more_is_told_both_ways_out(self) -> None:
        over = "over nine tenths of its limit of"
        cure = "cut a wait, or raise its globalTimeout by this measure"
        for took, limit, told in (
            ("811.00", "900", f"811 s, {over} 900 s: {cure}"),
            ("819.00", "900", f"819 s, {over} 900 s: {cure}"),
            ("271.05", "300", f"271 s, {over} 300 s: {cure}"),
        ):
            with self.subTest(took=took, limit=limit):
                self.assertEqual(
                    self.says(log(took, limit)),
                    (1, f"slice: error: the test passed, but in {told}\n"),
                )

    def test_a_log_that_does_not_say_both_is_refused(self) -> None:
        limit = "the limit of the test is"
        took = "the seconds of a test that passed are"
        whole = log("10.00", "900").splitlines(keepends=True)
        for text, lacks in (
            ("", limit),
            ("".join(whole[1:]), limit),
            ("".join(whole).replace("900.0 seconds", "15.0 minutes"), limit),
            ("".join(whole[:4]), took),
            ("".join(whole).replace("10.00 seconds", "0.17 minutes"), took),
        ):
            with self.subTest(text=text):
                self.assertEqual(
                    self.says(text),
                    (65, f"slice: error: {lacks} not in: {self.log.name}\n"),
                )

    def test_it_takes_one_log_and_nothing_else(self) -> None:
        for arguments in ((), ("",), ("a", "power"), ("a", "--list")):
            with self.subTest(arguments=arguments):
                self.assertEqual(self.room(*arguments)[0], 64)


if __name__ == "__main__":
    unittest.main()
