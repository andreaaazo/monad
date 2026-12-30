# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import re
import shlex
import shutil
import time
from contextlib import suppress
from dataclasses import dataclass
from datetime import UTC, datetime
from pathlib import Path
from queue import Empty
from typing import TYPE_CHECKING

if TYPE_CHECKING:
    from collections.abc import Callable

    from test_driver.machine import QemuMachine

DISKS = ("empty0.qcow2", "empty1.qcow2")
NAMES = ("/dev/disk/by-id/virtio-a", "/dev/disk/by-id/virtio-b")
OTHER = "/dev/disk/by-id/virtio-other"
DEVICE = "/dev/disk/by-id/virtio-esp"
ESP = "/boot"
KEYS = "keys"
ENROLLED = "/root/enrolled.fd"
ARCHIVE = "/root/keys.tar"
STICK = "/dev/disk/by-id/virtio-stick"
ROOTS = "/nix/var/nix/gcroots/monad-boot"
GAP = 2048
SBCTL = "/root/sbctl.conf"
SECURE_BOOT = (
    "/sys/firmware/efi/efivars/SecureBoot-8be4df61-93ca-11d2-aa0d-00e098032b8c"
)
COUNTDOWN = re.compile(r"automatically in (\d+)s")
ENTRY = re.compile(r"Boot[0-9A-F]{4}[* ] monadOS(\s|$)")
GRUB_ERROR = re.compile(r"error: [\w/.-]+\.c:[^\n]*")
INSMOD = re.compile(r"^\s*insmod\s+(\S+)", re.MULTILINE)
RECOVERY = re.compile(r"Recovery passphrase[^:]*: ([a-z-]+)")
BIOS_ONLY = frozenset({"vbe"})

SIGNATURE = -1
REFUSED = 65
IN_A_ROW = 3
RESTARTS = "journalctl --quiet --boot --unit=monad-boot-restarts"

CUT = r"(?:\[ *\d+\.\d{6}\] .*\n)*"
QUERY = "Starting password query on /dev/ttyS0"
RECENT = 4000
UNLOCKS = "disko"
START_ID = "cat /proc/sys/kernel/random/boot_id"
STICK_IMAGE = "empty2.qcow2"
PERSON, TYPED = "alice", "trial"
STARTS = 4
PERSISTED = (
    "mkdir --parents --mode=0700 /persist/keys /persist/passwords",
    f"mkpasswd {TYPED} >/persist/passwords/{PERSON}",
    "ssh-keygen -qt ed25519 -N '' -C '' -f /persist/keys/ssh_host_ed25519_key",
)
SSH = (
    "ssh -F none -o BatchMode=yes -o ConnectTimeout=3 -o IdentitiesOnly=yes"
    " -o StrictHostKeyChecking=no -i /etc/key"
)

WRITES = "NIXOS_INSTALL_BOOTLOADER=1 {}/bin/switch-to-configuration boot"
ACTIVATION = "nixos-rebuild-switch-to-configuration.service"
PROFILE = "/nix/var/nix/profiles/system"
LOCK = "/run/nixos/switch-to-configuration.lock"
HUNG = "a switch did not end"
UNWRITTEN = "{} runs, and no switch wrote it on a disk"
UNSTARTED = "a version on trial did not start"
FAULTS = {
    "cable": "Connection timed out",
    "key": "Permission denied (publickey)",
    "sudo": "sudo must be owned by uid 0",
}


@dataclass(frozen=True)
class Versions:
    target: str
    template: str
    first: str
    second: str


@dataclass(frozen=True)
class Boot(Versions):
    seal: str
    modules: str
    efibootmgr: str
    editenv: str
    older: str
    first_menu: str
    second_menu: str


@dataclass(frozen=True)
class Server(Versions):
    script: str
    stick: str
    partitions: tuple[str, ...]
    editenv: str
    efibootmgr: str
    nh: str
    closure: str
    wait: int
    minutes: int


@dataclass(frozen=True)
class Remote:
    readme: str
    commit: str
    key: str
    tools: str


@dataclass(frozen=True)
class Build:
    flake: str
    tools: str


def make_keys(installer: QemuMachine, boot: Versions) -> Path:
    keys = boot.target
    guid = f"$(cat {keys}/GUID)"
    installer.succeed(
        f"mkdir --parents --mode=0700 {keys}/gnupg",
        "printf 'keydir: %s\\nguid: %s\\nfiles_db: %s\\nbundles_db: %s\\n'"
        f" {keys}/keys {keys}/GUID {keys}/files.json {keys}/bundles.json"
        f" >{SBCTL}",
        f"sbctl --config {SBCTL} create-keys",
        f"gpg --homedir {keys}/gnupg --batch --passphrase ''"
        " --quick-gen-key 'monadOS boot' rsa4096 sign never",
        f"gpg --homedir {keys}/gnupg --batch --export --output {keys}/grub.pub",
        f"gpgconf --homedir {keys}/gnupg --kill all",
        f"rm --force -- {keys}/gnupg/S.*",
        f"tar --create --file {ARCHIVE} --directory {Path(keys).parent}"
        f" {Path(keys).name}",
        f"virt-fw-vars --input {boot.template} --output {ENROLLED} --sb"
        f" --set-pk {guid} {keys}/keys/PK/PK.pem"
        f" --add-kek {guid} {keys}/keys/KEK/KEK.pem"
        f" --add-db {guid} {keys}/keys/db/db.pem",
    )
    installer.copy_from_machine(ARCHIVE, KEYS)
    installer.copy_from_machine(ENROLLED, KEYS)
    return installer.out_dir / KEYS


def install(installer: QemuMachine, monados: QemuMachine, boot: Boot) -> Path:
    installer.start()
    installer.wait_for_unit("multi-user.target")
    keys = make_keys(installer, boot)
    installer.succeed(
        f"echo 'type=uefi' | sfdisk --label gpt {OTHER}",
        f"echo 'type=uefi' | sfdisk --label gpt {DEVICE}",
        "udevadm settle",
        f"mkfs.vfat -n OTHER {OTHER}-part1",
        "udevadm control --stop-exec-queue",
        f"mkfs.vfat -F 32 -n ESP {DEVICE}-part1",
        f"mount --mkdir --types vfat {DEVICE}-part1 {ESP}",
        "udevadm control --start-exec-queue",
        f"{boot.first}/bin/switch-to-configuration boot",
        f"mount --mkdir --types vfat {OTHER}-part1 /mnt/other",
        "mkdir /mnt/other/monados",
        f"cp {ESP}/monados/boot.cfg {ESP}/monados/boot.cfg.sig"
        " /mnt/other/monados",
        "umount /mnt/other",
        f"umount {ESP}",
    )
    installer.shutdown()
    for disk in DISKS:
        shutil.copyfile(installer.state_dir / disk, monados.state_dir / disk)
    return keys


def give_keys(machine: QemuMachine, boot: Boot, keys: Path) -> None:
    status, _ = machine.execute(f"test -d {boot.target}")
    if status != 0:
        parent = Path(boot.target).parent
        machine.copy_from_host(str(keys / Path(ARCHIVE).name), ARCHIVE)
        machine.succeed(
            f"mkdir --parents {parent}",
            f"tar --extract --file {ARCHIVE} --directory {parent}",
            f"chmod --recursive go-rwx {boot.target}",
        )


def start(machine: QemuMachine) -> None:
    machine.start()
    machine.wait_for_unit("multi-user.target")


def started(machine: QemuMachine, boot: Versions) -> tuple[str, bool]:
    words = machine.succeed("cat /proc/cmdline").split()
    if not words or not words[0].startswith("BOOT_IMAGE="):
        message = f"GRUB did not start this kernel: {words}"
        raise AssertionError(message)
    versions = {"first": boot.first, "second": boot.second}
    for name, toplevel in versions.items():
        if f"init={toplevel}/init" in words:
            return name, "/monados/" in words[0]
    message = f"no version of the test started: {words}"
    raise AssertionError(message)


def expect(
    machine: QemuMachine, boot: Versions, wanted: tuple[str, bool], case: str
) -> None:
    got = started(machine, boot)
    if got != wanted:
        where = {False: "the menu", True: "a slot"}
        message = (
            f"{case}: {got[0]} from {where[got[1]]} started,"
            f" not {wanted[0]} from {where[wanted[1]]}"
        )
        raise AssertionError(message)
    errors = GRUB_ERROR.findall(machine.get_console_log())
    if not wanted[1] and errors:
        message = f"{case}: GRUB printed {errors}"
        raise AssertionError(message)


def cut(
    machine: QemuMachine,
    boot: Boot,
    steps: list[str],
    done: int,
    toward: tuple[str, str],
) -> None:
    toplevel, menu = toward
    machine.succeed(f"rm --force {ESP}/grub/grub.cfg.sig")
    if done >= 0:
        machine.succeed(
            f"test $(grep --count monad-boot-seal {menu}) -eq 1",
            f"grep --invert-match monad-boot-seal {menu} >/tmp/menu",
            f"bash /tmp/menu {toplevel}",
        )
    if done > 0:
        machine.succeed(
            f"{boot.seal} --bootspec {toplevel}/boot.json"
            f" {' '.join(steps[:done])}"
        )
    machine.succeed("sync")
    machine.crash()


def wanted(steps: list[str], done: int, *, secure: bool) -> tuple[str, bool]:
    if done == SIGNATURE:
        return "first", secure
    if secure and done <= steps.index("commit"):
        return "first", True
    return "second", False


def described(steps: list[str], done: int) -> str:
    if done == SIGNATURE:
        return "the signature of the menu removed"
    if done == 0:
        return "the menu written"
    return f"the menu written, then {', '.join(steps[:done])}"


def secure_boot(machine: QemuMachine, mode: str) -> None:
    state = machine.succeed(
        f"od --address-radix=n --format=u1 --skip-bytes=4 --read-bytes=1"
        f" {SECURE_BOOT}"
    ).strip()
    if state != {"on": "1", "off": "0"}[mode]:
        message = f"Secure Boot reads {state}, not {mode}"
        raise AssertionError(message)


def loads_only_image_modules(machine: QemuMachine, boot: Boot) -> None:
    menu = machine.succeed(f"cat {ESP}/grub/grub.cfg")
    missing = set(INSMOD.findall(menu)) - BIOS_ONLY - set(boot.modules.split())
    if missing:
        message = (
            f"NixOS's menu loads modules the image lacks: {sorted(missing)}"
        )
        raise AssertionError(message)


def stale_entry(machine: QemuMachine, boot: Boot) -> None:
    machine.succeed(
        f"{boot.efibootmgr} --create --disk {OTHER} --part 1 --label monadOS"
        " --loader '\\EFI\\monados\\grubx64.efi'",
        f"{boot.first}/bin/switch-to-configuration boot",
    )
    partuuid = machine.succeed(
        f"lsblk --noheadings --nodeps --output PARTUUID {DEVICE}-part1"
    )
    ours = [
        line.lower()
        for line in machine.succeed(boot.efibootmgr).splitlines()
        if ENTRY.match(line)
    ]
    if len(ours) != 1 or partuuid.strip().lower() not in ours[0]:
        message = f"after a rebuild the entries monadOS are {ours}"
        raise AssertionError(message)


def newest_first(machine: QemuMachine, boot: Boot, mode: str) -> None:
    machine.succeed(f"{boot.second}/bin/switch-to-configuration boot")
    cut(machine, boot, [], 0, (boot.first, boot.first_menu))
    start(machine)
    expect(
        machine,
        boot,
        ("second", True) if mode == "on" else ("first", False),
        f"Secure Boot {mode}, the second version the newest slot, cut with"
        " the menu of the first written",
    )


def older(machine: QemuMachine, boot: Boot, mode: str) -> None:
    environment = f"{ESP}/grub/grubenv"
    machine.succeed(
        f"mkdir --parents $(dirname {PROFILE})",
        f"ln --symbolic --no-target-directory {boot.first} {PROFILE}-1-link",
        f"{boot.second}/bin/switch-to-configuration boot",
        f"{boot.editenv} {environment} create",
        f"{boot.editenv} {environment} set 'next_entry={boot.older}>0>0'",
        f"{boot.seal} files",
        "sync",
    )
    machine.shutdown()
    start(machine)
    expect(
        machine,
        boot,
        ("first", False),
        f"Secure Boot {mode}, the first version from the submenu of older"
        " versions",
    )


def run(
    machine: QemuMachine, boot: Boot, mode: str, variables: Path, keys: Path
) -> None:
    shutil.copyfile(variables, machine.efi_vars_path)
    start(machine)
    give_keys(machine, boot, keys)
    secure_boot(machine, mode)
    expect(machine, boot, ("first", False), f"Secure Boot {mode}, installed")
    loads_only_image_modules(machine, boot)
    if mode == "on":
        stale_entry(machine, boot)

    steps = machine.succeed(f"{boot.seal} --steps").split()
    for done in range(SIGNATURE, len(steps) + 1):
        machine.succeed(f"{boot.first}/bin/switch-to-configuration boot")
        cut(machine, boot, steps, done, (boot.second, boot.second_menu))
        start(machine)
        expect(
            machine,
            boot,
            wanted(steps, done, secure=mode == "on"),
            f"Secure Boot {mode}, cut with {described(steps, done)}",
        )

    newest_first(machine, boot, mode)
    older(machine, boot, mode)

    for _ in range(2):
        machine.succeed(f"{boot.first}/bin/switch-to-configuration boot")
    machine.crash()
    start(machine)
    version, _ = started(machine, boot)
    if version != "first":
        message = (
            f"Secure Boot {mode}: a rebuild with no change started {version}"
        )
        raise AssertionError(message)
    machine.shutdown()


def main(installer: QemuMachine, monados: QemuMachine, boot: Boot) -> None:
    keys = install(installer, monados, boot)
    for mode, variables in (
        ("on", keys / Path(ENROLLED).name),
        ("off", Path(boot.template)),
    ):
        run(monados, boot, mode, variables, keys)


def install_server(
    installer: QemuMachine, server: Server, *prepared: str
) -> tuple[Path, str]:
    installer.start()
    installer.wait_for_unit("multi-user.target")
    installer.succeed(
        f"sgdisk --new=1:0:+1M --partition-guid=1:{server.stick} {STICK}",
        "udevadm settle",
        f"dd if=/dev/urandom of={STICK}-part1 bs=1M count=1 status=none",
    )
    said = installer.succeed(f"IN_DISKO_TEST=1 {server.script}")
    installer.succeed(
        f"mkdir --parents /boot /persist {ROOTS} /mnt{ROOTS}",
        "mount --rbind /mnt/boot /boot",
        "mount --bind /mnt/persist /persist",
        f"mount --bind /mnt{ROOTS} {ROOTS}",
    )
    for partition in server.partitions:
        starts = installer.succeed(
            f"disk=$(lsblk --noheadings --output PKNAME"
            f" $(findmnt --noheadings --output SOURCE {partition}));"
            " cat /sys/block/$disk/$disk*/start"
        ).split()
        if min(map(int, starts)) != GAP:
            message = f"the disk of {partition} has partitions at {starts}"
            raise AssertionError(message)
    keys = make_keys(installer, server)
    installer.succeed(*prepared, WRITES.format(server.first), "sync")
    installer.shutdown()
    return keys, said


def keep(source: Path, target: Path) -> None:
    target.mkdir(exist_ok=True)
    for image in source.glob("empty*.qcow2"):
        shutil.copyfile(image, target / image.name)


def entries(machine: QemuMachine, server: Server, *wanted: str) -> None:
    said = machine.succeed(server.efibootmgr)
    found = sorted(
        re.findall(r"^Boot.{4}[* ] (monadOS \d+)", said, re.MULTILINE)
    )
    if found != [f"monadOS {n}" for n in wanted]:
        message = f"the firmware holds the entries {found}, not {wanted}"
        raise AssertionError(message)


def mounted(machine: QemuMachine, *places: str, kind: str = "vfat") -> None:
    for place in places:
        machine.wait_until_succeeds(
            f"findmnt --types {kind} --mountpoint {place}", timeout=60
        )


def slot_of(server: Server, disk: int, version: str) -> str:
    return (
        f"$(for slot in {server.partitions[disk]}/monados/?; do"
        f" {server.editenv} $slot/parameters list"
        f" | grep --line-regexp toplevel={version} >&2 && echo $slot;"
        " done; true)"
    )


def damage(
    machine: QemuMachine, server: Server, disk: int, version: str
) -> None:
    machine.succeed(f"echo X >>{slot_of(server, disk, version)}/initrd")


def aligned(
    machine: QemuMachine, *disks: int, end: str = "Deactivated successfully"
) -> None:
    for n in disks:
        machine.wait_until_succeeds(
            f"journalctl --boot --quiet --unit monad-boot-align-{n} --grep"
            f" '{end}'",
            timeout=60,
        )


def in_line(machine: QemuMachine, server: Server, disk: int) -> None:
    aligned(machine, *range(len(server.partitions)))
    for version in (server.first, server.second):
        machine.succeed(
            f"slot={slot_of(server, disk, version)};"
            f" test $(readlink {ROOTS}/{disk}-${{slot: -1}}) = {version}"
        )
    entries(machine, server, "0", "1")


def whole(machine: QemuMachine) -> None:
    state = "/sys/block/md_system/md"
    machine.wait_until_succeeds(
        f"grep -qx 0 {state}/degraded && grep -qx idle {state}/sync_action",
        timeout=120,
    )


def update_with_a_dead_disk(machine: QemuMachine, server: Server) -> None:
    machine.succeed(
        f"{server.first}/bin/switch-to-configuration boot",
        "echo 1 > /sys/block/$(basename $(realpath"
        " /dev/disk/by-id/virtio-a))/device/../remove",
    )
    said = machine.succeed(WRITES.format(server.second) + " 2>&1")
    if "disk 0 is left out: /dev/" not in said or "disk 1 is left" in said:
        message = f"the update names no disk, or the wrong one: {said}"
        raise AssertionError(message)
    entries(machine, server, "1")
    machine.succeed(
        f"nix-store --load-db <{server.closure}/registration",
        f"{server.nh} clean all --no-gc --keep 1",
        "nix-store --gc --print-roots >/tmp/live",
        f"grep --fixed-strings '\"{ROOTS}/1-b\" -> {server.second}' /tmp/live",
        f"grep --fixed-strings '\"{ROOTS}/0-a\" -> {server.first}' /tmp/live",
        "sync",
    )


def start_from_each_disk(
    machine: QemuMachine, server: Server, kept: Path
) -> None:
    for disk in DISKS:
        keep(kept, machine.state_dir)
        (machine.state_dir / disk).unlink()
        start(machine)
        expect(machine, server, ("first", True), f"a blank disk for {disk}")
        machine.crash()


def update_while_md_lacks_a_disk(
    machine: QemuMachine, server: Server, kept: Path
) -> None:
    keep(kept, machine.state_dir)
    start(machine)
    mounted(machine, *server.partitions)
    aligned(machine, *range(len(server.partitions)))
    out = "/dev/mapper/integrity-system-0"
    machine.succeed(f"mdadm /dev/md/system --fail {out} --remove {out}")
    said = machine.succeed(WRITES.format(server.second) + " 2>&1")
    if "disk 0 is left out: md " not in said or "disk 1 is left" in said:
        message = f"the update names no disk, or the wrong one: {said}"
        raise AssertionError(message)
    entries(machine, server, "1")
    taken = f'test -n "{slot_of(server, 0, server.second)}"'
    machine.fail(taken)
    machine.succeed("systemctl restart monad-disks-return")
    whole(machine)
    machine.succeed("systemctl restart monad-boot-align-0")
    machine.wait_until_fails(
        "systemctl is-active monad-boot-align-0", timeout=60
    )
    machine.succeed(taken)
    in_line(machine, server, 0)
    machine.crash()


def update_without_a_disk(
    machine: QemuMachine, server: Server, kept: Path
) -> None:
    newest = server.partitions[1]
    keep(kept, machine.state_dir)
    start(machine)
    mounted(machine, *server.partitions)
    update_with_a_dead_disk(machine, server)
    machine.crash()
    old = machine.state_dir / DISKS[0]
    old.rename(aside := machine.state_dir / "old.qcow2")
    start(machine)
    expect(machine, server, ("second", True), "updated with a dead disk")
    waits = COUNTDOWN.findall(machine.get_console_log())
    if max(map(int, waits)) != server.wait:
        message = f"the menu waits {waits} s, not those of the newest version"
        raise AssertionError(message)
    aligned(machine, 1)
    entry = re.findall(
        r"^Boot(.{4})[* ] monadOS",
        machine.succeed(server.efibootmgr),
        re.MULTILINE,
    )
    machine.succeed(
        f"rm {newest}/EFI/BOOT/BOOTX64.EFI",
        f"{server.efibootmgr} --bootnum {entry[0]} --delete-bootnum",
    )
    machine.shutdown()
    aside.replace(old)


def old_disk_back(machine: QemuMachine, server: Server) -> None:
    start(machine)
    expect(machine, server, ("second", True), "started by the old disk")
    whole(machine)
    in_line(machine, server, 0)
    machine.shutdown()
    (machine.state_dir / DISKS[1]).unlink()
    start(machine)
    expect(machine, server, ("second", True), "the disk that was old, alone")


def blank_disk_back(
    machine: QemuMachine, server: Server, recovery: str
) -> None:
    disk = "/dev/disk/by-id/virtio-"
    old, blank = server.partitions
    machine.wait_until_succeeds("test -e /dev/mapper/fast-0", timeout=60)
    machine.succeed(
        f"echo {recovery} | script --quiet --return --command"
        f" 'monad-disks replace {disk}dead {disk}b' /dev/null || test $? -eq 3"
    )
    in_line(machine, server, 1)
    machine.succeed(f"rm --recursive {old}/EFI")
    damage(machine, server, 0, server.second)
    machine.shutdown()
    (machine.state_dir / DISKS[0]).rename(aside := machine.state_dir / "aside")
    shutil.copyfile(machine.state_dir / DISKS[1], machine.state_dir / "new")
    start(machine)
    expect(machine, server, ("second", True), "the blank disk, alone")
    machine.crash()
    aside.replace(machine.state_dir / DISKS[0])
    (machine.state_dir / "new").replace(machine.state_dir / DISKS[1])
    start(machine)
    expect(machine, server, ("second", True), "started by the blank disk")
    mounted(machine, old, blank)
    in_line(machine, server, 0)
    machine.succeed(
        f"test -e {old}/EFI/BOOT/BOOTX64.EFI",
        "cmp"
        f" {slot_of(server, 0, server.second)}/initrd"
        f" {slot_of(server, 1, server.second)}/initrd",
    )
    for disk in range(len(server.partitions)):
        damage(machine, server, disk, server.second)
    machine.shutdown()
    start(machine)
    expect(machine, server, ("first", True), "each newest copy damaged")
    machine.shutdown()


def installed(
    installer: QemuMachine, machine: QemuMachine, server: Server
) -> tuple[Path, str]:
    keys, said = install_server(installer, server)
    keep(installer.state_dir, machine.state_dir)
    shutil.copyfile(keys / Path(ENROLLED).name, machine.efi_vars_path)
    start(machine)
    secure_boot(machine, "on")
    expect(machine, server, ("first", True), "a server just installed")
    mounted(machine, *server.partitions)
    aligned(machine, *range(len(server.partitions)))
    machine.succeed(f"{server.first}/bin/switch-to-configuration boot")
    entries(machine, server, "0", "1")
    machine.shutdown()
    kept = machine.state_dir / "kept"
    keep(machine.state_dir, kept)
    return kept, RECOVERY.findall(said)[0]


def run_apart(
    machines: tuple[QemuMachine, QemuMachine],
    server: Server,
    kept: Path,
    apart: Path,
) -> None:
    for disk, machine in enumerate(machines):
        keep(kept, machine.state_dir)
        (machine.state_dir / DISKS[1 - disk]).unlink()
        machine.start()
        hear(machine, "waiting up to 90 seconds", 60)
    apart.mkdir()
    for disk, machine in enumerate(machines):
        machine.wait_for_unit("multi-user.target")
        mounted(machine, server.partitions[disk])
        aligned(machine, disk)
        machine.succeed(f"echo {disk} >/persist/disk", "sync")
        if disk:
            machine.succeed(WRITES.format(server.second), "sync")
        machine.shutdown()
        shutil.copyfile(machine.state_dir / DISKS[disk], apart / DISKS[disk])


def runs_from(
    machine: QemuMachine,
    server: Server,
    disk: int,
    why: str,
    end: str = "Deactivated successfully",
) -> tuple[int, int]:
    mounted(machine, *server.partitions)
    aligned(machine, disk, end=end)
    ran, reason, turn, started = machine.succeed(
        "cat /persist/disk /run/monad-disks-start",
        f"{server.editenv} {server.partitions[disk]}/monados/turn list"
        " | grep '^turn='",
        "stat --format=%Y /run/monad-disks-start",
    ).split()
    if [ran, reason] != [str(disk), why]:
        message = f"disk {ran} runs, by {reason}: not {disk}, by {why}"
        raise AssertionError(message)
    return int(turn.removeprefix("turn=")), int(started)


def told(machine: QemuMachine, *words: str) -> str:
    _, status = machine.execute("runuser --user nobody -- monad-disks status")
    for word in words:
        if word not in status:
            message = f"the status does not say {word}: {status}"
            raise AssertionError(message)
    return status


def lose_the_clock(machine: QemuMachine, server: Server, turn: int) -> None:
    machine.succeed(
        "hwclock --set --utc --noadjfile --date='2000-01-01 00:00:00'", "sync"
    )
    machine.reboot()
    machine.wait_for_unit("multi-user.target")
    lost, _ = runs_from(machine, server, 1, "version")
    if lost != turn + 1:
        message = f"with a clock at zero the number is {lost}, after {turn}"
        raise AssertionError(message)


def set_the_clock(machine: QemuMachine, server: Server) -> int:
    status = told(
        machine,
        "the clock had lost the time when",
        "run sudo systemctl reboot, but only once the clock is right",
    )
    command = status.split("wrong, run ")[1].split(", with the time")[0]
    machine.fail(command)
    now = datetime.now(UTC).strftime("%Y-%m-%d %H:%M:%S")
    machine.succeed(command.replace("YYYY-MM-DD HH:MM", now))
    if "it still says" in told(machine, "the last line of the menu"):
        message = "the clock is right, and the status asks to set it again"
        raise AssertionError(message)
    machine.reboot()
    machine.wait_for_unit("multi-user.target")
    turn, started = runs_from(machine, server, 1, "version")
    if turn != started:
        message = f"once the clock is set the number is {turn}, not {started}"
        raise AssertionError(message)
    return turn


def hear(machine: QemuMachine, sentence: str, seconds: float) -> None:
    wanted = CUT.join(map(re.escape, sentence))
    said, end = "", time.monotonic() + seconds
    with machine.nested(f"waiting for {sentence} on the console"):
        while not re.search(wanted, said):
            if time.monotonic() > end:
                message = f"the console never said {sentence}"
                raise AssertionError(message)
            with suppress(Empty):
                line = machine.last_lines.get(timeout=1)
                said = f"{said}{line}\n"[-RECENT:]


def start_from_the_menu(machine: QemuMachine) -> None:
    machine.start()
    hear(machine, "GNU GRUB", 60)
    machine.send_key("end")
    machine.send_key("ret")
    hear(machine, "GNU GRUB", 60)
    machine.send_key("home")
    machine.send_key("ret")
    machine.wait_for_unit("multi-user.target")


def choose_the_other_disk(machine: QemuMachine, server: Server) -> None:
    machine.start(allow_reboot=True)
    machine.wait_for_unit("multi-user.target")
    turn, started = runs_from(machine, server, 1, "version")
    if turn != started:
        message = f"the number of a start is {turn}, not its time, {started}"
        raise AssertionError(message)
    entry = machine.succeed(
        f"findmnt --noheadings --output PARTUUID {server.partitions[0]}"
    )
    told(
        machine,
        f"in use: {NAMES[1]}; last written ",
        "taken for the version that the menu started",
        f"set aside: {NAMES[0]}, last written ",
        f"; in the menu, Disk {entry[:8]}\n",
    )
    lose_the_clock(machine, server, turn)
    last = set_the_clock(machine, server)
    damage(machine, server, 0, server.first)
    machine.shutdown()
    start_from_the_menu(machine)
    expect(machine, server, ("first", True), "a disk chosen in the menu")
    turn, _ = runs_from(machine, server, 0, "menu", "disk 0 lacks a whole copy")
    if turn != -(last + 1):
        message = f"the number of the disk chosen is {turn}, beside {last}"
        raise AssertionError(message)
    told(machine, "for this time alone", "taken by hand, in the menu")
    machine.succeed(WRITES.format(server.second), "sync")
    machine.crash()
    machine.start(allow_reboot=True)
    turn, _ = runs_from(machine, server, 1, "version")
    told(machine, f"{NAMES[0]} was written after the disk in use")
    lose_the_clock(machine, server, turn)
    machine.shutdown()


def start_without_the_other(machine: QemuMachine) -> None:
    (machine.state_dir / DISKS[1]).rename(machine.state_dir / "away")
    machine.start()
    hear(machine, "waiting up to 90 seconds", 60)


def go_on_after_the_other_died(machine: QemuMachine, server: Server) -> None:
    machine.wait_for_unit("multi-user.target")
    mounted(machine, server.partitions[0])
    aligned(machine, 0)
    machine.shutdown()
    (machine.state_dir / "away").rename(machine.state_dir / DISKS[1])
    start(machine)
    runs_from(machine, server, 0, "version")
    told(machine, f"{NAMES[1]} last ran with a clock that had lost")
    for version in (server.first, server.second):
        damage(machine, server, 0, version)
    machine.shutdown()
    start(machine)
    runs_from(machine, server, 0, "version")
    machine.shutdown()


def keep_the_disk_chosen(machine: QemuMachine, server: Server) -> None:
    start_from_the_menu(machine)
    runs_from(machine, server, 0, "menu")
    machine.succeed(
        "sysctl dev.raid.speed_limit_min=1000 dev.raid.speed_limit_max=1000",
        '(timeout 120 sh -c \'until grep -q "Type erase" /run/asks;'
        " do sleep 0.1; done'; echo erase) | script --quiet --return --flush"
        f" --command 'monad-disks keep {NAMES[0]}' /run/asks",
        "grep --line-regexp recover /sys/block/md_system/md/sync_action",
    )
    machine.crash()
    start(machine)
    runs_from(machine, server, 0, "version")
    whole(machine)
    machine.shutdown()
    start(machine)
    runs_from(machine, server, 0, "version")
    expect(machine, server, ("first", True), "the disk that was kept")
    aligned(machine, 1, end="disk 1 is left alone")
    machine.succeed(WRITES.format(server.second), "sync")
    machine.shutdown()
    start(machine)
    in_line(machine, server, 1)
    machine.shutdown()


def halves(
    installer: QemuMachine,
    machine: QemuMachine,
    beside: QemuMachine,
    server: Server,
) -> None:
    kept, _ = installed(installer, machine, server)
    shutil.copyfile(machine.efi_vars_path, beside.efi_vars_path)
    apart = machine.state_dir / "apart"
    try:
        run_apart((beside, machine), server, kept, apart)
        keep(apart, machine.state_dir)
        choose_the_other_disk(machine, server)
        start_without_the_other(machine)
        keep(apart, beside.state_dir)
        keep_the_disk_chosen(beside, server)
        go_on_after_the_other_died(machine, server)
    finally:
        beside.crash()


def alone(installer: QemuMachine, machine: QemuMachine, server: Server) -> None:
    kept, _ = installed(installer, machine, server)
    start_from_each_disk(machine, server, kept)
    update_while_md_lacks_a_disk(machine, server, kept)


def servers(
    installer: QemuMachine, machine: QemuMachine, server: Server
) -> None:
    kept, recovery = installed(installer, machine, server)
    update_without_a_disk(machine, server, kept)
    old_disk_back(machine, server)
    blank_disk_back(machine, server, recovery)


def typed_by_hand(machine: QemuMachine, server: Server, recovery: str) -> None:
    stick = machine.state_dir / STICK_IMAGE
    stick.rename(aside := machine.state_dir / "aside")
    machine.start()
    for typed in (*("wrong",) * 4, recovery):
        hear(machine, QUERY, 90)
        machine.send_console(f"{typed}\n")
    machine.wait_for_unit("multi-user.target")
    expect(machine, server, ("first", True), "the right passphrase, the fifth")
    machine.shutdown()
    aside.replace(stick)


def panic(machine: QemuMachine, then: str) -> None:
    machine.execute("echo c >/proc/sysrq-trigger", check_output=False)
    hear(machine, then, 60)


def panic_and_stay_off(machine: QemuMachine, server: Server) -> None:
    machine.start(allow_reboot=True)
    machine.wait_for_unit("multi-user.target")
    machine.succeed(WRITES.format(server.second), "sync")
    for _ in range(IN_A_ROW):
        panic(machine, "Rebooting in 10 seconds")
        machine.connected = False
        machine.wait_for_unit("multi-user.target")
        expect(machine, server, ("second", True), "a restart after a panic")
    machine.succeed(f"{RESTARTS} --grep 'The next panic stops this server'")
    panic(machine, "end Kernel panic")
    machine.crash()
    start(machine)
    expect(machine, server, ("second", True), "after the last panic")
    for fault in ("Dependency failed for /gone", "broken.service: Failed with"):
        machine.wait_until_succeeds(
            f"journalctl --boot --quiet --grep '{fault}'", timeout=60
        )
    machine.shutdown()


def account(machine: QemuMachine) -> str:
    address = machine.wait_until_succeeds(
        "ip -4 -brief address show scope global | grep --only-matching"
        " '192[^/]*'",
        timeout=150,
    ).strip()
    return f"{PERSON}@{address}"


def enter(machine: QemuMachine, client: QemuMachine) -> str:
    entry = (
        f"{SSH} -n {account(machine)}"
        f" 'echo {TYPED} | sudo --stdin --prompt= {{}}'"
    )
    client.wait_until_succeeds(
        entry.format("id --user") + " | grep -qx 0", timeout=60
    )
    return entry


def reach(machine: QemuMachine, client: QemuMachine, server: Server) -> None:
    client.start()
    machine.start(allow_reboot=True)
    machine.wait_for_unit("multi-user.target")
    expect(machine, server, ("second", True), "on other parts")
    machine.succeed(
        "journalctl --boot --dmesg --quiet --grep"
        " 'md_system: active with 2 out of 2 mirrors'"
    )
    mounted(machine, *server.partitions)
    machine.wait_until_succeeds(
        "findmnt --mountpoint /persist/fast", timeout=60
    )
    enter(machine, client)


def stopped(machine: QemuMachine, failed: str) -> str:
    before = len(machine.get_console_log())
    machine.reboot()
    hear(machine, "a monadOS with another number", 90)
    hear(machine, "Startup finished", 60)
    said = machine.get_console_log()[before:]
    if not re.search(rf"{failed} +loaded +failed", said) or "sysrq" in said:
        message = f"a start that stops without {failed}: {said}"
        raise AssertionError(message)
    return said


def stop_and_choose(machine: QemuMachine, server: Server) -> None:
    lost = Path(server.second).name
    machine.succeed(f"mknod /nix/.rw-store/upper/{lost} c 0 0", "sync")
    missing = stopped(machine, "initrd-find-nixos-closure.service")
    machine.reboot()
    hear(machine, "GNU GRUB", 60)
    for key in ("down", "ret"):
        machine.send_key(key)
    machine.wait_for_unit("multi-user.target")
    expect(machine, server, ("first", True), "another number, chosen")
    machine.succeed(
        "mount --mkdir --options subvolid=5 /dev/mapper/system /run/top",
        "mv /run/top/@nix /run/top/@gone",
        "sync",
    )
    unmounted = stopped(machine, "sysroot-nix.mount")
    blamed = "disks it opened: "
    if blamed + server.second not in missing or blamed in unmounted:
        message = "the version is blamed when it is there, or the reverse"
        raise AssertionError(message)
    machine.send_key("alt-sysrq-c")
    hear(machine, "end Kernel panic", 60)
    machine.crash()


def restart_before_the_unlock(machine: QemuMachine) -> None:
    machine.start(allow_reboot=True)
    machine.wait_for_unit("multi-user.target")
    machine.succeed("dd if=/dev/zero of=/dev/md/system bs=1M count=16", "sync")
    machine.reboot()
    for said in ("sysrq: Trigger a crash", "GNU GRUB"):
        hear(machine, said, 90)
    machine.crash()


def parts(
    installer: QemuMachine,
    machine: QemuMachine,
    changed: QemuMachine,
    client: QemuMachine,
    server: Server,
) -> None:
    keys, said = install_server(installer, server, *PERSISTED)
    for one in (machine, changed):
        shutil.copyfile(keys / Path(ENROLLED).name, one.efi_vars_path)
    keep(installer.state_dir, machine.state_dir)
    typed_by_hand(machine, server, RECOVERY.findall(said)[0])
    panic_and_stay_off(machine, server)
    keep(machine.state_dir, changed.state_dir)
    reach(changed, client, server)
    stop_and_choose(changed, server)
    restart_before_the_unlock(machine)


def switch(machine: QemuMachine, version: str, *actions: str) -> None:
    for action in actions:
        machine.succeed(f"{version}/bin/switch-to-configuration {action}")


def refused(machine: QemuMachine, version: str, why: str) -> None:
    said = machine.fail(f"{version}/bin/switch-to-configuration switch 2>&1")
    if f"nothing was written: {why}" not in said:
        message = f"{version} is refused for another reason: {said}"
        raise AssertionError(message)


def stays(machine: QemuMachine, version: str) -> None:
    starts = machine.get_console_log().count("GNU GRUB")
    time.sleep(80)
    if machine.get_console_log().count("GNU GRUB") != starts:
        message = f"the server restarted, with {version} to keep"
        raise AssertionError(message)


def warned(machine: QemuMachine, server: Server, why: str) -> None:
    after = f"in {server.minutes}m0s: the server restarts into the newest"
    hear(machine, f"{why} {after}", server.minutes * 60 + 90)
    machine.connected = False


def back(
    machine: QemuMachine, server: Server, version: str, moment: str
) -> None:
    machine.connected = False
    machine.wait_for_unit("multi-user.target")
    expect(machine, server, (version, True), moment)


def goes_back(
    machine: QemuMachine, server: Server, why: str, version: str = "second"
) -> None:
    warned(machine, server, why)
    back(machine, server, version, why)
    journal = "journalctl --quiet --identifier=monad-guard"
    stays = getattr(server, version)
    machine.succeed(
        f"{journal} --boot=-1 --grep '{why} in {server.minutes}m0s'",
        f"{journal} --boot --grep 'started {stays} and stays on it'",
    )


def starts(
    machine: QemuMachine, server: Server, version: str, moment: str
) -> None:
    machine.start(allow_reboot=True)
    machine.wait_for_unit("multi-user.target")
    expect(machine, server, (version, True), moment)


def special(machine: QemuMachine, server: Server, name: str) -> str:
    return machine.succeed(
        f"readlink --canonicalize {server.first}/specialisation/{name}"
    ).strip()


def first_started(
    installer: QemuMachine, machine: QemuMachine, server: Server
) -> str:
    keys, _ = install_server(installer, server)
    keep(installer.state_dir, machine.state_dir)
    shutil.copyfile(keys / Path(ENROLLED).name, machine.efi_vars_path)
    starts(machine, server, "first", "a server just installed")
    return special(machine, server, "third")


def lack_a_disk(machine: QemuMachine, server: Server) -> None:
    fewer = special(machine, server, "fewer")
    disk = "/dev/disk/by-id/virtio-b"
    refused(
        machine,
        fewer,
        f"{fewer} does not declare these disks, which are in use: {disk}. ",
    )
    machine.succeed(f"monad-boot without {disk}")
    refused(machine, fewer, f"{server.first} runs, not")


def running(
    installer: QemuMachine, machine: QemuMachine, server: Server
) -> None:
    third = first_started(installer, machine, server)
    lack_a_disk(machine, server)
    refused(machine, server.second, f"{server.first} runs, not")
    machine.succeed(
        f"test $(readlink /run/current-system) = {server.first}",
        "test ! -e /run/monad-boot/kept",
        f"test $(stat --format=%U%a {LOCK}) = root600",
    )
    switch(machine, server.second, "test")
    machine.succeed(WRITES.format(server.second))
    stays(machine, server.second)

    machine.succeed("touch /persist/fault")
    switch(machine, third, "test")
    goes_back(machine, server, UNWRITTEN.format(third))
    machine.succeed("test -e /persist/stopped", "systemctl is-failed broken")
    stays(machine, server.second)

    machine.succeed("rm /persist/fault", "pkill --full @monad-guard")
    switch(machine, server.first, "test")
    refused(machine, server.first, "the guard of the start does not run")
    switch(machine, third, "test")
    machine.crash()
    starts(machine, server, "second", "the power cut in a test")


def hung(installer: QemuMachine, machine: QemuMachine, server: Server) -> None:
    third = first_started(installer, machine, server)
    switch(machine, server.second, "test")
    machine.succeed(WRITES.format(server.second))
    machine.shutdown()
    starts(machine, server, "second", "a version just written")

    machine.succeed(
        f"systemd-run {third}/bin/switch-to-configuration test",
        "until [ $(systemctl is-active slow) = activating ]; do sleep .1; done",
        "pkill --signal STOP --full switch-to-configuration",
    )
    code, said = machine.execute(
        "monad-disks join /dev/disk/by-id/virtio-b 2>&1"
    )
    if code != REFUSED or "switch-to-configuration test) runs" not in said:
        message = f"a disk joins during an update: {code}, {said}"
        raise AssertionError(message)
    goes_back(machine, server, HUNG)

    lost = Path(server.second).name
    machine.succeed(f"mknod /nix/.rw-store/upper/{lost} c 0 0", "sync")
    switch(machine, server.first, "test")
    warned(machine, server, UNWRITTEN.format(server.first))
    hear(machine, "a monadOS with another number", 90)
    stays(machine, server.second)
    machine.crash()


def refusals(machine: QemuMachine, version: str, count: int) -> None:
    machine.wait_until_succeeds(
        "[ $(journalctl --boot --quiet --output cat --grep 'opened from another"
        f" machine since {version} runs asks' | wc --lines) = {count} ]",
        timeout=60,
    )


def update_whole(
    machine: QemuMachine, client: QemuMachine, version: str
) -> str:
    entry = enter(machine, client)
    switch = f"{version}/bin/switch-to-configuration"
    seen = f"tail -n 1 /run/monad-boot/guard | grep --quiet {version}"
    whole = (
        f'systemd-run --collect --wait sh -lc "{switch} test;'
        f" until {seen}; do sleep 0.1; done; {switch} boot;"
        f' until rm /run/again; do sleep 0.1; done; {switch} boot"'
    )
    client.succeed(f"{entry.format(whole)} >/dev/null 2>&1 &")
    refusals(machine, version, 1)
    return entry


def tried(machine: QemuMachine, client: QemuMachine, version: str) -> None:
    machine.succeed("touch /persist/earlier")
    machine.fail("systemctl start earlier")
    entry = update_whole(machine, client, version)
    code, said = client.execute(
        entry.format("monad-disks join /dev/disk/by-id/virtio-b") + " 2>&1"
    )
    if (
        code != REFUSED
        or "an update is not over" not in said
        or "sgdisk" in said
    ):
        message = f"a disk joins during a trial: {code}, {said}"
        raise AssertionError(message)
    client.succeed(f"{entry.format('sleep 60')} >/dev/null 2>&1 &")
    machine.wait_until_succeeds(
        "pgrep --euid 0 --full '^[^ ]*sleep 60$'", timeout=30
    )
    machine.succeed("touch /run/again")
    refusals(machine, version, 2)
    switch = f"{version}/bin/switch-to-configuration"
    machine.fail("systemd-run --unit=new --wait false")
    said = client.fail(entry.format(f"{switch} boot") + " 2>&1")
    if "before it they did not: new.service. " not in said:
        message = f"what broke with a version is not named: {said}"
        raise AssertionError(message)
    machine.succeed("systemctl reset-failed new")
    said = client.succeed(entry.format(f"{switch} boot") + " 2>&1")
    if (
        "did before this version too" not in said
        or "earlier.service. " not in said
    ):
        message = f"what failed before a version is not named: {said}"
        raise AssertionError(message)
    machine.succeed("rm /run/monad-boot/kept /persist/earlier")
    client.succeed(entry.format(f"systemd-run --wait {switch} switch"))


def confirmed(machine: QemuMachine, client: QemuMachine, version: str) -> str:
    machine.wait_until_succeeds(
        f"tail -n 1 /run/monad-boot/guard | grep --quiet {version}", timeout=30
    )
    entry = enter(machine, client)
    said = client.succeed(
        entry.format(f"monad-boot confirm {version}") + " 2>&1"
    )
    machine.succeed("sync")
    return said


def greets(machine: QemuMachine, client: QemuMachine, *wanted: str) -> None:
    said = client.wait_until_succeeds(
        f"echo exit | {SSH} -tt {account(machine)} 2>&1", timeout=60
    )
    commands = re.findall(
        r"^  (sudo .*|nh .*)$", said.replace("\r", ""), re.MULTILINE
    )
    if commands != list(wanted):
        message = f"who enters does not read {wanted}: {said}"
        raise AssertionError(message)


def on_trial(machine: QemuMachine, client: QemuMachine, version: str) -> None:
    said = machine.succeed(f"{version}/bin/switch-to-configuration test 2>&1")
    greets(machine, client, "nh os switch")
    if "\n  nh os switch\n" not in said:
        message = f"a test does not say what comes next: {said}"
        raise AssertionError(message)
    said = confirmed(machine, client, version)
    greets(machine, client, "sudo systemctl reboot")
    if not said.endswith("type:\n  sudo systemctl reboot\n"):
        message = f"a trial does not say what comes next: {said}"
        raise AssertionError(message)


def trial_with_disks(
    machine: QemuMachine, client: QemuMachine, server: Server
) -> None:
    on_trial(machine, client, server.second)
    machine.reboot()
    back(machine, server, "second", "a trial, before its disk dies")
    began = machine.succeed("cat /proc/cmdline")
    machine.crash()
    copies = [
        machine.state_dir / disk
        for disk, partition in zip(DISKS, ("hd0", "hd1"), strict=True)
        if f"BOOT_IMAGE=({partition}," in began
    ]
    for disk in copies:
        disk.rename(machine.state_dir / "aside")
        starts(machine, server, "first", "a trial whose disk died")
        machine.crash()
        (machine.state_dir / "aside").replace(disk)
        starts(machine, server, "first", "the disk of the trial, back")
    if len(copies) != 1:
        message = f"the trial started from no known disk: {began}"
        raise AssertionError(message)


def ends(machine: QemuMachine, client: QemuMachine, server: Server) -> None:
    on_trial(machine, client, server.second)
    machine.reboot()
    back(machine, server, "second", "a trial, before it is confirmed")
    greets(machine, client, f"sudo monad-boot confirm {server.second}")
    confirmed(machine, client, server.second)
    machine.crash()
    starts(machine, server, "second", "a trial confirmed, then a power cut")
    greets(machine, client)


def restarted(
    installer: QemuMachine,
    machine: QemuMachine,
    client: QemuMachine,
    server: Server,
) -> None:
    keys, _ = install_server(installer, server, *PERSISTED)
    keep(installer.state_dir, machine.state_dir)
    shutil.copyfile(keys / Path(ENROLLED).name, machine.efi_vars_path)
    client.start()
    starts(machine, server, "first", "a server just installed")
    if errors := GRUB_ERROR.findall(machine.get_console_log()):
        message = f"with no trial GRUB printed {errors}"
        raise AssertionError(message)
    on_trial(machine, client, server.second)
    stays(machine, server.second)
    machine.succeed("touch /persist/newer", "sync")
    machine.crash()
    starts(machine, server, "second", "a power cut before the restart")
    goes_back(machine, server, UNWRITTEN.format(server.second), "first")
    machine.succeed("test -e /persist/newer")
    on_trial(machine, client, special(machine, server, "panics"))
    machine.reboot()
    hear(machine, "Rebooting in ", 90)
    back(machine, server, "first", "a panic in the initrd of a trial")
    greets(machine, client, "sudo journalctl --identifier=monad-guard")
    on_trial(machine, client, special(machine, server, "stuck"))
    machine.reboot()
    warned(machine, server, UNSTARTED)
    back(machine, server, "first", UNSTARTED)
    trial_with_disks(machine, client, server)
    ends(machine, client, server)


def shut_out(
    installer: QemuMachine,
    machine: QemuMachine,
    client: QemuMachine,
    server: Server,
) -> None:
    keys, _ = install_server(installer, server, *PERSISTED)
    keep(installer.state_dir, machine.state_dir)
    shutil.copyfile(keys / Path(ENROLLED).name, machine.efi_vars_path)
    client.start()
    machine.start(allow_reboot=True)
    code, cards = machine.execute(
        "timeout 60 sh -c 'until ip -4 -brief address show dev cable"
        ' | grep " 192"; do sleep 1; done\' || ! ip -brief address'
    )
    if code != 0:
        message = f"the card cable took no address in a minute: {cards}"
        raise AssertionError(message)
    tried(machine, client, server.second)
    stays(machine, server.second)
    machine.succeed("touch /persist/earlier", "sync")
    machine.reboot()
    back(machine, server, "second", "a trial")
    said = confirmed(machine, client, server.second)
    if "did before this version too" not in said:
        message = f"what failed before the restart counts: {said}"
        raise AssertionError(message)
    machine.succeed("rm /persist/earlier")
    for fault, why in FAULTS.items():
        broken = special(machine, server, fault)
        entry = update_whole(machine, client, broken)
        client.succeed(f"{entry.format('id; sleep 60')} >/tmp/said 2>&1 &")
        client.wait_until_succeeds(
            f"grep --quiet --fixed-strings '{why}' /tmp/said", timeout=30
        )
        if fault == "cable":
            machine.succeed(
                "ip -brief link show dev cable"
                " | grep --invert-match '[<,]UP[,>]'"
            )
        machine.succeed("touch /run/again")
        refusals(machine, broken, 2)
        goes_back(machine, server, UNWRITTEN.format(broken))
    enter(machine, client)


def written(remote: Remote, words: dict[str, str]) -> list[str]:
    text = Path(remote.readme).read_text(encoding="utf-8")
    section = text.split("\n## Update a Server\n")[1].split("\n## ")[0]
    commands = [
        re.sub("|".join(words), lambda it: words[it[0]], block.strip())
        for block in re.findall(r"```bash\n(.*?)```", section, re.DOTALL)
    ]
    if left := [it for it in commands if "<" in it or "\n" in it]:
        message = f"the README has words the test does not know: {left}"
        raise AssertionError(message)
    return commands


def at_the_pc(*lines: str) -> str:
    words = shlex.join(["expect", "/etc/typed", TYPED, *lines])
    return f"su --login owner --command {shlex.quote(words)} 2>&1"


def typed(client: QemuMachine, *lines: str) -> str:
    said = client.succeed(at_the_pc(*lines))
    return re.sub(r"\x1b\[[0-9;?]*[A-Za-z]|\r", "", said)


def says_next(said: str, *wanted: str) -> None:
    commands = re.findall(r"^  (sudo .*|nh .*)$", said, re.MULTILINE)
    if list(dict.fromkeys(commands)) != list(wanted):
        message = f"the server says {commands}, not {wanted}: {said}"
        raise AssertionError(message)


def holds_no_repository(machine: QemuMachine) -> None:
    found = machine.succeed(
        "nix path-info --all | tr '\\n' '\\0' | find -files0-from -"
        " -maxdepth 4 -path '*/monados/flake.nix' -o -name host.nix"
        " -o -name person.nix -o -name '*.sops.*'"
    ).split()
    if len(found) != 1 or not found[0].endswith("-trial.sops.json"):
        message = f"the server holds more than the secret it declares: {found}"
        raise AssertionError(message)


def set_up(
    installer: QemuMachine,
    machine: QemuMachine,
    client: QemuMachine,
    server: Server,
    remote: Remote,
) -> list[str]:
    key = f"install --mode=0600 {remote.key} /persist/keys/age.txt"
    keys, _ = install_server(installer, server, *PERSISTED, key)
    keep(installer.state_dir, machine.state_dir)
    shutil.copyfile(keys / Path(ENROLLED).name, machine.efi_vars_path)
    client.start()
    starts(machine, server, "first", "a server just installed")
    turned_on(machine, client)
    machine.succeed(
        f"nix-store --load-db <{server.closure}/registration",
        f"nix-store --load-db <{remote.tools}/registration",
    )
    person, address = account(machine).split("@")
    return written(
        remote,
        {
            "<owner/name>": "alice/monad",
            "<commit>": remote.commit,
            "<host>": "monados",
            "<person>": person,
            "<address>": address,
            "<version>": server.second,
        },
    )


def by_the_steps(
    installer: QemuMachine,
    machine: QemuMachine,
    client: QemuMachine,
    server: Server,
    remote: Remote,
) -> None:
    commands = set_up(installer, machine, client, server, remote)
    identity = machine.succeed(
        "tail --lines=1 /run/issue.d/identity.issue"
    ).strip()
    _, switch, restart, confirm = (
        it.split(" '")[0] for it in commands if it.startswith(("nh ", "sudo "))
    )
    left = commands.index(restart) + 1
    said = typed(client, *commands[:left])
    says_next(said, switch, restart)
    for shown in (
        f"Revision:      {remote.commit}\n",
        f"key fingerprint is: {identity}\n",
        f"<<< {server.first}\n>>> {server.second}\n",
    ):
        if shown not in said:
            message = f"the PC does not show {shown}: {said}"
            raise AssertionError(message)
    back(machine, server, "second", "a trial")
    machine.succeed(
        f"test $(readlink --canonicalize {PROFILE}) = {server.second}"
    )
    account(machine)
    said = typed(client, *commands[left:])
    says_next(said, confirm)
    if f"{server.second} is written for good" not in said:
        message = f"the update does not end: {said}"
        raise AssertionError(message)
    says_next(typed(client, commands[left]))
    holds_no_repository(machine)


def turned_on(machine: QemuMachine, client: QemuMachine) -> None:
    client.start()
    client.wait_for_unit("multi-user.target")
    account(machine)


def off_while_it_builds(
    machine: QemuMachine, client: QemuMachine, *lines: str
) -> None:
    building = "pgrep --full '^sleep 15$'"
    client.succeed(f"systemd-run --quiet {at_the_pc(*lines)}")
    machine.wait_until_succeeds(building, timeout=300)
    client.succeed("sync")
    client.crash()
    machine.wait_until_fails(building, timeout=60)


def off_while_it_starts(
    machine: QemuMachine,
    client: QemuMachine,
    off: Callable[[], None],
    *lines: str,
) -> None:
    folder = f"/run/systemd/system/{ACTIVATION}.d"
    state = (
        f"test $(systemctl show --property=ActiveState --value {ACTIVATION}) = "
    )
    machine.succeed(
        f"mkdir {folder}",
        "mkfifo /run/off",
        "printf '[Service]\\nExecStartPre=/bin/sh -c \": </run/off\"\\n'"
        f" >{folder}/held.conf",
        "systemctl daemon-reload",
    )
    client.succeed(f"systemd-run --quiet {at_the_pc(*lines)}")
    machine.wait_until_succeeds(f"{state}activating", timeout=300)
    off()
    machine.succeed(f"{state}activating", ": >/run/off")
    machine.wait_until_succeeds(f"{state}inactive", timeout=150)


def pc_off(
    installer: QemuMachine,
    machine: QemuMachine,
    client: QemuMachine,
    server: Server,
    remote: Remote,
) -> None:
    commands = set_up(installer, machine, client, server, remote)
    flakes, nh, _, test, switch, enter, *_ = commands
    runs = "test $(readlink /run/current-system) = {}"
    off_while_it_builds(machine, client, flakes, nh, test)
    machine.succeed("monad-boot stays", runs.format(server.first))
    turned_on(machine, client)
    off_while_it_starts(machine, client, client.shutdown, flakes, nh, test)
    machine.succeed(runs.format(server.second))
    goes_back(machine, server, UNWRITTEN.format(server.second), "first")
    turned_on(machine, client)
    says_next(typed(client, flakes, nh, test), "nh os switch")
    off_while_it_starts(machine, client, client.crash, flakes, nh, switch)
    turned_on(machine, client)
    says_next(typed(client, enter), "sudo systemctl reboot")


def unlocks(
    machine: QemuMachine, server: Server, version: str, moment: str
) -> None:
    hear(machine, QUERY, 90)
    machine.send_console(f"{UNLOCKS}\n")
    machine.connected = False
    machine.wait_for_unit("multi-user.target")
    expect(machine, server, (version, True), moment)


def in_place(
    machine: QemuMachine, server: Server, why: str, version: str = "first"
) -> None:
    stays = getattr(server, version)
    said = f"{why} in {server.minutes}m0s: the server goes back to {stays}, and"
    journal = "journalctl --boot --quiet --identifier=monad-guard --grep"
    machine.wait_until_succeeds(
        f"{journal} '{said} does not restart'",
        timeout=server.minutes * 60 + 90,
    )
    machine.wait_until_succeeds(
        "journalctl --boot --quiet --identifier=monad-guard --output=cat"
        " --lines=1 | grep --line-regexp --fixed-strings"
        f" '{stays} runs again.'",
        timeout=90,
    )
    machine.succeed(f"test $(readlink /run/current-system) = {stays}")


def same_start(machine: QemuMachine, began: str) -> None:
    if (now := machine.succeed(START_ID)) != began:
        message = f"the server restarted: {began}, then {now}"
        raise AssertionError(message)


def cloud(
    installer: QemuMachine,
    machine: QemuMachine,
    client: QemuMachine,
    server: Server,
    build: Build,
) -> None:
    keys, _ = install_server(installer, server, *PERSISTED)
    keep(installer.state_dir, machine.state_dir)
    shutil.copyfile(keys / Path(ENROLLED).name, machine.efi_vars_path)
    client.start()
    machine.start(allow_reboot=True)
    unlocks(machine, server, "first", "a server just installed")
    compiles(machine, client, server, build)
    left_in_place(machine, client, server)
    tried_in_place(machine, client, server)
    ends_by_hand(machine, client, server)
    said = machine.succeed(
        "journalctl --quiet --boot=all --output=cat"
        " --grep='Linux version|oom-kill:' _TRANSPORT=kernel"
    )
    if said.count("Linux version") < STARTS or "oom-kill:" in said:
        message = f"a program killed, or not {STARTS} starts: {said}"
        raise AssertionError(message)


def compiles(
    machine: QemuMachine, client: QemuMachine, server: Server, build: Build
) -> None:
    machine.succeed(
        f"nix-store --load-db <{server.closure}/registration",
        f"nix-store --load-db <{build.tools}/registration",
    )
    entry = enter(machine, client).replace("Timeout=3", "Timeout=30")
    person = account(machine)
    recipe = client.succeed(f"nix path-info --derivation {build.flake}").strip()
    client.succeed(
        f"NIX_SSHOPTS='{SSH.removeprefix('ssh ')}' nix copy --quiet"
        f" --derivation --to ssh-ng://{person} {recipe}",
        "systemd-run --unit=update --remain-after-exit --setenv=PATH"
        f" {SSH} -n {person} nix build --no-link '{recipe}^out'",
    )
    state = "systemctl show --property=SubState --value update"
    ran = set()
    while client.succeed(state) == "running\n":
        ran |= set(client.succeed(entry.format("ps -e -o comm=")).split())
        time.sleep(2)
    said = client.succeed("journalctl --unit=update --output=cat")
    if client.succeed(state) != "exited\n":
        message = f"the server did not build the next version: {said}"
        raise AssertionError(message)
    built = set(re.findall(r"building '/nix/store/\w+-(\w+-\w+)", said))
    if "go" not in ran or not {"monad-guard", "initrd-linux"} <= built:
        message = f"it built {built}, and who entered saw {ran}"
        raise AssertionError(message)
    machine.succeed("grep --line-regexp 'oom_kill 0' /proc/vmstat")


def left_in_place(
    machine: QemuMachine, client: QemuMachine, server: Server
) -> None:
    began = machine.succeed(START_ID)
    cable = special(machine, server, "cable")
    enter(machine, client)
    person = account(machine)
    machine.succeed(f"{cable}/bin/switch-to-configuration test")
    said = client.fail(f"{SSH} -n {person} true 2>&1")
    if FAULTS["cable"] not in said:
        message = f"the server without its cable refuses otherwise: {said}"
        raise AssertionError(message)
    in_place(machine, server, UNWRITTEN.format(cable))
    enter(machine, client)
    hangs = special(machine, server, "hangs")
    machine.succeed(
        f"systemd-run --unit=update {hangs}/bin/switch-to-configuration test",
    )
    machine.wait_until_succeeds(
        "test $(systemctl is-active hangs) = activating"
    )
    in_place(machine, server, HUNG)
    machine.succeed("test $(systemctl is-active hangs) = inactive")
    same_start(machine, began)


def tried_in_place(
    machine: QemuMachine, client: QemuMachine, server: Server
) -> None:
    on_trial(machine, client, server.second)
    machine.reboot()
    hear(machine, QUERY, 90)
    time.sleep(server.minutes * 60 + 20)
    machine.send_console("wrong\n")
    unlocks(machine, server, "second", "a trial that waits for its passphrase")
    began = machine.succeed(START_ID)
    in_place(machine, server, UNWRITTEN.format(server.second))
    same_start(machine, began)
    greets(machine, client, "sudo journalctl --identifier=monad-guard")


def ends_by_hand(
    machine: QemuMachine, client: QemuMachine, server: Server
) -> None:
    on_trial(machine, client, server.second)
    machine.reboot()
    unlocks(machine, server, "second", "the same version, on trial again")
    greets(machine, client, f"sudo monad-boot confirm {server.second}")
    confirmed(machine, client, server.second)
    on_trial(machine, client, server.first)
    machine.reboot()
    hear(machine, QUERY, 90)
    machine.crash()
    machine.start(allow_reboot=True)
    unlocks(machine, server, "second", "a trial that nobody unlocked")
    greets(machine, client, "sudo journalctl --identifier=monad-guard")


NETWORKS = ("192.0.2", "198.51.100")
TRIAL = "the value of the trial"
SETS = ("fast", "large", "system")
UNSCRUBBED = 3
DROPPED = 124
DEVICE_WAIT = 90
OPENING = 12


def enter_by(machine: QemuMachine, client: QemuMachine, network: str) -> str:
    address = machine.wait_until_succeeds(
        "ip -4 -brief address show scope global | grep --only-matching"
        f" '{network}[.][0-9]*'",
        timeout=60,
    ).strip()
    client.wait_until_succeeds(
        f"{SSH} -n {PERSON}@{address}"
        f" 'echo {TYPED} | sudo --stdin --prompt= id --user' | grep -qx 0",
        timeout=60,
    )
    return address


def holds_whole(
    machine: QemuMachine, client: QemuMachine, server: Server
) -> list[str]:
    machine.wait_for_unit("multi-user.target")
    addresses = [enter_by(machine, client, each) for each in NETWORKS]
    machine.succeed("systemctl is-system-running --wait")
    mounted(machine, *server.partitions)
    mounted(machine, "/persist/fast", "/persist/large", kind="btrfs")
    machine.wait_until_succeeds(
        f"monad-disks status || test $? -eq {UNSCRUBBED}", timeout=120
    )
    said = machine.execute("monad-disks status")[1].splitlines()
    if missing := {f"{each}: whole" for each in SETS} - set(said):
        message = f"the disks do not say {sorted(missing)}: {said}"
        raise AssertionError(message)
    machine.fail("journalctl --boot | grep 'is not here, or gives no answer'")
    return addresses


def visit(client: QemuMachine, address: str, *wanted: str) -> None:
    said = client.succeed(
        f"timeout 20 bash -c 'exec 3<>/dev/tcp/{address}/8080; cat <&3'"
    )
    if said.split("\n") != [*wanted, ""]:
        message = f"the service answers {said!r}, not {wanted}"
        raise AssertionError(message)


def closed(client: QemuMachine, address: str) -> None:
    code, said = client.execute(
        f"timeout 5 bash -c 'exec 3<>/dev/tcp/{address}/8080' 2>&1"
    )
    if code != DROPPED:
        message = f"port 8080 of {address} answers with no service: {said}"
        raise AssertionError(message)


def opened_slowly(machine: QemuMachine) -> None:
    began, *entered = map(
        int,
        machine.succeed(
            "systemctl show --value --property=UserspaceTimestampMonotonic",
            "systemctl show --value --property=ActiveEnterTimestampMonotonic"
            " persist-fast.mount persist-large.mount",
        ).split(),
    )
    if max(entered) - began < DEVICE_WAIT * 1_000_000:
        message = f"no data waited for slow disks: {began}, then {entered}"
        raise AssertionError(message)


def write_and_restart(
    machine: QemuMachine, client: QemuMachine, server: Server, version: str
) -> list[str]:
    machine.succeed(WRITES.format(getattr(server, version)), "sync")
    machine.reboot()
    addresses = holds_whole(machine, client, server)
    expect(machine, server, (version, True), f"the restart into {version}")
    return addresses


def wide(
    installer: QemuMachine,
    machine: QemuMachine,
    client: QemuMachine,
    server: Server,
    key: str,
) -> None:
    keys, _ = install_server(
        installer,
        server,
        *PERSISTED,
        f"install -m 0400 {key} /persist/keys/age.txt",
    )
    shutil.copyfile(keys / Path(ENROLLED).name, machine.efi_vars_path)
    keep(installer.state_dir, machine.state_dir)
    client.start()
    machine.start(allow_reboot=True)
    for address in holds_whole(machine, client, server):
        closed(client, address)
    expect(machine, server, ("first", True), "a server just installed")
    visits = 0
    for _ in range(2):
        for address in write_and_restart(machine, client, server, "second"):
            visits += 1
            visit(client, address, TRIAL, *["visit"] * visits)
        machine.succeed(f"echo {OPENING} >/persist/slow")
    opened_slowly(machine)
    for address in write_and_restart(machine, client, server, "first"):
        closed(client, address)
