# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import datetime as dt
import re
import shlex
from typing import TYPE_CHECKING

if TYPE_CHECKING:
    from test_driver.machine import QemuMachine

ENTER = "echo exit | script --quiet --command 'login -f alice' /dev/null"
WELL = "services, clock, space: no fault"
BIG = "/data/films/big"
START = dt.timedelta(minutes=2)
MENDED = dt.timedelta(minutes=2)
FILLED = dt.timedelta(minutes=1)


def reads(server: QemuMachine) -> tuple[list[str], str]:
    said = server.succeed(ENTER).replace("\r", "")
    lines = r"^(?:services|clock|space|disk)[:,].*$"
    return re.findall(lines, said, re.MULTILINE), said


def greets(server: QemuMachine, *wanted: str) -> None:
    told, said = reads(server)
    if told != list(wanted):
        message = f"who enters reads {told}, not {list(wanted)}: {said!r}"
        raise AssertionError(message)


def tells(server: QemuMachine, start: str, *wanted: str) -> None:
    told, said = reads(server)
    if len(told) != 1 or not re.match(start, told[0]):
        message = f"who enters reads {told}, not {start} alone: {said!r}"
        raise AssertionError(message)
    command = told[0].partition(", run ")[2]
    typed = shlex.quote(f"{command} 2>&1 | cat")
    more = server.execute(f"su --login alice --command {typed}")[1]
    if missing := [each for each in wanted if each not in more]:
        message = f"{command} does not say {missing}: {more}"
        raise AssertionError(message)


def loses_its_clock(server: QemuMachine, clock: str) -> None:
    server.start()
    server.wait_for_unit("multi-user.target", timeout=START)
    server.wait_for_unit("chronyd.service", timeout=START)
    tells(server, "clock: 2001-01-01 00:0[0-9] UTC,", clock)


def gets_the_time(server: QemuMachine, other: QemuMachine) -> None:
    other.start()
    other.wait_for_unit("chronyd.service", timeout=START)
    now = other.succeed("date --utc '+%F %R'").strip()
    server.succeed(
        f"date --utc --set '{now}'", "systemctl restart chronyd.service"
    )
    server.wait_until_succeeds(
        "timedatectl show --property=NTPSynchronized --value"
        " | grep --line-regexp yes",
        timeout=MENDED,
    )
    greets(server, WELL)


def loses_services(server: QemuMachine) -> None:
    server.fail("systemctl start web")
    server.execute(r"systemctl start 'far\x2daway'")
    server.wait_until_succeeds(
        r"systemctl show --property=SubState --value 'far\x2daway'"
        " | grep --line-regexp auto-restart",
        timeout=FILLED,
    )
    tells(server, "services: 2 failed.", "port 80 is taken", "status=7")
    server.succeed(f"{ENTER} | grep --fixed-strings '  web.service: The web'")
    server.succeed(r"systemctl stop 'far\x2daway'", "systemctl reset-failed")
    greets(server, WELL)


def fills_a_disk(server: QemuMachine) -> None:
    server.succeed(
        "mkdir --parents /data/films",
        f"dd if=/dev/urandom of={BIG} bs=1M count=600 status=none || true",
        "sync --file-system /data",
    )
    tells(server, "space: /data has 0% left.", "/data/films")
    server.succeed(f"rm {BIG}", "btrfs filesystem sync /data")
    greets(server, WELL)


def told(server: QemuMachine, step: str) -> str:
    lines, said = reads(server)
    found = re.fullmatch(step, "\n".join(lines))
    if found is None:
        message = f"who enters reads {lines}, not {step}: {said!r}"
        raise AssertionError(message)
    return f"su --login alice --command {shlex.quote(found[1])}"


def rots(server: QemuMachine) -> None:
    server.succeed(
        "seq --format='spoiled %g' 200000 > /data/rotten",
        "sync --file-system /data",
        "at=$(grep --byte-offset --only-matching --text --max-count=1"
        " 'spoiled 1' /dev/vdb | cut --delimiter=: --fields=1) &&"
        " dd if=/dev/urandom of=/dev/vdb bs=4096 count=1 seek=$((at / 4096))"
        " oflag=direct conv=notrunc status=none",
        "echo 3 > /proc/sys/vm/drop_caches",
    )
    server.fail("cat /data/rotten > /dev/null")
    line = r"disk: /data had errors\. To mend it, run {}; when it ends in an"
    line += r" error, {} names the files that are lost: .*"
    mends = told(server, line.format(r"(sudo .* /data)", r"sudo .*"))
    names = told(server, line.format(r"sudo .* /data", r"(sudo .*)"))
    server.fail(mends)
    server.succeed(f"{names} | grep 'path: rotten'")
    server.succeed("rm /data/rotten", "sync --file-system /data", mends)
    greets(server, WELL)


def closes(server: QemuMachine) -> None:
    server.succeed("mount --options remount,ro /data")
    why = r"disk: /data is read-only, .* To read why, run (sudo dmesg .*); .*"
    server.succeed(told(server, why))
    server.succeed("mount --options remount,rw /data")
    greets(server, WELL)


def main(server: QemuMachine, other: QemuMachine, clock: str) -> None:
    loses_its_clock(server, clock)
    gets_the_time(server, other)
    loses_services(server)
    fills_a_disk(server)
    rots(server)
    closes(server)
