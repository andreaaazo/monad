# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import datetime as dt
import json
import math
import re
import subprocess  # ruff: ignore[S404]  # virt-fw-vars is a program.
import time
from contextlib import suppress
from pathlib import Path
from queue import Empty
from tempfile import TemporaryDirectory
from typing import TYPE_CHECKING

if TYPE_CHECKING:
    from collections.abc import Callable

    from test_driver.machine import QemuMachine

    Answer = tuple[str, str | tuple[str, ...]]
    Answers = tuple[Answer, ...]

GIB = 1 << 30
DISKS = ("main", "bulk")
HOST = "trial"
PERSON = "tester"
SERIAL_LOGIN = "io.systemd.credential:getty.ttys.serial=ttyS0"
TYPED = "nixos"
UNREACHED = 255
WWN = "0x5254000000000002"

ASKS_ALONE = dt.timedelta(minutes=3)
BOOT = dt.timedelta(minutes=5)
BUILD = dt.timedelta(minutes=15)
LIST = dt.timedelta(seconds=5)
QUESTION = dt.timedelta(minutes=2)

ROLE = r"role\.workstation"
SERVER = r"role\.server"
AGREED = "another way means to install again"
ANSWERS: Answers = (
    ("Exactly one", ("workstation",)),
    (rf"{ROLE}\.user", ("someone new",)),
    (rf"{ROLE}\.user", PERSON),
    (rf"{ROLE}\.repository", "rossi/hosts"),
    (rf"{ROLE}\.audio", ("fast",)),
    (rf"{ROLE}\.bluetooth", ("fast",)),
    (rf"{ROLE}\.desktop", ("hyprland",)),
    (rf"{ROLE}\.disks\.main\.device", ("QEMU NVMe Ctrl",)),
    (rf"{ROLE}\.disks\.main\.holds", ("ai", "vms")),
    (rf"{ROLE}\.disks\.bulk", "y"),
    (rf"{ROLE}\.disks\.bulk\.device", ("QEMU HARDDISK",)),
    (rf"{ROLE}\.disks\.bulk\.holds", ("data",)),
    (rf"{ROLE}\.hibernation", "y"),
    (rf"{ROLE}\.keyboard\.layout", "zz\nch"),
    (rf"{ROLE}\.wifi", ("saving",)),
    ("timeZone", "Europe/Zurigo\nEurope/Zurich"),
    (r"git\.author", "Alice Rossi"),
    (r"git\.email", "alice@example.org"),
)

COPIED = 900
DONE = r"Done\. (The log of this installation|Remove the USB stick)"
CUTS = (("GNU GRUB", 0), ("GNU GRUB", 12), ("Welcome to NixOS", 0))
EFIVARS = "/sys/firmware/efi/efivars"
ECHO = 'echo "installer ended: $?"'
ENDED = r"installer ended: (\d+)"
INSTALL = f"installer install {HOST}; {ECHO}"
GROUP = r"From your paper, group (\d) of the recovery passphrase"
KERNEL = r"\[ *\d+\.\d{6}\] .*\n?"
KEYS = "/persist/keys/sbctl"
LAST = "BECOMES THE KEY"
LAST_LINES = 40
LINKS = "/dev/disk/by-id"
MICROSOFT = "Microsoft Corporation KEK 2K CA 2023"
NOTHING = "No bootable option or device was found"
OTHER = "nvme-QEMU_NVMe_Ctrl_other_1"
PORT = 2222
PRIVATE_FACTS = r"(?:[0-9a-f]{2}:){5}[0-9a-f]{2}|10\.0\.2\.\d+|\"serial\""
QUICK = "QEMU NVMe Ctrl, 42 GB, NVMe SSD, nvme-QEMU_NVMe_Ctrl_quick_1"
REFUSED = r'"monadOS" from (?:(?!BdsDxe).)*Access Denied'
SECOND = "/persist/second"
SLOWED = 20000
SLOW = "QEMU HARDDISK"
STICK = "Not in this list: the stick of this ISO"
STATUS = "sudo sbctl status | grep --count 'Secure Boot:.*Enabled'"
SWITCH = "SecureBootEnable"
TRUSTING = (
    *("-o", "StrictHostKeyChecking=no"),
    *("-o", "UserKnownHostsFile=/dev/null"),
)
SYSTEM = f"path:.#nixosConfigurations.{HOST}.config.system.build.toplevel"
UNPLUGGED = "This one stopped answering"
USB = "QEMU_QEMU_HARDDISK"
WORDS = r"(?:[cbdefghijklnrtuv]{8}-){7}[cbdefghijklnrtuv]{8}"

KEY = (
    'test "$(age-keygen -y /mnt/persist/keys/age.txt)" = "$(cat "$(nix eval'
    f" --raw path:/mnt/persist/monad/monados#nixosConfigurations.{HOST}"
    '.config.monad.host.recipient)")"'
    " && stat --format '%U %a' /mnt/persist/keys/age.txt /mnt/persist/keys"
    " | paste --serial --delimiters ' '"
)

CHECKS = {
    "state": "systemctl is-system-running --wait"
    " || systemctl status --lines=30 --no-pager"
    " $(systemctl --failed --no-legend --plain"
    " | cut --delimiter=' ' --fields=1) || true",
    "failed": "systemctl --failed --quiet --plain | wc -l",
    "host": "hostname",
    "repository": "stat --format '%U %a' /persist/monad",
    "revision": "git -C /persist/monad config get monad.revision",
    "origin": "git -C /persist/monad remote get-url origin",
    "email": "git config get user.email",
    "system": "grep --count workstation /persist/monad/monados/hosts/*/host.nix"
    " | grep trial",
    "log": "stat --format '%U %a' /persist/installer.log",
    "bound": "test /var/log -ef /persist/var/log && echo bound",
    "bulk": "findmnt --noheadings --output FSTYPE /persist/bulk/data",
}

SERVED = {
    f"timeout {COPIED} sh -c 'until [ $(grep --count UU /proc/mdstat) = 2 ]"
    " && findmnt /persist/fast; do sleep 1; done' >/dev/null && echo whole"
    " || monad-disks status || true": "whole",
    CHECKS["state"]: "running",
    CHECKS["failed"]: "0",
    CHECKS["host"]: "pair",
    CHECKS["log"]: "root 600",
    CHECKS["repository"]: "alice 700",
}

ALIGNED = (
    f'timeout {COPIED} sh -c \'while systemctl is-active "monad-boot-align-*";'
    " do sleep 1; done' >/dev/null && echo in line"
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

OLDER = (
    "seal=$(nix-store --query --requisites /run/current-system"
    " | grep 'monad-boot-seal$')/bin/monad-boot-seal"
    " && eval $(grep '^MONAD_GRUB=' $seal)"
    " && menu=$(sed --quiet 's/^submenu \"\\(.*\\)\" .*/\\1/p'"
    " /boot/grub/grub.cfg)"
    " && $MONAD_GRUB/bin/grub-editenv /boot/grub/grubenv create"
    " && $MONAD_GRUB/bin/grub-editenv /boot/grub/grubenv"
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

FIRST = (
    'test "$(stat --format %W /persist/monad/monados)" -lt'
    ' "$(stat --format %W /nix/var/nix/profiles/system)" && echo first'
)

WHOLE = (
    "nix store verify --recursive --no-trust /run/current-system && echo whole"
)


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


def command(folder: Path, paths: dict[str, str], *, stick: bool) -> str:
    firmware = paths["firmware"]
    variables = folder / "variables.fd"
    flash = "if=pflash,format=raw,unit"
    medium = "if=none,format=raw,readonly=on"
    return " ".join(
        (
            paths["emulator"],
            "-machine q35,smm=on,accel=kvm -cpu host -smp 4 -m 4096 -nic none",
            "-global driver=cfi.pflash01,property=secure,value=on",
            f"-drive {flash}=0,readonly=on,file={firmware}/OVMF_CODE.fd",
            f"-drive {flash}=1,file={variables}",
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
        )
    )


def read_console(machine: QemuMachine) -> str:
    return re.sub(KERNEL, "", machine.get_console_log())


def hear(machine: QemuMachine, text: str, timeout: dt.timedelta) -> None:
    said, end = "", time.monotonic() + timeout.total_seconds()
    with machine.nested(f"waiting for {text} to appear on console"):
        while not re.search(text, said):
            if time.monotonic() > end:
                message = f"the console never said {text}"
                raise AssertionError(message)
            with suppress(Empty):
                said += re.sub(KERNEL, "", machine.last_lines.get(timeout=1))


def follow(machine: QemuMachine, text: str, timeout: dt.timedelta) -> None:
    hear(machine, f"{text}|{ENDED}", timeout)
    log = read_console(machine).rpartition(ECHO)[2]
    ended = re.search(ENDED, log)
    if ended and (ended[1] != "0" or not re.search(text, log)):
        lines = log[: ended.end()].splitlines()[-LAST_LINES:]
        message = "\n".join((f"no {text}: the installer ended, after", *lines))
        raise AssertionError(message)


def stops(machine: QemuMachine, *told: str) -> None:
    hear(machine, ENDED, BUILD)
    log = read_console(machine).rpartition(ECHO)[2]
    differ(re.findall(ENDED, log), ["1"])
    for text in told:
        _, found, log = log.partition(text)
        differ(found, text)


def reply(machine: QemuMachine, text: str) -> None:
    time.sleep(1)
    dropped = ""
    with suppress(Empty):
        while True:
            dropped += re.sub(KERNEL, "", machine.last_lines.get_nowait())
    if re.search(ENDED, dropped):
        log = read_console(machine).rpartition(ECHO)[2]
        message = f"no {text!r} typed: the installer ended, after\n{log}"
        raise AssertionError(message)
    machine.send_console(f"{text}\n")


def answer(
    machine: QemuMachine,
    question: str,
    text: str,
    timeout: dt.timedelta = QUESTION,
) -> None:
    follow(machine, question, timeout)
    reply(machine, text)


def choose(machine: QemuMachine, question: str, names: tuple[str, ...]) -> str:
    end = time.monotonic() + LIST.total_seconds()
    while True:
        offered = re.split(question, read_console(machine))[-1]
        numbers = [
            re.findall(
                rf"^ *(\d+)\) {re.escape(name)}(?:[,:] .*)?$",
                offered,
                re.MULTILINE,
            )
            for name in names
        ]
        if all(len(found) == 1 for found in numbers):
            return " ".join(number for (number,) in numbers)
        if time.monotonic() > end:
            message = f"{question}: not each of {names} once in:{offered}"
            raise AssertionError(message)
        time.sleep(0.1)


def serve(
    repository: str | tuple[str, ...], disks: tuple[str, ...], *others: Answer
) -> Answers:
    return (
        ("Exactly one", ("server",)),
        (rf"{SERVER}\.user", ("alice",)),
        (rf"{SERVER}\.repository", repository),
        (rf"{SERVER}\.disks", disks),
        *others,
        (AGREED, "y"),
        ("timeZone", "Europe/Zurich"),
    )


def interview(machine: QemuMachine, answers: Answers = ANSWERS) -> None:
    for question, wanted in answers:
        hear(machine, question, QUESTION)
        text = (
            choose(machine, question, wanted)
            if isinstance(wanted, tuple)
            else wanted
        )
        first, *others = text.split("\n")
        reply(machine, first)
        for other in others:
            answer(machine, "there is nothing with this name", other)


def prepare(machine: QemuMachine) -> None:
    answer(machine, "Welcome to NixOS", f"installer install {HOST}", BOOT)
    interview(machine)
    give_password(machine)
    answer(machine, "will be lost", "no")
    hear(machine, "no disk was touched", QUESTION)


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
    hear(machine, "others: built", BUILD)


def give_password(machine: QemuMachine, person: str = PERSON) -> None:
    answer(machine, f"Password of {person}", TYPED, BUILD)
    reply(machine, TYPED)


def erase(machine: QemuMachine, disks: int) -> None:
    give_password(machine)
    answer(machine, "will be lost", "erase")
    for _ in range(disks):
        answer(machine, "attempts=0", TYPED)
        answer(machine, "Enter password for", TYPED)
        answer(machine, "recovery key enrolled", "", BUILD)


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
    answer(machine, DONE, f'echo "key=[$({KEY})]"', BUILD)
    hear(machine, r"key=\[root 400 root 700\]", BUILD)


def build_second(machine: QemuMachine) -> None:
    machine.send_console(
        "(set -o errexit; cd /root/monad/monados;"
        f" sed --in-place 's/Zurich/Rome/' hosts/{HOST}/host.nix;"
        f" system=$(nix build --no-link --print-out-paths {SYSTEM});"
        " nix copy --no-check-sigs --to /mnt $system;"
        f' echo $system >/mnt{SECOND}; echo second: "built")\n'
    )
    answer(machine, "second: built", "reboot", BUILD)


def unlock(machine: QemuMachine) -> None:
    for _ in range(60):
        machine.send_chars(f"{TYPED}\n")
        with suppress(AssertionError):
            hear(machine, "Welcome to NixOS", dt.timedelta(seconds=5))
            return
    message = "the installed system does not start"
    raise AssertionError(message)


def expect(machine: QemuMachine, name: str, run: str, value: str) -> None:
    machine.send_console(f'echo "{name}=[$({run})]"\n')
    hear(machine, rf"{name}=\[{value}\]", BOOT)


def log_in(machine: QemuMachine) -> None:
    unlock(machine)
    time.sleep(2)
    for text in (PERSON, TYPED):
        machine.send_console(f"{text}\n")
        time.sleep(3)


def enter(machine: QemuMachine) -> None:
    time.sleep(3)
    machine.send_console(f"{TYPED}\n")
    time.sleep(3)


def ask_status(machine: QemuMachine) -> None:
    machine.send_console(f'echo "status=[$({STATUS})]"\n')
    enter(machine)
    hear(machine, r"status=\[1\]", BOOT)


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
        "origin": "https://github.com/rossi/hosts.git",
        "email": "alice@example.org",
        "system": f"/persist/monad/monados/hosts/{HOST}/host.nix:1",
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
    enter(machine)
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
    enter(machine)
    hear(machine, "The firmware now holds the keys of this machine", QUESTION)
    expect(machine, "disk", "ls /dev/mapper", "control")


def go_back(machine: QemuMachine) -> None:
    for kind in ("db", "KEK"):
        expect(
            machine,
            f"without {kind}",
            f"sudo sbctl reset --partial {kind}"
            f" --cert-files {KEYS}/keys/{kind}/{kind}.pem >/dev/null"
            " && echo removed",
            "removed",
        )
    for name, run in KEPT.items():
        expect(machine, name, run, "same")


def start(machine: QemuMachine, *, allow_reboot: bool = False) -> None:
    machine.start(allow_reboot=allow_reboot)
    mapped = Path(f"/proc/{machine.pid}/maps").read_text(encoding="utf-8")
    if "qemu-system" not in mapped:
        message = f"process {machine.pid} is not QEMU"
        raise AssertionError(message)
    if "io_uring" in mapped:
        message = "QEMU has io_uring, whose main loop can miss a read"
        raise AssertionError(message)


def set_up(machine: QemuMachine, revision: str) -> None:
    start(machine, allow_reboot=True)
    prepare(machine)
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


def switch(machine: QemuMachine, command: str, state: str) -> None:
    machine.send_monitor_command(command)
    status = machine.send_monitor_command("info status")
    if f"VM status: {state}" not in status:
        message = f"QEMU does not obey {command}: {status}"
        raise AssertionError(message)


def check_cuts(installer: QemuMachine, installed: QemuMachine) -> None:
    follow(installer, "updating GRUB 2 menu", BUILD)
    switch(installer, "stop", "paused")
    installed.start()
    hear(installed, NOTHING, BOOT)
    installed.crash()
    switch(installer, "cont", "running")

    follow(installer, "monad-boot-seal: entry", BUILD)
    switch(installer, "stop", "paused")
    installed.start()
    log_in(installed)
    expect(installed, "state", CHECKS["state"], "running")
    expect(installed, "repository", FIRST, "first")
    expect(installed, "store", WHOLE, "whole")
    installed.crash()
    switch(installer, "cont", "running")


def cut_and_install(
    installer: QemuMachine,
    create_machine: Callable[..., QemuMachine],
    emulator: str,
    firmware: str,
) -> None:
    read_only = "snapshot=on,file.locking=off,file"
    flash = "-drive if=pflash,format=raw,unit"
    installed = create_machine(
        f"{emulator} -machine q35,accel=kvm -cpu host -smp 4 -m 4096 -nic none"
        f" {flash}=0,readonly=on,file={firmware}"
        f" {flash}=1,{read_only}={installer.efi_vars_path}"
        " -device virtio-blk-pci,drive=main,serial=main"
        " -drive if=none,id=main,format=qcow2,"
        f"{read_only}={installer.state_dir}/empty0.qcow2"
        f" -smbios type=11,value={SERIAL_LOGIN}",
        name="installed",
    )
    installer.start()
    answer(installer, "Welcome to NixOS", INSTALL, BOOT)
    answer(installer, "Start from this USB stick again", "y", BUILD)
    erase(installer, 1)
    try:
        check_cuts(installer, installed)
    finally:
        installed.crash()
    follow(installer, DONE, BUILD)


def disks_of(machine: QemuMachine, host: str) -> dict:
    written = machine.succeed(
        "nix-instantiate --eval --strict --json"
        f" /root/monad/monados/hosts/{host}/host.nix"
    )
    disks = json.loads(written)["role"]["server"]["disks"]
    del disks["stick"]
    return disks


def roles(machine: QemuMachine, array: str) -> dict[str, str]:
    lines = machine.succeed(
        f"for i in /sys/block/$(basename $(readlink -f /dev/md/{array}))"
        "/md/dev-*; do"
        " echo $(cat /sys/class/block/${i##*/dev-}/dm/name) $(cat $i/state);"
        " done"
    ).splitlines()
    return dict(line.split() for line in lines)


def differ(found: object, wanted: object) -> None:
    if found != wanted:
        message = f"found {found}, not {wanted}"
        raise AssertionError(message)


def keep_passphrase(machine: QemuMachine) -> str:
    follow(machine, "Press Enter once it is written", BUILD)
    passphrase = re.findall(WORDS, read_console(machine))[-1]
    reply(machine, "")
    for _ in range(2):
        follow(machine, GROUP, QUESTION)
        asked = re.findall(GROUP, read_console(machine))[-1]
        reply(machine, passphrase.split("-")[int(asked) - 1])
    return passphrase


def mark(machine: QemuMachine, disk: str) -> None:
    machine.succeed(f"echo kept > {LINKS}/{disk}")


def check_mark(machine: QemuMachine, disk: str) -> None:
    line = machine.succeed(f"head --bytes=5 {LINKS}/{disk}")
    differ(line, "kept\n")


def reach_erase(machine: QemuMachine, host: str, answers: Answers = ()) -> str:
    machine.send_console(f"{INSTALL.replace(HOST, host)}\n")
    interview(machine, answers)
    answer(machine, "Start from this USB stick again", "y", BUILD)
    follow(machine, STICK, QUESTION)
    reply(machine, choose(machine, STICK, ("QEMU HARDDISK",)))
    answer(machine, "it would be another password", "us", BUILD)
    give_password(machine, "alice")
    passphrase = keep_passphrase(machine)
    follow(machine, LAST, QUESTION)
    time.sleep(1)
    return passphrase


def slow_copies(machine: QemuMachine) -> None:
    machine.succeed(
        "modprobe md_mod",
        "sysctl --values dev.raid.speed_limit_max >/run/speed",
        f"sysctl --write dev.raid.speed_limit_max={SLOWED}",
    )


def install_pair(machine: QemuMachine, answers: Answers = ()) -> str:
    mark(machine, OTHER)
    slow_copies(machine)
    passphrase = reach_erase(machine, "pair", answers)
    reply(machine, "erase")
    follow(machine, "disk 1 is left out", BUILD)
    follow(machine, "still copying one disk to the other", BUILD)
    machine.succeed("sysctl --write dev.raid.speed_limit_max=$(cat /run/speed)")
    follow(machine, "The copy is whole", BUILD)
    follow(machine, DONE, BUILD)
    return passphrase


def check_pair(machine: QemuMachine, passphrase: str) -> None:
    for array in ("system", "fast"):
        slow = {
            leg: "write_mostly" in role
            for leg, role in roles(machine, array).items()
        }
        differ(
            slow, {f"integrity-{array}-0": True, f"integrity-{array}-1": False}
        )
    check_mark(machine, OTHER)
    machine.succeed(
        "for i in system fast; do"
        f" printf %s {passphrase} | cryptsetup open --test-passphrase"
        " --key-file - /dev/md/$i; done",
    )
    machine.fail(
        f"grep --quiet --recursive --fixed-strings {passphrase}"
        " /mnt/persist /mnt/boot /var/log"
    )
    kept = machine.succeed("cd /mnt/persist/monad && find -type f | sort")
    folder = "./monados/hosts/pair"
    differ(
        kept.split(),
        [f"{folder}/{name}" for name in ("facter.json", "host.nix", "key.pub")],
    )
    first, second = (
        machine.succeed(f"cd /mnt/boot/esp-{disk} && find -type f | sort")
        for disk in range(2)
    )
    differ("./EFI/monados/inputs" in first, wanted=True)
    differ(second, first)


def make_server(
    installer: QemuMachine,
    create_machine: Callable[..., QemuMachine],
    paths: dict[str, str],
    *,
    keep: bool = True,
) -> QemuMachine:
    folder = installer.state_dir
    for name in ("key", "variables"):
        (folder / name).write_bytes(Path(paths[name]).read_bytes())
        (folder / name).chmod(0o600)
    flash = "-drive if=pflash,format=raw,unit"
    image = "file" if keep else "snapshot=on,file.locking=off,file"
    return create_machine(
        f"{paths['emulator']} -machine q35,accel=kvm -smp 2 -m 4096"
        f" {flash}=0,readonly=on,file={paths['firmware']}"
        f" {flash}=1,{image}={folder}/variables"
        f" {paths['disks'].replace('file=', f'{image}={folder}/')}"
        f" -netdev user,id=lan,hostfwd=tcp:127.0.0.1:{PORT}-:22"
        " -device e1000e,netdev=lan,romfile="
        f" -smbios type=11,value={SERIAL_LOGIN}",
        name="installed",
    )


def enter_server(
    installer: QemuMachine,
    installed: QemuMachine,
    paths: dict[str, str],
    served: dict[str, str],
    then: Callable[..., None] | None = None,
) -> None:
    installed.start()
    try:
        hear(installed, "Welcome to NixOS", BOOT)
        for run, wanted in served.items():
            found = enter_pair(paths["ssh"], installer.state_dir / "key", run)
            differ(found, wanted)
        if then:
            then(installer, installed, paths)
    finally:
        installed.crash()


def follow_last_screen(
    installer: QemuMachine, installed: QemuMachine, paths: dict[str, str]
) -> None:
    said = read_console(installer)
    key = installer.state_dir / "key"
    entered = enter_pair(paths["ssh"], key, "-tt", "exit\n")
    differ(greeted(entered), ["disks: whole"])
    source = re.findall(r"scp -r alice@ADDRESS:(\S+) hosts/\s", said)[-1]
    bring_files(paths["ssh"], key, source)

    facts = r"identity of pair: (SHA256:\S{43})\s+network card \S+: (MAC \S+)"
    shown = read_console(installed)
    told = (*re.findall(facts, said)[-1], ": 10.0.2.15")
    differ([fact for fact in told if fact not in shown], [])


def greeted(entered: str) -> list[str]:
    return re.findall(r"^disks: [^,\r\n]*", entered, re.MULTILINE)


def bring_files(ssh: str, key: Path, source: str) -> None:
    hosts = key.with_name("hosts")
    hosts.mkdir()
    for _ in range(2):
        subprocess.run(  # ruff: ignore[S603]  # The test writes them all.
            (
                *(str(Path(ssh).with_name("scp")), *TRUSTING),
                *("-i", str(key), "-P", str(PORT)),
                *("-r", f"alice@127.0.0.1:{source}", f"{hosts}/"),
            ),
            check=True,
        )
    files = {
        str(file.relative_to(hosts)): file.read_text()
        for file in hosts.rglob("*")
        if file.is_file()
    }
    names = ("facter.json", "host.nix", "key.pub")
    differ(sorted(files), [f"pair/{name}" for name in names])
    told = re.findall(PRIVATE_FACTS, "\n".join(files.values()), re.IGNORECASE)
    differ(told, [])


def enter_pair(ssh: str, key: Path, run: str, typed: str = "") -> str:
    end = time.monotonic() + QUESTION.total_seconds()
    while True:
        done = subprocess.run(  # ruff: ignore[S603]  # The test writes them all.
            (
                *(ssh, "-i", str(key), "-p", str(PORT)),
                *(*TRUSTING, "alice@127.0.0.1", run),
            ),
            check=False,
            input=typed,
            stdout=subprocess.PIPE,
            text=True,
        )
        if done.returncode != UNREACHED or time.monotonic() > end:
            done.check_returncode()
            return done.stdout.strip()
        time.sleep(1)


def make_disks(machine: QemuMachine, sizes: dict[str, int]) -> None:
    for name, size in sizes.items():
        with (machine.state_dir / name).open("wb") as image:
            image.truncate(size << 20)


def install_servers(
    machine: QemuMachine,
    create_machine: Callable[..., QemuMachine],
    sizes: dict[str, int],
    pair: dict,
    paths: dict[str, str],
) -> None:
    make_disks(machine, sizes)
    machine.start()
    answer(machine, "Welcome to NixOS", "installer prepare least", BOOT)
    interview(machine, serve("rossi/hosts", (SLOW,)))
    answer(machine, "least is ready in", "installer prepare pair", BUILD)
    interview(machine, serve(("rossi/hosts",), (QUICK, SLOW)))
    hear(machine, "pair is ready in", BUILD)
    differ("luke" in read_console(machine), wanted=False)

    alone = {
        "alone": True,
        "disks": pair["disks"][:1],
        "partner": None,
        "partnerSize": None,
    }
    differ(disks_of(machine, "least"), pair | alone)
    differ(disks_of(machine, "pair"), pair)
    check_pair(machine, install_pair(machine))
    machine.shutdown()
    installed = make_server(machine, create_machine, paths)
    enter_server(machine, installed, paths, SERVED, follow_last_screen)


def written(machine: QemuMachine, disk: str) -> int:
    return (machine.state_dir / disk).stat().st_blocks


def begin_twins(
    machine: QemuMachine, see_slow: Callable[[QemuMachine, str], None]
) -> None:
    machine.start()
    follow(machine, "was cut short", BOOT)
    time.sleep(1)
    see_slow(machine, "ata-QEMU_HARDDISK_slow")
    disks = (QUICK, QUICK.replace("quick", "other"))
    reach_erase(machine, "twins", serve("rossi/hosts", disks))
    reply(machine, "erase")


def check_dead(
    machine: QemuMachine, installed: QemuMachine, reached: str
) -> None:
    follow(machine, reached, BUILD)
    switch(machine, "stop", "paused")
    installed.start()
    hear(installed, NOTHING, BOOT)
    installed.crash()


def cut_format(
    machine: QemuMachine,
    create_machine: Callable[..., QemuMachine],
    sizes: dict[str, int],
    paths: dict[str, str],
) -> None:
    make_disks(machine, sizes)
    installed = make_server(machine, create_machine, paths, keep=False)
    begin_twins(machine, mark)
    check_dead(machine, installed, "part2: 100% written")
    machine.crash()

    begin_twins(machine, check_mark)
    check_dead(machine, installed, "copying path")
    switch(machine, "cont", "running")
    follow(machine, ENDED, BUILD)
    check_mark(machine, "ata-QEMU_HARDDISK_slow")
    machine.shutdown()
    whole = {CHECKS["state"]: "running", CHECKS["host"]: "twins"}
    enter_server(machine, installed, paths, whole)


def plug(machine: QemuMachine, name: str, image: str) -> None:
    drive = f"if=none,id={name},format=raw,file={machine.state_dir / image}"
    machine.send_monitor_command(f"drive_add 0 {drive}")
    machine.send_monitor_command(
        f"device_add usb-storage,drive={name},serial={image},id={name}"
    )
    machine.wait_until_succeeds(f"test -e {LINKS}/usb-{USB}_{image}-0:0")


def unplug(machine: QemuMachine, name: str, image: str) -> None:
    machine.send_monitor_command(f"device_del {name}")
    machine.wait_until_fails(f"test -e {LINKS}/usb-{USB}_{image}-0:0")


def refuse_lock(machine: QemuMachine) -> None:
    unlocked = "setpriv --bounding-set=-ipc_lock prlimit --memlock=0 installer"
    refused = "in memory: lock the program: operation not permitted"
    for action in (
        "enroll pair",
        "install pair",
        "open",
        "prepare pair",
        "repair pair",
    ):
        said = machine.fail(f"{unlocked} {action} 2>&1 </dev/null")
        differ(re.findall(refused, said), [refused])


def pull_medium(machine: QemuMachine, host: str, answers: Answers = ()) -> None:
    make_disks(machine, {"medium": 128})
    plug(machine, "medium", "medium")
    medium = f"{LINKS}/usb-{USB}_medium-0:0"
    machine.succeed(
        f"mkfs.vfat -I {medium} && mount --mkdir {medium} /iso",
        "cp $(command -v installer) /iso && cp /iso/installer /iso/sfdisk",
        f"umount /iso && mount {medium} /iso",
        "mkdir /cut && ln -s /iso/installer /cut",
        "echo '#!/iso/sfdisk' > /cut/sfdisk && chmod +x /cut/sfdisk",
    )
    machine.send_console("PATH=/cut:$PATH\n")
    reach_erase(machine, host, answers)
    unplug(machine, "medium", "medium")
    machine.succeed("echo 3 > /proc/sys/vm/drop_caches")
    fincore = "fincore --bytes --noheadings --output PAGES,SIZE /iso/installer"
    held, size = map(int, machine.succeed(fincore).split())
    differ(held, math.ceil(size / 4096))
    reply(machine, "erase")
    stops(machine, "The USB stick of this ISO is not plugged in any more")
    machine.succeed("rm -r /cut && umount --lazy /iso")


def pull_stick(machine: QemuMachine, sizes: dict[str, int]) -> None:
    reach_erase(machine, "pair")
    unplug(machine, "key", "stick")
    machine.succeed("sync")
    before = [written(machine, name) for name in sizes]
    reply(machine, "erase")
    number = "serial number: stick"
    stops(machine, UNPLUGGED, number, "The disks of the server are whole")
    machine.succeed("sync")
    differ([written(machine, name) for name in sizes], before)

    plug(machine, "back", "stick")


def remove_quick(machine: QemuMachine) -> None:
    machine.succeed(
        "echo 1 > /sys/block/$(basename $(realpath"
        f" {LINKS}/nvme-QEMU_NVMe_Ctrl_quick_1))/device/device/remove"
    )


def lose_disk(machine: QemuMachine) -> None:
    follow(machine, "copying path", BUILD)
    remove_quick(machine)
    number = "serial number: quick"
    stops(machine, UNPLUGGED, number, "installed and starts, but one of")


def cut_starts(
    machine: QemuMachine,
    create_machine: Callable[..., QemuMachine],
    sizes: dict[str, int],
    paths: dict[str, str],
) -> None:
    make_disks(machine, sizes)
    machine.start()
    follow(machine, "Welcome to NixOS", BOOT)
    time.sleep(1)
    mark(machine, OTHER)
    slow_copies(machine)
    refuse_lock(machine)
    pull_medium(machine, "pair", serve("rossi/hosts", (QUICK, SLOW)))
    pull_stick(machine, sizes)

    passphrase = reach_erase(machine, "pair")
    reply(machine, "erase")
    lose_disk(machine)
    check_mark(machine, OTHER)
    machine.shutdown()

    installed = make_server(machine, create_machine, paths)
    for reached, seconds in CUTS:
        installed.start()
        hear(installed, reached, BOOT)
        time.sleep(seconds)
        installed.crash()
    enter_server(machine, installed, paths, SERVED)

    open_pair(machine, passphrase)
    enroll_pair(machine, passphrase)
    enter_server(machine, installed, paths, SERVED)


ALONE = """
integritysetup open --allow-discards /dev/disk/by-partlabel/system-* alone
mdadm --assemble --run /dev/md/alone /dev/mapper/alone
dd if=/dev/md/alone of=/dev/md/alone bs=4096 count=1 oflag=direct
mdadm --stop /dev/md/alone
integritysetup close alone
"""


def enroll_pair(machine: QemuMachine, passphrase: str) -> None:
    quick = "serial number: quick"
    for lost, told in (
        (False, ("USED", quick, "NOT TOUCHED")),
        (True, ("NOT TOUCHED", "Go on without it")),
        (False, ("NOT TOUCHED", quick, "the server went on without it")),
    ):
        machine.start()
        follow(machine, "Welcome to NixOS", BOOT)
        time.sleep(1)
        if lost:
            remove_quick(machine)
        machine.send_console(f"installer enroll pair; {ECHO}\n")
        if lost:
            answer(machine, "connect it, and start again", "y")
        answer(machine, 'it" does, and start again', passphrase[::-1])
        answer(machine, "No key available with this", passphrase)
        stops(machine, *told, "the firmware was not changed")
        machine.fail("dmsetup ls | grep 'look-\\|part-'")
        if lost:
            machine.succeed(ALONE)
        machine.shutdown()


def change_key(machine: QemuMachine, paths: dict[str, str]) -> str:
    newer = machine.state_dir / "newer"
    keygen = str(Path(paths["ssh"]).with_name("ssh-keygen"))
    subprocess.run(  # ruff: ignore[S603]  # The test writes them all.
        (keygen, "-q", "-t", "ed25519", "-N", "", "-C", "", "-f", str(newer)),
        check=True,
    )
    public = newer.with_name("newer.pub").read_text().strip()
    iso = json.loads(machine.succeed("cat /etc/installer.json"))
    machine.succeed(
        f"cp --recursive --no-preserve=mode {iso['repository']} /root/monad",
        f"echo '{{ sshKeys.newer = \"{public}\"; }}'"
        " >/root/monad/monados/people/alice/person.nix",
    )
    return str(newer)


def repair_alone(machine: QemuMachine, passphrase: str) -> None:
    machine.send_console(f"installer repair pair; {ECHO}\n")
    answer(machine, "connect it, and start again", "y")
    answer(machine, "The recovery passphrase of this server", passphrase)
    follow(machine, "those on its disks are used", BUILD)
    answer(machine, "it would be another password", "us", BUILD)
    give_password(machine, "alice")
    follow(machine, "opens the disks in use any more", BUILD)
    reply(machine, "repair")
    follow(
        machine,
        r"pair starts with the new version(.|\n)*installer enroll",
        BUILD,
    )


def refuse(ssh: str, key: Path) -> None:
    done = subprocess.run(  # ruff: ignore[S603]  # The test writes them all.
        (
            *(ssh, "-i", str(key), "-p", str(PORT), "-o", "BatchMode=yes"),
            *("-o", "IdentitiesOnly=yes", *TRUSTING, "alice@127.0.0.1", "id"),
        ),
        check=False,
        capture_output=True,
        text=True,
    )
    differ("Permission denied (publickey)" in done.stderr, wanted=True)


def ask_alone(
    installer: QemuMachine,
    create_machine: Callable[..., QemuMachine],
    paths: dict[str, str],
    gone: str,
    passphrase: str,
) -> None:
    here = {"disks": paths["disks"].replace(gone, "")}
    installed = make_server(installer, create_machine, paths | here, keep=False)
    installed.start()
    with suppress(AssertionError):
        hear(installed, "Welcome to NixOS", ASKS_ALONE)
        message = "the stick still opens the disk that is out"
        raise RuntimeError(message)
    installed.send_chars(f"{passphrase}\n")
    hear(installed, "Welcome to NixOS", ASKS_ALONE)
    installed.crash()


def start_repaired(
    installer: QemuMachine,
    create_machine: Callable[..., QemuMachine],
    paths: dict[str, str],
    gone: str,
    served: dict[str, str],
) -> str:
    older = installer.state_dir / "older"
    if not older.exists():
        older.write_bytes(Path(paths["key"]).read_bytes())
        older.chmod(0o600)
    here = paths["disks"].replace(gone, "")
    changed = {"disks": here, "key": str(installer.state_dir / "newer")}
    installed = make_server(installer, create_machine, paths | changed)
    versions = []

    def then(*_: object) -> None:
        refuse(paths["ssh"], older)
        key = installer.state_dir / "key"
        versions.append(
            enter_pair(paths["ssh"], key, "readlink /run/current-system")
        )

    enter_server(installer, installed, paths, served, then)
    return versions[0]


def repair_pair(
    machine: QemuMachine,
    create_machine: Callable[..., QemuMachine],
    sizes: dict[str, int],
    paths: dict[str, str],
) -> None:
    make_disks(machine, sizes)
    machine.start()
    follow(machine, "Welcome to NixOS", BOOT)
    time.sleep(1)
    answers = serve("rossi/hosts", (QUICK, SLOW))
    passphrase = install_pair(machine, answers)
    machine.shutdown()

    machine.start()
    follow(machine, "Welcome to NixOS", BOOT)
    time.sleep(1)
    remove_quick(machine)
    change_key(machine, paths)
    repair_alone(machine, passphrase)
    machine.shutdown()

    quick = " -device nvme,drive=quick,serial=quick"
    slow = " -device ide-hd,drive=slow,bus=sata.0,serial=slow,rotation_rate=1"
    host = {CHECKS["host"]: "pair"}
    whole = SERVED | {ALIGNED: "in line"}
    ask_alone(machine, create_machine, paths, slow, passphrase)
    repaired = start_repaired(machine, create_machine, paths, quick, host)
    for gone, served in (("", whole), (slow, host)):
        found = start_repaired(machine, create_machine, paths, gone, served)
        differ(found, repaired)


def digest(machine: QemuMachine) -> str:
    pack = "tar --create --sparse --file=- quick slow | sha256sum"
    run = ("bash", "-o", "pipefail", "-c", pack)
    return subprocess.check_output(  # ruff: ignore[S603]  # The test writes it.
        run, cwd=machine.state_dir, text=True
    )


def copy_files(machine: QemuMachine) -> None:
    make_disks(machine, {"copy": 64})
    plug(machine, "copy", "copy")
    stick = f"{LINKS}/usb-{USB}_copy-0:0"
    name = machine.succeed(
        f"mkfs.vfat -I {stick} >&2; basename $(realpath {stick})"
    )
    said = read_console(machine).rpartition("one command at a time")[2]
    for line in re.findall(r"\n  (\w[^\r\n]*)", said):
        typed = line.replace("NAME", name.strip()).replace(
            "FOLDER", "@persist/keys"
        )
        machine.send_console(f"{typed}\n")
        time.sleep(1)
    kept = "/mnt/system/@persist/keys"
    machine.succeed(
        f"mount --mkdir {stick} /copied && diff -r /copied/keys {kept}"
    )
    machine.succeed("umount /copied")
    unplug(machine, "copy", "copy")


def open_pair(machine: QemuMachine, passphrase: str) -> None:
    before = digest(machine)
    machine.start()
    follow(machine, "Welcome to NixOS", BOOT)
    count = "awk '{ print $5, $12 }' /sys/block/{sd,nvme}*/stat"
    writes = machine.succeed(count)
    reply(machine, f"installer open; {ECHO}")
    answer(machine, "until it is right", passphrase[::-1])
    answer(machine, "opens nothing here", passphrase.upper())
    follow(machine, "When you have all you need", QUESTION)
    held = "cat /sys/block/md*/md/{sync_action,max_read_errors}"
    differ(machine.succeed(held).split(), ["frozen"] * 2 + ["1000000000"] * 2)
    for disk in ("nvme-QEMU_NVMe_Ctrl_quick_1", "ata-QEMU_HARDDISK_slow"):
        machine.succeed(f"test -b {LINKS}/{disk}")
        machine.fail(f"dd if=/dev/zero of={LINKS}/{disk} count=1 conv=nocreat")
    copy_files(machine)
    machine.send_console("exit\n")
    follow(machine, "installer ended: 0", QUESTION)
    machine.fail("dmsetup ls | grep 'look-\\|part-'")
    differ(machine.succeed(count), writes)
    machine.shutdown()
    differ(digest(machine), before)


def main(
    create_machine: Callable[..., QemuMachine],
    paths: dict[str, str],
    revision: str,
) -> None:
    with TemporaryDirectory() as name:
        folder = Path(name)
        variables = files(folder, paths)
        shipped = names(paths, variables)
        machine = create_machine(command(folder, paths, stick=False))
        rescue = create_machine(
            command(folder, paths, stick=True), name="rescue"
        )
        try:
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
            rescue.crash()
            machine.crash()
