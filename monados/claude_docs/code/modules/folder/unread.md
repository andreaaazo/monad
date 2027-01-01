<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# A put-out that nobody reads any more

`sudo monad-folder put-out <name> | tee log`, then Ctrl+C: `tee` ends, and the next line would kill the program by SIGPIPE with no word, the
device out and a server that may still let it in. `cmd/monad-folder/putout.go`, `agree.go`.

## How it works

- It asks for the signal by `signal.Notify`, so a write fails instead. Why never `signal.Ignore` nor a context of the signal:
  `claude_docs/code/modules/disks/pipe.md`. The same rule, in lines of its own: the two programs share no package (ADR 0170).
- **A question that nobody reads is a stop**: no tree is approved, no secret opened and no server updated after it. One that something holds
  (`goes.md`) stays in, as the day is asked first.
- **What was not read is not approved**, where nothing is asked either (`sees`): with a day since which nothing changed, or the lock alone, it
  says so and goes on. After `never` with nothing that the device wrote it has nothing to say, and goes on. Why nothing can be made of the
  tree comes before that stop, when there is no list to read: of a list only the question comes again.
- What was lost comes again on the errors, before what is left to do, a question by its last line, and it exits 1. With `2>&1 | tee` that goes
  the same way: only `PIPESTATUS` tells.
- It still tells the other devices that one is out, and gives them the secrets closed by then.

## While the servers are updated

- `updates` runs by `systemd-run --pty`, which has the output: with its reader gone it dies of the next byte, and its unit gets SIGHUP (trial).
  So each step there comes after a line that stops it, and the put-out ends by 1, naming the servers as not updated.
- What it printed does not come again, as that a server takes no more files (`servers.md`). A second run shuts each one that has not its version
  yet and says so, asks each other whether it stays, and says again how the versions of before go.

## Tests

- `unread_test.go`: the program again, in a pipe whose reader leaves at each of ten places; each says what is left, and whether the tree was
  approved.
