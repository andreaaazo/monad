<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# An output that nobody reads any more

`sudo monad-disks keep … 2>&1 | tee log`, then Ctrl+C or a lost session: `tee` ends, and the next line that Go writes on
its output or its errors would kill the program by SIGPIPE, between two steps that nothing may cut (`keep.md`, `stick.md`,
`close.md`). `program/cmd/monad-disks/pipe.go`.

## How it works

- For each command that changes something, `main` asks for the signal by `signal.Notify`: the write fails instead
  (`epipecheck`, `os/file_unix.go`, Go 1.27.5). What it says is lost, and it goes on to its end. Ctrl+C and the end of the
  session still stop what they may stop.
- Only `main` asks: in `change`, which the tests run in a bubble of `synctest`, the signal of another test ends them all
  (trial).
- Never by `signal.Ignore`: each program it starts would ignore it too (trial). Never by `signal.NotifyContext`: a command
  that closes its input early raises it as well, and would stop the whole change (trial).
- It ends with the code of what it did: a write that fails for another reason, as a full disk, still gives 70.
- `status`, `missing-from`, `lets-update`, `--help` and a wrong word change nothing, and keep the signal:
  `status | head -1` ends at once, with nothing on the screen.

## Tests

- `pipe_test.go` runs the program again with both outputs in a pipe whose reader is gone: every step is taken, a program
  that it starts still dies of the signal, a command that reads ends by it, and a full disk is still a fault.

## Open points

- A session with no terminal says only by its pipe that it ended: there a `join` goes on to its end (inferred).
- Not tried: through `sudo`.
