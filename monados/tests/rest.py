# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import shlex
import time
from typing import TYPE_CHECKING

if TYPE_CHECKING:
    from collections.abc import Callable

LEAST = 2048
LIMIT = 277
SETTLES = 180
SPARE = 20
PAGE = 4
LISTED = 5
PARTS = ("AnonPages", "Shmem", "Slab", "PageTables", "KernelStack", "Percpu")
WRITTEN = "/run/at-rest"
PROGRAMS = "programs:"
MEMORY = "cat /proc/meminfo; grep '^ *count:' /proc/zoneinfo"
READ = f"{MEMORY}; echo {PROGRAMS}; ps -e -o pss=,comm="
LEAVES = (
    "systemd-run --quiet --unit=at-rest --setenv=PATH"
    f" --property=StandardOutput=file:{WRITTEN}"
    f" sh -c {shlex.quote(f'sleep {SETTLES}; {READ}')}"
)


def fields(said: str) -> list[tuple[str, int]]:
    lines = said.partition(PROGRAMS)[0].splitlines()
    return [
        (name.removesuffix(":"), int(value))
        for name, value, *_ in map(str.split, lines)
    ]


def in_use(said: str) -> float:
    kibibytes = dict(fields(said))
    spare = PAGE * sum(value for name, value in fields(said) if name == "count")
    return (kibibytes["MemTotal"] - kibibytes["MemAvailable"] - spare) / 1024


def parts(said: str) -> str:
    kibibytes = dict(fields(said))
    return ", ".join(f"{name} {kibibytes[name] / 1024:.0f}" for name in PARTS)


def largest(said: str) -> str:
    each = said.partition(f"{PROGRAMS}\n")[2].splitlines()
    held = [
        (int(pss), name)
        for pss, name in (line.split(maxsplit=1) for line in each)
    ]
    return ", ".join(
        f"{name} {pss / 1024:.0f}"
        for pss, name in sorted(held, reverse=True)[:LISTED]
    )


def past(said: str, log: Callable[[str], None]) -> list[str]:
    if not largest(said):
        return [f"nobody read the memory at rest: {said!r}"]
    used = in_use(said)
    told = (
        f"at rest {used:.1f} MiB of memory are in use, {LIMIT} at most."
        f" In MiB, by kind: {parts(said)}; the largest programs:"
        f" {largest(said)}."
    )
    log(told)
    if used <= LIMIT:
        return []
    wrong = (
        f"{told} Take away what nobody needs, or write the new limit in"
        " tests/rest.py"
    )
    return [wrong]


def rests(
    read: Callable[[str, str], str], log: Callable[[str], None], root: str
) -> list[str]:
    read("leave-it-alone", f"{root} {LEAVES}")
    time.sleep(SETTLES + SPARE)
    return past(read("memory-at-rest", f"cat {WRITTEN}"), log)
