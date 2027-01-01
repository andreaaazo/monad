# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import re
import shlex
from pathlib import Path
from typing import TYPE_CHECKING

if TYPE_CHECKING:
    from test_driver.machine import QemuMachine

BLOCK = r"```bash\n(.*?)```"
HELD = (
    'nix path-info --all | tr "\\n" "\\0" | find -files0-from -'
    ' -maxdepth 4 -regextype posix-extended -path "*/monados/flake.nix"'
    ' -o -name host.nix -o -name person.nix -o -name "*.sops.*"'
    ' -o -regex "/nix/store/[^/]*-(host|person)[.]nix([.]drv)?"'
)
PROMPTED = 60


def at_login(ssh: str, host: str, heard: str) -> str:
    kept = shlex.quote(heard)
    prompt = f"until grep --quiet '[$] $' {kept}; do sleep 0.1; done"
    return (
        f": >{kept}; {{ asked=0;"
        f" timeout {PROMPTED} sh -c {shlex.quote(prompt)} || asked=$?;"
        " echo exit; exit $asked; }"
        f" | TERM=dumb {ssh} -tt {host} | tee {kept}"
    )


def written(
    readme: str, section: str, words: dict[str, str], kind: str = BLOCK
) -> list[str]:
    text = Path(readme).read_text(encoding="utf-8")
    steps = text.split(f"\n## {section}\n")[1].split("\n## ")[0]
    known = "|".join(map(re.escape, words))
    commands = [
        re.sub(known, lambda it: words[it[0]], block.strip())
        for block in re.findall(kind, steps, re.DOTALL)
    ]
    if left := [it for it in commands if "<" in it or "\n" in it]:
        message = f"the README has words the test does not know: {left}"
        raise AssertionError(message)
    return commands


def at_the_pc(password: str, *lines: str) -> str:
    words = shlex.join(
        ["expect", "/etc/typed", password.encode().hex(), *lines]
    )
    return f"su --login owner --command {shlex.quote(words)} 2>&1"


def typed(client: QemuMachine, password: str, *lines: str) -> str:
    failed, told = client.execute(at_the_pc(password, *lines), timeout=None)
    said = re.sub(r"\x1b\[[0-9;?]*[A-Za-z]|\r", "", told)
    if failed:
        raise AssertionError(said)
    return said


def says_next(said: str, *wanted: str) -> None:
    commands = re.findall(r"^  (sudo .*|nh .*)$", said, re.MULTILINE)
    if list(dict.fromkeys(commands)) != list(wanted):
        message = f"the server says {commands}, not {wanted}: {said}"
        raise AssertionError(message)


def holds_its_part(found: str, host: str, *more: str) -> None:
    held = {re.sub(r"^/nix/store/\w{32}-", "", it) for it in found.split()}
    own = (
        f"etc-monad-hosts-{host}-host.nix",
        "etc-monad-people-alice-person.nix",
    )
    part = {*own, *(f"{name}.drv" for name in own), *more}
    if held != part:
        message = f"the server holds {sorted(held)}, not {sorted(part)}"
        raise AssertionError(message)
