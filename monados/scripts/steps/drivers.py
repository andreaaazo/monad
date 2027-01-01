# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

"""Checks the types of each driver, with its script, and no machine."""

import re
import shutil
import subprocess  # ruff: ignore[S404] # ty is a program.
import sys
from pathlib import Path
from tempfile import TemporaryDirectory

GIVEN = re.compile(r"/python\.nix \{ \} \[\s*(\.[^]]*)\]")
NEAR = re.compile(r"(?<![\w/.])(\.{1,2}/[\w./-]+\.nix)\b")
PASTED = re.compile(r"\breadFile (\S+\.py)\b")


def given(test: Path, seen: set[Path]) -> set[Path]:
    if test in seen or not test.is_file():
        return set()
    seen.add(test)
    text = test.read_text(encoding="utf-8")
    near = [(test.parent / name).resolve() for name in NEAR.findall(text)]
    return {
        (test.parent / name).resolve()
        for files in GIVEN.findall(text)
        for name in files.split()
    }.union(*(given(file, seen) for file in near))


def given_to_all(module: Path, test: Path) -> set[Path]:
    name = f"../{test.relative_to(module)}"
    makers = [
        (maker, text)
        for maker in module.glob("flake-modules/*.nix")
        if name in (text := maker.read_text(encoding="utf-8"))
    ]
    return {
        (maker.parent / file).resolve()
        for maker, text in makers
        for files in GIVEN.findall(text)
        for file in files.split()
    }


def wrong(ty: str, driver: str, scripts: list[Path], files: set[Path]) -> str:
    beside = {script.parent for script in scripts}
    with TemporaryDirectory() as folder:
        for file in sorted(files, key=lambda it: it.parent in beside):
            shutil.copyfile(file, Path(folder, file.name))
        for script in scripts:
            shutil.copyfile(script, Path(folder, f"script-{script.name}"))
        done = subprocess.run(  # ruff: ignore[S603] # The script beside gives ty.
            (ty, "check", "--extra-search-path", driver, "."),
            capture_output=True,
            check=False,
            cwd=folder,
            text=True,
        )
    return f"{done.stdout}{done.stderr}" if done.returncode else ""


def drivers(module: Path) -> dict[Path, list[Path]]:
    found = {
        test: PASTED.findall(test.read_text(encoding="utf-8"))
        for test in sorted(module.glob("**/*.nix"))
    }
    return {
        test: [(test.parent / name).resolve() for name in pasted]
        for test, pasted in found.items()
        if pasted
    }


def check(ty: str, driver: str, module: Path) -> dict[str, str]:
    told = {
        str(test.relative_to(module)): wrong(
            ty, driver, scripts, given(test, set()) | given_to_all(module, test)
        )
        for test, scripts in drivers(module).items()
    }
    return {name: said for name, said in told.items() if said}


if __name__ == "__main__":
    ty, driver, module = sys.argv[1:]
    found = check(ty, driver, Path(module).resolve())
    for name, said in found.items():
        sys.stderr.write(f"check: error: the driver of {name}:\n{said}\n")
    sys.exit(bool(found))
