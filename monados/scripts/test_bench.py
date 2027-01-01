# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import os
import re
import subprocess
import unittest
from pathlib import Path
from tempfile import TemporaryDirectory

HERE = Path(__file__).resolve().parent
SCRIPTS = {
    script.name: script.read_text(encoding="utf-8")
    for script in (HERE / "bench").iterdir()
}
DRIVER = """\
#!/usr/bin/env bash
[[ ${BENCHMARK_COMMIT} == 5127031 ]] || exit 4
if [[ -n ${RUN} ]]; then
  for history in "${3}"/*.jsonl; do
    echo entry >>"${history}"
    echo page >"${history%.jsonl}.md"
    folder=${0%/bin/*}
    echo "${folder##*/benchmark-}" >"${history%.jsonl}.run.json"
    if [[ -n ${SPEED} ]]; then
      echo "${SPEED}" >"${history%.jsonl}.speed"
    fi
  done
fi
exit "${STATUS}"
"""
NIX = """\
#!/usr/bin/env bash
asked=${!#}
module=path:${0%/store/*}/monados
if [[ ${asked} == nixpkgs#* ]]; then
  [[ $* == *" --inputs-from ${module} "* ]] || exit 4
else
  [[ ${asked} == "${module}#benchmark-"* ]] || exit 4
fi
echo "${0%/bin/nix}/${asked##*#}"
"""
GIT = """\
#!/usr/bin/env bash
[[ ${1} == -C && ${2} == "${0%/store/*}/monados" ]] && echo 5127031
"""


class KeepingTheRun(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.work = Path(folder.name).resolve()
        (self.work / "tmp").mkdir()
        self.write("kvm", "")
        self.write("store/bin/git", GIT)
        self.write("store/bin/nix", NIX)
        self.write("store/nix^out/bin/nix", NIX)
        self.write("monados/docs/benchmarks/page.md", "")
        self.write("monados/flake.lock", "")
        scripts = {
            name: (HERE / name).read_text(encoding="utf-8")
            for name in ("frame.bash", "measure", "pinned.bash")
        }
        for name, text in SCRIPTS.items():
            self.write(f"monados/benchmarks/results/{name}.jsonl", f"{name}\n")
            self.write(
                f"store/nix^out/benchmark-{name}/bin/nixos-test-driver", DRIVER
            )
            scripts[f"bench/{name}"] = text
        for name, text in scripts.items():
            self.write(
                f"monados/scripts/{name}",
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
        speed: str = "",
    ) -> tuple[int, str]:
        done = subprocess.run(
            [self.work / "monados/scripts/bench" / name, *options],
            check=False,
            cwd=self.work / "kept",
            env=os.environ
            | {
                "PATH": f"{self.work}/store/bin:{os.environ['PATH']}",
                "RUN": run,
                "SPEED": speed,
                "STATUS": str(status),
                "TMPDIR": str(self.work / "tmp"),
            },
            stderr=subprocess.PIPE,
            text=True,
        )
        self.assertEqual(list((self.work / "tmp").iterdir()), [])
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
                (
                    1,
                    "run.json.red",
                    "",
                    f"^page\n.* the {name} benchmark failed\n$",
                ),
                (0, "run.json", "entry\n", "^$"),
            ):
                with self.subTest(name, status=status):
                    self.write("kept/run.json", "old")
                    self.write("kept/run.json.red", "old")
                    found, said = self.bench(
                        name, "--run", "run.json", status=status, run="run"
                    )
                    self.assertEqual(found, status)
                    self.assertEqual(self.kept(), {kept: name})
                    self.assertEqual(
                        results.read_text("utf-8"), f"{name}\n{history}"
                    )
                    self.assertRegex(said, shown)

    def test_whether_a_run_judged_its_speed_is_said_beside_it(self) -> None:
        for speed, files in (
            ("judged", {"run.json.speed": "judged"}),
            ("", {}),
        ):
            with self.subTest(speed=speed):
                self.write("kept/run.json.speed", "old")
                self.bench(
                    "disks-server",
                    "--run",
                    "run.json",
                    status=0,
                    run="run",
                    speed=speed,
                )
                self.assertEqual(
                    self.kept(), {"run.json": "disks-server", **files}
                )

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
                    found, _ = self.bench(name, status=status, run="run")
                    self.assertEqual(found, status)
                    self.assertEqual(self.kept(), {})

    def test_a_benchmark_that_nix_cannot_build_is_named(self) -> None:
        (self.work / "kept").mkdir()
        self.write("store/nix^out/bin/nix", "#!/usr/bin/env bash\nexit 3\n")
        found, said = self.bench("audio", status=0, run="run")
        self.assertEqual(found, 70)
        self.assertIn("nix cannot build the audio benchmark", said)

    def test_a_benchmark_starts_only_with_kvm(self) -> None:
        (self.work / "kept").mkdir()
        (self.work / "kvm").unlink()
        for name in ("store/bin/nix", "store/nix^out/bin/nix"):
            self.write(name, "#!/usr/bin/env bash\nexit 1\n")
        found, said = self.bench("audio", status=0, run="run")
        self.assertEqual(found, 69)
        self.assertIn("KVM is off", said)

    def test_the_help_says_what_each_benchmark_measures(self) -> None:
        help_text = subprocess.run(
            [HERE / "measure", "--help"],
            check=True,
            stdout=subprocess.PIPE,
            text=True,
        ).stdout
        named = re.findall(r"^  ([a-z][a-z-]*)  ", help_text, re.MULTILINE)
        self.assertEqual(named, sorted(SCRIPTS))

    def test_a_call_that_names_no_benchmark_of_ours_stops(self) -> None:
        (self.work / "kept").mkdir()
        for expected, names in (
            (64, ()),
            (64, ("audio", "boot")),
            (78, ("nothing",)),
        ):
            with self.subTest(names):
                found, _ = self.bench("../measure", *names, status=0, run="run")
                self.assertEqual(found, expected)


if __name__ == "__main__":
    unittest.main()
