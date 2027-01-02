# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import datetime as dt
import os
import re
import socket
import subprocess  # ruff: ignore[S404] # The way in is the SSH of this PC.
import time
from contextlib import suppress
from dataclasses import dataclass
from pathlib import Path
from queue import Empty
from typing import TYPE_CHECKING

from keyboard import TRACED, wait_for_keyboard
from rest import LEAST, rests

if TYPE_CHECKING:
    from collections.abc import Callable

    from test_driver.machine import QemuMachine

    Checks = dict[str, tuple[str, str]]
    Read = Callable[[str, str], str]

OPTIONS = (
    "-display none"
    " -smbios type=11,value=io.systemd.credential:getty.ttys.serial=ttyS0"
    f" {TRACED}"
)
TYPED = "disko"
PASSPHRASE = "bdfghijk" * 8
ROOT = f"echo {TYPED} | sudo --stdin"

ANSWER = dt.timedelta(minutes=3)
ATTEMPT = dt.timedelta(seconds=5)
ATTEMPTS = 60
LOCKED = dt.timedelta(seconds=180)
KERNEL = r"\[ *\d+\.\d{6}\] .*\n?"
SILENT = "no answer"
UNREACHABLE = 255


@dataclass(frozen=True)
class Host:
    command: str
    name: str
    person: str
    kept: str
    ports: str
    starts: str
    desktop: bool
    key: str
    ssh: str
    memory: int
    asks: bool


def within(seconds: int, condition: str) -> str:
    loop = f"until {condition}; do sleep 1; done"
    return f"timeout {seconds} sh -c '{loop}' 2>/dev/null; echo $?"


RUNNING = {
    "system-state": ("systemctl is-system-running --wait", "running"),
    "failed-units": ("systemctl --failed --quiet --plain | wc --lines", "0"),
}
REASONS = {
    "system-state": "systemctl status --all --failed --lines=30 --no-pager",
}
LOST = {
    "files-lost": ("ls /trial ~/trial 2>/dev/null | wc --lines", "0"),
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
            f"{ROOT} nft list chain inet nixos-fw input 2>/dev/null"
            " | grep --count 'policy drop;'"
        ),
        "1",
    ),
    "guards-of-the-kernel": (
        (
            "echo $(cat /proc/sys/kernel/{kptr,dmesg}_restrict;"
            " grep --count mitigations=off /proc/cmdline)"
        ),
        "1 1 0",
    ),
    "registry-of-machines": (
        (
            "busctl call org.freedesktop.machine1 /org/freedesktop/machine1"
            " org.freedesktop.DBus.Peer Ping >/dev/null 2>&1; echo $?"
        ),
        "1",
    ),
}
SHIPPED = {
    "system": {
        "kmod-static-nodes.service",
        "systemd-ask-password-console.path",
        "systemd-ask-password-wall.path",
        "systemd-ask-password.socket",
        "systemd-boot-random-seed.service",
        "systemd-bootctl.socket",
        "systemd-coredump.socket",
        "systemd-creds.socket",
        "systemd-factory-reset-request.service",
        "systemd-factory-reset.socket",
        "systemd-hibernate-clear.service",
        "systemd-hostnamed.socket",
        "systemd-importd.socket",
        "systemd-journal-catalog-update.service",
        "systemd-journal-flush.service",
        "systemd-journalctl.socket",
        "systemd-journald-dev-log.socket",
        "systemd-journald.service",
        "systemd-journald.socket",
        "systemd-logind.service",
        "systemd-machine-id-commit.service",
        "systemd-mute-console.socket",
        "systemd-pcrlock.socket",
        "systemd-random-seed.service",
        "systemd-repart.socket",
        "systemd-tmpfiles-clean.timer",
        "systemd-tmpfiles-setup-dev-early.service",
        "systemd-tmpfiles-setup-dev.service",
        "systemd-tmpfiles-setup.service",
        "systemd-udev-trigger.service",
        "systemd-udevd-kernel.socket",
        "systemd-udevd-varlink.socket",
        "systemd-udevd.service",
        "systemd-update-done.service",
        "systemd-update-utmp.service",
        "systemd-user-sessions.service",
    },
    "user": {
        "systemd-ask-password.socket",
        "systemd-importd.socket",
        "systemd-journalctl.socket",
        "systemd-machined.socket",
        "systemd-storage-fs.socket",
    },
}
KINDS = {".path", ".service", ".socket", ".timer"}
SERVICES = {
    "services": (
        (
            "systemctl is-active chronyd.service nix-daemon.socket sshd.service"
            " systemd-networkd.service"
            " systemd-resolved.service fstrim.timer nh-clean.timer"
            " | sort --unique"
        ),
        "active",
    ),
    "thrashing-ends": ("cat /sys/kernel/mm/lru_gen/min_ttl_ms", "1000"),
}
PATHS = (
    "all=$(nix-store --query --requisites /run/current-system)"
    r""" && printf '%s\n' "$all" |"""
)
TERMINAL = {
    "colours-of-the-terminal-of-a-workstation": (
        "TERM=xterm-kitty tput colors",
        "256",
    ),
}
STILL = {
    "cursor-that-blinks-after-a-change-of-console": (
        (
            f"{ROOT} sh -c 'chvt 2;"
            " cat /sys/class/graphics/fbcon/cursor_blink; chvt 1'"
        ),
        "0",
    ),
}
LIGHT = {
    "left-out": (
        (
            f"{PATHS} {{ grep --extended-regexp"
            " -- '-((grub|llvm|man-db|mesa|python3|sbctl)-[0-9]|source$"
            "|kitty-[0-9.]+(-(kitten|shell_integration))?$)'"
            " || echo none; }"
        ),
        "none",
    ),
    "guard-in-its-archive-alone": (
        (
            f"{PATHS} sed 's|$|/bin/monad-guard|'"
            " | { xargs ls 2>/dev/null || echo none; }"
        ),
        "none",
    ),
}
LEAN = {
    "desktop-left-out": (
        (
            f"{PATHS} {{ grep --extended-regexp"
            " -- '-(flatpak|geoclue|gnome-desktop|grub|man-db|modemmanager"
            "|ostree|sbctl|shader-slang|umockdev)-[0-9]' || echo none; }"
        ),
        "none",
    ),
}
DISKS = {
    "disks": (
        (
            f"{ROOT} monad-disks status"
            " | sed --quiet 's/^[^ :]*: //p' | sort --unique"
        ),
        "whole",
    ),
    "scrub-of-the-disks": (
        "systemctl is-active btrfs-scrub@-.timer",
        "active",
    ),
}
ENTRY = {
    "memory-of-who-enters": (
        (
            "cd /sys/fs/cgroup && for each in init.scope user.slice"
            " system.slice system.slice/dbus-broker.service"
            " system.slice/sshd.service"
            " system.slice/systemd-journald.service"
            " system.slice/systemd-logind.service;"
            " do echo $(($(cat $each/memory.min) / 1048576)); done"
            " | paste --serial --delimiters=' '"
        ),
        "32 96 96 16 32 32 16",
    ),
}
HEALTH = {
    "greeting": (
        (
            f'{ROOT} sh -c "echo exit | script --quiet'
            " --command 'login -f $USER' /dev/null\" 2>/dev/null"
            " | tr --delete '\\r' | grep --extended-regexp"
            " '^(services|clock|space|disk)[:,]' | sed 's/^clock: .* which too"
            " few time servers confirm[.].*/services, clock, space: no fault/'"
        ),
        "services, clock, space: no fault",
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
    "portal": (
        (
            "for each in FileChooser:version ScreenCast:AvailableSourceTypes;"
            " do busctl --user get-property org.freedesktop.portal.Desktop"
            " /org/freedesktop/portal/desktop"
            " org.freedesktop.portal.${each%:*} ${each#*:} >/dev/null 2>&1"
            " || echo $each; done"
        ),
        "",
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
LOCK = {
    "wrong-passphrases-for-90-seconds": (
        (
            f"{ROOT} journalctl --boot --output short-unix"
            " --unit systemd-cryptsetup@system.service 2>/dev/null"
            " | awk '/Passphrase incorrect/ { if (!n++) first = $1; last = $1 }"
            " END { print (n >= 4 && last - first > 90) }'"
        ),
        "1",
    ),
}
UNWRITTEN = {
    "nothing-written-for-five-minutes": (
        (
            f"sync; {ROOT} mount --options remount,commit=300 /nix;"
            " findmnt --noheadings --output OPTIONS /nix"
            " | grep --count commit=300"
        ),
        "1",
    ),
}
CUT = f"{ROOT} systemd-run --on-active=2 sh -c 'echo b >/proc/sysrq-trigger'"
DRIVER = {
    "abm-level-of-amdgpu": (
        f"{ROOT} modprobe amdgpu; cat /sys/module/amdgpu/parameters/abmlevel",
        "0",
    ),
}


def open_ports(ports: str) -> Checks:
    return {
        "open-ports": (
            (
                "ports=$(ss --listening --numeric --tcp --udp --no-header)"
                r""" && echo open $(printf '%s\n' "$ports" | awk '{print $5}'"""
                r""" | grep --invert-match --extended-regexp '^(127\.|\[::1)'"""
                " | sed 's/.*://' | sort --unique --numeric-sort)"
            ),
            f"open {ports}".strip(),
        ),
    }


def writes(kept: str) -> Checks:
    return {
        "files-written": (
            f"touch ~/trial && {ROOT} touch /trial {kept}/trial; echo $?",
            "0",
        ),
    }


def compare(read: Read, checks: Checks) -> list[str]:
    wrong = []
    for name, (command, expected) in checks.items():
        found = read(name, command)
        if found != expected:
            difference = f"{name} is {found}, not {expected}"
            if name in REASONS:
                difference += f":\n{read(f'{name}-why', REASONS[name])}"
            wrong.append(difference)
    return wrong


def name_what_starts(etc: str, declared: dict[str, list[str]]) -> None:
    wrong = []
    for manager, named in SHIPPED.items():
        units = Path(etc, "systemd", manager).glob("*/*")
        found = {unit.name for unit in units if unit.suffix in KINDS}
        found -= set(declared[manager])
        wrong += [f"{name} of the {manager} starts" for name in found - named]
        wrong += [f"{name} of the {manager} is gone" for name in named - found]
    if wrong:
        message = f"no list says so: {', '.join(sorted(wrong))}"
        raise AssertionError(message)


def read_console(machine: QemuMachine) -> str:
    return re.sub(KERNEL, "", machine.get_console_log())


def hears(machine: QemuMachine, text: str, timeout: dt.timedelta) -> bool:
    said, end = "", time.monotonic() + timeout.total_seconds()
    with machine.nested(f"waiting for {text} on the console"):
        while time.monotonic() < end:
            with suppress(Empty):
                said += re.sub(KERNEL, "", machine.last_lines.get(timeout=1))
            if re.search(text, said):
                return True
    return False


def on_the_console(machine: QemuMachine) -> Read:
    def read(name: str, command: str) -> str:
        answer = rf"(?s)<{name}>(.*?)</{name}>"
        machine.send_console(
            f"printf '<%s>%s</%s>\\n' {name} \"$({command})\" {name}\n"
        )
        if not hears(machine, answer, ANSWER):
            return SILENT
        return re.findall(answer, read_console(machine))[-1]

    return read


def forward_ssh(machine: QemuMachine) -> str:
    machine.send_monitor_command("hostfwd_add tcp:127.0.0.1:0-:22")
    return re.findall(
        r"HOST_FORWARD\S*\s+\S+\s+127\.0\.0\.1\s+(\d+)",
        machine.send_monitor_command("info usernet"),
    )[-1]


def over_ssh(machine: QemuMachine, port: str, host: Host) -> Read:
    state = Path(os.environ["XDG_CACHE_HOME"], "monados/vm", host.name)
    identity = state / "trial_key"
    identity.write_bytes(Path(host.key).read_bytes())
    identity.chmod(0o600)
    known = state / "known_hosts"
    known.write_text(f"{host.name} {(state / 'ssh_host_key.pub').read_text()}")

    client = (
        host.ssh,
        *("-F", "none", "-i", str(identity), "-p", port, "-l", host.person),
        *("-o", "BatchMode=yes", "-o", f"ConnectTimeout={ATTEMPT.seconds}"),
        *("-o", "ControlMaster=auto", "-o", f"ControlPath={state / 'way-in'}"),
        *("-o", f"ControlPersist={ATTEMPT.seconds}"),
        *("-o", f"HostKeyAlias={host.name}", "-o", "IdentitiesOnly=yes"),
        *("-o", f"ServerAliveInterval={ATTEMPT.seconds}"),
        *("-o", f"UserKnownHostsFile={known}", "127.0.0.1"),
    )

    def read(name: str, command: str) -> str:
        with machine.nested(f"reading {name} over SSH"):
            try:
                done = subprocess.run(  # ruff: ignore[S603] # Every word is of this file.
                    (*client, command),
                    capture_output=True,
                    check=False,
                    text=True,
                    timeout=ANSWER.seconds,
                )
            except subprocess.TimeoutExpired:
                return SILENT
        return SILENT if done.returncode == UNREACHABLE else done.stdout.strip()

    return read


def wait_for_a_start(
    read: Read, before: str, unlock: Callable[[], None]
) -> str:
    for _ in range(ATTEMPTS):
        unlock()
        found = read("start", "cat /proc/sys/kernel/random/boot_id")
        if found not in {before, SILENT}:
            return found
        time.sleep(1)
    message = "nobody gets in over SSH"
    raise AssertionError(message)


def answers(port: str) -> bool:
    address = ("127.0.0.1", int(port))
    with (
        suppress(OSError),
        socket.create_connection(address, ATTEMPT.seconds) as connection,
    ):
        return connection.recv(4) == b"SSH-"
    return False


def stay_locked(machine: QemuMachine, port: str) -> None:
    while answers(port):
        time.sleep(1)
    end = time.monotonic() + LOCKED.total_seconds()
    while time.monotonic() < end:
        wait_for_keyboard(machine)
        machine.send_chars("wrong\n")
        if answers(port):
            message = "SSH answers before the disk is open"
            raise AssertionError(message)
        time.sleep(ATTEMPT.seconds)


def log_in(machine: QemuMachine, person: str) -> None:
    for _ in range(ATTEMPTS):
        wait_for_keyboard(machine)
        machine.send_chars(f"{TYPED}\n")
        if hears(machine, "Welcome to NixOS", ATTEMPT):
            break
    else:
        message = "the host does not start"
        raise AssertionError(message)

    time.sleep(2)
    for text in (person, TYPED):
        machine.send_console(f"{text}\n")
        time.sleep(3)


def open_desktop(machine: QemuMachine, read: Read, person: str) -> list[str]:
    wrong = compare(read, KEYMAP)
    machine.send_console(
        f"{ROOT} sh -c 'loadkeys --console=/dev/tty1 us;"
        " systemctl restart getty@tty1.service'\n"
    )
    time.sleep(3)
    for text in (person, TYPED):
        machine.send_chars(f"{text}\n")
        time.sleep(3)
    wrong += compare(read, SCREEN)
    return wrong + compare(read, DESKTOP)


def enter(machine: QemuMachine, host: Host) -> tuple[Read, Callable[[], None]]:
    if not host.key:
        return on_the_console(machine), lambda: log_in(machine, host.person)

    port = forward_ssh(machine)
    read = over_ssh(machine, port, host)
    started, locked = SILENT, host.asks

    def unlock() -> None:
        if host.asks:
            wait_for_keyboard(machine)
            machine.send_chars(f"{PASSPHRASE}\n")

    def get_in() -> None:
        nonlocal locked, started
        if locked and started != SILENT:
            stay_locked(machine, port)
            locked = False
        started = wait_for_a_start(read, started, unlock)
        if not answers(port):
            message = "SSH is open, but the probe does not hear it"
            raise AssertionError(message)

    return read, get_in


def recipe(name: str, says: str) -> str:
    return (
        f'derivation {{ name = "{name}"; system = "x86_64-linux";'
        f' builder = "/bin/sh"; args = [ "-c" "echo {says} >$out" ]; }}'
    )


def builds(name: str, *uses: str) -> str:
    used = "".join(f" ${{{recipe(each, each)}}}" for each in uses)
    return (
        f"nix build --print-out-paths --expr '{recipe(name, f'{name}{used}')}'"
    )


WEEKLY = f"{ROOT} systemctl start nh-clean.service 2>/dev/null; echo $?"


def cut_an_update(
    read: Read, get_in: Callable[[], None], host: Host
) -> list[str]:
    listed, rooted = f"{host.kept}/listed", f"{host.kept}/rooted"
    read("rooted", f"{ROOT} {builds('rooted')} --out-link {rooted}")
    read(
        "listed",
        (
            f"{ROOT} sh -c 'nix-store --query --requisites /run/booted-system"
            " /run/current-system /nix/var/nix/profiles/system-*"
            f" | sort --unique >{listed}'"
        ),
    )
    wrong = compare(read, writes(host.kept) | UNWRITTEN)
    build = f"{builds('left')} --no-link"
    left = read("left", build)
    read("cut", CUT)
    get_in()
    after = {
        "built-again": (f"cat $({build})", "left"),
        "counted-and-not-there": (
            (
                f"{ROOT} journalctl --boot --unit=nix-leftovers.service"
                f" --output=cat --grep='{left}. disappeared' | wc --lines"
            ),
            "1",
        ),
        "cleanup": ("systemctl is-active nix-leftovers.service", "active"),
        "rooted-by-hand": (f"{ROOT} cat {rooted}", "rooted"),
        "paths-of-the-versions": (
            (
                f"{ROOT} sh -c 'test -s {listed}"
                f" && xargs nix-store --verify-path <{listed} && echo whole'"
            ),
            "whole",
        ),
    }
    return wrong + [
        f"after a power cut, {difference}"
        for difference in compare(read, LOST | after | RUNNING)
    ]


def lose_the_data(read: Read, host: Host) -> list[str]:
    read(
        "no-data",
        (
            f"{ROOT} sh -c 'systemctl stop nix-leftovers.service;"
            " rmdir /run/nix-leftovers; echo another >/nix/var/nix/flushed;"
            f" umount {host.kept};"
            " systemctl start nix-leftovers.service'"
        ),
    )
    after = {
        "cleanup": ("systemctl is-failed nix-leftovers.service", "failed"),
        "weekly-cleanup": (WEEKLY, "1"),
        "nix-answers": ("nix store info >/dev/null 2>&1; echo $?", "0"),
        "rooted-by-hand": (
            f"{ROOT} sh -c 'mount {host.kept}; cat {host.kept}/rooted'",
            "rooted",
        ),
        "cleanup-once-it-is-back": (
            f"{ROOT} systemctl start default.target; "
            + within(60, "systemctl is-active --quiet nix-leftovers.service"),
            "0",
        ),
        "weekly-cleanup-once-it-is-back": (WEEKLY, "0"),
        "rooted-once-it-is-back": (f"{ROOT} cat {host.kept}/rooted", "rooted"),
        "cleanup-in-the-same-start": (
            (
                f"{ROOT} systemctl restart nix-leftovers.service;"
                " systemctl is-active nix-leftovers.service"
            ),
            "inactive",
        ),
    }
    return [
        f"with no data disk, {difference}"
        for difference in compare(read, after)
    ]


GONE = f"ln --symbolic --force --no-dereference /nix/store/{'0' * 32}-gone"
BACK = "ln --symbolic --force --no-dereference"
DATABASE = "/nix/var/nix/db"
WRITABLE = "mount --options remount,bind"
BROKEN = {
    "the version that runs": (
        f"{GONE} /run/current-system",
        f"{BACK} $runs /run/current-system",
    ),
    "the version that started": (
        f"{GONE} /run/booted-system",
        f"{BACK} $started /run/booted-system",
    ),
    "a version of the menu": (
        f"{GONE} /nix/var/nix/profiles/system-0-link",
        "rm /nix/var/nix/profiles/system-0-link",
    ),
    "a path of a version": (
        (
            f"{BACK} $lost /nix/var/nix/gcroots/lost; {WRITABLE},rw /nix/store;"
            f" rm $lost; {WRITABLE},ro /nix/store"
        ),
        "rm /nix/var/nix/gcroots/lost",
    ),
    "the database": (
        f"mv {DATABASE} {DATABASE}-kept",
        f"rm --recursive {DATABASE}; mv {DATABASE}-kept {DATABASE}",
    ),
}


def break_a_version(read: Read) -> list[str]:
    spare = read("spare", f"{builds('spare')} --no-link")
    lost = read("lost", f"{builds('lost')} --no-link")
    after = {
        "cleanup": ("systemctl is-failed nix-leftovers.service", "failed"),
        "weekly-cleanup": (WEEKLY, "1"),
        "spare": (f"cat {spare}", "spare"),
        "the-next-update": (f"cat $({builds('lost')} --no-link)", "lost"),
    }
    wrong = []
    for what, (breaks, mends) in BROKEN.items():
        read(
            "broken",
            (
                f"{ROOT} sh -c 'lost={lost};"
                " runs=$(readlink --canonicalize /run/current-system);"
                " started=$(readlink --canonicalize /run/booted-system);"
                " PATH=$runs/sw/bin; systemctl stop nix-leftovers.service;"
                " rm --recursive --force /run/nix-leftovers"
                " /nix/var/nix/flushed;"
                f" systemctl reset-failed nix-leftovers.service; {breaks};"
                f" systemctl start nix-leftovers.service; {mends}'"
            ),
        )
        wrong += [
            f"with {what} not whole, {difference}"
            for difference in compare(read, after)
        ]
    return wrong


AUTO = "/nix/var/nix/gcroots/auto/asked"
KEEPS = "/nix/var/nix/gcroots/whole"
OLDER = "/nix/var/nix/profiles/system-0-link"
WIDE = r"'.\{80\}'"
REPAIR = "nix-store --verify --check-contents --repair"
FORGET = "nix-env --profile /nix/var/nix/profiles/system --delete-generations 0"
STARTS = "systemctl start nix-leftovers.service 2>/dev/null"
STATE = "systemctl is-active nix-leftovers.service"


def mend_a_version(read: Read) -> list[str]:
    build = f"{builds('whole', 'part')} --no-link"
    whole = read("whole", build)
    part = read("part", f"{builds('part')} --no-link")

    def after(*commands: str) -> str:
        begins = (
            "systemctl stop nix-leftovers",
            "systemctl reset-failed nix-leftovers",
            "rm --recursive --force /run/nix-leftovers /nix/var/nix/flushed",
        )
        done = "; ".join((*begins, *commands, STARTS, STATE))
        return f"{ROOT} sh -c '{done}'"

    def without(path: str) -> str:
        return (
            f"{WRITABLE},rw /nix/store; rm --force {path};"
            f" {WRITABLE},ro /nix/store"
        )

    told = (
        f"{ROOT} journalctl --lines=20 --output=cat"
        " _SYSTEMD_UNIT=nix-leftovers.service"
        " | tac | sed '/^nothing is deleted/q'"
    )

    def says(line: str) -> str:
        return f"{told} | grep --count --line-regexp '{line}'"

    return compare(
        read,
        {
            "rooted": (after(f"{BACK} {whole} {KEEPS}"), "active"),
            "with-no-part": (after(without(part)), "failed"),
            "names-the-part": (says(KEEPS), "1"),
            "sent-again": (build, whole),
            "repaired": (after(f"{REPAIR} 2>/dev/null"), "active"),
            "with-the-part-back": (f"cat {part}", "part"),
            "with-no-whole": (after(without(whole)), "failed"),
            "names-the-whole": (says(KEEPS), "1"),
            "whole-sent-again": (build, whole),
            "with-the-whole-back": (after(), "active"),
            "with-a-root-of-nothing": (after(f"{GONE} {AUTO}"), "active"),
            "with-an-older-version-lost": (after(f"{GONE} {OLDER}"), "failed"),
            "names-the-older": (says(OLDER), "1"),
            "wider-than-a-terminal": (
                f"{told} | grep --invert-match https | grep --count {WIDE}",
                "0",
            ),
            "with-the-older-given-up": (
                after(f"{FORGET} 2>/dev/null"),
                "active",
            ),
            "weekly-cleanup": (WEEKLY, "0"),
            "with-no-database": (
                after(
                    f"cp --archive {DATABASE} {DATABASE}-kept",
                    f"rm --force {DATABASE}/db.sqlite-*",
                    "dd if=/dev/urandom bs=4096 seek=1 count=40 conv=notrunc"
                    f" of={DATABASE}/db.sqlite status=none",
                ),
                "failed",
            ),
            "names-the-database": (
                says(".*the database of Nix does not read"),
                "1",
            ),
            "with-the-database-back": (
                after(
                    f"rm --recursive {DATABASE}",
                    f"mv {DATABASE}-kept {DATABASE}",
                    f"rm {KEEPS}",
                ),
                "active",
            ),
        },
    )


def cut_a_server(
    read: Read, get_in: Callable[[], None], host: Host
) -> list[str]:
    if not host.key:
        return []
    return [
        *cut_an_update(read, get_in, host),
        *lose_the_data(read, host),
        *break_a_version(read),
        *mend_a_version(read),
    ]


def main(
    create_machine: Callable[[str], QemuMachine],
    host: Host,
) -> None:
    home = {
        "host-name": ("hostname", host.name),
        "owner-of-the-home": (
            "stat --format '%U %a' ~",
            f"{host.person} 700",
        ),
        "memory-within-the-stated": (
            (
                f"awk '/MemTotal/ {{ print $2 <= {host.memory} * 1024 }}'"
                " /proc/meminfo"
            ),
            "1",
        ),
    }
    always = PROTECTED | RUNNING | home | open_ports(host.ports)
    if host.key:
        always |= SERVICES | TERMINAL | STILL | LIGHT | HEALTH
    if host.starts:
        always |= (
            ENTRY
            | DISKS
            | {
                "start-partitions-not-mounted": (
                    (
                        f"for each in {host.starts};"
                        " do mountpoint --quiet $each || echo $each; done"
                    ),
                    "",
                ),
            }
        )

    machine = create_machine(f"{host.command} {OPTIONS}")
    try:
        machine.start(allow_reboot=True)
        read, get_in = enter(machine, host)
        get_in()
        wrong = rests(read, machine.log, ROOT) if host.memory == LEAST else []
        wrong += compare(read, always)
        if host.desktop:
            wrong += compare(read, LEAN | FONTS)
            wrong += open_desktop(machine, read, host.person)
            wrong += [
                f"with the desktop, {difference}"
                for difference in compare(read, open_ports(host.ports))
            ]
            wrong += compare(read, DRIVER)
        wrong += compare(read, writes(host.kept))
        identity, spare = (
            read("machine-id", "cat /etc/machine-id"),
            read("spare", f"{builds('spare')} --no-link") if host.key else "",
        )

        read("reboot", f"{ROOT} systemd-run --on-active=2 systemctl reboot")
        get_in()
        after = {
            "files-kept": (
                f"{ROOT} ls {host.kept}/trial | wc --lines",
                "1",
            ),
            "machine-id": ("cat /etc/machine-id", identity),
            **(
                {
                    "spare": (f"cat {spare}", "spare"),
                    "flushed": ("test -e /nix/var/nix/flushed; echo $?", "1"),
                }
                if host.key
                else {}
            ),
            **(LOCK if host.key and host.asks else {}),
        }
        wrong += [
            f"after a reboot, {difference}"
            for difference in compare(read, always | LOST | after)
        ]
        wrong += cut_a_server(read, get_in, host)
    finally:
        machine.crash()

    if wrong:
        raise AssertionError("; ".join(wrong))
