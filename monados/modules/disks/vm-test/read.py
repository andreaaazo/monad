# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

from typing import TYPE_CHECKING

from steps import (
    FAST,
    FIRST,
    FULL,
    PULLED,
    QUIET,
    READ,
    REPLACES,
    RETURN,
    ROOM,
    SCRUBS,
    STATUS,
    SYSTEM,
    WAIT,
    aside,
    asked,
    boot,
    copied_whole,
    corrupt,
    crowd,
    declare,
    expect,
    filling,
    hashes,
    healthy,
    install,
    limit,
    mends,
    partition,
    pull,
    pull_under_writes,
    replacing,
    run_apart,
    start,
    unhealthy,
    until,
    whole,
    written,
    written_at,
)

if TYPE_CHECKING:
    from test_driver.machine import QemuMachine

LOOK = "look /dev/disk/by-id/virtio-a"
WRITE = LOOK.replace(" ", " --write ", 1)
SLOWLY = 8 << 20


def loses_a_block(machine: QemuMachine) -> None:
    whole(machine, "system")
    held = partition("b", 2)
    before = hashes(machine, held, SYSTEM)
    machine.succeed(filling("/persist/kept", ROOM // 16), "sync")
    after = hashes(machine, held, SYSTEM)
    corrupt(machine, held, written_at(before, after, FULL))
    machine.shutdown()


def names_the_file(machine: QemuMachine, *steps: str) -> None:
    unhealthy(machine, "holds blocks that do not read", *steps)
    machine.succeed(
        f"eval \"$({STATUS} | sed -n 's/.*sudo \\(.*path.\\) names.*/\\1/p')\""
        " | grep 'path: .*kept'"
    )


def stays_out(machine: QemuMachine) -> str:
    boot(machine)
    machine.wait_until_succeeds(f"systemctl is-failed {READ}", timeout=WAIT)
    names_the_file(machine, f"monad-disks {LOOK} shows", "in old/system: copy")
    machine.succeed(
        f"journalctl --boot --unit={READ}"
        " | grep 'went out: integrity-system-0 of .*virtio-a,'",
    )
    expect(machine, "system", {1: "in_sync"})
    return machine.succeed("sha256sum /dev/mapper/integrity-system-0")


def reads_slowly(machine: QemuMachine) -> None:
    scrub, limits = SCRUBS["/"], "/sys/fs/btrfs/*/devinfo/1/scrub_speed_max"
    slow = f"/run/systemd/system/{scrub}.d/slow.conf"
    machine.succeed(
        f"echo 1M | tee {limits}",
        f"mkdir $(dirname {slow})",
        r"printf '[Service]\nExecStart=\nExecStart=%s scrub start -B --limit 1M"
        rf" /\n' $(type -P btrfs) > {slow}",
        "systemctl daemon-reload",
        f"systemctl start --no-block {scrub}",
    )
    machine.wait_until_succeeds(
        "btrfs scrub status / | grep running >/dev/null"
    )
    machine.succeed(f"systemctl restart {RETURN}")
    machine.wait_until_succeeds(
        f"journalctl --boot --unit={scrub} | grep 'the scrub was cut'"
    )
    machine.wait_until_succeeds("btrfs scrub cancel /")
    machine.wait_until_succeeds(
        f"systemctl show --property=Result {READ}"
        " | grep -x Result=exit-code >/dev/null"
    )
    unhealthy(machine, "  scrub /: operation canceled\n")
    expect(machine, "system", {1: "in_sync"})
    machine.succeed(
        f"systemctl restart {RETURN}",
        f"systemctl start --no-block {scrub}",
        f"systemctl list-jobs | grep '{scrub} *start *waiting'",
        f"systemctl list-jobs | grep '{READ} *start *running'",
        "systemctl is-active systemd-user-sessions.service",
        f"({STATUS} || test $? = 1) | grep 'md_system holds is read before'",
        f"systemctl stop {READ}",
        f"systemctl show --property=Result {READ}"
        " | grep -x Result=success >/dev/null",
        f"journalctl --boot --unit={READ} | grep 'stopped before its end'",
    )
    expect(machine, "system", {1: "in_sync"})
    machine.succeed(f"systemctl stop {scrub}", f"echo 0 | tee {limits}")


def loses_a_closed_block(machine: QemuMachine) -> None:
    whole(machine, "fast")
    held = partition("b", 3)
    before = hashes(machine, held, SYSTEM)
    machine.succeed(filling(f"{FAST}/kept", ROOM // 16), "sync")
    machine.succeed(f"sha256sum < {FAST}/kept > /persist/kept.sum", "sync")
    corrupt(
        machine, held, written_at(before, hashes(machine, held, SYSTEM), FULL)
    )


def stays_closed(machine: QemuMachine) -> str:
    boot(machine, fast=False)
    machine.wait_until_succeeds(f"systemctl is-failed {READ}", timeout=WAIT)
    names_the_file(machine, f"monad-disks {WRITE} shows", "in old/fast/@fast:")
    machine.succeed(
        "dmesg | sed '1,/read-fast-copy/d' | grep 'start tree-log replay'",
        f"journalctl --boot --unit={READ}"
        " | grep 'md_fast holds blocks .*: integrity-fast-0 of .*virtio-a,'",
    )
    machine.fail(f"mountpoint -q {FAST}")
    machine.fail(
        "(dmsetup ls; losetup --list) | grep 'read-fast\\|monad-disks'"
    )
    expect(machine, "fast", {1: "in_sync"})
    return machine.succeed(
        "sha256sum /dev/mapper/integrity-fast-0",
        "dd if=/dev/md_fast bs=64K iflag=direct conv=noerror,sync | sha256sum",
    )


def reads_the_fast_data(machine: QemuMachine) -> None:
    limit(machine, bps_rd=SLOWLY)
    machine.succeed(f"systemctl start --no-block {READ}")
    machine.wait_until_succeeds("dmsetup info read-fast-copy")
    unhealthy(machine, "md_fast holds is read before", "these data open by")


def keeps_looking(machine: QemuMachine) -> None:
    machine.succeed(
        "(echo touch /run/looks; exec sleep infinity) | script --quiet"
        f" --command 'monad-disks {LOOK}' /dev/null > /dev/null 2>&1 &"
    )
    machine.wait_until_succeeds("test -e /run/looks")


def looks_at_both_disks(machine: QemuMachine) -> None:
    machine.succeed(
        asked(
            LOOK,
            "'test $(wc -l < old/fast/@fast/r2) -lt $(wc -l < fast/@fast/r2)"
            " && touch /run/older; touch fast/x old/fast/x"
            " || touch /run/unwritten; exit 3'",
        ),
        "test -e /run/older -a -e /run/unwritten",
    )
    keeps_looking(machine)
    machine.fail("findmnt | grep monad-disks-look")
    machine.succeed("pkill -KILL -x script")
    machine.wait_until_fails("dmsetup ls | grep look-")
    machine.wait_until_fails("systemctl is-active monad-disks-look")
    machine.succeed("rm /run/looks")
    keeps_looking(machine)


def writes(typed: str) -> str:
    return (
        f"({typed}) | script --quiet --return --flush"
        f" --command 'monad-disks {WRITE}' /run/asks"
    )


def puts_a_file_back(machine: QemuMachine) -> None:
    question = "test $(grep --count 'Write keep' /run/asks) = 2"
    back = "echo 'cp --archive old/fast/@fast/kept copy/; exit'"
    machine.succeed(writes(f"{back}; sleep infinity") + " > /dev/null 2>&1 &")
    machine.wait_until_succeeds(question, timeout=WAIT)
    machine.crash()

    boot(machine, fast=False)
    machine.wait_until_succeeds(f"systemctl is-failed {RETURN}", timeout=WAIT)
    unhealthy(machine, "look --write made on")
    machine.fail(f"systemctl start {READ}")
    expect(machine, "fast", {1: "in_sync"})
    machine.succeed(
        writes(f"echo exit; until {question}; do sleep 1; done; echo keep"),
        "grep 'in all 1 changed, 0 added, 0 removed' /run/asks",
    )


def reads_the_closed_data(machine: QemuMachine) -> None:
    loses_a_closed_block(machine)
    pull_under_writes(machine, "a")
    machine.crash()

    left = stays_closed(machine)
    whole(machine, "system")
    looks_at_both_disks(machine)
    reads_the_fast_data(machine)
    machine.crash()
    if stays_closed(machine) != left:
        message = "a read of the closed data wrote on a disk"
        raise AssertionError(message)

    puts_a_file_back(machine)
    machine.succeed(f"systemctl start {READ}")
    machine.wait_for_unit("uses-the-fast-data.service")
    machine.succeed(f"sha256sum < {FAST}/kept | cmp - /persist/kept.sum")
    written(machine)
    copied_whole(machine, "integrity-fast-0")


def enters_through_a_cut(machine: QemuMachine) -> None:
    held, action = (
        "/dev/mapper/integrity-fast-0",
        "/sys/block/md_fast/md/sync_action",
    )
    out = f"mdadm /dev/md/fast --fail {held} --remove {held}"
    machine.succeed(
        out,
        f"echo frozen > {action}",
        f"mdadm /dev/md/fast --add-spare {held}",
        f"dd if={held} of=/persist/spare bs=4096 skip=1 count=1 iflag=direct"
        f" {QUIET}",
        f"echo idle > {action}",
    )
    whole(machine, "fast")
    machine.wait_until_succeeds(
        f"mdadm --examine-bitmap {held} | grep ' dirty ' | grep -v '(100.0%)'",
        timeout=WAIT,
    )
    machine.succeed(
        out,
        f"dd if=/persist/spare of={held} bs=4096 seek=1 count=1 oflag=direct"
        f" conv=notrunc,fsync {QUIET}",
        "rm /persist/spare && sync",
    )
    machine.crash()

    boot(machine, fast=False)
    machine.wait_for_unit("uses-the-fast-data.service")
    machine.succeed(
        "journalctl --boot --unit=monad-arrays"
        " | grep 'integrity-fast-0 says no place in its array'",
        f"journalctl --boot --unit={RETURN}"
        " | grep 'integrity-fast-0 comes back to md_fast once'",
        f"sha256sum < {FAST}/kept | cmp - /persist/kept.sum",
    )
    written(machine)
    copied_whole(machine, "integrity-fast-0")


def cuts_the_format(machine: QemuMachine, command: str) -> None:
    first = "$(realpath /dev/disk/by-id/virtio-c)1"
    holds = f"until exec 9<{first}; do sleep 0.01; done; sleep 3"
    drawn = f"grep --quiet --no-messages drawn {REPLACES}"
    machine.succeed(
        f"({holds}) 2>/dev/null >&2 &",
        until(command, f"{drawn} && test -e /dev/mapper/integrity-fast-0")
        + "; pkill monad-disks; wait $! || true",
        "while pgrep 'monad-disks|integritysetup'; do sleep 0.1; done",
        f"{drawn} && test -e /dev/mapper/integrity-fast-0",
    )
    unhealthy(machine, "its place stopped before the disk was formatted")


def replaces_during_a_read(machine: QemuMachine, recovery: str) -> None:
    out = "/dev/mapper/integrity-fast-0"
    machine.succeed(
        "systemctl stop persist-fast.mount systemd-cryptsetup@fast",
        f"mdadm /dev/md/fast --fail {out} --remove {out}",
    )
    reads_the_fast_data(machine)
    pull(machine, "a")
    machine.wait_until_succeeds(
        "touch /persist/pulled && sync"
        " && grep -qx 1 /sys/block/md_system/md/degraded"
    )
    declare(machine, "a", "c")
    cuts_the_format(machine, replacing("a", "c", recovery))
    limit(machine)
    machine.succeed(
        f"journalctl --boot --unit={READ}"
        ' | grep "stopped before its end" >/dev/null',
        f"{replacing('a', 'c', recovery)} || test $? -eq 1",
        f"mountpoint -q {FAST} && test ! -e {REPLACES}",
    )
    unhealthy(
        machine,
        "integrity-fast-0 has unreadable blocks",
        "integrity-fast-1 has unreadable blocks",
        "a file may have lost a piece there",
    )
    crowd(machine, "cat")
    healthy(machine)
    machine.succeed(f"sha256sum < {FAST}/kept | cmp - /persist/kept.sum")
    written(machine)
    machine.shutdown()


def read_first(
    installer: QemuMachine,
    machine: QemuMachine,
    scripts: tuple[str, str],
    stick: str,
) -> None:
    install(installer, machine, scripts, stick)

    boot(machine)
    loses_a_block(machine)
    run_apart(machine, "b", FIRST, writes=1)
    left = stays_out(machine)
    machine.crash()
    if stays_out(machine) != left:
        message = "a start wrote on the disk that it left out"
        raise AssertionError(message)

    machine.fail(start(SCRUBS["/"]))
    unhealthy(machine, "a full scrub met blocks that no copy repairs")
    machine.succeed(
        asked(LOOK, "'cp old/system/@persist/kept /persist/kept; exit'"), "sync"
    )
    if machine.succeed("sha256sum /dev/mapper/integrity-system-0") != left:
        message = "a look wrote on the disk that it shows"
        raise AssertionError(message)
    reads_slowly(machine)
    machine.succeed(f"systemctl start {READ}")
    whole(machine, "system")
    expect(machine, "system", dict.fromkeys(range(2), "in_sync"))
    machine.succeed(mends(machine, "/"))
    _, said = machine.execute(STATUS)
    if "had errors" in said or "a full scrub met" in said:
        message = f"the step that mends the system leaves its errors: {said}"
        raise AssertionError(message)
    machine.shutdown()

    aside(machine, PULLED)
    boot(machine, fast=False)
    expect(machine, "system", {0: "in_sync"})
    machine.succeed("sha256sum --check --status /persist/sums")


def read_closed(
    installer: QemuMachine,
    machine: QemuMachine,
    scripts: tuple[str, str],
    stick: str,
) -> None:
    recovery = install(installer, machine, scripts, stick)

    boot(machine)
    reads_the_closed_data(machine)
    enters_through_a_cut(machine)
    replaces_during_a_read(machine, recovery)
