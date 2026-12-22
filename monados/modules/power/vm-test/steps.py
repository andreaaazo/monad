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
OUT_OF_TREE = {"nvidia"}
MODULES = (
    "amdgpu",
    "ehci-pci",
    "i2c-designware-pci",
    "i2c-nvidia-gpu",
    "i915",
    "mei-me",
    "nouveau",
    "ohci-pci",
    "radeon",
    "snd-hda-intel",
    "uhci-hcd",
    "xe",
    "xhci-pci",
    "xhci-pci-renesas",
)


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


def devices(machine: QemuMachine, driver: str, expected: str) -> None:
    control = f"/sys/bus/pci/drivers/{driver}/0000:*/power/control"
    machine.wait_until_succeeds(
        f'test "$(sort --unique {control})" = {expected}', timeout=SWITCH
    )


def denylist(machine: QemuMachine) -> None:
    machine.succeed(f"modprobe --all {' '.join(MODULES)}")
    listed = machine.succeed(
        ". /etc/tlp.conf && echo $RUNTIME_PM_DRIVER_DENYLIST"
    ).split()
    drivers = machine.succeed("ls /sys/bus/pci/drivers").split()
    unknown = set(listed) - set(drivers)
    if unknown != OUT_OF_TREE:
        message = f"the kernel lacks {sorted(unknown)}, not {OUT_OF_TREE}"
        raise AssertionError(message)


def main(machine: QemuMachine) -> None:
    machine.wait_for_unit("tlp.service")
    machine.succeed(f"modprobe ahci && grep --quiet --line-regexp 1 {SATA}")
    profile(machine, MAINS)
    links(machine, "performance")
    charger(machine, "off")
    devices(machine, "virtio-pci", "auto")
    machine.wait_until_succeeds(
        f"tlp start | grep 'using profile {BATTERY}'", timeout=SWITCH
    )
    devices(machine, "snd_hda_intel", "on")
    denylist(machine)
    profile(machine, BATTERY)
    links(machine, "default")
    charger(machine, "on")
    devices(machine, "virtio-pci", "on")
    profile(machine, MAINS)
    links(machine, "performance")
    machine.succeed("systemctl is-system-running --wait")
