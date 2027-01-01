# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import json
import time
from statistics import median
from typing import TYPE_CHECKING, Any

import history
from history import Measure, Run

if TYPE_CHECKING:
    from collections.abc import Iterable, Mapping, Sequence

    from test_driver.driver import Driver
    from test_driver.machine import QemuMachine

BOOTS = 3
STILL_SECONDS = 12
ASKED_SECONDS = 120
TYPED_SECONDS = 5
SAVED_SECONDS = 6

COLUMNS = {
    "nixos": "Plymouth as NixOS turns it on",
    "monados": "monados, a workstation",
}
ASKED = "Passphrase asked after, median"

INTRODUCTION = """\
# Boot benchmark

Written by `task bench:boot`. A virtual machine with UEFI, whose graphics card
has its driver outside the initrd, as on a real machine. The time goes from the
power on to the question for a passphrase on the screen. No disk is opened: a
real one is asked for once it is found. GRUB is not started: its menu waits for
the 2 seconds set in `modules/boot/loader.nix`.

NixOS leaves Plymouth off. Without it the passphrase is asked in text, with no
wait for a screen: that is not measured here. A server, at home or in the cloud,
has no splash, and its start is not measured either.

"""


def screen(machine: QemuMachine) -> bytes:
    picture = machine.out_dir / "screen.ppm"
    machine.send_monitor_command(f"screendump {picture}")
    return picture.read_bytes()


def typing_shows(machine: QemuMachine) -> bool:
    before = screen(machine)
    machine.send_chars("x")
    time.sleep(TYPED_SECONDS)
    return screen(machine) != before


def asked_after(machine: QemuMachine) -> float:
    machine.start()
    start = changed = time.monotonic()
    shown = b""
    while time.monotonic() - changed < STILL_SECONDS:
        now = time.monotonic()
        if now - start >= ASKED_SECONDS:
            message = f"the screen of {machine.name} never stops changing"
            raise AssertionError(message)
        if (picture := screen(machine)) != shown:
            shown, changed = picture, now
        time.sleep(0.1)
    if not typing_shows(machine):
        message = f"{machine.name} does not ask for the passphrase"
        raise AssertionError(message)
    return changed - start


def boots(machine: QemuMachine) -> list[float]:
    waits = []
    for _ in range(BOOTS):
        waits.append(asked_after(machine))
        machine.crash()
    return waits


def description(machine: QemuMachine) -> dict[str, dict[str, Any]]:
    asked_after(machine)
    machine.send_chars("\n")
    described: dict[str, dict[str, Any]] = json.loads(
        machine.succeed("cat /etc/benchmark.json")
    )
    return described


def row(cells: Iterable[str]) -> str:
    return f"| {' | '.join(cells)} |"


def page(asked: Measure, versions: Mapping[str, str]) -> str:
    tools = ", ".join(f"{tool} {version}" for tool, version in versions.items())
    return INTRODUCTION + "\n".join(
        [
            row(["Measure", *COLUMNS.values()]),
            row(["---"] * (len(COLUMNS) + 1)),
            row(
                [
                    ASKED,
                    *(
                        history.shown(asked.median(column), asked.unit)
                        for column in COLUMNS.values()
                    ),
                ]
            ),
            "",
            f"Samples: {BOOTS} boots.",
            f"Versions: {tools}.",
            "",
        ]
    )


def lost(waits: Mapping[str, Sequence[float]]) -> str:
    saved = median(waits["nixos"]) - median(waits["monados"])
    if saved >= SAVED_SECONDS:
        return ""
    return (
        f"the passphrase is asked {saved:.2f} s earlier,"
        f" not {SAVED_SECONDS}: {waits}"
    )


def main(driver: Driver, machines: Sequence[QemuMachine]) -> None:
    waits = {machine.name: boots(machine) for machine in machines}
    asked = Measure(
        unit="s",
        better="less",
        samples={COLUMNS[name]: found for name, found in waits.items()},
    )
    described = description(machines[-1])
    versions = described["versions"]
    history.record(
        driver.out_dir,
        "boot",
        page(asked, versions),
        Run(
            versions=versions,
            settings={"monados": described["settings"]},
            results={"Boot": {ASKED: asked}},
        ),
    )
    if message := lost(waits):
        raise AssertionError(message)
