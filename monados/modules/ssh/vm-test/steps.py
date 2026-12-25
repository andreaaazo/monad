# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import datetime as dt
import re
from typing import TYPE_CHECKING

if TYPE_CHECKING:
    from collections.abc import Mapping

    from test_driver.machine import QemuMachine

WAIT = dt.timedelta(seconds=60)
HOST_KEY = "/persist/keys/ssh_host_ed25519_key"
TYPED = "trial"
QUIET = (
    "-F none -o BatchMode=yes -o ConnectTimeout=3 -o IdentitiesOnly=yes"
    " -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null"
)
SWITCH = "/run/current-system/bin/switch-to-configuration test 2>&1"
HELD = 200
HELD_BY_ONE = 4
TRIES = 8

HOLD = """
import socket, sys, time
source, target, wanted = sys.argv[1:]
held = []
while True:
    for one in held[:]:
        try:
            if not one.recv(4096):
                held.remove(one)
        except BlockingIOError:
            pass
        except OSError:
            held.remove(one)
    if len(held) < int(wanted):
        try:
            one = socket.create_connection((target, 22), 1, (source, 0))
            one.setblocking(False)
            held.append(one)
        except OSError:
            pass
    time.sleep(0.01)
"""


def expect(name: str, found: object, expected: object) -> None:
    if found != expected:
        message = f"{name} is {found!r}, not {expected!r}"
        raise AssertionError(message)


def ssh(
    other: QemuMachine,
    source: str,
    account: str,
    command: str = "echo in",
    key: str = "/etc/key",
) -> str:
    _, printed = other.execute(
        f"ssh {QUIET} -i {key} -b {source} {account} {command!r} 2>&1"
    )
    lines = [
        line for line in printed.splitlines() if "Permanently added" not in line
    ]
    return lines[-1] if lines else ""


def install(server: QemuMachine, person: str) -> None:
    server.start()
    server.wait_for_unit("multi-user.target", timeout=WAIT)
    server.wait_until_succeeds("systemctl is-failed sshd.service", timeout=WAIT)
    server.succeed(f"test ! -e {HOST_KEY}")
    server.succeed(
        f"mkdir --parents --mode 700 /persist/keys /persist/passwords"
        f" && mkpasswd {TYPED} > /persist/passwords/{person}"
    )
    refused = server.fail(SWITCH)
    if "monad-ssh: error: no key of this machine" not in refused:
        message = f"a switch with no key says {refused!r}"
        raise AssertionError(message)
    server.succeed(f"ssh-keygen -q -t ed25519 -N '' -C '' -f {HOST_KEY}")


def start(server: QemuMachine) -> tuple[str, str]:
    server.start()
    server.wait_for_unit("multi-user.target", timeout=WAIT)
    server.wait_until_succeeds(
        "ip -6 address show dev eth1 scope global | grep -q mngtmpaddr"
        " && ! ip address show dev eth1 | grep -q tentative"
        " && ip -4 address show dev eth1 | grep -q inet",
        timeout=WAIT,
    )
    shown = server.succeed("ip address show dev eth1 scope global")
    ipv4, ipv6 = re.findall(r"inet6? ([^/]+)/", shown)
    return ipv4, ipv6


def expect_only_the_person(
    other: QemuMachine, owner: str, stranger: str, person: str, server: str
) -> None:
    sudo = f'echo {TYPED} | sudo --stdin --prompt="" id --user'
    account = f"{person}@{server}"
    expect("who administers", ssh(other, owner, account, sudo), "0")

    other.succeed("ssh-keygen -q -t ed25519 -N '' -f /root/another")
    another = other.succeed("cat /root/another.pub").strip()
    home = f"mkdir --mode 700 .ssh && echo {another} > .ssh/authorized_keys"
    expect("the key in the home", ssh(other, owner, account, home), "")

    for name, refused, key in (
        ("root", "root", "/etc/key"),
        ("another person", "bob", "/etc/key"),
        ("the key in the home", person, "/root/another"),
        ("a password", person, "/dev/null"),
    ):
        answer = ssh(other, stranger, f"{refused}@{server}", key=key)
        expected = f"{refused}@{server}: Permission denied (publickey)."
        expect(name, answer, expected)


def expect_one_door(
    server: QemuMachine, other: QemuMachine, address: str
) -> None:
    outside = server.succeed(
        "ss --listening --tcp --udp --numeric --no-header"
        r" | awk '$5 !~ /^(127\.|\[::1\])/ { print $1, $5 }' | sort"
    )
    expect("what listens", outside, "tcp 0.0.0.0:22\ntcp [::]:22\n")
    server.fail("ss --listening --unix --no-header | grep ssh")
    version = "-6" if ":" in address else "-4"
    found = other.succeed(
        f"nmap {version} -Pn -n -p- --min-rate 20000 --max-retries 1 --open"
        f" {address} | grep --only-matching '^[0-9]*/tcp *open'"
    )
    expect("the ports that answer", found.split(), ["22/tcp", "open"])


def expect_in_during(
    other: QemuMachine, flood: str, reached: str, owner: str, account: str
) -> None:
    other.succeed(f"{flood} >/dev/null 2>&1 & echo $! >/run/flood")
    other.wait_until_succeeds(reached, timeout=WAIT)
    answers = [ssh(other, owner, account) for _ in range(TRIES)]
    other.succeed("kill $(cat /run/flood)")
    expect(f"the owner during {flood[:40]}", answers, ["in"] * TRIES)


def main(
    server: QemuMachine,
    other: QemuMachine,
    person: str,
    addresses: Mapping[str, str],
) -> None:
    owner, stranger = addresses["owner"], addresses["stranger"]
    other.start()
    install(server, person)
    identity = server.succeed(f"ssh-keygen -l -f {HOST_KEY}").split()[1]
    server.shutdown()

    here = start(server)
    account = f"{person}@{here[0]}"
    shown = other.succeed(
        f"ssh-keyscan {here[0]} 2>/dev/null | ssh-keygen -l -f -"
    )
    expect("the identity", shown.split()[1], identity)
    server.succeed(SWITCH)

    expect_only_the_person(other, owner, stranger, person, here[0])
    for address in here:
        expect_one_door(server, other, address)

    wrong = f"ssh {QUIET} -i /root/another -b {stranger} {account}"
    expect_in_during(
        other,
        f"until {wrong}; do :; done",
        f"grep -q 'Connection .* by' <({wrong} 2>&1)",
        owner,
        account,
    )
    held = f"python3 -c '{HOLD}' {addresses['holder']} {here[0]} {HELD}"
    connected = "ss --numeric --no-header state established 'dport = :22'"
    reached = f"test $({connected} | wc --lines) -ge {HELD_BY_ONE}"
    expect_in_during(other, held, reached, owner, account)
