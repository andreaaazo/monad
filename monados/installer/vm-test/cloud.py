# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import datetime as dt
from typing import TYPE_CHECKING

if TYPE_CHECKING:
    from test_driver.machine import QemuMachine

COMES_UP = dt.timedelta(minutes=3)
DOOR = 2222
ENTERED = "journalctl --boot --grep='Accepted publickey'"
LEFT = 1024 << 10
PANEL = "/etc/panel"


def ssh(
    address: str, system: str, command: str, key: str = "/etc/owner"
) -> str:
    return (
        f"ssh -n -F none -i {key} -o IdentitiesOnly=yes"
        " -o ConnectTimeout=3 -o NumberOfPasswordPrompts=0"
        " -o ServerAliveInterval=2"
        " -o StrictHostKeyChecking=yes"
        f" -o UserKnownHostsFile=/run/monados-cloud/{address}/{system}"
        f" root@{address} '{command}'"
    )


def cloud(address: str, repository: str, action: str, *answers: str) -> str:
    typed = "\\n".join(answers)
    return (
        f"cd {repository} && printf '{typed}\\n'"
        f" | XDG_RUNTIME_DIR=/run cloud {action} {address} 2>&1"
    )


def expect(said: str, *facts: str) -> None:
    for fact in facts:
        if fact not in said:
            raise AssertionError(said)


def meet_impostor(provider: QemuMachine, pc: QemuMachine, reach: str) -> None:
    key = "/etc/ssh/ssh_host_ed25519_key"
    provider.succeed(
        f"mv {key} /root/key && ssh-keygen -q -t ed25519 -N '' -f {key} <<<y",
        "systemctl restart sshd",
    )
    expect(pc.fail(reach), "is not the machine of that console")
    provider.fail(ENTERED)
    provider.succeed(f"mv /root/key {key}", "systemctl restart sshd")


def reach(
    provider: QemuMachine, pc: QemuMachine, address: str, repository: str
) -> None:
    public = "ssh-keygen -l -f /etc/ssh/ssh_host_ed25519_key.pub"
    shown = provider.succeed(public).strip()
    pc.succeed("install -D --mode=0400 /etc/owner /root/.ssh/id_ed25519")

    def run(action: str, *answers: str) -> str:
        return cloud(address, repository, action, *answers)

    meet_impostor(provider, pc, run("reach alice", shown, "provider"))
    said = pc.succeed(run("look", shown))
    expect(said, "name     provider", " on /\n", "It can become a server")
    provider.succeed(ENTERED)
    said = pc.fail(run("reach alice", shown, "pc"))
    expect(said, " laptop (ED25519)", "it is not that: nothing was sent yet")
    provider.fail("test -e /dev/shm/monados")
    said = pc.succeed(run("reach alice", shown, "provider"))
    enter = next(line for line in said.splitlines() if "  ssh -F" in line)
    pc.succeed(f"{enter} true </dev/null")


def check_memory(pc: QemuMachine, address: str) -> None:
    def run(command: str) -> str:
        return pc.succeed(ssh(address, "memory", command))

    state = run("systemctl is-system-running --wait || systemctl --failed")
    if state.strip() != "running":
        raise AssertionError(state)
    run("ls /sys/firmware/efi/efivars/SecureBoot-*")
    run("test -b /dev/sr0 && test -b /dev/vda")
    run('! grep --extended-regexp "^/dev/(sr|vd)" /proc/mounts')
    left = int(run("grep MemAvailable /proc/meminfo").split()[1])
    pc.log(f"{left >> 10} MiB left")
    if left < LEFT:
        raise AssertionError(left)


def check_refusal(
    pc: QemuMachine, address: str, system: str, key: str, offered: str
) -> None:
    refusal = pc.fail(ssh(address, system, "true", key) + " 2>&1")
    if f"Permission denied ({offered})." not in refusal:
        raise AssertionError(refusal)


def check_doors(pc: QemuMachine, address: str) -> None:
    check_refusal(pc, address, "memory", PANEL, "publickey")
    answers = ssh(address, "memory", f"</dev/tcp/127.0.0.1/{DOOR}")
    listen = f"systemd-socket-activate --accept --listen={DOOR} true"
    pc.succeed(ssh(address, "memory", f"systemd-run {listen}"))
    pc.wait_until_succeeds(answers, COMES_UP)
    pc.succeed(f"nc -z -w 3 {address} 22")
    pc.fail(f"nc -z -w 3 {address} {DOOR}")
    pc.succeed(answers)


def prepare(pc: QemuMachine, address: str, repository: str) -> None:
    work = "/root/monad/monados"
    git = (
        "git -c user.name=alice -c user.email=alice@example.org -C /root/monad"
    )
    pc.succeed(
        "mkdir /root/monad",
        f"cp --recursive --no-preserve=mode {repository} {work}",
        f"{git} init --quiet && {git} add monados && {git} commit --quiet -m .",
    )
    answers = ("1", "alice/monad", "1", "Europe/Rome")
    said = pc.succeed(cloud(address, work, "prepare web", *answers))
    expect(said, "web is ready in monados/hosts/web,")
    host = pc.succeed(f"cat {work}/hosts/web/host.nix")
    expect(host, 'disk = "/dev/disk/by-path/pci-0000:00:', 'user = "alice";')
    report = pc.succeed(f"cat {work}/hosts/web/facter.json")
    expect(report, '"virtualisation": "kvm"')
    if "/dev/disk/by-id/" in report:
        raise AssertionError(report)


def start_in_memory(
    provider: QemuMachine, pc: QemuMachine, address: str, repository: str
) -> None:
    pc.start()
    provider.start()
    provider.wait_for_unit("cloud-final.service")
    provider.succeed("echo kept >/root/kept")
    pc.wait_until_succeeds(f"nc -z -w 3 {address} 22", COMES_UP)
    reach(provider, pc, address, repository)
    check_memory(pc, address)
    check_doors(pc, address)
    prepare(pc, address, repository)
    provider.crash()
    provider.start()
    pc.wait_until_succeeds(
        ssh(address, "provider", "grep kept /root/kept"), COMES_UP
    )
    pc.succeed(ssh(address, "provider", "true", PANEL))
    offered = "publickey,password,keyboard-interactive"
    pc.succeed("ssh-keygen -q -t ed25519 -N '' -f /root/other")
    check_refusal(pc, address, "provider", "/root/other", offered)
