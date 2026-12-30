# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import datetime as dt
import json
import math
import re
import subprocess  # ruff: ignore[S404]  # ssh and tar are programs.
import time
from contextlib import suppress
from pathlib import Path
from typing import TYPE_CHECKING

from steps import (
    BOOT,
    BUILD,
    CHECKS,
    COPIED,
    ECHO,
    ENDED,
    LINKS,
    NOTHING,
    OTHER,
    PORT,
    QUESTION,
    QUICK,
    SERVED,
    SLOW,
    TRUSTING,
    answer,
    check_mark,
    differ,
    enter_pair,
    enter_server,
    follow,
    give_password,
    hear,
    install_pair,
    make_disks,
    make_server,
    mark,
    reach_erase,
    read_console,
    reply,
    serve,
    slow_copies,
    switch,
)

if TYPE_CHECKING:
    from collections.abc import Callable

    from steps import Answers
    from test_driver.machine import QemuMachine

ASKS_ALONE = dt.timedelta(minutes=3)

CUTS = (("GNU GRUB", 0), ("GNU GRUB", 12), ("Welcome to NixOS", 0))
UNPLUGGED = "This one stopped answering"
USB = "QEMU_QEMU_HARDDISK"

ALIGNED = (
    f'timeout {COPIED} sh -c \'while systemctl is-active "monad-boot-align-*";'
    " do sleep 1; done' >/dev/null && echo in line"
)


def stops(machine: QemuMachine, *told: str) -> None:
    hear(machine, ENDED, BUILD)
    log = read_console(machine).rpartition(ECHO)[2]
    differ(re.findall(ENDED, log), ["1"])
    for text in told:
        _, found, log = log.partition(text)
        differ(found, text)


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
