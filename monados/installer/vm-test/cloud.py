# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import datetime as dt
import re
import shlex
import shutil
import subprocess  # ruff: ignore[S404]  # grep is a program.
import time
from typing import TYPE_CHECKING

from steps import (
    BOOT,
    BUILD,
    DEVICE,
    QUESTION,
    USER_TITLE,
    answer,
    differ,
    follow,
    hear,
    interview,
    keep_passphrase,
    launch,
    read_console,
    read_run,
    reply,
    running,
    stops,
)
from typed import HELD, holds_its_part, says_next, typed, written

if TYPE_CHECKING:
    from collections.abc import Callable
    from pathlib import Path

    from steps import Answers
    from test_driver.machine import QemuMachine

AGENT = r"`((?:eval|ssh-add) [^`]*)`"
ASKS = dt.timedelta(seconds=10)
ANSWERS = (
    (USER_TITLE, ("alice",)),
    (r"role\.cloud\.disk", ("QEMU HARDDISK",)),
    ("timeZone", "Europe/Rome"),
)
ON_VIRTIO = tuple(
    (asked, ("disk without a model",) if asked.endswith("disk") else said)
    for asked, said in ANSWERS
)
COMES_UP = dt.timedelta(minutes=3)
CONFIG = r"\n +((?:Host|IdentityFile) [^\n]*)"
COPIED = 100
DATUM = "a-datum-of-the-owner"
DOOR = 2222
ENDS = {
    "last-lba: 83886046": "last-lba: 94371806",
    "size=    81784832": "size=    92270592",
}
ENTERED = "journalctl --boot --grep='Accepted publickey'"
FALSE_LEASES = (
    "--dhcp-range=198.51.100.100,198.51.100.200,1h"
    " --dhcp-option=option:classless-static-route,"
    "0.0.0.0/1,198.51.100.66,128.0.0.0/1,198.51.100.66"
)
FALSE_LOG = "/run/false.log"
FALSE_PID = "/run/false.pid"
INSTALLED = dt.timedelta(minutes=30)
KEYS = (
    "/KEK.key:",
    "/PK.key:",
    "/age.txt:",
    "/db.key:",
    "/private-keys-v1.d/",
    "/ssh_host_ed25519_key:",
)
LEFT = 1024 << 10
LOCK = "/run/monados-cloud/lock"
MAKES = 2
MENDS = (
    "Give a Server in the Cloud a New SSH Key, or Mend One That Does Not Start"
)
PANEL = "/etc/panel"
FOUND = "/etc/found"
FOLDER = "/root/machines"
GIT = "git -c user.name=alice -c user.email=alice@example.org"
HEADER = "/persist/header"
HIDDEN = "typed-by-its-owner"
NEWER = "typed-after-the-loss"
NONE_LEAVES = rf"{DEVICE}\s*Keys that enter no more:\s+none"
OWNER = "/home/owner"
RELEASE = "github:andreaaazo/monad/stable?dir=monados"
SEAL = [
    ("Flags", "(no flags)"),
    ("cipher", "aes-xts-plain64"),
    ("sector", "4096 [bytes]"),
    ("Key", "512 bits"),
    ("PBKDF", "argon2id"),
]
SEALED = r"^\s*(Flags|cipher|sector|Key|PBKDF):\s+(.+)$"
SERVER = "52:54:00:12:01:02"
SHOWN = "ssh-keygen -l -f /etc/ssh/ssh_host_ed25519_key.pub"
SILENT = dt.timedelta(seconds=45)
SLOW = "tc qdisc add dev eth1 root tbf rate 320kbit burst 32k latency 1s"
UNLOCKS = 12
WAITS = dt.timedelta(seconds=20)


def ssh(
    address: str,
    system: str,
    command: str,
    key: str = "/etc/owner",
    person: str = "root",
) -> str:
    return (
        f"ssh -n -F none -i {key} -o IdentitiesOnly=yes"
        " -o ConnectTimeout=3 -o NumberOfPasswordPrompts=0"
        " -o ServerAliveInterval=2"
        " -o StrictHostKeyChecking=yes"
        f" -o UserKnownHostsFile=/run/monados-cloud/{address}/{system}"
        f" {person}@{address} '{command}'"
    )


def cloud(address: str, paths: dict[str, str], action: str, said: str) -> str:
    return (
        f"cd {FOLDER} && printf '{said}\\n'"
        f" | XDG_RUNTIME_DIR=/run {paths['cloud']} {action} {address} 2>&1"
    )


def tells(said: str, *facts: str) -> None:
    for fact in facts:
        if fact not in said:
            raise AssertionError(said)


def meet_impostor(provider: QemuMachine, pc: QemuMachine, reach: str) -> None:
    key = "/etc/ssh/ssh_host_ed25519_key"
    shown = provider.succeed(SHOWN)
    provider.succeed(
        f"mv {key} {key}.pub /root",
        f"ssh-keygen -q -t ed25519 -N '' -f {key}",
        "systemctl restart sshd",
    )
    tells(pc.fail(reach), "is not the machine of that console")
    provider.fail(ENTERED)
    provider.succeed(
        "mv /root/ssh_host_ed25519_key* /etc/ssh", "systemctl restart sshd"
    )
    differ(provider.succeed(SHOWN), shown)


def reach(
    provider: QemuMachine, pc: QemuMachine, address: str, paths: dict[str, str]
) -> None:
    shown = provider.succeed(SHOWN).strip()
    pc.succeed("install -D --mode=0400 /etc/owner /root/.ssh/id_ed25519")

    def run(action: str, *answers: str) -> str:
        return cloud(address, paths, action, "\\n".join((shown, *answers)))

    meet_impostor(provider, pc, run("reach alice", "provider"))
    said = pc.succeed(run("look"))
    tells(said, "name     provider", " on /\n", "It can become a server")
    provider.succeed(ENTERED)
    said = pc.fail(run("reach alice", "pc"))
    tells(said, " laptop (ED25519)", "it is not that: nothing was sent yet")
    provider.fail("test -e /dev/shm/monados")
    said = pc.succeed(run("reach alice", "provider"))
    enter = next(line for line in said.splitlines() if "  ssh -F" in line)
    pc.succeed(f"{enter} true </dev/null")


def check_memory(pc: QemuMachine, address: str) -> None:
    def run(command: str) -> str:
        return pc.succeed(ssh(address, "memory", command))

    state = run("systemctl is-system-running --wait || systemctl --failed")
    if state.strip() != "running":
        raise AssertionError(state)
    run("ls /sys/firmware/efi/efivars/SecureBoot-*")
    run("test -b /dev/sr0 && test -b /dev/sda")
    run('! grep --extended-regexp "^/dev/s[dr]" /proc/mounts')
    left = int(run("grep MemAvailable /proc/meminfo").split()[1])
    pc.log(f"{left >> 10} MiB left")
    if left < LEFT:
        raise AssertionError(left)


def check_refusal(pc: QemuMachine, entry: str, offered: str) -> None:
    refusal = pc.fail(f"{entry} 2>&1")
    if f"Permission denied ({offered})." not in refusal:
        raise AssertionError(refusal)


def check_doors(pc: QemuMachine, address: str) -> None:
    check_refusal(pc, ssh(address, "memory", "true", PANEL), "publickey")
    answers = ssh(address, "memory", f"</dev/tcp/127.0.0.1/{DOOR}")
    listen = f"systemd-socket-activate --accept --listen={DOOR} true"
    pc.succeed(ssh(address, "memory", f"systemd-run {listen}"))
    pc.wait_until_succeeds(answers, COMES_UP)
    pc.succeed(f"nc -z -w 3 {address} 22")
    pc.fail(f"nc -z -w 3 {address} {DOOR}")
    pc.succeed(answers)


def make_folder(pc: QemuMachine, paths: dict[str, str], *makes: str) -> None:
    release = f"path:{paths['repository']}"
    pc.succeed(
        " && ".join(makes).replace(RELEASE, release),
        f"grep --fixed-strings '\"{RELEASE}\"' {FOLDER}/flake.nix",
        f"sed --in-place 's|{RELEASE}|{release}|' {FOLDER}/flake.nix",
        f"install -D --mode=0600 {paths['person']}"
        f" {FOLDER}/people/alice/person.nix",
        f"install -D --mode=0600 {paths['device']} {FOLDER}/devices/desk.json",
    )


def open_folder(pc: QemuMachine, *opens: str) -> None:
    pc.wait_until_succeeds("pgrep --uid root --full 'login -- root|-bash'")
    pc.send_console(f"cd {FOLDER}; export XDG_RUNTIME_DIR=/run\n")
    for command in opens:
        pc.send_console(f"{command}\n")


def name_the_keys(pc: QemuMachine, readme: str) -> tuple[str, str]:
    pc.succeed(
        "mv /root/.ssh/id_ed25519 /root/.ssh/server",
        "install --mode=0400 /etc/second /root/.ssh/server-second",
    )
    words = {"<its file>": "~/.ssh/server"}
    adds, begins = written(
        readme, "Install a Server in the Cloud", words, AGENT
    )
    return begins, adds


def come_back(provider: QemuMachine, pc: QemuMachine, address: str) -> None:
    provider.crash()
    provider.start()
    pc.wait_until_succeeds(
        ssh(address, "provider", "grep kept /root/kept"), COMES_UP
    )
    pc.succeed(ssh(address, "provider", "true", PANEL))
    offered = "publickey,password,keyboard-interactive"
    pc.succeed("ssh-keygen -q -t ed25519 -N '' -f /root/other")
    check_refusal(pc, ssh(address, "provider", "true", "/root/other"), offered)


def start_memory(provider: QemuMachine, pc: QemuMachine, command: str) -> None:
    shown = provider.succeed(SHOWN).split()[1]
    launch(pc, command)
    answer(pc, "Never read it from anywhere else", shown[-12:], BUILD)
    answer(pc, "leaves the machine as it is", "provider")
    follow(pc, r"installer ended: 0", BUILD)
    enter = re.findall(r"^ +(ssh -F .*?)\r?$", read_console(pc), re.MULTILINE)
    launch(pc, f"{enter[-1]} true </dev/null")
    follow(pc, r"installer ended: 0", QUESTION)


def begin(pc: QemuMachine, command: str, answers: Answers = ANSWERS) -> str:
    launch(pc, command)
    interview(pc, answers)
    return answer_all(pc)


def answer_all(pc: QemuMachine) -> str:
    answer(pc, "Password of alice", HIDDEN, BUILD)
    reply(pc, HIDDEN)
    passphrase = keep_passphrase(pc)
    follow(pc, "From here nothing goes back", QUESTION)
    return passphrase


def check_files(pc: QemuMachine) -> None:
    host = pc.succeed(f"cat {FOLDER}/hosts/web/host.nix")
    tells(host, 'disk = "/dev/disk/by-path/pci-0000:00:', 'user = "alice";')
    report = pc.succeed(f"cat {FOLDER}/hosts/web/facter.json")
    tells(report, '"virtualisation": "kvm"')
    if "/dev/disk/by-id/" in report:
        raise AssertionError(report)


def cut(pc: QemuMachine, address: str, command: str) -> str:
    passphrase = begin(pc, command)
    check_files(pc)
    pc.fail(f"test -e {FOLDER}/hosts/web/key.pub")
    reply(pc, "web")
    copied = f"test $(ls /mnt/nix/store | wc --lines) -gt {COPIED}"
    pc.wait_until_succeeds(ssh(address, "memory", copied), BUILD)
    pc.block()
    stops(pc, "What the disk of the server held is lost", command)
    pc.unblock()
    return passphrase


def wait_for_the_first(pc: QemuMachine, address: str, command: str) -> None:
    unit = 'systemd-run --unit=first --setenv=PATH="$PATH"'
    held = ssh(address, "memory", f"! flock --nonblock {LOCK} true")
    pc.wait_until_succeeds(
        ssh(address, "memory", f"{unit} flock {LOCK} sleep infinity"), COMES_UP
    )
    pc.wait_until_succeeds(held, COMES_UP)
    launch(pc, command)
    follow(pc, "What an earlier run started on the server still works", BUILD)
    if "Password of" in read_run(pc):
        message = "a second run goes on while the first one still writes"
        raise AssertionError(message)
    pc.succeed(ssh(address, "memory", "systemctl stop first"))


def install(
    provider: QemuMachine, pc: QemuMachine, address: str, command: str
) -> str:
    wait_for_the_first(pc, address, command)
    passphrase = answer_all(pc)
    finish(provider, pc, address)
    return passphrase


def check_length(pc: QemuMachine, seconds: float) -> None:
    pc.log(f"installed in {seconds:.0f} s, one cut included")
    if seconds > INSTALLED.total_seconds():
        message = f"the installation takes {seconds:.0f} s, over {INSTALLED}"
        raise AssertionError(message)


def finish(provider: QemuMachine, pc: QemuMachine, address: str) -> None:
    reply(pc, "web")
    follow(pc, r"Done\. web is installed, and restarts now", BUILD)
    follow(pc, "installer ended: 0", QUESTION)
    provider.wait_for_shutdown(COMES_UP)
    pc.succeed(f"grep '^age1pq1' {FOLDER}/hosts/web/key.pub")
    pc.fail(f"test -e /run/monados-cloud/{address}")


def unlock(
    installed: QemuMachine,
    pc: QemuMachine,
    address: str,
    passphrase: str,
    *keys: str,
) -> None:
    hear(installed, "GNU GRUB", BOOT)
    time.sleep(2)
    for key in (*keys, "ret"):
        installed.send_key(key)
    for _ in range(UNLOCKS):
        time.sleep(ASKS.seconds)
        installed.send_chars(f"{passphrase}\n")
        if (
            pc.execute(
                f"timeout {WAITS.seconds} sh -c"
                f" 'until nc -z -w 1 {address} 22; do sleep 1; done'"
            )[0]
            == 0
        ):
            return
    message = "the installed server does not open its disk"
    raise AssertionError(message)


def enter(pc: QemuMachine, command: str) -> None:
    told = re.findall(r"identity of web: (SHA256:\S{43})", read_console(pc))
    pc.send_console(f"{command}\n")
    follow(pc, r"fingerprint is: SHA256:\S{43}", QUESTION)
    asked = re.findall(r"fingerprint is: (SHA256:\S{43})", read_console(pc))
    differ(asked[-1], told[-1])
    answer(pc, "not known by any other names", "yes")
    reply(pc, 'echo "entered: $(id --user --name)"; exit')
    follow(pc, "entered: alice", QUESTION)


def check_server(
    pc: QemuMachine, address: str, secrets: tuple[str, ...]
) -> None:
    known = "/root/.ssh/known_hosts"
    pc.succeed(
        f"install -D {known} /run/monados-cloud/{address}/installed",
    )

    def run(command: str) -> str:
        return pc.succeed(ssh(address, "installed", command, person="alice"))

    differ(run("systemctl is-system-running --wait").strip(), "running")
    differ(run("hostname").strip(), "web")
    sudo = f"echo {HIDDEN} | sudo --stdin --prompt= "
    dumped = run(
        f"{sudo}cryptsetup luksDump /dev/disk/by-partlabel/monad-part2"
    )
    differ(len(re.findall(r"^  \d+: luks2$", dumped, re.MULTILINE)), 1)
    differ(re.findall(SEALED, dumped, re.MULTILINE), SEAL)
    copies = run("cd /sys/fs/btrfs/*/allocation/metadata && echo */")
    differ(copies.strip(), "dup/")
    run(f"{sudo}grep --quiet step /persist/installer.log")
    run(holds_none(f"{sudo}grep", secrets, "/persist/installer.log"))
    run(f"! {sudo}test -e /root/ran-by-the-panel")
    for person in ("alice", "root"):
        entry = ssh(address, "installed", "true", PANEL, person)
        check_refusal(pc, entry, "publickey")


def holds_none(grep: str, secrets: tuple[str, ...], *places: str) -> str:
    words = " ".join(f'-e "{secret}"' for secret in secrets)
    return (
        f"found=0; {grep} --recursive --devices=skip --exclude-dir=netns"
        " --files-with-matches --fixed-strings"
        f" {words} {' '.join(places)} || found=$?;"
        " test $found = 1"
    )


def search(images: list[Path], secrets: tuple[str, ...]) -> None:
    for image in images:
        found = subprocess.run(  # ruff: ignore[S603]  # The test writes them all.
            [
                *("grep", "--text", "--quiet", "--fixed-strings"),
                *(word for secret in secrets for word in ("-e", secret)),
                str(image),
            ],
            check=False,
        )
        differ((image.name, found.returncode), (image.name, 1))


def keep_sealed(pc: QemuMachine, address: str) -> tuple[str, ...]:
    as_root(pc, address, f'sh -c "echo {DATUM} >/persist/fast/datum && sync"')
    held = as_root(
        pc,
        address,
        "grep --recursive --text --only-matching --extended-regexp"
        ' --include="*.key" --include=age.txt --include=ssh_host_ed25519_key'
        ' "[[:alnum:]+/=-]{60,}" /persist/keys',
    )
    tells(held, *KEYS)
    lines = (line.partition(":") for line in held.splitlines())
    last = {file: word for file, _, word in lines}
    return DATUM, *last.values()


def give_tools(pc: QemuMachine, address: str, tools: str) -> None:
    def run(command: str) -> str:
        entered = ssh(address, "installed", command, person="alice")
        return entered.replace(" -n ", " ", 1)

    lacks = "xargs nix-store --check-validity --print-invalid"
    brings = 'sh -c "nix-store --import <tools"'
    pc.succeed(
        f"{run(lacks)} <{tools}/store-paths >/root/lacks",
        "xargs nix-store --export </root/lacks >/root/tools",
        f"{run('cat >tools')} </root/tools",
        run(f"echo {HIDDEN} | sudo --stdin --prompt= {brings}") + " </dev/null",
        run("rm tools") + " </dev/null",
    )


def change_folder(
    pc: QemuMachine, repository: str, readme: str, address: str
) -> None:
    title = "Install a Server in the Cloud"
    config = written(readme, title, {"<address>": address}, CONFIG)
    code, folder = f"{OWNER}/monad", f"{OWNER}/machines"
    release = f"git+file://{code}?dir=monados"
    pc.succeed(
        f"install --directory --mode=0700 {OWNER}/.ssh",
        f"install --mode=0600 /etc/owner {OWNER}/.ssh/server",
        f"printf '%s\\n' {shlex.join(config)} >{OWNER}/.ssh/config",
        f"mkdir {code}",
        f"cp --recursive --no-preserve=mode {repository} {code}/monados",
        f"{GIT} -C {code} init --quiet && {GIT} -C {code} add monados",
        f"{GIT} -C {code} commit --quiet -m .",
        f"cp --recursive {FOLDER} {folder}",
        f"sed --in-place s:Rome:Paris: {folder}/hosts/web/host.nix",
        f"sed --in-place 's|path:{repository}|{release}|' {folder}/flake.nix",
        f"chown --recursive owner {OWNER}",
    )


def name_what_lacks(said: str) -> None:
    recipes = re.findall(r"Cannot build '/nix/store/\w{32}-(.+?)\.drv'", said)
    if recipes:
        message = (
            "the server builds with no network, and one of these is not there:"
            f" {', needed by '.join(dict.fromkeys(recipes))}."
            " Add it to tools, in installer/vm-test/cloud.nix"
        )
        raise AssertionError(message)


def check_version(
    pc: QemuMachine, address: str, version: str, asks: str
) -> None:
    def run(command: str) -> str:
        return pc.succeed(ssh(address, "installed", command, person="alice"))

    differ(run("readlink /run/current-system").strip(), version)
    run("readlink /etc/localtime | grep --quiet Europe/Paris")
    differ(
        run(asks),
        pc.succeed(f"cat {OWNER}/monad/.git/refs/heads/*"),
    )
    differ(
        run("cat /etc/monad/flake.lock"),
        pc.succeed(f"cat {OWNER}/machines/flake.lock"),
    )
    holds_its_part(run(HELD), "web")


def update(
    installed: QemuMachine,
    pc: QemuMachine,
    address: str,
    readme: str,
    passphrase: str,
) -> None:
    words = {
        "<address>": address,
        "<folder>": f"{OWNER}/machines",
        "<host>": "web",
        "<person>": "alice",
        "<version>": "VERSION",
    }
    commands = written(readme, "Update a Server", words)
    left = commands.index("sudo systemctl reboot") + 1
    try:
        said = typed(pc, HIDDEN, *commands[: left - 2])
    except AssertionError as failure:
        name_what_lacks(str(failure))
        raise
    says_next(said, "nh os switch", "sudo systemctl reboot")
    greeted = typed(pc, HIDDEN, *commands[left - 2 : left])
    says_next(greeted, "sudo systemctl reboot")
    version = re.findall(r"^>>> (/nix/store/\S+)$", said, re.MULTILINE)[-1]
    unlock(installed, pc, address, passphrase.replace(" ", ""))
    enters, confirms = commands[left:]
    said = typed(pc, HIDDEN, enters, confirms.replace("VERSION", version))
    says_next(said, f"sudo monad-boot confirm {version}")
    tells(said, f"{version} is written for good")
    said = typed(pc, HIDDEN, enters)
    says_next(said)
    tells(said, "\nlogout\n")
    [asks] = written(readme, "Update a Server", words, r"`(nixos-v[^`]*)`")
    check_version(pc, address, version, asks)


def boot(
    create_machine: Callable[..., QemuMachine],
    provider: QemuMachine,
    paths: dict[str, str],
    name: str = "installed",
    *,
    bios: bool = False,
) -> QemuMachine:
    disk = provider.state_dir / "provider.qcow2"
    firmware = (
        ",graphics=off"
        if bios
        else " -drive if=pflash,format=raw,unit=0,readonly=on"
        f",file={paths['firmware']}"
        f" -drive if=pflash,format=raw,unit=1,file={provider.efi_vars_path}"
    )
    return create_machine(
        f"{paths['emulator']} -machine q35,accel=kvm{firmware}"
        " -cpu host -smp 2 -m 2048"
        f" -drive if=none,id=main,format=qcow2,file={disk} {paths['disks']}"
        ' -netdev vde,id=net,sock="$QEMU_VDE_SOCKET_1"'
        f" -device virtio-net-pci,netdev=net,mac={SERVER}",
        name=name,
    )


def read_steps(readme: str, title: str, address: str) -> list[str]:
    words = {
        "<address>": address,
        "<host>": "web",
        "<new key>": FOUND,
        "<person>": "alice",
        "<version>": "VERSION",
    }
    return written(readme, title, words)


def rescue(
    create_machine: Callable[..., QemuMachine],
    provider: QemuMachine,
    paths: dict[str, str],
    device: str = "scsi-hd",
) -> QemuMachine:
    disk = provider.state_dir / "provider.qcow2"
    return create_machine(
        f"QEMU_OPTS='-device {device},drive=server"
        f" -drive if=none,id=server,format=qcow2,file={disk}'"
        f" {paths['provider']}",
        name="rescue",
    )


def give_the_new_key(
    rescued: QemuMachine, pc: QemuMachine, address: str, gives: str, looks: str
) -> None:
    known = f"/run/monados-cloud/{address}/rescue"
    lost = ssh(address, "rescue", "true")
    pc.wait_until_succeeds(
        f"ssh-keyscan -t ed25519 {address} >{known} && {lost}", COMES_UP
    )
    tells(typed(pc, "panel", gives), rescued.succeed(SHOWN).split()[1])
    entered = r"Accepted (\w+)\S* for root from \S+"
    differ(
        re.findall(entered, rescued.succeed(looks)), ["publickey", "keyboard"]
    )
    pc.succeed(ssh(address, "rescue", "true", FOUND))
    offered = "publickey,password,keyboard-interactive"
    for key in ("/etc/owner", PANEL):
        check_refusal(pc, ssh(address, "rescue", "true", key), offered)


def take_the_files(pc: QemuMachine, takes: str) -> None:
    entry = f"ssh -n -F none -i {FOUND} -o StrictHostKeyChecking=accept-new "
    held = f"{FOLDER}/hosts/web"
    pc.succeed(
        f"rm --recursive {held}",
        f"cd {FOLDER} && {takes.replace('ssh ', entry, 1)}",
        f"grep --quiet Europe/Paris {held}/host.nix",
        f"grep --quiet '^age1pq1' {held}/key.pub",
        f"test -w {held}/host.nix && test -s {held}/facter.json",
    )
    differ(
        pc.succeed(f"ls {held}").split(), ["facter.json", "host.nix", "key.pub"]
    )


def lose_the_key(
    rescued: QemuMachine, pc: QemuMachine, by_hand: list[str], paper: str
) -> None:
    opens, mounts, shows, names, takes, closes = by_hand
    rescued.succeed(
        f"echo -n {paper.replace(' ', '')} | {opens}",
        mounts,
        "test -s /mnt/@persist/installer.log && test -d /mnt/@home",
        "test -d /mnt/@fast",
        shows,
    )
    version = rescued.succeed(names).strip()
    take_the_files(pc, takes.replace("VERSION", version))
    rescued.succeed(closes)
    found = " ".join(pc.succeed(f"cat {FOUND}.pub").split()[:2])
    person = f"{FOLDER}/people/alice/person.nix"
    pc.succeed(
        f"install --mode=0400 {FOUND} /root/.ssh/id_ed25519",
        f"sed --in-place '/laptop/s|ssh-ed25519 [^\"]*|{found}|' {person}",
        f"test $(grep --count '{found}' {person}) = 1",
    )


def ask_to_repair(pc: QemuMachine, command: str, paper: str, keys: str) -> None:
    launch(pc, command)
    answer(pc, "from your paper", paper, BUILD)
    answer(pc, "Password of alice", NEWER, BUILD)
    reply(pc, NEWER)
    follow(pc, keys, QUESTION)


def end_repair(rescued: QemuMachine, pc: QemuMachine) -> None:
    reply(pc, "repair")
    follow(pc, r"Done\. web has the new version, and restarts now", BUILD)
    follow(pc, "installer ended: 0", QUESTION)
    rescued.wait_for_shutdown(COMES_UP)


def mend(
    rescued: QemuMachine, pc: QemuMachine, address: str, readme: str, paper: str
) -> None:
    gives, looks, reaches, mends, *by_hand = read_steps(readme, MENDS, address)
    rescued.wait_for_unit("cloud-final.service")
    give_the_new_key(rescued, pc, address, gives, looks)
    lose_the_key(rescued, pc, by_hand, paper)
    named = f"{FOLDER}/hosts/web/key.pub"
    pc.succeed(f"mv {named} /root/named && echo age1pq1another >{named}")
    start_memory(rescued, pc, reaches)
    check_refusal(pc, ssh(address, "memory", "true"), "publickey")
    ask_to_repair(pc, mends, paper, "leave the disk now")
    end_repair(rescued, pc)
    pc.succeed(f"cmp {named} /root/named")


def check_mended(
    pc: QemuMachine, address: str, secrets: tuple[str, ...]
) -> None:
    known = "/root/.ssh/known_hosts"
    pc.succeed(f"install -D {known} /run/monados-cloud/{address}/installed")

    def entry(command: str, key: str = FOUND) -> str:
        return ssh(address, "installed", command, key, "alice")

    state = pc.succeed(entry("systemctl is-system-running --wait"))
    differ(state.strip(), "running")
    check_refusal(pc, entry("true", "/etc/owner"), "publickey")
    carried = entry("cat /etc/monad/hosts/web/key.pub")
    pc.succeed(f"{carried} | cmp - {FOLDER}/hosts/web/key.pub")
    sudo = f"echo {NEWER} | sudo --stdin --prompt= "
    slots = pc.succeed(entry(f"{sudo}find /boot/monados -name grub.cfg.sig"))
    differ(len(slots.splitlines()), 1)
    pc.succeed(
        entry(holds_none(f"{sudo}grep", secrets, "/persist/installer.log"))
    )
    refused = pc.fail(entry(f"{sudo}true && nh os rollback 2>&1"))
    tells(refused, "No generation older than the current one exists")
    check_refusal(pc, entry("true", "/etc/owner"), "publickey")


def from_memory(
    provider: QemuMachine,
    pc: QemuMachine,
    address: str,
    paths: dict[str, str],
    makes: list[str],
) -> None:
    pc.start()
    provider.start()
    provider.wait_for_unit("cloud-final.service")
    provider.succeed("test -e /root/ran-by-the-panel && echo kept >/root/kept")
    pc.wait_until_succeeds(f"nc -z -w 3 {address} 22", COMES_UP)
    make_folder(pc, paths, *makes)
    reach(provider, pc, address, paths)
    check_memory(pc, address)
    check_doors(pc, address)
    come_back(provider, pc, address)


def install_in_time(
    provider: QemuMachine,
    pc: QemuMachine,
    address: str,
    reaches: str,
    installs: str,
) -> tuple[str, str]:
    began = time.monotonic()
    start_by_dhcp(provider, pc, reaches)
    papers = (
        cut(pc, address, installs),
        install(provider, pc, address, installs),
    )
    check_length(pc, time.monotonic() - began)
    return papers


def from_the_pc(
    create_machine: Callable[..., QemuMachine],
    provider: QemuMachine,
    pc: QemuMachine,
    address: str,
    paths: dict[str, str],
) -> None:
    *starts, reaches, installs, enters, tries = read_steps(
        paths["steps"], "Install a Server in the Cloud", address
    )
    from_memory(provider, pc, address, paths, starts[:MAKES])
    open_folder(pc, *starts[MAKES:], *name_the_keys(pc, paths["steps"]))
    papers = install_in_time(provider, pc, address, reaches, installs)
    secrets = (HIDDEN, *papers, *(it.replace(" ", "") for it in papers))
    installed = boot(create_machine, provider, paths)
    with running(installed, allow_reboot=True):
        unlock(installed, pc, address, papers[-1].replace(" ", ""))
        enter(pc, enters)
        pc.succeed(f"{tries} true </dev/null")
        check_server(pc, address, secrets)
        secrets = (*secrets, *keep_sealed(pc, address))
        pc.succeed(holds_none("grep", secrets, "/nix/.rw-store", "/run"))
        change_folder(pc, paths["repository"], paths["steps"], address)
        give_tools(pc, address, paths["tools"])
        update(installed, pc, address, paths["updates"], papers[-1])
        hear_the_router(pc, address)
    secrets = (NEWER, *secrets)
    rescued = rescue(create_machine, provider, paths)
    with running(rescued):
        mend(rescued, pc, address, paths["steps"], papers[-1])
    mended = boot(create_machine, provider, paths, "mended")
    with running(mended, allow_reboot=True):
        unlock(mended, pc, address, papers[-1].replace(" ", ""))
        check_mended(pc, address, secrets)
    pc.succeed(holds_none("grep", secrets, "/nix/.rw-store", "/run"))
    pc.crash()
    search(
        [provider.state_dir / "provider.qcow2", pc.state_dir / "pc.qcow2"],
        secrets,
    )


def as_root(
    pc: QemuMachine, address: str, command: str, password: str = HIDDEN
) -> str:
    sudo = f"echo {password} | sudo --stdin --prompt= "
    return pc.succeed(
        ssh(address, "installed", f"{sudo}{command}", person="alice")
    )


def damage_the_start(pc: QemuMachine, address: str) -> None:
    disk = "/dev/disk/by-partlabel/monad-part3"
    as_root(
        pc,
        address,
        f"dd if=/dev/zero of={disk} bs=4096 seek=8 count=1 conv=fsync",
    )


def keep_table(pc: QemuMachine, address: str) -> str:
    as_root(
        pc,
        address,
        f"dd if=/dev/vda of={HEADER} bs=512 skip=1 count=1 conv=fsync",
    )
    return as_root(pc, address, "sfdisk --dump /dev/vda")


def enlarge(provider: QemuMachine, images: str) -> None:
    disk = provider.state_dir / "provider.qcow2"
    subprocess.run(  # ruff: ignore[S603]  # The test writes them all.
        [images, "resize", "-f", "qcow2", str(disk), "45G"], check=True
    )


def give_blank_variables(provider: QemuMachine, variables: str) -> None:
    shutil.copyfile(variables, provider.efi_vars_path)
    provider.efi_vars_path.chmod(0o600)


def check_growth(
    pc: QemuMachine, address: str, kept: tuple[str, str], *, bios: bool
) -> None:
    version, table = kept
    differ(check_start(pc, address, bios=bios), version)
    for before, after in ENDS.items():
        differ(table.count(before), 1)
        table = table.replace(before, after)
    differ(as_root(pc, address, "sfdisk --dump /dev/vda"), table)
    size = as_root(pc, address, "df --block-size=1G --output=size /")
    differ(size.split()[-1], "44")


def cut_the_table(pc: QemuMachine, address: str) -> None:
    as_root(pc, address, f"dd if={HEADER} of=/dev/vda bs=512 seek=1 conv=fsync")


def check_cut(pc: QemuMachine, address: str) -> None:
    as_root(
        pc,
        address,
        f"cmp --bytes=512 --ignore-initial=512:0 /dev/vda {HEADER}",
    )


def mend_the_table(pc: QemuMachine, enters: str, readme: str) -> None:
    [mends] = written(
        readme, "Give a Server in the Cloud a Larger Disk", {"<disk>": "vda"}
    )
    corrupt = "The primary GPT table is corrupt"
    tells(typed(pc, HIDDEN, enters, mends), corrupt)
    differ(typed(pc, HIDDEN, enters, mends).count(corrupt), 0)


def check_start(pc: QemuMachine, address: str, *, bios: bool) -> str:
    def run(command: str) -> str:
        return pc.succeed(ssh(address, "installed", command, person="alice"))

    run(f"test {'!' if bios else ''} -d /sys/firmware/efi")
    differ(run("systemctl is-system-running --wait").strip(), "running")
    run("findmnt --noheadings --output OPTIONS / | grep -qw ssd")
    return run("readlink /run/current-system")


def enter_by_both(
    pc: QemuMachine, address: str, address6: str, system: str, person: str
) -> None:
    known = f"/run/monados-cloud/{address}/{system}"
    other = f"/run/monados-cloud/{address6}/{system}"
    pc.succeed(
        f"install -D {known} {other}",
        f"sed --in-place s/{address}/{address6}/ {other}",
        ssh(address6, system, "true", person=person),
    )
    holds = [f"{address}/32", f"{address6}/128"]
    check_addresses(pc, address, system, person, holds)


def check_addresses(
    pc: QemuMachine, address: str, system: str, person: str, holds: list[str]
) -> None:
    shown = "ip -brief address show scope global"
    found = pc.succeed(ssh(address, system, shown, person=person))
    differ(sorted(re.findall(r"\S+/\d+", found)), holds)


def answer_falsely(pc: QemuMachine, leases: str = "") -> None:
    pc.succeed(
        "ip netns add false",
        "ip link add link eth1 name false netns false type macvlan mode bridge",
        "ip -n false address add 198.51.100.66/24 dev false",
        "ip -n false address add 2001:db8:bad::1/64 dev false",
        "ip -n false link set false up",
        "ip netns exec false sysctl --write net.ipv6.conf.all.forwarding=1",
        "ip netns exec false dnsmasq --conf-file=/dev/null --user=root --port=0"
        f" --log-facility={FALSE_LOG} --pid-file={FALSE_PID}"
        " --interface=false --bind-dynamic --leasefile-ro --enable-ra"
        " --ra-param=false,high,4,1800"
        f" --dhcp-range=2001:db8:bad::,ra-only {leases}",
    )


def start_by_dhcp(provider: QemuMachine, pc: QemuMachine, reaches: str) -> None:
    start_memory(provider, pc, reaches)
    tells(
        re.sub(r"\r", "", read_console(pc)),
        "static   none\n  asks     DHCP for IPv4: its address is a lease\n",
    )
    answer_falsely(pc)


def ask(pc: QemuMachine, address: str, asks: str) -> None:
    folder = "/run/systemd/network/50-provider.network.d"
    said = rf"[Network]\n{asks}\n"
    as_root(
        pc,
        address,
        rf'sh -c "mkdir -p {folder} && printf \"{said}\" >{folder}/asks.conf'
        ' && systemd-run --on-active=1 networkctl reload"',
    )


def hear_the_router(pc: QemuMachine, address: str) -> None:
    check_addresses(pc, address, "installed", "alice", [f"{address}/24"])
    ask(pc, address, "IPv6AcceptRA=yes")
    heard = "ip address show scope global | grep 2001:db8:bad:"
    pc.wait_until_succeeds(
        ssh(address, "installed", heard, person="alice"), COMES_UP
    )
    pc.succeed(f"kill $(cat {FALSE_PID})")


def let_it_ask(pc: QemuMachine, address: str, address6: str) -> None:
    answers = [f"nc -z -w 3 {one} 22" for one in (address, address6)]
    pc.succeed(*answers)
    ask(pc, address, r"DHCP=yes\nIPv6AcceptRA=yes")
    pc.wait_until_succeeds(f"grep 'DHCPACK.*{SERVER}' {FALSE_LOG}", COMES_UP)
    for one in answers:
        pc.wait_until_fails(one, COMES_UP)


def unsign(pc: QemuMachine, address: str) -> None:
    as_root(pc, address, 'find /boot -name "*.sig" -delete && sync')


def spoil(pc: QemuMachine, address: str, address6: str) -> None:
    unsign(pc, address)
    let_it_ask(pc, address, address6)


def refuse_unsigned(
    create_machine: Callable[..., QemuMachine],
    provider: QemuMachine,
    paths: dict[str, str],
) -> None:
    changed = boot(create_machine, provider, paths, "changed", bios=True)
    with running(changed):
        hear(changed, r"Welcome to GRUB(?s:.*)Booting from", BOOT)


def install_by_bios(
    provider: QemuMachine, pc: QemuMachine, address: str, paths: dict[str, str]
) -> str:
    pc.start()
    provider.start()
    provider.wait_for_unit("cloud-final.service")
    pc.wait_until_succeeds(f"nc -z -w 3 {address} 22", COMES_UP)
    pc.succeed("install -D --mode=0400 /etc/owner /root/.ssh/id_ed25519")
    *starts, reaches, installs, _, _ = read_steps(
        paths["steps"], "Install a Server in the Cloud", address
    )
    make_folder(pc, paths, *starts[:MAKES])
    open_folder(pc, *starts[MAKES:])
    start_memory(provider, pc, reaches)
    tells(
        re.sub(r"\r", "", read_console(pc)),
        "starts   by BIOS\n",
        f"static   {address}/32\n  static   {paths['address6']}/128\n"
        "  gateway  172.31.1.1\n  gateway  fe80::1\n"
        "  asks     nobody: what is above stays as it is\n",
    )
    answer_falsely(pc, FALSE_LEASES)
    enter_by_both(pc, address, paths["address6"], "memory", "root")
    passphrase = begin(pc, installs, ON_VIRTIO)
    finish(provider, pc, address)
    pc.fail(f"grep '{SERVER}' {FALSE_LOG}")
    return passphrase


def by_bios(
    create_machine: Callable[..., QemuMachine],
    provider: QemuMachine,
    pc: QemuMachine,
    address: str,
    paths: dict[str, str],
) -> None:
    paper = install_by_bios(provider, pc, address, paths)
    passphrase = paper.replace(" ", "")
    *_, enters, _ = read_steps(
        paths["steps"], "Install a Server in the Cloud", address
    )
    installed = boot(create_machine, provider, paths, bios=True)
    with running(installed, allow_reboot=True):
        unlock(installed, pc, address, passphrase)
        enter(pc, enters)
        check_server(pc, address, (HIDDEN, paper, passphrase))
        enter_by_both(pc, address, paths["address6"], "installed", "alice")
        older = check_start(pc, address, bios=True)
        change_folder(pc, paths["repository"], paths["steps"], address)
        damage_the_start(pc, address)
        give_tools(pc, address, paths["tools"])
        update(installed, pc, address, paths["updates"], paper)
        kept = (check_start(pc, address, bios=True), keep_table(pc, address))
    enlarge(provider, paths["images"])
    give_blank_variables(provider, paths["variables"])
    moved = boot(create_machine, provider, paths, "moved")
    with running(moved):
        unlock(moved, pc, address, passphrase)
        check_growth(pc, address, kept, bios=False)
        cut_the_table(pc, address)
    halfway = boot(create_machine, provider, paths, "halfway", bios=True)
    with running(halfway):
        unlock(halfway, pc, address, passphrase, "down")
        check_cut(pc, address)
        mend_the_table(pc, enters, paths["steps"])
        check_growth(pc, address, (older, kept[1]), bios=True)
        spoil(pc, address, paths["address6"])
    refuse_unsigned(create_machine, provider, paths)


def show_no_menu(
    create_machine: Callable[..., QemuMachine],
    provider: QemuMachine,
    paths: dict[str, str],
) -> None:
    hanging = boot(create_machine, provider, paths, "hanging", bios=True)
    with running(hanging):
        hear(hanging, "GRUB loading", BOOT)
        time.sleep(SILENT.seconds)
        said = read_console(hanging)
        if "Welcome to GRUB" in said or "GNU GRUB" in said:
            message = f"a GRUB that hangs shows its menu: {said}"
            raise AssertionError(message)


def take_the_older(
    pc: QemuMachine, readme: str, release: str, opens: str
) -> None:
    copies, locks, names = written(
        readme,
        "A Server in the Cloud Shows Not Even a Menu",
        {
            RELEASE.replace("stable", "<tag>"): f"path:{release}",
            "<folder>": FOLDER,
            "<host>": "web",
        },
    )
    pc.succeed(f"{copies} && {locks}")
    version = pc.succeed(f"cd {FOLDER} && {names}")
    if not re.fullmatch(r"\d+\.\d+\S*", version):
        message = f"the version of GRUB reads {version!r}"
        raise AssertionError(message)
    for command in ("cd ~/older", opens):
        pc.send_console(f"{command}\n")


def cut_the_copy(
    pc: QemuMachine, address: str, command: str, paper: str
) -> None:
    ask_to_repair(pc, command, paper, NONE_LEAVES)
    pc.succeed(SLOW)
    reply(pc, "repair")
    copied = "ls --directory /mnt/nix/store/*-grub-i386-pc | grep --count grub"
    halfway = f"until test $({copied}) = 2; do sleep 0.1; done"
    pc.wait_until_succeeds(ssh(address, "memory", halfway), BUILD)
    pc.block()
    stops(pc, "The repair of web may have begun", command)
    pc.unblock()
    pc.succeed("tc qdisc delete dev eth1 root")
    pc.wait_until_succeeds(ssh(address, "memory", "true"), COMES_UP)
    systems = "ls --directory /mnt/nix/store/*-nixos-system-web-* | wc --lines"
    differ(pc.succeed(ssh(address, "memory", systems)).strip(), "1")


def cut_the_last_step(
    rescued: QemuMachine,
    pc: QemuMachine,
    address: str,
    commands: list[str],
    paper: str,
) -> None:
    reaches, mends = commands
    ask_to_repair(pc, mends, paper, NONE_LEAVES)
    reply(pc, "repair")
    follow(pc, "installing the boot loader", BUILD)
    slot = "/mnt/boot/monados/b"
    halfway = (
        f"until test -e {slot}/kernel; do sleep 0.05; done;"
        f" test ! -e {slot}/grub.cfg.sig"
    )
    pc.succeed(ssh(address, "memory", halfway))
    rescued.crash()
    stops(pc, "The repair of web may have begun", mends, reaches)


def check_the_older(pc: QemuMachine, address: str) -> None:
    for shows, held in (
        (
            'find /nix/var/nix/profiles -name "system-*-link"',
            [
                "/nix/var/nix/profiles/system-1-link",
                "/nix/var/nix/profiles/system-2-link",
            ],
        ),
        (
            "find /boot/monados -name grub.cfg.sig",
            ["/boot/monados/a/grub.cfg.sig", "/boot/monados/b/grub.cfg.sig"],
        ),
    ):
        differ(sorted(as_root(pc, address, shows, NEWER).split()), held)


def mended_by_bios(
    create_machine: Callable[..., QemuMachine],
    provider: QemuMachine,
    pc: QemuMachine,
    address: str,
    paths: dict[str, str],
) -> None:
    newer = paths | {"repository": paths["hanging"]}
    paper = install_by_bios(provider, pc, address, newer)
    pc.succeed(f"kill $(cat {FALSE_PID})")
    show_no_menu(create_machine, provider, paths)
    *_, opens, _, _, enters, _ = read_steps(
        paths["steps"], "Install a Server in the Cloud", address
    )
    take_the_older(pc, paths["steps"], paths["repository"], opens)
    _, _, reaches, mends, *_ = read_steps(paths["steps"], MENDS, address)
    rescued = rescue(create_machine, provider, paths, "virtio-blk-pci")
    with running(rescued):
        rescued.wait_for_unit("cloud-final.service")
        start_memory(rescued, pc, reaches)
        cut_the_copy(pc, address, mends, paper)
        cut_the_last_step(rescued, pc, address, [reaches, mends], paper)
    with running(rescued):
        rescued.wait_for_unit("cloud-final.service")
        start_memory(rescued, pc, reaches)
        ask_to_repair(pc, mends, paper, NONE_LEAVES)
        end_repair(rescued, pc)
    mended = boot(create_machine, provider, paths, "mended", bios=True)
    with running(mended):
        unlock(mended, pc, address, paper.replace(" ", ""))
        enter(pc, enters)
        pc.succeed(
            f"install -D /root/.ssh/known_hosts"
            f" /run/monados-cloud/{address}/installed"
        )
        check_start(pc, address, bios=True)
        check_the_older(pc, address)
