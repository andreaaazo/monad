# SPDX-FileCopyrightText: 2027 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import time
from typing import TYPE_CHECKING

from steps import WAIT, ask_the_desktop, open_the_desktop

if TYPE_CHECKING:
    from test_driver.machine import QemuMachine

ATTEMPTS = 6
ANSWER = 5

CHOSEN = "answer"
NODE = "node"
FRAME = "frame.png"
PICKER = "/run/picks-the-screen"
WINDOW = "class: xdg-desktop-portal-gtk"


def as_the_person(person: str, command: str) -> str:
    return (
        f"runuser --login {person} --command '"
        "export XDG_RUNTIME_DIR=/run/user/$(id --user);"
        " export DBUS_SESSION_BUS_ADDRESS=unix:path=$XDG_RUNTIME_DIR/bus;"
        f" {command}'"
    )


def draw_with_the_processor(machine: QemuMachine, person: str) -> None:
    machine.succeed(
        "grep --quiet libLLVM /proc/$(pgrep --exact .Hyprland-wrapp)/maps",
        as_the_person(
            person,
            (
                "WAYLAND_DISPLAY=wayland-1 timeout 50"
                " vkcube --wsi wayland --c 30 >cube 2>&1"
                " && grep --quiet llvmpipe cube"
            ),
        ),
    )


def choose_a_file(machine: QemuMachine, person: str) -> None:
    machine.succeed(
        as_the_person(person, "touch chosen"),
        as_the_person(
            person, f"ask-the-portal choose {CHOSEN} >/dev/null 2>&1 &"
        ),
    )
    machine.wait_until_succeeds(
        ask_the_desktop(person, f"clients | grep --quiet '{WINDOW}'"), WAIT
    )
    for _ in range(ATTEMPTS):
        for key in ("ctrl-l", "ctrl-a"):
            machine.send_key(key)
        machine.send_chars(f"/home/{person}/chosen\n")
        time.sleep(ANSWER)
        if machine.execute(f"test -s /home/{person}/{CHOSEN}")[0] == 0:
            break
    machine.succeed(
        f"grep 'file:///home/{person}/chosen' /home/{person}/{CHOSEN}"
    )


def share_the_screen(machine: QemuMachine, person: str) -> None:
    machine.succeed(
        f"printf '#!/bin/sh\\necho [SELECTION]/screen:Virtual-1\\n' >{PICKER}",
        f"chmod 755 {PICKER}",
        as_the_person(
            person,
            (
                "mkdir --parents .config/hypr;"
                f" echo screencopy:custom_picker_binary = {PICKER}"
                " >.config/hypr/xdph.conf;"
                " systemctl --user restart xdg-desktop-portal-hyprland.service"
                " xdg-desktop-portal.service"
            ),
        ),
        as_the_person(
            person,
            (
                "WAYLAND_DISPLAY=wayland-1 vkcube --wsi wayland"
                " >/dev/null 2>&1 &"
            ),
        ),
        as_the_person(person, f"ask-the-portal share {NODE} >/dev/null 2>&1 &"),
    )
    machine.wait_until_succeeds(f"test -s /home/{person}/{NODE}", WAIT)
    machine.succeed(
        as_the_person(person, f"timeout 30 take-a-frame $(<{NODE}) {FRAME}"),
        f"test $(magick /home/{person}/{FRAME} -format %k info:) -gt 100",
    )


def main(machine: QemuMachine, person: str) -> None:
    machine.start()
    machine.succeed("dmesg --console-off", "udevadm settle", "loadkeys us")
    machine.succeed("systemctl restart getty@tty1.service")
    open_the_desktop(machine, person)
    draw_with_the_processor(machine, person)
    choose_a_file(machine, person)
    share_the_screen(machine, person)
