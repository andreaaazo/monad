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
- **With a line lost it asks nothing.** `systemd-ask-password` writes on the terminal itself, so `Type erase to go on:`
  would stand there alone, with no disk named (trial). Each output but the terminal of `look` goes through `heard`, which
  remembers that a write failed; `ask` writes its own line, then refuses (65): nothing is erased, no key closes. So it
  holds for a passphrase and for `look --write` too.
- Left is an instant: a reader that goes once the line of the question is written. The warnings were written before it.
- It ends with the code of what it did: a write that fails for another reason, as a full disk, still gives 70.
  After `| tee`, `$?` is that of `tee`: `PIPESTATUS` or `set -o pipefail` shows it.
- `status`, `missing-from`, `lets-update`, `--help` and a wrong word change nothing, and keep the signal:
  `status | head -1` ends at once, with nothing on the screen.
- The package wraps it in a shell that ends in `exec`, so the program itself gets the signal. Built, with no reader, `status`
  dies of it, and `record-scrub` takes its three steps, leaves its record and exits 0 (trial).

## Tests

- `pipe_test.go` runs the program again with both outputs in a pipe whose reader is gone: every step is taken, a program
  that it starts still dies of the signal, a command that reads ends by it, and a full disk is still a fault.
- The questions: none once a line was lost, by each way to say one, also when a reader comes back; `keep`, `stick` and the
  older keys then change nothing.

## Open points

- A session with no terminal says only by its pipe that it ended: there a `join` goes on to its end (inferred).
- Not tried: through `sudo`.
