# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import datetime as dt
from typing import TYPE_CHECKING

if TYPE_CHECKING:
    from test_driver.machine import QemuMachine

COMES_UP = dt.timedelta(minutes=3)
CREDENTIAL = ".extra/system_credentials/ssh.identity.cred"
DOOR = 2222
FOLDER = "/dev/shm/memory"  # ruff: ignore[S108]  # Only root writes there.
LEFT = 1024 << 10
PANEL = "/etc/panel"


def ssh(
    address: str, system: str, command: str, key: str = "/etc/owner"
) -> str:
    return (
        f"ssh -F none -i {key} -o IdentitiesOnly=yes"
        " -o ConnectTimeout=3 -o NumberOfPasswordPrompts=0"
        " -o ServerAliveInterval=2"
        " -o StrictHostKeyChecking=yes"
        f" -o UserKnownHostsFile=/root/{system} root@{address} '{command}'"
    )


def know(pc: QemuMachine, address: str, system: str, public: str) -> None:
    kind, key, *_ = public.split()
    pc.succeed(f"echo {address} {kind} {key} >/root/{system}")


def check_look(provider: QemuMachine, pc: QemuMachine, address: str) -> None:
    shown = provider.succeed(
        "ssh-keygen -l -f /etc/ssh/ssh_host_ed25519_key.pub"
    ).strip()
    pc.succeed("install -D --mode=0400 /etc/owner /root/.ssh/id_ed25519")
    look = f"XDG_RUNTIME_DIR=/run cloud look {address} 2>&1 <<<"
    said = pc.succeed(f"{look}'{shown}'")
    for fact in ("name     provider", " on /\n", "Nothing was written on it."):
        if fact not in said:
            raise AssertionError(said)
    said = pc.fail(f"{look}{'A' * 12}")
    if "is not the machine of that console" not in said:
        raise AssertionError(said)


def make_identity(pc: QemuMachine, address: str) -> None:
    pc.succeed(
        "ssh-keygen -q -t ed25519 -N '' -C '' -f /root/identity",
        f"install -D --mode=0400 /root/identity /root/extra/{CREDENTIAL}",
        "cd /root/extra && find . -print0 | cpio --create --null --quiet"
        " --format=newc --owner=+0:+0 >/root/extra.cpio",
    )
    know(pc, address, "memory", pc.succeed("cat /root/identity.pub"))


def start_memory(pc: QemuMachine, address: str, tree: str) -> None:
    receive = f"umask 077 && mkdir {FOLDER} && tar --extract -C {FOLDER}"
    pc.succeed(
        f"tar --create --dereference -C {tree} bzImage kexec kexec-boot | "
        + ssh(address, "provider", receive),
        f"cat /root/extra.cpio {tree}/initrd.gz | "
        + ssh(address, "provider", f"cat >{FOLDER}/initrd.gz"),
    )
    begin = f"cd {FOLDER} && PATH=$PWD:$PATH bash -e ./kexec-boot"
    pc.fail(ssh(address, "provider", begin))
    pc.wait_until_succeeds(ssh(address, "memory", "true"), COMES_UP)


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


def start_in_memory(
    provider: QemuMachine, pc: QemuMachine, address: str, tree: str
) -> None:
    pc.start()
    provider.start()
    provider.wait_for_unit("cloud-final.service")
    provider.succeed("echo kept >/root/kept")
    public = provider.succeed("cat /etc/ssh/ssh_host_ed25519_key.pub")
    know(pc, address, "provider", public)
    for key in ("/etc/owner", PANEL):
        pc.wait_until_succeeds(ssh(address, "provider", "true", key), COMES_UP)
    check_look(provider, pc, address)
    make_identity(pc, address)
    offered = "publickey,password,keyboard-interactive"
    check_refusal(pc, address, "provider", "/root/identity", offered)
    start_memory(pc, address, tree)
    check_memory(pc, address)
    check_doors(pc, address)
    provider.crash()
    provider.start()
    pc.wait_until_succeeds(
        ssh(address, "provider", "grep kept /root/kept"), COMES_UP
    )
