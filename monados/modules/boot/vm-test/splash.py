# SPDX-FileCopyrightText: 2027 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import datetime as dt
import time
from pathlib import Path
from typing import TYPE_CHECKING

from steps import hear

if TYPE_CHECKING:
    from test_driver.machine import QemuMachine

WAIT = dt.timedelta(minutes=2)
SETTLED = 3
ATTEMPTS = 20

PROMPT = r"Please enter passphrase"
OPEN = "zyxz".translate(str.maketrans("yz", "zy"))
INITRD = "zstd --decompress --stdout /run/booted-system/initrd | grep --text"


def picture(machine: QemuMachine, name: str) -> bytes:
    machine.screenshot(name)
    return (Path(machine.out_dir) / f"{name}.png").read_bytes()


def type_until_it_shows(
    machine: QemuMachine, letter: str, before: bytes
) -> None:
    for _ in range(ATTEMPTS):
        machine.send_chars(letter)
        time.sleep(SETTLED)
        if picture(machine, "typed") != before:
            return
    message = "the prompt takes no letter"
    raise AssertionError(message)


def main(machine: QemuMachine) -> None:
    machine.start()
    machine.wait_for_text(PROMPT, WAIT)
    asked = picture(machine, "asked")

    machine.send_chars("wrong\n")
    hear(machine, "Failed to activate with specified passphrase", 60)
    type_until_it_shows(machine, OPEN[0], asked)
    machine.wait_for_text(PROMPT, WAIT)

    machine.send_chars(f"{OPEN[1:]}\n")
    machine.wait_for_unit("multi-user.target")
    machine.succeed(
        "test -b /dev/mapper/opened",
        f"{INITRD} label-freetype.so >/dev/null",
        f"test $({INITRD} --count --regexp=libpango --regexp=libX11) = 0",
    )
