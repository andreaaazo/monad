# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import os
import subprocess
import unittest
from pathlib import Path
from tempfile import TemporaryDirectory

SCRIPTS = {
    script.name: script.read_text(encoding="utf-8")
    for script in (Path(__file__).resolve().parent / "bench").iterdir()
}
DRIVER = """\
#!/usr/bin/env bash
if [[ -n ${RUN} ]]; then
  for history in "${3}"/*.jsonl; do
    echo entry >>"${history}"
    echo page >"${history%.jsonl}.md"
    echo "${RUN}" >"${history%.jsonl}.run.json"
    if [[ -n ${UNJUDGED} ]]; then
      echo "${UNJUDGED}" >"${history%.jsonl}.not-judged"
    fi
  done
fi
exit "${STATUS}"
"""


class KeepingTheRun(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.work = Path(folder.name).resolve()
        store = self.work / "store"
        self.write("kvm", "")
        self.write("store/bin/git", "#!/usr/bin/env bash\necho 5127031\n")
        self.write("store/bin/nix", f"#!/usr/bin/env bash\necho '{store}'\n")
        self.write("store/bin/nixos-test-driver", DRIVER)
        self.write("monados/docs/benchmarks/page.md", "")
        self.write("monados/flake.lock", "")
        for name, text in SCRIPTS.items():
            self.write(f"monados/benchmarks/results/{name}.jsonl", "")
            self.write(
                f"monados/scripts/bench/{name}",
                text.replace("/dev/kvm", f"{self.work}/kvm"),
            )

    def write(self, name: str, text: str) -> None:
        file = self.work / name
        file.parent.mkdir(parents=True, exist_ok=True)
        file.write_text(text, encoding="utf-8")
        file.chmod(0o755)

    def bench(
        self,
        name: str,
        *options: str,
        status: int,
        run: str,
        unjudged: str = "",
    ) -> tuple[int, str]:
        done = subprocess.run(
            [self.work / "monados/scripts/bench" / name, *options],
            check=False,
            cwd=self.work / "kept",
            env=os.environ
            | {
                "PATH": f"{self.work}/store/bin:{os.environ['PATH']}",
                "RUN": run,
                "STATUS": str(status),
                "TMPDIR": str(self.work),
                "UNJUDGED": unjudged,
            },
            stderr=subprocess.PIPE,
            text=True,
        )
        return done.returncode, done.stderr

    def kept(self) -> dict[str, str]:
        return {
            file.name: file.read_text(encoding="utf-8").strip()
            for file in (self.work / "kept").iterdir()
        }

    def test_only_the_last_run_is_kept_a_red_one_under_its_own_name(
        self,
    ) -> None:
        for name in SCRIPTS:
            results = self.work / f"monados/benchmarks/results/{name}.jsonl"
            for status, kept, history, shown in (
                (1, "run.json.red", "", "page\n"),
                (0, "run.json", "entry\n", ""),
            ):
                with self.subTest(name, status=status):
                    self.write("kept/run.json", "old")
                    self.write("kept/run.json.red", "old")
                    found, said = self.bench(
                        name, "--run", "run.json", status=status, run=name
                    )
                    self.assertEqual(found, status)
                    self.assertEqual(self.kept(), {kept: name})
                    self.assertEqual(results.read_text("utf-8"), history)
                    self.assertTrue(said.startswith(shown), said)

    def test_a_run_that_judged_no_speed_says_so_beside_it(self) -> None:
        for unjudged, files in (
            ("too few runs", {"run.json.not-judged": "too few runs"}),
            ("", {}),
        ):
            with self.subTest(unjudged=unjudged):
                self.write("kept/run.json.not-judged", "old")
                self.bench(
                    "disks-server",
                    "--run",
                    "run.json",
                    status=0,
                    run="run",
                    unjudged=unjudged,
                )
                self.assertEqual(self.kept(), {"run.json": "run", **files})

    def test_a_run_that_stops_before_its_last_measure_keeps_none(self) -> None:
        for name in SCRIPTS:
            with self.subTest(name):
                self.write("kept/run.json", "old")
                self.write("kept/run.json.red", "old")
                found, said = self.bench(
                    name, "--run", "run.json", status=1, run=""
                )
                self.assertEqual(found, 1)
                self.assertIn(f"the {name} benchmark stopped before", said)
                self.assertEqual(self.kept(), {})

    def test_a_run_that_nobody_asked_for_is_not_kept(self) -> None:
        (self.work / "kept").mkdir()
        for name in SCRIPTS:
            for status in (0, 1):
                with self.subTest(name, status=status):
                    found, _ = self.bench(name, status=status, run=name)
                    self.assertEqual(found, status)
                    self.assertEqual(self.kept(), {})


if __name__ == "__main__":
    unittest.main()
