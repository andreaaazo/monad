# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import datetime as dt
from typing import TYPE_CHECKING

if TYPE_CHECKING:
    from test_driver.machine import QemuMachine

CHARGER = "/sys/module/test_power/parameters/ac_online"
MAINS = "performance/AC"
BATTERY = "power-saver/SAV"
SWITCH = dt.timedelta(seconds=30)


def profile(machine: QemuMachine, expected: str) -> None:
    machine.wait_until_succeeds(
        f"tlp-stat --mode | grep --quiet '^{expected}'", timeout=SWITCH
    )


def charger(machine: QemuMachine, state: str) -> None:
    machine.succeed(f"echo {state} > {CHARGER}")


def main(machine: QemuMachine) -> None:
    machine.wait_for_unit("tlp.service")
    profile(machine, MAINS)
    charger(machine, "off")
    profile(machine, BATTERY)
    charger(machine, "on")
    profile(machine, MAINS)
    machine.succeed("systemctl is-system-running --wait")
