# SPDX-FileCopyrightText: 2027 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import datetime as dt
from typing import TYPE_CHECKING

from steps import hear

if TYPE_CHECKING:
    from test_driver.machine import QemuMachine

WAIT = dt.timedelta(minutes=2)
PROMPT = r"Please enter passphrase"
OPEN = "zyxz".translate(str.maketrans("yz", "zy"))


def read_the_prompt(machine: QemuMachine, picture: str) -> None:
    machine.wait_for_text(PROMPT, WAIT)
    machine.screenshot(picture)


def main(machine: QemuMachine) -> None:
    machine.start()
    read_the_prompt(machine, "asked")
    machine.send_chars("wrong\n")
    hear(machine, "Failed to activate with specified passphrase", 60)
    read_the_prompt(machine, "asked-again")
    machine.send_chars(f"{OPEN}\n")
    machine.wait_for_unit("multi-user.target")
    machine.succeed("test -b /dev/mapper/opened")
