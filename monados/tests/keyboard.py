# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

"""Tells by the trace of QEMU when Linux has started its PS/2 keyboard."""

import datetime as dt
import re
import time
from pathlib import Path
from typing import TYPE_CHECKING

if TYPE_CHECKING:
    from test_driver.machine import QemuMachine

TRACED = (
    "-trace ps2_kbd_reset -trace pckbd_kbd_write_command"
    ' -trace ps2_write_keyboard -D "$TMPDIR/keyboard"'
)
RESET = "ps2_kbd_reset "
OF_LINUX = "pckbd_kbd_write_command 0xd3\n"
ENABLED = re.compile(r"^ps2_write_keyboard \S+ val 244$", re.MULTILINE)
STARTS = dt.timedelta(minutes=5)


def is_started(trace: str) -> bool:
    _, reset, start = trace.rpartition(RESET)
    _, linux, rest = start.rpartition(OF_LINUX)
    return bool(reset and linux and ENABLED.search(rest))


def wait_for_keyboard(machine: QemuMachine) -> None:
    trace = Path(machine.state_dir, "keyboard")
    end = time.monotonic() + STARTS.total_seconds()
    with machine.nested("waiting for Linux to start the keyboard"):
        while time.monotonic() < end:
            if trace.exists() and is_started(trace.read_text("utf-8")):
                return
            time.sleep(0.1)
    message = "Linux never started the keyboard"
    raise AssertionError(message)
