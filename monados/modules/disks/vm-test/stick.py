# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

from typing import TYPE_CHECKING

from steps import (
    DERIVATION,
    QUIET,
    TRY,
    UNPLUGGED,
    UNSCRUBBED,
    WAIT,
    answers,
    aside,
    asked,
    boot,
    greets,
    healthy,
    install,
    opens,
    refused,
    start,
    unhealthy,
)
from typed import written

if TYPE_CHECKING:
    from test_driver.machine import QemuMachine

BROKEN = "empty1.qcow2"
BY_HAND = "/run/by-hand"
EACH_MONTH = f", and {TRY} tries it each month\n"
SHOP = "/dev/disk/by-id/usb-QEMU_QEMU_HARDDISK_shop-0:0"
WRONG_KEY = 2


def making(recovery: str, **words: str) -> str:
    typed = "".join(
        f' && timeout {WAIT.seconds} sh -c \'until grep -q "Type {word}"'
        f" /run/asks; do sleep 0.1; done' && echo {answer}"
        for word, answer in words.items()
    )
    return (
        f"rm --force /run/asks; (echo {recovery}{typed}) | script --quiet"
        f" --return --flush --command 'monad-disks stick {SHOP}' /run/asks"
    )


def lose_stick(machine: QemuMachine) -> None:
    aside(machine, BROKEN)
    with (machine.state_dir / "shop").open("wb") as image:
        image.truncate(64 << 20)


def refuse_sticks(machine: QemuMachine, recovery: str, stick: str) -> None:
    unhealthy(machine, UNPLUGGED)
    machine.fail(start(TRY))
    machine.succeed(
        f"mkfs.vfat -I -n HOLIDAYS {SHOP}",
        "truncate --size 8M /run/older",
        f"sgdisk --new=1:0:+1M --partition-guid=1:{stick} /run/older",
        "losetup --partscan /dev/loop7 /run/older",
        "udevadm settle",
    )
    makes = f"stick {SHOP}"
    another = "/dev/loop7p1 is on another key stick of this server"
    refused(machine, asked(makes, recovery), another)
    machine.succeed("losetup --detach /dev/loop7", "udevadm settle")
    wrong = "the passphrase does not open the system of this server"
    refused(machine, asked(makes, "wrong"), wrong)
    machine.succeed(
        f"blkid --cache-file /dev/null --match-token LABEL=HOLIDAYS {SHOP}"
    )


def holds(machine: QemuMachine, *expected: str) -> None:
    kept = DERIVATION.findall(
        machine.succeed("cryptsetup luksDump /dev/md/system")
    )
    if kept != [*expected]:
        message = f"the keys of the system are {kept}, not {expected}"
        raise AssertionError(message)


def by_hand(machine: QemuMachine, expected: int) -> None:
    code, _ = machine.execute(
        f"cryptsetup open --test-passphrase --key-file={BY_HAND} /dev/md/system"
    )
    if code != expected:
        message = f"the key added by hand ends with {code}, not {expected}"
        raise AssertionError(message)


def make_stick(machine: QemuMachine, recovery: str) -> None:
    machine.succeed(
        f"dd if=/dev/urandom of={BY_HAND} bs=4096 count=1 {QUIET}",
        f"echo -n {recovery} | cryptsetup luksAddKey --batch-mode --key-file=-"
        f" /dev/md/system {BY_HAND}",
        making(recovery, erase="erase", close="erase"),
        "grep HOLIDAYS /run/asks",
        "grep 'nothing was closed, as close was not typed' /run/asks",
    )
    holds(machine, "pbkdf2", "argon2id", "argon2id", "argon2id")
    by_hand(machine, 0)
    machine.succeed(start(TRY))
    answers(machine, UNSCRUBBED, "stick: whole\n", "\n  4 keys open it, and ")


def close_older_keys(machine: QemuMachine, recovery: str) -> None:
    machine.succeed(
        making(recovery, close="close"),
        "grep 'nothing was written: this stick opens the system' /run/asks",
        "grep 'passphrase: 2, in slot 0, 2 of sudo cryptsetup' /run/asks",
        "grep 'closed: only this stick and the recovery' /run/asks",
    )
    holds(machine, "argon2id", "argon2id")
    by_hand(machine, WRONG_KEY)
    opens(machine, recovery, "/dev/md/system")
    machine.shutdown()


def start_alone(machine: QemuMachine) -> None:
    boot(machine)
    healthy(machine)
    answers(machine, UNSCRUBBED, "stick: whole\n", EACH_MONTH)
    left = "nothing was written: this stick opens the system already"
    refused(machine, asked(f"stick {SHOP}", "none"), left, 0)
    machine.succeed("rm /var/lib/monad-disks/stick.json", start(TRY))
    answers(machine, UNSCRUBBED, "stick: whole\n", EACH_MONTH)


def change_passphrase(machine: QemuMachine, readme: str, old: str) -> str:
    section = "When Somebody Saw a Password or a Passphrase"
    lists, draws, adds, removes, tries, _ = written(
        readme, section, {"<person>": "alice"}
    )[6:]
    new = machine.succeed(draws).strip()
    machine.succeed(
        f"{lists} >/run/listed",
        "test $(wc --lines </run/listed) = 2",
        f"printf '{old}\\n{new}\\n%.0s' 1 2 >/run/typed",
        f"{lists}; {adds} </run/typed",
        f"{lists}; echo {old} | {{ {tries}; }} >/run/before",
        "sed 's/$/ still opens/' /run/listed | diff - <(sed 1d /run/before)",
        f"printf '%s\\n' {new} {old} {old} >/run/typed",
        f"{lists}; {{ {removes}; }} </run/typed",
        f"{lists}; echo {old} | {{ {tries}; }} >/run/after 2>&1 || true",
        "test $(grep --count '^No key available' /run/after) = 2",
        "! grep 'still opens' /run/after",
        start(TRY),
    )
    opens(machine, new, *machine.succeed("cat /run/listed").split())
    answers(machine, UNSCRUBBED, "stick: whole\n", EACH_MONTH)
    return new


def try_a_dead_stick(machine: QemuMachine, stick: str) -> None:
    machine.succeed(
        f"dd if=/dev/urandom of=/dev/disk/by-partuuid/{stick} bs=4096 count=1"
        f" conv=fsync {QUIET}"
    )
    machine.fail(start(TRY))
    dead = " it did not open the system: before the next restart, run sudo"
    unhealthy(machine, "stick: not whole\n  on ", dead)
    greets(machine, "stick: not whole\n  on ")


def start_by_passphrase(machine: QemuMachine, passphrase: str) -> None:
    machine.shutdown()
    boot(machine, typed=passphrase)
    opens(machine, passphrase, "/dev/md/system", "/dev/md/fast")


def made_again(
    installer: QemuMachine,
    machine: QemuMachine,
    scripts: tuple[str, str],
    stick: str,
    readme: str,
) -> None:
    recovery = install(installer, machine, scripts, stick)
    lose_stick(machine)
    boot(machine, typed=recovery)
    refuse_sticks(machine, recovery, stick)
    make_stick(machine, recovery)
    close_older_keys(machine, recovery)
    start_alone(machine)
    passphrase = change_passphrase(machine, readme, recovery)
    try_a_dead_stick(machine, stick)
    start_by_passphrase(machine, passphrase)
