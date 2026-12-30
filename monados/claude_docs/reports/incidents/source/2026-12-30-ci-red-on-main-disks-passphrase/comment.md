<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The comment for #487

The cause is found: the test types too early. It is not Plymouth, nor the update before it.

- In the red start Linux says `i8042: No controller found`: it refused the PS/2 keyboard, so none of the 22 passphrases
  that followed reached the machine. When its driver loads, Linux gives up on a keyboard that still has a byte after
  the 16 it reads, and does not try again.
- The test types the passphrase from the power on, every five seconds, without waiting for the question. A key
  that comes while the driver reads a full queue is one too many.
- On the machine of the test, with keys pressed all the while, two starts of three lost the keyboard and never opened.
  With one attempt at most, none of 300 loads of the driver lost it, on a smaller machine.
- Not proved: where the extra bytes of the red run came from; what a real PC does when someone types many keys on a PS/2
  keyboard before the question.

The cure waits for the question before the first attempt, and leaves the attempts as they are. A unit test holds it. It
is ready, and waits for a yes. Until then this can come back: look for `i8042: No controller found` in the log.
