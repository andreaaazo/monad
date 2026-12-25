# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import os
import shutil
import subprocess
import unittest
from pathlib import Path
from tempfile import TemporaryDirectory

SCRIPT = Path(__file__).resolve().parent / "test"
PINS = Path(__file__).resolve().parents[3] / "monad-yamlfmt"
GO = """package {name}

import "testing"

func TestTrial(t *testing.T) {{ {body} }}
"""


class GoTest(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.module = Path(folder.name).resolve() / "module"
        self.module.mkdir()
        for name in ("mise.lock", "mise.toml"):
            shutil.copy(PINS / name, self.module)
        (self.module / "go.mod").write_text("module trial\n\ngo 1.27\n")
        self.environment = os.environ | {
            "MISE_TRUSTED_CONFIG_PATHS": f"{PINS}:{folder.name}"
        }
        self.write("trial")
        self.write("nested/deep")

    def write(self, package: str, body: str = "") -> None:
        folder = self.module / package if package != "trial" else self.module
        folder.mkdir(parents=True, exist_ok=True)
        (folder / "trial_test.go").write_text(
            GO.format(name=folder.name, body=body)
        )

    def ends(self, status: int) -> str:
        ended = subprocess.run(
            [SCRIPT, self.module],
            capture_output=True,
            check=False,
            env=self.environment,
            text=True,
        )
        self.assertEqual(ended.returncode, status, ended.stdout + ended.stderr)
        return ended.stdout + ended.stderr

    def test_it_runs_every_package_and_never_from_the_cache(self) -> None:
        for _ in range(2):
            said = self.ends(0)
            self.assertRegex(said, r"ok\s+trial\s")
            self.assertRegex(said, r"ok\s+trial/nested/deep\s")
            self.assertNotIn("(cached)", said)

    def test_a_nested_red_is_red_and_says_its_order(self) -> None:
        self.write("nested/deep", 't.Fatal("red")')
        said = self.ends(1)
        self.assertRegex(said, r"FAIL\s+trial/nested/deep\s")
        self.assertRegex(said, r"-test\.shuffle \d+")

    def test_a_folder_that_is_no_module_is_refused(self) -> None:
        (self.module / "go.mod").unlink()
        self.assertIn("must be the root of a Go module", self.ends(64))


if __name__ == "__main__":
    unittest.main()
