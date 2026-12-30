<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Quality audit of disks, boot, installer, network and ssh, 2026-12-30

- Skill: /qa-analizza
- Commit read: `5fa58570`; trials again on `c897ed62`; CI since 2026-12-25. Baseline: `2026-12-25-all.md`.

## Summary

The new code is well tested: 551 of 611 seeded faults caught. `Test` is slower: 510 s, against 348. Worth the most:
the defects, then the proposals.

Found here, mended in `monados-disco-buono`:

- **The installer may keep the wrong disk.** With three disks or more, one that went on with a spare reads `AA`; one
  that dropped, then started alone, counts more events, and `Newest` (`installer/program/internal/mirror/mirror.go`) is
  "sure" of it. Reproduced with md; wrong in 1376 of 23265 random stories where it was sure, never with two disks.
- **`test-disks-greeting` never runs**. It passes, and catches 4 faults of 4.

## The suite

- Small and medium, 97%: 675 Go tests, 431 Nix, 321 Python. `Test`; 220 s on the PC.
- Large, 3%: 41 in virtual machines. monadOS, 9 hours of jobs.

## Measures

- Go: 506 of 558 faults caught. Installer 189 of 205 (baseline 349 of 507), `monad-disks` 210 of 228 (89 of 97), boot
  107 of 125.
- Nix, Bash, GRUB: 45 of 53; Bash was 0 of 8.
- The 60 survivors: `source/2026-12-30-disks-boot-installer-network-ssh/survivors.csv`.
- `Test`, 40 green runs: median 510 s, 90th percentile 651. Slowest: `test-seal`, 215 to 315 s, 27 to 39 on 2026-12-25.
- Flaky, 693 runs: seven jobs red and green on one commit; `disks-mute` 3 of 27.
- Only `restarts_test.go:110` of `monad-boot` polls the true clock. Coverage: not measured.

## Traceability

By their names, each must has a test, but:

- Servers: S9, S18, part of S19, "Wide" of H19 (`monados-server-largo`); H20; H13 with the first disk away (proposal
  1); H10, whose test never ran.
- Secure Boot: R4, no card tried; R7; R9, graphics and hibernation.
- Fixes: 38 of 39 change a test; not `74b01bc1`, a benchmark.

The baseline's proposals are all in; 5 missed its measure, under 220 s.

## Scorecard

Level, then the baseline's:

1. Strategy 3, 3.
2. Critical paths 3, 2: accounts, gates tested.
3. Effectiveness 3, 2: 90% caught; one test never ran.
4. Flakiness 2, 2: by hand.
5. Speed 2, 2: slower.
6. Hermeticity 3, 2: schemas pinned.
7. Data 3, 3.
8. Contracts 3, 2: one `questions.json`.
9. Regression 4, 2: 38 of 39, against 6 of 9.
10. Techniques 3, 1: random stories.

## Proposals

### 1. Three tests for faults that pass

Serves Resilient, Private; costs Fast, under a second. 55 lines, two-way, effort S.

- The repair with the first disk away: `break` for `continue` at `repair.go:259` leaves the other with no boot, unseen:
  `installer-repair` takes away the last disk.
- The `Resolve` of resolved, whole: names to Quad9 over TLS (the user decided).
- The seal: each file on the disk before its rename (`seal.sh:195`, `:242`; found by `monados-file-lunghi`).
- Before: 0 of 7 faults red; after: 7 (`trials.patch`).
- Runner-up, virtual machines: prove the start, minutes later.
- `/implementa claude_docs/reports/quality/2026-12-30-disks-boot-installer-network-ssh.md 1`

### 2. The Go tests out of each virtual machine job

Serves Fast, Optimized; costs Minimal. 25 lines, two-way, effort S.

- `doCheck = false` in the three programs; `test-*` packages with it on, in `BUILDS`.
- Before: 29 jobs of run 52653970152 build them again, 1370 s, about 80% tests. Expected: up to 1100 s less; `Test`
  the same.
- Runner-up, `go test` alone: `Test` 45 s faster, but no sandbox, pinned Git or `CGO_ENABLED=0`.
- No test lost: with `checkFlags = [ "-v" ]`, the names in the log of each package are the same before and after.
- Risk: a `test-*` that nobody runs; `monados-disco-buono` adds its check.
- `/implementa claude_docs/reports/quality/2026-12-30-disks-boot-installer-network-ssh.md 2`

## Next

- `test-seal`: where its time goes.
- `stories` of `internal/halves`: 2000 for 20000 takes 27 s, not 49.
- `go test` in `scripts/test/unit` takes the machine's Git and network.
- No test updates over the data of an older release.
- `monados-ci`: 90 s of `Test` pass outside its parts; `scripts/ci/cache-key` has no test.

## Already the best

- `stories_test.go`, a judge blind to the rule; `mirror.sh`, ssh: each fault caught.

## To decide

The manager session answered for the user:

- Both proposals? Yes, 1 first; its third test came after the critique.
- No matrices, for 800 words? Yes.
- The escape of `test-disks-greeting`? A row by `monados-disco-buono`.
- A case in `claude_docs/evals/`, a matrix without a real option? Recommended: yes. Waiting for the user.

## Independent critique

- Level: normal, because an audit with a focus.
- Critic: `.claude/agents/critic.md`.
- Count: 9 findings: 9 accepted, 0 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 141896 tokens,
  7 minutes.

### Brief

Word for word, with the paths of the PC as `<repo>`, `<scratch>` and `<mise>`:

```text
You are given the draft of the proposals of a test-suite audit of the monadOS project, with the measures and the traceability it rests on. Find what is wrong. Each finding with evidence anyone can rerun.

Repository (read only, change nothing in it): <repo> , at commit c897ed62. The project is in its folder `monados/`.

The work, whole:
- <scratch>/critic/draft.md : measures, traceability, weights, the proposals with their matrices.
- <scratch>/critic/trials.patch : the tests that proposal 2 describes, as a diff on c897ed62.

What was asked of the audit, by the user through a coordinating session (translated from Italian): "The bugs and the tests. Since 25 December tens of thousands of lines entered main: look for the real defects (by reading and trying, not by feel) and for the holes of the tests with faults seeded on purpose; then the tests that are useless, double, slow or that depend on the clock, to remove or to move to the lowest level that sees them. [...] The bar is one: 'Design Characteristics' of README.md (the README at the root of the repository) and the 18 principles of claude_docs/principles.md. Each proposal names the characteristic it serves, the one it costs, the measure before and the one expected: without a measure it is not a proposal. [...] Do not propose again what already entered or was refused, unless the context changed. At most five proposals, in order of value, each with the exact command that brings it into the code and under 1000 lines."
Two defects found in the audit are already being mended by another session, so they are not among the proposals, on purpose: a wrong choice of the newest disk in `installer/program/internal/mirror`, and the package `test-disks-greeting` that nothing runs.

The bar. Read first, whole, in this order (paths under monados/):
1. CLAUDE.md
2. claude_docs/principles.md
3. .claude/skills/revisiona/checklist.md
4. claude_docs/code/tests.md
5. the ADRs in force of the tests and of the unit run, in claude_docs/decisions/: 0042, 0050, 0106, 0114, 0149 (the register is claude_docs/decisions/README.md)
6. "An argued choice" of claude_docs/README.md, which says what the argument of each proposal must hold
Then the code each proposal names: scripts/test/unit, ../tools/checks/scripts/go/test, the three `default.nix` of modules/disks/program, modules/boot/program and installer/program, modules/disks/program/cmd/monad-disks/main.go, installer/program/internal/installation/repair.go, modules/network/dns.nix, modules/network/benchmark/, scripts/test/{slice,host,iso}. The pinned nixpkgs is at /nix/store/5q9z4gxizaxcifgzyvg7nzccqi2chxm5-source (pkgs/build-support/go/module.nix).

Questions: does each proposal do what was asked, no less and no more? Does the evidence hold when you run it again? Is an option missing from a matrix, or a mark in it wrong? What does each proposal break, lose or hide that the draft does not say? Is the traceability claim true where you sample it? Are the claims "no level sees it" true?

Limits: read only. Change no file of the repository. A short trial goes in a new folder of your own under <scratch>/critic , kept under 50 MB; never /tmp nor /run/user. No `task check`, no `task verify`, no `task test:*`, no virtual machine, nothing longer than two minutes. Any trial that may not end starts with this cap: `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 nice timeout 120 <command>`, one at a time: this PC is loaded by other sessions. Go is at <mise>/installs/go/1.27.5/bin ; for a trial set GOFLAGS=-buildvcs=false GOWORK=off GOTOOLCHAIN=local GOENV=off, with GOCACHE and TMPDIR in your folder. Do not push, commit, or write to GitHub; `gh` only reads. No WebFetch. Do not put the names of people or local paths in your reply: write <repo> and <scratch>.

Reply in the shape your definition gives, in English, at most 400 words (a blocking or important finding is never dropped).
```

### Reply

```markdown
Given: the draft, `trials.patch`, the repository at `c897ed62`, the bar and read-only `gh`. Not given: the list of seeded faults, the simulation, and any verdict by the author. This reply runs past 400 words, because no important finding was dropped.

Tools: Read, Bash, WebSearch (not used), SubagentHandback.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | "No level sees it" is false for `secludes`: `disks-halves` types `erase` only if `keep` runs in a mount namespace other than PID 1's. The harm proposal 2 names, `keep` in the host's namespace, is therefore already red, so its case and option A's 0 for faults are overstated. | important | `modules/disks/vm-test/server.py:1434-1445`, required by `machine.succeed` at `:1460-1465`; `disks-halves` passed in run 52653970152 | verified by reading; no VM run | `disks-halves` green with `secludes` returning nil |
| 2 | No proposal carries the exact command that brings it into the code, which the user required. | important | `grep -n '/implementa\|/consegna\|/progetta' draft.md` prints nothing | verified | the commands in the draft |
| 3 | Proposal 3 rests on a false claim and gives no measure before or expected: the logs of CI already date each end. In one run the hosts took about 330, 394 and 230 s of a 1200 s limit, the ISO about 1280 of 3600, so no margin is near. The matrix omits reading these timestamps. | important | run 52653970152: jobs `VM (hosts)` (`test-host.drv` 01:31:22, `passed` 01:36:52, 01:43:26, 01:47:17) and `ISO` (driver built 01:49:51, end 02:11:11); `core/vm-test/machines.nix:48`, `installer/vm-test/machines.nix:43` | verified | a run whose log lacks these lines |
| 4 | Proposal 1 loses more than the Go version, and does not say so. The package build tests in Nix's sandbox, with pinned Git and, for `installer` and `monad-guard`, `CGO_ENABLED=0`. `go test` uses the Git of the machine and, here, `CGO_ENABLED=1`, and `unit` gives it no dead proxies. `nativeCheckInputs = [ gitMinimal ]` is also left dead. | important | `installer/program/default.nix:23-24`, `modules/boot/program/default.nix`; `scripts/test/unit:360` gives `OFFLINE` to Python only. With a false `git` first in PATH, `TestTheStepsOfTheTieMakeTheCopyAWholeClone` fails at `tie_test.go:30` | reproduced (Git, cgo on this PC); verified (proxies) | `go test` run with pinned Git, cgo off and no network |
| 5 | Proposal 1's matrix marks B 3 for faults, equal to A, though the draft admits a lost class, and 3 for determinism, above A, despite finding 4. It also omits a real option: the tests in one separate Nix derivation, built only by `test:unit`, which spares the VM jobs and keeps the pinned environment. | important | draft, matrix 1 and "Against B". With 2 in both cells B totals 230: it still beats A, C and D, but not shown against the missing option | verified (marks); inferred (option) | that option measured and losing |
| 6 | The DNS test reads one picked field, which the checklist forbids: a dropped `Domains = [ "~." ]` or changed Quad9 servers would pass it, though its name promises "every name". | important | `trials.patch`, `tests.nix` hunk; checklist "Tests", "compares it whole"; `modules/network/dns.nix:14-21` | verified for this test; other levels not tried | another test red on those faults |
| 7 | Proposal 2's counts do not agree: 8 surviving `secludes` faults, "7 of 7" red, then "9 seeded faults" (1+7+1). One survivor is unexplained. | minor | draft, Measures and proposal 2 | verified | the list of faults |
| 8 | The patch changes shipped code beyond the split: `os.Executable()` becomes a raw `/proc/self/exe` read, which loses the trimming of ` (deleted)`. | minor | `trials.patch`, `main.go` hunk; Go 1.27.5 `os/executable_procfs.go` | verified | the draft naming it |
| 9 | Traceability omits Secure Boot R4, a must: the baseline says "no card is tried", and I found no option ROM in the installer or boot tests. | minor | `reports/quality/2026-12-25-all.md:106`; `git grep -i 'option rom\|romfile' -- installer modules/boot` | inferred from that search | the test that starts a card |

One minor finding dropped: the 2000-story measure feeds no proposal.

- Runner-up: for proposal 1, the separate derivation of finding 5. For proposal 2, ship the repair test and a whole DNS test now, and `secludes` only for the faults that `disks-halves` misses.
- Right as it is:
  - The 13 matrix totals add up.
  - `Test`: I read 399 to 765 s, median about 515, over the last 40 green runs.
  - The seconds of `test-seal` and of the three builds match the three runs, within 1 s.
  - The red of `boot-parts` in run 52602052076 was a Go test in the `monad-guard` build.
  - 74b01bc1 changes no test; the other 11 fixes I listed each touch a test path.
  - The patch applies. The repair and `keep` tests pass, and the repair test alone turns red with `break`.
  - The network benchmark's resolver does speak TLS, on port 853.
  - Not checked: the 606 Go faults, the Nix faults, the simulation, the 29 jobs and the PC timings.
```

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: the test of `secludes` leaves proposal 1, and "Measures" no longer counts it as unseen | `modules/disks/vm-test/server.py:1438` compares the namespace of `keep` with that of PID 1 | `held:` `claude_docs/critique.md`, a survivor that a check sees |
| 2 | Accepted: the command under each proposal | the draft had none | `work:` the request of this run |
| 3 | Accepted: the proposal on the seconds of the hosts and the ISO is dropped | the log of `VM (hosts)`, run 52653970152: 330, 394 and 231 s of 1200 | `work:` the logs of CI date each line |
| 4 | Accepted: `go test` alone is now the runner-up of proposal 2, with these losses | `installer/program/default.nix:23`; `OFFLINE` only for Python in `scripts/test/unit` | `work:` what the build of a Go package adds |
| 5 | Accepted: the option of the critic, `test-*` packages, is the one proposed. Compile and tests timed apart: 8 and 48 s, 6 and 35, 10 and 20; `Test` simulated at 372 s for its parts, 370 today, 324 with `go test` alone | three builds with the phases timed; the seconds of three runs | `held:` `claude_docs/README.md`, "Options", held before: "To decide" |
| 6 | Accepted: `testSendsEveryNameToQuad9OverTls` compares `Resolve` whole | green today; red with TLS only when offered, no `~.`, another server, LLMNR | `held:` `.claude/skills/revisiona/checklist.md`, "compares it whole" |
| 7 | Accepted: seven faults of `secludes` survive, not eight | `survivors.csv` | |
| 8 | Accepted: that change of the program is gone with 1 | `trials.patch` | |
| 9 | Accepted: R4 is in "Traceability" | `romfile=` only empties the ROM of a card, in `installer/vm-test` | |

### Rebuttal

None: no finding is blocking, none is rejected.

## Sources

Read on 2026-12-30:

- The repo; GitHub Actions, by `gh api`.
- Go 1.27.5; nixpkgs `23bf3288`; nix-unit 2.35.1.
- "Software Engineering at Google", chapters 11, 12, 14, `abseil/abseil.github.io@e9e24835`.
- Not verified: what the virtual machines catch; times on the PC, loaded.
