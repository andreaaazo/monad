<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The measures of the audit of the tools that are not pinned, 2026-12-30

Read at `d772c9ad`, read again at `12066d59`. The callers come from the syntax tree of 95 scripts that run on a PC or in CI
(`shfmt --to-json`), and from each `shutil.which` of the Python tests. Scripts under `monados/modules/` run on monadOS, with
the tools of `flake.lock`: out of scope.

## One row for each tool

"Before": before `scripts/bootstrap` ended. The choices: **pinned**; **minimum**, checked with a clear message; **left** to the
system.

| Tool | Who uses it | When | What a version changed, and whether it hurt | Choice |
| --- | --- | --- | --- | --- |
| bash | all 141 scripts | before | `compgen` is missing in a Bash built without readline; never hurt | minimum 4.4, as today: 4.3 refused, 4.4.12 green |
| mise | 36 scripts | before | the format of its locks | minimum 2026.12.0, as today: `mise.toml:6`; an old one names both versions |
| nix, the machine's | `pinned.bash`, twice | before | 2.36.0 tries no timeout again: 6 of 236 red jobs, cured by three tries | left: it only fetches the pinned one (ADR 0174). nixpkgs refuses one below 2.18 (read) |
| git, in scripts | 14 scripts | after | nothing found | left: 2.39.5, 2.53.0, 2.56.1; `release/publish` was not run |
| curl, in `install-mise` | CI alone | before | 8.24.0 waits a refusal otherwise: the script fails the same way | left: the runner's; mise's sha256 is checked |
| sha256sum | `install-mise`, `cache-key` | before | nothing found | left: a wrong sum is red |
| uname, env | `install-mise`; each `#!` | before | nothing found; `-s`, `-m` are POSIX | left |
| mktemp, cp, mv, rm, mkdir, ln, install, dirname, cat, chmod, ls | the scripts | both | nothing found | left: green with uutils 0.10, GNU 9.1, 9.12 |
| sort | `frame.bash`, 3 more | after | the order of a locale; each call sets `LC_ALL=C` or sorts numbers | left: the same three |
| sync | `secrets/owner` | after | uutils says nothing of a failed write (2026-12-22) | pinned already |
| diff | 11 scripts | after | nothing found; only its exit code decides | left: 3.8 and 3.12 |
| tar | `test/changed` | after | nothing found | left: 1.34 and 1.35 |
| timeout, sleep, sed, awk, tr, cut, tail | `scripts/ci/` | after | nothing found; mawk and gawk both green | left |
| sudo, prlimit | `raise-open-files` | CI alone | nothing found | left: only a runner has that `sudo` |
| grep | `test/slice` | after | | pinned already |
| find | no script | | | none |
| python3 | every Python test | after | | pinned already, by mise or `flake.lock` |
| jq | the scripts | after | | pinned already |
| **what the Python tests of `test:unit` start**: bash, coreutils, curl, diff, awk, git, grep, sed, tar, `jq`, nix-instantiate | 21 suites | after | curl 8.24.0: one test red on a PC (2026-12-30); below 8.16.0 eight are red; `jq` was found by chance | **to pin**: proposal 1 |
| **cc**, the C linker | `task bootstrap`, for deadnix and statix | after | missing: `linker cc not found`; in no guide. Go takes `CGO_ENABLED=0` without it | **to remove**: proposal 2 |
| **libmagic** | mise's reuse, in `task check` | after | missing: red on Debian 12, and reuse says to install `file`; in no guide | **to remove**: proposal 2 |
| **gh**, in Choose and Propose | `release/choose`, `auto-merge` | CI alone | `gh api` learned to refuse control characters in 2.97.0 and 2.106.0 | **to pin**: proposal 3 |
| gh, elsewhere | 5 scripts | after | | pinned already |
| libatomic | mise's Node | after | missing: the loader names it; in no guide | left, in the guide |
| the 20 libraries of Chrome | the style tests of Armorer | after | missing: the loader names the first | left, in the guide (ADR 0039 of armorer) |
| git, in the tests outside `unit` | `test_refusals.py`, `test_frame.py`, `toml/test_check.py` of the checks; `test_docs.py` of the maps; `armorer/fonts/fonts_test.go:724` | after | nothing found | left: the checks' green with 2.39.5; the last two not tried with it |
| the loader of the system | each binary of mise | after | NixOS has only one that stops them, and says so (`stub-ld.nix`, read) | not tried on NixOS: "To decide", 3 |

Left on purpose, principle 10: uname, env, sha256sum, mktemp and the like. A pin would give no other result on any system
tried, and those before mise have nowhere to come from.

## The trials

Each suite alone, at most 4 GB and 120 s. "Suites": the 21 that `monados/scripts/test/unit` starts.

| Tools in PATH | Result |
| --- | --- |
| the PC's: Ubuntu 26.04, uutils 0.10, curl 8.18.0, git 2.53.0 | green |
| only those of `flake.lock`: GNU 9.12, curl 8.24.0, git 2.56.1 | green but one, the test of curl, cured since in `73918711` |
| Debian 12: GNU 9.1, curl 7.88.1, git 2.39.5, mawk; no `secrets` suite | green but the 8 of `install-mise` |
| Bash 4.4.12 first; no `secrets` suite | green |
| Bash 4.3.48 | each script: `Bash >= 4.4 required, found 4.3.48(1)-release`, exit 69 |
| no mise, no nix | each named, exit 69 |
| Debian 12, the scripts that no suite of `unit` starts: `cache-key`, the checks of Bash, Nix, Python, TOML, JSON and workflows, the maps, the commits | green, the key of the cache equal to the PC's; the last two with `libatomic` given |
| Debian 12, `licensing/lint` | red: no `libmagic`. Green with the reuse of `flake.lock` |
| those of `flake.lock`, without `gnugrep` | red: `slice: line 77: grep: command not found` |

- `test_install_mise.py:35` passes `--retry-delay 0.01`: a decimal that curl takes from 8.16.0 (`4d025fd912`). `install-mise`
  itself passes whole seconds, and holds with every curl tried.
- The set that is enough: `bashInteractive`, `coreutils`, `curl`, `diffutils`, `gawk`, `gitMinimal`, `gnugrep`, `gnused`,
  `gnutar`, `jq`, with and links to `nix-instantiate` of the pinned Nix, and to the `nix` and the mise of the machine, which the scripts meet.
  `util-linux` and `findutils` are not needed.

## The prototypes

In `<scratch>`, at `bd67ed8f`.

- Proposal 1: 16 lines in `unit`. Every suite green on the PC. The ten fetches, already in the store: 999 ms. New on
  a PC: 16.8 MiB to download, 101 MiB on the disk, 8.7 of them git. In CI nothing: Test (programs) copies each of those paths
  already (job 163365093756).
- Proposal 2: 4 lines in `nix/lint`, 3 less in `mise.toml`; reuse was run by hand. deadnix 1.3.2 and statix `76ab2af3` accept the 341 Nix files, and
  a bad file is red. reuse 6.3.0 gives the report of today, word for word, on 6,768 files. Download: 1.7 and 1.6 MiB. In turn, on a busy PC, statix took 1.1 to 3.7 s with mise's, 1.1 to 2.9 with nixpkgs'.
  The tests of the checks: green but four of `yamlfmt`, which that copy had not built.
- Proposal 3: the setup added to Choose, or to Propose, turns `docs --check` red, exit 65, until `workflows.tmpl` holds the
  new job too.
- What Rust costs today: 1.5 GB on the disk; 256 of the 823 MiB of the cache of CI, packed as one archive on the PC; with no
  cache, 47 of the 75 s of `task bootstrap` (job 163210722271).
- mise's registry has `jq` and uutils, but no curl, git, Bash, diff or tar (v2026.12.15); its conda backend would bring them from
  conda-forge, a second source of packages.

## The options

Scores 1 to 5, given by hand; weights: security, correctness, durability, speed 3; reproducibility, essential, developer experience 2;
cost, effort 1; at most 100.

| Option | Sec | Corr | Dur | Speed | Repr | Ess | DX | Cost | Effort | Sum | Evidence |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 1. Status quo | 5 | 3 | 2 | 5 | 2 | 5 | 2 | 5 | 5 | 73 | red on one PC, green on another |
| **1A. The tests take them from `flake.lock`** | 5 | 4 | 5 | 4 | 5 | 4 | 5 | 4 | 4 | 90 | the prototype |
| 1B. The same from mise | 4 | 3 | 2 | 4 | 4 | 1 | 3 | 3 | 2 | 60 | its registry; the conda backend, not tried |
| 1C. Pin curl alone, or cure each test when it falls | 5 | 3 | 3 | 5 | 3 | 5 | 3 | 5 | 5 | 80 | one fall so far |
| 1E. The suites as `test-*` builds | 5 | 4 | 4 | 4 | 5 | 3 | 3 | 3 | 1 | 77 | 9 of the 11 folders that start programs name mise or Nix, which a build has not (search) |
| 1D. Every script takes its tools from `flake.lock` | 5 | 4 | 4 | 2 | 5 | 1 | 3 | 2 | 1 | 66 | 100 ms a tool, each run; impossible before Nix |
| 2. Status quo | 4 | 5 | 3 | 3 | 4 | 2 | 2 | 2 | 5 | 68 | 47 s, 1.5 GB, `cc`, `libmagic` |
| **2A. deadnix, statix and reuse from `flake.lock`** | 4 | 5 | 4 | 5 | 5 | 5 | 5 | 5 | 4 | 93 | the prototype |
| 2B. Their own binaries, by mise | | | | | | | | | | | neither publishes a release |
| 2C. `cc` and `libmagic` in the guide only | 4 | 5 | 3 | 3 | 4 | 2 | 3 | 2 | 5 | 70 | two more things to install |
| 2D. reuse with charset-normalizer, by the `extras` of mise | | | | | | | | | | | for reuse alone: same report (trial), and a variable in two scripts so that a PC with `libmagic` does not take it |
| 3. Status quo | 4 | 4 | 2 | 5 | 2 | 5 | 3 | 5 | 5 | 75 | 2.107.0 on the runner, 2.108.0 in the tests |
| **3A. The `gh` of the root, by the setup** | 4 | 4 | 4 | 4 | 5 | 4 | 4 | 4 | 3 | 81 | six jobs do it already, about 8 s; GitHub refused 3 of about 2,400 downloads of mise |
| 3B. nixpkgs' `gh` | 4 | 4 | 4 | 3 | 5 | 3 | 3 | 3 | 3 | 73 | needs Nix in both jobs |

## Sources

Read on 2026-12-30:

- NixOS/nixpkgs `c4761e97`, of both `flake.lock`: `lib/minfeatures.nix`, `nixos/modules/config/stub-ld.nix`, the packages of
  deadnix and statix. Sizes: the index of `cache.nixos.org`.
- jdx/mise `v2026.12.15`: `registry/`, `docs/dev-tools/backends/conda.md`, `pypi.md`.
- curl/curl `4d025fd912`, `72a6045296`: `src/tool_operate.c`. cli/cli: the notes of its releases to v2.108.0.
- cachix/install-nix-action `f0447bf0`: `install-nix.sh`. fsfe/reuse-tool 6.3.0, as installed: `extract.py`.
- Jobs 163365093756, 163210722271.
