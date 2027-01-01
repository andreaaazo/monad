# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import datetime as dt
import io
import json
import math
import random
import re
import shlex
import subprocess  # ruff: ignore[S404]  # ssh and tar are programs.
import tarfile
import time
from contextlib import suppress
from pathlib import Path
from typing import TYPE_CHECKING

from steps import (
    BOOT,
    BUILD,
    CHECKS,
    DONE,
    ENDED,
    LAST,
    NOTHING,
    QUESTION,
    SERIAL_LOGIN,
    answer,
    choose,
    differ,
    follow,
    give_password,
    greets,
    hear,
    interview,
    keep_passphrase,
    launch,
    read_console,
    read_run,
    reply,
    running,
    serve,
    stops,
    switch,
)
from typed import at_login

if TYPE_CHECKING:
    from collections.abc import Callable

    from steps import Answers
    from test_driver.machine import QemuMachine

UNREACHED = 255

ASKS_ALONE = dt.timedelta(minutes=3)

BIOS_SAYS = (
    "Many PCs that do so have UEFI too",
    "By BIOS this PC may start the server from disk 1 alone",
    r"put before any USB stick:\s+QEMU HARDDISK, 40 GB",
)
COPIED = 900
CUTS = (("GNU GRUB", 0), ("GNU GRUB", 12), ("Welcome to NixOS", 0))
LINKS = "/dev/disk/by-id"
OTHER = "nvme-QEMU_NVMe_Ctrl_other_1"
PORT = 2222
PRIVATE_FACTS = r"(?:[0-9a-f]{2}:){5}[0-9a-f]{2}|10\.0\.2\.\d+|\"serial\""
QUICK = "QEMU NVMe Ctrl, 42 GB, NVMe SSD, nvme-QEMU_NVMe_Ctrl_quick_1"
SLOWED = 20000
SLOW = "QEMU HARDDISK"
STICK = "Not in this list: the stick of this ISO"
TRUSTING = (
    *("-o", "StrictHostKeyChecking=no"),
    *("-o", "UserKnownHostsFile=/dev/null"),
)
UNLOCKED = "Start from this USB stick again"
UNPLUGGED = "This one stopped answering"
UNPROTECTED = "read all that the server opens"
USB = "QEMU_QEMU_HARDDISK"

STARTED_BY = "test -d /sys/firmware/efi && echo UEFI || echo BIOS"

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


def disks_of(machine: QemuMachine, host: str) -> dict:
    written = machine.succeed(
        "nix-instantiate --eval --strict --json"
        f" /root/monad/hosts/{host}/host.nix"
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


def mark(machine: QemuMachine, disk: str) -> None:
    machine.succeed(f"echo kept > {LINKS}/{disk}")


def check_mark(machine: QemuMachine, disk: str) -> None:
    line = machine.succeed(f"head --bytes=5 {LINKS}/{disk}")
    differ(line, "kept\n")


def reach_erase(
    machine: QemuMachine,
    host: str,
    answers: Answers = (),
    warned: str = UNLOCKED,
) -> str:
    launch(machine, f"installer install {host}")
    interview(machine, answers)
    answer(machine, warned, "y", BUILD)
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


def install_pair(
    machine: QemuMachine, answers: Answers = (), warned: str = UNLOCKED
) -> str:
    mark(machine, OTHER)
    slow_copies(machine)
    passphrase = reach_erase(machine, "pair", answers, warned)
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
    folder = "./hosts/pair"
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
    bios: bool = False,
    keep: bool = True,
) -> QemuMachine:
    folder = installer.state_dir
    for name in ("key", "variables"):
        (folder / name).write_bytes(Path(paths[name]).read_bytes())
        (folder / name).chmod(0o600)
    flash = "-drive if=pflash,format=raw,unit"
    image = "file" if keep else "snapshot=on,file.locking=off,file"
    firmware = (
        ",graphics=off"
        if bios
        else f" {flash}=0,readonly=on,file={paths['firmware']}"
        f" {flash}=1,{image}={folder}/variables"
    )
    return create_machine(
        f"{paths['emulator']} -machine q35,accel=kvm{firmware} -smp 2 -m 4096"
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
    with running(installed):
        hear(installed, "Welcome to NixOS", BOOT)
        for run, wanted in served.items():
            found = enter_pair(paths["ssh"], installer.state_dir / "key", run)
            differ(found, wanted)
        if then:
            then(installer, installed, paths)


def follow_last_screen(
    installer: QemuMachine, installed: QemuMachine, paths: dict[str, str]
) -> None:
    said = read_console(installer)
    key = installer.state_dir / "key"
    read_greeting(paths["ssh"], key)
    step = r"\s+ssh alice@ADDRESS (.+) \| tar -x (\S+) (\S+)\s"
    gives, *names = re.findall(step, said)[-1]
    differ(names, ["devices/pair.json", "hosts/pair"])
    bring_files(paths["ssh"], key, gives)

    facts = r"identity of pair: (SHA256:\S{43})\s+network card \S+: (MAC \S+)"
    shown = read_console(installed)
    told = (*re.findall(facts, said)[-1], ": 10.0.2.15")
    differ([fact for fact in told if fact not in shown], [])


def read_greeting(ssh: str, key: Path) -> None:
    trusting = shlex.join((ssh, "-i", str(key), "-p", str(PORT), *TRUSTING))
    heard = str(key.with_name("heard"))
    enters = at_login(trusting, "alice@127.0.0.1", heard)
    run = ("bash", "-o", "pipefail", "-c", enters)
    entered = subprocess.run(  # ruff: ignore[S603]  # The test writes it.
        run, check=False, stdout=subprocess.PIPE, text=True
    )
    greets(entered.stdout, "disks: whole")
    if ended := entered.returncode:
        message = f"the login ended with {ended}, after {entered.stdout!r}"
        raise AssertionError(message)


def bring_files(ssh: str, key: Path, gives: str) -> None:
    folder = key.with_name("folder")
    folder.mkdir()
    for _ in range(2):
        given = subprocess.run(  # ruff: ignore[S603]  # The test writes it.
            (
                *(ssh, "-i", str(key), "-p", str(PORT)),
                *(*TRUSTING, "alice@127.0.0.1", gives),
            ),
            check=True,
            stdout=subprocess.PIPE,
        ).stdout
        with tarfile.open(fileobj=io.BytesIO(given)) as files:
            files.extractall(folder, filter="data")
    held = {
        str(file.relative_to(folder)): file.read_text()
        for file in folder.rglob("*")
        if file.is_file()
    }
    names = ("facter.json", "host.nix", "key.pub")
    differ(
        sorted(held),
        ["devices/pair.json", *(f"hosts/pair/{name}" for name in names)],
    )
    carrier = json.loads(held.pop("devices/pair.json"))
    differ(carrier.pop("identity").split()[0], "ssh-ed25519")
    differ(carrier, {"address": "10.0.2.15", "version": 1})
    told = re.findall(PRIVATE_FACTS, "\n".join(held.values()), re.IGNORECASE)
    differ(told, [])


def enter_pair(ssh: str, key: Path, run: str) -> str:
    end = time.monotonic() + QUESTION.total_seconds()
    while True:
        done = subprocess.run(  # ruff: ignore[S603]  # The test writes them all.
            (
                *(ssh, "-i", str(key), "-p", str(PORT)),
                *(*TRUSTING, "alice@127.0.0.1", run),
            ),
            check=False,
            input="",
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
    interview(machine, serve((SLOW,)))
    answer(machine, "least is ready in", "installer prepare pair", BUILD)
    interview(machine, serve((QUICK, SLOW)))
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


def install_by_bios(
    machine: QemuMachine,
    create_machine: Callable[..., QemuMachine],
    sizes: dict[str, int],
    paths: dict[str, str],
) -> None:
    make_disks(machine, sizes)
    machine.start()
    follow(machine, "Welcome to NixOS", BOOT)
    time.sleep(1)
    install_pair(machine, serve((QUICK, SLOW)), UNPROTECTED)
    follow(machine, "installer ended: 0", BOOT)
    said = read_run(machine)
    differ([words for words in BIOS_SAYS if not re.search(words, said)], [])
    machine.shutdown()

    whole = make_server(machine, create_machine, paths, bios=True)
    enter_server(machine, whole, paths, SERVED | {STARTED_BY: "BIOS"})

    quick = " -device nvme,drive=quick,serial=quick"
    here = paths | {"disks": paths["disks"].replace(quick, "")}
    alone = make_server(machine, create_machine, here, bios=True, keep=False)
    gone = f"test -e {LINKS}/nvme-QEMU_NVMe_Ctrl_quick_1 || echo gone"
    enter_server(machine, alone, paths, {CHECKS["host"]: "pair", gone: "gone"})

    moved = make_server(machine, create_machine, paths)
    enter_server(machine, moved, paths, SERVED | {STARTED_BY: "UEFI"})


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
    reach_erase(machine, "twins", serve(disks))
    reply(machine, "erase")


def check_dead(
    machine: QemuMachine, installed: QemuMachine, reached: str
) -> None:
    follow(machine, reached, BUILD)
    switch(machine, "stop", "paused")
    with running(installed):
        hear(installed, NOTHING, BOOT)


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
    pull_medium(machine, "pair", serve((QUICK, SLOW)))
    pull_stick(machine, sizes)

    passphrase = reach_erase(machine, "pair")
    reply(machine, "erase")
    lose_disk(machine)
    check_mark(machine, OTHER)
    machine.shutdown()

    installed = make_server(machine, create_machine, paths)
    for reached, seconds in CUTS:
        with running(installed):
            hear(installed, reached, BOOT)
            time.sleep(seconds)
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
        launch(machine, "installer enroll pair")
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
        f"cp --recursive --no-preserve=mode {iso['data']} /root/monad",
        f"echo '{{ sshKeys.newer = \"{public}\"; }}'"
        " >/root/monad/people/alice/person.nix",
    )
    return str(newer)


def repair_alone(machine: QemuMachine, passphrase: str) -> None:
    launch(machine, "installer repair pair")
    answer(machine, "connect it, and start again", "y")
    answer(machine, "passphrase of this server, from your paper", passphrase)
    follow(machine, "those of its last version are used", BUILD)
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
    with running(installed):
        with suppress(AssertionError):
            hear(installed, "Welcome to NixOS", ASKS_ALONE)
            message = "the stick still opens the disk that is out"
            raise RuntimeError(message)
        installed.send_chars(f"{passphrase}\n")
        hear(installed, "Welcome to NixOS", ASKS_ALONE)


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
    answers = serve((QUICK, SLOW))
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
    launch(machine, "installer open")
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


UNITS = " ".join(
    f"--unit={unit}"
    for unit in (
        "monad-arrays.service",
        "monad-disks-return.service",
        "monad-disks-read.service",
        "systemd-cryptsetup@fast.service",
        "persist-fast.mount",
        "systemd-user-sessions.service",
        "serial-getty@ttyS0.service",
    )
)
SETTLED = (
    "shut=0; for i in $(seq 150); do"
    " if findmnt /persist/fast >/dev/null; then echo VERDICT open $i; break; fi;"
    " if [ $(systemctl is-active monad-disks-return) = active ]"
    " && [ $(systemctl is-active monad-disks-read) != activating ];"
    " then shut=$((shut + 1)); else shut=0; fi;"
    " if [ $shut -ge 15 ]; then echo VERDICT shut $i; break; fi; sleep 1; done;"
    " cat /proc/mdstat; monad-disks status;"
    f" journalctl --boot --no-pager --output=short-monotonic {UNITS};"
    " journalctl --boot --no-pager --output=short-monotonic --dmesg"
    " --grep='md/raid1|md: |md_|integrity' | tail --lines=40;"
    " echo BEFORE;"
    f" journalctl --boot=-1 --no-pager --output=short-monotonic {UNITS}"
    " | tail --lines=30; true"
)


def loop_cuts(
    machine: QemuMachine,
    create_machine: Callable[..., QemuMachine],
    sizes: dict[str, int],
    paths: dict[str, str],
    seed: int,
) -> None:
    began, dice = time.monotonic(), random.Random(seed)
    make_disks(machine, sizes)
    machine.start()
    follow(machine, "Welcome to NixOS", BOOT)
    time.sleep(1)
    slow_copies(machine)
    reach_erase(machine, "pair", serve((QUICK, SLOW)))
    reply(machine, "erase")
    lose_disk(machine)
    machine.shutdown()

    installed = make_server(machine, create_machine, paths)
    for reached, seconds in CUTS[:2]:
        with running(installed):
            hear(installed, reached, BOOT)
            time.sleep(seconds)
    folder = machine.state_dir
    kept = (folder / "variables").read_bytes()
    over = paths["disks"].replace("format=raw,file=", "format=qcow2,file=try-")
    tried = make_server(machine, create_machine, paths | {"disks": over})
    image = str(Path(paths["emulator"]).with_name("qemu-img"))
    reds: list[tuple[int, float, str]] = []
    turns = 0
    while time.monotonic() - began < 41 * 60:
        (folder / "variables").write_bytes(kept)
        for name in sizes:
            (folder / f"try-{name}").unlink(missing_ok=True)
            subprocess.run(
                (image, "create", "-q", "-f", "qcow2", "-F", "raw", "-b")
                + (str(folder / name), str(folder / f"try-{name}")),
                check=True,
            )
        wait = 0.0 if turns % 2 else dice.uniform(0, 3)
        if turns:
            with running(tried):
                hear(tried, "Welcome to NixOS", BOOT)
                time.sleep(wait)
        with running(tried):
            hear(tried, "Welcome to NixOS", BOOT)
            said = enter_pair(paths["ssh"], folder / "key", SETTLED)
        verdict = re.findall("VERDICT (.*)", said) or ["late"]
        print(f"TURN {turns} cut {wait:.3f} s after: {verdict[0]}")
        if turns < 4 or not verdict[0].startswith("open"):
            print(f"TURN {turns} SAID\n{said}\nTURN {turns} END")
        if not verdict[0].startswith("open"):
            reds.append((turns, round(wait, 3), verdict[0]))
        turns += 1
    message = f"LOOP {seed}: {len(reds)} red of {turns}: {reds}"
    raise AssertionError(message)
