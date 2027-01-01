# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import datetime as dt
import re
from typing import TYPE_CHECKING

from steps import (
    APART,
    CHECKS,
    FAST,
    KEPT,
    QUIET,
    RAN,
    READ,
    REFUSED,
    REPLACES,
    RESUME,
    RETURN,
    SPARE,
    STATUS,
    WAIT,
    WAITING,
    entry,
    expect,
    joining,
    members,
    partition,
    pull,
    refused,
    unhealthy,
    whole,
    wiping,
)

if TYPE_CHECKING:
    from test_driver.machine import QemuMachine

BEFORE = "/run/before-the-return"
KEEPS = "/var/lib/monad-disks"
ROLL = "/var/lib/monad-disks/md_system-roll"
SLOW = dt.timedelta(seconds=45)
TOLD = 2
STRAYED = f" is not in its array: run sudo systemctl restart {RETURN}"

BARRED = "  they stay closed while one of their disks is set aside\n"
TWO = {0: "in_sync", 2: "in_sync"}
TAKEN = {**TWO, 3: "in_sync,write_mostly"}


def leg(array: str, n: int) -> str:
    return f"/dev/mapper/integrity-{array}-{n}"


def legs(array: str, *numbers: int) -> str:
    return " ".join(leg(array, n) for n in numbers)


def divide(machine: QemuMachine, serials: str) -> None:
    machine.succeed(
        *(
            "sgdisk --new=1:0:+1M --new=2:0:+64M --new=3:0:+64M"
            f" /dev/disk/by-id/virtio-{serial}"
            for serial in serials
        ),
        "udevadm settle",
    )


def open_leg(
    machine: QemuMachine, array: str, n: int, *, reads: bool = True
) -> None:
    device = partition("abcd"[n], {"system": 2, "fast": 3}[array])
    head = f"linear {device} 0" if reads else "error"
    machine.succeed(
        f"printf '0 64 {head}\\n64 %d linear {device} 64\\n'"
        f" $(($(blockdev --getsz {device}) - 64))"
        f" | dmsetup create integrity-{array}-{n}",
        "udevadm settle",
    )


def reopen(
    machine: QemuMachine, array: str, *numbers: int, reads: bool = True
) -> None:
    for n in numbers:
        machine.succeed(f"dmsetup remove --retry integrity-{array}-{n}")
        open_leg(machine, array, n, reads=reads)


def assemble(machine: QemuMachine, array: str, *numbers: int) -> None:
    machine.succeed(
        f"mdadm --assemble --run --name={array} /dev/md/{array}"
        f" {legs(array, *numbers)}"
    )


def digest(machine: QemuMachine, device: str, skip: str = "0") -> str:
    return machine.succeed(
        f"dd if={device} bs=4096 count=8192 skip={skip} iflag=direct {QUIET}"
        " | sha256sum"
    )


def fill(machine: QemuMachine, array: str) -> str:
    device = f"/dev/md/{array}"
    machine.succeed(
        f"dd if=/dev/urandom of={device} bs=1M count=32 oflag=direct {QUIET}"
    )
    return digest(machine, device)


def stop(machine: QemuMachine, *arrays: str) -> None:
    for array in arrays:
        machine.succeed(f"mdadm --stop /dev/md_{array}", "udevadm settle")


def make(machine: QemuMachine, array: str, places: int, *spares: int) -> None:
    held = legs(array, *range(places))
    machine.succeed(
        f"systemctl stop {READ}",
        f"for leg in /dev/mapper/integrity-{array}-*; do"
        " blkdiscard --force --zeroout $leg; done",
        f"rm --force {APART}",
        f"mdadm --create /dev/md/{array} --run --force --name={array}"
        f" --homehost=any --level=1 --raid-devices={places} --assume-clean"
        f" --bitmap=internal --bitmap-chunk=1M {held}",
        *(f"mdadm /dev/md/{array} --add-spare {leg(array, n)}" for n in spares),
    )


def starts(machine: QemuMachine, verb: str = "restart") -> int:
    machine.execute(f"rm --force {RAN}; systemctl {verb} monad-arrays")
    machine.succeed(
        "journalctl --lines=1 --show-cursor"
        f" | sed -n 's/^-- cursor: //p' >{BEFORE}"
    )
    code, _ = machine.execute(f"systemctl restart {RETURN}")
    machine.succeed("udevadm settle")
    return code


def says(machine: QemuMachine, words: str) -> None:
    machine.succeed(
        f'journalctl --unit={RETURN} --after-cursor="$(<{BEFORE})"'
        f" | grep '{words}'"
    )


def holds(
    machine: QemuMachine, array: str, data: str, roles: dict[int, str]
) -> None:
    state = f"/sys/block/md_{array}/md"
    machine.wait_until_succeeds(
        f"grep -qx idle {state}/sync_action", timeout=WAIT
    )
    for name, role in members(machine, array).items():
        skip = f"$(($(cat {entry(machine, name)}/offset) / 8))"
        if "in_sync" in role and data != digest(
            machine, f"/dev/mapper/{name}", skip
        ):
            message = f"{name} counts as whole, with old blocks"
            raise AssertionError(message)
    expect(machine, array, roles)


def waits_for_a_slow_disk(machine: QemuMachine) -> None:
    make(machine, "system", 3, 3)
    make(machine, "fast", 2, 2)
    data = {array: fill(machine, array) for array in CHECKS}
    stop(machine, *CHECKS)
    for array in CHECKS:
        machine.succeed(f"dmsetup remove --retry integrity-{array}-1")
    machine.succeed("systemctl start --no-block monad-arrays")
    machine.sleep(duration=SLOW)
    for array in CHECKS:
        open_leg(machine, array, 1)
    starts(machine, "start")
    pair = dict.fromkeys(range(2), "in_sync")
    holds(machine, "system", data["system"], {**pair, **TWO, 3: SPARE})
    holds(machine, "fast", data["fast"], {**pair, 2: "spare"})
    machine.fail("dmesg | grep 'recover of RAID array'")
    machine.succeed(
        f"dmesg | grep '{WAITING} /dev/disk/by-id/virtio-b[.]' >/dev/null",
        "grep -E '^integrity-fast-1 /dev/disk/by-id/virtio-b [0-9]+ [0-9]+$'"
        f" {RAN}",
    )
    machine.fail(f"grep -E '^integrity-(system-3|fast-2) ' {RAN}")
    stop(machine, *CHECKS)


def gives_a_number_again(machine: QemuMachine) -> None:
    make(machine, "fast", 2, 2)
    make(machine, "system", 3, 3)
    stop(machine, *CHECKS)
    assemble(machine, "system", 0, 2)
    machine.succeed(f"mdadm /dev/md/system --add-spare {leg('system', 1)}")
    whole(machine, "system")
    data = fill(machine, "system")
    stop(machine, "system")
    reopen(machine, "system", 1, reads=False)
    if starts(machine) == 0:
        message = "a disk that does not read came back with no word"
        raise AssertionError(message)
    holds(machine, "system", data, TAKEN)
    unhealthy(machine, f"virtio-b: integrity-system-1{STRAYED}")
    machine.succeed(
        f"journalctl --unit={RETURN}"
        " | grep 'integrity-system-1 stays out of md_system, as it is'"
    )
    stop(machine, *CHECKS)
    reopen(machine, "system", 1)


def cuts_a_copy(machine: QemuMachine) -> dict[str, str]:
    data = {}
    for array, places in (("system", 3), ("fast", 2)):
        state, spare = f"/sys/block/md_{array}/md", leg(array, places)
        make(machine, array, places, places)
        stop(machine, array)
        assemble(machine, array, *range(0, places, 2))
        data[array] = fill(machine, array)
        machine.succeed(
            f"dd if={spare} of=/run/{array} bs=4096 skip=1 count=1"
            f" iflag=direct {QUIET}",
            f"echo 1 | tee {state}/sync_speed_min {state}/sync_speed_max",
            f"mdadm /dev/md/{array} --add-spare {spare}",
        )
        machine.wait_until_succeeds(f"grep -qx recover {state}/sync_action")
        stop(machine, array)
        reopen(machine, array, 1, reads=False)
    return data


def resumes_a_copy(machine: QemuMachine) -> None:
    data = cuts_a_copy(machine)
    starts(machine)
    holds(machine, "system", data["system"], {**TWO, 3: "in_sync"})
    holds(machine, "fast", data["fast"], TWO)
    stop(machine, *CHECKS)
    reopen(machine, "system", 0, 2, reads=False)
    starts(machine)
    holds(machine, "system", data["system"], {3: "in_sync"})
    stop(machine, *CHECKS)
    reopen(machine, "system", *range(3))
    reopen(machine, "fast", 1)


def tears_a_copy(machine: QemuMachine) -> None:
    data = cuts_a_copy(machine)
    for array, n in (("system", 3), ("fast", 2)):
        machine.succeed(
            f"dd if=/run/{array} of={leg(array, n)} bs=4096 seek=1 count=1"
            f" oflag=direct conv=notrunc {QUIET}"
        )
    starts(machine)
    holds(machine, "system", data["system"], TAKEN)
    unhealthy(machine, "md_fast does not run")
    machine.fail("grep md_fast /proc/mdstat")
    assemble(machine, "fast", 0)
    machine.execute(f"systemctl restart {RETURN}")
    says(machine, "integrity-fast-2 comes back to md_fast once")
    holds(machine, "fast", data["fast"], {0: "in_sync"})
    machine.succeed(f"systemctl stop {READ}")
    stop(machine, *CHECKS)
    for array in CHECKS:
        reopen(machine, array, 1)


def comes_back_erased(machine: QemuMachine) -> None:
    held = leg("system", 1)
    make(machine, "fast", 2, 2)
    make(machine, "system", 3)
    stop(machine, *CHECKS)
    starts(machine)
    stop(machine, *CHECKS)
    reopen(machine, "system", 1, reads=False)
    starts(machine)
    data = fill(machine, "system")
    stop(machine, *CHECKS)
    reopen(machine, "system", 1)
    machine.succeed(f"mdadm --zero-superblock {held}")
    starts(machine)
    holds(machine, "system", data, TWO)
    machine.succeed(f"echo 'enters integrity-system-1' >> {ROLL}")
    machine.execute(f"systemctl restart {RETURN}")
    holds(machine, "system", data, {**TWO, 1: "in_sync"})
    machine.fail(f"grep enters {ROLL}")
    stop(machine, *CHECKS)


def grows_from_one_disk(machine: QemuMachine) -> None:
    array = "/dev/md/system"
    make(machine, "fast", 2, 2)
    make(machine, "system", 1)
    machine.succeed(f"mdadm {array} --add-spare {leg('system', 1)}")
    stop(machine, *CHECKS)
    assemble(machine, "system", 0)
    machine.succeed(
        f"mdadm {array} --add-spare {leg('system', 2)}",
        f"mdadm --grow {array} --raid-devices=2",
    )
    whole(machine, "system")
    data = fill(machine, "system")
    stop(machine, "system")

    starts(machine)
    holds(machine, "system", data, {0: "in_sync", 2: "in_sync"})
    unhealthy(machine, f"virtio-b: integrity-system-1{STRAYED}")
    machine.succeed(
        f"journalctl --unit={RETURN}"
        " | grep 'integrity-system-1 .* no disk in use shows that it holds'"
    )
    stop(machine, *CHECKS)


def turns_a_copy_back(machine: QemuMachine) -> None:
    array, state = "/dev/md/system", "/sys/block/md_system/md"
    make(machine, "system", 2, 2)
    fill(machine, "system")
    machine.succeed(f"echo 1 >{state}/bitmap/time_base")
    machine.wait_until_succeeds(
        f"mdadm --examine-bitmap {leg('system', 1)} | grep ', 0 dirty'",
        timeout=WAIT,
    )
    machine.succeed(f"mdadm {array} --fail {leg('system', 0)}")
    whole(machine, "system")
    machine.succeed(
        f"mdadm {array} --add-spare {leg('system', 3)}",
        f"echo 1 | tee {state}/sync_speed_min {state}/sync_speed_max",
        f"mdadm {array} --fail {leg('system', 1)}",
    )
    machine.wait_until_succeeds(f"grep -qx recover {state}/sync_action")
    machine.succeed(
        f"dd if=/dev/urandom of={array} bs=4K count=1 oflag=direct {QUIET}",
        "dmsetup wipe_table --noflush integrity-system-2",
        f"echo 200000 | tee {state}/sync_speed_min {state}/sync_speed_max",
    )
    machine.wait_until_succeeds(
        f"mdadm --examine {leg('system', 3)} | grep 'Device Role : spare'",
        timeout=WAIT,
    )
    stop(machine, "system")
    reopen(machine, "system", 2)
    machine.succeed(f"blkdiscard --force --zeroout {leg('system', 2)}")


def keeps_a_cut_copy(machine: QemuMachine) -> None:
    held = leg("system", 3)
    make(machine, "fast", 2, 2)
    turns_a_copy_back(machine)
    assemble(machine, "system", 1)
    machine.succeed(f"mdadm /dev/md/system --add-spare {leg('system', 2)}")
    whole(machine, "system")
    data, cut = fill(machine, "system"), digest(machine, held)
    stop(machine, *CHECKS)
    starts(machine)
    pair = {0: "spare", 1: "in_sync", 2: "in_sync"}
    holds(machine, "system", data, pair)
    if digest(machine, held) != cut:
        message = "the start wrote over a copy that was cut"
        raise AssertionError(message)
    machine.succeed(
        f"mdadm --examine-bitmap {held}"
        " | grep -E 'Bitmap : 63 bits [(]chunks[)], [1-9] dirty'",
        f"journalctl --unit={RETURN} --output=cat"
        " | sed -n 's/.*system-3 .* lists an array not whole.*: sudo/sudo/p'"
        " | tail -n 1 >/run/by-hand",
        "grep -q add-spare /run/by-hand",
        "sh -e /run/by-hand",
    )
    holds(machine, "system", data, {**pair, 3: SPARE})
    stop(machine, *CHECKS)


def leaves_the_other_half(machine: QemuMachine) -> None:
    data, left = {}, {}
    for array in CHECKS:
        make(machine, array, 2)
        stop(machine, array)
        for n in (0, 1, 1):
            assemble(machine, array, n)
            data[array] = fill(machine, array)
            stop(machine, array)
        left[array] = digest(machine, leg(array, 0))
    starts(machine)
    for array in CHECKS:
        holds(machine, array, data[array], {1: "in_sync"})
        if digest(machine, leg(array, 0)) != left[array]:
            message = f"the start wrote on the half of {array} it left out"
            raise AssertionError(message)
        said = machine.succeed(
            f"journalctl --unit={RETURN}"
            f" | grep 'integrity-{array}-0 .* it had a place, and may hold'"
        )
        if "--add-spare" in said:
            message = f"the return says how to erase a half: {said}"
            raise AssertionError(message)
        closed = BARRED if array == "fast" else ""
        unhealthy(
            machine,
            f"{array}: not whole\n{KEPT}{closed}  leave"
            " /dev/disk/by-id/virtio-a as it is, or take it out and put a new"
            " disk in its place",
        )
    stop(machine, *CHECKS)


def takes_out(machine: QemuMachine, n: int) -> str:
    reopen(machine, "system", n, reads=False)
    starts(machine)
    data = fill(machine, "system")
    stop(machine, *CHECKS)
    reopen(machine, "system", n)
    starts(machine)
    return data


def comes_back_beside_any_number(machine: QemuMachine) -> None:
    every = dict.fromkeys(range(3), "in_sync")
    make(machine, "system", 3)
    make(machine, "fast", 2, 2)
    fill(machine, "system")
    stop(machine, *CHECKS)
    starts(machine)
    stop(machine, *CHECKS)
    for n in every:
        data = takes_out(machine, n)
        whole(machine, "system")
        holds(machine, "system", data, every)
        fill(machine, "system")
        stop(machine, *CHECKS)
    machine.succeed(f"rm {ROLL}")
    data = takes_out(machine, 0)
    holds(machine, "system", data, {1: "in_sync", 2: "in_sync"})
    says(machine, "integrity-system-0 .* it had a place, and may hold")
    stop(machine, *CHECKS)


def loses_power(machine: QemuMachine, *numbers: int) -> None:
    machine.succeed(
        *(f"dmsetup wipe_table --noflush integrity-system-{n}" for n in numbers)
    )
    stop(machine, "system")
    reopen(machine, "system", *numbers)


def has_a_later_number(machine: QemuMachine) -> None:
    make(machine, "fast", 2, 2)
    make(machine, "system", 2)
    stop(machine, *CHECKS)
    assemble(machine, "system", 0)
    machine.succeed(f"mdadm /dev/md/system --add-spare {leg('system', 1)}")
    whole(machine, "system")
    fill(machine, "system")
    stop(machine, "system")


def took_its_place(used: str, entered: str) -> str:
    count = "sed -n 's/^ *Events : //p'"
    return (
        f"mdadm --examine {entered} | grep 'Device Role : Active device 1'"
        f" && test $(mdadm --examine {used} | {count})"
        f" = $(mdadm --examine {entered} | {count})"
    )


def went_past(machine: QemuMachine, held: str) -> int:
    counted, cleared = (
        int(
            machine.succeed(f"mdadm {what} {held} | sed -n 's/^ *{name} : //p'")
        )
        for what, name in (
            ("--examine", "Events"),
            ("--examine-bitmap", "Events Cleared"),
        )
    )
    return counted - cleared


def gives_the_number_of_another_away(machine: QemuMachine) -> None:
    state, held = "/sys/block/md_system/md", leg("system", 0)
    for _ in range(3):
        has_a_later_number(machine)
        starts(machine)
        stop(machine, *CHECKS)
        assemble(machine, "system", 0)
        machine.succeed(
            f"echo 1 | tee {state}/sync_speed_min {state}/sync_speed_max",
            f"mdadm /dev/md/system --add-spare {leg('system', 2)}",
        )
        machine.wait_until_succeeds(f"grep -qx recover {state}/sync_action")
        machine.wait_until_succeeds(took_its_place(held, leg("system", 2)))
        loses_power(machine, 0, 2)
        if (past := went_past(machine, held)) < TOLD:
            message = f"a number was given again in {past} updates of md"
            raise AssertionError(message)
    left = digest(machine, held)
    for n in (0, 2):
        reopen(machine, "system", n, reads=False)
    for _ in range(3):
        starts(machine)
        data = fill(machine, "system")
        stop(machine, *CHECKS)
    reopen(machine, "system", 0, 2)
    starts(machine)
    holds(machine, "system", data, {1: "in_sync"})
    says(machine, "integrity-system-0 .* it had a place, and may hold")
    if digest(machine, held) != left:
        message = "the start wrote over a disk that went on alone"
        raise AssertionError(message)
    stop(machine, *CHECKS)


def goes_on_from_a_cut_before_a_place(machine: QemuMachine) -> None:
    state, fresh = "/sys/block/md_system/md", leg("system", 2)
    for n, back in ((0, {2: "in_sync"}), (1, {})):
        has_a_later_number(machine)
        assemble(machine, "system", n)
        data = fill(machine, "system")
        machine.wait_until_succeeds(f"grep -qx clean {state}/array_state")
        machine.succeed(
            f"echo frozen > {state}/sync_action",
            f"mdadm /dev/md/system --add-spare {fresh}",
        )
        loses_power(machine, n, 2)
        machine.succeed(
            f"mdadm --examine {fresh} | grep 'Device Role : spare'",
            f"mdadm --examine {fresh} | grep 'Array State : [.]*A[.]* '",
        )
        reopen(machine, "system", 1 - n, reads=False)
        starts(machine)
        holds(machine, "system", data, {n: "in_sync", **back})
        stop(machine, *CHECKS)
        reopen(machine, "system", 1 - n)
    says(machine, "integrity-system-2 .* lists an array not whole.*--add-spare")


def waits_for_a_place(machine: QemuMachine) -> None:
    state = "/sys/block/md_fast/md"
    make(machine, "fast", 3)
    stop(machine, "fast")
    assemble(machine, "fast", 0, 1)
    data = fill(machine, "fast")
    machine.succeed(
        "touch /run/opens",
        f"echo 1 | tee {state}/sync_speed_min {state}/sync_speed_max",
        f"echo check > {state}/sync_action",
        f"systemctl restart {RETURN}",
        f"journalctl --unit={RETURN} | grep 'fast-2 .* with no place yet'",
        f"systemctl show --property=ActiveState {READ} | grep activating",
        f"echo 200000 | tee {state}/sync_speed_min {state}/sync_speed_max",
    )
    machine.wait_until_succeeds(
        f"mountpoint -q {FAST}", timeout=dt.timedelta(minutes=1)
    )
    holds(machine, "fast", data, dict.fromkeys(range(3), "in_sync"))
    machine.succeed(f"umount {FAST}")
    stop(machine, "fast")


def identity(machine: QemuMachine, device: str) -> str:
    return (
        machine.succeed(
            f"mdadm --examine {device} | sed -n 's/.*Device UUID : //p'"
        )
        .strip()
        .replace(":", "")
    )


def cuts_a_replace(machine: QemuMachine) -> dict[str, str]:
    data = {}
    for array in CHECKS:
        name, old, new = f"/dev/md/{array}", leg(array, 0), leg(array, 1)
        make(machine, array, 2)
        machine.succeed(
            f"mdadm {name} --fail {old} --remove {old}",
            f"mdadm {name} --add-spare {old}",
        )
        whole(machine, array)
        machine.succeed(f"mdadm {name} --fail {new} --remove {new}")
        data[array] = fill(machine, array)
        machine.succeed(
            f"blkdiscard --force --zeroout {new}",
            f"echo frozen > /sys/block/md_{array}/md/sync_action",
            f"mdadm {name} --add-spare {new}",
        )
        stop(machine, array)
    return data


def takes_up_a_cut_replace(machine: QemuMachine) -> None:
    data = cuts_a_replace(machine)
    disk = "/dev/disk/by-id/virtio-"
    name = machine.succeed(
        f"blkid --match-tag PARTUUID --output value {partition('b', 1)}"
    ).strip()
    starts(machine)
    for array in CHECKS:
        holds(machine, array, data[array], {0: "in_sync"})
    beside = ",".join(
        f'"md_{array}":["{identity(machine, leg(array, 0))}"]'
        for array in CHECKS
    )
    record = f'"new":"{disk}b","old":"{disk}z","start":"{name}"}}'
    for known in ("", beside):
        machine.succeed(
            f"""echo '{{"beside":{{{known}}},{record}' > {REPLACES}""",
            f"systemctl restart {RESUME}",
        )
        if not known:
            machine.wait_until_succeeds(
                f"journalctl --unit={RESUME}"
                " | grep 'it waits.*no disk can be replaced now'",
                timeout=WAIT,
            )
    machine.wait_until_succeeds(f"test ! -e {REPLACES}", timeout=WAIT)
    for array in CHECKS:
        holds(machine, array, data[array], dict.fromkeys(range(2), "in_sync"))
    machine.succeed("mountpoint /boot/esp-1", "umount /boot/esp-1")
    stop(machine, *CHECKS)


def says_that_the_return_hangs(machine: QemuMachine) -> None:
    make(machine, "system", 2, 2, 3)
    make(machine, "fast", 2, 2)
    machine.succeed(
        f"mdadm /dev/md/system --remove {legs('system', 2, 3)}",
        "dmsetup suspend integrity-system-2",
    )
    machine.fail(f"systemctl restart {RETURN}")
    pair = dict.fromkeys(range(2), "in_sync")
    expect(machine, "system", {**pair, 3: SPARE})
    unhealthy(machine, f"virtio-c: integrity-system-2{STRAYED}")
    machine.succeed(
        "dmsetup resume integrity-system-2", f"systemctl restart {RETURN}"
    )
    expect(machine, "system", {**pair, 2: "spare", 3: SPARE})
    stop(machine, *CHECKS)


def ends_a_cut_add(machine: QemuMachine) -> None:
    state, fresh = "/sys/block/md_fast/md", leg("fast", 1)
    make(machine, "system", 2)
    make(machine, "fast", 2)
    stop(machine, *CHECKS)
    assemble(machine, "fast", 0)
    data = fill(machine, "fast")
    machine.succeed(
        f"echo frozen > {state}/sync_action",
        f"mdadm /dev/md/fast --add-spare {fresh}",
        f"dd if={fresh} of=/run/fresh bs=4096 skip=1 count=2 iflag=direct"
        f" {QUIET}",
        f"echo idle > {state}/sync_action",
    )
    whole(machine, "fast")
    machine.succeed(f"mdadm /dev/md/fast --add-spare {leg('fast', 2)}")
    stop(machine, "fast")
    machine.succeed(
        f"dd if=/run/fresh of={fresh} bs=4096 seek=1 count=2 oflag=direct"
        f" conv=notrunc {QUIET}",
        f"mdadm --examine {leg('fast', 0)} | grep 'Array State : AA '",
        f"mdadm --examine {fresh} | grep 'Device Role : spare'",
    )
    starts(machine)
    whole(machine, "fast")
    holds(machine, "fast", data, {0: "in_sync", 1: "in_sync", 2: "spare"})
    stop(machine, *CHECKS)


def ran_elsewhere(machine: QemuMachine, array: str, n: int) -> str:
    machine.succeed(
        f"mdadm --create /dev/md/{array} --run --force --name={array}"
        " --homehost=any --level=1 --raid-devices=2 --assume-clean"
        f" --bitmap=internal --bitmap-chunk=1M {leg(array, n)} missing"
    )
    for _ in range(10):
        stop(machine, array)
        assemble(machine, array, n)
        machine.succeed(
            f"dd if=/dev/urandom of=/dev/md/{array} bs=4K count=1"
            f" oflag=direct {QUIET}"
        )
    stop(machine, array)
    newer, older = (
        f"$(mdadm --examine {leg(array, each)} | sed -n 's/^ *Events : //p')"
        for each in (n, 0)
    )
    machine.succeed(f"test {newer} -gt {older}")
    return digest(machine, leg(array, n))


def leaves_the_disk_of_another_server(machine: QemuMachine) -> None:
    data, left = {}, {}
    for array in CHECKS:
        make(machine, array, 2)
        data[array] = fill(machine, array)
        stop(machine, array)
        left[array] = ran_elsewhere(machine, array, 2)
    version = ",".join(
        machine.succeed(
            f"blkid --match-tag PARTUUID --output value {partition(serial, 1)}"
        ).strip()
        for serial in "ab"
    )
    machine.succeed(
        f"echo 'quiet monad.disks={version}' >/run/words",
        "mount --bind /run/words /proc/cmdline",
    )
    starts(machine)
    for array in CHECKS:
        holds(machine, array, data[array], dict.fromkeys(range(2), "in_sync"))
        if digest(machine, leg(array, 2)) != left[array]:
            message = f"the start wrote on the {array} of another server"
            raise AssertionError(message)
    machine.succeed(
        "umount /proc/cmdline",
        "journalctl --unit=monad-arrays"
        " | grep 'fast-2 is on a disk whose system is of another array'",
    )
    code, said = machine.execute(joining("c", "none"))
    counts = "it ran in another array than md_system: if nothing on it counts"
    _, found, step = said.partition(f"{counts}, run ")
    if code != REFUSED or not found:
        message = f"join takes the disk of another server: {code}, {said}"
        raise AssertionError(message)
    machine.succeed(
        step.partition(", then try again")[0].replace("sudo ", ""),
        'test -z "$(wipefs --noheadings /dev/disk/by-id/virtio-c)"',
    )
    stop(machine, *CHECKS)
    divide(machine, "c")
    for array in CHECKS:
        open_leg(machine, array, 2)


def splits(machine: QemuMachine, array: str, n: int, *others: int) -> str:
    assemble(machine, array, n)
    for other in others:
        machine.succeed(
            f"mdadm /dev/md/{array} --add-spare {leg(array, other)}"
        )
        whole(machine, array)
    data = fill(machine, array)
    machine.wait_until_succeeds(
        f"grep -qx clean /sys/block/md_{array}/md/array_state"
    )
    stop(machine, array)
    return data


def counted(machine: QemuMachine, array: str, n: int) -> int:
    held = leg(array, n)
    return int(
        machine.succeed(f"mdadm --examine {held} | sed -n 's/^ *Events : //p'")
    )


def counts_alike(
    machine: QemuMachine, array: str, *halves: tuple[int, ...]
) -> None:
    low, high = sorted(
        halves, key=lambda half: counted(machine, array, half[0])
    )
    goal = counted(machine, array, high[0])
    assemble(machine, array, *low)
    state = f"{entry(machine, f'integrity-{array}-{low[0]}')}/state"
    machine.succeed("sleep 1")
    for _ in range(goal - counted(machine, array, low[0])):
        machine.succeed(f"echo -writemostly > {state}")
    stop(machine, array)
    if {counted(machine, array, n) for half in halves for n in half} != {goal}:
        message = f"the halves of {array} do not count alike"
        raise AssertionError(message)


def joins_no_halves_that_count_alike(machine: QemuMachine) -> None:
    machine.succeed("ln --symbolic /run/current-system/sw /run/judge")
    for array in CHECKS:
        make(machine, array, 2)
        stop(machine, array)
    splits(machine, "system", 0, 1)
    splits(machine, "system", 1, 0)
    data = {
        "system": splits(machine, "system", 0, 2),
        "fast": splits(machine, "fast", 0),
    }
    splits(machine, "system", 1, 3)
    splits(machine, "fast", 1, 2)
    counts_alike(machine, "system", (0, 2), (1, 3))
    counts_alike(machine, "fast", (0,), (1, 2))
    left = {array: digest(machine, leg(array, 1)) for array in CHECKS}
    reopen(machine, "system", 2, 3, reads=False)
    reopen(machine, "fast", 2, reads=False)
    starts(machine)
    for array in CHECKS:
        holds(machine, array, data[array], {0: "in_sync"})
        if digest(machine, leg(array, 1)) != left[array]:
            message = f"the start wrote on the half of {array} it left out"
            raise AssertionError(message)
    machine.succeed(
        "journalctl --unit=monad-arrays"
        " | grep 'fast-1: nothing shows that it ran to the end with the fast'"
    )
    stop(machine, *CHECKS)
    reopen(machine, "system", 2, 3)
    reopen(machine, "fast", 2)
    machine.succeed("rm /run/judge")


def cuts_a_replace_in_its_format(machine: QemuMachine, command: str) -> None:
    for array in CHECKS:
        make(machine, array, 3)
        held = leg(array, 1)
        machine.succeed(
            f"mdadm /dev/md/{array} --fail {held} --remove {held}",
            f"dmsetup remove --retry integrity-{array}-1",
        )
        fill(machine, array)
    machine.succeed(
        f"mkdir --parents {KEEPS}",
        "sgdisk --zap-all /dev/disk/by-id/virtio-b",
        "udevadm settle",
        wiping(command, "true")
        + "; pkill -KILL 'monad-disks|integritysetup'; wait $! || true",
        "dmsetup ls | grep temporary-cryptsetup",
    )


def goes_on_without_a_disk(machine: QemuMachine, command: str) -> None:
    lost = " && ".join(
        f"dmsetup wipe_table --noflush integrity-{array}-0"
        f" && dd if=/dev/urandom of=/dev/md/{array} bs=4K count=1 oflag=direct"
        f" {QUIET}"
        for array in CHECKS
    )
    machine.succeed(
        wiping(command, "pgrep integritysetup")
        + f"; pkill -STOP monad-disks && cp --archive {KEEPS} /run/left"
        f" && {lost} && pkill -CONT monad-disks && wait $! || test $? -eq 1",
        f"test ! -e {REPLACES}",
        "grep --quiet drawn /run/left/replace.json",
    )


def starts_from_the_disk_left_behind(machine: QemuMachine) -> None:
    for array in CHECKS:
        stop(machine, array)
        reopen(machine, array, 0)
        reopen(machine, array, 2, reads=False)
    pull(machine, "c")
    chosen = machine.succeed(
        f"blkid --match-tag PARTUUID --output value {partition('a', 1)}"
    ).strip()
    machine.succeed(
        "ln --symbolic /run/current-system/sw /run/judge",
        f"mv {KEEPS} /run/went-on && cp --archive /run/left {KEEPS}",
        f"echo 'quiet monad.disk={chosen}' >/run/words",
        "mount --bind /run/words /proc/cmdline",
    )
    starts(machine)
    expect(machine, "system", {0: "in_sync"})
    machine.succeed(
        "grep --line-regexp menu /run/monad-disks-start",
        "umount /proc/cmdline",
    )


def leaves_the_newest_copy(machine: QemuMachine) -> None:
    disk = "/dev/disk/by-id/virtio-"
    command = f"monad-disks replace {disk}z {disk}b"
    cuts_a_replace_in_its_format(machine, command)
    goes_on_without_a_disk(machine, command)
    newest = {array: fill(machine, array) for array in CHECKS}
    starts_from_the_disk_left_behind(machine)

    _, said = machine.execute(STATUS)
    for typed in re.findall(r"sudo (monad-disks replace \S+ [^ ,]+)", said):
        machine.execute(typed)
    refused(machine, f"{command} 2>&1", "was left out of md_system, and may")
    unhealthy(
        machine,
        f"leave {disk}b as it is, connect each disk that is missing, ",
    )
    machine.succeed(f"cp /run/left/replace.json {REPLACES}")
    refused(machine, f"{command} 2>&1", "a set wrote on it since its format")

    machine.execute("mdadm --stop /dev/md_fast")
    stop(machine, "system")
    machine.succeed(f"rm --recursive {KEEPS} && mv /run/went-on {KEEPS}")
    starts(machine)
    machine.execute("mdadm --stop /dev/md_fast")
    assemble(machine, "fast", 1)
    for array in CHECKS:
        if digest(machine, f"/dev/md/{array}") != newest[array]:
            message = f"the newest copy of {array} is lost"
            raise AssertionError(message)


def opened(machine: QemuMachine) -> None:
    machine.start()
    machine.wait_for_unit("multi-user.target")
    machine.succeed("modprobe btrfs")
    divide(machine, "abcd")
    for array, count in (("system", 4), ("fast", 3)):
        for n in range(count):
            open_leg(machine, array, n)


def returned(machine: QemuMachine) -> None:
    opened(machine)
    waits_for_a_slow_disk(machine)
    gives_a_number_again(machine)
    resumes_a_copy(machine)
    tears_a_copy(machine)
    comes_back_erased(machine)
    grows_from_one_disk(machine)
    keeps_a_cut_copy(machine)
    leaves_the_other_half(machine)


def placed(machine: QemuMachine) -> None:
    opened(machine)
    comes_back_beside_any_number(machine)
    gives_the_number_of_another_away(machine)
    goes_on_from_a_cut_before_a_place(machine)
    waits_for_a_place(machine)
    takes_up_a_cut_replace(machine)
    says_that_the_return_hangs(machine)
    ends_a_cut_add(machine)
    leaves_the_disk_of_another_server(machine)
    joins_no_halves_that_count_alike(machine)
    leaves_the_newest_copy(machine)
