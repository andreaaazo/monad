# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import json
import time
from dataclasses import dataclass
from typing import TYPE_CHECKING, Literal

import history
from history import Measure, Run

if TYPE_CHECKING:
    from collections.abc import Callable, Iterable, Mapping, Sequence

    from test_driver.driver import Driver
    from test_driver.machine import BaseMachine

SOUNDS = 10
SILENCE_SECONDS = 8
STILL_SECONDS = 30
BUSY_SECONDS = 30
BUSY_PROGRAMS = 16
ASLEEP_WAKEUPS = 1
BUSY_MICROSECONDS = 20

COLUMNS = {"nixos": "PipeWire alone", "saving": "`saving`", "fast": "`fast`"}

CARD_WAIT = "Wait for the card after a silence, median"

CARD = "/proc/asound/card0/pcm0p/sub0/status"
SERVER = "pipewire|pipewire-pulse|wireplumber"
PERSON = (
    "setpriv --reuid=alice --regid=users --init-groups "
    "env XDG_RUNTIME_DIR=/run/user/1000 "
)
PLAY = (
    f"{PERSON}"
    "pacat --raw --format=s16le --rate=48000 --channels=2 /tmp/{sound} "
    "</dev/null >/dev/null 2>&1 &"
)

INTRODUCTION = """\
# Audio benchmark

Written by `task bench:audio`. A simulated sound card (`intel-hda` of QEMU) in a
virtual machine with two processors: the waits are those of PipeWire and of the
kernel. The pop of a real card that wakes up, and its battery, are not measured.
The wait for the card holds the start of the program that plays too, which
`fast` pays as well: there the card is awake, and nothing is measured.

"PipeWire alone" is NixOS with PipeWire turned on and no desktop: with Hyprland,
GNOME or COSMIC it gives PipeWire the same priority as monados. For a busy
processor `saving` and `fast` have the same setting: a difference between the
two is chance.

"""


@dataclass(frozen=True, kw_only=True)
class Result:
    ready: bool
    waits: list[float]
    wakeups: float
    busy_wait: float


def card_wait(machine: BaseMachine) -> float:
    if "RUNNING" in machine.succeed(f"cat {CARD}"):
        return 0
    start, trigger = machine.succeed(
        "awk '/^now at/ {print $3 / 1e6}' /proc/timer_list;"
        f"{PLAY.format(sound='short')}"
        f"until grep -q RUNNING {CARD}; do sleep 0.01; done;"
        f"awk '/^trigger_time/ {{print $2 * 1000}}' {CARD}"
    ).split()
    return float(trigger) - float(start)


def wakeups(machine: BaseMachine) -> int:
    threads = machine.succeed(
        f"for process in $(pgrep --exact '{SERVER}'); "
        "do cat /proc/$process/task/*/schedstat; done"
    )
    return sum(int(thread.split()[2]) for thread in threads.splitlines())


def wakeups_in_silence(machine: BaseMachine) -> float:
    time.sleep(SILENCE_SECONDS)
    before = wakeups(machine)
    time.sleep(STILL_SECONDS)
    return (wakeups(machine) - before) / STILL_SECONDS


def waited_and_turns(machine: BaseMachine) -> tuple[int, int]:
    threads = [
        thread.split()
        for thread in machine.succeed("cat $(cat /tmp/loops)").splitlines()
    ]
    waited = sum(int(nanoseconds) for _, nanoseconds, _ in threads)
    return waited, sum(int(turns) for _, _, turns in threads)


def wait_when_busy(machine: BaseMachine) -> float:
    machine.succeed(
        "systemd-run --quiet --unit=busy "
        f"$(type -P stress-ng) --cpu {BUSY_PROGRAMS} --quiet",
        PLAY.format(sound="long"),
    )
    time.sleep(SILENCE_SECONDS)
    machine.succeed(
        f"for process in $(pgrep --exact '{SERVER}'); do "
        "grep --files-with-matches data-loop /proc/$process/task/*/comm; done "
        "| sed 's/comm$/schedstat/' > /tmp/loops"
    )
    waited_before, turns_before = waited_and_turns(machine)
    time.sleep(BUSY_SECONDS)
    waited, turns = waited_and_turns(machine)
    machine.succeed("systemctl is-active busy", "systemctl stop busy")
    return (waited - waited_before) / (turns - turns_before) / 1000


def measure(machine: BaseMachine) -> Result:
    machine.wait_for_unit("multi-user.target")
    machine.wait_until_succeeds("test -S /run/user/1000/pulse/native")
    time.sleep(SILENCE_SECONDS)
    ready, _ = machine.execute("pgrep --exact pipewire")
    machine.succeed(
        "head --bytes=192000 /dev/zero > /tmp/short",
        "head --bytes=12M /dev/zero > /tmp/long",
        "chmod a+r /tmp/short /tmp/long",
    )
    machine.wait_until_succeeds(
        f"{PERSON}pactl list short sinks | grep --quiet alsa_output"
    )
    card_wait(machine)
    waits = []
    for _ in range(SOUNDS):
        time.sleep(SILENCE_SECONDS)
        waits.append(card_wait(machine))
    return Result(
        ready=ready == 0,
        waits=waits,
        wakeups=wakeups_in_silence(machine),
        busy_wait=wait_when_busy(machine),
    )


def measures_of(measured: Mapping[str, Result]) -> dict[str, Measure]:
    def measure(
        unit: str,
        better: Literal["less", "more"],
        samples: Callable[[Result], list[float]],
        *,
        least: float = 0,
        fixed: bool = True,
    ) -> Measure:
        return Measure(
            unit=unit,
            better=better,
            fixed=fixed,
            least=least,
            samples={
                COLUMNS[name]: samples(result)
                for name, result in measured.items()
            },
        )

    return {
        "Sound server ready at the login": measure(
            "", "more", lambda r: [r.ready]
        ),
        CARD_WAIT: measure("ms", "less", lambda r: r.waits, fixed=False),
        "Wakeups of the sound programs in silence": measure(
            "per second", "less", lambda r: [r.wakeups], least=ASLEEP_WAKEUPS
        ),
        "Wait for a busy processor, mean": measure(
            "\N{MICRO SIGN}s", "less", lambda r: [r.busy_wait], fixed=False
        ),
    }


def cell(label: str, measure: Measure, column: str) -> str:
    if label == CARD_WAIT and not measure.median(column):
        return "awake"
    return history.shown(measure.median(column), measure.unit)


def row(cells: Iterable[str]) -> str:
    return f"| {' | '.join(cells)} |"


def page(measures: Mapping[str, Measure], versions: Mapping[str, str]) -> str:
    samples = (
        f"1 login, {SOUNDS} sounds, {STILL_SECONDS} s of silence, "
        f"{BUSY_SECONDS} s with {BUSY_PROGRAMS} busy programs"
    )
    tools = ", ".join(f"{tool} {version}" for tool, version in versions.items())
    return INTRODUCTION + "\n".join(
        [
            row(["Measure", *COLUMNS.values()]),
            row(["---"] * (len(COLUMNS) + 1)),
            *(
                row(
                    [
                        label,
                        *(
                            cell(label, measure, column)
                            for column in COLUMNS.values()
                        ),
                    ]
                )
                for label, measure in measures.items()
            ),
            "",
            f"Samples: {samples}.",
            f"Versions: {tools}.",
            "",
        ]
    )


def lost_effects(results: Mapping[str, Result]) -> list[str]:
    saving, fast = results["saving"], results["fast"]
    lost = []
    if (wait := results["nixos"].busy_wait) < BUSY_MICROSECONDS:
        lost.append(
            f"the sound of NixOS waits {wait:g} \N{MICRO SIGN}s for a busy"
            f" processor, at least {BUSY_MICROSECONDS}: nothing kept it busy,"
            " or NixOS has our priority now"
        )
    lost += [
        f"{name} no longer starts the sound server at the login"
        for name in ("saving", "fast")
        if not results[name].ready
    ]
    lost += [
        f"the sound of {name} no longer goes before the other programs"
        for name in ("saving", "fast")
        if results[name].busy_wait >= BUSY_MICROSECONDS
    ]
    if min(saving.waits) == 0 or saving.wakeups >= ASLEEP_WAKEUPS:
        lost.append("saving no longer lets the card sleep")
    if max(fast.waits) > 0:
        lost.append("fast no longer keeps the card awake")
    return lost


def main(driver: Driver, machines: Sequence[BaseMachine]) -> None:
    measured = {}
    described = {}
    for machine in machines:
        machine.start()
        measured[machine.name] = measure(machine)
        described[machine.name] = json.loads(
            machine.succeed("cat /etc/benchmark.json")
        )
        machine.shutdown()
    versions = described["fast"]["versions"]
    measures = measures_of(measured)
    history.record(
        driver.out_dir,
        "audio",
        page(measures, versions),
        Run(
            versions=versions,
            settings={
                name: described[name]["settings"] for name in ("saving", "fast")
            },
            results={"Sound": measures},
        ),
    )
    if lost := lost_effects(measured):
        raise AssertionError("; ".join(lost))
