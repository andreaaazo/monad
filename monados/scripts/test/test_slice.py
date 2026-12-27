# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import ast
import re
import unittest
from collections import Counter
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


def named(code: ast.AST) -> set[str]:
    return {
        name.id
        for name in ast.walk(code)
        if isinstance(name, ast.Name) and isinstance(name.ctx, ast.Load)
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
    }.union(*(named(it) for it in code if not isinstance(it, ast.FunctionDef)))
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


if __name__ == "__main__":
    unittest.main()
