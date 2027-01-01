# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import re
import subprocess  # ruff: ignore[S404]  # virt-fw-vars is a program.
import time
from pathlib import Path
from tempfile import TemporaryDirectory
from typing import TYPE_CHECKING

from keyboard import TRACED
from steps import (
    ANSWERS,
    BOOT,
    BUILD,
    CHECKS,
    DONE,
    ENDED,
    FOLDER,
    HOST,
    OPENS_THE_DISK,
    PERSON,
    QUESTION,
    SERIAL_LOGIN,
    TYPED,
    UPDATES,
    answer,
    differ,
    erase,
    expect,
    follow,
    give_passphrase,
    give_password,
    hear,
    interview,
    launch,
    log_in,
    read_value,
    reply,
    stops,
)

if TYPE_CHECKING:
    from collections.abc import Callable

    from test_driver.machine import QemuMachine

GIB = 1 << 30
DISKS = ("main", "bulk")
WWN = "0x5254000000000002"

BY_BIOS = (
    "BIOS started this PC",
    "a workstation starts by UEFI alone",
    "no disk was touched",
)
EFIVARS = "/sys/firmware/efi/efivars"
KEYS = "/persist/keys/sbctl"
MICROSOFT = "Microsoft Corporation KEK 2K CA 2023"
REFUSED = r'"monadOS" from (?:(?!BdsDxe).)*Access Denied'
SECOND = "/persist/second"
STATUS = "bootctl status | grep --count 'Secure Boot: enabled'"
SWITCH = "SecureBootEnable"
SYSTEM = f"path:.#nixosConfigurations.{HOST}.config.system.build.toplevel"
CODE = (
    "code=$(nix eval --impure --raw --expr '(builtins.fromJSON"
    " (builtins.unsafeDiscardStringContext"
    " (builtins.readFile /etc/installer.json))).code')"
)
MONAD = '--override-input monad "$code"'

KEY = (
    f"{CODE}; "
    'test "$(age-keygen -y /mnt/persist/keys/age.txt)" = "$(cat "$(nix eval'
    f" --raw {MONAD} path:/mnt/persist/monad#nixosConfigurations.{HOST}"
    '.config.monad.host.recipient)")"'
    " && stat --format '%U %a' /mnt/persist/keys/age.txt /mnt/persist/keys"
    " | paste --serial --delimiters ' '"
)

LEFT = (
    "ls /tmp/recovery 2>/dev/null;"
    f" grep --count '{OPENS_THE_DISK}' /var/log/installer.log"
)

STARTED = {
    "secure": f"od --address-radix=n --format=u1 --skip-bytes=4 {EFIVARS}"
    "/SecureBoot-* | tr --delete ' '",
    "setup": f"od --address-radix=n --format=u1 --skip-bytes=4 {EFIVARS}"
    "/SetupMode-* | tr --delete ' '",
    "version": 'test "$(readlink --canonicalize /run/current-system)" ='
    f' "$(cat {SECOND})" && echo second || echo first',
}

PRIVATE = (
    f"stat --format '%U %a' {KEYS} {KEYS}/backup {KEYS}/backup/*"
    f" {KEYS}/backup/*/*.esl {KEYS}/keys/*/*.key"
    " | sort --unique | paste --serial --delimiters ' '"
)

UPDATE = (
    f"system=$(cat {SECOND})"
    " && nix-env --profile /nix/var/nix/profiles/system --set $system"
    " && $system/bin/switch-to-configuration boot"
    ' && echo update: "done"\n'
)

EDITENV = (
    "grep --only-matching --max-count=1 '/nix/store/[^:]*-grub-programs/bin'"
)
OLDER = (
    "seal=$(nix-store --query --requisites /run/current-system"
    " | grep 'monad-boot-seal$')/bin/monad-boot-seal"
    f" && editenv=$({EDITENV} $seal)/grub-editenv"
    " && menu=$(sed --quiet 's/^submenu \"\\(.*\\)\" .*/\\1/p'"
    " /boot/grub/grub.cfg)"
    " && $editenv /boot/grub/grubenv create"
    " && $editenv /boot/grub/grubenv"
    ' set "next_entry=$menu>1"'
    ' && $seal files && sync && echo older: "chosen"\n'
)

KEPT = {
    "db": f"tail --bytes=+5 {EFIVARS}/db-* | cmp - {KEYS}/backup/1/db.esl"
    " && echo same",
    "dbx": f"tail --bytes=+5 {EFIVARS}/dbx-* | cmp - {KEYS}/backup/1/dbx.esl"
    " && echo same",
    "KEK": f"tail --bytes=+5 {EFIVARS}/KEK-*"
    f" | cmp --bytes=$(stat --format %s {KEYS}/backup/1/KEK.esl)"
    f" - {KEYS}/backup/1/KEK.esl && echo same",
}


def firmware(paths: dict[str, str], *arguments: str) -> str:
    return subprocess.run(  # ruff: ignore[S603]  # The test writes them all.
        [paths["variables"], *arguments],
        capture_output=True,
        check=True,
        text=True,
    ).stdout


def names(paths: dict[str, str], variables: Path) -> dict[str, list[str]]:
    listed: dict[str, list[str]] = {}
    current = ""
    printed = firmware(paths, "--input", str(variables), "--print", "--verbose")
    for line in printed.splitlines():
        if found := re.match(r"name=(\S+) ", line):
            current = found[1]
        elif found := re.match(r" +subject CN=(.*)", line):
            listed.setdefault(current, []).append(found[1])
    return listed


def files(folder: Path, paths: dict[str, str]) -> Path:
    variables = folder / "variables.fd"
    firmware(
        paths,
        *("--input", f"{paths['firmware']}/OVMF_VARS.fd"),
        *("--output", str(variables)),
        *("--enroll-redhat", "--sb"),
        *("--microsoft-kek", "2011", "--microsoft-db", "all"),
    )
    firmware(paths, "--inplace", str(variables), "--delete", "PK")
    for name in DISKS:
        with (folder / name).open("wb") as disk:
            disk.truncate(64 * GIB)
    return variables


def command(
    folder: Path, paths: dict[str, str], *, stick: bool, bios: bool = False
) -> str:
    firmware = paths["firmware"]
    variables = folder / "variables.fd"
    flash = "if=pflash,format=raw,unit"
    medium = "if=none,format=raw,readonly=on"
    uefi = (
        "-global driver=cfi.pflash01,property=secure,value=on",
        f"-drive {flash}=0,readonly=on,file={firmware}/OVMF_CODE.fd",
        f"-drive {flash}=1,file={variables}",
    )
    return " ".join(
        (
            paths["emulator"],
            "-machine q35,smm=on,accel=kvm -cpu host -smp 4 -m 4096 -nic none",
            *(() if bios else uefi),
            f"-drive if=none,id=main,format=raw,file={folder}/main",
            f"-drive if=none,id=bulk,format=raw,file={folder}/bulk",
            f"-drive {medium},id=iso,file={paths['iso']}",
            f"-device nvme,id=nvme,serial=main,bootindex={int(stick)}",
            "-device nvme-ns,bus=nvme,drive=main",
            f"-drive {medium},id=hosts,file={paths['hosts']}",
            "-device ide-cd,drive=hosts,bus=ide.1",
            f"-device ide-hd,drive=bulk,rotation_rate=7200,bus=ide.0,wwn={WWN}",
            "-device qemu-xhci",
            f"-device usb-storage,drive=iso,bootindex={int(not stick)}",
            f"-smbios type=11,value={SERIAL_LOGIN}",
            TRACED,
        )
    )


def prepare(machine: QemuMachine) -> None:
    answer(machine, "Welcome to NixOS", f"installer install {HOST}", BOOT)
    interview(machine)
    give_password(machine)
    give_passphrase(machine)
    answer(machine, "will be lost", "no")
    hear(machine, "no disk was touched", QUESTION)


def work(machine: QemuMachine, run: str) -> None:
    launch(machine, f"(set -o errexit; cd /root/monad; {CODE}; {run})")
    follow(machine, ENDED, BUILD)


def refuse_by_bios(machine: QemuMachine, folder: Path) -> None:
    disks = [folder / name for name in DISKS]
    before = [disk.stat().st_mtime_ns for disk in disks]
    start(machine)
    follow(machine, "Welcome to NixOS", BOOT)
    launch(machine, f"installer install {HOST}")
    interview(machine, ANSWERS[:1])
    stops(machine, *BY_BIOS)
    work(
        machine,
        "mount --mkdir --types erofs /dev/sr0 /run/hosts;"
        f" cp /run/hosts/intel/host.nix hosts/{HOST}",
    )
    launch(machine, f"installer install {HOST}")
    stops(machine, *BY_BIOS)
    turn_off(machine)
    differ([disk.stat().st_mtime_ns for disk in disks], before)


def check_contents(machine: QemuMachine) -> None:
    compilers = "ls /nix/store | grep --count -- '-gcc-[0-9.]*$'"
    expect(machine, "compilers", compilers, "0")


def build_others(machine: QemuMachine) -> None:
    work(
        machine,
        "mount --mkdir --types erofs /dev/sr0 /run/hosts;"
        " cp --recursive /run/hosts/. hosts; mkdir devices;"
        """ echo '{ "meets": "key", "version": 1 }' >devices/other.json;"""
        " for host in $(ls /run/hosts); do"
        f" nix build --no-link {MONAD}"
        " path:.#nixosConfigurations.$host.config.system.build."
        "{toplevel,diskoScript};"
        " rm --recursive hosts/$host; done; rm --recursive devices",
    )


def format_disks(machine: QemuMachine) -> None:
    machine.send_console(f"installer install {HOST}\n")
    hear(machine, "the same hardware as before", QUESTION)
    hear(machine, r"host\.nix is complete", QUESTION)
    hear(machine, r"person\.nix is complete", QUESTION)
    hear(machine, "The firmware is in Setup Mode", QUESTION)
    erase(machine, len(DISKS))


def interrupt(machine: QemuMachine) -> None:
    format_disks(machine)
    hear(machine, "copying path", BUILD)
    machine.send_console("\x03")
    hear(machine, f"installer: install {HOST}: install the system", QUESTION)


def install(machine: QemuMachine) -> None:
    format_disks(machine)
    follow(machine, DONE, BUILD)
    expect(machine, "key", KEY, "root 400 root 700", BUILD)
    expect(machine, "left", LEFT, "0")


def build_second(machine: QemuMachine) -> None:
    work(
        machine,
        f"sed --in-place 's/Zurich/Rome/' hosts/{HOST}/host.nix;"
        f" system=$(nix build --no-link --print-out-paths {MONAD} {SYSTEM});"
        " nix copy --no-check-sigs --to /mnt $system"
        " $(readlink --canonicalize $(type -P sbctl));"
        f" echo $system >/mnt{SECOND}",
    )
    reply(machine, "reboot")


def enter(machine: QemuMachine, typed: str = TYPED) -> None:
    time.sleep(3)
    machine.send_console(f"{typed}\n")
    time.sleep(3)


def ask_status(machine: QemuMachine) -> None:
    machine.send_console(f'echo "status=[$({STATUS})]"\n')
    read_value(machine, "status", "1")


def become_root(machine: QemuMachine) -> None:
    machine.send_console("sudo --reset-timestamp --shell\n")
    enter(machine)
    expect(machine, "root", "id --user", "0")


def check(machine: QemuMachine, revision: str) -> None:
    expected = {
        "state": "running",
        "failed": "0",
        "host": HOST,
        "repository": f"{PERSON} 700",
        "revision": revision,
        "folder": FOLDER,
        "updates": UPDATES,
        "email": "alice@example.org",
        "system": f"/persist/monad/hosts/{HOST}/host.nix:1",
        "log": "root 600",
        "bound": "bound",
        "bulk": "btrfs",
    }
    for name, run in CHECKS.items():
        expect(machine, name, run, expected[name])


def started(machine: QemuMachine, version: str) -> None:
    ask_status(machine)
    become_root(machine)
    expected = {"secure": "1", "setup": "0", "version": version}
    for name, run in STARTED.items():
        expect(machine, name, run, expected[name])


def holds(
    paths: dict[str, str], variables: Path, wanted: dict[str, list[str]]
) -> None:
    found, expected = (
        {name: sorted(keys) for name, keys in lists.items()}
        for lists in (names(paths, variables), wanted)
    )
    if found != expected:
        message = f"the firmware holds {found}, not {expected}"
        raise AssertionError(message)


def enrolled(shipped: dict[str, list[str]]) -> dict[str, list[str]]:
    return {
        "PK": ["Platform Key"],
        "KEK": [*shipped["KEK"], "Key Exchange Key", MICROSOFT],
        "db": [*shipped["db"], "Database Key"],
    }


def left(shipped: dict[str, list[str]]) -> dict[str, list[str]]:
    return {
        "PK": ["Platform Key"],
        "KEK": [*shipped["KEK"], MICROSOFT],
        "db": shipped["db"],
    }


def update(machine: QemuMachine) -> None:
    machine.send_console(UPDATE)
    answer(machine, "update: done", "reboot", BOOT)
    log_in(machine)
    started(machine, "second")
    machine.send_console(OLDER)
    answer(machine, "older: chosen", "reboot", BOOT)
    log_in(machine)
    started(machine, "first")


def turn_off(machine: QemuMachine) -> None:
    machine.send_console("poweroff\n")
    machine.wait_for_shutdown(BOOT)


def repair(machine: QemuMachine) -> None:
    answer(
        machine,
        "Welcome to NixOS",
        "cryptsetup open /dev/disk/by-partlabel/disk-main-system system",
        BOOT,
    )
    enter(machine, OPENS_THE_DISK)
    expect(
        machine,
        "opened",
        "mount --mkdir --options subvol=@persist /dev/mapper/system /mnt"
        " && wc --lines </mnt/second",
        "1",
    )


def enroll(machine: QemuMachine) -> None:
    answer(machine, "Welcome to NixOS", f"installer enroll {HOST}", BOOT)
    hear(machine, "now asks for its passphrase", QUESTION)
    enter(machine, OPENS_THE_DISK)
    hear(machine, "The firmware now holds the keys of this machine", QUESTION)
    expect(machine, "disk", "ls /dev/mapper", "control")


def go_back(machine: QemuMachine) -> None:
    for kind in ("db", "KEK"):
        expect(
            machine,
            f"without {kind}",
            f"sudo nix run nixpkgs#sbctl -- reset --partial {kind}"
            f" --cert-files {KEYS}/keys/{kind}/{kind}.pem >/dev/null"
            " && echo removed",
            "removed",
        )
    for name, run in KEPT.items():
        expect(machine, name, run, "same")


def refuse_io_uring(machine: QemuMachine) -> None:
    mapped = Path(f"/proc/{machine.pid}/maps").read_text(encoding="utf-8")
    if "qemu-system" not in mapped:
        message = f"process {machine.pid} is not QEMU"
        raise AssertionError(message)
    if "io_uring" in mapped:
        message = "QEMU has io_uring, whose main loop can miss a read"
        raise AssertionError(message)


def start(machine: QemuMachine, *, allow_reboot: bool = False) -> None:
    machine.start(allow_reboot=allow_reboot)
    refuse_io_uring(machine)


def set_up(machine: QemuMachine, revision: str) -> None:
    start(machine, allow_reboot=True)
    prepare(machine)
    check_contents(machine)
    build_others(machine)
    interrupt(machine)
    install(machine)
    build_second(machine)
    log_in(machine)
    check(machine, revision)
    started(machine, "first")
    expect(machine, "private", PRIVATE, "root 400 root 700")


def leave_and_return(
    machine: QemuMachine,
    rescue: QemuMachine,
    paths: dict[str, str],
    variables: Path,
) -> None:
    machine.send_console("reboot\n")
    hear(machine, REFUSED, BOOT)
    machine.crash()

    firmware(paths, "--inplace", str(variables), "--delete", "PK")
    start(rescue)
    enroll(rescue)
    turn_off(rescue)

    start(machine, allow_reboot=True)
    log_in(machine)
    started(machine, "second")
    expect(machine, "backups", f"echo $(ls {KEYS}/backup)", "1 2")


def main(
    create_machine: Callable[..., QemuMachine],
    paths: dict[str, str],
    revision: str,
) -> None:
    with TemporaryDirectory() as name:
        folder = Path(name)
        variables = files(folder, paths)
        shipped = names(paths, variables)
        barred = create_machine(
            command(folder, paths, stick=True, bios=True), name="barred"
        )
        machine = create_machine(command(folder, paths, stick=False))
        rescue = create_machine(
            command(folder, paths, stick=True), name="rescue"
        )
        try:
            refuse_by_bios(barred, folder)
            set_up(machine, revision)
            holds(paths, variables, enrolled(shipped))
            update(machine)
            turn_off(machine)

            firmware(paths, "--inplace", str(variables), "--set-false", SWITCH)
            start(rescue)
            repair(rescue)
            turn_off(rescue)

            firmware(paths, "--inplace", str(variables), "--set-true", SWITCH)
            start(machine, allow_reboot=True)
            log_in(machine)
            started(machine, "second")
            go_back(machine)
            holds(paths, variables, left(shipped))
            leave_and_return(machine, rescue, paths, variables)
            holds(paths, variables, enrolled(shipped))
        finally:
            barred.crash()
            rescue.crash()
            machine.crash()
