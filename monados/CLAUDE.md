<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# monados

What a Claude Code session needs to know before it touches monados: the
project, its constraints, its structure, how it works, and every decision taken
so far with its reason. Update this file when a decision changes.

## What monados is

- The personal NixOS infrastructure of the monad monorepo: a NixOS flake built
  with flake-parts, in `monados/`.
- `README.md` lists the design characteristics every change is judged against:
  minimal, bloat-free, declarative, reproducible, deterministic, verifiable,
  rigorous, and so on. In practice: take the strictest option that works,
  install nothing that is not needed, and never depend on the machine that
  runs the command.
- The rest of the monorepo: `tools/checks` (linters and formatters of the
  whole repo), `tools/commits` (commitlint, and czg to write a commit),
  `tools/monad-yamlfmt` (YAML formatter in Go), `tools/maps` (the maps of
  `CONTRIBUTING.md`), the root `Taskfile.yml`, and `.github/` (CI, Renovate).
  Each module pins its own tools and has its own locks.

## Architecture principles

These principles are binding for every change to monados, and for every
snippet given to the user. A change that breaks one of them is wrong even
when it works. Where a principle cannot apply as written (a Bash script has
no options, a JSON file has no types), its nearest rule applies.

### 1. Modular monolith in vertical slices

- monados is one monolith: one flake and one `flake.lock`, built and checked
  as a whole. It is modular inside, and its modules are vertical slices.
- A slice is one capability from end to end. It owns its namespace
  (`monad.<slice>.*`), its schema, its implementation, its tests and the part
  of the documentation generated from its schema, all in one folder:
  `modules/<slice>/`. A role is a slice too: `roles/<role>.nix` owns its
  `attrTag` variant and its settings.
- A slice talks to the rest only through declared options, its public
  interface. It never reads or sets the internals of another slice.
- A slice that needs something of the system asserts the fact, such as GRUB
  being on, and not the slice that provides it today. It names another slice
  only to use its options.
- Adding a capability adds one folder and one import. Removing it deletes
  the folder, its import, its switch in the roles and its line in
  `tests/default.nix`. Nothing else changes, unless other slices use its
  options: `persistence` is used by `audio`, `bluetooth`, `disks`, `home`,
  `network`, `nix` and `users`, `users` by `audio`, `home` and `nix`, and `nix`
  by `disks`.
- Code goes to `core/` only when every machine needs it. There are no
  `utils`, `common`, `misc` or `helpers` folders.

### 2. Clean Architecture

- The top folders are layers. Dependencies point towards the schema, never
  outwards:

  | Layer | May depend on | Must not |
  | --- | --- | --- |
  | `contracts/` | `lib` | any other layer |
  | `modules/` | the contract, its own options, NixOS, `pkgs` | roles, hosts, the internals of other slices |
  | `roles/` | the contract, the options of the modules (to set them, and to reuse their types) | NixOS options directly, hosts |
  | `core/` | the contract, NixOS, `pkgs` | roles, the internals of slices |
  | `hosts/` | the fields of the contract, as data | anything else (being data enforces it) |
  | `flake-modules/` | every layer, to wire them | logic |
  | `installer/`, `docs/` | the schema, NixOS, and for the ISO a reference machine | the behaviour of a machine |

- Policy (what a machine is) lives in the roles and in the host data.
  Mechanism (how it is done) lives in the modules and in `core/`.
- NixOS, nixpkgs, disko and home-manager are frameworks: used through their options inside
  `modules/` and `core/`, never leaked into host data.
- The composition root is the only place that knows every layer, and it
  only wires them.

### 3. Schema-first design

- The schema comes first. Before the implementation of a capability, write
  its options: name, the strictest type that fits, a default only when one
  value is obviously right, a description, and an example where it helps.
- The schema is the single source of truth for validation (types reject bad
  data at evaluation), documentation (`docs/options.md` is generated from
  it), tests (they assert what it accepts and rejects) and the host data the
  installer writes (`host.nix` must match it).
- The strictest type: `enum` over `str`, `attrTag` over `attrsOf`, closed
  submodules (no `freeformType`), bounded integers, `path` for paths. Never
  `anything`, `attrs`, `raw` or `unspecified` under `monad.*`.
- An option without an obviously right default has none, so the host must
  state it.
- Every option has a description, and a default that depends on `config` has
  a `defaultText`. The documentation build fails otherwise.

### 4. Testing pyramid

- Every change ships with tests at the lowest level that can catch its
  failure, and every fixed bug gets the test that reproduces it.
- Most tests are static and unit tests; fewer evaluate whole machines; the
  fewest build or boot them. The levels are in "Testing pyramid" below.
- The tests of a slice live in the slice.
- Every level that exists runs in `task check` or `task test`, and in CI: without
  a virtual machine on the pull request, with one before the release.

### 5. Production code

- Everything committed is production code: complete, working and checked.
  No TODO, FIXME, placeholders, dead code, commented-out code, debug output
  or experiments.
- Reproducible: every tool and input is pinned by a lock. Evaluation is pure:
  no `--impure`, no `builtins.getEnv`, `currentSystem` or `currentTime`, no
  fetcher without a hash, no channels, no `NIX_PATH`, no flake registry.
- Deterministic: a generated file is byte-identical from one run to the next.
  The one exception is the results of the benchmarks, in `benchmarks/results/` and
  `docs/benchmarks/`: a measure changes a little at every run, so no check compares
  those files.
- Every failure is handled and reported. Scripts follow the strict template
  with sysexits codes, and every message says what failed and where.
- Secure by default: least privilege, no secrets in the repo, the smallest
  surface that does the job.
- `task check` passes before anything is handed over.

### 6. Explicit over implicit

- No `with`: it hides where a name comes from, and the parser cannot catch a
  typo under it. Write `lib.types.str`, or bind names with `inherit (lib) …`
  in a `let`.
- `let` over `rec`.
- Imports are listed by hand in each `default.nix`. The only discovery is
  `hosts/`: one host per folder.
- Every module names the arguments it uses, and every inline module sets
  `_file`, so an error points at its source.
- Priorities (`mkDefault`, `mkForce`, `mkOverride`) appear only where the
  priority is the point, and the reason is recorded in this file.
- Scripts use long options (`--no-link`, `--print-out-paths`), resolve every
  binary with `type -P`, and put `--` before paths.
- Nothing depends on the environment of the machine: the global `nix.conf`,
  mise configuration and shell settings are ignored explicitly where they
  could leak in.
- Versions are pinned, never "latest".

### 7. No comments in code

- Code carries no comments. The only exceptions are the SPDX license header
  and directives for linters and tools, with their reason on the same line,
  such as `# shellcheck disable=SC2292 # Must parse under POSIX sh.`. The
  version after an action pinned by commit
  (`uses: owner/action@<sha> # v32.1.0`) is such a directive: Renovate reads
  it to update the pin.
- Not allowed: explanations, section banners, commented-out code, TODO and
  FIXME, notes.
- An explanation lives where it is checked or read: in names (files, options,
  variables, functions), in option descriptions (they become
  `docs/options.md`), in the usage text of scripts, in commit messages, and in
  this file for decisions.
- This applies to every file of monados (Nix, Bash, YAML, TOML, `nix.conf`),
  to the snippets given to the user, and to the snippets in this file.

### 8. Best practice first, workaround last

- For every problem, look in this order: the native mechanism (an option of
  NixOS or of the tool, a function of nixpkgs, the tool's own configuration
  file); how nixpkgs, home-manager and nix-darwin solve it, checked on the
  pinned sources; the documented upstream approach.
- A workaround (a wrapper script, string munging, `mkForce` to silence a
  conflict, a patch, an impure trick) is the last option, used only when no
  supported way exists. Then say so explicitly, explain why, and record it
  in this file.
- When the user asks whether something is a workaround, answer honestly,
  with evidence.

### 9. Single source of truth

- Every fact lives in one place: the module list in `nixos-modules.nix`,
  the documentation of an option in its schema, the version of Nix in
  `flake.lock`, the hardware in `facter.json`, everything chosen about a
  machine (role, its settings such as the disks, `stateVersion`,
  `timeZone`) in its `host.nix`, the type of a setting passed to a
  module in the option of that module.
- A derived value is computed, never copied: AES and the size of the swap
  file from the facter report, the disk layout from the chosen disks.
- A generated file is never edited by hand, and a check proves it is in line
  (`docs:check`, `lock:check`).

### 10. Essential only

- Build what is needed now, nothing speculative: no option, abstraction or
  package without a present use. The man page was dropped for this reason.
- Nothing is installed on a machine without a reason.
- No compatibility with old programs, in any slice (the user decided): nothing
  is added for a program that speaks only an old interface. It is about
  software, not hardware: the disks slice keeps Adiantum for a CPU without AES.
  What current programs still need is not old: Firefox and Chromium play only
  through PulseAudio or ALSA, so the audio slice keeps the first.

### 11. Fail fast, fail loud, strict by default

- Errors surface as early as possible: at evaluation (types, assertions such
  as the `deepSeq` of the host data), at check time (every linter on its
  strictest settings, warnings treated as errors), or at build time. Never at
  runtime on a machine.
- No silent fallback: a missing fact is an error, not a default.

### 12. Data apart from code, generated apart from hand-written

- Hosts are data. A host has one file of choices, `host.nix`, and one
  generated file, `facter.json`, written by nixos-facter.
- A program never patches the text of a file, and never assembles Nix as
  text from Bash. A generated file has one owner and is rewritten whole.
- The installer may write `host.nix`, but only whole: it reads its value,
  adds the answers for what is missing, and writes the result through
  `lib.generators.toPretty` and nixfmt, so every value already there is kept.
  This works because a host file is data only: no logic, no comments.

### 13. Consistency

- Follow the existing patterns before inventing one: the script template,
  the layout of a slice, the names of tasks (see "Scripts and tasks"). A new
  pattern is a decision, and it goes in this file.

### 14. Developer experience and CI/CD

- Every change is also judged by its effect on the developer experience and
  on CI/CD, and it is judged against the best practice and the right choice,
  not against what exists today. An existing task, script or workflow is no
  precedent when a better practice applies: question it, say why, and
  propose the better one.
- A change that adds something a developer or the pipeline must run, see or
  keep in line ships with that part, and the reason is stated. For example:
  - a generated file comes with its task, its `:check` task, and the wiring
    of that check into the `check` of monados, and so into the root one and
    into CI, as `docs/options.md` did;
  - a new tool comes pinned, with its lock, and covered by `bootstrap`,
    `lock:check`, `outdated` and Renovate;
  - a new test level comes with its task, its CI job, and the setup that job
    needs (Nix, KVM).
- Ask these questions whenever a change touches DX or CI/CD:
  - How does a developer find it? `task` in the folder of the module, the
    `--help` of the script, `docs/`.
  - Is the local command the same one CI runs?
  - What keeps it in line, and does CI fail when it drifts?
  - What does a failure tell the developer to do next?
  - What does it cost in CI: time, cache, runners? Can it run in parallel or
    be skipped when nothing it covers changed?
  - Do the updates stay automated (Renovate) and the pipeline reproducible
    (actions pinned by commit, tools pinned by lock)?
- CI runs the same tasks a developer runs. What concerns the whole repo, such as
  a pull request, runs from the root `Taskfile.yml`; a workflow of one module runs
  from its folder, with `working-directory` (the user decided). No logic lives
  only in workflow YAML.
- A decision the user recorded stands until the user changes it, even when
  a better practice exists: name the better practice and the reason, and let
  the user decide. Recorded: CI installs mise with `scripts/ci/install-mise`
  and keys its cache with `cache-key`; do not propose `jdx/mise-action`.

### 15. Current documentation first, never invent

- Before writing code, read the documentation of the version in use. Never
  write an option, a flag, a function or an API from memory: memory is often
  out of date, and it produces deprecated code or misses a better option
  that arrived recently.
- The reference is the version the repo defines: the nixpkgs and Nix of
  `flake.lock`, the tools of `mise.lock`. Read them at the source:
  - NixOS options: their declaration in the pinned nixpkgs (`nix eval
    --raw --inputs-from path:. nixpkgs#path` gives its path), or
    `options.<path>.description` and `.declarations` of a host;
  - deprecations and new features: the release notes of the pinned nixpkgs
    (`nixos/doc/manual/release-notes/rl-<release>.section.md`), and
    `lib.mkRenamedOptionModule` or `lib.mkRemovedOptionModule` next to an
    option;
  - tools: the `--help` and the documentation of the pinned version.
- Then compare with the latest upstream release and its current
  documentation, searching the web when needed. When a newer release
  deprecates what we use, or brings a better option, say so, and propose to
  move the pin (through its lock and Renovate) rather than keep the old
  pattern. Never write code for a version newer than the pinned one.
- Deprecated code does not enter the repo. A host or the ISO evaluates with
  no NixOS warnings: `config.warnings` is `[ ]` today for vader and the ISO,
  and it must stay so.
- Name the source of every claim: verified on the pinned source, read in
  the upstream documentation (with its link and version), or not verified.
  When something cannot be found, say so; never guess a name.

## How to work here

- **Important: never run a long test on the PC of the user. Long tests run in CI**
  (the user decided). It is about `task test:slice`, `task test:host`,
  `task test:iso`, `task iso:build`, the benchmarks, so also `task test` and
  `task bench`, which run them, and any trial that builds an image or starts a VM. On
  the PC run only what ends in a couple of minutes: `task check` and `task test:unit`.
  Then say what is left to CI, and start nothing longer unless the user asks for it.
- The user speaks Italian. Everything written in the repo is in English.
- The user writes the code of monados. By default give snippets, verified
  first in a scratch copy of the repo outside the working tree (for example
  under `$CLAUDE_JOB_DIR/tmp`). Edit files in monados only when the user
  explicitly asks ("fallo tu"); then change only the files the change needs
  and run `task check`.
- "Dimmi soltanto" or "non modificare" means: answer the design question and
  do any trial in scratch only.
- Never commit, push or open pull requests: the user does. A commit message
  is a single header line, `type(scope): subject`, with no body and no
  trailers (no Co-Authored-By).
- Other Claude sessions share this working tree. Run `git status` and read
  the diffs before editing. Never overwrite changes that are not yours; when
  a file differs from what you expect, say so and ask.
- Never run sudo, and never work around a denied permission.
- Prefer the native configuration of a tool to a helper script. The one
  exception: every task calls a script in `scripts/`.
- Verify claims on the pinned sources (the nixpkgs of `flake.lock`, the
  pinned tools), not from memory, and say what was verified and what was not.
- Do not delete the Docker volumes `monad-nix` and `monad-verify-nix`, and do
  not drop the git stash "wip: monados, github checks, tool bumps".
- The shell of the user is zsh: it has no `PIPESTATUS` and no `mapfile`; run
  such code with `bash -c`. In `rm`, guard variables as `"${dir:?}"`.

## Structure

| Path | What it is | Rule |
| --- | --- | --- |
| `flake.nix` | inputs `nixpkgs` (nixos-unstable), `disko`, `flake-parts`, `home-manager` and `impermanence`; `disko/nixpkgs`, `flake-parts/nixpkgs-lib`, `home-manager/nixpkgs` and `impermanence/nixpkgs` follow `nixpkgs`, and `impermanence/home-manager` follows `home-manager`, so there is one of each; `systems = [ "x86_64-linux" ]` | imports `./flake-modules` only |
| `flake-modules/` | the composition root: `nixos-modules.nix`, `hosts.nix`, `installer.nix`, `docs.nix`, `tests.nix`, `vm-tests.nix`, `benchmarks.nix` | wiring only, no logic |
| `contracts/host/` | the schema of `monad.host`: what a host may say; `redact.nix`: what its report may not | |
| `core/` | always on, on every machine: `hardware.nix`, `identity.nix`, `profiles.nix`, `vm.nix` | |
| `modules/` | bricks, each behind an `enable` switch, off by default: `audio/` (the sound and its volumes), `bluetooth/` (Bluetooth and its pairings), `boot/` (GRUB and Plymouth), `desktop/` (the window manager), `disks/` (the disko layout of the workstation and the four NixOS settings it needs outside disko), `firmware/` (the firmware of PCs only), `graphics/` (the drivers of the graphics cards), `home/` (the settings and the programs of the person, through home-manager), `keyboard/` (the layout of the keyboard), `memory/` (the compression of the memory when the RAM fills up), `network/` (wired and Wi-Fi, DNS, time, firewall), `nix/` (the cleanup of Nix, the flakes, the place of the repo and where the updates come from), `persistence/` (what survives a reboot), `power/` (the power profiles of the processor), `users/` (the person who uses the machine) | a host never turns them on |
| `roles/` | switches only: a role turns modules on | |
| `hosts/<name>/` | the data of one machine: `host.nix` and `facter.json` | data, never a module |
| `installer/` | the installer: its ISO in `iso/`, its program in `program/`, the test of both in `vm-test/` | does not import `core/` |
| `docs/` | what a person reads: `options.md`, built by `default.nix`, and one page for each benchmark in `benchmarks/` | every page is generated |
| `benchmarks/` | what the benchmarks share: `history.py`, which writes the page and the history of each one; the histories are in `results/` | `results/` is generated; the benchmark of a slice is in its own `benchmark/` |
| `scripts/` | one Bash script per task, at the path of its name: `bench:audio` is `bench/audio` | bounded to `monados/` |
| `tests/` | what the unit tests share: the example host, the functions that build a machine from it, and the tests of no single slice | the tests of a slice, of the contract, of the roles, of the ISO or of the installer are in its own `tests.nix` |

The folder is named `core/`, not `common/`: the user chose it.

### flake-modules: the composition root

- `nixos-modules.nix` says what monados is made of, once for the hosts, the
  docs, the tests and the benchmarks (the user decided):
  - `flake.nixosModules.slices`: `inputs.disko.nixosModules.disko`,
    `inputs.home-manager.nixosModules.home-manager`,
    `inputs.impermanence.nixosModules.impermanence` and `../modules`. It is
    what a slice needs to be built without a host, as the benchmarks do;
  - `flake.nixosModules.default`: `slices`, `../contracts/host`, `../core`
    and `../roles`. It is what every machine is made of.

  disko, home-manager and impermanence are frameworks, so the composition root
  wires them;
  passing `inputs` to the modules through `specialArgs` would let any slice
  reach any input.
- `hosts.nix` builds the machines. Its `mkHost` builds `nixosConfigurations.<name>` for every folder of `hosts/`
  from `nixosModules.default` plus two data modules:
  `{ _file = …/hosts/<name>/host.nix; monad.host = import …/hosts/<name>/host.nix; }` and
  `{ _file = ./hosts.nix; monad.host = { inherit name; facter = dir + "/facter.json"; }; }`.
  `_file` names the file where a definition is written, so an error points
  at it. `name` and `facter` belong to `hosts.nix`: no host file contains
  them, they follow from the folder. `facter` is only the path: NixOS reads
  the report itself.
- The second one also sets `system.configurationRevision` to the commit of the
  flake, so `nixos-version --json` says which one a machine runs, with `-dirty`
  for changes not committed. Every commit of the monorepo then makes another
  version of a machine, even when nothing else changed. Through `path:`, as
  `run` reads the flake, there is no commit and it stays `null`, so
  `task run` does not install again at every commit.
- `hosts.nix` also lists every host in `checks.<system>.<name>`, as its
  toplevel. Without it `nix flake check --no-build` reads only the
  assertions of a host, and neither its warnings nor an error deeper in
  its configuration (`top-level.nix` of nixpkgs; seen with both).
- `installer.nix` builds `packages.<system>.iso`, the ISO, `installer`, its
  program, and `test-iso`, the test that installs from it.
- `docs.nix` builds `packages.<system>.docs` (see Documentation).
- `benchmarks.nix` builds `packages.<system>.benchmark-<name>`, one for each
  benchmark of a slice (see Benchmarks).
- `vm-tests.nix` builds `packages.<system>.test-slice`, a folder with one test for
  each slice that has one, and `test-host`, a folder with one for each host of
  `hosts/` (see Testing pyramid).
- `tests.nix` sets `flake.lib.tests`, the unit tests (see Testing pyramid).
  They are under `lib` because `nix flake check` knows that output, and warns
  about `tests` ("unknown flake output 'tests'").
- The composition root must stay free of logic: no conversions, no
  conditions. The user rejected a shorthand conversion in `mkHost` for this
  reason.

### modules: the layout of a slice

- `default.nix` is the index of the slice: its imports, nothing else, as in
  `core/`, `modules/` and `roles/` (the user decided).
- `options.nix` is the schema of the slice: its options and their types,
  nothing else.
- Everything the slice sets lives in one file per topic, named after the
  topic and not the program (`wifi.nix`, not `iwd.nix`), so the name of the
  file says where a setting is, and removing a topic deletes one file and one
  import (the user decided).
- An assertion lives in the file of the topic that needs it: in the
  persistence slice, what a read-only `/etc` needs is in `etc.nix`, next to
  the line that makes it read-only.
- A file of functions or values, not a module, is imported by the files
  that use it and is not listed in `imports`: `report.nix` and `keys.nix` of
  the disks slice, `redact.nix` of the contract.
- Every topic file wraps its settings in `lib.mkIf cfg.enable`. Without it
  the topic is on for every machine, whatever the role. `tests/slices.nix`
  evaluates `modules/` alone, every slice off, and fails if anything outside
  `monad` is set.
- `tests.nix` holds the unit tests of the slice. It is not a module:
  `tests/default.nix` lists it, so a new one is added there.
- `vm-test/`, where a slice has one, tests what only a whole machine shows. Its
  `machines.nix` is a NixOS test, which `flake-modules/vm-tests.nix` lists. See
  Testing pyramid.
- `benchmark/`, where a slice has one, measures what its settings gain. Its
  `machines.nix` is a NixOS test and not a module of a machine:
  `flake-modules/benchmarks.nix` lists it. See Benchmarks.

### The host contract and the hosts

- `contracts/host/default.nix` declares `monad.host` as a closed submodule.
  Every option has a description.

  | Field | Type | Written in |
  | --- | --- | --- |
  | `name` | `uniq str`, the folder name | `hosts.nix` |
  | `facter` | `uniq path`, the path of `facter.json` | `hosts.nix` |
  | `stateVersion` | `str`, not newer than the pinned nixpkgs | `host.nix` |
  | `timeZone` | `strMatching`, `UTC` or `Area/City` | `host.nix` |
  | `role` | `attrTag`, one variant per file of `roles/` | `host.nix` |

  The contract holds only what every host has. There is no `system`: the
  facter module of NixOS sets `nixpkgs.hostPlatform` with `mkDefault` from
  the report. There are no disks: they are a setting of the workstation
  role, because the server has another structure (the user decided).
- `name` and `facter` are `lib.types.uniq`, so a host file that sets them
  fails, even with the same value. Without `uniq`, `str` and `path` accept
  equal definitions from two files without a word; only different values
  conflict (verified). Each field has one owner, and `uniq` enforces it.
- `stateVersion` is the release of the first install, so its type refuses one
  newer than `lib.trivial.release`. NixOS checks its format only. It is a type
  and not an assertion: home-manager reads the value too, and its own error
  came first, without the name of our field.
- The contract reads the whole host with `builtins.deepSeq` in an assertion,
  role settings included. A type is checked only when its value is read,
  and the device of a disk is not part of the toplevel: without the
  `deepSeq`, a `/dev/nvme0n1` passed.
- The repository is public, so a `facter.json` says what a machine is made
  of, never which machine it is. `contracts/host/redact.nix` is the one rule
  of what tells a machine from another of the same model. It drops:
  - every `serial`: disks, monitors, webcams, USB devices, network cards;
  - every string that starts with `/dev/`: the `by-id`, `by-uuid` and
    `by-label` names carry serials, UUIDs and labels the user chose;
  - every string with a MAC in the name of a network interface (`enx…`, a USB
    adapter);
  - the whole `smbios`, where the vendor writes free text.

  The filter applies the rule, and an assertion of the contract refuses a
  report that the rule would still change, so `task check` fails however the
  file was written. Run it before a push: in CI the report is already public.
- Nothing reads what `redact.nix` drops: NixOS and monados read models,
  drivers, CPU features and the RAM. Verified on the pinned nixpkgs with the
  60 reports found on GitHub: filtered, they hold no serial of a device, no
  UUID and no MAC, and the 49 that monados can evaluate give the same toplevel
  as before. For vader the format script of disko is the same too.
- A host file is plain data: the value of `monad.host`, not a NixOS module.
  A complete workstation host, in the canonical form the installer writes
  (keys sorted, attribute sets nested):

  ```nix
  {
    role = {
      workstation = {
        audio = "saving";
        battery = true;
        bluetooth = "saving";
        desktop = "hyprland";
        disks = {
          bulk = null;
          main = {
            device = "/dev/disk/by-id/nvme-…";
            holds = [ ];
            type = "nvme";
          };
        };
        hibernation = false;
        keyboardLayout = "ch";
        user = "alice";
        wifi = "saving";
      };
    };
    stateVersion = "27.05";
    timeZone = "Europe/Zurich";
  }
  ```

- So a host can set only contract fields. Anything else is rejected, for
  example "The option `monad.host.desktop' does not exist". This is what
  makes the host choose only through its role. A host written as a module
  could set any NixOS option and bypass the roles.
- One host is one machine at a time. Reinstalling a machine reuses its host
  folder: the installer keeps `host.nix`, completing it when something
  is missing or does not match the machine, and rewrites `facter.json`.
- vader is a placeholder for a future machine (the user decided). Its
  `host.nix` holds fictitious data, so the whole `monad.host` namespace
  can be seen: the main disk `/dev/disk/by-id/nvme-vader-main` (`nvme`,
  holding `ai` and `vms`) and the bulk disk
  `/dev/disk/by-id/ata-vader-bulk` (`hdd`, holding `data` and `gaming`),
  which match no real disk, `hibernation = true`, `battery = false` and
  the user `vader`. Its `facter.json` is a placeholder too: a real
  report (format `version` 1) of the pinned nixos-facter 0.4.4, taken in a
  throwaway QEMU VM with `-cpu qemu64,+aes`, 16 GiB of RAM and no disk, so
  it holds only virtual hardware (QEMU, SeaBIOS), and filtered like any other.
  With them the toplevel
  and the VM of vader evaluate, with no warnings and no failed assertion.
  The real choices and report replace them when the machine exists. Never
  fill its data from the machine monados is developed on: that machine must
  not be touched.

### Roles: exactly one per host

- `monad.host.role` is a `lib.types.attrTag`: it must hold exactly one key,
  and that key must be a declared role. Zero roles, two roles, an unknown
  role and an unknown setting are all rejected. A role without settings is
  selected as `role.server = { };`. No setting of the workstation has a
  default (the user decided), so every one is stated, even when it is
  `null`, `false` or `[ ]`.
- The contract declares `role` as `attrTag { }`. Each file in `roles/` adds
  its own variant by declaring `options.monad.host` again: declarations
  merge, and so do the `attrTag` variants. `roles/workstation.nix`:

  ```nix
  {
    config,
    lib,
    options,
    ...
  }:
  let
    cfg = config.monad.host.role.workstation or null;
  in
  {
    options.monad.host = lib.mkOption {
      type = lib.types.submodule {
        options.role = lib.mkOption {
          type = lib.types.attrTag {
            workstation = lib.mkOption {
              description = "Workstation. Every setting but `audio`, `bluetooth`, `desktop`, `keyboardLayout`, `user` and `wifi` shapes the disks at install: changing one later needs a reinstall.";
              type = lib.types.submodule {
                options = {
                  audio = lib.mkOption { inherit (options.monad.audio.mode) type description; };
                  disks = {
                    main = lib.mkOption { inherit (options.monad.disks.main) type description; };
                    bulk = lib.mkOption { inherit (options.monad.disks.bulk) type description; };
                  };
                  hibernation = lib.mkOption {
                    inherit (options.monad.disks.hibernation) type description;
                  };
                  battery = lib.mkOption {
                    inherit (options.monad.disks.battery) type description;
                  };
                  bluetooth = lib.mkOption {
                    inherit (options.monad.bluetooth.mode) type description;
                  };
                  desktop = lib.mkOption {
                    inherit (options.monad.desktop.compositor) type description;
                  };
                  keyboardLayout = lib.mkOption {
                    inherit (options.monad.keyboard.layout) type description;
                  };
                  user = lib.mkOption { inherit (options.monad.users.name) type description; };
                  wifi = lib.mkOption { inherit (options.monad.network.wifi) type description; };
                };
              };
            };
          };
        };
      };
    };

    config = lib.mkIf (cfg != null) {
      monad = {
        audio = {
          enable = true;
          mode = cfg.audio;
        };
        bluetooth = {
          enable = true;
          mode = cfg.bluetooth;
        };
        boot.enable = true;
        desktop = {
          enable = true;
          compositor = cfg.desktop;
        };
        disks = {
          enable = true;
          inherit (cfg.disks) main bulk;
          inherit (cfg) hibernation battery;
        };
        firmware.enable = true;
        graphics = {
          enable = true;
          inherit (cfg) battery;
        };
        home.enable = true;
        keyboard = {
          enable = true;
          layout = cfg.keyboardLayout;
        };
        memory.enable = true;
        network = {
          enable = true;
          inherit (cfg) wifi;
        };
        nix.enable = true;
        persistence.enable = true;
        power = {
          enable = true;
          inherit (cfg) battery;
        };
        users = {
          enable = true;
          name = cfg.user;
        };
      };
    };
  }
  ```

- Role settings are plain data (bool, enum, string, or a submodule of
  them). The `deepSeq` of the contract reads them, so a wrong setting fails even before a role
  uses it. A role maps its settings to the options of the modules; a module
  never reads a role.
- Every setting of the workstation is passed to a module as it is, so the
  role takes the type and the description from the option of that module:
  `inherit (options.monad.disks.main) type description;`. The type is
  written once, in the slice that uses it. nixpkgs does the same, for
  example `inherit (options.services.ntp.servers) description;` in
  `openntpd.nix` and `type = options.nixpkgs.pkgs.type;` in `qemu-vm.nix`.
- `disks` in the role is a group of options, not a submodule: a missing
  `disks` then fails with its full path, "The option
  `monad.host.role.workstation.disks.main' was accessed but has no value
  defined".
- A setting that shapes the disk, such as `hibernation` or `holds`, is
  read when disko formats. Changing it later does not change the disk, so
  the description of the role says so; it stays in `host.nix` with every
  other choice.
- Exactly one role matters because the disko layout depends on the role.
  Only the workstation turns `monad.disks` on. The server has no disks and
  no layout yet, so a server host does not evaluate ("The ‘fileSystems’
  option does not specify your root file system").

### core

- `profiles.nix` imports the `minimal` and `perlless` profiles of nixpkgs and
  sets `system.forbiddenDependenciesRegexes = lib.mkForce [ ];`. The minimal
  profile turns every documentation off, man pages included. perlless keeps
  the boot free of Perl, but its `forbiddenDependenciesRegexes = [ "perl" ]`
  also refuses every package that needs Perl (git, Firefox, GNOME). The
  option is a list, and lists concatenate, so only a priority can empty
  it: this is why `mkForce` is there (principle 6). perlless also turns
  GRUB off, the default boot loader of NixOS, and userborn on.
  `services.userborn.importLegacyState = false` drops the service and the
  package that import the accounts of the old Perl script, which no
  machine of monados ever ran.
- `hardware.nix` sets `hardware.facter.reportPath = config.monad.host.facter;`.
- `identity.nix` maps the contract to NixOS: `networking.hostName`,
  `system.stateVersion` and `time.timeZone`.
- The time zone is a field of the contract: every machine has one, a server
  too, and it works the same way on all of them. The type refuses a name
  that cannot be a zone (`zurich`). A well-formed one that does not exist
  (`Europe/Zurigo`) is caught by a derivation in `system.checks`, when the
  toplevel is built: NixOS does not check it, and `/etc/localtime` would
  point at nothing. Only a build can see the files of `tzdata`: reading
  them at evaluation would build during the evaluation.
- `vm.nix` is `task run`: the whole machine on virtual disks, with its
  partitions, its encryption, GRUB, Plymouth and the login (the user decided;
  before, the VM started the kernel directly and read the programs of the PC).
  - It belongs to no role: it reads the disks from `disko.devices` and the
    accounts from `users.users`, so it works for every host that has a layout.
  - `diskoImagesScript` of disko installs the host, with its own format script,
    and QEMU starts it. Only four things differ from the machine: disks of 1 TB
    that take the space they use, the drivers of QEMU
    (`profiles/qemu-guest.nix`), the password of the disks and the one of the
    accounts. Both are `disko`. The hash has a fixed salt, so it is the same at
    every build (principle 5); it protects nothing.
  - The disks are in `~/.cache/monados/vm/<host>`, about 1.6 GiB for vader, and
    are installed again when the script of disko changes, so when anything in
    the host does. It takes under 2 minutes with KVM. A lock (`flock`) makes a
    second start wait for the install of the first: without it, one of the two
    failed (tried).
  - `-snapshot`: what the VM writes survives a reboot inside it, and is lost
    when it stops. So every start is a first boot.
  - Two workarounds, by principle 8, rest on internals of disko that an update
    can change. Both then stop the command with an error:
    - `testMode`, an option marked internal, gives LUKS the password `disko`
      without asking. The supported way is another key in the LUKS settings
      (`imageBuilder.extraConfig`), so not the layout of the machine;
    - `efivars.fd`, a file of the build of disko, is kept with the disks: the
      entry of GRUB is written there. The documented way is
      `efiInstallAsRemovable`, so not the GRUB of the machine.
  - When sops brings the password of the accounts, the VM needs another way to
    set it: today it writes the file of `hashedPasswordFile` on the disk.
  - `task test:host` starts it for every host, so an update that breaks it is seen
    before the release (see Testing pyramid).
  - The install runs as the user and not as a Nix build (`diskoImages`): the
    builders of Nix may lack the access to `/dev/kvm`, as on the PC monados is
    developed on, and it then took almost 8 minutes; and each change would
    leave 1.6 GiB in the store.
  - Verified without a window, with vader and with a second host made for the
    trial (one SSD, another user and layout, no hibernation): the menu, the
    passphrase, the login, no failed unit, and a file kept after a reboot.

### The installer ISO

  | File | What it holds |
  | --- | --- |
  | `default.nix` | the index |
  | `hardware.nix` | the drivers, and the firmware of the graphics cards and of the network cable |
  | `image.nix` | the format of the image |
  | `network.nix` | the cable, with DHCP, and the firewall |
  | `nix.nix` | Nix with flakes, and Git |
  | `offline.nix` | what a host needs to be built without a network |
  | `program.nix` | the installer, and what it must know of the repo |
  | `recovery.nix` | what opens the disk of a machine that does not start |
  | `reference.nix` | the machine whose system is in the ISO; not a module of the ISO |
  | `reference.json` | its hardware, read like the `facter.json` of a host |
  | `session.nix` | `root`, logged in without a password |
  | `squashfs.nix` | the workaround for the program that compresses the ISO |

- One ISO installs every host, new or not, without a network (the user decided).
  It always installs the version it holds, even with a network, so what was tried
  is what is installed. After the first boot `nh os switch` brings the machine up to
  date (see "From a change to the machines").
- `task iso:build` builds it and prints its path. It reads the flake through
  `git+file://` and not `path:`, because the ISO holds the whole repo and not
  only `monados/`. A file that Git does not track is not in it.
- It weighs 1960 MiB, against 430 without the systems. A file of a GitHub
  release must be under 2 GiB: hence `xz` and the firmware slice.
- `reference.nix` is a workstation with every card, both makers of processors,
  two disks and hibernation. Its system is in the ISO whole. A real host differs
  from it in a few small files, built on the spot: about a hundred derivations,
  in a few seconds.
- Its hardware is a file of the repo and not a `builtins.toFile`. `flake:check` runs
  with `--no-build`, which writes nothing in the store, so a file made while
  evaluating cannot be read. In a string that only a build reads, `toFile` is fine.
- Building them needs tools that are in no system. `offline.nix` lists them, and
  adds every program of the reference by itself, so a new one needs no change
  there. When an update of nixpkgs needs another tool, `task test:iso` fails and
  names it.
- One reference and not two, with and without hibernation: each has an initrd of
  51 MiB. `zram-generator` is in the list for the host without a swap file.
- `substitute = true` with no substituter: without a network Nix turns the copy
  between two stores off too, and `nixos-install` would build everything again.
- No Wi-Fi (the user decided): the installation needs no network.
- The firmware of the AMD and Intel graphics cards is there for `facter.json`:
  nixos-facter writes the drivers in use and the monitors they find (`int.c` and
  `pci.c` of its hwinfo), so a card whose driver does not start would be missing.
  The one of NVIDIA is not: it is about 100 MiB, and NixOS drops `nouveau` from
  the report (`facter/graphics/default.nix`).
- `enableRedistributableFirmware` takes a `mkForce`: `enableAllHardware`, which
  brings the drivers of every disk, sets it to `true`, with the firmware of
  every device.
- `helpLine` takes a `mkForce` too: the text of NixOS speaks of a manual that is
  not there.
- Workaround, by principle 8: `build.image` is the ISO of NixOS built with
  `usbBootable`, and takes a `mkForce` because `iso-image.nix` sets it too.
  `makeUsbBootable` has no effect unless `makeBiosBootable` is on, which brings
  `syslinux` and Perl into the ISO, and the perlless profile refuses Perl. Without
  it the image has no partition table: QEMU starts it from USB anyway, a real
  firmware may not. A test checks it. It goes when `makeUsbBootable` works alone.
- Workaround, by principle 8: `mksquashfs` 4.7.5 fails by chance when it looks for files
  that are the same (`xz uncompress failed with error code 9`), which made 1 ISO in 5 red
  in CI. `squashfs.nix` adds the two fixes of its author, which are in no release yet.
  - Tried on 6000 small files with many copies and 16 MiB of memory: 13 runs of 40 failed
    without the fixes, none of 40 with them.
  - It is an overlay: `make-iso9660-image.nix` takes a `squashfs-tools` and ignores it
    (tried), so an `override` has no effect. Only the ISO has it, not the machines.
  - It stops by itself with 4.7.6, and `unique` leaves out a fix that nixpkgs adds first,
    so an update never finds a patch that is already there. A note in the `README.md` of
    the root says when to delete it.
  - Rejected: `-no-duplicates`, the option of `mksquashfs` that avoids the fault. The ISO
    would grow by up to 70 MiB (measured on the copies alone), and it has about 80 left.
    Rejected: `-mem` and `-processors`, which make the fault rarer and do not remove it.
- `services.lvm` stays on: its package has the rules `cryptsetup` waits for, and
  without them the format of the disks never ends (seen in a VM).
- `root` has an empty password, and no service lets anyone in from the network.
- `installer/vm-test/` is its test, `task test:iso`: the real ISO, from a virtual
  USB stick, in a machine with 4 GiB of RAM and no network card. It refuses wrong
  answers, stops before the erase, builds the hosts of `hosts.nix`, is interrupted
  while it copies the system, installs again on the same two disks, and starts the
  installed system. It takes more than 10 minutes, so it runs in CI only (see "The
  release of the ISO").
- `hosts.nix` is there because the machine of the test has only a virtual card:
  AMD, Intel, a laptop with Intel and NVIDIA, and an old NVIDIA without AES.

### The release of the ISO

- Tested once, then published (the user decided), as NixOS does with its channels.
  `.github/workflows/monados.yml`, named monadOS, tests every commit that reaches `main`
  and keeps its ISO. `.github/workflows/monados-release.yml`, named monadOS Release, runs
  no test: on Sunday evening, or by hand, it publishes a commit that is already green,
  with the very ISO that was installed in the test. The same commit holds the same
  versions, so a second test would only add the chance of a red by accident.
- Rejected: the jobs of monadOS Release inside monadOS. One workflow would do two things,
  with some jobs skipped at every run, and a release would wait in line with the tests of
  the merges, which can take its place.
- monadOS has one job for each kind of test, all at once: the name of the red one says
  what is broken. They are "VM (slices)", "VM (hosts)", "ISO" and the five benchmarks,
  and they can only read. It is never started by hand (the user decided): "Re-run failed
  jobs" repeats a red one.
- "monadOS Gate" is green only when all the others are (the user decided), as `Gate` does
  for CI: one name says that a commit can be published. It has a name of its own, because
  GitHub knows a required check by its name only. It stops no merge: a pull request is
  merged long before monadOS ends.
- It runs after every merge, whatever changed (the user decided): no list of what can
  break a machine to keep right. The runners are free for a public repository. The one
  exception is a merge that changes only `docs/benchmarks/` and `benchmarks/results/`
  (the user decided): CI writes those files and no machine reads them. Without it the
  merge of a result would measure again and propose another one, without end.
- A run that started always ends, and of the merges that come meanwhile only the last
  one waits (the user decided): the changes of the others are in it. If a merge stopped
  the run before, many merges in a row would leave no commit green. The price: the last
  merge can wait for the whole run before its own, about 45 minutes.
- The job of the ISO keeps the files of the release for 14 days: two Sundays, so a
  release that failed can be started again.
- `scripts/release/choose` gives monadOS Release the last commit of `main` where both CI
  and monadOS are green, and the run that has its ISO. It is not always the last commit
  of `main`: one that is red, still runs or was not tested does not keep back the one
  before. When `stable` is already there, the rest is skipped and nothing fails. When no
  commit is green, it fails.
- A merge during a release changes nothing: the commit is already chosen. One release at
  a time.
- The five benchmarks are part of the green (the user decided), so what reaches the
  machines is what was measured, dependencies included. The price: a benchmark that is
  red by chance keeps its commit back, security fixes included, until "Re-run failed
  jobs" or the next green commit.
- The job of `test:host` raises the limit of open files first. `virtiofsd` shows the
  store to the machine that installs the host, and keeps every file it has read open:
  nixpkgs alone has 96000, and a runner of GitHub allows 65536. `test:host` refuses a
  limit lower than the one of the PC, 524288.
- `task release:build` writes the ISO and `SHA256SUMS`. It stops when a tracked
  file is not committed, or when the ISO has 2 GiB or more, the limit of GitHub for
  a file of a release. The ISO has about 80 MiB left.
- `task release:publish` checks the files against their checksum and the commit,
  then creates the release with the `gh` of the pinned nixpkgs. The tag and the ISO
  are named after the date and the commit: `monados-20261214.5127031a2b3c`. A commit
  that is already published is left as it is, and does not fail.
- Last, it moves the branch `stable` to that commit, through the API of GitHub and
  without forcing: an older commit is refused, and the task fails. A second attempt
  moves it when the first one stopped after the release.
- Only monadOS Release can create or move `stable`, and not the owner either (the user
  decided). The job that publishes acts as `monad-release`, a GitHub App of its own
  that can write contents and nothing else. Two rulesets of the repository:
  - `stable-branch-release` forbids everybody to create or update the branch, except
    `monad-release`, "Exempt" in its bypass list;
  - `stable-branch` has an empty bypass list, so it holds for `monad-release` too: the
    branch is never deleted or moved back, its commits are signed and in a line, and
    `Gate` and `monadOS Gate` are green on them. So GitHub refuses a commit that failed a
    test or a benchmark, even if `choose` had a mistake (the user decided).

  The second one names the two gates and not each test, so a new benchmark or another name
  for a job changes nothing on GitHub. A new job of `monados.yml` goes in the `needs` of
  `monadOS Gate`. If it is forgotten there, `choose` still sees it, because it wants the
  whole run green. A job that is skipped counts as green for a ruleset, and as red for the
  gate.

  The rules of `main` cannot be copied: a pull request would put on `stable` a commit
  that nobody tested, because the merge is a squash, and GitGuardian checks pull
  requests only, so it would be missing for good. The token of the workflow is not
  used: any workflow can ask for it, on any branch. The owner can still change the
  rules themselves; GitHub has no way to forbid that on a personal repository.
- It stops without `GH_TOKEN`, which only the workflow has. `gh` would otherwise use
  the login saved on the PC, and publish by accident an ISO that nobody has
  installed (the user decided).
- GitHub writes what changed since the last release, from the pull requests
  (`--generate-notes`), below our text on how to use the ISO.
- The signature is the one GitHub makes by itself for an immutable release: the
  tag, the commit and the files, which nobody can change afterwards. There is no
  key to keep. `gh release verify-asset` checks it. The setting is of the
  repository and is on; `release:publish` fails when it is not.

### Open points

- monadOS Release has not published anything yet, so `stable` does not exist, and
  until it does `nh os switch` fails on a machine. Not verified: that GitHub lets
  `monad-release` create `stable` and move it, and that `stable-branch` names
  `monadOS Gate`.
- GitHub refuses to release a commit whose workflows differ from those of `main`. It
  happens when the last green commit is older than a change to a workflow that is red or
  still runs: wait for its green, then start monadOS Release by hand.
- `monad-release`, its environment and the two rulesets of `stable` were made by hand on
  GitHub, by the user: no file of the repository holds them.
- GitHub promises 14 GB of disk to a runner
  and usually gives more; the build and the test take about 20.
- The check of the USB stick, the one of the room, the log and the second attempt
  have unit tests only, until that workflow runs.
- Not tested: a real machine, a real USB stick. If the screen stays black, the
  menu has "Options", then "No modesetting".
- Two machines stop at the build, before any disk is touched: a guest of
  VirtualBox, whose drivers are built from source, and the one laptop that
  nixpkgs lists for its camera (`8086:9A19`, subsystem `17AA:508B`). They need a
  network and a build by hand.

## Pinned Nix

- Every Nix that does work is the one pinned by a `flake.lock`. The Nix of
  the machine only bootstraps it:

  ```bash
  pinned_nix=$("${bootstrap_nix_bin}" "${NIX_FLAGS[@]}" build --no-link --print-out-paths \
    --inputs-from "path:${module_dir}" 'nixpkgs#nix^out')
  ```

  `^out` is needed (without it the man output is printed too). This writes
  nothing and never touches `flake.lock`, even a stale one. It is the same
  idea as `mise which` for the other tools.
- monados uses its own `flake.lock`. `tools/checks` has its own `flake.nix`
  and `flake.lock`, only to pin the Nix whose parser the lint runs.
  Renovate refreshes every `flake.lock` twice a day (`lockFileMaintenance`).
- Evaluating a `path:` flake whose lock is stale rewrites `flake.lock`
  ("warning: updating lock file"). So builds and evaluations pass
  `--no-update-lock-file`, and pinned tools are never run through a devShell
  or `nix run`.
- A `path:` flake includes untracked files; a `git+file:` flake does not.
- What passes on the PC must pass in CI (the user decided), and the PC remembers
  what CI does not have. So `flake:check` and `test:unit` read the repo through
  `git+file://`: a file never added to Git is an error on the PC too, with its name.
  `shallow=1` is for CI, which fetches the last commit only. `flake:check` also runs
  with `--store 'dummy://?read-only=false'`, an empty store in memory: what older
  evaluations left in the store of the PC does not help it, and the time is the same.
- Rejected: running everything in Docker, and pinning through a devShell.
- CI installs Nix with `cachix/install-nix-action`, pinned by commit.
- Every job prepares itself with `.github/actions/setup`: mise, the pinned tools and
  Nix. A job that starts a virtual machine asks for `kvm: true`, and one that needs no
  Nix for `nix: false`. What only one workflow does stays in that workflow, and not in
  an action (the user decided).

## Scripts and tasks

- A name says one thing, the same in the root and in every module (the user
  decided). The root runs the task of that name in each module that has it:

  | Task | What it does |
  | --- | --- |
  | `bootstrap` | installs the pinned tools |
  | `check` | every fast check; it changes nothing |
  | `fmt`, `fmt:check`, `lint` | the format and the linters |
  | `docs` | writes the generated documentation: here the reference of the options, in `tools/maps` the maps of `CONTRIBUTING.md` |
  | `test` | every test, the ones in virtual machines too: each `test:<kind>` |
  | `test:unit` | the unit tests, without a virtual machine |
  | `lock`, `lock:check`, `outdated` | the pinned versions |
  | `verify` | `check`, `lock:check` and `test:unit`; in the root `lint:commits` too, so what CI runs on a pull request |

- The short name runs all of its parts (the user decided): `test` runs each
  `test:<kind>`, `bench` each `bench:<name>`. A new part is added there too.
  A kind is named after what it tests, not after how long it takes (the user decided).
  `x:check` is the exception: it checks `x` and changes nothing. `check` runs the
  `<thing>:check` of the module, such as `docs:check` and `flake:check`.
  `iso:…` and `release:…` have no short name: nobody needs all of their parts at
  once.
- A task enters a Taskfile together with its script, never before (the user
  decided).
- `task` alone lists the tasks of the folder, in alphabetical order, so `test` is
  next to `test:unit`: Task cannot group them under a title. The includes are
  internal, so each list shows only its own.
- The root has only what concerns the whole repo (the user decided): a task of one
  module alone stays in that module.
- Only in the root: `annotate`; `lint:commits`, which `lint` leaves out; `commit`,
  which asks for the type, the scope and the subject with czg, and commits what is
  staged.
- Only in monados:

  | Task | What it does |
  | --- | --- |
  | `docs:check` | the reference of the options is in line; the root has none, because its `check` runs it |
  | `flake:check` | evaluates every host and the ISO, with `nix flake check` |
  | `run -- <host>` | installs a host in a virtual machine and starts it |
  | `update -- <input>` | updates an input of the flake |
  | `iso:build` | builds the installer ISO |
  | `release:build`, `release:publish` | the release of the ISO; only CI runs them |
  | `test:slice` | tests single slices, in virtual machines |
  | `test:host` | installs every host of `hosts/` in a virtual machine and uses it |
  | `test:iso` | builds the ISO and installs a host from it, in a virtual machine |
  | `bench`, `bench:<name>` | every benchmark, or one |

- `check` of monados runs the checks of the Go code of the installer, `docs:check`
  and `flake:check`. `fmt` and `lint` are about that Go code only: Nix, Bash, Python and
  the rest are checked by `tools/checks`, so by the root.
- CI runs `check`, `lint:commits`, `lock:check` and `test:unit` on a pull request, the
  four tasks of `verify`, from the root. The long ones of monados have a workflow of
  their own, which runs in `monados/`: each `bench:<name>`; `test:slice`,
  `test:host`, `test:iso` and `release:build` in monadOS, then `release:publish` in
  monadOS Release.
- The path of a script follows the name of its task: `test:host` is
  `scripts/test/host`, `flake:check` is `scripts/flake/check`. When a script both
  writes and checks, `x:check` is `scripts/x --check`. A task that runs others has
  no script.
- Every script follows one template; copy an existing one (`scripts/flake/check`,
  or `scripts/lock` for a `--check` mode):
  - a POSIX `sh` guard, a guard against being sourced, Bash 4.4 or newer;
  - `set -o errexit -o errtrace -o nounset -o pipefail -o noglob`,
    `shopt -s inherit_errexit`, `unset CDPATH`;
  - sysexits codes: `EX_USAGE=64`, `EX_UNAVAILABLE=69`, `EX_SOFTWARE=70`,
    `EX_CANTCREAT=73`, `EX_CONFIG=78`;
  - an `ERR` trap, `usage`, `die`, `usage_error`, `parse_arguments`, `main`;
  - every binary resolved with `type -P`, `readonly` everywhere;
  - `NIX_FLAGS=(--extra-experimental-features 'nix-command flakes')` and the
    pinned Nix bootstrap above;
  - `--check` modes change nothing, print a unified diff and exit 1 when
    something is not in line.
- `update` checks every input it is given against the root inputs of
  `flake.lock`: the pinned Nix only warns about an unknown input ("does not
  match any input of this flake") and exits 0. It reads the lock in a pure
  evaluation, `nix-instantiate --option pure-eval true --eval --raw --expr
  '{ lock }: …' --argstr lock …`: `nix eval` does not apply `--argstr` to
  an expression, so the old way needed `--impure` and `builtins.getEnv`.
- `monados/mise.toml` pins Go for the checks of the installer, with its
  `mise.lock`, as in `tools/monad-yamlfmt`. The program in the ISO is built with
  the Go of nixpkgs, so Renovate does not touch the `go` line of its `go.mod`: a
  version newer than the one of nixpkgs would not build.
- Scripts carry their license inside, after the first line.
- shfmt rules: `-ln bash -i 2 -bn -ci -s`, so 2 spaces and `>/dev/null`
  without a space. shellcheck runs with every check.

## Checks

- `task check` at the root must pass before anything is handed over.
- Nix lint (`tools/checks/scripts/nix/lint`): deadnix with
  `--fail --warn-used-underscore`, statix with every rule
  (`config/nix/statix.toml`), and the parser of the pinned Nix,
  `nix-instantiate --parse`.
  - The parser reads only `tools/checks/config/nix/nix.conf`, never the
    nix.conf of the machine (`NIX_CONF_DIR`, `NIX_USER_CONF_FILES=''`,
    `NIX_CONFIG=''`). That file sets `experimental-features =` (empty, so
    no `|>`) and makes `lint-url-literals`, `lint-absolute-path-literals`
    and `lint-short-path-literals` fatal. A warning while the lint reads
    that file rejects it, because Nix only warns about unknown settings.
  - The parser catches syntax errors, undefined variables (such as a
    missing `config` in the argument set) and duplicate attributes. It does
    not catch names hidden by `with`, wrong types, or `config = …` written
    inside `lib.mkOption` ("unexpected argument 'config'"). Those need
    evaluation.
- Nix format (nixfmt): an argument set that does not fit on one line is
  written one argument per line; `{ imports = [ ]; }` stays on one line.
- Licensing (REUSE): the license of a file is in one of three places.
  - Inside it, as an SPDX header, for every file that can hold a comment.
  - In `REUSE.toml`, for generated files (the locks, `docs/options.md`, the results
    of the benchmarks, each `facter.json`), which a header would put out of line with
    what generates them, and for `assets/`. There the license next to a file, if any,
    wins: for a font or an image of someone else.
  - In a `.license` file next to it, for the rest: a few JSON files.
- `task annotate` touches only the files that `reuse lint-file` finds without a
  license. REUSE knows a file by its name: it takes a script without an extension for
  an unknown file, one called `build` for a file of Bazel, and it writes a `.license`
  file next to a `nix.conf` that has its header inside. So the script asks first, and
  knows a script by its first line. Deleting every `.license` file and running it puts
  them back as they were. A new generated file goes in `REUSE.toml` before that. Its
  last line is `exit 0` because it may write the header into itself: Bash would go on
  reading from a file that has moved.
- `LICENSE` in the root is a copy of `LICENSES/AGPL-3.0-or-later.txt`: REUSE wants the
  second one, GitHub looks for the first one. REUSE ignores the copy.
- JSON is formatted by biome, with sorted keys; YAML by monad-yamlfmt and
  checked by yamllint.
- Python is formatted and linted by Ruff, on the whole repo
  (`config/python/ruff.toml`). `fmt` sorts the imports, then formats: Ruff has
  no single command for both.
  - Every rule is on, those in preview too. Four are off because the formatter
    (`COM812`), REUSE (`CPY001`) or the opposite rule (`D203`, `D213`) does the
    same work, and `RUF106` because it asks for the names of the rules.
  - The rules are written by code: 0.17.7 renamed some of them in a patch
    release, and Ruff only warns about a name it does not know.
  - The preview is on for the rules and off for the format, whose style can
    change at every patch: it would stop the updates of Renovate.
  - In monados no docstring is asked for (`D1`), because of principle 7. A
    benchmark is read by Nix and is not a package (`INP001`). The tests of the
    history use `unittest`, which Python already has, and not pytest (`PT009`).
  - The paths of `per-file-ignores` start from the current directory, so the
    scripts move to the root of the repo before they call Ruff.
- `select_json_files` in `tools/checks/scripts/json/fmt` and
  `tools/checks/scripts/json/lint` skips every `facter.json`, as it skips
  `.mise/locks`: nixos-facter does not sort its keys, and biome would become
  a second owner of a generated file.

## Documentation

- `docs/options.md` is the reference of every `monad.*` option, generated
  from their descriptions, committed, and checked by `task docs:check`
  inside the root `task check`. `task docs` writes it.
- `docs/default.nix` is a `callPackage` function
  `{ lib, nixosOptionsDoc, options }:` that returns the `optionsCommonMark`
  of `nixosOptionsDoc` for `options.monad` only. Each declaration is named
  by its path in monados and linked relative to `docs/options.md`.
  `docs/default.nix` must be the function itself: `imports` works only for
  NixOS modules, and `callPackage` on `{ imports = …; }` fails with
  "'functionArgs' requires a function". The generator lives in `docs/`, as in
  nixpkgs (`nixos/doc/manual`), home-manager (`docs/`) and nix-darwin
  (`doc/manual`).
- `flake-modules/docs.nix` evaluates a machine from
  `nixosModules.default` plus `_module.check = false`, and passes its
  `options` to `docs/`. That machine has no host, and the check of every
  definition would read `disko.devices`: disko defines `boot` from it, so
  the check reads the role, which has no value ("The option `role' was
  accessed but has no value defined"). nixpkgs evaluates its own manual the
  same way (`nixos/modules/misc/documentation.nix`). Without the check, no
  platform is needed: the output is identical with or without
  `nixpkgs.hostPlatform`.
- An option without a description fails the build ("option … has no
  description"). A default that depends on `config` needs `defaultText`.
- Rejected: installing a man page on the machines. The usual NixOS way links
  `/share/man` and pulls in the `-man` outputs of about 30 packages (about
  9 MiB, about 4000 pages); pointing mandoc's `man.conf` at our page alone
  works but adds machinery. The user decided Markdown only for now.

## Testing pyramid

1. Static: deadnix, statix, the parser. Done.
2. Unit: `task test:unit` of monados, inside the one of the root and so in the
   Test job of CI. `scripts/test/unit` runs nix-unit, from the pinned nixpkgs,
   on the `lib.tests` output of the flake. It takes less than 30 seconds. Done.
   - A test covers a rule of ours that can break: what a type or an
     assertion refuses, or a value derived from the data of a host. Never
     what NixOS does, nor a setting repeated word for word, nor what a type of
     nixpkgs refuses by itself, such as a value that is not in an `enum`.
   - A refusal is tested by its message (`expectedError.msg`, a regular
     expression), so a test never passes on another error.
   - The machine is built from `tests/host.nix`, never from a folder of
     `hosts/`, whose data belong to a real machine. Each test changes only
     what it is about. `test:host` is the exception: the real machines are what it
     tests.
   - A new test must fail when its rule is removed: check it once.
   - nix-unit has no `--no-update-lock-file`, and needs none: with `--flake`
     it refuses a stale lock and never writes it.
   - The history of the benchmarks is in Python, so its tests are too:
     `benchmarks/test_history.py`, which `scripts/test/unit` runs first, with
     the Python of the pinned nixpkgs.
   - The installer is in Go, with its tests next to its code.
     `scripts/test/unit` builds the package of the ISO, whose build runs them.
   - Rejected: `lib.runTests`, which cannot check the message of an error,
     and comparing the whole layout with a saved copy, which fails at every
     intended change.
   - Rejected: a coverage percentage. No tool was found that measures it for
     Nix: `addCoverage` of nix-unit only checks that a group of tests has the
     name of what it covers. Evaluating one host already reads almost every
     line, so the number would be high with nothing checked. What counts is
     that a test fails when its rule is removed.
3. Evaluation: `task flake:check` of monados, inside `task check` and so in the
   Checks job of CI. `scripts/flake/check` runs `nix flake check
   --no-build` with `abort-on-warn`, so every host and the ISO evaluate
   whole, and a failed assertion or a warning of NixOS fails. It takes less
   than 20 seconds. What only a build sees (`system.checks`, such as the time
   zone) is not covered. Done.
4. Build. Planned.
5. VM tests, in three kinds, each in a job of its own of the monadOS workflow (the
   user decided). All three have passed in CI.

   | Task | What it tests | Where it is |
   | --- | --- | --- |
   | `test:slice` | one slice: today disks and persistence | `modules/<slice>/vm-test/` |
   | `test:host` | every host of `hosts/`, whole | `core/vm-test/` |
   | `test:iso` | the installation from the ISO | `installer/vm-test/` |

   - They are for what only a whole machine shows: what reaches the hardware, what
     survives a reboot, how the slices work together. What an evaluation can see
     stays a unit test, and what one slice shows alone stays in `test:slice`.
   - The layout is the one of the benchmarks (see there): `vm-test/machines.nix`
     has the machines and `vm-test/steps.py` the steps. The test of a slice adds its
     line to `flake-modules/vm-tests.nix`; a new host is tested without a change.
   - The scripts build the tests and run them outside the Nix build: the
     builders of Nix may lack the access to `/dev/kvm`, as on the PC monados is
     developed on. They print the log of a machine only when its test fails.
   - `test:host` starts the machine of `task run`, without a window. It types the
     passphrase, logs in, and checks:
     - the system: no failed unit, `sudo` asks for the password, `/etc` is read-only,
       the firewall is on, and no TCP port is open to the network;
     - the person: the login on the screen, the layout of the keyboard, Hyprland with
       a monitor, PipeWire with a sound card;
     - after a reboot: `/` and the home are empty, what is persistent is there, and
       the machine has the same `machine-id`.
   - `test:host` does all of its checks and then names every one that failed: a start
     takes minutes, so stopping at the first would cost a run for each fault.
   - `test:host` types with the US layout: QEMU sends the position of a key, not its
     letter. So it first compares the layout of the console with the one of the host.
   - A virtual machine has no Wi-Fi, no Bluetooth and no real graphics card: those
     are seen only on the real one.

## From a change to the machines

- Three speeds, so each new test has its place (the user decided):

  | Workflow | When | What it stops when it is red |
  | --- | --- | --- |
  | CI | every pull request, and after every merge | the merge into `main`, and `stable` |
  | monadOS | after every merge | `stable`, which moves to the last green commit |
  | monadOS Release | on Sunday evening, and by hand | nothing: it publishes, and `stable` stays where it is |

- In a pull request a new push stops the CI of the one before. On `main` each commit has
  a CI of its own, which nothing stops (the user decided): `stable` wants `Gate` green
  on the very commit that is released, and not on the last one.
- One rule says where a test goes: without a virtual machine in CI, with one in
  monadOS (the user decided). nixpkgs does the same: its pull requests run no
  test of NixOS, and `nixos-unstable` moves only after them. The price: a fault that
  only a virtual machine shows can enter `main`. It is seen after the merge, and
  `stable` does not move.
- `stable` is the branch the machines update from. It is a pointer to the last
  release and nobody works on it, as `nixos-unstable` of nixpkgs, which moves only
  after the tests of NixOS. Work still goes on a short branch and into `main`.
- Renovate updates `main` only. It waits 7 days before it takes a new version of a
  tool or of an action. It does not wait for nixpkgs, because `nixos-unstable` is
  already tested. Then `stable` takes all of it at the next release, so within a
  week.
- A fix that cannot wait: merge it, wait until monadOS is green, then start monadOS
  Release by hand.
- `test:host` builds and starts every host of `hosts/`, so `stable` moves only to a
  commit where they all work. What no test does is the update itself, from the
  release before to the new one.
- The map of every workflow is in `CONTRIBUTING.md`, next to the one of the commands.
  Both are drawn from the workflows and the Taskfiles by `tools/maps`: `task docs` of
  the root writes them, and its `task check` fails when one is not in line (the user
  decided). So a new task or a new workflow needs that command too.

## Benchmarks

- A benchmark is not a level of the pyramid: it measures what the settings of a
  slice gain over the default of NixOS or of disko, and it is in neither
  `task check` nor `task test`, because it takes minutes and its numbers move.
  It fails only when a setting has lost its effect.
- A measure has a reason: either a value of ours changes it, or it is one of
  the basic measures of that hardware (the user decided).
- A slice has one benchmark at most, with the name of the slice (the user
  decided): the Wi-Fi is a part of `network`.
- Each benchmark is apart from the others (the user decided): its NixOS test
  in `modules/<slice>/benchmark/`, its script `scripts/bench/<name>`, its task
  `bench:<name>`, its page `docs/benchmarks/<name>.md`, its history
  `benchmarks/results/<name>.jsonl`, its job and its pull request. `task bench`
  runs them all, in more than an hour. A new one adds its line to
  `flake-modules/benchmarks.nix`, to `bench` and to the list of
  `.github/workflows/monados.yml`, and an empty history. They share
  `benchmarks/history.py` (see History) and the workflow,
  `.github/workflows/monados-benchmarks.yml`.
- `docs/benchmarks/` holds only the pages, so who opens it sees what there is to read
  (the user decided). The code and the histories are in `benchmarks/`, as `tests/` holds
  what the tests share; disko keeps its `docs/` the same way. `benchmarks/results/` holds
  only generated files. They are not in the folder of the slice, which a person writes.
- The page and the history are in two folders, so the artifact that carries them from
  one job to the other starts from the folder they share, `monados/`: the job that
  proposes unpacks it there.
- The script builds the driver of the test and runs it without a window,
  outside the Nix build: as a derivation, a second run would only return the
  stored result. Nothing is measured without KVM, so it stops when `/dev/kvm`
  is missing. `XDG_RUNTIME_DIR` is a folder of that run, because the driver
  keeps its state there and two runs would share it.
- The machines take the slices and not a host. `lib.version` names the revision
  of nixpkgs; a NixOS test replaces `system.nixos.version`. The kernel is the
  default of NixOS, as on the hosts today: when a kernel is chosen, the
  benchmarks must get it too.
- The test is two files (the user decided): `machines.nix` has the machines, and
  `measures.py` what is measured and the table. Nix reads the second as it is,
  with `builtins.readFile`, and adds one line that calls its
  `main(driver, machines)`. So nothing of Nix is written in the Python: what it
  needs to know, the versions and the settings, is in `benchmark.json` in the
  `/etc` of the machine.
- `main` receives the driver and the machines, in two groups for the network: the
  driver of NixOS defines them as global names, which no linter can check in the
  file alone. A failure is a `raise AssertionError`, and not an `assert`, which
  Ruff refuses.
- The driver checks the types of the script with ty, but only when it is built,
  so after the merge. `task check` finds a syntax error, an unknown name or a
  missing type, and not a method that does not exist.
- CI: the five benchmarks run after every merge, all at once, and never by hand (the user
  decided). A result depends on the kernel and on the packages as much as on the slice,
  so it is measured on each commit that can be published. The price: a change that makes
  a result worse is seen after its merge.
- `.github/workflows/monados-benchmarks.yml`, named monadOS Benchmarks, measures one
  benchmark, with `task bench:<name>` in `monados/`, shows the table in the summary of the
  run, and then proposes its result. monadOS calls it once for each: one that fails does
  not stop the others, whose results are still good (the user decided).
- Rejected: monadOS Benchmarks with a start of its own after a merge. Of several merges
  each of the two workflows would test other commits, and only one that is green in both
  can be published. Rejected: the same two jobs inside `monados.yml`: a job cannot wait
  for one element of a matrix only, so every result would wait for the longest benchmark.
- CI keeps the pages and the histories up to date (the user decided): when a benchmark is
  within its limits, its "Propose the result" job opens a pull request with the new page
  and history, which merges by itself once `Gate` passes. Out of the limits the run
  fails, and both files keep the last good result. The pull request changes only those
  two, which do not start monadOS.
- A result is proposed as soon as its measure ends, and not when all of them have, nor
  with the release (the user decided): monadOS Release only publishes. The pages of
  `stable` are older than its commit, because the numbers of a commit can only enter a
  later one.
- A proposal that fails does not make monadOS red (`continue-on-error`): the result is
  only missing from the page.
- `main-branch` wants a pull request up to date with `main`, and the auto-merge of
  GitHub does not update it: of two open together, the second one stays behind. So
  the jobs that propose are in one concurrency group: one that comes while another is
  open waits until that is merged, under 2 minutes in the two seen. `queue: max` makes
  them wait in line: without it GitHub keeps one job waiting for each group, and cancels
  it when another comes. `actionlint` does not know that key yet, so its configuration
  leaves it out for this file; it goes when a new version knows it.
  When something else is merged meanwhile, the job updates the branch of its pull
  request, and `Gate` runs again. A result that is not merged within 8 minutes lets
  the next one go, and waits for "Update branch" or for the next run. It happens when
  the workflows changed meanwhile, because `monad-bench` may not write them.
- A benchmark that failed has no result, so its proposal is skipped.
- The pull request is opened by `monad-bench`, a GitHub App of its own (the user
  decided): `monad-deps` is for the dependencies only, and its key can also
  change the workflows. `monad-bench` can write contents and pull requests, and
  nothing else. With the `GITHUB_TOKEN` of the workflow CI would wait for an
  approval. The job that measures never sees its key: it hands the file over as
  an artifact of one day.
- `monad-bench` and `monad-deps` are "Exempt" in the bypass list of the ruleset
  `main-branch-review` (the user decided), so the auto-merge of GitHub does not
  wait for the review of the code owner. With "For pull requests only" it waits
  for good: that bypass counts only when the app merges by itself. The pull
  request, `Gate` and GitGuardian stay required by `main-branch`, whose bypass
  list is empty.
- So Renovate no longer runs again when CI finishes on its pull requests. When
  it opens two together, the second one falls behind `main` and waits for the
  next run, about 12 hours later, to be rebased.
- The private key of each GitHub App is a secret of its own environment, named
  after the app: `BENCHMARK_APP_PRIVATE_KEY` in `monad-bench`,
  `RENOVATE_APP_PRIVATE_KEY` in `monad-deps`, `RELEASE_APP_PRIVATE_KEY` in
  `monad-release` (the user decided). Only `main` may
  use these environments, so a workflow changed on another branch cannot read a
  key; as a secret of the repository it could. `deployment: false` keeps the list
  of deployments empty. The client IDs are not secret and stay variables of the
  repository. An environment that does not exist is created by the first run
  without any rule, so it comes before the workflow that names it.
- `create-pull-request` makes the commit through the API of GitHub, so it is
  signed, as the rules ask on every branch. `gh pr create` makes no commit.
- Bluetooth has no benchmark: the emulator of BlueZ 5.87 stores the
  interval of the page scan and never uses it to connect (`emulator/btdev.c`), so
  `fast` and `saving` would give the same time. It needs two real adapters.
- A NixOS test leaves the Internet reachable from its machines. Those of the audio,
  of the boot and of the cable have `restrictNetwork`, or the network slice would
  ask the real Quad9 and the real clocks.

### Audio

- `task bench:audio` takes about 10 minutes. Three machines: PipeWire as NixOS
  turns it on, `saving` and `fast`.
- The card is the `intel-hda` of QEMU: it opens and closes like a real one, so the
  waits are those of PipeWire and of the kernel. The pop of a card that wakes up
  and its battery need a real one.
- The person logs in on the console by itself: `rtkit` gives its priority only to
  a program of a real login.
- The wait for a busy processor is the mean of every turn of the threads that play,
  from `/proc/<pid>/task/<tid>/schedstat`, while 16 programs keep two processors
  busy. Not the longest one, `wait_max`: a single stall of the PC was enough to
  pass its limit, and cleared while a thread waits it counts from the start of the
  kernel (`proc_sched_set_task` in `kernel/sched/debug.c`).
- The first sound waits for the card to be among the outputs of PipeWire: played
  before, it was lost in 4 starts of 16, and the benchmark then waits until the
  limit of 20 minutes.
- The limits, each seen to fail when its rule is removed: the server is ready at
  the login, the threads wait less than 20 µs for a busy processor (about 3 with
  the priority, 50 or more without), the card sleeps with `saving` and not with
  `fast`.

### Boot

- `task bench:boot` takes about 3 minutes. Two machines with UEFI, whose
  graphics card has its driver outside the initrd: Plymouth as NixOS turns it on,
  and the slice.
- It measures when the passphrase is asked, from the power on, on the screen that
  QEMU photographs: the prompt is there when the screen stops changing, and a key
  typed then must change it. Nothing is typed before that: the key would be lost,
  and the machine would wait until the limit of 20 minutes.
- Only the question is there, without an encrypted disk, whose time does not
  depend on this slice. GRUB is not started either: its wait is a number in
  `loader.nix`.
- The limit, seen to fail without `UseSimpledrm`: the median of the slice is at
  least 2 seconds before the one of the default. It is the median, because on a
  busy PC one start of three can take twice as long.
- Power and graphics have no benchmark either (the user decided): a virtual
  machine has no turbo, no preference of the CPU, no measure of the consumption
  and no real graphics card, so the two profiles would give the same numbers.
  A benchmark that needs a real computer is not wanted, because CI cannot run it.

### History

- The page of a benchmark has the last result, and below it what changed over
  time: for each entry the settings, the versions, the measures added or
  removed, and the results that moved. The data are in `<name>.jsonl`, one line
  for each entry: a new one is added at the end and the others are never
  touched, so a small change every week still adds up to an entry.
- An entry is added only when something happened (the user decided). An entry
  for every run would be more than 50 each year, almost all the same:
  - a setting changed. Nix reads the settings from the evaluated machines, so
    nobody writes them by hand;
  - the list of the measures changed, or the next result would have nothing to
    be compared with;
  - a result moved by at least 10% that does not depend on the speed of the
    machine (`fixed`): space, fragments, the timers of iwd, yes and no. `least`
    is the smallest change that counts for it, in its unit.
- The other results never open an entry. They are compared through their
  difference from the default of the same run, and only with a run on the same
  processor. The disks measured in CI and then on a PC, with `@root` as the only
  change, differed by 10% or more in 20 results even against the default, and in
  none of the `fixed` ones.
- The limits of `lost_effects` are another thing: they fail the run.
- When the settings and the kernel changed together, the entry shows both: the
  benchmark cannot tell which one moved a result.
- `history.py` is a Python package that `flake-modules/benchmarks.nix` gives to
  the driver with `extraPythonPackages`, so ty checks its use too.
- The script gives it the commit with `BENCHMARK_COMMIT`, from `git describe`:
  through `path:` the flake has none. A `-dirty` one is a run on changes not
  committed: do not commit its entry, CI writes its own after the merge.
- JSON Lines and not JSON: adding an entry adds a line, and biome, which
  formats `*.json`, does not become a second owner.
- The first entry of the disks and of the network was made once from the results
  of CI on `383c6d5`, the only ones kept before the history, with the settings of
  that commit. It has the medians only, its processor was not recorded, and the
  one of the network has the Wi-Fi only.

### Network

- `task bench:network` takes about 25 minutes: more than 10 are the default of
  iwd, which looks for a lost network every 5 minutes.
- By cable there are two machines, the default of NixOS and the slice, and a third
  one that answers as the Internet: the resolver, the clocks and a far server. Its
  names and addresses are read from the other two. Its certificates are made for
  the test and valid from 2020: NTS refuses one that is not valid yet for the
  clock of the machine.
- What each measure by cable is there for:

  | Measure | Setting |
  | --- | --- |
  | names | the cost of `DNSOverTLS`: after a silence the connection is opened again |
  | clock one hour ahead | the cost of chrony: without NTS it takes the same 5 seconds |
  | false clock | NTS: the clocks of the network start to answer one day ahead |
  | upload to a far server | the maximum of `tcp_wmem` |

- By Wi-Fi there are three machines: NixOS with iwd and networkd, `saving` and
  `fast`. `saving` against NixOS is the cost of the privacy, `fast` against
  `saving` is the gain of the speed.
- Each of the three has three simulated radios (`mac80211_hwsim`). Two are in a
  network namespace with their access points, the DHCP server and the DNS
  server, so the packets cross the radio and not the loopback. A cable leads
  from there to a server in another namespace, through `netem`, which gives it
  the delay, the losses and the queue of a real line. The network card of QEMU
  is off: with it the uploads left the radio aside.
- What each measure by Wi-Fi is there for:

  | Measure | Setting |
  | --- | --- |
  | wait of a packet | `PowerSaveDisable` |
  | wait during an upload, upload on a lossy line | `bbr` |
  | lost network, worst case | `MaximumPeriodicScanInterval` |
  | host name, MAC, DHCPv6 identifier | `Anonymize`, `SendHostname`, `AddressRandomization`, `DUIDType` |
  | names looked up | Quad9 over TLS |
  | IPv6 link-local address | none yet: it is an open point of the network |
  | time to get an address, network away for a minute, moving to another access point | the basic measures of a Wi-Fi |

- The signal of an access point is `rx_rssi` in the debugfs of its radio. Both
  are on at the first connection, and the machine then moves about 5 seconds
  after the signal drops. In a trial with the second one turned on later it did
  not move within 32 seconds; the reason was not looked for. After each move
  the first access point is restarted: one that still believes the machine
  connected refuses it for a second (status 30 of hostapd).
- Not measured: the highest speed, which is the one of the simulator (about 250
  Mbit/s), and the larger send buffer, which gave no difference at that speed
  with a round trip of 100 ms: it is measured by cable.
- `DefaultInterface = "mac80211_hwsim"` is only in the benchmark: that driver
  turns the power saving off, unlike the kernel for a real card, and iwd would
  create the interface again and lose the value set by the benchmark.
- The limits, each seen to fail when its rule is removed: `fast` keeps the card
  awake, with 95 packets of 100 under 10 ms, and finds a lost network within 90
  seconds; `saving` and `fast` upload at 50 Mbit/s or more on the lossy line,
  and during an upload a packet waits 150 ms or less; the network sees neither
  the host name, nor the real MAC, nor the names looked up, and another network
  sees another MAC and another DHCPv6 identifier. The limit of 90 seconds was
  checked against the default, which takes 307. By cable the slice refuses the
  false clock, and uploads at 250 Mbit/s or more to the far server.

### Disks

- `task bench:disks` takes about 30 minutes. It formats each disk with the disko
  script built from `layout.nix`, so it always measures the layout in use, and
  with disko, LUKS and btrfs without options. Only `enrollRecovery` is off and
  the passphrase comes from a file: the recovery key waits for a person, and
  does not touch the speed.
- The type of the disk, AES and the battery give six sets of LUKS and mount
  options for the system disk, whatever the other settings. The scenarios are
  a desktop and a laptop with an NVMe, a SATA SSD, an HDD as the second disk,
  and a CPU without AES. The HDD without AES is left out, as rare.
- What each measure is there for:

  | Measure | Setting |
  | --- | --- |
  | space, writes and reads of the programs | `compress=zstd:1` |
  | game | no compression on `@gaming`, the sectors and the queues of LUKS |
  | written by reading | `noatime` |
  | VM image after random writes | no copy-on-write on `@vms` |
  | game save after random writes, on the HDD | `autodefrag` |
  | large file and CPU per GiB | the cipher, the sectors of 4096 bytes, the queues, `xxhash` |
  | random reads and writes of 4 KiB, latency | the basic measures of a disk |

- The NVMe is `null_blk` in memory, so the cipher is the limit and not QEMU. Two
  udev rules give it its names: the rules of systemd skip `nullb*`. The SATA SSD
  and the HDD are held by the `throttling` of QEMU. The CPU without AES is
  `qemu64`; NixOS has no option for it, only `virtualisation.qemu.options`.
- The same layout moves up to twice from one run to the next, so each runs three
  times, in turns, and the table gives a difference only when it is at least 10%
  and the three runs of a layout are all better or all worse: with three runs
  against three, one measure in ten passes the second test by chance. The memory
  is touched once before the first run, which was slower without it.
- The runs are kept by machine and by script: the default layout of the NVMe is
  the same script with AES and without, and its runs must not be mixed.
- The limits are only on what does not move: space of the programs, writes by
  reading, fragments of the VM image and of the game save, CPU to read without
  AES. Each was seen to fail when its setting is removed.
- Not measured: the models of `@models`, whose files are not in nixpkgs, the
  swap file and the unlock of the second disk after the boot.

### Memory

- `task bench:memory` takes about 4 minutes. Four machines with 2 GiB of RAM, one
  at a time: with a swap disk and without, each with the default of NixOS and with
  the slice.
- The program is fio on a tmpfs, which the kernel swaps like the memory of any
  program. fio makes data that shrink by a chosen amount and measures the waits,
  so there is no program of ours. The tmpfs belongs to its systemd unit: when the
  program is killed, its memory is freed and the machine goes on.
- 2560 MiB are enough to kill the program with zram at 50% of the RAM, and still
  fit in zswap. With 2800 zswap was full, and the writes were half of the default
  instead of almost none.
- The swap is a disk of its own, so what is written to it is only swap. A NixOS
  test turns every swap off with `mkVMOverride`: the one of the benchmark needs
  `mkOverride 5`, a higher priority.
- `vm.panic_on_oom = 0`: a NixOS test stops the machine at the first program
  killed for lack of memory, and here that is a result.
- The limits, seen to fail when zswap is off and zram at 50%: with data that
  shrink to a third, the swap disk gets at most half of the writes of the default,
  and the program runs without a swap disk. It must run with one too, because a
  killed program writes little: seen to fail on made-up results only.
- One run each: the writes with data that do not shrink went from 1003 to 1363 MiB
  between runs, so they have no limit.
- An entry of the history is opened by the writes with data that shrink to a
  third, and by a program that is killed or no longer is.

## Disks, facter and the installer

### What is chosen and what is measured

| Kind | Examples | Decided by | Lives in |
| --- | --- | --- | --- |
| Facts about the hardware | CPU has AES, RAM, drivers, disks present | the machine | `hosts/<name>/facter.json` |
| Everything chosen | role and its settings (for a workstation, the disks to install on, their type and what each holds, hibernation, battery), `stateVersion`, `timeZone` | the user, or the installer for them | `hosts/<name>/host.nix` |

The user decided: one file of choices per host, and no `install.json`. How
many disks to install on cannot be derived from the hardware, so it is a
choice in `host.nix`, and the layout follows from it. The disks are a
setting of the workstation role; the server will have its own structure.
The type of a disk and the battery are facts, but the pinned nixos-facter
does not report them: it has no rotational field, and it drops the SMBIOS
battery table ("currently not supported" in `pkg/facter/smbios.go`), so
they are settings, which the installer reads from `/sys`.

### Files of a host

- `host.nix`: everything chosen. Written by the user, or by the installer
  under the rule of principle 12. Writing it by hand in the canonical form
  (keys sorted, attribute sets nested) keeps a reinstall from changing its
  look.
- `facter.json`: the report of nixos-facter, run as root on the machine
  itself and filtered by `redact.nix` (see "The host contract and the hosts").
  There is one `facter.json`, the filtered one, for the machine, the repo and
  CI: the full report goes through a pipe and never becomes a file. By hand,
  from `monados/`, with the pinned nixos-facter and Nix:

  ```bash
  sudo "${facter}/bin/nixos-facter" \
    | "${pinned_nix}/bin/nix-instantiate" --option pure-eval true \
      --eval --strict --json \
      --expr "$(<contracts/host/redact.nix)" --arg-from-stdin report \
      >hosts/<name>/facter.json
  ```

  It replaces `hardware-configuration.nix`: NixOS reads it through
  `hardware.facter.reportPath`, the parsed report is
  `config.hardware.facter.report`, and NixOS sets `nixpkgs.hostPlatform`
  from it with `mkDefault`. Never edited; rewritten whole on every install.
- The filter is a workaround, by principle 8: nixos-facter 0.4.4 has no
  option for it. `--hardware` chooses what to probe, not what to write. It
  stops filtering when upstream has one, by the steps of the note at the top
  of the root `README.md`.
- `facter.json` is committed. CI evaluates every host from it, and so do the
  updates of Renovate; a flake in a Git repository does not see an ignored
  file; and a new report of the same machine can give another system: without
  one of its graphics cards, the graphics slice leaves its driver out.
- A host without its `facter.json` does not evaluate ("opening file
  …/facter.json: No such file or directory").

### The installer

- `installer/program/`: one program in Go, with no library but the standard one,
  built in the ISO (the user decided). `installer install <host>` installs a new
  host or one that is already in the repo; `installer prepare <host>` stops when
  its two files are written.

  | Path | What it holds |
  | --- | --- |
  | `cmd/installer/` | the command, and where everything is on the ISO |
  | `internal/command/` | how it runs another program |
  | `internal/installation/` | the steps, in order; `nix/` has the two expressions it gives to Nix |
  | `internal/interview/` | what it asks, and what it can tell by itself |
  | `internal/machine/` | the disks and the battery of the machine |
  | `internal/schema/` | the questions, as read from the ISO |
  | `internal/terminal/` | how it talks to the person |
  | `default.nix` | the package |
  | `schema.nix` | the questions, derived from the types of `monad.host` |

- The questions come from the schema: an option added to a role is asked without
  a change to the installer, with its description and its values. A type that
  `schema.nix` does not know is an error when the ISO is evaluated.
- The copy of the repo has a subvolume of its own, `@monad`, at `/persist/monad`
  (the user decided): the home stays clean, and `@persist` is `noexec`, so the
  scripts of the repo would not run there.

What it does, in order:

1. It copies the repo to `/root/monad`, where the two files can be written. A
   second run finds them there.
2. It runs nixos-facter, filters the report with `redact.nix` and rewrites
   `facter.json` whole, always. When there was one, it shows what changed, so
   a monitor that was off does not go unseen.
3. It checks `host.nix`, always, and rewrites it only when something is
   missing or does not match this machine.
4. It evaluates the host, and stops on an error before it touches a disk.
5. It builds the system and the script of disko in the RAM, before the format:
   an error then costs nothing. `prepare` stops before this step. Two more checks
   come before the erase:
   - the main disk has room for the system, `/boot` and the swap file
     (`monad.disks.reservedSize`). The size of the system is the one Nix measures,
     without the compression, so some room is left;
   - every file to install is whole on the USB stick: `nix store verify` reads them
     all again and compares their hashes.
6. It loads the layout of the keyboard of the host, `console.keyMap`, with
   `loadkeys`. The ISO has the US one: a passphrase set there with Y, Z or a
   symbol would be refused at the first boot.
7. It shows the model, the size and the name of every disk it is about to erase,
   and goes on only after the word `erase`.
8. It asks for the password of the person, twice. Only its hash is written, in
   `passwords/<name>` under `/persist`.
9. It runs the script of disko, which asks for the passphrase of each disk and
   shows its recovery key, then `nixos-install --system`.
10. It copies the repo, with the two files, to `/persist/monad`, gives it to the
    person, and prints how to tie it to GitHub: `git fetch`, `git reset` to the
    commit of the ISO, kept in `monad.revision`, then `git status` shows the two
    files. That commit must be on GitHub. No key of the user enters the ISO. It also
    says that `nh os switch` works from the first release that has the two files.

When it stops halfway, the same command starts again: `host.nix` is kept, and the
script of disko first closes what the attempt before left open.

It keeps a log in `/var/log/installer.log`, readable by `root` only: each step, each
program with its result, and its messages. A finished installation copies it to
the machine, at the same path. What the script of disko prints is not in it, because
it shows the recovery keys, nor is the password.

How it treats `host.nix`:

- No `host.nix`: it asks everything and generates the file. It asks the
  role first, then the settings of that role.
- Complete, and right for this machine: it uses it and does not touch it.
- Something missing: it asks only that, and rewrites the file whole, with the
  license it had.
- Valid but wrong for this machine, which evaluation cannot see:
  - a `/dev/disk/by-id/…` that does not exist here: it asks again;
  - the `type` of a disk, or `battery`, that does not match: it writes the
    right value, and says so. The same host can move to a machine with other
    disks, and a wrong `type` formats them with the wrong settings.
- It never asks for what it can tell by itself: `type`, `battery`, and the
  `stateVersion` of a new host, which is the release of the ISO.
- A `stateVersion` already there is kept; moving it on a reinstall is the
  user's choice.

How it reads the machine:

- The type of a disk: `TRAN` `nvme` of `lsblk` is `nvme`, another one with
  `ROTA` 1 is `hdd`, the rest is `ssd`. The stick of the ISO is not in the list.
- The battery: `type` `Battery` in `/sys/class/power_supply`, without the
  `scope` `Device` of a mouse.
- Always `/dev/disk/by-id/…`, never `/dev/sdX`: the order changes between
  boots. Take the link to the whole disk, not a `-partN`.
- Of the links of one disk, take `nvme-eui.…`, `nvme-uuid.…` or `wwn-…`: they
  name one disk only, like the others, without its model and serial, and
  `host.nix` is public. Not `nvme-nvme.…`: for a disk without an
  identifier the kernel builds that name from the serial, in hexadecimal
  (`wwid_show` in `drivers/nvme/host/sysfs.c` of Linux 6.18). When a disk has
  only names with its serial, the list says so.
- The path of the disk matters only when disko formats: the installed system
  finds its disks by partition label (`disk-main-system`).

The installer is optional, as in NixOS. Without it: write `host.nix`, run
nixos-facter through the filter, load the layout of the keyboard and write the
hash of the password by hand. Same files, same checks.

### The disks slice

- Every value of the layout is the user's, chosen by benchmark, and never
  changes without the user. `docs/benchmarks/disks.md` has the last measure. Every percentage below is against the default
  of disko (AES with 512-byte sectors, dm-crypt queues on, crc32c,
  `relatime`, no compression, no TRIM).

  | File | What it holds |
  | --- | --- |
  | `options.nix` | the schema: `monad.disks.enable`, `main`, `bulk`, `hibernation`, `battery`, `reservedSize`, which the layout computes and the installer reads, and the type of a disk |
  | `layout.nix` | `disko.devices`, and the assertions on the RAM and that the persistence slice is on |
  | `report.nix` | what the slice reads from the facter report: `aes` and `memoryBytes` |
  | `keys.nix` | where the key of the bulk disk is kept on the system |
  | `home.nix` | `@home` mounted in the initrd |
  | `crypttab.nix` | the line of the bulk disk in `/etc/crypttab` |
  | `initrd.nix` | the Adiantum modules the initrd loads on demand, without AES |
  | `root.nix` | `/` emptied at every boot |

- The layout needs four NixOS settings outside `disko.devices`, and each has
  its own file and its own condition: `home.nix` and `root.nix` (always),
  `crypttab.nix` (with a bulk disk), `initrd.nix` (without AES).
- The layout mounts under `monad.persistence.root`, the path the
  persistence slice owns: `@persist` there, `@home` and `@cache` below it.
  `@monad` is mounted at `monad.nix.repository`, which the Nix slice owns.
  `/persist` itself is marked `neededForBoot` by the persistence slice.
- `home.nix` sets `neededForBoot` on `@home`, whose mount point it reads
  from `disko.devices`. impermanence creates the persistent directories of
  a home at activation, in the initrd, under `/persist/home`. Without
  `@home` there, it creates them on `@persist` under the mount point, where
  `@home` hides them; systemd then creates the missing sources on `@home`
  as `root:root 0755`, so `/persist/home/<user>` is readable by every
  account instead of `0700` (seen in a VM).
- `report.nix` (a function `{ config, lib }`) and `keys.nix` (a function
  `{ persist }`) are values, not modules: two files of the slice import
  each, so AES and the path of the bulk key are written in one place.
  nixpkgs does the same (`import ./helpers.nix { inherit config lib; }` in
  `nat-iptables.nix` and `firewall-iptables.nix`). The path is shared by
  `layout.nix`, which copies the key there, and `crypttab.nix`, which reads
  it: two copies could drift, and `nofail` would hide the locked disk.
- No option of the slice has a default (the user decided), `bulk` included:
  a host states `bulk = null`, `holds = [ ]`, `false`. Every value goes
  through `declared`, a function in the `let` of `options.nix` that drops
  `emptyValue`, as nixpkgs does for `nonEmptyListOf` in `lib/types.nix`; it
  also wraps `substSubModules`, or the rebuilt type would lose it. Without
  it, a missing list or `nullOr` would be read as `[ ]` or `null` without a
  word, and a missing disk would fail as "The option `type' was accessed",
  without its path.
- A disk is `{ device; type; holds; }`:
  - `device` matches `/dev/disk/by-id/[^/]+` and does not end in `-partN`
    (`wholeDisk`). It is a type, not an assertion, because `disko --flake`
    never checks assertions;
  - `type` is `nvme`, `ssd` (SATA or USB SSD, eMMC) or `hdd`;
  - `holds` lists what the disk holds besides work, each kind at most once
    (`eachOnce`: `addCheck` with `lib.allUnique`). It may be empty on the
    main disk; on the bulk disk it is a `nonEmptyListOf`, because a second
    disk is formatted only to hold something.
- `monad.disks.bulk` has an `apply` that throws when its device is the
  device of the main disk. An `apply` runs on every path that reads the
  option, `disko --flake` included, where a NixOS assertion is never
  checked.
- The kinds of `holds`. Each gets a subvolume at `/persist/<dir>` on the
  main disk and at `/persist/bulk/<dir>` (with `nofail`) on the bulk disk,
  so the same kind can sit on both:

  | Kind | Subvolume | Compressed | Copy-on-write | Measured |
  | --- | --- | --- | --- | --- |
  | `ai` | `@models` | on an `ssd` only | yes | bf16 weights compressed load +22% on SATA, −25% on NVMe, −16% on HDD |
  | `data` | `@data` | never | yes | already compressed: −2…−7% of space, writes −22% when compressed on NVMe |
  | `gaming` | `@gaming` | never | yes | games compress by 2–7%; reads +22% (+32% on a second disk) uncompressed, against +10% (+8%) compressed |
  | `vms` | `@vms` | never | no | a 1 GiB image in 133191 extents with copy-on-write, 2 without |

- Work (code and documents) is always on the main disk, in `@home` at
  `/persist/home`: −63% of space, reads +17…+22%. The system subvolumes
  (`@root`, `@nix`, `@persist`, `@home`, `@monad`, `@cache`, `@snapshots`, and
  `@swap`) are
  compressed with `zstd:1`: the Nix store −50% of space, CPU per GiB
  written about −45%, at the price of −16…−19% on large writes.
- `compress=` is a mount option of the whole file system, so a kind that
  must not be compressed on a compressing file system gets
  `btrfs property set … compression none` in the `postCreateHook`
  (`properties`), and `@vms` gets `chattr +C`. The bulk file system
  compresses only when one of its kinds does (`bulkCompress`).
- LUKS (`luks`): LUKS2, `--sector-size 4096`, `--luks2-metadata-size 64k`,
  a recovery key (`enrollRecovery`). Without AES both disks use Adiantum
  (`--cipher xchacha12,aes-adiantum-plain64`): large writes +99%, reads
  +50%, CPU per GiB −64%. The dm-crypt queues:
  - `ssd` with AES: both queues bypassed (`bypassWorkqueues`), because the
    disk is slower than the CPU: Nix store reads +118%, writes +72%;
  - `nvme` with AES on a battery: only the write queue bypassed
    (`--perf-no_write_workqueue`), to save CPU;
  - `nvme` without a battery: the queues stay on: large files at the
    speed of the default (0/+6%) instead of −19…−25%;
  - `hdd`: no TRIM (`allowDiscards` only on SSDs), `autodefrag`: re-reads
    after random rewrites −26…−34% of time.

  disko opens the device once with `--persistent` when it formats it
  (verified in `lib/types/luks.nix` of the pinned disko), so these flags
  are stored in the LUKS2 header and hold at every boot, for the bulk disk
  unlocked through crypttab too.
- Adiantum in the initrd (`initrd.nix`): the modules are in
  `boot.initrd.availableKernelModules` under the names the kernel requests,
  `crypto-adiantum`, `crypto-nhpoly1305` and `crypto-xchacha12`, and none
  is preloaded. NixOS loads the LUKS ciphers the same way (`luksroot.nix`).
  kmod looks a name up among the modules before the aliases and stops at
  the first match, so `nhpoly1305` brings only the generic module, and
  `crypto-nhpoly1305` brings it with `nhpoly1305-sse2` and
  `nhpoly1305-avx2`. The kernel requests a module only when no algorithm of
  that name is registered (`crypto/api.c`), so a preloaded generic module
  (priority 100) keeps the SSE2 (200) and AVX2 (300) ones out, and the root
  is opened in the initrd, so for the whole boot. On demand, modprobe loads
  every module of the alias, those the CPU lacks fail with `-ENODEV`, and
  the highest priority wins. ChaCha and Poly1305 carry their SIMD code in
  `libchacha` and `libpoly1305`, which are dependencies already. Verified
  on kernel 6.18.67 and kmod 31, by building `system.build.modulesClosure`
  of a host without AES.
- btrfs: `-f --csum xxhash -L monad` (`-L bulk` on the bulk disk),
  `noatime`, metadata in two copies; an ESP of 4 GiB with
  `noexec,nosuid,nodev,nosymfollow`; `nosuid` and `nodev` on every subvolume
  but `@cache`, and `noexec` on `@persist`, `@snapshots` and `@swap`.
- `/` is on the disk, in `@root`, and empty at every boot (the user decided).
  Before it was in RAM: a file of 3 GB in the home filled its 2 GB, then nobody
  could write anything, and after a power cut a draft was lost.
  - `reset-root` runs in the initrd. It creates an empty subvolume and swaps it
    with `@root`; the old one stays as `@previous` until the next boot. It takes
    about 0.04 seconds, also with 100000 files in the old one.
  - NixOS has no option for it. It is the way documented by impermanence, which
    renames the old root and then creates the new one. With the swap
    (`mv --exchange`) there is a root at every moment, so a failure in between
    never leaves the machine without one.
  - It runs after `local-fs-pre.target`, so after a resume from hibernation.
    Before it, the disk would change under a system that still has it open,
    which can corrupt the disk: a test keeps the order. The time taken to type
    the passphrase does not matter: after 4 minutes `/` was still emptied.
  - `RemainAfterExit`: without it, when `sysroot.mount` required the service, it
    ran again with the root already mounted, and the system stayed on
    `@previous`.
  - `wantedBy` and not `requiredBy`: when btrfs has no space left even for its
    metadata, the swap fails and the machine starts with the old root. With
    `requiredBy` it stopped in the emergency mode of the initrd, which `root`
    locked cannot enter.
  - `enableStrictShellChecks`: shellcheck reads the script when it is built, as
    `task check` does for the scripts of the repo. It is an option of NixOS.
  - `vm-test/` checks it on a disk made by the format script of the layout,
    encrypted, with two reboots: what is in `/` goes to `@previous` and then
    away, and what is in `/persist` stays. It was seen to fail with a `reset-root`
    that stops before the swap. The machine has no GRUB and reads its programs
    from the PC: the whole install is tried by `task test:iso`.
  - One old root only (the user decided): a forgotten file is there at the next
    boot, and gone at the one after:
    `sudo mount --mkdir -o subvolid=5 /dev/mapper/system /run/disk`, then
    `/run/disk/@previous`. Of 129 configurations found on GitHub, 83 keep the old
    roots, most of them for 30 days.
  - `/tmp` is in `@root` too, so the RAM stays free (the user decided). systemd
    deletes what is there for more than 10 days, and the next boot the rest.
  - The generations do not depend on it: they are in `/nix`, and their kernels
    in `/boot`. In a VM the older of two was chosen in the menu of GRUB and
    started with an empty root.
- AES: `lib.all (cpu: lib.elem "aes" cpu.features) cpus`, with an assertion
  that the report lists a CPU. No `or` fallback: a missing field fails.
- The swap file is twice as large as the RAM (the user decided): the `phys_mem`
  resources of `report.hardware.memory`, rounded up to MiB (`swapSize`): suspend
  +194%, resume +110%. The size is used only by the format script of disko, never
  by the system, so a sum of zero is caught twice, with one message
  (`noMemory`): a NixOS assertion, so the host and `nix flake check` fail;
  and an `assert` in `swapSize`, because `disko --flake` builds
  `system.build.diskoScript`, not the toplevel, and never checks the NixOS
  assertions (verified in `cli.nix` of the pinned disko). Without
  hibernation the RAM is never read. The size is derived (principle 9),
  so the role setting is the bool `hibernation`.
- The file is also the swap of the machine when the RAM is full, and without
  hibernation there is none: the memory slice compresses in both cases. So at a
  hibernation it must hold what is already there and the copy of the RAM, and a
  page in zswap takes room in both. Without enough room the machine stays on, with
  its data. Tried in a VM with 2 GiB of RAM, one run each, on a swap partition:

  | Data in the memory | 1 × RAM, no zswap | 1 × RAM | 1.5 × RAM | 2 × RAM |
  | --- | --- | --- | --- | --- |
  | 1200 MiB | yes | yes | | |
  | 1700 MiB that do not shrink | yes | no | yes | yes |
  | 2200 MiB that do not shrink | no | no | yes | yes |
  | 2600 MiB that shrink to a third | no | | yes | yes |
  | 2600 MiB that do not shrink | | | no | yes |

- Hibernation: disko sets no `resume=` for a btrfs swap file, only
  `swapDevices` (verified in `btrfs.nix`). systemd 262.2 does the rest: at
  hibernation `systemd-sleep` computes the physical offset of the swap file
  on btrfs and writes the EFI variable `HibernateLocation`, and the initrd
  reads it at boot (`sleep.c`, `hibernate-util.c`). So there is no
  `resume_offset` to record, nor a need for `noresume`. With `resume=`,
  systemd would wait forever for a device that is missing
  (`hibernate-resume-generator.c`).
- The bulk disk is unlocked after the switch to the real root
  (`initrdUnlock = false`), from a key file kept on the encrypted main disk
  (`/persist/keys/bulk.key`, from `keys.nix`: generated in `/tmp` by the
  `preCreateHook`,
  added as a key, copied under `disko.rootMountPoint` by the
  `postMountHook`), through `/etc/crypttab` with
  `nofail`: the boot never waits for this disk (unlock on the boot path
  −23%). NixOS has no typed option for the crypttab of stage 2, only
  `boot.initrd.luks.devices`, so `environment.etc.crypttab.text` is the
  way; its type is `nullOr lines`, so lines from other slices merge. The
  device in the line is the `device` disko computes for the partition
  (`/dev/disk/by-partlabel/disk-bulk-bulk`), read from
  `disko.devices`, not written again.
- Tried by benchmark and rejected: models compressed on NVMe or HDD
  (slower, more CPU); `compress-force` (recompresses games and models,
  ignoring the property of the subvolume, +40% CPU on incompressible
  files); `--perf-high_priority` (p50 latency from 27 to 42 µs); single
  metadata (loses the spare copy of the metadata); `zstd:3` on HDD and
  `zstd:-3` without AES (the same space or worse than `zstd:1`, more CPU
  or more space).

### Open points

- Privacy: a disk with no `nvme-eui.…`, `nvme-uuid.…` or `wwn-…` link has only
  names with its serial, which `host.nix` would publish. The installer says so
  in the list of the disks; what to write then is not decided.
- nixos-facter has not been run through the filter on a real machine: the
  filter is tried on reports already written.
- Adiantum is tested in a VM only, with AES taken out of the facter report: the
  passphrase opened the disk and `/proc/crypto` listed
  `adiantum(xchacha12-lib,aes-aesni,nhpoly1305-avx2)`. A real CPU without AES is
  not tested.
- The empty `/` at every boot is tested in a VM only: an NVMe, an SSD and an HDD
  as the system disk, with and without a second disk, hibernation and AES. The
  disks are virtual, so the speed of `/` on an HDD is not known.
- Hibernation is not tested on hardware. Through `HibernateLocation`
  systemd waits at most 2 minutes for the device; whether that time
  includes the LUKS prompt is not verified.
- In a VM the machine comes back from the hibernation with its memory, and the
  watchdog of the chipset (`iTCO_wdt`) restarts it within 20 seconds, even when
  idle. The same happened with `/` in RAM. The timer restarts from 4 ticks (2.4
  seconds) instead of the 50 (30 seconds) set by the driver, which does not set
  them again after a hibernation (read from the register, and in the driver of
  Linux 6.18.67). A comment of the driver says that the firmware of a real
  machine stops this timer: to check on the first one, leaving it on for a minute
  after the resume. `task run` cannot hibernate, because of `-snapshot`.
- Not measured: an HDD as the system disk, the wear of the SSD, and the
  CPU saved in hours of battery.
- The programs that use `@models` and `@vms` (`OLLAMA_MODELS`, `HF_HOME`,
  the pool of libvirt) are pointed there outside disko, by the slice that
  installs them.
- Later phases: TPM.

## Persistence and users

### The persistence slice

  | File | What it holds |
  | --- | --- |
  | `options.nix` | the options |
  | `state.nix` | what always survives, the bind mounts of impermanence, the refusal of the paths that cannot be bound and of a root that is not mounted |
  | `etc.nix` | the read-only `/etc`, the assertions on what it needs, and the machine id |
  | `home.nix` | the workaround for the owners of the directories of a home, and the assertion that nothing goes through `home.persistence` |
  | `crashes.nix` | the memory of a crashed program, which is not kept |

- `modules/persistence/` is the only user of impermanence (pinned in
  `flake.lock`), through `environment.persistence.${root}` with
  `hideMounts`. Other slices say what survives a reboot through its
  options: `directories` and `files` (absolute paths) and
  `users.<name>.directories` (relative to the home; `lib.path.subpath.isValid`
  rejects `..`, which `pathWith { absolute = false; }` alone accepts).
- `monad.persistence.root` is `/persist`, read-only: the slice that uses
  the path owns it, and the disk layout mounts there, as
  `boot.loader.efi.efiSysMountPoint` is declared by the boot loader that
  uses the ESP. The slice marks it `neededForBoot`, so it never reads the
  disks slice.
- When nothing is mounted there, the error names the slice and the path. It is
  a `throw` in `fsType` and not an assertion: NixOS reads the type of every
  file system before the assertions, and stopped on an option that names
  nothing of ours. `mkOptionDefault` is the lowest priority, so any layout
  replaces it; nixpkgs does the same in `transmission.nix`.
- With the slice on, `/etc` is read-only (`system.etc.overlay.mutable =
  false`), and userborn keeps `passwd`, `group` and `shadow` in
  `/var/lib/nixos` (`services.userborn.passwordFilesLocation`). Always
  persisted: `/var/lib/nixos`, `/var/lib/systemd`, `/var/log` and
  `/etc/machine-id`.
- `Coredump.Storage = "none"`: by default systemd keeps the memory of every
  crashed program, with the passwords in it, in `/var/lib/systemd/coredump`,
  which survives a reboot. The journal still gets the stack trace (seen in a
  VM). systemd writes the memory to the disk for the moment it takes to read
  the trace (`coredump.conf(5)`). To debug one with `gdb`, set `external` and
  make it crash again.
- `/etc/machine-id` is bound by a systemd mount in the initrd, over the
  empty placeholder of nixpkgs (`etc-activation.nix`), and not by
  impermanence: its `mount-file.bash` runs `touch` on the target first,
  which fails on a read-only `/etc`, and the id changed at every boot. The
  release notes of NixOS 26.11 give this method. Verified in a VM with a
  persistent disk and a reboot: the id stays the same. `vm-test/` checks it.
- `directories` and `files` refuse a path in `/etc`, in `/nix` or under
  `monad.persistence.root`. A mount point cannot be created in a read-only
  `/etc`: the unit fails at boot and the switch exits 4 (seen in a VM with
  `/etc/NetworkManager/system-connections` and an SSH host key). A program
  that keeps state in `/etc` is pointed elsewhere by its own option.
- A read-only `/etc` needs `systemd-resolved` instead of resolvconf, a
  fixed `time.timeZone` and `users.mutableUsers = false` (the nixpkgs test
  `nixos/tests/activation/etc-overlay-immutable.nix`). None belongs to this
  slice, so it asserts them instead of setting them: `systemd-resolved`
  comes from the network slice, the time zone from the contract,
  `users.mutableUsers` from the users slice.
- A bind mount keeps the flags of its source mount (`clone_mnt` in the
  kernel), so a directory bound from `@persist` is `noexec`, `nosuid` and
  `nodev`. The directories of a home come from `@home`, which is not
  `noexec`.
- Workaround, by principle 8: impermanence creates a missing persistent
  directory at activation, in the initrd, and gives it its owner with
  `chown` by name. userborn creates the accounts later, in stage 2, so on
  the first boot `chown` fails ("invalid user", even for `root:root`) and
  every directory of a home stays `root:root` for good: the user cannot
  write to `~/Dev`. The fix upstream is open and unmerged
  (nix-community/impermanence#223, #333, #334). The slice adds a
  `systemd-tmpfiles` `d` line for each persisted directory of a home and
  for each of its parents (`persistence-users`), with the owner and no
  mode, so a mode set by the user is kept. `systemd-tmpfiles-setup` runs
  after `userborn.service` and `local-fs.target`.
  - The lines cover both sides, the home and `/persist/home/<user>`. At every
    switch impermanence copies the owner of the second to the first
    (`create-directories.bash`), and `systemd-tmpfiles-resetup` runs again only
    when its rules change. With the first side alone, the second switch without
    a reboot gave the home to `root`, and the user was locked out of it until
    the next boot.
  - Verified in a VM with a persistent disk: ten switches and a reboot, and the
    home stays of the user. `vm-test/` checks the first boot, a reboot and two
    switches: the first one hides the fault, because its tmpfiles run again.

  It goes when impermanence merges the fix, by the steps of the
  note at the top of the root `README.md`: it is alone in `home.nix`, so
  the file goes with it, and so does the assertion below.
- An assertion refuses `home.persistence`, which impermanence adds to
  home-manager by itself: the lines above come from
  `monad.persistence.users` only. In a VM, with `.config/zen` in
  `home.persistence`, `.config` stayed of `root` and home-manager failed
  without writing a file. It is here and not in the home slice, because this
  slice is the only user of impermanence.

### The users slice

  | File | What it holds |
  | --- | --- |
  | `options.nix` | the options |
  | `account.nix` | `root` and the person, and the assertion that the persistence slice is on |
  | `privileges.nix` | `sudo`, the setuid wrappers, empty passwords refused |

- `modules/users/`: one person per machine, named by the workstation
  setting `user` (`monad.users.name`). The name matches
  `[a-z_][a-z0-9_-]{0,30}`, stricter than the check of NixOS
  (`[a-zA-Z0-9_.][a-zA-Z0-9_.-]*`, in `users-groups.nix`). NixOS aborts on
  a name longer than 31 characters without naming our option; the type
  does. It is a setting of the role, not a field of the contract: the
  contract holds only what every host has.
- Accounts are immutable (`users.mutableUsers = false`). `root` is locked
  with `hashedPassword = "!"`: no password at all would also lock it, but
  an explicit value conflicts with any other definition, so a root
  password set elsewhere fails at evaluation. Administration is through
  `sudo` only.
- The person is a normal user with `uid = 1000`, fixed so that the owner
  of the files on the disk does not depend on `/var/lib/nixos`; group
  `users`, `wheel`, home `0700` (the default of NixOS for normal users).
- The hash of the password is read by userborn at every boot from
  `passwords/<name>` under `monad.persistence.root`, a file kept on the
  machine and never in the repo. For now it is written by hand before the
  first boot, from the ISO:
  `hash=$(mkpasswd --method=yescrypt) && install -D -m 0400 /dev/stdin /mnt/persist/passwords/<name> <<<"${hash}"`,
  with the pinned `mkpasswd` (`nixpkgs#mkpasswd^out` through
  `--inputs-from`); sops replaces it later. Never pipe `mkpasswd` into
  `install`: when `mkpasswd` is interrupted, `install` writes an empty
  file and exits 0. The slice asserts that the persistence slice is on,
  because the file lives under its root.
- An empty password file gives an account without a password (`vader::` in
  the shadow file), and nixpkgs lets `login` accept it
  (`allowNullPassword = true` in `shadow.nix`). The slice sets it to
  `false`, with `mkForce` because nixpkgs sets `true` without `mkDefault`.
  Verified in a VM with an empty file: `login` accepts the empty password
  without this line and refuses it with it; `sudo` refuses it either way.
- `sudo` is sudo-rs (0.2.16 in the pinned nixpkgs), memory-safe, with the
  same command and rules. Its NixOS module sets `security.sudo.enable =
  lib.mkDefault false`.
  `execWheelOnly`: the wrapper is `root:wheel` `-r-s--x---`, so an account
  outside `wheel` cannot even run it. `wheel` needs its password (the
  default).
- `su`, `sg` and `newgrp` have no setuid wrapper
  (`security.wrappers.<name>.enable = false`): every account could start
  them as root, and nobody needs them, with `root` locked and one person
  per machine. The programs stay, without privileges.
- No directory of the home is persisted yet: the user lists them, the
  same on every machine, through
  `monad.persistence.users.<name>.directories`, as the need comes (the
  user decided). Until then the whole home is lost at every reboot.
- Verified by booting the VM, with `.ssh`, `Dev`, `Documents` and
  `Downloads` listed for the test: the account and `root:!` in the shadow
  file, the home `vader:users 0700`, the bound directories owned by
  `vader`, `sudo` with the right password and refused with a wrong one,
  and the wrapper refused to `nobody`.

### Open points

- A bad password file locks the machine, because `root` is locked too, and
  only the ISO gets back in. A file missing on the first boot: userborn
  logs "Failed to read hashedPasswordFile" and the account has no line in
  the shadow file (seen in the VM). An empty file, at any boot: no
  password, which `login` refuses. A file that goes missing later does no
  harm: userborn keeps the last hash. The installer writes the file and
  checks it.
- The display managers of nixpkgs have their own PAM service, and some
  accept an empty password (`cosmic-greeter.nix`, `plasma6.nix`): the
  slice that installs one must refuse it too.
- The emergency shell does not open with `root` locked: seen in the initrd, in a
  VM. Not tested after it.
- With `/etc` read-only, `systemd-tmpfiles` logs at every boot that it
  cannot create `/etc/credstore` and `/etc/credstore.encrypted` (seen in
  the VM; the unit does not fail).
- The media folders (`Pictures`, `Music`, `Videos`) wait for the decision on
  `@data`: until then they are emptied at every boot, as the rest of the home.
- A directory removed from the list keeps its data on `@home`, out of
  sight: nothing deletes it.

## Network

### The network slice

  | File | What it holds |
  | --- | --- |
  | `options.nix` | the options |
  | `addresses.nix` | systemd-networkd and DHCP |
  | `dns.nix` | systemd-resolved and Quad9 |
  | `firewall.nix` | nftables |
  | `tcp.nix` | `bbr` and the send buffer |
  | `time.nix` | chrony, its state, and the servers it takes the time from |
  | `wifi.nix` | iwd, its state, the privacy and the speed of the Wi-Fi |

- `modules/network/`: `monad.network.enable`, turned on by the workstation, and
  `monad.network.wifi`, from its setting `wifi`. It is a slice and not part of
  `core/`, because a server may want another network.
- Addresses: systemd-networkd, already part of systemd, instead of dhcpcd.
  Its state is in `/var/lib/systemd`, which the persistence slice keeps.
- `hardware.facter.detected.dhcp.enable = false`: facter writes one network
  per card of the report (`40-<name>`), which wins over the general rules
  of NixOS (`99-ethernet-default-dhcp`, `99-wireless-client-dhcp`). A
  report that lists the Wi-Fi card under the name it has with iwd
  (`wlan0`) would skip `Anonymize` and the metric that puts the cable
  first. `networking.useDHCP` stays on, the default of NixOS.
- Wi-Fi: iwd. `wheel` controls it through D-Bus (`iwctl`), without `sudo`
  and without polkit. The passwords of the networks are in `/var/lib/iwd`,
  persisted through `monad.persistence.directories`. Without a Wi-Fi card
  the service stays idle and does not fail, so there is no option for it.
- `AddressRandomization = "network"`: the MAC is derived from the name of
  the network and the real address (`iwd.config(5)`), so it is hidden, and
  the same at every connection to one network. `Anonymize` (RFC 7844) keeps
  the host name out of the DHCP requests; `systemd.network(5)` wants it
  only with a random MAC, so it is set for Wi-Fi and not for the cable.
- `Anonymize` acts on DHCPv4 only. Over DHCPv6 the network still got the host
  name and the same DUID on two networks, which links them whatever the MAC.
  `SendHostname = false` and `DUIDType = "link-layer"` fix both: the DUID then
  comes from the MAC of that network.
- The cable does not send the host name either, over DHCPv4 and DHCPv6
  (`SendHostname = false` in `addresses.nix`). In a VM the name was in the
  packets without it, and in none with it. The router of a home no longer
  lists the machine by name.
- `wifi = "fast"` sets two things, `saving` leaves both to their default:
  - `PowerSaveDisable = "*"`: the card never sleeps, for a lower latency. The
    kernel turns the power saving on by default (`CFG80211_DEFAULT_PS=y`);
  - `MaximumPeriodicScanInterval = 60`: after a lost network iwd looks for it
    at 10, 20, 40… seconds, up to 300. Measured in the VM with the network back
    right after a scan, 350 seconds later: 290 seconds to reconnect with the
    default, 59 with 60. `docs/benchmarks/network.md` has the last measure. No
    gain was measured after a short absence. Less than 60 gains little: after
    a failed connection iwd ignores that access point for 60 seconds
    (`InitialTimeout`), and each scan takes about 4 seconds of a radio often
    shared with Bluetooth.
- The width of the channel and the standard (up to Wi-Fi 7 and 320 MHz) are
  negotiated by the card, the kernel and the access point: no setting raises
  them. iwd 3.12 has no MLO, the use of more bands at once (no trace of it in
  its sources).
- Every setting of `iwd.config(5)` 3.12 was read; the others keep their default.
- DNS: systemd-resolved, with Quad9 over TLS, always (the user decided).
  `Domains = [ "~." ]` sends every name to Quad9 and none to the DNS
  server of the network. Quad9 validates DNSSEC (it refused
  `dnssec-failed.org`), so resolved does not do it again.
- A network that blocks port 853 resolves no name. The way out, as root,
  until `resolvectl revert <interface>`:
  `resolvectl domain <interface> '~.'` and
  `resolvectl dnsovertls <interface> no`.
- LLMNR and mDNS are off: with them resolved listens on ports 5353 and
  5355 of every interface. Names in `.local`, such as printers, do not
  resolve.
- Time: chrony with NTS, always. Plain NTP, which systemd-timesyncd speaks, is
  not authenticated: whoever controls the network can move the clock, and with
  it what counts as an expired certificate.
  - Four operators, one server each, so none of them decides alone: TimeNL
    (the Dutch registry), Netnod (Sweden), PTB (the metrology institute of
    Germany) and Cloudflare. Each one documents its NTS, and all four answered
    from a PC. In the VM PTB never did, through the network of QEMU.
  - The NixOS module writes `pool` instead of `server` for a name that holds
    "pool", so TimeNL is `any.time.nl` and not `ntppool1.time.nl`.
  - `rtcsync` instead of `enableRTCTrimming`, the default of NixOS: the kernel
    copies the time to the clock of the board every 11 minutes, as in the
    example for a client in `chrony.conf(5)`. The default corrects that clock
    only past 30 seconds of error.
  - `/var/lib/chrony` is persisted: it holds the drift of the clock and the NTS
    cookies, so the next boot skips the key exchange.
  - Measured in a VM, one run each, from the start of the service: 5 seconds
    with chrony, 33 with timesyncd, 117 with ntpd-rs. With the clock one hour
    ahead, as Windows can leave it, 8 seconds, the clock of the board included.
  - Started without a network, chrony looks for the servers again after 28
    seconds, then after twice as long each time, up to an hour (`ntp_sources.c`).
    With the network back after about 90 seconds the time was right 105 seconds
    later. Until then the clock of the board holds.
- Firewall: nftables instead of iptables, with no open port. `ping` gets an
  answer, the default of NixOS.
- TCP: `bbr`, and 16 MiB as the maximum of `tcp_wmem` (4 MiB by default).
  Both act only on what the machine sends. Measured on kernel 6.18.67 in a
  VM, through network namespaces with netem at 1 Gbit/s: with 0.5% of loss
  and a round trip of 20 ms, 840–923 Mbit/s with `bbr` and 11–145 without;
  with a round trip of 100 ms, about 700 Mbit/s with the larger buffer and
  about 200 without.
- Verified by booting the VM, with two simulated cards (`mac80211_hwsim`)
  and a WPA3 access point: the connection as `vader` without `sudo`, no
  host name in the DHCP requests, the cable preferred, iwd back on the
  network by itself after a restart with the same MAC, no packet to the
  DNS server of the network, no port open outside loopback, no failed
  unit. With IPv6 too: no host name over DHCPv6, and another DUID on another
  network.

### When another setting of iwd is worth it

  | Setting | When |
  | --- | --- |
  | `General.Country` | a card that does not manage the country by itself (the recent Intel ones and `ath12k` do) and a 6 GHz network: in the VM there is no 6 GHz channel before the first connection, and 24 with `CH` |
  | `General.RoamThreshold`, `RoamThreshold5G` | several access points, and the machine stays on a far one |
  | `Rank.BandModifier5GHz`, `BandModifier6GHz` | iwd picks the slower band; it already ranks by the estimated speed |
  | `General.ManagementFrameProtection = 2` | every network used has WPA3 or protected frames; the others no longer connect |
  | `General.DisableANQP = false` | Hotspot 2.0 networks; off by default because some drivers crash |
  | `DriverQuirks.*` | a driver with that very problem, never `"*"` besides `PowerSaveDisable` |

### Open points

- A real Wi-Fi card, IPv6 and the login page of a public network are not
  tested.
- How much battery `saving` gains needs a real card, and so does the latency of
  `fast`: the benchmark measures it with the card asleep between packets, which
  a real driver may not do.
- The IPv6 link-local address keeps the MAC of the network before: iwd changes
  the MAC with the card on, and the kernel does not compute the address again.
  `IPv6LinkLocalAddressGenerationMode = "random"` adds one and keeps the old.
  Seen in the VM, to check on a real card. The network benchmark measures it
  without a limit: when it is fixed, the history says so.
- A network that blocks port 4460 or UDP gives no time: the clock of the board
  holds, and nothing falls back to a time without authentication.
- The VPN is a slice of its own, not started: the provider is not chosen,
  and its key needs a place outside the repo.

## Bluetooth

### The Bluetooth slice

  | File | What it holds |
  | --- | --- |
  | `options.nix` | the options |
  | `adapter.nix` | BlueZ, its pairings, and how often the adapter listens |

- `modules/bluetooth/`: a slice of its own and not part of `network/`: it
  serves keyboards, mice and headphones, and a server does not want it.
- It is needed even to leave the defaults alone: facter turns BlueZ on when the
  report lists an adapter, and without the slice the pairings in
  `/var/lib/bluetooth` are lost at every boot.
- `mode`, from the workstation setting `bluetooth`, sets `FastConnectable`:
  with `fast` the adapter listens every 0.16 seconds for a paired device that
  comes back, with `saving` every 1.28, the default of the kernel
  (`hci_write_fast_connectable_sync`). It acts on Bluetooth Classic only: for
  Low Energy the kernel already listens half of the time. The price of `fast`
  is power and radio time.
- A change of `mode` is applied at the next boot: the NixOS module has
  `restartIfChanged = false`, so a rebuild never cuts off the keyboard.
- Without an adapter the service does not start and does not fail, so there is
  no option for it.
- Every other setting keeps its default, read in `main.conf` and `input.conf`
  of BlueZ 5.87. They are already the strict ones: not discoverable, pairable
  only while a program such as `bluetoothctl` handles the request,
  `JustWorksRepairing=never`, `ClassicBondedOnly=true`, `DebugKeys=false`.
- Verified by booting the VM with an emulated adapter (`btvirt` of BlueZ): a
  pairing as `vader` without `sudo` that survives a reboot, both modes read
  back from the adapter, no failed unit.

### When another setting is worth it

  | Setting | When |
  | --- | --- |
  | `SecureConnections = "only"` | every device supports Secure Connections; the others no longer connect |
  | `Privacy = "device"` | a laptop in public places, after trying every device: BlueZ warns about old ones. The address of Bluetooth Classic stays visible, and the kernel already searches with a private address |
  | `btusb.enable_autosuspend=0` (kernel) | the adapter misbehaves because of the power saving of USB, on by default in the NixOS kernel (ArchWiki, Red Hat bug 1573562) |
  | `bluetooth.disable_ertm=1` (kernel) | a game controller that does not connect or drops at once (`TROUBLESHOOTING.md` of xpadneo) |
  | `Experimental`, `KernelExperimental` (ISO socket) | LE Audio, not stable yet (see Audio) |
  | `powerOnBoot = false` | no Bluetooth keyboard or mouse: today they must work at the login |

### Open points

- A real adapter, and how much `fast` gains, are not tested.
- Any local account can control BlueZ over D-Bus, while iwd wants `wheel`. One
  person uses the machine, so its policy is not rewritten.
- A role without this slice, such as a server, still gets BlueZ from facter
  when the report lists an adapter: `core/` must then set
  `hardware.facter.detected.bluetooth.enable = false`.
- BlueZ 5.88 is out and not in nixos-unstable yet (December 2026).

## Audio

### The audio slice

  | File | What it holds |
  | --- | --- |
  | `options.nix` | the options |
  | `server.nix` | PipeWire, which starts at the login |
  | `priority.nix` | the priority of the sound over the other programs |
  | `standby.nix` | whether the sound card sleeps in silence |
  | `volumes.nix` | the volumes that survive a reboot, and the assertion that the users slice is on |

- `modules/audio/`: PipeWire 1.6.11 with WirePlumber 0.5.20, turned on by the
  workstation. It is a slice and not part of `core/`, because a server is
  silent. It weighs about 230 MiB, FFmpeg and GStreamer included.
- `pulse.enable` is not for old programs: Firefox and Chromium have no output
  for PipeWire itself, only for PulseAudio and ALSA (`cubeb.c` of Firefox, the
  build flags of Chromium in nixpkgs). Without it they are mute.
- `alsa.enable` stays off, with its 32-bit libraries (the user decided: no
  compatibility with old programs). A program that speaks only ALSA opens the
  card itself, and finds it busy while another one plays, or always after the
  first sound with `fast`. It needs a build with PulseAudio or PipeWire. It is
  written even if it is off by default: the module of NixOS for any desktop
  turns it on.
- NixOS starts PipeWire when a program asks for it, and WirePlumber with it.
  Until then BlueZ offers no audio, so headphones have nothing to connect to:
  seen in the VM with an emulated adapter (`btvirt`). `wantedBy =
  [ "default.target" ]`, the `[Install]` of the upstream unit, starts it at the
  login. It skips `root`.
- `mode`, from the workstation setting `audio`, decides whether the card sleeps.
  WirePlumber closes an output after 5 seconds of silence, and some cards answer
  with a pop or cut the next sound (the troubleshooting page of PipeWire gives
  the same rule). With `fast` the outputs of ALSA never close. Measured in the
  VM: the next sound starts after 1 ms instead of about 60, at the price of
  about 23 wakeups of the CPU per second in silence instead of none. The first
  sound after the boot takes about 150 ms either way.
- `fast` leaves out the microphones, which close in both modes, and the
  Bluetooth headphones, which would spend their battery.
- `rtkit` gives PipeWire and the browsers a real-time priority of 20, and stops
  a thread that holds the CPU for 200 ms. Measured in the VM with the CPU full:
  a program waits 0.16 ms for its turn instead of 3.8. No sound was lost in
  either case.
- `rtkit` turns `polkit` on. The two use about 13 MB of RAM, and the NixOS
  module of Hyprland turns `polkit` on anyway. It adds no setuid program:
  `pkexec` stays off, the default of nixpkgs. `wheel` is its administrator.
- The volumes, the chosen output and the profile of each card are in
  `~/.local/state/wireplumber`, the first directory of a home a slice keeps
  (the user decided). Without it the volume is 40% again at every boot.
- Every setting of WirePlumber 0.5.20 (`settings.rst`) and the default
  configuration of PipeWire were read; the others keep their default.
- Verified by booting the VM with two emulated cards, in both modes: the sound
  as `alice` through PulseAudio, the recording, the second card and its volume
  back after a reboot, the Bluetooth audio offered at the login, no failed
  unit.

### When another audio setting is worth it

  | Setting | When |
  | --- | --- |
  | the group `pipewire` instead of `rtkit` | to do without `polkit`: the priority comes from the limits of the account. Every program of the user then gets up to 95, with no limit of time, and Firefox, which asks only `rtkit`, gets none |
  | `default.clock.allowed-rates` | an external DAC and music at 44.1 kHz: without it everything is converted to 48 kHz |
  | `clock.force-quantum`, through `pw-metadata` | making music: a lower latency for as long as it is needed, without a rebuild. A program already asks for the latency it needs |
  | `bluetooth.profile-preference = "latency"` | games with Bluetooth headphones, for a lower quality |
  | `bluetooth.autoswitch-to-headset-profile = false` | the headphones must never lower their quality when a program opens the microphone |
  | LE Audio: `Experimental`, the ISO socket and `ControllerMode = "le"` in BlueZ | headphones that support it, once it is stable: the page of PipeWire calls it experimental and flaky, and with `le` the classic headphones no longer connect |
  | `device.routes.mute-on-alsa-playback-removed` | pulling out the headphones must not start the loudspeakers: it mutes every output until it is undone by hand |
  | a convolver in PipeWire (`filter-chain`, or `node.filter-graph.rules` of WirePlumber) | the sound of a laptop corrected with a measured response |

### Open points

- A real card, HDMI, USB and real headphones are not tested, nor how much
  battery `saving` gains.
- WirePlumber 0.5.21 and PipeWire 1.6.12 are out and not in the pinned nixpkgs
  (December 2026). Upstream asks to skip 0.5.20, which changes the description
  of some cards; `standby.nix` matches the name of the node, which it does not
  change.

## Boot

### The boot slice

  | File | What it holds |
  | --- | --- |
  | `options.nix` | the option |
  | `loader.nix` | GRUB, the entries of its menu, and the assertion that the ESP is mounted |
  | `splash.nix` | Plymouth |

- `modules/boot/`: one option, `monad.boot.enable`, turned on by the
  workstation. It is a slice and not part of `core/`, because a server may
  want another boot loader.
- UEFI only, as the installer ISO. `efi.canTouchEfiVariables` writes the entry
  of GRUB in the firmware.
- `configurationLimit = 3`: the menu shows the last 3 generations (the user
  decided). The older ones stay on the disk until the Nix slice collects
  them, but after three bad rebuilds in a row only the ISO gets back in.
  `nixos-rebuild test` tries a change without adding a generation.
- The kernels are copied to the ESP: GRUB cannot read them on the encrypted
  disk, and NixOS copies them when `/boot` is another file system. Kernel and
  initrd of vader are 48 MiB per generation.
- `timeout = 2`: the menu waits 2 seconds instead of 5, and any key stops the
  countdown. After the passphrase the system is up in 2.5 seconds in a VM, so
  the menu was the longer wait.
- `Windows` is an entry of our own in `extraEntries`: GRUB looks for
  `/EFI/Microsoft/Boot/bootmgfw.efi` on every disk at every boot, so the entry
  comes and goes with the disk, without a rebuild. GRUB sees only the disks
  the firmware has started: with a "fast boot" one can be missing.
- `Firmware` restarts into the settings of the firmware (`fwsetup`), the way to
  any other system.
- The ESP must be mounted at `boot.loader.efi.efiSysMountPoint`, or GRUB would
  be written in `/`, which the next boot empties: an assertion refuses the host.
- `UseSimpledrm=1`: Plymouth ignores the display of the firmware for 8 seconds,
  waiting for the driver of the graphics card, which the graphics slice keeps
  out of the initrd. Without the option the prompt for the passphrase came after
  9.9 seconds; with it, after 2.1. The price is a possible flicker when
  the driver takes over.
- The themes are the defaults of NixOS until the look of monadOS is approved.
  A theme is then one more file, `theme.nix`.

### The choice of GRUB

- The boot loader is GRUB, and Plymouth draws the animations (the user
  decided). GRUB shows the menu; Plymouth starts after the choice, in the
  initrd, and covers the rest of the boot.
- GRUB is chosen for its look. A theme places every element freely, with one
  icon per entry, any font, images with transparency and rounded boxes, all
  through `theme.txt`. A monadOS theme was drawn and run in a VM.
- GRUB itself animates nothing but the countdown (the source of `gfxmenu` in
  2.14 has no animation). So the animations belong to Plymouth, never to a
  patched GRUB.
- Verified in a VM with UEFI (GRUB 2.14, Plymouth 26.134.222): the whole
  install of vader with the script of disko and two encrypted disks, then the
  menu, the passphrase typed in Plymouth and the system up with no failed unit;
  and apart, a stand-in for Windows on a second disk found and started. The ESP
  was 512 MiB and there was no swap, to fit the disks of the test. `/` was in
  RAM then; with `/` on the disk, `task run` goes through the same steps.
- `grub.enable = true` is enough: perlless turns GRUB off with `mkDefault`,
  so no `mkForce` is needed.

### What GRUB costs

- About 138 MiB in the closure of a machine, against 13 for Limine. Part of
  it is Perl, which the install script of NixOS needs at every rebuild; it
  does not run at boot. `profiles.nix` already empties the list that would
  refuse Perl.
- `boot.loader.grub` has no option for Secure Boot. It can be added through
  `extraGrubInstallArgs` and `extraInstallCommands`, with signatures of our
  own to renew at every rebuild.

### Secure Boot with GRUB

Tried on GRUB 2.14 in a VM with throwaway keys, on an image made by
`grub-mkstandalone`, not through the NixOS module:

- The image is built with `--disable-shim-lock`, `--pubkey` and the modules
  it needs inside, `pgp`, `gcry_rsa` and `gcry_sha512` among them: a missing
  module cannot be loaded later.
- Two keys. The Secure Boot key signs GRUB and the kernel, which the
  firmware checks. A GPG key signs every file GRUB reads (configuration,
  kernel, initrd, fonts), with `check_signatures=enforce`.
- With both, the kernel starts and reports Secure Boot on. The firmware
  refuses a GRUB or a kernel that is not signed, and GRUB refuses a changed
  configuration or initrd.
- GRUB refuses to start another system that has no signature of ours, so
  Windows too (tried with a stand-in, not with Windows). GRUB 2.14 has no
  command to restart into an entry of the firmware.

### Open points

- Secure Boot and Windows on another disk exclude each other as tried. The
  user decides which one matters, or how to have both.
- Not tested: real hardware, NVIDIA and a real Windows. Hibernation works with
  GRUB in a VM: `systemctl suspend-then-hibernate` turned the machine off, and
  after the menu and the passphrase it came back with its memory. The watchdog
  then restarts the VM (see the open points of the disks).

## Keyboard

### The keyboard slice

  | File | What it holds |
  | --- | --- |
  | `options.nix` | the options |
  | `layout.nix` | the layout, for the passphrase of the disk and for the login |

- `modules/keyboard/`: the layout printed on the keys of the machine, from the
  workstation setting `keyboardLayout` (`monad.keyboard.layout`). It is a
  layout, not a keyboard: two machines can have the same one. It is a setting
  of the role and not a field of the contract, because a server is used over
  SSH, where the layout is the one of the client (the user decided).
- The name is the one of XKB (`us`, `ch`), which Hyprland uses too.
  `console.useXkbConfig` derives the keymap of the console from it, so there is
  one name and no table of ours. It does not enable the X server.
- The type checks the shape only. A layout that does not exist is refused by
  `ckbcomp` when the system is built ("Can not find file "symbols/…""), so
  `task check` does not see it, as with the time zone. With `console.keyMap`
  alone NixOS builds a system with any name, without a word (tried).
- There is no option for a variant, such as `fr` of `ch`: nobody needs one yet,
  and `ckbcomp` only warns about a variant that does not exist. Whoever adds it
  adds its check.
- Verified in a VM with UEFI: a passphrase with y, z, `-`, `?` and `ö` typed in
  Plymouth on the keys of a Swiss keyboard, then y and z at the login.

### Open points

- Plymouth shows the path of the keymap in the store under the prompt, where the
  name of the layout should be. It is up to the theme: to fix with it.
- A layout for each keyboard comes with Hyprland, which sets it by the name of
  the device (`hl.device` with `kb_layout`, in the pinned 0.57.2). The list goes
  in the workstation role, once for every machine, by name and never by
  Bluetooth address: the repo is public. Before the desktop, Linux has one
  layout for all the keyboards, and Bluetooth is not up at the passphrase.

## Desktop

### The desktop slice

  | File | What it holds |
  | --- | --- |
  | `options.nix` | the options |
  | `hyprland.nix` | Hyprland, when it is the one chosen |
  | `extras.nix` | what NixOS adds to every desktop, turned off |

- `modules/desktop/`: the window manager, from the workstation setting
  `desktop` (`monad.desktop.compositor`). The user wants to choose between
  Hyprland and a second one, which is not there yet: niri was proposed. A new
  one is a value of the type and a file with its name.
- One slice and not one for each window manager: the type allows one at a time,
  and two slices could both be on.
- The slice holds only what the system must do (the user decided). What belongs
  to the person goes to the home slice (see Home), one step at a time: the
  settings of Hyprland, the terminal, the fonts, the look. Until then Hyprland
  writes its
  example configuration in the home, with the US layout and `SUPER+Q` for a
  terminal that is not installed. `SUPER+M` exits.
- It starts from the console, after the login, with `start-hyprland`: the way of
  its wiki, with a restart after a crash and the systemd targets of the session.
- `programs.hyprland` is the module of NixOS, with the Hyprland 0.57.2 of
  nixpkgs. It also brings the two portals: the one of Hyprland, to share the
  screen, and the GTK one, to choose a file (176 MiB).
- `extras.nix` takes vader from 4034 MiB to 3112, against 2514 without a
  desktop:
  - the 8 font packages of NixOS. One font stays, the DejaVu Sans that
    fontconfig keeps as a last resort, so the messages of Hyprland are readable;
  - the speech synthesis (`speechd`);
  - Xwayland, the X server for old programs. Without it Hyprland does not start
    one (`XWayland.cpp`);
  - the start at login of every program with a file in `/etc/xdg/autostart`:
    what starts is said here, not by a package.
- Verified by booting the VM: the login, Hyprland, the exit to the console, no
  failed unit, and none of the programs above. It draws without 3D, even if its
  wiki asks for it in a VM.

### When another desktop setting is worth it

  | Setting | When |
  | --- | --- |
  | `programs.hyprland.withUWSM` | to limit the memory or the CPU of each program. Its wiki calls it for advanced users, with quirks of its own |
  | `programs.xwayland.enable = true` | a current program that still needs X11, such as Steam: to look at again with the games |
  | `xdg.portal.extraPortals` without the GTK one | to save its 176 MiB. The module sets it without `mkDefault`, so it takes a `mkForce` |

### Open points

- Real hardware, NVIDIA, more monitors and sharing the screen are not tested.
- There is no lock screen yet: a machine left alone stays open.
- A role with this slice and without the audio one still gets PipeWire, with
  ALSA: NixOS turns it on with any desktop (`graphical-desktop.nix`). It is not
  turned off here, because the portal of Hyprland shares the screen through it.
- A configuration of Hyprland with an error is refused by
  `Hyprland --verify-config`, which works inside a build: to add with
  home-manager, whose module does not do it.

## Home

### The home slice

  | File | What it holds |
  | --- | --- |
  | `options.nix` | the option |
  | `extras.nix` | what home-manager adds to every home, turned off |
  | `git.nix` | Git, with the name and the email of the commits |
  | `person.nix` | home-manager for the person of the machine, its state, and the assertion that the users slice is on |
  | `shell.nix` | bash, which gives the programs the variables set here |

- `modules/home/`: everything that belongs to the person, in one place (the user
  decided). One option, `monad.home.enable`, turned on by the workstation. The
  home is the same on every machine, so the host chooses nothing here.
- Each topic is one more file, a NixOS module that sets
  `home-manager.users.${users.name}`. It reads the options `monad.*`, and of
  NixOS only the value it needs (`system.stateVersion`, `xdg.mime.enable`),
  never `osConfig`, which opens every option of the system to the home.
- home-manager is a module of NixOS and not a command of its own: one build, one
  version in the menu of GRUB, one way back.
- `useGlobalPkgs`: the nixpkgs of the system, not a second one.
- `useUserPackages`: the programs are in `/etc/profiles/per-user`, part of the
  system. Without it they go into a profile in the home, which is lost at every
  reboot.
- No manual: 2.5 MiB, and about 0.4 seconds at every evaluation. The slice adds
  60 MiB to vader, 57 of them Git, and about 0.2 seconds to the evaluation.
- home-manager has options of its own, and does not read what NixOS turned off:
  it works without NixOS too. With every new program, read what comes with it:
  `nh os switch --ask` lists the new packages before it applies them.
  - `programs.man` and the manual are off: no man page on the machines.
  - `xdg.mime` is on only where the one of NixOS is off. NixOS already makes the
    database of the file types for the programs of the person too (`postBuild` in
    `users-groups.nix`), and turns it on with any desktop
    (`graphical-desktop.nix`); the minimal profile turns it off without one. In a
    VM a new file type and its program were found without the one of
    home-manager, a copy of 7 MiB.
  - `fonts.fontconfig` is off while the home has no font (the user decided). It
    installs none: it tells the programs where those of `home.packages` are. The
    first font turns it on again, or no program finds it and DejaVu Sans is shown
    without an error (seen in a VM).
- Git is here and not in the Nix slice (the user decided): a machine starts and
  rebuilds without it, and the name and the email are those of the person. In a
  VM Nix found it and wrote a `flake.lock`, and `sudo` found it too, because it
  keeps the `PATH` of the person; `root` alone has none. The email is the one
  GitHub gives to hide the real one. `gitMinimal` has no manual, `send-email` or
  gitweb.
- `programs.bash.enable`: home-manager passes `home.sessionVariables` through the
  files of a shell it manages. Without one they are ignored without a word (seen
  in a VM). bash is already the login shell of NixOS.
- `.local/state/home-manager` is persisted: it says which links home-manager made
  last. Without it, after a reboot into another version, a file that is no longer
  declared stayed in a persisted directory for good (seen in a VM).
- home-manager fills the home at every boot, before the login, which waits for it
  about 0.3 seconds in `task run`.
- `backupFileExtension` keeps its default: a file already there makes the switch
  fail with exit code 4, names it, and is not touched. A reboot removes it too,
  unless it is in a persisted directory.
- `home.enableNixpkgsReleaseCheck` keeps its default: when home-manager and
  nixpkgs are of two releases, its warning fails `task check`. Twice a year an
  update of the lock can wait for a few days.
- Everything declared here is public, in the repo and in the store: never a
  secret.
- Verified in a VM: ten switches and a reboot, the links, the variables at the
  login, a file in the way. Then the whole of vader in `task run`, with two boots:
  the login, the home of the user, Hyprland started, no failed unit.

### When another setting of home-manager is worth it

  | Setting | When |
  | --- | --- |
  | `startAsUserService` | a home that is mounted at the login. In a VM the files came 1.3 seconds after the login, so a shell can start without them |
  | `xdg.enable`, `home.preferXdgDirectories` | several programs that still write in the root of the home |
  | `gtk`, `qt`, `dconf`, `home.pointerCursor` | the look: to decide with it |
  | `fonts.fontconfig` | with the first font of the home |
  | `systemd.user.sessionVariables` | a variable that a service of the person needs: those of the shell do not reach it |

### Open points

- Not tested: real hardware, and a reboot into an older version from the menu of
  GRUB.

## Nix

### The Nix slice

  | File | What it holds |
  | --- | --- |
  | `options.nix` | the option |
  | `cleanup.nix` | what is deleted, when, and what stays |
  | `flakes.nix` | the flake commands, nh, who may use Nix, and no channels |
  | `repository.nix` | the owner of the repo, and the assertion that the users slice is on |
  | `updates.nix` | where nh takes a new version of the system from |

- `modules/nix/`: one option, `monad.nix.enable`, turned on by the
  workstation. It is a slice and not part of `core/`, even if the store of
  every machine grows: a server will have a structure of its own (the user
  decided).
- Once a week `nh clean all` deletes the old versions and empties the store.
  It keeps the versions of the last 14 days, always the last ones the menu of
  GRUB shows, and the selected one. It also drops the `result` and direnv
  links older than 14 days.
- The number of versions is read from `boot.loader.grub.configurationLimit`,
  so the menu never lists a version that was deleted. With another boot loader
  that option still says 100, so an assertion asks for GRUB. It does not ask for
  the boot slice, which could change its boot loader without a word.
- `nix.gc` alone deletes by age only: in a VM, with five versions and the
  newest 20 days old, it left one. nh left three.
- nh over angrr, whose options have types: angrr never deletes the first
  version of a machine. It finds the versions through the roots in
  `/nix/var/nix/gcroots/auto`, and `nixos-install` writes that root as
  `/mnt/nix/var/nix/profiles/system-1-link`, which is gone after the reboot.
  Seen in a VM; the cause is its issue 64. A whole system would stay on the
  disk, about 2.6 GiB before compression.
- Nothing reads the string given to nh before the timer fires. A test covers
  the number in it; the whole string was run in a VM.
- A collection missed with the machine off runs at the next boot:
  `/var/lib/systemd`, which the persistence slice keeps, has its date.
- `buildLogRetention`: the collection never deletes the logs of the builds.
- Flakes are on for the commands typed by hand; the scripts and
  `nixos-rebuild` turn them on themselves. Channels are off: they are not
  pinned (principle 5).
- The registry of NixOS stays on, unlike on the ISO: `nix run nixpkgs#…` then
  uses the nixpkgs of the system. It costs its sources, 209 MiB.
- nh is a command too, and not only the weekly cleanup: `nh os switch` shows
  what changes between two versions, and with `--ask` waits for a yes. It adds
  nothing to the disk, because the cleanup brings it. Tried in a VM as a user
  in `wheel`, through sudo-rs: the new version, its profile and the menu of
  GRUB were written.
- `flake-registry = ""` turns off the list of names Nix downloads. They lead
  to versions nobody pinned, and without a network, on a machine that never
  fetched the list, even `nixpkgs#…` failed (seen in a VM). Any other flake is
  written in full: `github:nix-community/home-manager`.
- `allowed-users = [ "@wheel" ]`: by default every user and service may talk
  to the Nix daemon. Root always may.
- Nix calls Git to write a `flake.lock` in a repo. It is not here but in the
  home slice (see Home).
- The repo is in `/persist/monad` (the user decided), so the home stays clean.
  `monad.nix.repository` is read-only, as `monad.persistence.root`: this slice
  owns the path, and the disk layout mounts `@monad` there. It is a subvolume of
  its own because `@persist` is `noexec`, and the scripts of the repo run from it.
- It belongs to the person, with mode `0700`: `systemd-tmpfiles` sets both at
  every boot, because disko creates the subvolume as `root`. It does not touch
  the files inside: the installer gives them to the person.
- `programs.nh.flake` is the branch `stable` on GitHub, and not that folder (the user
  decided): the folder may be on a branch half done, and `nh os switch` would install
  it. So the tested version needs no argument, and the other one must be named:
  `nh os test /persist/monad/monados` tries it until the next reboot.
  - The machine then knows its commit (`nixos-version --json`).
  - Nix remembers for an hour where the branch was (`tarball-ttl`): `--refresh` asks
    again.
  - A new machine is in `stable` from the first release that has its two files. Until
    then `nh os switch` fails, and changes nothing.
- Verified in a VM, on a host installed from the ISO, with the repo copied by
  hand: the owner and the mode after the boot, a script of the repo run from
  there, and `nh os switch` as the person after a change of `host.nix`, from the
  build to the menu of GRUB. nh then took the folder; from GitHub it was only seen to
  evaluate vader, from `main`.

### Open points

- Not tested: an installed machine, with the real menu of GRUB.

## Memory

### The memory slice

  | File | What it holds |
  | --- | --- |
  | `options.nix` | the option |
  | `compression.nix` | zswap on a machine with a swap file, zram on one without |

- `modules/memory/`: one option, `monad.memory.enable`, turned on by the
  workstation. The host chooses nothing: the slice reads `swapDevices`, so it
  works with any layout and does not name the disks slice. On the workstation
  there is a swap file only with `hibernation = true`, whatever the disk.
- When the RAM fills up, the kernel moves out the pages that no program has used
  for a while. Without this slice they go to the swap file as they are, and on a
  machine without one a program is killed.
- With a swap file, zswap compresses them in the RAM first, in at most 25% of it
  (the default of NixOS), and the oldest go to the file.
- Without one, zram is a compressed swap in the RAM. Chris Down, who works on the
  swap of the kernel, gives the same rule: zswap with a disk, zram without
  ([March 2026](https://chrisdown.name/2026/03/24/zswap-vs-zram-when-to-use-what.html)).
- The swap file stays, because zram cannot hibernate: the RAM is lost when the
  machine turns off, and systemd 262.2 skips zram (`hibernate-util.c`).
- `memoryPercent = 100` instead of 50, the default of NixOS: it is how much data
  zram accepts, before the compression. In a VM with 2 GiB of RAM a program with
  2560 MiB of data that shrink to a third is killed at 50 and runs at 100.
- What it gains is in `docs/benchmarks/memory.md`: such a program writes a
  few MiB to the swap disk instead of more than 1200, and runs without a swap
  disk, where it was killed. With data that do not shrink, such as films or encrypted
  files, zswap changes little and zram does not save the program.
- The price, with the memory still free: zram takes about 0.5% of the RAM for its
  table, at 100 twice as much as at 50. zswap takes nothing that can be measured.
- Verified in a VM with the slice: zram, and zswap with a swap file on btrfs in
  LUKS; the data read back intact and no failed unit. Apart, on a swap partition,
  a hibernation with pages in zswap came back with the same data. How much room it
  needs is in the disks slice.

### Open points

- Real hardware is not tested.
- Hibernation with more data than 1.3 times the RAM is not tried: it can still
  find no room in the swap file.

## Firmware

### The firmware slice

  | File | What it holds |
  | --- | --- |
  | `options.nix` | the option |
  | `unused.nix` | the firmware left out |

- `modules/firmware/`: one option, `monad.firmware.enable`, turned on by the
  workstation. It drops three folders of `linux-firmware` that no PC uses: `qcom`
  (ARM chips and AI cards of Qualcomm), `mellanox` and `mrvl/prestera` (network switches).
  They are 380 MiB of 839, on every machine and in the ISO.
- It is an overlay: facter and NixOS name `pkgs.linux-firmware` in their lists, so
  without it both the whole package and ours would be on the machine. nixpkgs has
  no option to choose a part.
- The links that pointed into those folders go too, or the build of the system
  would find them broken.

### Open points

- A PC with a chip of Qualcomm, such as a Snapdragon laptop, needs `qcom`:
  monados is for `x86_64` only.

## Graphics

### The graphics slice

  | File | What it holds |
  | --- | --- |
  | `options.nix` | the options |
  | `report.nix` | what the slice reads from the facter report: the makers of the cards and the age of the NVIDIA ones |
  | `acceleration.nix` | 3D and video decoding, and the assertion that the report lists a card |
  | `initrd.nix` | no driver of a graphics card in the initrd |
  | `nvidia.nix` | the driver of NVIDIA |

- `modules/graphics/`: turned on by the workstation. The host chooses no driver:
  it follows from the cards of the report.

  | Card | 3D | Video decoding |
  | --- | --- | --- |
  | AMD | Mesa | Mesa |
  | Intel | Mesa | `intel-media-driver` (49 MiB), from Broadwell (2015) on; the CPU before |
  | NVIDIA from the GTX 16 and RTX 20 (Turing) on | its own driver, with the open kernel modules | its own driver |
  | older NVIDIA, or one old and one recent together | `nouveau` and Mesa, without CUDA | Mesa, or the CPU |
  | a virtual card | Mesa | the CPU |

- The driver of NVIDIA and not the free one on a recent card: it has CUDA, for
  the local models. It adds about 1.1 GiB. `allowUnfreePackages` names its
  package only, so no other program without a free license enters.
- Turing is the limit because the open modules support nothing older: `1E02` is
  the lowest device in their list (driver 620.85.02). The number grows with each
  generation, so a card that does not exist yet is already covered.
- One old card is enough to use `nouveau` for all: the driver of NVIDIA turns
  `nouveau` off, and the old card would have none.
- `monad.graphics.battery`, from the workstation setting `battery`, turns on
  Dynamic Boost (`nvidia-powerd`) with the driver of NVIDIA (the user decided): in
  a laptop the processor and the card share one limit of power, and it goes to the
  one that needs it. It is for laptops only (README of 620.85.02, chapter 22), so
  a desktop does not get it. In a VM without the card the service stops by itself
  and no unit fails.
- `initrd.nix` turns off `hardware.facter.detected.graphics`, which puts the
  driver in the initrd only when the report lists a monitor: the same machine
  gave two systems, depending on a cable. The prompt for the passphrase uses the
  display of the firmware (see Boot), and the driver comes after it. The initrd
  stays at 28 MB instead of 61 with `amdgpu`.
- `acpid` is off: the module of NVIDIA turns it on, and nothing here needs it.
- Microcode and the firmware of the cards come from NixOS, through facter, when
  the report says that the machine is not virtual.
- Verified on the pinned nixpkgs: ten machines evaluate without a warning (AMD,
  Intel and NVIDIA, old and recent, two laptops with two cards, a virtual one),
  and the laptop with Intel and NVIDIA and the one with an old NVIDIA were built.
  The whole of vader in a VM, with its driver out of the initrd: the prompt, the
  login, Hyprland, no failed unit. The driver of NVIDIA in a VM without its card:
  no failed unit.

### When another graphics setting is worth it

  | Setting | When |
  | --- | --- |
  | `intel-vaapi-driver` | an Intel card older than 2015 and videos that make the CPU work too much |
  | `hardware.nvidia.branch = "legacy_580"`, with `open = false` | CUDA or games on an NVIDIA card older than Turing |
  | `hardware.nvidia.prime.offload` | a laptop with two cards, when a program stays on the slower one: it adds a command to choose. Without it the system chooses (the user decided): the desktop uses the card of the built-in screen, and CUDA the one of NVIDIA |
  | `hardware.nvidia.powerManagement.finegrained`, with `prime.offload` | a laptop with two cards and a GTX 16 or RTX 20, whose card otherwise never turns off. From the RTX 30 on the driver does it by itself (README of 620.85.02, chapter 21) |
  | a newer kernel | a card that came out after the kernel in use |

### Open points

- No real card is tested, nor the suspension and the hibernation with NVIDIA.
- Dynamic Boost on the first laptop with NVIDIA, not tested:
  - whether it works at all: the service reads the power of the processor from
    `/dev/cpu/*/msr`, which the power slice keeps closed. `journalctl
    --unit=nvidia-powerd` says so. To open it is a choice of the user;
  - whether the card still turns off: `power_state` of its folder in
    `/sys/bus/pci/devices/` must say `D3cold` with nothing using it. Some users
    had to turn the service off (forum of NVIDIA, driver 550);
  - whether games stutter (issue 1061 of `open-gpu-kernel-modules`, open).

## Power

### The power slice

  | File | What it holds |
  | --- | --- |
  | `options.nix` | the options |
  | `profiles.nix` | TLP, with the two profiles |

- `modules/power/`: the power profiles of the processor and of the firmware.
  There are two and no `balanced` (the user decided):

  | What | `performance` | `power-saver` |
  | --- | --- | --- |
  | preference of the CPU (EPP, or EPB on an older Intel) | `performance` | `power` |
  | turbo | on | off |
  | fans and power limits of the firmware | `performance` | `balanced` |

- `monad.power.battery`, from the workstation setting `battery`, decides who
  chooses. With a battery the profile follows the charger; without one it is
  always `performance`. The fact is needed: on a desktop, a phone charged from a
  USB-C port looks to TLP like a charger that was removed (`ucsi/psy.c` of Linux
  6.18), and the CPU would slow down. Seen in a VM.
- By hand, until the charger moves or the machine restarts:
  `sudo tlp performance` or `sudo tlp power-saver`. `sudo tlp start` goes back to
  the automatic choice, and `tlp-stat -m` shows the profile in use, without
  `sudo`. Never `tlp ac` or `tlp bat`: they hold the profile, which then no longer
  follows the charger (`tlp-func-base.in` of TLP 1.10.2).
- `TLP_DISABLE_DEFAULTS = 1`: by itself TLP also changes the Wi-Fi, the sound
  card, the disks and USB, which belong to other slices. With it, TLP applies
  only what is written here.
- `TLP_AUTO_SWITCH = 1` and not 2, its default: 2 keeps a profile chosen by hand,
  so after a `tlp balanced` the charger would no longer change it.
- The firmware gets `balanced` on battery, and not `low-power`: this is a value of
  the firmware and not a third profile. A name that a laptop does not have is
  ignored without a word, so the fans and the limits would stay on `performance`.
  The 13 laptop drivers of Linux 6.18 all have `balanced`; those of ASUS and of
  many Dell have no `low-power` (`asus-wmi.c`, `dell-pc.c`).
- The governor is not set. `powersave` is right with the drivers of the recent
  CPUs, and on the others it holds the lowest frequency; the kernel already
  chooses the right one for each.
- A value the machine does not have is skipped: a CPU without a preference still
  changes the turbo, and one without turbo its preference.
- `hardware.cpu.x86.msr.enable` is off, with `mkForce` because the module of TLP
  sets it without `mkDefault`: it opens the registers of the CPU to `root`, and
  TLP writes these values without it.
- TLP is not a daemon: it runs at the boot, when the charger moves and around a
  suspension. It adds 5 MiB.
- Verified in a VM with a battery, a CPU and a firmware made for the test: the
  profile changes 0.1 or 0.2 seconds after the charger; a CPU without a
  preference; a desktop with a phone on USB-C; no failed unit.

### Open points

- No real CPU or laptop is tested, nor how much battery `power-saver` gains.
- The module of TLP turns off `systemd-rfkill`: a Wi-Fi or a Bluetooth turned off
  with `rfkill` is not remembered after a reboot.

## Decisions rejected, and why

| Proposal | Why not |
| --- | --- |
| `role = "workstation"` | `types.coercedTo` cannot merge with other declarations, and a conversion in `mkHost` is logic in the composition root |
| `role.<name>.enable` | allows two roles at once; the disk layout needs exactly one |
| Host files as NixOS modules | they could set any option and bypass the roles |
| Docker or a devShell to pin Nix | the bootstrap through `flake.lock` pins it without either |
| `nil diagnostics` for the static check | built from source, its own parser, unstable output |
| A whole slice in its `default.nix` | two layouts lived side by side; now one file per topic everywhere, also when a file holds one setting |
| The options of a slice in its `default.nix` | the usual way in nixpkgs, but in `core/`, `modules/` and `roles/` it already lists imports only, and its name does not say that the schema is there |
| `default.nix` for the data of a host | everywhere else it is code; `host.nix` says what it holds, as `tests/host.nix` does |
| A `src/` folder | almost everything here is code, Nix needs no such folder, and nixpkgs, disko, flake-parts, home-manager and impermanence have none |
| angrr to choose what stays | it never deletes the version `nixos-install` made; to look at again when its issue 64 is closed |
| `nix.gc` with `--delete-older-than` | by age only: a machine not rebuilt for two weeks keeps one version |
| `nix-env --delete-generations +3` before `nix.gc` | a command of ours in a unit of nixpkgs, and after a rollback it keeps every newer version |
| `nix.optimise` and `auto-optimise-store` | equal files were 7% of the store of a development PC; worth it when the disk is nearly full, and the second can slow every build |
| `min-free` and `max-free` | they collect during a build when the disk is almost full: for build servers and small disks |
| `keep-outputs` | it keeps the build tools too; for working offline |
| `nh os switch` from the folder of the repo | it installs whatever branch is checked out there |
| The machines on `main` | Renovate changes it twice a day, and nothing was installed from it yet |
| Following the last tag | its name changes at every release, so it needs a script |
| Packages one month late, as in Omarchy | fixes too; the tests do that work |
| The stable channel of NixOS | older programs; for a server |
| Renovate on `stable` | it would skip the slow tests |
| A pull request from `main` to `stable` | the merge is a squash, so `stable` would hold another commit than the one tested and in the ISO, and the two branches would part |
| `stable` as the default branch | the rules of `main` follow the default branch, and so do the schedules of Renovate and monadOS Release |
| A `develop` branch, or channels such as `rc` and `edge` | one more step without one more test; for a team, or for many users |
| The merge queue of GitHub | only for organizations |
| `system.autoUpgrade` | updates go through Renovate and a pull request; for a server nobody looks after |
| `harmonia-gc` | faster, but it does not choose which versions stay; for a very large store |
| `beesd` | it deduplicates btrfs all the time, with 1 GiB of memory by default |
| The user in `trusted-users` | it is the same as giving root |
| Folders to group the slices in `modules/` | not needed with fifteen slices |
| A man page on the machines | brings the documentation of other packages, or extra machinery; not needed now |
| `docs/default.nix` outside `docs/` | one small file: it would need a folder of its own, or logic in the composition root |
| The histories of the benchmarks in `docs/benchmarks/` | that folder shows only what there is to read (the user decided) |
| One page for all the benchmarks | each one has its own pull request, and they would conflict on the same file |
| `install.json` for the facts of the installation | it splits the choices across two files; the user wants every choice in `host.nix` |
| The installer patching the text of `host.nix`, or writing Nix from Bash | fragile; it rewrites the whole file from its value through `lib.generators.toPretty` and nixfmt |
| Install-time settings such as `hibernation` in a separate file | it splits the choices; the description of the option warns instead |
| The five earlier layouts of the user as a base plus deltas | replaced by one layout built from the settings, with measured values (the user decided) |
| A default for `monad.disks.bulk` (`null`) or any setting of the disks | every fact is stated (the user decided); a forgotten one fails instead of becoming `null` or `[ ]` |
| `swapSize` as a setting | the RAM is in the facter report; the size is derived, the choice is `hibernation` |
| A swap file as large as the RAM | the machine does not hibernate when the RAM is full, and zswap makes it worse |
| `battery` read from the chassis type of the facter report | the chassis is a guess; the pinned nixos-facter drops the SMBIOS battery table |
| The same-device check as a NixOS assertion | `disko --flake` never checks assertions; the `apply` of `bulk` throws on every path |
| `vmWithDisko` of disko for `task run` | it starts the kernel directly, without GRUB, and reads the programs of the PC |
| A host only for the VM | a copy of a real one to keep in line; the VM must try the host itself |
| `/` or `/tmp` in RAM | a large file fills it, and the RAM stays free for the programs (the user decided) |
| Only the home on the disk, with `/` in RAM | two ways to do one thing |
| An empty snapshot to go back to | the same as a new subvolume, with one more thing to keep |
| Emptying `/` at the shutdown | a power cut skips it |
| `systemd.volatile` or an overlay for `/` | what is written stays in RAM; for a USB stick or a kiosk |
| ZFS or bcachefs for `/` | their modules are not in the kernel |
| A partition with a random key for `/` | a fixed size, and nothing can be recovered |
| The old roots for 30 days, as in the example of impermanence | caches and downloads pile up, and they are what must go |
| Swap in zram only, without the swap file | zram is in the RAM, which is lost when the machine turns off: no hibernation |
| zram in front of the swap file | the oldest pages stay in zram and those in use go to the disk; zswap does the opposite |
| `resume=`, with `noresume` where there is no disk | systemd finds a btrfs swap file through `HibernateLocation` |
| `inputs` through `specialArgs` | any slice could reach any input; the composition root wires disko |
| `disks` in the host contract, for every role | the server has another structure; the disks are a setting of the workstation role (the user decided) |
| The disks slice reading `monad.host.role.workstation` | a module never reads a role; the role sets `monad.disks.*` |
| The `disk` type written again in the role | two copies of one type; the role takes it from `options.monad.disks` |
| `github-action-benchmark` for the history | it keeps the numbers on a branch of its own by default, without the settings that gave them |
| A matrix for the long tests, or for the jobs of CI | they differ in more than the name: files, limits, time, the history or a token, so it would be full of conditions (the user decided) |
| A benchmark after each merge, for the slices that changed | it misses what the updates of the dependencies change, and it needs a script that chooses (the user decided) |
| An entry of the history for every run of a benchmark | more than 50 each year, almost all the same (the user decided) |
| Formatting `facter.json` with biome | it is generated; biome would become a second owner |
| `facter.json` out of the repo | CI, Renovate and every other machine evaluate the host from it, a Git flake does not see an ignored file, and a new report can give another system |
| sops or git-crypt for `facter.json` | sops decrypts on the running machine, but Nix reads the file at evaluation; with git-crypt CI needs the key |
| The filter of `facter.json` in jq | the contract checks the report too, so the rule would be written twice |
| Keeping in `facter.json` only the fields NixOS reads | a field that a later nixpkgs reads would be missing without a word |
| A `task facter` that writes the report | no machine needs it yet; to look at again with the installer (the user decided) |
| A `release` that runs `release:build` and `release:publish` | from the PC it would publish an ISO that nobody has installed; it is for CI, after the tests |
| A test in a virtual machine on the pull request, or in `task verify` | every pull request would wait for it; nixpkgs runs none there either, and `stable` moves only after them (the user decided) |
| `test:fast` and `test:long` | the time of a test changes and its name would not, and a red `test:long` does not say what is broken (the user decided) |
| `iso:test` for every test in a virtual machine | it is about the ISO only; a slice and a whole host have a kind of their own (the user decided) |
| The benchmarks, `test:slice`, `test:host`, `test:iso` and `release:…` in the root Taskfile too | tasks that only forward to monados, in a list that is about the whole repo (the user decided) |
| `release-please` or `semantic-release` | they compute a version such as `v1.2.0`, for a program that others depend on; the date and the commit say more about an ISO |
| The old names of the tasks as `aliases` | two names for one thing, and nothing outside the repo uses them |
| A `.license` file next to each script, image and generated file | there were 250 of them; a header inside or one line of `REUSE.toml` says the same (the user decided) |
| The Adiantum modules in `boot.initrd.kernelModules`, by module name | the generic `nhpoly1305` registers first, so the kernel never loads the SSE2 or AVX2 one, and they never enter the initrd |
| The path of `/persist` and its `neededForBoot` in the disks slice | the persistence slice uses the path, so it owns it; the layout only mounts there |
| A slice other than persistence setting `environment.persistence` | impermanence would run even with the persistence slice off; every slice goes through `monad.persistence.*` |
| impermanence pinned to an unmerged pull request (#334) | unreviewed code; the tmpfiles lines fix the owners until the fix is merged |
| sudo | sudo-rs is memory-safe, with the same command and rules |
| run0 with its `sudo` shim | no setuid binary, but the password goes through polkit, a daemon with a JavaScript rules engine; the user chose sudo |
| doas | not `sudo`; the user chose sudo |
| A password for `root` | `root` is locked (the user decided); recovery is through the ISO |
| `hashedPassword` in the repo | a hash in git can be cracked offline; the file stays on the machine, sops later |
| The whole home persistent | the user decided: the home is lost at reboot, except the directories the users slice lists |
| A starting list of persisted directories of the home | the user decided: the list starts empty and the user fills it as the need comes |
| The time zone as a constant in `core/`, or as a setting of the workstation | it depends on where the machine is, so the host states it; and a server has one too |
| The user name in the host contract | the contract holds only what every host has; it is a setting of the role, like the disks |
| A uid chosen by userborn | fixed at 1000: the owner on the disk does not depend on `/var/lib/nixos` |
| systemd-homed | user records outside Nix, changed at runtime |
| A shorter `timestamp_timeout` for `sudo` (15 minutes by default) | who controls the terminal takes the password at the next prompt anyway |
| `sudo` without `SETENV` | no effect: the manual of sudo-rs says `ALL` implies it |
| `secure_path` for `sudo` | it can hide the programs installed for the user only, and who controls the shell can replace `sudo` itself |
| Locking the account after failed logins | NixOS has no complete option for `pam_faillock`, and with `root` locked it can lock the owner out |
| `security.shadow.enable = false` | nixpkgs calls it experimental, and it needs greetd; to look at again with the desktop |
| No `newuidmap` and `newgidmap` wrappers | rootless containers need them, and they carry one capability each, not setuid |
| NetworkManager | about 80 MiB more, ModemManager included; networkd and iwd do what is needed |
| `DNSOverTLS = "opportunistic"` | whoever blocks the encryption gets the names in clear, with no warning |
| The DNS server of each network | who runs the network sees every name (the user decided for Quad9) |
| DNSSEC in resolved | Quad9 already validates, and the connection to it is authenticated |
| `fq` as the default qdisc | with `bbr`, the same speed as the default `fq_codel` in three runs each |
| `tcp_rmem` at 16 MiB | it lowers the maximum: the kernel already sets about 30 MiB in the VM |
| `rmem_max` and `wmem_max` at 16 MiB | they bound only the programs that set their own buffer, and none here does |
| `checkReversePath = "strict"` | it can drop valid traffic with the cable and the Wi-Fi both up |
| A VM test for Bluetooth | it tested BlueZ, compiled again at every run of CI. Ours are the mode, which a unit test covers, and the directory of the pairings, kept by the persistence slice, which has its own VM test |
| One slice for Wi-Fi and Bluetooth | they share the radio and nothing else; a server may want one without the other |
| An option for "has Wi-Fi" or "has Bluetooth" | without the hardware the services stay idle and do not fail |
| Taking `wifi` and `bluetooth` from `battery` | `battery` is a fact of the machine, these are a choice of the person (the user decided) |
| A third value between `fast` and `saving` | the settings below are on or off: it would change nothing |
| A daemon that switches the Wi-Fi, the Bluetooth or the audio while the machine runs | the choice is made in `host.nix`, as for the disks (the user decided). The processor is the exception: its profile follows the charger (see Power) |
| `EnableNetworkConfiguration` and `[Network]` of iwd | addresses and routes are of systemd-networkd, one owner for the cable and the Wi-Fi |
| `SystemdEncrypt` in iwd | its manual calls it highly experimental, with no way back; the disk is already encrypted |
| `PairableTimeout` in BlueZ | once it expires the adapter is not bondable, and the kernel then pairs a Low Energy device without saving its keys (`smp.c`): the device is lost when it disconnects |
| `General.Name` in BlueZ, to hide the host name | the `hostname` plugin overwrites it, and the adapter is not discoverable |
| `UserspaceHID = "persist"` in BlueZ | its own commit (`1782bfd791`) says it "appears to create more problems than it solves" |
| `disabledPlugins` in BlueZ | the plugins not used stay idle; each one named here is a name to keep in line with BlueZ |
| Refusing `ping` | it hides little and makes a fault harder to find |
| ntpd-rs for the time | memory-safe, but 117 seconds to the right time against 5 of chrony, and 18 MiB against less than one; to look at again when it is faster |
| The NTP pool of NixOS | volunteers, without NTS |
| networkd-dispatcher, to wake chrony when the network comes up | one more daemon, in Python, to shorten a wait during which the clock of the board is right |
| The clock of the board in local time, for Windows | it breaks with daylight saving time; Windows can be told to use UTC |
| `system.nixos-init.enable` | it runs no activation script, and impermanence makes its directories in one; to look at again when it does not |
| The lists of kernel hardening found in guides | read in a VM, the kernel of NixOS already restricts `dmesg`, kernel pointers, BPF, `ptrace` and `userfaultfd`; nixpkgs removed its `hardened` profile and kernel in 26.05 |
| `security.protectKernelImage` | it turns hibernation off |
| `security.lockKernelModules` | a device plugged in after the boot finds no driver; for servers |
| AppArmor | 52 MiB, and four services of nixpkgs bring a policy |
| USBGuard | it can refuse the keyboard; for machines that strangers can reach |
| `services.lvm.enable = false` | its package holds the rules cryptsetup needs |
| The VPN in the network slice | another capability, and an optional one; it needs a provider and a key |
| ALSA and its 32-bit libraries in PipeWire | for old programs only (the user decided) |
| PulseAudio itself, or ALSA alone | PipeWire does the work of both, with Bluetooth and the permissions of each program |
| `services.pipewire.jack.enable` | deprecated in nixpkgs, and its warning fails `task check`; `pw-jack` starts the one program that needs it |
| PipeWire for the whole system (`systemWide`) | its own authors advise against it, and one person uses the machine |
| AirPlay (`raopOpenFirewall`) | it opens two ports, and nobody uses it |
| A third profile of the audio, with a low latency | each program already asks for the latency it needs |
| power-profiles-daemon | `balanced` cannot be removed, and the values of its profiles are written in the program |
| TuneD | a daemon in Python, always running; its switch for the desktop asks for `balanced` too |
| `low-power` for the firmware, or its name in `host.nix` | some laptops do not have it, and a wrong name gives no error |
| A fixed preference for the CPU, without profiles | the same value on mains and on battery |
| The governor `performance` | on Intel it holds the highest frequency at any load |
| The free driver for a recent NVIDIA card | no CUDA |
| Refusing a machine with an old NVIDIA card | `nouveau` makes it work (the user decided: every hardware) |
| A driver in the initrd for each card | it can double the initrd, and the prompt for the passphrase does not need it |
| Limine | the user prefers the look of GRUB. Limine has Secure Boot as an option and restarts into Windows by name, but its menu is text: icons and free placement need undocumented tricks |
| A GRUB patched for animations (`a1ive/grub`) | no longer maintained, its code stops in 2023; Plymouth animates the boot instead |
| lanzaboote | it is built on systemd-boot, and the boot loader is GRUB |
| A closed list of keyboard layouts | it needs a table of ours from each name to the one of the console; `console.useXkbConfig` does it for any layout (the user decided) |
| The name of the keyboard in the host | almost every laptop keyboard has the same name in Linux, and the name is not read before the desktop |
| One slice for each window manager | two could be on at once; the type of `monad.desktop.compositor` allows one |
| Hyprland built without X11 (`programs.hyprland.xwayland.enable = false`) | another build, not in the cache of NixOS: it would be compiled at every update. Without the Xwayland program it does not start one anyway |
| Hyprland from its own flake | the development version, with a lock and a cache of its own; nixpkgs has the last release |
| Only the package of Hyprland, without the module of NixOS | no portals, so no shared screen; the module is the supported way |
| The settings of the person in each slice | the slices are the machine; the person is in one place (the user decided) |
| `home-manager.minimal` | no gain in the time of the evaluation, and every module is then imported by hand |
| `home-manager.backupFileExtension` | it moves the file in the way without a word |
| `home.persistence`, the module of impermanence for home-manager | every slice goes through `monad.persistence.*`; an assertion refuses it, because it leaves the directories to `root` |
| `mkOutOfStoreSymlink`, to change a file without a rebuild | the file is then no longer the one of the commit |
| `useOSProber` | it looks for other systems at the rebuild, not at boot, and the menu depends on the disks connected at that moment |
| A password for GRUB | without Secure Boot a USB stick gets around it; the encryption of the disk protects the data |
| `default = "saved"` in GRUB | an old generation would start again without a word |
| `image.repart` for the installer image | a cleaner one, with a real GPT, but it does not build on Ubuntu, which blocks the user namespaces it needs; for Secure Boot |
| `disko-install` | it downloads the whole system in the RAM before it formats |
| The system downloaded by the ISO, with the 430 MiB of before | it needs a network, and another commit of the repo could give another system (the user decided) |
| Two ISOs, one small with a network and one that has everything | two things to build and to test; the second one does both (the user decided) |
| A copy of each host in the ISO | a new host would not install; what every host shares is there, and the rest is built in seconds |
| `actions/attest` for the ISO | GitHub already signs an immutable release, without one more action and permission |
| A key of ours to sign the ISO | a secret to keep, to renew and to lose |
| `nixos-anywhere` | it needs a second PC; for servers |
| `zstd` for the ISO | with the whole system inside it does not fit in the 2 GiB of a file of a GitHub release |
| The installer in Bash | no types and no data structures, and hard to test |
| The installer in Python | the types are checked by another program, and it needs its interpreter; Go gives one binary, already built in the ISO (the user decided) |
| A library for the menus of the installer | questions on one line work on every screen and over a serial line, and nothing must be kept up to date |
| `nixos-install --flake` | it builds after the format: an error would come with the disks already erased |
| The repo in `/etc/nixos` | `/etc` is read-only |
| The repo in the home | the user wants the home clean |
