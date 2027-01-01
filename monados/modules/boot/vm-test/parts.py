# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import re
import shutil
from pathlib import Path
from typing import TYPE_CHECKING

from steps import (
    ENROLLED,
    PERSISTED,
    QUERY,
    RECOVERY,
    WRITES,
    enter,
    expect,
    hear,
    install_server,
    keep,
    mounted,
    start,
)

if TYPE_CHECKING:
    from steps import Server
    from test_driver.machine import QemuMachine

IN_A_ROW = 3
RESTARTS = "journalctl --quiet --boot --unit=monad-boot-restarts"

STICK_IMAGE = "empty2.qcow2"


def typed_by_hand(machine: QemuMachine, server: Server, recovery: str) -> None:
    stick = machine.state_dir / STICK_IMAGE
    stick.rename(aside := machine.state_dir / "aside")
    machine.start()
    for typed in (*("wrong",) * 4, recovery):
        hear(machine, QUERY, 90)
        machine.send_console(f"{typed}\n")
    machine.wait_for_unit("multi-user.target")
    expect(machine, server, ("first", True), "the right passphrase, the fifth")
    machine.shutdown()
    aside.replace(stick)


def panic(machine: QemuMachine, then: str) -> None:
    machine.execute("echo c >/proc/sysrq-trigger", check_output=False)
    hear(machine, then, 60)


def panic_and_stay_off(machine: QemuMachine, server: Server) -> None:
    machine.start(allow_reboot=True)
    machine.wait_for_unit("multi-user.target")
    machine.succeed(WRITES.format(server.second), "sync")
    for _ in range(IN_A_ROW):
        panic(machine, "Rebooting in 10 seconds")
        machine.connected = False
        machine.wait_for_unit("multi-user.target")
        expect(machine, server, ("second", True), "a restart after a panic")
    machine.succeed(f"{RESTARTS} --grep 'The next panic stops this server'")
    panic(machine, "end Kernel panic")
    machine.crash()
    start(machine)
    expect(machine, server, ("second", True), "after the last panic")
    for fault in ("Dependency failed for /gone", "broken.service: Failed with"):
        machine.wait_until_succeeds(
            f"journalctl --boot --quiet --grep '{fault}'", timeout=60
        )
    machine.shutdown()


def reach(machine: QemuMachine, client: QemuMachine, server: Server) -> None:
    client.start()
    machine.start(allow_reboot=True)
    machine.wait_for_unit("multi-user.target")
    expect(machine, server, ("second", True), "on other parts")
    machine.succeed(
        "journalctl --boot --dmesg --quiet --grep"
        " 'md_system: active with 2 out of 2 mirrors'"
    )
    mounted(machine, *server.partitions)
    machine.wait_until_succeeds(
        "findmnt --mountpoint /persist/fast", timeout=60
    )
    enter(machine, client)


def stopped(machine: QemuMachine, failed: str) -> str:
    before = len(machine.get_console_log())
    machine.reboot()
    hear(machine, "a monadOS with another number", 90)
    hear(machine, "Startup finished", 60)
    said = machine.get_console_log()[before:]
    if not re.search(rf"{failed} +loaded +failed", said) or "sysrq" in said:
        message = f"a start that stops without {failed}: {said}"
        raise AssertionError(message)
    return said


def stop_and_choose(machine: QemuMachine, server: Server) -> None:
    lost = Path(server.second).name
    machine.succeed(f"mknod /nix/.rw-store/upper/{lost} c 0 0", "sync")
    missing = stopped(machine, "initrd-find-nixos-closure.service")
    machine.reboot()
    hear(machine, "GNU GRUB", 60)
    for key in ("down", "ret"):
        machine.send_key(key)
    machine.wait_for_unit("multi-user.target")
    expect(machine, server, ("first", True), "another number, chosen")
    machine.succeed(
        "mount --mkdir --options subvolid=5 /dev/mapper/system /run/top",
        "mv /run/top/@nix /run/top/@gone",
        "sync",
    )
    unmounted = stopped(machine, "sysroot-nix.mount")
    blamed = "disks it opened: "
    if blamed + server.second not in missing or blamed in unmounted:
        message = "the version is blamed when it is there, or the reverse"
        raise AssertionError(message)
    machine.send_key("alt-sysrq-c")
    hear(machine, "end Kernel panic", 60)
    machine.crash()


def restart_before_the_unlock(machine: QemuMachine) -> None:
    machine.start(allow_reboot=True)
    machine.wait_for_unit("multi-user.target")
    machine.succeed("dd if=/dev/zero of=/dev/md/system bs=1M count=16", "sync")
    machine.reboot()
    for said in ("sysrq: Trigger a crash", "GNU GRUB"):
        hear(machine, said, 90)
    machine.crash()


def parts(
    installer: QemuMachine,
    machine: QemuMachine,
    changed: QemuMachine,
    client: QemuMachine,
    server: Server,
) -> None:
    keys, said = install_server(installer, server, *PERSISTED)
    for one in (machine, changed):
        shutil.copyfile(keys / Path(ENROLLED).name, one.efi_vars_path)
    keep(installer.state_dir, machine.state_dir)
    typed_by_hand(machine, server, RECOVERY.findall(said)[0])
    panic_and_stay_off(machine, server)
    keep(machine.state_dir, changed.state_dir)
    reach(changed, client, server)
    stop_and_choose(changed, server)
    restart_before_the_unlock(machine)
