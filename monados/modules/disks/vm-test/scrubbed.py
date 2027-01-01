# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

from typing import TYPE_CHECKING

from steps import (
    CHECKS,
    FAST,
    LARGE,
    RENEWED,
    ROOM,
    SCRUBS,
    SMALL,
    STATUS,
    STOPPED,
    TRY,
    UNSCRUBBED,
    WAIT,
    answers,
    aside,
    boot,
    boot_whole,
    changes,
    chunks,
    copy,
    corrupt,
    declare,
    end_scrub,
    ends_whole,
    filling,
    greets,
    healthy,
    install,
    mends,
    mismatches,
    never,
    partition,
    pull,
    refused,
    replacing,
    scrub_slowly,
    start,
    unallocated,
    unhealthy,
)

if TYPE_CHECKING:
    from test_driver.machine import QemuMachine


STARTS_PAST_THE_LIMIT = 6


def cut(unit: str) -> str:
    return f" was cut: run sudo systemctl start --no-block {unit}"


def count_repairs(machine: QemuMachine) -> None:
    leg, unit = "integrity-fast-1", CHECKS["fast"]
    (at,) = changes(
        machine,
        ((partition("b", 4), SMALL, 64),),
        ((f"{FAST}/r3", 128),),
    )
    before = mismatches(machine, leg)
    corrupt(machine, partition("b", 4), at)
    machine.succeed(start(unit))
    met = mismatches(machine, leg)
    if met == before:
        message = "no check read the corrupted block of the partner"
        raise AssertionError(message)
    gave = (
        "fast: whole, but /dev/disk/by-id/virtio-b gave blocks that did not"
        " read, and md wrote them again from the other copy: run sudo "
    )
    answers(machine, 0, gave, f"by {unit}, which met ")
    greets(machine, f"\n{gave}")
    machine.succeed(start(unit))
    answers(machine, 0, "fast: whole\n")
    if mismatches(machine, leg) != met:
        message = "the check did not write the corrupted block again"
        raise AssertionError(message)


def loses_a_file(machine: QemuMachine) -> None:
    path, array = f"{FAST}/r4", "/dev/md/fast"
    (at,) = changes(machine, ((array, SMALL, 64),), ((path, 128),))
    corrupt(machine, array, at)
    machine.fail(f"cat {path} > /dev/null")
    both = " and ".join(f"/dev/disk/by-id/virtio-{each}" for each in "ab")
    unhealthy(
        machine,
        f"fast: not whole\n  {both}: fast had errors: as root, run ",
    )
    machine.fail(mends(machine, FAST))
    unhealthy(machine, f"{both}: fast had errors\n  a full scrub met blocks")
    step = mends(machine, FAST)
    machine.succeed(f"rm {path}", "sync", step, f"touch {FAST}/mended", "sync")
    answers(machine, 0, "fast: whole\n  last full scrub 20")


def cut_checks(machine: QemuMachine) -> None:
    unit, state = CHECKS["fast"], "/sys/block/md_fast/md"
    for stop in (
        f"systemctl stop {unit}",
        "mdadm --action=idle /dev/md_fast",
    ):
        machine.succeed(
            f"echo 10000 > {state}/sync_speed_max",
            f"systemctl start --no-block {unit}",
        )
        machine.wait_until_succeeds(f"grep -qx check {state}/sync_action")
        machine.succeed(stop, f"grep -qx idle {state}/sync_action")
        machine.wait_until_succeeds(f"systemctl is-failed {unit}")
        machine.succeed(f"systemctl reset-failed {unit}")
        answers(machine, UNSCRUBBED, cut(unit))
        machine.succeed(f"echo system > {state}/sync_speed_max", start(unit))
        answers(machine, 0)


def queue_a_check(machine: QemuMachine) -> None:
    unit = CHECKS["system"]
    stamp = f"stamp-{unit.removesuffix('.service')}.timer"
    machine.succeed(
        "touch /persist/queued", f"systemctl start --no-block {unit}"
    )
    machine.wait_until_succeeds(
        f"stat --format=%Y /var/lib/systemd/timers/{stamp} | grep -qx 1",
        timeout=WAIT,
    )
    again = f"systemctl start --no-block --job-mode=ignore-dependencies {unit}"
    machine.succeed(
        *[again] * STARTS_PAST_THE_LIMIT,
        f"systemctl list-jobs | grep '{unit} *start *waiting' >/dev/null",
    )


def checks_in_its_turn(machine: QemuMachine) -> None:
    machine.wait_until_succeeds(
        "test /var/lib/monad-disks/md_system.json -nt /persist/queued",
        timeout=WAIT,
    )


def cut_short(machine: QemuMachine) -> None:
    unit = SCRUBS[LARGE]
    machine.succeed(
        filling(f"{LARGE}/r3", 256),
        "sync",
        f"systemctl start --no-block {unit}",
    )
    machine.wait_until_succeeds(
        f"btrfs scrub status {LARGE} | grep running >/dev/null"
    )
    queue_a_check(machine)
    machine.succeed("systemctl stop persist-large.mount")
    checks_in_its_turn(machine)
    unhealthy(machine, f"not mounted at {LARGE}", " was cut\n")
    machine.succeed("systemctl start persist-large.mount")
    answers(machine, UNSCRUBBED, cut(unit))
    machine.succeed(start(unit))
    answers(machine, 0, f"by {unit}")


def miss_a_disk(machine: QemuMachine) -> None:
    unit = SCRUBS[LARGE]
    pull(machine, "c")
    machine.fail(start(unit))
    unhealthy(machine, "the disk is missing", " was cut\n")
    machine.succeed(
        r"systemd-run --slice='system-monad\x2ddisks\x2dreads.slice'"
        " sleep infinity"
    )
    queue_a_check(machine)
    machine.shutdown()

    aside(machine, RENEWED)
    boot(machine)
    checks_in_its_turn(machine)
    kept = (SCRUBS["/"], SCRUBS[FAST], *CHECKS.values())
    unhealthy(
        machine,
        *(f"by {each}" for each in kept),
        " was cut\n",
        "large: not whole\n  nothing changes on these files",
        "\n  never mount them by hand with the option degraded",
    )
    _, large, rest = machine.execute(STATUS)[1].partition("large: not whole\n")
    greets(machine, large + rest.partition("stick: whole\n")[0])
    machine.wait_until_succeeds("test -e /dev/mapper/large-1", timeout=WAIT)
    machine.succeed(
        f"mount -o degraded,subvol=@large /dev/mapper/large-1 {LARGE}"
    )
    machine.fail(start(unit))
    machine.succeed(
        f"systemctl show --property=ExecMainStatus {unit} | grep =0 >/dev/null"
    )
    unhealthy(machine, " was cut\n")


def replace_during_a_scrub(machine: QemuMachine, recovery: str) -> None:
    unit, command = SCRUBS[LARGE], replacing("c", "d", recovery)
    machine.succeed(filling(f"{LARGE}/r3", 256), "sync")
    digest = machine.succeed(f"sha256sum {LARGE}/r3")
    if (room := unallocated(machine, LARGE)) < ROOM:
        order = chunks(machine, LARGE)
        message = f"the replace meets {room} MiB, not {ROOM}, after {order}"
        raise AssertionError(message)
    pull(machine, "c")
    declare(machine, "c", "d")
    scrub_slowly(machine, LARGE)
    refused(machine, command, f"run btrfs scrub cancel {LARGE},", STOPPED)
    end_scrub(machine, LARGE)
    machine.succeed(f"systemctl start --no-block {unit}")
    machine.wait_until_succeeds(
        f"btrfs scrub status {LARGE} | grep running >/dev/null"
    )
    machine.succeed(
        ends_whole(command),
        f"journalctl --unit {unit} | grep 'the scrub was cut' >/dev/null",
    )
    healthy(machine)
    answers(machine, UNSCRUBBED, never(unit))
    if machine.succeed(f"sha256sum {LARGE}/r3") != digest:
        message = "the data changed while a disk was replaced during a scrub"
        raise AssertionError(message)


def scrubbed(
    installer: QemuMachine,
    machine: QemuMachine,
    scripts: tuple[str, str],
    stick: str,
) -> None:
    recovery = install(installer, machine, scripts, stick)
    units = (*SCRUBS.values(), *CHECKS.values())

    boot_whole(machine)
    untried = "no try of its key yet: run sudo systemctl start --no-block "
    never_yet = (never(unit) for unit in units)
    answers(machine, UNSCRUBBED, f"{untried}{TRY}\n", *never_yet)
    greets(
        machine,
        "\ndisks: whole, but a read or the try of the key stick is late: run ",
    )
    machine.succeed("date --set='+40 days'")
    machine.wait_until_succeeds(STATUS, timeout=WAIT)
    machine.shutdown()

    copy(installer, machine)
    boot_whole(machine)
    machine.succeed(*(start(unit) for unit in (*units, TRY)))
    answers(machine, 0, f"and {TRY} tries", *(f"by {unit}" for unit in units))
    greets(machine, "\ndisks: whole\n")
    machine.succeed(
        f"systemd-analyze security --threshold=50 {CHECKS['system']} {TRY}"
    )
    count_repairs(machine)
    loses_a_file(machine)
    cut_checks(machine)
    cut_short(machine)
    miss_a_disk(machine)
    machine.shutdown()

    copy(installer, machine)
    boot_whole(machine)
    replace_during_a_scrub(machine, recovery)
