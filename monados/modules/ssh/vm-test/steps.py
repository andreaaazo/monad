# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import datetime as dt
import re
from dataclasses import dataclass
from typing import TYPE_CHECKING

from typed import at_login, written

if TYPE_CHECKING:
    from collections.abc import Sequence

    from test_driver.machine import QemuMachine

WAIT = dt.timedelta(seconds=60)
ANSWER = dt.timedelta(seconds=10)
HOST_KEY = "/persist/keys/ssh_host_ed25519_key"
PASSWORDS = "/persist/passwords"
TYPED = "trial"
SEEN = "When Somebody Saw a Password or a Passphrase"
TYPED_HERE = 6
TYPED_BY = {
    "test-disks-passphrase": (
        "head -c ",
        "sudo blkid ",
        "sudo cryptsetup -v open ",
        "sudo cryptsetup -v luksChangeKey ",
        "sudo systemd-cryptenroll ",
    ),
}
NEXT = "renewed"
MISTYPED = "renewde"
QUIET = (
    "-F none -o BatchMode=yes -o ConnectTimeout=3 -o IdentitiesOnly=yes"
    " -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null"
)
SWITCH = "/run/booted-system{}/bin/switch-to-configuration test 2>&1"
ROUTER_OFF = "systemctl stop systemd-networkd.service systemd-networkd.socket"
ROUTER_ON = "systemctl start systemd-networkd.service"
CABLES = {"eth1": "virtio-net-pci.1", "eth3": "second"}
HELD = 200
HELD_BY_ONE = 4
TRIES = 8

HOLD = """
import itertools, socket, sys, time
wanted, *pairs = sys.argv[1:]
held = []
for pair in itertools.cycle(pairs):
    source, target = pair.split(",")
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

GREETED = """
import socket, sys
source, server = sys.argv[1:]
print(socket.create_connection((server, 22), 3, (source, 0)).recv(99))
"""

ECHO = 4660
FAMILIES = ("Icmp", "Icmp6")
FORWARD = (
    "sysctl --write net.ipv4.ip_forward={0} net.ipv6.conf.all.forwarding={0}"
)

FORGE = """
import socket, struct, sys
liar, server, victim, router, target, echo = sys.argv[1:]
six = ":" in server
family = socket.AF_INET6 if six else socket.AF_INET
packed = lambda address: socket.inet_pton(family, address)
protocol, request, too_big = (
    (socket.IPPROTO_ICMPV6, "80", "0200000000000500")
    if six
    else (socket.IPPROTO_ICMP, "08", "0304000000000500")
)
header = "6000000000083a40" if six else "4500001c0000000040010000"
quoted = (
    bytes.fromhex(header) + packed(server) + packed(victim)
    + bytes.fromhex(request + "000000") + struct.pack("!HH", int(echo), 1)
)
def send(source, message):
    total = sum(struct.unpack(f"!{len(message) // 2}H", message))
    while total > 0xFFFF:
        total = (total >> 16) + (total & 0xFFFF)
    summed = message[:2] + struct.pack("!H", 0xFFFF - total) + message[4:]
    raw = socket.socket(family, socket.SOCK_RAW, protocol)
    if six:
        raw.setsockopt(socket.IPPROTO_IPV6, socket.IPV6_UNICAST_HOPS, 255)
    raw.bind(source)
    raw.sendto(summed, (server, 0))
if six:
    source = (router, 0, 0, socket.if_nametoindex("eth1"))
    redirect = (
        bytes.fromhex("8900000000000000") + packed(target) + packed(victim)
        + bytes.fromhex("0407000000000000") + quoted
    )
else:
    source = (router, 0)
    redirect = bytes.fromhex("05010000") + packed(target) + quoted
send(source, redirect)
send((liar, 0), bytes.fromhex(too_big) + quoted)
"""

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


@dataclass(frozen=True)
class Clients:
    machine: QemuMachine
    person: str
    router: Sequence[str]
    near: Sequence[str]
    holder: str
    stranger: str
    card: Sequence[str]
    visitor: Sequence[str]
    far: Sequence[str]
    beyond: Sequence[str]
    crowd: Sequence[str]


def expect(name: str, found: object, expected: object) -> None:
    if found != expected:
        message = f"{name} is {found!r}, not {expected!r}"
        raise AssertionError(message)


def printed_by_ssh(
    other: QemuMachine,
    source: str,
    account: str,
    command: str = "echo in",
    key: str = "/etc/key",
) -> list[str]:
    _, printed = other.execute(
        f"ssh -n {QUIET} -i {key} -b {source} {account} {command!r} 2>&1"
    )
    return [
        line for line in printed.splitlines() if "Permanently added" not in line
    ]


def ssh(
    other: QemuMachine,
    source: str,
    account: str,
    command: str = "echo in",
    key: str = "/etc/key",
) -> str:
    return "".join(printed_by_ssh(other, source, account, command, key)[-1:])


def start(server: QemuMachine) -> None:
    server.start()
    server.wait_for_unit("multi-user.target", timeout=WAIT)


def install(server: QemuMachine, person: str) -> tuple[str, str]:
    start(server)
    server.wait_until_succeeds("systemctl is-failed sshd.service", timeout=WAIT)
    server.succeed(f"test ! -e {HOST_KEY}")
    server.succeed(
        f"mkdir --parents --mode 700 /persist/keys /persist/passwords"
        f" && mkpasswd {TYPED} > /persist/passwords/{person}"
    )
    refused = server.fail(SWITCH.format(""))
    if "monad-ssh: error: no key of this machine" not in refused:
        message = f"a switch with no key says {refused!r}"
        raise AssertionError(message)
    server.succeed(f"ssh-keygen -q -t ed25519 -N '' -C '' -f {HOST_KEY}")
    server.succeed("logger before-the-restart && journalctl --sync")
    server.wait_for_unit("systemd-machine-id-commit.service", timeout=WAIT)
    identity = server.succeed(f"ssh-keygen -l -f {HOST_KEY}").split()[1]
    _, ipv6 = addresses_of(server)
    server.shutdown()
    return identity, ipv6


def expect_the_same_machine(
    server: QemuMachine,
    other: QemuMachine,
    here: Sequence[str],
    known: tuple[str, str],
) -> None:
    server.succeed("journalctl --boot=-1 --quiet --grep before-the-restart")
    shown = other.succeed(
        f"ssh-keyscan {here[0]} 2>/dev/null | ssh-keygen -l -f -"
    )
    expect("the machine", (shown.split()[1], here[1]), known)


def expect_on_the_screen(
    server: QemuMachine, here: Sequence[str], identity: str
) -> None:
    lines = [
        "The first time, answer yes to ssh only if it shows this identity:",
        identity,
    ]
    for card in map("eth{}".format, range(4)):
        mac = server.succeed(f"cat /sys/class/net/{card}/address").strip()
        kept = "for the router to keep its address."
        lines.append(f"Network card {card}: MAC {mac}, {kept}")
    server.wait_until_tty_matches(
        "1", re.escape(f"eth1: {' '.join(here)}") + r"\s", WAIT
    )
    shown = server.get_tty_text("1").rpartition("Other machines reach")[2]
    found = [
        line.strip()
        for line in shown.splitlines()
        if line.startswith(("The first", "SHA256:", "Network"))
    ]
    expect("on the screen", found, lines)

    drawn_again = "/run/agetty.reload"
    server.succeed(
        f"touch --date=@0 {drawn_again}",
        "systemctl restart sshd.service",
        f"test $(stat --format=%Y {drawn_again}) -gt 0",
    )
    server.succeed("ip link add name dummy0 type dummy", "udevadm settle")
    written = server.succeed("ls /run/issue.d").split()
    server.succeed("ip link delete dummy0")
    cards = [f"network-eth{card}.issue" for card in range(4)]
    expect("written for the screen", written, ["identity.issue", *cards])


def type_at(server: QemuMachine, screen: str, *lines: tuple[str, str]) -> None:
    for line, then in lines:
        server.send_chars(f"{line}\n")
        server.wait_until_tty_matches(screen, rf"{then}\s*\Z", timeout=WAIT)


def log_in(
    server: QemuMachine, screen: str, person: str, password: str
) -> None:
    server.send_key(f"alt-f{screen}")
    server.wait_until_tty_matches(screen, r"login:\s*\Z", timeout=WAIT)
    type_at(server, screen, (person, "Password:"), (password, r"\$"))


@dataclass(frozen=True)
class NewPassword:
    server: QemuMachine
    clients: Clients
    commands: Sequence[str]

    @property
    def kept(self) -> str:
        return f"{PASSWORDS}/{self.clients.person}"

    def begin(self, old: str, new: str) -> None:
        become, enter, *_ = self.commands
        self.server.succeed("dmesg --console-off")
        log_in(self.server, "1", self.clients.person, old)
        type_at(
            self.server,
            "1",
            (become, "Password:"),
            (old, "~]#"),
            (enter, "passwords]#"),
        )
        self.write(new)

    def write(self, new: str) -> None:
        type_at(self.server, "1", (self.commands[2], "Password:"), (new, "#"))

    def repeat(self, new: str, said: str) -> None:
        then = rf"{said}\s+\S+#"
        type_at(self.server, "1", (self.commands[3], "Password:"), (new, then))

    def cut(self) -> None:
        self.server.crash()
        start(self.server)

    def expect_taken(self, when: str, password: str) -> None:
        account = f"{self.clients.person}@{addresses_of(self.server)[0]}"
        sudo = 'echo {} | sudo --stdin --prompt="" id --user'
        near = self.clients.near[0]
        taken = [
            word
            for word in (TYPED, NEXT, MISTYPED)
            if ssh(self.clients.machine, near, account, sudo.format(word))
            == "0"
        ]
        expect(f"the password {when}", taken, [password])


def expect_a_cut_to_leave_a_password(new: NewPassword) -> None:
    new.begin(TYPED, NEXT)
    new.server.succeed(f"sync && test -s {PASSWORDS}/.new")
    new.cut()
    new.expect_taken("cut before it is written", TYPED)

    new.begin(TYPED, NEXT)
    before = new.server.succeed(f"cat {new.kept}")
    new.repeat(MISTYPED, "Password:")
    new.server.succeed(f": >{PASSWORDS}/.new")
    new.repeat(NEXT, "Password:")
    after = new.server.succeed(f"cat {new.kept}")
    expect("after another word, then none", after, before)
    new.write(NEXT)
    new.repeat(NEXT, "written")
    new.cut()
    new.expect_taken("cut once it is written", NEXT)


def expect_a_new_password(new: NewPassword) -> None:
    server, person = new.server, new.clients.person
    *_, use, sudo = new.commands
    new.begin(NEXT, TYPED)
    new.repeat(TYPED, "written")
    new.expect_taken("before the machine uses it", NEXT)
    server.send_chars(f"{use}\n")
    server.wait_until_succeeds(
        f"grep -qFf {new.kept} /etc/shadow", timeout=WAIT
    )
    server.wait_for_unit("userborn.service", timeout=WAIT)
    log_in(server, "2", person, TYPED)
    type_at(server, "2", (sudo, "Password:"), (TYPED, r"\$"))
    new.expect_taken("at the end", TYPED)
    left = server.succeed(f"find {PASSWORDS} -type f -printf '%p %m %u\\n'")
    expect("what is left", left, f"{new.kept} 600 root\n")
    type_at(server, "2", ("exit", "login:"))
    server.send_key("alt-f1")
    type_at(server, "1", ("exit", r"\$"), ("exit", "login:"))


def typed_here(readme: str, person: str) -> list[str]:
    commands = written(readme, SEEN, {"<person>": person, "<disk>": "DISK"})
    for test, starts in TYPED_BY.items():
        for start in starts:
            left = [it for it in commands if not it.startswith(start)]
            if len(left) != len(commands) - 1:
                message = (
                    f"{test} types one {start!r}, and not as many: {commands}"
                )
                raise AssertionError(message)
            commands = left
    if len(commands) != TYPED_HERE:
        message = f"no test types each of these, or one is gone: {commands}"
        raise AssertionError(message)
    return commands


def change_the_password(
    server: QemuMachine, clients: Clients, readme: str
) -> None:
    new = NewPassword(server, clients, typed_here(readme, clients.person))
    expect_a_cut_to_leave_a_password(new)
    expect_a_new_password(new)


def last_login(clients: Clients, source: str, address: str) -> list[str]:
    account = f"{clients.person}@{address}"
    way = f"{QUIET} -i /etc/key -b {source} {account}"
    said = clients.machine.succeed(at_login("ssh", way, "/run/heard"))
    return re.findall(r"Last login: .* from (\S+)", said)


def expect_the_last_login_with_a_terminal(
    server: QemuMachine, clients: Clients, address: str
) -> tuple[str, str]:
    first, second = clients.near[0], clients.holder
    last_login(clients, first, address)
    server.shutdown()
    start(server)
    here = addresses_of(server)
    expect_answers(clients, [second], here[:1])
    expect("the last login", last_login(clients, second, here[0]), [first])
    expect("the next", last_login(clients, first, here[0]), [second])
    server.succeed(
        "journalctl --boot --quiet --identifier=sshd-session"
        f" --grep='Accepted publickey for {clients.person} from {second}'"
        " | wc --lines | grep --line-regexp 2"
    )
    return here


def addresses_of(server: QemuMachine, card: str = "eth1") -> tuple[str, str]:
    server.wait_until_succeeds(
        f"ip -6 address show dev {card} scope global | grep -q mngtmpaddr"
        f" && ! ip address show dev {card} | grep -q tentative"
        f" && ip -4 address show dev {card} | grep -q inet",
        timeout=WAIT,
    )
    shown = server.succeed(f"ip address show dev {card} scope global")
    ipv4, ipv6 = re.findall(r"inet6? ([^/]+)/", shown)
    return ipv4, ipv6


def wait_for_the_link(machine: QemuMachine) -> None:
    shown = "ip -6 address show dev eth1"
    machine.wait_until_succeeds(
        f"{shown} scope link | grep inet6 >/dev/null"
        f" && ! {shown} | grep tentative >/dev/null",
        timeout=WAIT,
    )


def link_address(machine: QemuMachine) -> str:
    shown = machine.succeed("ip -6 address show dev eth1 scope link")
    return re.findall(r"inet6 ([^/]+)/", shown)[0]


def expect_answers(
    clients: Clients, sources: Sequence[str], server: Sequence[str]
) -> None:
    for source, address in zip(sources, server, strict=True):
        clients.machine.wait_until_succeeds(
            f"ping -c 1 -W 1 -I {source} {address}", timeout=ANSWER
        )
        account = f"{clients.person}@{address}"
        expect(source, ssh(clients.machine, source, account), "in")


def expect_silence(
    clients: Clients, sources: Sequence[str], server: Sequence[str]
) -> None:
    for source, address in zip(sources, server, strict=True):
        clients.machine.fail(f"ping -c 1 -W 1 -I {source} {address}")
        account = f"{clients.person}@{address}"
        silence = (
            f"ssh: connect to host {address} port 22: Connection timed out"
        )
        expect(source, ssh(clients.machine, source, account), silence)


def expect_only_the_near(clients: Clients, here: Sequence[str]) -> None:
    expect_answers(clients, clients.near, here)
    expect_silence(clients, clients.far, here)


def reach_by(
    card: str, server: QemuMachine, other: QemuMachine, here: Sequence[str]
) -> None:
    mac = server.succeed(f"cat /sys/class/net/{card}/address").strip()
    for address in here:
        other.succeed(
            f"ip neighbour replace {address} lladdr {mac} dev eth1"
            " nud reachable"
        )


def way_to(victim: str, card: str) -> str:
    return f"ip -oneline route get {victim} oif {card}"


def forge(
    server: QemuMachine, clients: Clients, card: str, liar: str, victim: str
) -> list[str]:
    other = clients.machine
    ipv4, ipv6 = addresses_of(server, card)
    here, router, target = (
        (ipv6, link_address(other), victim)
        if ":" in victim
        else (ipv4, clients.router[0], clients.near[0])
    )
    reach_by(card, server, other, [here])
    server.succeed(f"ping -c 1 -W 3 -I {card} {clients.near[0]}")
    server.succeed(
        f"ping -e {ECHO} -I {card} {victim} >/run/ping & echo $! >/run/pinging"
    )
    server.wait_until_succeeds("grep -q time= /run/ping", timeout=WAIT)
    hops = re.findall(r" via \S+ ", server.succeed(way_to(victim, card)))
    other.succeed(
        f"python3 -c '{FORGE}' {liar} {here} {victim} {router} {target} {ECHO}"
    )
    return hops


def expect_unmoved(
    server: QemuMachine, clients: Clients, card: str, liar: str, victim: str
) -> None:
    hops = forge(server, clients, card, liar, victim)
    way = way_to(victim, card)
    server.wait_until_succeeds(f"{way} | grep -q 'mtu 1280'", timeout=WAIT)
    found = re.findall(r" via \S+ ", server.succeed(way))
    expect(f"the first hop to {victim}", found, hops)
    server.succeed("kill $(cat /run/pinging)")


def expect_moved(server: QemuMachine, clients: Clients, victim: str) -> None:
    (hop,) = forge(server, clients, "eth1", victim, victim)
    server.wait_until_succeeds(
        f"{way_to(victim, 'eth1')} | grep -qv '{hop}'", timeout=WAIT
    )
    server.succeed("kill $(cat /run/pinging)")


def redirects_sent(server: QemuMachine, clients: Clients) -> list[bool]:
    other = clients.machine
    here = addresses_of(server)
    counts = [
        f"nstat --ignore --zeros --noupdate {family}InRedirects"
        " | awk '/InRedirects/ { print $2 }'"
        for family in FAMILIES
    ]
    before = [int(other.succeed(count)) for count in counts]
    for card in CABLES:
        reach_by(card, server, other, here)
        for address, beyond in zip(here, clients.beyond, strict=True):
            other.succeed(f"ip route replace {beyond} via {address} dev eth1")
            other.fail(f"ping -c 1 -W 1 {beyond}")
    after = [int(other.succeed(count)) for count in counts]
    return [one < another for one, another in zip(before, after, strict=True)]


def expect_nothing_back_to_a_liar(
    server: QemuMachine, clients: Clients
) -> None:
    server.succeed("ip link set eth2 group 1")
    expect_answers(clients, clients.visitor, clients.card)
    for victim, address in zip(clients.near, clients.card, strict=True):
        clients.machine.succeed(f"ping -c 1 -W 3 -I {victim} {address}")
        clients.machine.fail(f"ping -c 1 -W 1 -I eth2 -I {victim} {address}")
    server.succeed("ip link set eth2 group 0")


def expect_only_the_cables(
    server: QemuMachine, clients: Clients, here: Sequence[str]
) -> None:
    for card in reversed(CABLES):
        reach_by(card, server, clients.machine, here)
        expect_only_the_near(clients, here)
    for sources in (clients.visitor, clients.near):
        expect_silence(clients, sources, clients.card)
    for card in CABLES:
        for victims in (clients.far, clients.near):
            for liar, victim in zip(clients.far, victims, strict=True):
                expect_unmoved(server, clients, card, liar, victim)
    expect_only_the_near(clients, here)


def expect_only_these_privileges(server: QemuMachine) -> None:
    programs = "/run/wrappers/bin/"
    modes = server.succeed(
        f"find {programs} -type f -printf '%M %f\\n' | sort --key=2"
    )
    expected = [
        "-r-s--x--- sudo",
        "-r-s--x--- sudoedit",
        "-r-s--x--x unix_chkpwd",
    ]
    expect("the programs with a privilege", modes.splitlines(), expected)


def expect_no_virtual_machines(server: QemuMachine, person: str) -> None:
    load = "modprobe --use-blacklist --show-depends"
    for module in ("kvm_amd", "kvm_intel", "vhost_net", "vhost_vsock"):
        loaded = server.succeed(f"{load} {module}")
        expect(f"what loads for {module}", loaded, "")
    for device in ("/dev/vhost-net", "/dev/vhost-vsock"):
        opened = server.fail(
            f"runuser -u {person} -- bash -c ': <{device}' 2>&1"
        )
        said = opened.strip().rpartition(": ")[2]
        expect(f"to open {device}", said, "No such device")
    expect("vhost loaded", "vhost" in server.succeed("lsmod"), expected=False)


def expect_nothing_unused(server: QemuMachine, person: str) -> None:
    expect_only_these_privileges(server)
    expect_no_virtual_machines(server, person)


def expect_in_once_every_session_ends(
    server: QemuMachine, clients: Clients, address: str
) -> None:
    other, person, owner = clients.machine, clients.person, clients.near[0]
    account = f"{person}@{address}"
    group = "systemctl show --property=ControlGroup --value sshd"
    for version, place in (("/specialisation/before", "system"), ("", "entry")):
        server.succeed(SWITCH.format(version))
        found = ssh(other, owner, account, group)
        expect("the group of sshd", found, f"/{place}.slice/sshd.service")
    other.succeed(
        f"systemd-run --unit=held ssh -n {QUIET} -i /etc/key -b {owner}"
        f" {account} sleep infinity"
    )
    server.wait_until_succeeds(
        "pgrep --full '^sleep infinity$' | xargs --no-run-if-empty"
        " --replace=PID grep --quiet '/user[.]slice/' /proc/PID/cgroup",
        timeout=WAIT,
    )
    server.succeed(f"loginctl terminate-user {person}")
    other.wait_until_succeeds("! systemctl is-active held", timeout=WAIT)
    expect("who enters next", ssh(other, owner, account), "in")


def expect_only_the_person(clients: Clients, server: str) -> None:
    other, person, owner = clients.machine, clients.person, clients.near[0]
    account = f"{person}@{server}"
    for typed, answer in (("another", "refused"), (TYPED, "0")):
        sudo = f'echo {typed} | sudo --stdin --prompt="" id --user'
        asked = f"{sudo} 2>/dev/null || echo refused"
        found = ssh(other, owner, account, asked)
        expect(f"who administers with the password {typed}", found, answer)

    other.succeed("ssh-keygen -q -t ed25519 -N '' -f /root/another")
    another = other.succeed("cat /root/another.pub").strip()
    home = f"mkdir --mode 700 .ssh && echo {another} > .ssh/authorized_keys"
    expect("the key in the home", ssh(other, owner, account, home), "")
    expect_refusals(clients, server)


def expect_refusals(clients: Clients, server: str) -> None:
    other, person = clients.machine, clients.person
    for name, refused, key in (
        ("root", "root", "/etc/key"),
        ("another person", "bob", "/etc/key"),
        ("a password", person, "/dev/null"),
    ):
        answer = ssh(other, clients.stranger, f"{refused}@{server}", key=key)
        expected = f"{refused}@{server}: Permission denied (publickey)."
        expect(name, answer, expected)

    account = f"{person}@{server}"
    told = printed_by_ssh(other, clients.stranger, account, key="/root/another")
    denied = f"{account}: Permission denied (publickey)."
    expect("all that the key in the home reads", told, [denied])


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


def flood_of(pairs: Sequence[tuple[str, str]]) -> str:
    named = " ".join(",".join(pair) for pair in pairs)
    return f"python3 -c '{HOLD}' {HELD} {named}"


def held_by(sources: int) -> str:
    connected = "ss --numeric --no-header state established 'dport = :22'"
    return f"test $({connected} | wc --lines) -ge {sources * HELD_BY_ONE}"


def expect_in_during(
    other: QemuMachine, flood: str, reached: str, owner: str, account: str
) -> None:
    other.succeed(f"{flood} >/dev/null 2>&1 & echo $! >/run/flood")
    other.wait_until_succeeds(reached, timeout=WAIT)
    answers = [ssh(other, owner, account) for _ in range(TRIES)]
    other.succeed("kill $(cat /run/flood)")
    expect(f"the owner during {flood[:40]}", answers, ["in"] * TRIES)


def expect_in_during_wrong_keys(
    clients: Clients, address: str, source: str, beside: str, owner: str
) -> None:
    account = f"{clients.person}@{address}"
    wrong = f"ssh -n {QUIET} -i /root/another -b {source} {account}"
    expect_in_during(
        clients.machine,
        f"until {wrong}; do :; done",
        f"python3 -c '{GREETED}' {beside} {address}"
        " | grep 'Not allowed at this time' >/dev/null",
        owner,
        account,
    )


def expect_in_during_the_floods_of_a_house(
    clients: Clients, address: str
) -> None:
    owner, stranger = clients.near[0], clients.stranger
    expect_in_during_wrong_keys(clients, address, stranger, stranger, owner)
    expect_in_during(
        clients.machine,
        flood_of([(clients.holder, address)]),
        held_by(1),
        owner,
        f"{clients.person}@{address}",
    )


def expect_in_during_a_flood_of_the_internet(
    clients: Clients, here: Sequence[str]
) -> None:
    ipv4, ipv6 = here
    crowd = [(source, ipv6) for source in clients.crowd]
    expect_in_during(
        clients.machine,
        flood_of([*crowd, (clients.holder, ipv4)]),
        held_by(2),
        clients.far[1],
        f"{clients.person}@{ipv6}",
    )


def expect_awake(server: QemuMachine) -> None:
    said = "journalctl --boot --unit systemd-logind --quiet --grep"
    refused = f"{said} 'Requested suspend operation not supported'"
    server.send_key("sleep")
    server.wait_until_succeeds(refused, timeout=WAIT)
    server.succeed(f"python3 -c '{LID}' >/dev/null 2>&1 &")
    server.wait_until_succeeds(f"{said} 'Lid closed'", timeout=WAIT)
    server.succeed("loginctl && loginctl && journalctl --sync")
    expect("one refusal", server.succeed(f"{refused} | wc --lines"), "1\n")


def plug(server: QemuMachine, *, cables: bool) -> None:
    for card, name in CABLES.items():
        server.send_monitor_command(
            f"set_link {name} {'on' if cables else 'off'}"
        )
        server.wait_until_succeeds(
            f"grep -qx {int(cables)} /sys/class/net/{card}/carrier",
            timeout=WAIT,
        )


def expect_in_by_the_link(server: QemuMachine, clients: Clients) -> None:
    wait_for_the_link(server)
    server.fail("ip address show scope global dev eth1 | grep inet")
    source, address = (
        link_address(one) + "%eth1" for one in (clients.machine, server)
    )
    expect_answers(clients, [source], [address])


def start_with_no_router(server: QemuMachine, clients: Clients) -> None:
    wait_for_the_link(clients.machine)
    clients.machine.succeed(ROUTER_OFF)
    server.start()
    for unit in ("sshd.service", "multi-user.target"):
        server.wait_for_unit(unit, timeout=WAIT)
    expect_in_by_the_link(server, clients)
    clients.machine.succeed(ROUTER_ON)


def expect_in_with_no_network(server: QemuMachine, clients: Clients) -> None:
    other, person = clients.machine, clients.person
    other.succeed(ROUTER_OFF)
    plug(server, cables=False)
    server.wait_until_fails(
        "ip address show scope global dev eth1 | grep -q inet", timeout=WAIT
    )
    server.wait_until_tty_matches("1", "login: ", timeout=WAIT)
    server.send_chars(f"{person}\n")
    server.wait_until_tty_matches("1", "Password: ", timeout=WAIT)
    server.send_chars(f"{TYPED}\n")
    server.wait_until_succeeds(f"who | grep -q '^{person} *tty1'", timeout=WAIT)

    plug(server, cables=True)
    expect_in_by_the_link(server, clients)
    other.succeed(ROUTER_ON)


def expect_only_the_firewall_stops_redirects(
    server: QemuMachine, clients: Clients
) -> None:
    taken = "ip -6 route show table all proto redirect | grep ."
    for far in clients.far:
        expect_unmoved(server, clients, "eth1", far, far)
    server.succeed(FORWARD.format(1))
    sent = redirects_sent(server, clients)
    expect("sent, by family", sent, [False, False])
    server.fail(taken)
    server.succeed("nft delete table inet redirects")
    sent = redirects_sent(server, clients)
    expect("sent with no rule, by family", sent, [True, True])
    server.succeed(FORWARD.format(0))
    for far in clients.far:
        expect_moved(server, clients, far)
    server.wait_until_succeeds(taken, timeout=WAIT)


def expect_a_journal_of_90_days(server: QemuMachine, person: str) -> None:
    read = f"runuser -u {person} -- journalctl --quiet --grep"
    server.succeed(f"runuser -u {person} -- logger the-first-line")
    server.succeed("date --set '+7 days +1 hour' && logger a-week-later")
    server.succeed("date --set '+82 days' && journalctl --sync")
    server.succeed(f"{read} the-first-line")
    server.succeed("date --set '+1 day' && logger the-last-line")
    server.succeed("journalctl --sync")
    server.fail(f"{read} the-first-line")
    server.succeed(f"{read} a-week-later")


def expect_open_to_the_internet(server: QemuMachine, clients: Clients) -> None:
    here = addresses_of(server)
    expect_answers(
        clients,
        [*clients.far, *clients.visitor],
        [*here, *clients.card],
    )
    expect_refusals(clients, here[0])
    source, beside, *_ = clients.crowd
    expect_in_during_wrong_keys(
        clients, here[1], source, beside, clients.far[1]
    )
    for address in here:
        expect_one_door(server, clients.machine, address)
    expect_in_during_a_flood_of_the_internet(clients, here)


def main(server: QemuMachine, clients: Clients, readme: str) -> None:
    other = clients.machine
    other.start()
    identity, ipv6 = install(server, clients.person)
    start_with_no_router(server, clients)
    here = addresses_of(server)
    expect_the_same_machine(server, other, here, (identity, ipv6))
    expect_on_the_screen(server, here, identity)
    change_the_password(server, clients, readme)
    here = expect_the_last_login_with_a_terminal(
        server, clients, addresses_of(server)[0]
    )

    expect_only_the_cables(server, clients, here)
    expect_nothing_back_to_a_liar(server, clients)
    expect_nothing_unused(server, clients.person)
    expect_only_the_person(clients, here[0])
    for address in here:
        expect_one_door(server, other, address)
    expect_in_during_the_floods_of_a_house(clients, here[0])
    expect_awake(server)
    expect_in_once_every_session_ends(server, clients, here[0])

    server.succeed(SWITCH.format("/specialisation/port"))
    expect_only_the_near(clients, here)
    expect_in_with_no_network(server, clients)

    server.succeed(SWITCH.format("/specialisation/cloud"))
    expect_open_to_the_internet(server, clients)

    server.succeed(SWITCH.format(""))
    expect_only_the_near(clients, addresses_of(server))

    server.succeed(SWITCH.format("/specialisation/cloud"))
    expect_only_the_firewall_stops_redirects(server, clients)
    expect_a_journal_of_90_days(server, clients.person)
