# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import json
import os
import shutil
import subprocess
import unittest
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
from tempfile import TemporaryDirectory
from typing import NamedTuple

SCRIPTS = Path(__file__).resolve().parent
MONADOS = SCRIPTS.parents[2] / "monados"
NO_NETWORK = {"HTTPS_PROXY": "http://127.0.0.1:9", "NO_PROXY": ""}
HEADER = "# SPDX-FileCopyrightText: 2026 A\n# SPDX-License-Identifier: MIT\n"
GO = "// Package trial is a trial.\npackage trial\n"
WORKFLOW = """---
name: A
"on": push
permissions: {{}}
concurrency:
  cancel-in-progress: true
  group: a
jobs:
  a:
    name: A
    runs-on: ubuntu-26.04
    steps:
      - run: {run}
        name: A
        shell: bash
"""
ACTION = """---
name: A
description: A
runs:
  using: composite
  steps:
    - run: {run}
      shell: bash
"""
FLOW = ".github/workflows/a.yml"
GO_MISE = (MONADOS / "mise.toml").read_text()
GO_LAX = GO_MISE.replace("aggressive = true", "aggressive = false")
GO_MOD = "module trial\n\ngo 1.27\n"
GO_PATH = """package trial

// Path is where it writes.
const Path = "/a/path"
"""
GO_PATH_TEST = """package trial

import "testing"

// TestPath checks where it writes.
func TestPath(t *testing.T) {
	t.Parallel()

	if Path != "/a/path" {
		t.Errorf("%s, not %s", Path, "/a/path")
	}
}
"""
GO_PATHS = """package trial

// Paths gives where it writes, twice.
func Paths() []string { return []string{"/a/path", "/a/path"} }
"""
SOUND = WORKFLOW.format(run="echo a")
YAML = """---
a: 1  # A
b: "2"
c:
  - >-
    d
      e
    f
"""
STEPS = ".github/actions/b/action.yml"
ENDS = {
    "": 0,
    "GOFLAGS": 78,
    "activate_aggressive": 78,
    "zizmor cannot run": 70,
}
CPP = "a.cc b.cpp c.cxx d.ccm e.cppm f.cxxm g.ixx"
HEADERS = "h.h i.hh j.hpp k.hxx l.inl m.ipp n.tpp"
DATABASE = json.dumps(
    [
        {
            "arguments": ["c++", "-xc++", name],
            "directory": "<repo>",
            "file": name,
        }
        for name in CPP.split()
    ]
)
PAPERS = {
    ":papers/.github/workflows/a.yml": "a:  1\n",
    ":papers/a.cpp": "int  a;\n",
    ":papers/a.js": "export  var a\n",
    ":papers/a.json": '{"a":1}\n',
    ":papers/a.nix": "{a=1;}\n",
    ":papers/a.py": "import os;\n",
    ":papers/a.sh": "echo  $a\n",
    ":papers/a.toml": "a=1\n",
    ":papers/a.yml": "a:  1\n",
    ":papers/compile_commands.json": "[]\n",
}
NOTHING = r": no .+ found in (\.\./)?:papers\n$"
INJECTED = "echo ${{ github.head_ref }}"
LOOSE = 'echo "$HOME"'


def every(names: str, text: str) -> dict[str, str]:
    return dict.fromkeys(names.split(), text)


def bash(line: str) -> dict[str, str]:
    named = every("a.sh b.bash", f"# shellcheck shell=bash\n{line}\n")
    return named | {"no-suffix": f"#!/usr/bin/env bash\n{line}\n"}


class Row(NamedTuple):
    script: str
    good: dict[str, str]
    bad: dict[str, dict[str, str]]
    options: tuple[str, ...] = ()


PYTHON = "#!/usr/bin/env python3.15\n"
JS = "a.js b.mjs d.jsx e.ts f.mts g.cts h.tsx"
CJS = '"use strict";\n\n'
JSON_LEFT_OUT = """
.mise/locks/a.json b/.mise/locks/a.json
facter.json b/facter.json
a.sops.json b/a.sops.json
armorer/a/testdata/dtcg-2025.10/a.json armorer/tokens/generated/a.json
biome.json b/biome.json
"""
ROWS = (
    Row(
        "check bash",
        bash("echo a"),
        {"+echo a": bash("echo  a"), "SC2250": bash(LOOSE)},
    ),
    Row(
        "check js",
        every(JS, "export const a = 1;\n")
        | {"c.cjs": f"{CJS}module.exports = 1;\n"},
        {
            "format": every(JS, "export const a=1;\n")
            | {"c.cjs": f"{CJS}module.exports=1;\n"},
            "noVar": every(JS, "export var a = 1;\n")
            | {"c.cjs": f"{CJS}var a = 1;\n\nmodule.exports = a;\n"},
        },
    ),
    Row(
        "check json",
        {"a.json": '{\n  "a": 1\n}\n'} | every(JSON_LEFT_OUT, "{}{}\n"),
        {
            "format": {"a.json": '{"a":1}\n'},
            "noDuplicateObjectKeys": {"a.json": '{\n  "a": 1,\n  "a": 2\n}\n'},
        },
    ),
    Row(
        "check nix",
        every("a.nix", "{ a = 1; }\n"),
        {
            "not formatted": every("a.nix", "{a=1;}\n"),
            "Unused": every("a.nix", "a: b: a\n"),
            "inherit": every("a.nix", "a: { a = a; }\n"),
            "undefined variable": every("a.nix", "{ a = b; }\n"),
            "absolute path": every("a.nix", "{ a = /etc; }\n"),
            "URL literal": every("a.nix", "{ a = http://a; }\n"),
        },
    ),
    Row(
        "check python",
        {"a.py": '"""A."""\n', "b.pyi": "A: int\n"},
        {
            "+A": {"a.py": '"""A."""\n\nA = (1)\n', "b.pyi": "A: (int)\n"},
            "+import os": every("a.py b.pyi", "import sys\nimport os\n"),
            "unused-import": every("a.py b.pyi", "import os\n"),
        },
    ),
    Row(
        "python/fmt",
        {"a.py": "import os\nimport sys\n"},
        {
            "+import os": {"a.py": "import sys\nimport os\n"},
            "+a = 1": {"no-suffix": f"{PYTHON}a  = 1\n"},
        },
        ("--check",),
    ),
    Row(
        "python/lint",
        {},
        {"unused-import": {"no-suffix": f"{PYTHON}import os\n"}},
    ),
    Row(
        "check yaml",
        every("a.yml b.yaml", YAML)
        | every(".mise/locks/a.yml b/.mise/locks/a.yml", "a:  1\n"),
        {
            "- 1": every("a.yml b.yaml", "---\na: [1]\n"),
            'a: "2"': every("a.yml b.yaml", "---\na: '2'\n"),
            "did not find expected node content": {"a.yml": "a: [\n"},
            "formatting differences": every("a.yml b.yaml", "---\na:  1\n"),
            "key-ordering": every("a.yml b.yaml", "---\nb: 1\na: 1\n"),
            "quoted-strings": every("a.yml b.yaml", '---\na: "b"\n'),
            "truthy": every("a.yml b.yaml", "---\na: yes\n"),
        },
    ),
    Row(
        "check github",
        {STEPS: ACTION.format(run="echo a"), FLOW: SOUND},
        {
            "SC2250": {FLOW: WORKFLOW.format(run=LOOSE)},
            "anonymous-definition": {FLOW: SOUND.replace("name: A\n", "", 1)},
            "template-injection": {STEPS: ACTION.format(run=INJECTED)},
            "zizmor cannot run": {STEPS: "a: [\n"},
        },
    ),
    Row(
        "licensing/lint",
        {"LICENSES/MIT.txt": "MIT\n", "a.py": HEADER},
        {"no license identifier": {"a.py": "A = 1\n"}},
    ),
    Row(
        "check cpp",
        every(f"{CPP} {HEADERS}", "auto main() -> int {\n  return 0;\n}\n")
        | {"compile_commands.json": DATABASE},
        {
            "clang-format": every(
                f"{CPP} {HEADERS}", "auto main() -> int { return 0; }\n"
            ),
            "use-trailing": every(CPP, "int main() {\n  return 0;\n}\n"),
        },
    ),
    Row(
        "check go",
        {
            "a.go": GO,
            "b.go": GO_PATH,
            "b_test.go": GO_PATH_TEST,
            "go.mod": GO_MOD,
            "mise.lock": (MONADOS / "mise.lock").read_text(),
            "mise.toml": GO_MISE,
        },
        {
            "+const A = 1": {"a.go": f"{GO}\n// A is a.\nconst  A = 1\n"},
            "(unused)": {"a.go": f"{GO}\nconst a = 1\n"},
            "-require (": {"go.mod": f"{GO_MOD}\nrequire ()\n"},
            "such constant `Path` already exists": {"c.go": GO_PATHS},
            "GOFLAGS": {"mise.toml": GO_MISE.replace("GOFLAGS", "GOOS_")},
            "activate_aggressive": {"mise.toml": GO_LAX},
        },
    ),
)


class RefusalsTest(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.work = Path(folder.name).resolve()
        nix_config = self.work / "nix.conf"
        nix_config.write_text("lint-url-literals = ignore\n")
        self.environment = {
            name: value
            for name, value in os.environ.items()
            if not name.startswith("GIT_")
        } | {
            **NO_NETWORK,
            "GIT_CONFIG_GLOBAL": "/dev/null",
            "GIT_CONFIG_SYSTEM": "/dev/null",
            "NIX_CONFIG": "lint-absolute-path-literals = ignore",
            "NIX_USER_CONF_FILES": str(nix_config),
            "MISE_TRUSTED_CONFIG_PATHS": f"{SCRIPTS.parents[2]}:{self.work}",
            "XDG_CONFIG_HOME": "/dev/null",
        }

    def run_on(
        self,
        name: str,
        row: Row,
        files: dict[str, str],
        place: tuple[str, str] = (".", "."),
    ) -> tuple[int, str]:
        repo = self.work / f"{name} & co"
        inside, folder = place
        for path, text in (row.good | files).items():
            file = repo / path
            file.parent.mkdir(parents=True, exist_ok=True)
            file.write_text(text.replace("<repo>", str(repo)))
        subprocess.run(
            [str(shutil.which("git")), "init", "--quiet", repo],
            check=True,
            env=self.environment,
        )
        script, *language = row.script.split()
        ended = subprocess.run(
            [SCRIPTS / script, *row.options, *language, folder],
            capture_output=True,
            check=False,
            cwd=repo / inside,
            env=self.environment,
            text=True,
            timeout=300,
        )
        return ended.returncode, ended.stdout + ended.stderr

    def test_each_check_takes_good_files_and_refuses_bad_ones(self) -> None:
        cases = [
            (row, word, files)
            for row in ROWS
            for word, files in {"": {}, **row.bad}.items()
        ]
        with ThreadPoolExecutor(os.cpu_count()) as pool:
            runs = [
                pool.submit(self.run_on, str(at), row, files)
                for at, (row, _, files) in enumerate(cases)
            ]
        for (row, word, files), run in zip(cases, runs, strict=True):
            with self.subTest(row.script, word=word):
                status, said = run.result()
                self.assertEqual(status, ENDS.get(word, 1), said)
                for expected in (word, *(files if status == 1 else ())):
                    self.assertIn(expected, said)

    def test_a_folder_that_says_so_is_left_out_of_each_check(self) -> None:
        attributes = self.work / "git/attributes"
        attributes.parent.mkdir()
        attributes.write_text("* -check\n")
        self.environment |= {
            "GIT_LITERAL_PATHSPECS": "1",
            "XDG_CONFIG_HOME": str(self.work),
        }
        marked = PAPERS | {":papers/.gitattributes": "* -check\n", "b/a": ""}
        cases = (
            (PAPERS | {"b/a": ""}, ("b", "../:papers")),
            (marked, (".", ":papers")),
            (marked, ("b", "../:papers")),
        )
        rows = [
            Row(f"{script.parent.name}/{script.name}", {}, {}, options)
            for name, options in (("fmt", ("--check",)), ("lint", ()))
            for script in SCRIPTS.glob(f"*/{name}")
            if script.parent.name not in {"go", "licensing"}
        ]
        with ThreadPoolExecutor(os.cpu_count()) as pool:
            runs = [
                [
                    pool.submit(self.run_on, f"{at}-{case}", row, *given)
                    for case, given in enumerate(cases)
                ]
                for at, row in enumerate(rows)
            ]
        for row, (read, *left_out) in zip(rows, runs, strict=True):
            with self.subTest(row.script):
                self.assertNotRegex(read.result()[1], NOTHING)
                for run in left_out:
                    status, said = run.result()
                    self.assertRegex(said, NOTHING)
                    self.assertEqual(status, 0, said)

    def test_what_no_check_reads_is_in_no_archive(self) -> None:
        listed = subprocess.run(
            [
                str(shutil.which("git")),
                "ls-files",
                ":(top,attr:-check)",
                ":(top,exclude,attr:export-ignore)",
            ],
            check=True,
            cwd=SCRIPTS,
            env=self.environment,
            stdout=subprocess.PIPE,
            text=True,
        )
        self.assertEqual(listed.stdout, "")

    def test_each_language_has_a_row_or_a_test_of_its_own(self) -> None:
        languages = {
            script.parent.name
            for script in SCRIPTS.glob("*/lint")
            if not (script.parent / "test_check.py").exists()
        }
        rows = {
            row.script.removeprefix("check ").partition("/")[0] for row in ROWS
        }
        self.assertEqual(languages, rows)
