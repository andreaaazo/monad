<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The time of a machine that was stopped

What the clock does when it loses time while chronyd runs. At a start: `claude_docs/code/modules/network/time.md`.

## What happens

- A host that stops a virtual machine leaves its clock behind by exactly the stop (trial: QEMU's `stop` and `cont`, 10 and 20 s).
  Nothing in it notices: `chronyd` runs on, and the kernel still calls the clock confirmed.
- **At first chrony corrects nothing.** The new answers disagree with the old ones by more than `maxjitter`, 1 s, so it refuses
  every server until each has answered about six times more (trial; once more than eight).
- It asks each server again after 1 to 17 minutes, then, from the first answer that is far off, each 64 seconds
  (`ntp_core.c`, `get_poll_adj`; trial, at a faster pace). So 6 to 30 minutes, an estimate: nobody waited them.
- Then the role decides, by `monad.network.hosted` (ADR 0269):

  | Role | `makestep` | An hour behind |
  | --- | --- | --- |
  | `cloud` | `4 -1` | right in one step |
  | `server`, `workstation` | `0.1 3`, nixpkgs' default | a twelfth of the time that passes: half a day, unconfirmed meanwhile |

- A clock moved by hand, as by `date`, is seen at once: chrony forgets the old answers, and the clock is unconfirmed.

## Who moves it

- By a trial with four false operators and no limit of steps: one that lies moves nothing, also with the other three cut; two
  against two move nothing; two with the others cut, or three, move it. So at a start, on every role.
- To pass for two: their keys, old ones too while the dates of certificates are not looked at (`time.md`), or one authority for
  both, as Let's Encrypt is for Netnod and PTB.
- **A network that only delays, with no key**, holds the answers, then the questions: the clock goes up to 1.8 s off, and the next
  correction is about 3 s (trial). Under the 4 of `cloud`, so it slews.

## Tests

- `clock`: two machines past their three first corrections, `server` and `cloud`. The false Internet goes 3 seconds ahead, as much
  as a delay forges: `cloud` slews. It goes an hour ahead with one operator alone, asked for a minute: nothing moves. The others
  come back: `cloud` steps, `server` slews. Then `date` puts `cloud` back an hour: it steps.
- The Internet that goes ahead stands for the stop: an hour of stop was not tried. It asks in bursts, so it does not measure the
  minutes above.

## Open points

- NTS and the names went on an hour behind (trial), with certificates of 80 years: one issued within the lost hour is not tried.
- A PC that sleeps, whose kernel reads the time of its board when it wakes: not tried.
