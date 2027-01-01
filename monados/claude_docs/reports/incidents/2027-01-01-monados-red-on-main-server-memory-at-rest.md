<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Incident monadOS red on main, the memory of a server at rest, 2027-01-01

- Skill: /sre-indaga
- Commit: red on `1020fd8f` and five more; the cure is on `427d62cd`.
- Severity: SEV 2: `monadOS Gate` is red on `main` and holds the release; no system was hurt.

## Summary

- At rest a server takes 155 MiB more than plain NixOS, past 136. 31 are of `chronyd`, 27 of them for nothing.
- Every machine with an Internet had them; #538 let the benchmark see them.
- Cure: chrony reads the PEM file of NixOS alone, and holds 4 MiB. The limit stays.

## Impact

No commit from #538 on can be released.

## Way back

None needed.

## Timeline

UTC, from git and runs.

- 2027-01-01 00:31: last green, `ea049bcf`, job 164311009816: 122 MiB.
- 01:32: #538 merges, `78ef4434`.
- 01:56: first red, `e12fda13`, job 164338449841: 155.
- 03:45: the alert names this job in #531.

## Root cause

1. The 24 green runs from `d3f26e47` on say 118 to 122 MiB, the six red 153 to 156 (verified).
2. The benchmark, run here on each side: `chronyd` has 0.7 MiB of anonymous memory on `ea049bcf`, 31.3 on `1020fd8f`
   (reproduced).
3. For NTS, the authenticated time, it asks GnuTLS for the system's authorities, which reads p11-kit, then the PEM file
   (`lib/system/certs.c`); p11-kit keeps what it read (reproduced).
4. nixpkgs gives p11-kit three places (`trust_paths`), and NixOS fills them all with the same (`security/ca.nix`).
5. No name resolves in the benchmark, so NTS never began there, until #538 wrote the addresses in `networking.hosts`. The
   configuration of before it goes from 0.7 to 30.8 MiB with them alone, and holds 31.0 on the real Internet (reproduced).

- Trigger: #538. Cause: 3 and 4, hidden by 5.
- Refuted: a leak (flat over 21 tries with the PEM file alone, over three loads with p11-kit); the folder (`1192cc79`).
- The skill: `/implementa`, a row in "Escapes". No line is proposed: the checklist has it.

## Detection

The benchmark 24 minutes after the merge, the alert after 133; `clock` should have, before it.

## Fix

Drivers: 1, no memory that buys nothing (principles 10, 18); 2, no more authorities than today (16); 3, a documented way (8).

| Option | 1 | 2 | 3 | Loses on |
| --- | --- | --- | --- | --- |
| Status quo with a higher limit, or #538 reverted | 31 MiB | as today | – | 1 |
| **A: `nosystemcert`, `ntstrustedcerts` with the PEM file** | 4 (trial) | the same or fewer | chrony's manual | – |
| B: `NIX_SSL_CERT_FILE` in the unit | 4 (trial) | the same | a patch of nixpkgs | 3 |
| C: the operators' authorities alone | not tried | fewest | yes | ADR 0207: they may change |
| D: one place for p11-kit, upstream | a copy stays | as today | yes | 1 |

- The case for B: one line, which `clock` would hold too. NixOS has no option for either.
- On 2: GnuTLS asks p11-kit only for an authority the file lacks (`lib/x509/verify-high.c`).
- Replayed: each red run less 27 MiB is 126 to 129, an estimate.
- Door: two-way. Confirmation: the tests below, then the benchmark.

| Risk | Proof |
| --- | --- |
| The clock far off | in 2001 and 2104 all four authenticate; with the dates looked at, none (trial) |
| An operator moves to an authority the file lacks | TimeNL out, three go on; Let's Encrypt out, two: only the journal says it. Three out, the clock is not followed (trial): a server's greeting says it within nine hours, a workstation never. As before |

Actions:

1. `modules/network/time.nix`: A, for every role.
2. The tests below.
3. Apart: the benchmark with `nix-leftovers` and an Internet that answers.

To decide: A or B; the limit; 3. Decided by the manager session, on the user's delegation: A; it stays; 3 apart.

## Regression test

- `testFollowsTwoServersThatProveWhoTheyAreWhateverTheDate`, in `test:unit`: red without either line (scratch copies).
- `clock`, on the pull request: once mended, `chronyd` holds at most 16 MiB: in a machine, green at 3,
  red at 30 without the cure.

## Lessons

- Badly: a limit set where no name resolves.

## Independent critique

- Level: full, because the cure is in `modules/network/`; one critic, by the manager session, on the user's delegation.
- Critic: `.claude/agents/critic.md`.
- Count: 6 findings: 6 accepted, 0 rejected, 0 to decide; 0 withdrawn. No rebuttal: none blocking, none rejected. Cost: 156329 tokens, 5 minutes.

### Brief

Find what is wrong. Each finding with evidence anyone can rerun. Is the cause named here the root cause, or a symptom? And for the diff, the fidelity of its docs: read the doc of each path first, write what it says the change does, then find where the code does otherwise.

The work, in the git worktree <repo>/monados (work from there; change nothing in it): the draft of a postmortem, `claude_docs/reports/incidents/2027-01-01-monados-red-on-main-server-memory-at-rest.md` (its "Independent critique" is PENDING: it is yours; the word PIECE stands where the result of a one-minute virtual machine, still in a queue, will go), and the cure it proposes, already in the worktree and not committed: `git diff` shows it, with the docs. They ship as one pull request.

What was asked: why the job "Benchmark (server)" of the workflow monadOS is red on `main` ("at rest 153 MiB more than plain NixOS are in use, and 120 more on a machine with 32 GiB: past 256"); which merge brought it, by evidence and never by guess; what the memory buys and whether it can go; the limit of the benchmark is not to be widened. Also: all four time operators must still authenticate when the clock is far off, as #538 wants, and it must be said what happens when one of them moves to an authority that the PEM file of NixOS lacks, and who is told. The manager session, which stands in for the user, has approved `nosystemcert` and `ntstrustedcerts` with the PEM file, for every role, and has put `nix-leftovers` and a false Internet in the benchmark out of this work.

Read first, whole: `CLAUDE.md`, then the draft and the diff. The bar: `claude_docs/principles.md`; `claude_docs/sources.md`; `claude_docs/critique.md` ("The level of a run", "The verdicts"); "Limits", "Reports" and "An argued choice" of `claude_docs/README.md`; the whole of `.claude/skills/revisiona/checklist.md`, with its "Scale of gravity"; "Role and bar", "Phase 4" and "Report" of `.claude/skills/sre-indaga/SKILL.md`. Then the code: `modules/network/{time,tests}.nix`, `modules/network/vm-test/{clock.nix,clock.py,internet.nix}`, `modules/network/benchmark/machines.nix`, `roles/benchmark/{machines.nix,measures.py}`, `modules/boot/vm-test/wide.nix`; ADR 0207; for the fidelity of the docs `claude_docs/code/modules/network/time.md` and "At rest" of `claude_docs/code/roles/server.md`.

The evidence, in <scratch> (call it T):
- `T/runs/`: `older.tsv` and `server-jobs.tsv`, the jobs of the benchmark; `art-<commit>/`, the samples of each run; `<commit>*.log`, the logs of the red jobs and of the last green one.
- `T/vm-ea049bcf/log` and `T/vm-1020fd8f/log`: the benchmark run here on the two commits with a list of who holds the memory (lines with `@@@`, and the sections `==pss`, `==meminfo` after them).
- `T/chrony-src`, `T/gnutls-src`: the pinned sources; the patch of nixpkgs is in `/nix/store/7xckwygydd441bm4sqg2m5s8rxhsj0zy-source/pkgs/by-name/gn/gnutls/`.
- `T/trust.c`, `T/trust`, `T/like.sh`: what GnuTLS alone holds, as `env -u NIX_SSL_CERT_FILE T=<T> unshare -r -m bash <T>/like.sh <T>/trust system` (or `pkcs11:`, or the path of the PEM file in place of `system`).
- `T/asnixos.sh`, `T/chrony2.sh`: the real chronyd in a namespace with the `/etc/ssl` and `/etc/pki` of the server; `T/ch2/<name>/log` and `T/ch2/<name>/lib` hold what each trial said (`n-*` with no answer, `r-*` on the real Internet, `m-*` with authorities taken out, `g-*` with another date, `long-after.txt` the long one), and `T/ch2/*.conf` their configurations. `T/ch2/<name>` must not exist before a run: choose new names, starting with `critic-`.
- `T/u-*.log`: the unit test on the cure and with each line taken out.
- `T/mini/piece.nix`: the virtual machine still to run.

Limits: write nothing in the worktree; run git only inside it. A trial starts as `systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 60 <command>`, one at a time; set `XDG_CACHE_HOME` to a folder under T for any nix command; no virtual machine, no long test, no `task check` or `test:unit`. At most one trial that reaches the real time servers. Nothing that reads or writes ~/.ssh, ~/.config, ~/.cache/nix, the agent or the keyring. No WebFetch, no raised privilege; the forge only to read, with `gh` at $HOME/.local/share/mise/installs/gh/2.108.0/gh_2.108.0_linux_amd64/bin/gh; delete no file you did not make.

Your reply holds 400 words at most: drop the minor findings first, never a blocking or important one.

### Reply

- Given: the uncommitted diff with its docs, the draft postmortem and the evidence folder T. Not given: a benchmark run with the cure. PIECE has since run: cured 3 MiB, uncured 30.
- Tools: Read, Bash, WebSearch, SubagentHandback.

No blocking finding. `chronyd` is the cause, not a symptom; finding 2 goes one why deeper.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | The draft never says who is told once three operators are out, though asked: a server's greeting, within about nine hours, and nobody on a workstation. `time.md` says "told only by the journal; the others go on", false at three. | important | Draft, Risks; `health.md:20,29`; `roles/base.nix:14`; `T/ch2/m-three/log`: "not enough selectable sources" | verified | A line naming who is told at three, per role |
| 2 | The whys stop at "three copies", with no source: nixpkgs' `trust_paths` lists `trust-source` and two names of one PEM file. p11-kit is missing from Sources, and "fix upstream", which the skill requires, from the options. | important | `pkgs/by-name/p1/p11-kit/package.nix`, `trust_paths`; `security/ca.nix:106-115` | verified | An upstream option weighed in the draft |
| 3 | `time.md` drops "13 MiB, not 49", the only measure behind `enableMemoryLocking = false`, leaving only its drawback (principle 18). | minor | `git diff`, `time.md` | verified | The measure kept elsewhere |
| 4 | `time.md` gives "39 and not 11" and "31, 4" without saying the first pair is resident memory, the second anonymous. | minor | My runs: Rss 38.2 and 10.6, Pss_Anon 31.3 and 4.2 | reproduced | Units in the text |
| 5 | Detection says 24 minutes, but the alert naming this job came at 03:45, 133 minutes after the merge. | minor | Timeline; #531 | verified | An earlier alert naming it |
| 6 | The report holds 868 words without its critique; the limit is 800. | minor | `sed` and `wc -w` | verified | A raised budget |

Three minor findings dropped.

- Runner-up, B: the draft rejects it because it "fails in silence", yet the new `holds_little` would catch that in `clock`. What remains against it is its reliance on a nixpkgs patch.
- Right as it is:
  - Trigger: the configuration from before #538, with no answer from the network, holds 0.7 MiB without the hosts and 30.8 with them. Only #538 touched `networking.hosts` before the first red.
  - Cure: 4.2 MiB with no answer; 4.1 on the real Internet, with a source selected.
  - Leak: the draft's 18 tries ran without p11-kit, but three load cycles with it stay flat too (18.7 MiB).
  - Authorities: the PEM file's 118 plain certificates are those for servers; the cure never asks p11-kit.
  - Far clock: `g-2001` and `g-2105` each hold cookies from all four operators.
  - Figures: the 24 green and six red medians match the artifacts; the replay's 126 to 129 follows.
  - Tests: the unit test is red without either line.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: said in Risks and in `time.md` | `health.md`, its table and "The clock"; `roles/workstation.nix` leaves it off | held: `.claude/skills/revisiona/checklist.md`, "what would tell the owner" |
| 2 | Accepted: step 4, option D and the source | `trust_paths` read in the pinned nixpkgs | held: `.claude/skills/sre-indaga/SKILL.md`, "fix upstream" |
| 3 | Accepted: the measure is back | `80e36260`, where it came from | – |
| 4 | Accepted: both are named | `n-now` and `n-own-file`, rerun | – |
| 5 | Accepted | the comment of #531 | – |
| 6 | Accepted: cut | `wc -w` | – |

- The configuration of before #538 with the addresses alone: rerun, 0.7 and 30.8.

## Sources

- Runs, artifacts `server-run-1` and #531, by `gh` 2.108.0, 2027-01-01.
- At the pinned nixpkgs, `0a961f2`: chrony 4.9, GnuTLS 3.8.14 with its patch, p11-kit 0.26.5, `security/ca.nix`.
- Trials: the benchmark; `chronyd` in a namespace with the `/etc/ssl` of the server.
- By mistake two evaluations left 24 KiB in the user's cache of Nix.
- Not verified: the benchmark with the cure.
