<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# What the owner chooses

Two devices changed the same lines apart: each keeps its own, both go on, and the owner gets one question, which one command answers
(ADR 0234). What is joined with no question: `joining.md`.

| Package | What it holds |
| --- | --- |
| `internal/look/choice.go` | the question of two versions, and what an answer does |
| `internal/question/` | the question and the answer, as files of the state; how a terminal asks |
| `cmd/monad-folder/choose.go` | `monad-folder choose` |

## How it goes

- The look writes `question.json`, one at a time, and a notice of kind `conflict`. The terminal shows where the two differ, who wrote each and
  when. Each of the two PCs asks: an answer on one is enough.
- **The command signs nothing.** The agent has the key only during a look, so the command leaves `answer.json`, the path unit starts a look,
  and that one does it.
- **The look says what came of it**, in `outcome.json`, and the command prints that alone: done, with the line that shows the version that gave
  way; it cannot come; or it changed meanwhile. Two minutes, or Ctrl+C, and it goes on without who waits.
- A look that does not come to the others, as a file is being written or the folder is on another branch, leaves the question, its line and
  the answer as they are.
- **An answer is to its question alone.** Its name is made of the difference that it shows, which is all that the answer changes. What else
  either side writes meanwhile makes no other question of it.
- An answer is a join, signed here, with the lines of one side: it travels as any change, and the other PC stops asking. What else each side
  did stays.
- Two answers at once, each the other way, are a clash again: the next answer ends it.
- The answer is taken away before the look does it. A cut in between asks again.
- It asks as the person, with no root: whoever types as them may write in the folder too.
- **A name that is a file on one side and a folder on the other is one question**, by that name (`places.go`): Git makes up another for the file,
  `x~<change>` (`unique_path` of `merge-ort.c`), which goes. The side that stays has the whole place, and no rule of `joining.md` decides it. Once
  both answered, each the other way, Git alone would take the file with no question: `twice` reads what each of them chose first.
- In a history made again without a device (`joining.md`) each answer holds as it was given. Where that device alone had put one in the place of the
  other, **what was there first has its place again**: a `devices/<name>.json` is where each device reads it. What an honest one wrote in the other form
  since stays beside it, as `x~as-a-file` or `x~as-a-folder`, or the next such name that no change ever had, and each terminal says so while both are
  there.
- A file comes over a folder that holds folders alone. One with the link of a build in it stays as it is, and the line names the link.
- What another device wrote is shown with no letter that moves the cursor, and a file that it named is quoted in a line to type.
- The same lines, written while a version comes in, are no question yet: the version goes back, and a line says so.

## What gives way

- A version that a change holds is there by that change. An edit that no change holds goes in `refs/monad/aside` first, which a notice names.
- A version with which a machine does not evaluate does not come: the look says why, and asks again.

## What it does not ask

- Two devices that put each other out: the notice says to put out the one that is not the owner's (`put-out.md`), also when it is out already:
  the command lets go of what it gave last. Once on each PC that asks. In a circle of more that ends it only for one that is still in.
- A question of a kind that the program does not know: another version wrote it.
