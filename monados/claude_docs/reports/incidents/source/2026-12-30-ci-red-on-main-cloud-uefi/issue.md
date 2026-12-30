<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# nixos/test-driver: a command can read the driver's next line, and the test hangs

For the owner to open at `https://github.com/NixOS/nixpkgs/issues/new`: the title above, the text below.

## Describe the bug

`QemuMachine._execute` sends a command to the backdoor shell on `/dev/hvc0`, waits for a newline on its output, then
sends `echo ${PIPESTATUS[0]}`. The command has that same terminal as its standard input. One that closes its standard
output before it ends, and still reads, takes that line: bash waits for a command, the driver for its status, until
`globalTimeout`.

`ssh` does so on every run, for a moment: it gives its standard output to the session channel (`ssh.c`,
`stdfd_devnull(0, 1, 0)`), closes it at the end of file of the server, and reads its standard input until the channel
closes. `machine.succeed("ssh host true")` hangs by chance: 4 times of 6 between two NixOS machines with the server
busy, 0 of 36 with `ssh -n`.

It takes `succeed` or `fail` with no `timeout`: `timeout` itself keeps the pipe open until the command has ended.

## Steps to reproduce

```python
machine.succeed("exec >&-; read -r line || true")
```

It never returns. I ran this line through `_execute` on a pseudo-terminal, not in a whole NixOS test.

## Expected behaviour

A command reads nothing of the driver. `</dev/null` after the `bash -c` of `_shell_command` is enough: with it the
line above returns 0.

## Additional context

Beside #604564, where the shell dies: here it lives, and has lost a line.
`nixos/tests/nixos-rebuild-target-host.nix` got `ssh -n` in 2dd1c0843b47. Seen at
23bf3288d87fd6d46b0f2ef6e7050b770839f5d6, the same on master at d6788d86ed4ecba620b6d472b72503d8de429f7a: `_shell_command`
and `_execute` in `nixos/lib/test-driver/src/test_driver/machine/__init__.py`.
