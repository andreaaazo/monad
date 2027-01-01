# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import ast
import json
import re
import subprocess
import unittest
from collections import Counter, defaultdict
from pathlib import Path
from tempfile import TemporaryDirectory

SLICE = Path(__file__).resolve().parent / "slice"
MODULE = Path(__file__).resolve().parents[2]
CALL = re.compile(r"\b(\w+)\(")
HEARS = re.compile(r"\.(last_lines|wait_for_console_text)\b")
PASTED = re.compile(r"\breadFile (\./[\w./-]+\.py)\b")
TAKEN = re.compile(r"(?<![\w/.])\.\./[\w./-]+\.py\b")
RUN = re.compile(r"\b(testScript|passthru\.pieces)\b")
READS_THE_DRIVER = re.compile(
    r"""(?:(?<!SSH = \(\n {4})["']|&&|;) ?(?:\w+=\S+ )*"""
    r"(?:ssh|\{SSH\}) (?!-n |').*"
)
TYPES_AT_ONCE = re.compile(r"(?<![\w-])-(?:\w*tt|t\W+-t)(?!\w)|\bRequestTTY\b")
READERS = {
    f"{area}/vm-test/steps.py"
    for area in ("core", "installer", "modules/boot", "modules/disks")
}
JOBS = {
    ("ci.yml", "VM (hosts)"): "host",
    ("ci.yml", "VM (slices)"): "slice",
    ("monados.yml", "ISO"): "iso",
    ("monados.yml", "VM (hosts)"): "host",
    ("monados.yml", "VM (slices)"): "slice",
    ("monados-benchmarks.yml", "Measure"): "benchmark",
    ("monados-compare.yml", "Measure"): "pair",
}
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
    names = [it for it in ast.walk(code) if isinstance(it, ast.Name)]
    own = {it.arg for it in ast.walk(code) if isinstance(it, ast.arg)}
    own |= {it.id for it in names if isinstance(it.ctx, ast.Store)}
    return {it.id for it in names} - own


def asked(test: Path, module: str) -> set[str]:
    text = test.read_text(encoding="utf-8")
    if test.suffix == ".nix":
        imports = f"from {module} import" in text
        return set(CALL.findall(text)) if imports else set()
    names = set()
    for node in ast.walk(ast.parse(text)):
        match node:
            case ast.ImportFrom(module=it) if it == module:
                names |= {name.name for name in node.names}
            case ast.Attribute(value=ast.Name(id=it), attr=name) if (
                it == module
            ):
                names.add(name)
    return names


def lent(file: Path) -> list[set[str]]:
    tests: defaultdict[str, set[str]] = defaultdict(set)
    for test in file.parent.iterdir():
        if test.suffix in {".nix", ".py"} and not test.name.startswith("test_"):
            tests[test.stem] |= asked(test, file.stem)
    return list(tests.values())


def lent_to_all(file: Path) -> set[str]:
    return {
        name
        for script in file.parent.glob("*.nix")
        if not RUN.search(script.read_text(encoding="utf-8"))
        for name in asked(script, file.stem)
    }


def called_by_its_own_test(file: Path) -> set[str]:
    scripts = (
        script.read_text(encoding="utf-8")
        for script in file.parent.glob("*.nix")
    )
    return {
        name
        for script in scripts
        if f"readFile ./{file.name}" in script
        for name in CALL.findall(script)
    }


def steps(file: Path) -> dict[str, set[str]]:
    return {
        step.name: named(step)
        for step in ast.parse(file.read_text(encoding="utf-8")).body
        if isinstance(step, ast.FunctionDef)
    }


def reached(given: dict[str, set[str]], names: set[str]) -> set[str]:
    left = set(given)
    while found := names & left:
        left -= found
        names = set().union(*(given[name] for name in found))
    return set(given) - left


def called_by_another_slice(file: Path, module: Path) -> set[str]:
    called = set()
    for test in module.glob("**/vm-test/*.nix"):
        text = test.read_text(encoding="utf-8")
        taken = {(test.parent / it).resolve() for it in TAKEN.findall(text)}
        if file not in taken:
            continue
        for script in (
            test,
            *(test.parent / it for it in PASTED.findall(text)),
        ):
            calls = CALL.findall(script.read_text(encoding="utf-8"))
            called |= asked(script, file.stem) & set(calls)
    return called


def unrun(file: Path, module: Path = MODULE) -> set[str]:
    called = {
        name
        for test in file.parent.glob("*.nix")
        for name in CALL.findall(test.read_text(encoding="utf-8"))
    }.union(
        called_by_another_slice(file, module),
        *lent(file),
        *(
            named(it)
            for it in ast.parse(file.read_text(encoding="utf-8")).body
            if not isinstance(it, ast.FunctionDef)
        ),
    )
    given = steps(file)
    return set(given) - reached(given, called)


def used_once(file: Path) -> set[str]:
    given = steps(file)
    used = Counter(
        name for names in lent(file) for name in reached(given, names)
    )
    once = {name for name, times in used.items() if times == 1}
    kept = lent_to_all(file) | called_by_its_own_test(file)
    return once - reached(given, kept)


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


def left_on(code: ast.AST) -> set[str]:
    created = set()
    for step in ast.walk(code):
        if not isinstance(step, ast.FunctionDef):
            continue
        inside = list(ast.walk(step))
        created |= {
            name
            for it in inside
            if isinstance(it, ast.Assign) and "create_machine" in named(it)
            for name in bound(it)
        } - {
            name
            for it in inside
            if isinstance(it, ast.Try)
            for last in it.finalbody
            for name in named(last)
        }
    started = {
        it.value.id
        for it in ast.walk(code)
        if isinstance(it, ast.Attribute)
        and it.attr == "start"
        and isinstance(it.value, ast.Name)
    }
    return created & started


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

    def test_a_step_that_another_slice_takes_in_is_called_there(self) -> None:
        machine = """
          [ ../../one/vm-test/one.py ]
          ${builtins.readFile ./steps.py}
          main(server)
        """
        main = "def main(server):\n    "
        for name, script, left in (
            ("called", f"from one import press\n{main}press(server)", set()),
            ("only named", f"from one import press\n{main}pass", {"press"}),
            (
                "another of its name",
                f"def press(it):\n    pass\n{main}press(server)",
                {"press"},
            ),
        ):
            with self.subTest(name), TemporaryDirectory() as folder:
                module = Path(folder).resolve()
                one = module / "one/vm-test/one.py"
                other = module / "other/vm-test"
                one.parent.mkdir(parents=True)
                other.mkdir(parents=True)
                one.write_text(
                    "def press(it):\n    hold(it)\n"
                    "def hold(it):\n    pass\n"
                    "def nobody(it):\n    pass\n",
                    encoding="utf-8",
                )
                (other / "machines.nix").write_text(machine, encoding="utf-8")
                (other / "steps.py").write_text(script, encoding="utf-8")
                held = {"hold"} if left else set()
                self.assertEqual(unrun(one, module), {"nobody", *left, *held})

    def test_a_step_of_one_test_is_in_the_file_of_that_test(self) -> None:
        for file in FILES:
            with self.subTest(file=str(file.relative_to(MODULE))):
                self.assertEqual(used_once(file), set())

    def test_a_script_gives_each_name_one_meaning(self) -> None:
        for file in FILES:
            with self.subTest(file=str(file.relative_to(MODULE))):
                self.assertEqual(bound_again(file), set())

    def test_a_machine_that_a_test_creates_never_outlives_it(self) -> None:
        for file in FILES:
            with self.subTest(file=str(file.relative_to(MODULE))):
                code = ast.parse(file.read_text(encoding="utf-8"))
                self.assertEqual(left_on(code), set())

    def test_a_machine_left_on_is_told_from_the_others(self) -> None:
        made = "def test(create_machine):\n    it = boot(create_machine)\n"
        for steps_of_it, wanted in (
            ("    it.start()\n    it.crash()", {"it"}),
            ("    use(it)\ndef use(it):\n    it.start()", {"it"}),
            ("    with running(it):\n        pass", set()),
            ("    try: it.start()\n    finally: it.crash()", set()),
        ):
            with self.subTest(steps=steps_of_it):
                code = ast.parse(made + steps_of_it)
                self.assertEqual(left_on(code), wanted)

    def test_no_ssh_reads_the_next_command_of_the_driver(self) -> None:
        driven = [file for file in FILES if not file.match("test_*.py")]
        self.assertNotEqual(driven, [])
        for file in driven:
            with self.subTest(file=str(file.relative_to(MODULE))):
                text = file.read_text(encoding="utf-8")
                self.assertEqual(READS_THE_DRIVER.findall(text), [])

    def test_who_enters_a_server_waits_for_its_prompt(self) -> None:
        for file in (*FILES, *sorted(MODULE.glob("**/vm-test/*.nix"))):
            with self.subTest(file=str(file.relative_to(MODULE))):
                text = file.read_text(encoding="utf-8")
                self.assertEqual(TYPES_AT_ONCE.findall(text), [])

    def test_a_terminal_asked_of_ssh_is_told_from_other_words(self) -> None:
        for text in (
            'enter_pair(ssh, key, "-tt", "exit")',
            'run(f"echo exit | {SSH} -tt {host}")',
            "    ssh -F none -qtt server\n",
            "    ssh server -tt\n",
            '(ssh, "-t", "-t", host)',
            '"-o", "RequestTTY=force"',
        ):
            with self.subTest(text=text):
                self.assertEqual(len(TYPES_AT_ONCE.findall(text)), 1)
        for text in (
            "at_login(SSH, host, heard)",
            "ssh-keygen -q -t ed25519 -C '' --attach",
            "run(f'{SSH} -n {host} true')",
        ):
            with self.subTest(text=text):
                self.assertEqual(TYPES_AT_ONCE.findall(text), [])

    def test_an_ssh_that_reads_the_driver_is_told_from_the_others(
        self,
    ) -> None:
        passes = (
            'SSH = (\n    "ssh -F none"',
            "    options = SSH.removeprefix('ssh ')",
            '    run(f"ssh -n {QUIET} {host}")',
            '    run(f"{SSH} -n {host}")',
        )
        reads = (
            '"ssh -F none host")',
            '"ssh {host} -n")',
            '"{SSH} {host}")',
            '"LC_ALL=C ssh {host}")',
            "'ssh {host} \"true\"')",
            "&& ssh {host}",
            "; ssh {host}",
        )
        text = "\n".join((*passes, 'ENTER = (\n    "ssh {host}")', *reads))
        self.assertEqual(
            READS_THE_DRIVER.findall(text), ['"ssh {host}")', *reads]
        )

    def test_a_console_is_heard_by_the_steps_that_know_who_cuts_it(
        self,
    ) -> None:
        found = {
            str(file.relative_to(MODULE)): set(
                HEARS.findall(file.read_text(encoding="utf-8"))
            )
            for file in (*FILES, *MODULE.glob("**/*.nix"))
            if not file.name.startswith("test_") and file.name != "answers.py"
        }
        self.assertEqual(
            {name: calls for name, calls in found.items() if calls},
            {name: {"last_lines"} for name in READERS},
        )

    def test_the_minutes_of_a_job_are_those_that_ci_gives_it(self) -> None:
        minutes = json.loads(
            (MODULE / "tests/jobs.json").read_text(encoding="utf-8")
        )
        for (workflow, job), kind in JOBS.items():
            with self.subTest(workflow=workflow, job=job):
                text = (
                    MODULE.parent / ".github/workflows" / workflow
                ).read_text(encoding="utf-8")
                given = re.search(
                    rf"^    name: {re.escape(job)}$.*?"
                    r"^    timeout-minutes: (\d+)$",
                    text,
                    re.DOTALL | re.MULTILINE,
                )
                self.assertEqual(given and int(given[1]), minutes[kind])
        self.assertEqual(set(JOBS.values()), set(minutes))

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
