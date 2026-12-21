# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import datetime as dt
from typing import TYPE_CHECKING

if TYPE_CHECKING:
    from test_driver.machine import QemuMachine

SATA = "/sys/module/ahci/parameters/mobile_lpm_policy"
CHARGER = "/sys/module/test_power/parameters/ac_online"
ASPM = "/sys/module/pcie_aspm/parameters/policy"
MAINS = "performance/AC"
BATTERY = "power-saver/SAV"
SWITCH = dt.timedelta(seconds=30)


def profile(machine: QemuMachine, expected: str) -> None:
    machine.wait_until_succeeds(
        f"tlp-stat --mode | grep --quiet '^{expected}'", timeout=SWITCH
    )


def links(machine: QemuMachine, expected: str) -> None:
    machine.wait_until_succeeds(
        f"grep --quiet --fixed-strings '[{expected}]' {ASPM}", timeout=SWITCH
    )


def charger(machine: QemuMachine, state: str) -> None:
    machine.succeed(f"echo {state} > {CHARGER}")


def main(machine: QemuMachine) -> None:
    machine.wait_for_unit("tlp.service")
    machine.succeed(f"modprobe ahci && grep --quiet --line-regexp 1 {SATA}")
    profile(machine, MAINS)
    links(machine, "performance")
    charger(machine, "off")
    profile(machine, BATTERY)
    links(machine, "default")
    charger(machine, "on")
    profile(machine, MAINS)
    links(machine, "performance")
    machine.succeed("systemctl is-system-running --wait")
