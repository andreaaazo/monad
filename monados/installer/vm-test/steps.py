# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import datetime as dt
import shutil
import time
from contextlib import suppress
from pathlib import Path
from tempfile import TemporaryDirectory
from typing import TYPE_CHECKING

if TYPE_CHECKING:
    from collections.abc import Callable

    from test_driver.machine import QemuMachine

GIB = 1 << 30
DISKS = ("main", "bulk")
HOST = "trial"
PERSON = "alice"
SERIAL_LOGIN = "io.systemd.credential:getty.ttys.serial=ttyS0"
TYPED = "nixos"
WWN = "0x5254000000000002"

BOOT = dt.timedelta(minutes=5)
BUILD = dt.timedelta(minutes=15)
QUESTION = dt.timedelta(minutes=2)

ROLE = r"role\.workstation"
ANSWERS = (
    ("Exactly one", "2"),
    (rf"{ROLE}\.audio", "1"),
    (rf"{ROLE}\.bluetooth", "1"),
    (rf"{ROLE}\.desktop", "1"),
    (rf"{ROLE}\.disks\.main\.device", "2"),
    (rf"{ROLE}\.disks\.main\.holds", "1 4"),
    (rf"{ROLE}\.disks\.bulk", "y"),
    (rf"{ROLE}\.disks\.bulk\.device", "1"),
    (rf"{ROLE}\.disks\.bulk\.holds", "2"),
    (rf"{ROLE}\.hibernation", "y"),
    (rf"{ROLE}\.keyboardLayout", "zz\nch"),
    (rf"{ROLE}\.user", PERSON),
    (rf"{ROLE}\.wifi", "2"),
    ("timeZone", "Europe/Zurigo\nEurope/Zurich"),
)

KEY = (
    'test "$(age-keygen -y /mnt/persist/keys/age.txt)" = "$(cat "$(nix eval'
    f" --raw path:/mnt/persist/monad/monados#nixosConfigurations.{HOST}"
    '.config.monad.host.recipient)")"'
    " && stat --format '%U %a' /mnt/persist/keys/age.txt /mnt/persist/keys"
    " | paste --serial --delimiters ' '"
)

CHECKS = {
    "state": "systemctl is-system-running --wait",
    "failed": "systemctl --failed --quiet --plain | wc -l",
    "host": "hostname",
    "repository": "stat --format '%U %a' /persist/monad",
    "revision": "git -C /persist/monad config get monad.revision",
    "system": "grep --count workstation /persist/monad/monados/hosts/*/host.nix"
    " | grep trial",
    "log": "stat --format '%U %a' /persist/installer.log",
    "bound": "test /var/log -ef /persist/var/log && echo bound",
    "bulk": "findmnt --noheadings --output FSTYPE /persist/bulk/data",
}


def command(folder: Path, paths: dict[str, str]) -> str:
    firmware = paths["firmware"]
    variables = folder / "variables.fd"
    shutil.copyfile(f"{firmware}/OVMF_VARS.fd", variables)
    variables.chmod(0o600)
    for name in DISKS:
        with (folder / name).open("wb") as disk:
            disk.truncate(64 * GIB)

    flash = "if=pflash,format=raw,unit"
    medium = "if=none,format=raw,readonly=on"
    return " ".join(
        (
            paths["emulator"],
            "-machine q35,accel=kvm -cpu host -smp 4 -m 4096 -nic none",
            f"-drive {flash}=0,readonly=on,file={firmware}/OVMF_CODE.fd",
            f"-drive {flash}=1,file={variables}",
            f"-drive if=none,id=main,format=raw,file={folder}/main",
            f"-drive if=none,id=bulk,format=raw,file={folder}/bulk",
            f"-drive {medium},id=iso,file={paths['iso']}",
            "-device nvme,id=nvme,serial=main,bootindex=0",
            "-device nvme-ns,bus=nvme,drive=main",
            f"-drive {medium},id=hosts,file={paths['hosts']}",
            "-device ide-cd,drive=hosts,bus=ide.1",
            f"-device ide-hd,drive=bulk,rotation_rate=7200,bus=ide.0,wwn={WWN}",
            "-device qemu-xhci -device usb-storage,drive=iso,bootindex=1",
            f"-smbios type=11,value={SERIAL_LOGIN}",
        )
    )


def answer(
    machine: QemuMachine,
    question: str,
    text: str,
    timeout: dt.timedelta = QUESTION,
) -> None:
    machine.wait_for_console_text(question, timeout)
    time.sleep(1)
    machine.send_console(f"{text}\n")


def prepare(machine: QemuMachine) -> None:
    answer(machine, "Welcome to NixOS", f"installer install {HOST}", BOOT)
    for question, text in ANSWERS:
        first, *others = text.split("\n")
        answer(machine, question, first)
        for other in others:
            answer(machine, "there is nothing with this name", other)
    answer(machine, "will be lost", "no", BUILD)
    machine.wait_for_console_text("no disk was touched", QUESTION)


def build_others(machine: QemuMachine) -> None:
    machine.send_console(
        "(set -o errexit; cd /root/monad/monados;"
        " mount --mkdir --types erofs /dev/sr0 /run/hosts;"
        " cp --recursive /run/hosts/. hosts;"
        " for host in $(ls /run/hosts); do"
        " nix build --no-link"
        " path:.#nixosConfigurations.$host.config.system.build."
        "{toplevel,diskoScript};"
        ' rm --recursive hosts/$host; done; echo others: "built")\n'
    )
    machine.wait_for_console_text("others: built", BUILD)


def format_disks(machine: QemuMachine) -> None:
    machine.send_console(f"installer install {HOST}\n")
    machine.wait_for_console_text("the same hardware as before", QUESTION)
    machine.wait_for_console_text("is complete, and right", QUESTION)
    answer(machine, "will be lost", "erase", BUILD)
    answer(machine, f"Password of {PERSON}", TYPED)
    time.sleep(1)
    machine.send_console(f"{TYPED}\n")
    for _ in DISKS:
        answer(machine, "attempts=0", TYPED)
        answer(machine, "Enter password for", TYPED)
        answer(machine, "recovery key enrolled", "", BUILD)


def interrupt(machine: QemuMachine) -> None:
    format_disks(machine)
    machine.wait_for_console_text("copying path", BUILD)
    machine.send_console("\x03")
    machine.wait_for_console_text(
        f"installer: install {HOST}: install the system", QUESTION
    )


def install(machine: QemuMachine) -> None:
    format_disks(machine)
    answer(machine, "Done", f'echo "key=[$({KEY})]"', BUILD)
    answer(machine, r"key=\[root 400 root 700\]", "reboot", BUILD)


def unlock(machine: QemuMachine) -> None:
    for _ in range(60):
        machine.send_chars(f"{TYPED}\n")
        with suppress(AssertionError):
            machine.wait_for_console_text(
                "Welcome to NixOS", dt.timedelta(seconds=5)
            )
            return
    message = "the installed system does not start"
    raise AssertionError(message)


def check(machine: QemuMachine, revision: str) -> None:
    time.sleep(2)
    for text in (PERSON, TYPED):
        machine.send_console(f"{text}\n")
        time.sleep(3)
    expected = {
        "state": "running",
        "failed": "0",
        "host": HOST,
        "repository": f"{PERSON} 700",
        "revision": revision,
        "system": f"/persist/monad/monados/hosts/{HOST}/host.nix:1",
        "log": "root 600",
        "bound": "bound",
        "bulk": "btrfs",
    }
    for name, run in CHECKS.items():
        machine.send_console(f'echo "{name}=[$({run})]"\n')
        machine.wait_for_console_text(rf"{name}=\[{expected[name]}\]", BOOT)


def main(
    create_machine: Callable[[str], QemuMachine],
    paths: dict[str, str],
    revision: str,
) -> None:
    with TemporaryDirectory() as folder:
        machine = create_machine(command(Path(folder), paths))
        try:
            machine.start(allow_reboot=True)
            prepare(machine)
            build_others(machine)
            interrupt(machine)
            install(machine)
            unlock(machine)
            check(machine, revision)
        finally:
            machine.crash()
