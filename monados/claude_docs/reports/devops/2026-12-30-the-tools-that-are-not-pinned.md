<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# DevOps audit of the tools that are not pinned, 2026-12-30

- Skill: /devops-analizza
- Commit read: `d772c9ad`, again at `12066d59`.
- Tools, trials, matrices, sources: `source/2026-12-30-the-tools-that-are-not-pinned/measures.md`.

## Summary

The scripts hold on Ubuntu 26.04 and Debian 12. What does not: the Python tests take curl, git and nine more from the machine, and
one fell on a PC for a new curl; three pinned tools ask it for a C linker or `libmagic`, which no guide names.
First: 2, 1, 3.

## Current map

The machine gives Bash, coreutils, Git, mise and Nix; then mise's locks and `flake.lock` give the rest, but what the measures list.

## Metrics

No earlier report has them.

| Metric | Value |
| --- | --- |
| Tools that the tests of `test:unit` take from the machine | 11 |
| Tests red for the version of a tool | 1 with curl 8.24.0; 8 below 8.16.0 |
| Red jobs of CI for it | 6 of 236, by the runner's Nix; cured |
| Needs that no guide names | 4: `cc`, `libmagic`, `libatomic`, curl 8.16.0 |
| `task bootstrap` in CI with no cache | 75 s, 47 of them deadnix and statix |

## Threat model

That of 23 December, and two paths: `cargo` builds deadnix and statix on each machine (proposal 2 takes nixpkgs' signed build);
Propose holds the key of `monad-bench` and runs a `gh` that moves with the image (proposal 3).

## Target architecture

ADR 0023 holds; ADR 0182 adds to its invariant 4:

1. What a test of `test:unit` starts comes from a lock, but mise and Nix.
2. What runs before mise or Nix stays the machine's: Bash and mise with a checked minimum, the others by a trial.
3. No pin that changes no result: uname, env, sha256sum, mktemp, sort, diff, tar, timeout.

## Scorecard

Level (latest): local parity 2 (3); reproducibility 2 (3); supply chain, dependencies, durability 3 (3). The others: not assessed.

## Proposals

Each: effort S, undone by a revert.

### 1. The Python tests take their tools from `flake.lock`

- Problem: `unit` gives its suites the PATH of the machine: one commit, green on a PC and red on another.
- Choice (90): the PATH holds ten packages from `use_pinned`, the machine's Nix and mise, nothing else; for `install-mise`, the
  machine's curl too.
- Serves Reproducible, costs Fast: 1 s, 17 MiB once on a PC, nothing in CI.
- Runner-up (80): cure each test when it falls. One line, and it tries the tools that scripts meet; but the next falls on a PC
  where nothing changed.
- Risk: a path of failure that breaks with the runner's tools shows nowhere: a hope.
- Proof: in `test_unit.py`, a test does not find a program outside the list.
- Touches: `unit`, `test_unit.py`, `test_install_mise.py`, `code/tests.md`.

### 2. deadnix, statix and reuse come from `flake.lock`, and Rust leaves

- Problem: `cargo` builds two: 1.5 GB and a C linker. reuse is red without `libmagic`.
- Choice (93): `use_pinned` in `nix/lint` and in `licensing/`; four lines leave `mise.toml`.
- Serves Minimal; `licensing:lint` needs Nix too. Runner-up (70): name `cc` and `libmagic` in the guide.
- Risk: a new rule of a linter holds back the nixpkgs of every host: red in that pull request.
- Proof: `test_refusals.py` refuses a bad Nix file and a missing license.
- Touches: those scripts, `mise.toml`, its locks, `renovate.json`, `checks.md`, `renovate.md`. **After 4 January**: the two
  `HOME` of Rust in the setup action.

### 3. Choose and Propose take the pinned `gh`

- Problem: their tests run 2.108.0, the jobs 2.107.0.
- Choice (81): the setup action, as six jobs do. Runner-up (75): as it is, with no red so far.
- Serves Reproducible, costs Fast: 8 s.
- Risk: mise beside a key, as in Labels.
- Touches: two workflows, `workflows.tmpl`, the help of `auto-merge`, `ci.md`. **After 4 January.**

## Next

- CONTRIBUTING, by `monados-repo-per-tanti`. After 1 and 2, `cc`, `libmagic` and curl leave it.

## Already the best

- Bash and mise: a minimum, checked.

## To decide

Answered by `manager-sessioni-claude`, for the user:

1. ADR 0182, proposals 1 and 2? Yes; the machine's curl in 1 is its condition.
2. Proposal 3? Yes, after 4 January.
3. Work from monadOS? The guide says "not tried on NixOS". A product idea, the user's: it needs `programs.nix-ld`, with the
   libraries of Node and Chrome, and a mise newer than nixpkgs' 2026.11.6.
4. The line of finding 5 in the bar of this skill? Open, the user's. Recommended: yes.

## Independent critique

- Level: normal, because an audit with a focus.
- Critic: `.claude/agents/critic.md`.
- Count: 8 findings: 7 accepted, 0 rejected, 1 to decide; 0 withdrawn after the rebuttal. Cost: 137749 tokens, 3 minutes.

### Brief

The work: the draft of an audit of the CI/CD of a monorepo, on one focus, "the tools that the repository uses and does not pin: which to pin, how, and what to promise for the others". Working folder: <repo> (a git worktree; read only: write nothing there). The work is two files, not committed, under monados/claude_docs/reports/devops/:
- 2026-12-30-the-tools-that-are-not-pinned.md: the report, with its threat model, target architecture and three proposals. "To decide", "Independent critique" and "Sources" are empty on purpose: they are written after you.
- source/2026-12-30-the-tools-that-are-not-pinned/measures.md: one row for each tool, the trials, the prototypes, the options with their scores.

What the user asked, in short: the same commit gives the same outcome on any PC and in CI, or says clearly what is missing. For each tool one row: who uses it, before or after the bootstrap, what can change between versions and whether it ever happened, and one of three choices: pinned; minimum version checked with a clear message; left to the system with the proof that it does not depend on the version. What runs before mise (curl, sha256sum, uname, env, bash, git) cannot come from mise. For the rest compare the existing roads by trials: mise, a Nix environment pinned by the flake already there, the system as it is. Take a road that exists, invent none. Count the cost for a newcomer, the seconds locally and in CI, the network. Reject what is not needed: pinning uname to have an all green table is no gain. No change of .github/workflows before 4 January.

The bar. Read first, from monados/: CLAUDE.md, claude_docs/principles.md, "Design Characteristics" of README.md, claude_docs/topics/ci.md, claude_docs/topics/ci/checks.md, claude_docs/code/flake.md, and the ADRs in force of `ci` and `release` by the register claude_docs/decisions/README.md, at least 0023, 0057, 0106, 0111, 0122, 0174, 0175. The code the proposals touch: monados/scripts/test/unit, monados/scripts/test/test_unit.py, monados/scripts/pinned.bash, monados/scripts/test_nix.py, tools/checks/scripts/nix/lint, tools/checks/mise.toml, tools/checks/scripts/pinned.bash, .github/renovate.json, .github/actions/setup/action.yml, .github/workflows/monados-release.yml, .github/workflows/monados-benchmarks.yml, monados/scripts/release/choose, scripts/ci/auto-merge, scripts/ci/test_install_mise.py.

The question: find what is wrong. Each finding with evidence anyone can rerun. Attack in particular: a tool that the table misses or puts in the wrong choice; a claim of the report that its measures or the code do not hold; an option missing from a comparison; a cost not counted; a risk with no test; anything a proposal breaks (a test, a rule of tools/maps, an ADR in force, a choice of the user); the case for the runner-up.

Limits: no WebFetch; no long test (nothing over two minutes), no virtual machine, nothing heavy at once: other sessions share this PC, and its network is a phone, so download nothing. A trial that may not end starts with: systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 <command>. Scratch copies outside the working tree, in a folder of mktemp -d. Change nothing in the repo, push nothing. Reply in the shape of your definition, at most 400 words.

### Reply

- Given: the report draft, its `measures.md`, the bar and the code. Not given: `<scratch>` with the prototypes, the script that lists the callers, and the Debian and Bash logs, so I could not rerun those trials. No verdict of the author was in the brief. This reply runs past 400 words: six findings are important.
- Tools: Read, Bash, WebSearch (not used), SubagentHandback.

| # | Finding | Gravity | Evidence | Sure | Refuted by |
| --- | --- | --- | --- | --- | --- |
| 1 | The mitigation of proposal 1, "The jobs run them, and are red", is false for failure paths: `install-mise` runs the runner's curl, but its retries and refusals would be tested only with the pinned one. | important | With a `curl` first in PATH that drops `--retry`, `test_install_mise.py` fails 4 of 8; with the real one, 8 pass. A job whose download gets a 200 stays green with either. ADR 0106: CI shows a script that fails, "never one that stops refusing". | test reproduced, job inferred | a job that is red when the runner's curl does not retry |
| 2 | Proposal 1 also blinds `test_nix.py`: it checks `NIX_FLAGS` on the Nix in PATH, today the machine's, the one that `use_pinned` runs; with the pinned Nix there, nothing tests the machine's. | important | `test_nix.py:79`; `pinned.bash`, `type -P nix`; a machine's Nix that still asked the registry would pass on a job with network. | inferred | the prototype keeping the machine's Nix for that test |
| 3 | Target rule 1, "What a test starts comes from a lock, never from the machine", is false once all three proposals land. | important | `unit` leaves out `tools/checks/scripts/test_*.py`, TOML's and `tools/maps`, which take git or mise from PATH (`test_refusals.py:287`, `toml/test_check.py:59,94`, `test_docs.py:542-565`). The table leaves git to `fonts_test.go`, and the mise linked into the new PATH is the machine's. | verified | those suites in scope, or a narrower rule |
| 4 | Proposal 3 turns `task check` red as listed: "Touches: two workflows" misses `tools/maps/templates/workflows.tmpl`, which holds Choose and Propose whole. | important | In a scratch copy with the setup added to Choose, `tools/maps/scripts/docs --check` exits 65: "the job choose of monados-release.yml is not the one that chooses what stable takes"; unchanged, 0. The help of `auto-merge` (line 81), "uses the gh of the machine", goes stale too. | Choose reproduced, Propose read | a green check with the two workflows alone |
| 5 | "git, in scripts: 14 scripts, green with 2.39.5" and the first sentence of the Summary claim more than the trials: Debian ran only the 21 suites. | important | No suite of `unit` starts `cache-key` or `release/publish` (`ci.md` admits the first); those of `tools/checks/scripts/frame.bash`, `licensing/*` and `tools/maps/scripts/docs` are left out. | verified by search | a run of those scripts on Debian 12 |
| 6 | "Any PC" fails on NixOS, the system this project builds, and the report leaves it in "Next", untried, with no row and no option. | important | mise's `ruff` asks for `/lib64/ld-linux-x86-64.so.2` (`readelf -l`); no Nix file of monados names `nix-ld`. | binary verified, failure inferred | `task bootstrap`, then `task check`, green on monadOS |
| 7 | Proposal 2 undercounts its risk: a new lint would hold back the nixpkgs of every host, not only a linter. | minor | #335 (`4557a01f`) moved `monados/flake.lock` and `tools/checks/flake.lock` together; mise's linters move in another pull request, after 7 days. | verified | separate pull requests for the two locks |
| 8 | Proposal 3 counts 8 s, not the new downloads: Choose gains a way to fail, within its 5 minutes. | minor | `setup/action.yml` installs mise and the root tools; `cache-mode: none`. | inferred | a failure rate for uncached setups |

- Runner-up: 1C, cure each test when it falls. The one red is already cured in `73918711`, and the eight on old curl come from one decimal, `--retry-delay 0.01`, in the test itself. Curing that costs one line, keeps the tests on the tools that the scripts really meet (1 and 2), and adds no PATH to maintain. 1A wins only if those two suites keep the machine's curl and Nix.
- Missing option: the Python suites as `test-*` builds, a road `unit` already takes for 23 parts; not compared, and I did not try it.

Right as it is:
- The sums of all 11 scored options are correct.
- nixpkgs gives deadnix 1.3.2 and statix `76ab2af3`, from the same fork as today.
- No other `mise.toml` pins Rust or a cargo tool, so Rust can leave.
- `cc`: CONTRIBUTING does not name it.
- No pin for uname, env and sha256sum: I found no result that one would change.
- The changes to workflows and to the setup action wait for 4 January.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted: the risk is named a hope, and the test of `install-mise` keeps the machine's curl too | rerun: with a curl that drops `--retry`, 4 of its 8 tests fail | `held:` `claude_docs/decisions/0106-a-script-whose-fault-shows-nowhere-has-a-test-that-breaks-it.md` |
| 2 | Accepted: the PATH of proposal 1 holds the machine's Nix | `test_nix.py:79`; the trial with the tools of `flake.lock` had the machine's Nix: green | `work:` the Nix that fetches is not the Nix that works |
| 3 | Accepted: the rule names `test:unit`, mise and Nix; the table has the tests outside it | `test_refusals.py:287`, `test_docs.py:546`; those of the checks are green on Debian 12 | `work:` a rule wider than its proposal |
| 4 | Accepted: proposal 3 names the template and the help | rerun: `docs --check` exits 0 unchanged, 65 with the setup in Choose, 65 in Propose | `held:` `claude_docs/topics/ci.md`, "What tools/maps checks of every workflow" |
| 5 | Accepted: the checks and `cache-key` ran on Debian 12, and `licensing/lint` was red: proposal 2 takes reuse too | `NoEncodingModuleError`, for want of `libmagic`; green there with the reuse of `flake.lock` | `bar:` dimension 4 of `.claude/skills/devops-analizza/SKILL.md`: "what a pinned tool still takes from the machine, as a library or a compiler, seen by running the fast checks on a bare system"; its case is this red |
| 6 | To decide: a row in the table, and question 3 | `stub-ld.nix` of the pinned nixpkgs is on by default and names the program it stops; not tried | `work:` a product choice, not a tool |
| 7 | Accepted: the risk of proposal 2 says it | `4557a01f` moves both `flake.lock` | |
| 8 | Accepted: the rate is in proposal 3 | `claude_docs/topics/ci.md`: 3 of about 2,400 | |

The missing option is 1E of the measures: 77.

### Rebuttal

None: nothing blocking, and no finding rejected.

## Sources

- Named in the measures.
- Not verified: `task bootstrap` on a bare machine; NixOS; YAML on Debian 12; the two curl of proposal 1.
