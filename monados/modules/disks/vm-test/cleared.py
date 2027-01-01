# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

from typing import TYPE_CHECKING

if TYPE_CHECKING:
    from test_driver.machine import QemuMachine

FIRST = "/dev/disk/by-id/virtio-main"
SECOND = "/dev/disk/by-id/virtio-bulk"
STAYS = "/dev/disk/by-id/virtio-old"
OF_DATA, TWIN, COPIED, LARGE = (
    f"{STAYS}-part{number}" for number in range(1, 5)
)
SMALL = 20
HELD = 117
LOCKS = "echo -n kept | cryptsetup luksFormat --batch-mode --pbkdf pbkdf2"
OPENS = "echo -n kept | cryptsetup open --key-file -"


def mapped(group: str, volume: str = "kept") -> str:
    names = (name.replace("-", "--") for name in (group, volume))
    return f"/dev/mapper/{'-'.join(names)}"


def share(machine: QemuMachine, disk: str, *sizes: int) -> None:
    table = "".join(f"size={size}MiB\\n" for size in sizes or (SMALL,))
    machine.succeed(
        f"printf '{table}' | sfdisk --wipe always --wipe-partitions always"
        f" --label gpt {disk}",
        "udevadm settle",
    )


def join(machine: QemuMachine, group: str, *parts: str) -> None:
    only = " ".join(f"--devices {part}" for part in parts)
    device = mapped(group)
    machine.succeed(
        f"vgcreate {only} {group} {' '.join(parts)}",
        f"lvcreate {only} --yes --name kept --extents 100%FREE {group}",
        "udevadm settle",
        f"mkfs.ext4 -q {device}",
        f"mount --mkdir {device} /fill",
        f"echo {group} {parts[0]} > /fill/file",
        "umount /fill",
    )


def still_has(machine: QemuMachine, group: str, part: str, of: str) -> None:
    only = f"--devices {part}"
    machine.succeed(
        f"vgchange {only} --activate n {group}",
        f"vgck {only} {group}",
        f"vgchange {only} --activate y {group}",
        "udevadm settle",
        f"mount --mkdir --options ro {mapped(group)} /read",
        f"grep --fixed-strings --line-regexp '{group} {of}' /read/file",
        "umount /read",
        f"vgchange {only} --activate n {group}",
    )


def erases(machine: QemuMachine, script: str) -> None:
    status, said = machine.execute(f"{script} 2>&1 < /dev/null")
    if status:
        message = f"the format ended with {status}: {said}"
        raise AssertionError(message)


def refuses(machine: QemuMachine, script: str, reason: str) -> None:
    status, said = machine.execute(f"{script} 2>&1 < /dev/null")
    if status != HELD or f"{reason}. Nothing was erased." not in said:
        message = f"the format ended with {status}, not for {reason!r}: {said}"
        raise AssertionError(message)


def close(machine: QemuMachine) -> None:
    machine.succeed(
        "umount --recursive /mnt",
        "cryptsetup close system",
        "cryptsetup close bulk",
    )


def loses_no_group(machine: QemuMachine, script: str) -> None:
    join(machine, "data", OF_DATA)
    join(machine, "twin", TWIN)
    machine.succeed(f"vgchange --devices {TWIN} --activate n twin")
    for one, other in (
        ("data_", "_data"),
        ("data.", "data+"),
        ("my_data", "twin"),
        ("data-x", "x-data"),
    ):
        share(machine, FIRST)
        share(machine, SECOND)
        join(machine, one, f"{FIRST}-part1")
        join(machine, other, f"{SECOND}-part1")
        erases(machine, script)
        close(machine)
        still_has(machine, "data", OF_DATA, OF_DATA)
        still_has(machine, "twin", TWIN, TWIN)

    share(machine, FIRST)
    join(machine, "copied", f"{FIRST}-part1")
    machine.succeed(
        f"dd if={FIRST}-part1 of={COPIED} bs=1M conv=fsync", "udevadm settle"
    )
    erases(machine, script)
    close(machine)
    still_has(machine, "copied", COPIED, f"{FIRST}-part1")


def closes_all_that_stands(machine: QemuMachine, script: str) -> None:
    share(machine, FIRST, 200, 120, SMALL, 40, 140)
    share(machine, SECOND, 120, SMALL, 140)
    only = f"--devices {FIRST}-part1"
    thin = "--config 'global/thin_check_executable=\"\"'"
    machine.succeed(
        "modprobe --all dm_snapshot dm_thin_pool",
        f"vgcreate {only} busy {FIRST}-part1",
        *(
            f"lvcreate {only} --yes --name {name} --size {size}M busy"
            for name, size in (("locked", 32), ("mounted", 16), ("swap", 16))
        ),
        f"lvcreate {only} {thin} --yes --type thin-pool --name pool"
        " --size 32M busy",
        f"lvcreate {only} {thin} --yes --thinpool pool --virtualsize 32M"
        " --name thin busy",
        "udevadm settle",
        "mkfs.ext4 -q /dev/mapper/busy-thin",
        f"lvcreate {only} {thin} --yes --snapshot --name shot busy/thin",
        f"lvchange {only} {thin} --activate y --ignoreactivationskip busy/shot",
        "udevadm settle",
        "mount --mkdir /dev/mapper/busy-shot /shot",
        f"{LOCKS} /dev/mapper/busy-locked -",
        f"{OPENS} /dev/mapper/busy-locked old",
        "mkfs.ext4 -q /dev/mapper/old",
        "mkfs.ext4 -q /dev/mapper/busy-mounted",
        "mount --mkdir /dev/mapper/busy-mounted '/old files'",
        "mount --mkdir /dev/mapper/old '/old files/locked'",
        "mkswap /dev/mapper/busy-swap",
        "swapon /dev/mapper/busy-swap",
        f"mkfs.btrfs --quiet --data single {FIRST}-part2 {SECOND}-part1",
        f"mount --mkdir {SECOND}-part1 /joined",
        "integritysetup format --batch-mode --integrity-no-journal"
        f" {FIRST}-part3",
        f"integritysetup open --integrity-no-journal {FIRST}-part3 leg",
        "mdadm --create /dev/md9 --run --level=1 --raid-devices=2"
        f" --metadata=1.2 /dev/mapper/leg {SECOND}-part2",
        "printf 'size=16MiB\\n' | sfdisk --label gpt /dev/md9",
        "udevadm settle",
        f"{LOCKS} --type luks1 /dev/md9p1 -",
        f"{OPENS} /dev/md9p1 server",
        "mkfs.ext4 -q /dev/mapper/server",
        "mount --mkdir /dev/mapper/server /server",
        *(
            line
            for part, leg in (
                (f"{FIRST}-part5", "one"),
                (f"{SECOND}-part3", "two"),
            )
            for line in (f"{LOCKS} {part} -", f"{OPENS} {part} {leg}")
        ),
        "mkfs.btrfs --quiet --data single /dev/mapper/one /dev/mapper/two",
        "mount --mkdir /dev/mapper/one /large",
        f"{LOCKS} {FIRST}-part4 -",
        f"{OPENS} {FIRST}-part4 below",
        "vgcreate --devices /dev/mapper/below within /dev/mapper/below",
        "lvcreate --devices /dev/mapper/below --yes --name root"
        " --extents 100%FREE within",
        "udevadm settle",
        "mkfs.ext4 -q /dev/mapper/within-root",
    )
    erases(machine, script)
    erases(machine, script)
    close(machine)

    machine.succeed(
        "printf 'size=60MiB, type=5\\n/dev/sdx5 : size=20MiB\\n'"
        " | sfdisk --wipe always --wipe-partitions always --label dos"
        f" {SECOND}",
        "udevadm settle",
        f"mkfs.ext4 -q {SECOND}-part5",
    )
    share(machine, FIRST)
    share(machine, f"{FIRST}-part1", 10)
    erases(machine, script)
    close(machine)


def refuses_what_it_cannot_close(machine: QemuMachine, script: str) -> None:
    first = f"{FIRST}-part1"
    share(machine, FIRST)
    machine.succeed(f"vgremove --devices {COPIED} --force --yes copied")
    join(machine, "wide", first, COPIED)
    refuses(machine, script, "too, which stays")
    still_has(machine, "wide", f"{first} --devices {COPIED}", first)
    machine.succeed("vgremove --force --yes wide")

    join(machine, "held", first)
    machine.succeed(
        "systemd-run --unit holds --service-type exec"
        f" --property StandardInput=file:{mapped('held')} sleep infinity",
    )
    refuses(machine, script, f"{mapped('held')} is still in use")
    machine.succeed("systemctl stop holds")
    still_has(machine, "held", first, first)

    machine.succeed(
        f"vgchange --activate y held && mount {mapped('held')} /fill",
        "systemd-run --unit stays --service-type exec"
        " --working-directory /fill sleep infinity",
    )
    refuses(machine, script, f"{mapped('held')} is still in use")
    machine.succeed(
        f"grep --fixed-strings 'held {first}' /fill/file",
        "systemctl stop stays",
        "umount /fill",
        "vgremove --force --yes held",
    )

    share(machine, FIRST, 120)
    machine.succeed(
        f"mkfs.btrfs --quiet --force --data single {LARGE} {first}",
        f"mount --mkdir {LARGE} /joined",
    )
    refuses(machine, script, "is still in use")
    machine.succeed(
        "touch /joined/file",
        "btrfs scrub start -B /joined",
        "umount /joined",
    )

    share(machine, FIRST)
    machine.succeed(
        f"{LOCKS} {COPIED} -",
        f"{OPENS} {COPIED} system",
    )
    refuses(machine, script, "/dev/mapper/system is of a disk that stays")
    clear = machine.succeed(
        "mkdir --parents /dev/md && ln --symbolic /dev/null /dev/md/fast",
        f"grep --only-matching '/nix/store/[^ ]*/monad-disk-clear' {script}",
    ).strip()
    refuses(
        machine,
        f"{clear} {FIRST} /dev/md/fast",
        "/dev/md/fast is of a disk that stays",
    )
    refuses(
        machine, f"{clear} {FIRST} {FIRST}-gone", f"{FIRST}-gone is not here"
    )
    machine.succeed(
        "cryptsetup close system",
        f"cryptsetup isLuks {COPIED}",
        "modprobe bcache",
        f"bcache make -B {first}",
        f"echo {first} > /sys/fs/bcache/register || test -b /dev/bcache0",
        "udevadm settle",
        "test -b /dev/bcache0",
    )
    refuses(machine, script, "/dev/bcache0 is still open")


def cleared(installer: QemuMachine, script: str, passphrase: str) -> None:
    installer.start()
    installer.succeed(f"echo -n kept > {passphrase}")
    share(installer, STAYS, SMALL, SMALL, SMALL, 120)
    loses_no_group(installer, script)
    closes_all_that_stands(installer, script)
    refuses_what_it_cannot_close(installer, script)
    still_has(installer, "data", OF_DATA, OF_DATA)
    still_has(installer, "twin", TWIN, TWIN)
