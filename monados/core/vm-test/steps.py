# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import datetime as dt
import re
import time
from contextlib import suppress
from typing import TYPE_CHECKING

if TYPE_CHECKING:
    from collections.abc import Callable, Mapping

    from test_driver.machine import QemuMachine

OPTIONS = (
    "-display none"
    " -smbios type=11,value=io.systemd.credential:getty.ttys.serial=ttyS0"
)
TYPED = "disko"
ROOT = f"echo {TYPED} | sudo --stdin"

ANSWER = dt.timedelta(minutes=3)
ATTEMPT = dt.timedelta(seconds=5)
ATTEMPTS = 60


def within(seconds: int, condition: str) -> str:
    loop = f"until {condition}; do sleep 1; done"
    return f"timeout {seconds} sh -c '{loop}' 2>/dev/null; echo $?"


FIREWALL = (
    "table inet nixos-fw { chain input {"
    " type filter hook input priority filter; policy drop;"
    ' iifname "lo" accept'
    " icmpv6 type echo-reply accept"
    " ct state vmap { invalid : drop, established : accept, related : accept,"
    " new : jump input-allow, untracked : jump input-allow }"
    " } }"
    " table inet nixos-fw { chain input-allow {"
    " meta l4proto . th dport @temp-ports accept"
    " icmp type echo-request accept"
    " icmpv6 type != { nd-redirect, 139 } accept"
    " ip6 daddr fe80::/64 udp dport 546 accept"
    " } }"
)
RUNNING = {
    "system-state": ("systemctl is-system-running --wait", "running"),
    "failed-units": ("systemctl --failed --quiet --plain | wc --lines", "0"),
}
PROTECTED = {
    "sudo-without-password": (
        "sudo --non-interactive true 2>/dev/null; echo $?",
        "1",
    ),
    "write-in-etc": (
        f"{ROOT} touch /etc/trial 2>&1 | grep --count 'Read-only file system'",
        "1",
    ),
    "firewall": (
        (
            f"{ROOT} sh -c 'for chain in input input-allow;"
            " do nft list chain inet nixos-fw $chain; done' 2>/dev/null"
            r" | sed --regexp-extended 's/^\s+//; s/ comment .*//'"
            " | paste --serial --delimiters=' '"
        ),
        FIREWALL,
    ),
    "open-ports": (
        (
            "ss --listening --numeric --tcp --no-header"
            r" | grep --invert-match --count --extended-regexp"
            r" ' (127\.|\[::1\])'"
        ),
        "0",
    ),
    "open-udp-ports": (
        (
            "ss --listening --numeric --udp --no-header"
            r" | grep --invert-match --count --extended-regexp"
            r" ' (127\.|\[::1\])|:(68|546) '"
        ),
        "0",
    ),
}
KEYMAP = {
    "keyboard-layout": (
        (
            f"{ROOT} sh -c '"
            "dumpkeys --console=/dev/tty1 >/run/before;"
            " loadkeys --quiet --console=/dev/tty1"
            ' "$(sed --quiet s/^KEYMAP=//p /etc/vconsole.conf)";'
            " dumpkeys --console=/dev/tty1 | cmp --silent /run/before"
            "' 2>/dev/null; echo $?"
        ),
        "0",
    ),
}
FONTS = {
    "fonts-not-of-the-person": (
        "fc-list : family | grep --invert-match --count JetBrainsMono",
        "0",
    ),
    "default-fonts": (
        (
            "for name in monospace sans-serif serif;"
            r" do fc-match --format '%{family[0]}\n' $name; done"
            " | sort --unique"
        ),
        "JetBrainsMono Nerd Font",
    ),
}
SCREEN = {
    "login-on-the-screen": (
        within(60, "loginctl --no-legend | grep --quiet tty1"),
        "0",
    ),
}
DESKTOP = {
    "hyprland": (
        within(120, "hyprctl --instance 0 monitors | grep --quiet Monitor"),
        "0",
    ),
    "terminal": (
        (
            """hyprctl --instance 0 dispatch 'hl.dsp.exec_cmd("kitty")'"""
            " >/dev/null; "
        )
        + within(
            60, 'hyprctl --instance 0 clients | grep --quiet "class: kitty"'
        ),
        "0",
    ),
    "sound-server": (
        (
            "systemctl --user is-active pipewire.service wireplumber.service"
            " | sort --unique"
        ),
        "active",
    ),
    "sound-card": (
        within(
            60, "wpctl inspect @DEFAULT_AUDIO_SINK@ | grep --quiet alsa_output"
        ),
        "0",
    ),
    "failed-units-of-the-person": (
        "systemctl --user --failed --quiet --plain | wc --lines",
        "0",
    ),
}
DRIVER = {
    "abm-level-of-amdgpu": (
        f"{ROOT} modprobe amdgpu; cat /sys/module/amdgpu/parameters/abmlevel",
        "0",
    ),
}


def read(machine: QemuMachine, name: str, command: str) -> str:
    answer = rf"{name}=<(.*)>"
    machine.send_console(f"printf '%s=<%s>\\n' {name} \"$({command})\"\n")
    try:
        machine.wait_for_console_text(answer, ANSWER)
    except AssertionError:
        return "no answer"
    return re.findall(answer, machine.get_console_log())[-1]


def compare(
    machine: QemuMachine, checks: Mapping[str, tuple[str, str]]
) -> list[str]:
    wrong = []
    for name, (command, expected) in checks.items():
        found = read(machine, name, command)
        if found != expected:
            wrong.append(f"{name} is {found}, not {expected}")
    return wrong


def log_in(machine: QemuMachine, person: str) -> None:
    for _ in range(ATTEMPTS):
        machine.send_chars(f"{TYPED}\n")
        with suppress(AssertionError):
            machine.wait_for_console_text("Welcome to NixOS", ATTEMPT)
            break
    else:
        message = "the host does not start"
        raise AssertionError(message)

    time.sleep(2)
    for text in (person, TYPED):
        machine.send_console(f"{text}\n")
        time.sleep(3)


def open_desktop(machine: QemuMachine, person: str) -> list[str]:
    wrong = compare(machine, KEYMAP)
    machine.send_console(
        f"{ROOT} sh -c 'loadkeys --console=/dev/tty1 us;"
        " systemctl restart getty@tty1.service'\n"
    )
    time.sleep(3)
    for text in (person, TYPED):
        machine.send_chars(f"{text}\n")
        time.sleep(3)
    wrong += compare(machine, SCREEN)
    machine.send_chars("start-hyprland\n")
    return wrong + compare(machine, DESKTOP)


def main(
    create_machine: Callable[[str], QemuMachine],
    command: str,
    host: str,
    person: str,
    kept: str,
) -> None:
    home = {
        "host-name": ("hostname", host),
        "owner-of-the-home": ("stat --format '%U %a' ~", f"{person} 700"),
    }
    marks = {
        "files-written": (
            f"touch ~/trial ~/{kept}/trial && {ROOT} touch /trial; echo $?",
            "0",
        ),
    }

    machine = create_machine(f"{command} {OPTIONS}")
    try:
        machine.start(allow_reboot=True)
        log_in(machine, person)
        wrong = compare(machine, PROTECTED | RUNNING | FONTS | home)
        wrong += open_desktop(machine, person)
        wrong += compare(machine, DRIVER | marks)
        identity = read(machine, "machine-id", "cat /etc/machine-id")

        machine.send_console(f"{ROOT} systemctl reboot\n")
        log_in(machine, person)
        after = {
            "files-lost": ("ls /trial ~/trial 2>/dev/null | wc --lines", "0"),
            "files-kept": (f"ls ~/{kept}/trial | wc --lines", "1"),
            "machine-id": ("cat /etc/machine-id", identity),
        }
        wrong += [
            f"after a reboot, {difference}"
            for difference in compare(machine, RUNNING | home | after)
        ]
    finally:
        machine.crash()

    if wrong:
        raise AssertionError("; ".join(wrong))
