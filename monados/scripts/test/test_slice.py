# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import ast
import re
import unittest
from pathlib import Path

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


def called(code: ast.AST) -> set[str]:
    return {
        call.func.id
        for call in ast.walk(code)
        if isinstance(call, ast.Call) and isinstance(call.func, ast.Name)
    }


def unrun(file: Path) -> set[str]:
    code = ast.parse(file.read_text(encoding="utf-8")).body
    steps = {
        step.name: called(step)
        for step in code
        if isinstance(step, ast.FunctionDef)
    }
    asked = {
        name
        for test in file.parent.glob("*.nix")
        for name in CALL.findall(test.read_text(encoding="utf-8"))
    }.union(*(called(it) for it in code if not isinstance(it, ast.FunctionDef)))
    left = set(steps)
    while found := asked & left:
        left -= found
        asked = set().union(*(steps[name] for name in found))
    return left


class EachStepRuns(unittest.TestCase):
    def test_the_script_of_a_test_reaches_each_step(self) -> None:
        self.assertTrue(FILES)
        for file in FILES:
            with self.subTest(file=str(file.relative_to(MODULE))):
                self.assertEqual(unrun(file), set())

    def test_the_list_holds_each_test(self) -> None:
        self.assertTrue(TESTS)
        self.assertEqual([it for it in TESTS if f"../{it}" not in LISTS], [])


if __name__ == "__main__":
    unittest.main()
