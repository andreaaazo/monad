# SPDX-FileCopyrightText: 2027 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

from typing import TYPE_CHECKING

if TYPE_CHECKING:
    from test_driver.machine import QemuMachine


def main(machine: QemuMachine, person: str, cores: int) -> None:
    stories = (
        f"MONAD_STORIES=1-40 stories -test.parallel {cores}"
        " -test.timeout 18m -test.v"
        ' -test.run "^(TestNoStoryLosesAWord|TestNoThiefStays)$"'
    )
    machine.succeed(f"su --login {person} --command '{stories}' >&2")
