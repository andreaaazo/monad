# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import datetime as dt
from typing import TYPE_CHECKING

if TYPE_CHECKING:
    from test_driver.machine import QemuMachine

WAIT = dt.timedelta(seconds=60)

LID = """
import fcntl, os, struct, time
SETTINGS = ((0x40045564, 5), (0x4004556D, 0))
lid = os.open("/dev/uinput", os.O_WRONLY)
for request, value in SETTINGS:
    fcntl.ioctl(lid, request, value)
fcntl.ioctl(lid, 0x405C5503, struct.pack("HHHH80sI", 0x19, 1, 1, 1, b"Lid", 0))
fcntl.ioctl(lid, 0x5501)
time.sleep(2)
for kind, value in ((5, 1), (0, 0)):
    os.write(lid, struct.pack("llHHi", 0, 0, kind, 0, value))
time.sleep(60)
"""


def expect_awake(server: QemuMachine) -> None:
    said = "journalctl --boot --unit systemd-logind --quiet --grep"
    refused = f"{said} 'Requested suspend operation not supported'"
    server.send_key("sleep")
    server.wait_until_succeeds(refused, timeout=WAIT)
    server.succeed(f"python3 -c '{LID}' >/dev/null 2>&1 &")
    server.wait_until_succeeds(f"{said} 'Lid closed'", timeout=WAIT)
    server.succeed("loginctl && loginctl && journalctl --sync")
    refusals = server.succeed(f"{refused} | wc --lines")
    if refusals != "1\n":
        message = f"one refusal is {refusals!r}, not '1\\n'"
        raise AssertionError(message)
