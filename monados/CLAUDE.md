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
  `tools/monad-yamlfmt` (YAML formatter in Go), the root `Taskfile.yml`, and
  `.github/` (CI, Renovate).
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
- Adding a capability adds one folder and one import. Removing it deletes
  the folder, its import and its switch in the roles. Nothing else changes.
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
  | `installer/`, `docs/` | the schema, NixOS | the behaviour of a machine |

- Policy (what a machine is) lives in the roles and in the host data.
  Mechanism (how it is done) lives in the modules and in `core/`.
- NixOS, nixpkgs and disko are frameworks: used through their options inside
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
- Every level that exists runs in `task check` or `task test`, locally and
  in CI.

### 5. Production code

- Everything committed is production code: complete, working and checked.
  No TODO, FIXME, placeholders, dead code, commented-out code, debug output
  or experiments.
- Reproducible: every tool and input is pinned by a lock. Evaluation is pure:
  no `--impure`, no `builtins.getEnv`, `currentSystem` or `currentTime`, no
  fetcher without a hash, no channels, no `NIX_PATH`, no flake registry.
- Deterministic: a generated file is byte-identical from one run to the next.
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

- Every fact lives in one place: the module list in `nixosModules.default`,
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
  the layout of a slice, the names of tasks (`x` and `x:check`). A new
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
    of that check into the root `task check` and so into CI, as
    `docs/options.md` did;
  - a new tool comes pinned, with its lock, and covered by `bootstrap`,
    `lock:check`, `outdated` and Renovate;
  - a new test level comes with its task, its CI job, and the setup that job
    needs (Nix, KVM).
- Ask these questions whenever a change touches DX or CI/CD:
  - How does a developer find it? `task --list`, the `--help` of the script,
    `docs/`.
  - Is the local command the same one CI runs?
  - What keeps it in line, and does CI fail when it drifts?
  - What does a failure tell the developer to do next?
  - What does it cost in CI: time, cache, runners? Can it run in parallel or
    be skipped when nothing it covers changed?
  - Do the updates stay automated (Renovate) and the pipeline reproducible
    (actions pinned by commit, tools pinned by lock)?
- CI runs the tasks of the root `Taskfile.yml`, the same ones a developer
  runs. No logic lives only in workflow YAML.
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
| `flake.nix` | inputs `nixpkgs` (nixos-unstable), `disko`, `flake-parts` and `impermanence`; `disko/nixpkgs`, `flake-parts/nixpkgs-lib` and `impermanence/nixpkgs` follow `nixpkgs`; `systems = [ "x86_64-linux" ]` | imports `./flake-modules` only |
| `flake-modules/` | the composition root: `hosts.nix`, `installer.nix`, `docs.nix`, `tests.nix` | wiring only, no logic |
| `contracts/host/` | the schema of `monad.host`: what a host may say; `redact.nix`: what its report may not | |
| `core/` | always on, on every machine: `hardware.nix`, `identity.nix`, `profiles.nix`, `vm.nix` | |
| `modules/` | bricks, each behind an `enable` switch, off by default: `boot/` (GRUB and Plymouth), `disks/` (the disko layout of the workstation and the three NixOS settings it needs outside disko), `network/` (wired and Wi-Fi, DNS, firewall), `persistence/` (what survives a reboot), `users/` (the person who uses the machine) | a host never turns them on |
| `roles/` | switches only: a role turns modules on | |
| `hosts/<name>/` | the data of one machine: `host.nix` and `facter.json` | data, never a module |
| `installer/` | the installer ISO | does not import `core/` |
| `docs/` | `default.nix` builds `options.md` | `options.md` is generated |
| `scripts/` | one Bash script per task | bounded to `monados/` |
| `tests/` | what the unit tests share: the example host, the functions that build a machine from it, and the tests of no single slice | the tests of a slice, of the contract or of the roles are in its own `tests.nix` |

The folder is named `core/`, not `common/`: the user chose it.

### flake-modules: the composition root

- `hosts.nix` defines `flake.nixosModules.default`, the one list of what
  every machine is made of: `inputs.disko.nixosModules.disko`,
  `inputs.impermanence.nixosModules.impermanence`, `../contracts/host`,
  `../core`, `../modules`, `../roles`. disko and impermanence are
  frameworks, so the composition root wires them; passing `inputs` to the
  modules through `specialArgs` would let any slice reach any input.
- `mkHost` builds `nixosConfigurations.<name>` for every folder of `hosts/`
  from that module plus two data modules:
  `{ _file = …/hosts/<name>/host.nix; monad.host = import …/hosts/<name>/host.nix; }` and
  `{ _file = ./hosts.nix; monad.host = { inherit name; facter = dir + "/facter.json"; }; }`.
  `_file` names the file where a definition is written, so an error points
  at it. `name` and `facter` belong to `hosts.nix`: no host file contains
  them, they follow from the folder. `facter` is only the path: NixOS reads
  the report itself.
- `hosts.nix` also lists every host in `checks.<system>.<name>`, as its
  toplevel. Without it `nix flake check --no-build` reads only the
  assertions of a host, and neither its warnings nor an error deeper in
  its configuration (`top-level.nix` of nixpkgs; seen with both).
- `installer.nix` builds `packages.<system>.iso`.
- `docs.nix` builds `packages.<system>.docs` (see Documentation).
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
- `stateVersion` is the release of the first install, so an assertion of the
  contract refuses one newer than `lib.trivial.release`. NixOS checks its
  format only.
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
        battery = true;
        disks = {
          bulk = null;
          main = {
            device = "/dev/disk/by-id/nvme-…";
            holds = [ ];
            type = "nvme";
          };
        };
        hibernation = false;
        user = "alice";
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
              description = "Workstation. Every setting but `user` shapes the disks at install: changing one later needs a reinstall.";
              type = lib.types.submodule {
                options = {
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
                  user = lib.mkOption { inherit (options.monad.users.name) type description; };
                };
              };
            };
          };
        };
      };
    };

    config = lib.mkIf (cfg != null) {
      monad = {
        boot.enable = true;
        disks = {
          enable = true;
          inherit (cfg.disks) main bulk;
          inherit (cfg) hibernation battery;
        };
        network.enable = true;
        persistence.enable = true;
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
- `vm.nix` configures `virtualisation.vmVariant` (4 GiB, 4 cores, no disk
  image, root autologin) for `task vm`.

### The installer ISO

`installer/iso.nix`: the `iso-image`, `minimal` and `perlless` profiles;
EFI and USB bootable, no BIOS; no flake registry and no `NIX_PATH`;
`nixos-build-vms`, `nixos-option` and `nixos-rebuild` off; root logs in
automatically with an empty password; `system.stateVersion` is the release.
`task iso` builds it and prints its path.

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
- Rejected: running everything in Docker, and pinning through a devShell.
- CI installs Nix with `cachix/install-nix-action`, pinned by commit, in the
  Checks, Lockfiles and Test jobs (`enable_kvm: false`).

## Scripts and tasks

- `monados/Taskfile.yml` (run `task` from `monados/`; the root includes it as
  internal): `check`, `docs`, `docs:check`, `iso`, `lock`, `lock:check`, `outdated`,
  `test`, `update -- <input>`, `vm -- <host>`. Keys are in alphabetical order.
- The root `Taskfile.yml`: `check` runs `checks:check`, `monad-yamlfmt:check`,
  `monados:check` and `monados:docs:check`; `lock`, `lock:check` and `outdated` include
  monados; `test` runs `monad-yamlfmt:test` and `monados:test`; `verify` runs
  check, commit lint, lock check and tests; `commit` asks for the type, the
  scope and the subject with czg, and commits what is staged.
- Every script follows one template; copy an existing one (`scripts/iso`,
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
- Scripts carry their license in a `.license` file next to them.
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
- Licensing (REUSE): every file carries an SPDX header, or a `.license` file
  next to it when it cannot hold a comment or is generated. Generated files
  use `.license` files (`flake.lock.license`, `docs/options.md.license`,
  `hosts/<name>/facter.json.license`).
  `REUSE.toml` is used for whole folders (`**/.mise/locks/**`).
  `task annotate` writes a header into any file that can hold a comment and
  has no license. It must never do so in a generated file: it would break
  `docs:check`.
- JSON is formatted by biome, with sorted keys; YAML by monad-yamlfmt and
  checked by yamllint.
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
2. Unit: `task test` of monados, inside the root `task test` and so in the
   Test job of CI. `scripts/test` runs nix-unit, from the pinned nixpkgs, on
   the `lib.tests` output of the flake. It takes about 10 seconds. Done.
   - A test covers a rule of ours that can break: what a type or an
     assertion refuses, or a value derived from the data of a host. Never
     what NixOS does, nor a setting repeated word for word.
   - A refusal is tested by its message (`expectedError.msg`, a regular
     expression), so a test never passes on another error.
   - The machine is built from `tests/host.nix`, never from a folder of
     `hosts/`, whose data belong to a real machine. Each test changes only
     what it is about.
   - A new test must fail when its rule is removed: check it once.
   - nix-unit has no `--no-update-lock-file`, and needs none: with `--flake`
     it refuses a stale lock and never writes it.
   - Rejected: `lib.runTests`, which cannot check the message of an error,
     and comparing the whole layout with a saved copy, which fails at every
     intended change.
   - Rejected: a coverage percentage. No tool was found that measures it for
     Nix: `addCoverage` of nix-unit only checks that a group of tests has the
     name of what it covers. Evaluating one host already reads almost every
     line, so the number would be high with nothing checked. What counts is
     that a test fails when its rule is removed.
3. Evaluation: `task check` of monados, inside the root `task check` and so
   in the Checks job of CI. `scripts/check` runs `nix flake check
   --no-build` with `abort-on-warn`, so every host and the ISO evaluate
   whole, and a failed assertion or a warning of NixOS fails. It takes about
   3 seconds. What only a build sees (`system.checks`, such as the time
   zone) is not covered. Done.
4. Build. Planned.
5. VM tests, with `enable_kvm: true` in CI. Planned.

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
  a monitor, NixOS turns `hardware.graphics` off (verified).
- A host without its `facter.json` does not evaluate ("opening file
  …/facter.json: No such file or directory").

### The installer (planned)

What it does, in order (the user decided):

1. It runs nixos-facter, filters the report with `redact.nix` and rewrites
   `facter.json` whole, always. When there was one, it shows what changed, so
   a monitor that was off does not go unseen.
2. It checks `host.nix`, always, and rewrites it only when something is
   missing or does not match this machine.
3. It evaluates the host, and stops on an error before it touches a disk.
4. It shows the model and the size of every disk it is about to erase, and
   asks.
5. It formats, installs, and copies the repo to the disk, in a directory that
   survives a reboot: the ISO lives in RAM, and the two files with it. The
   user reads the diff on the installed machine and commits, so no key of the
   user enters the ISO.

How it treats `host.nix`:

- disko formats from the evaluated host: `disko --flake .#<name>` reads
  `nixosConfigurations.<name>.config.disko.devices` (verified in `cli.nix`
  of the pinned disko). So the installer reads the choices of `host.nix`
  and asks only what is missing. A Git flake does not see an untracked file,
  so the files of a new host are added to Git first.
- No `host.nix`: it asks everything and generates the file. It asks the
  role first, then the settings of that role.
- Complete, and right for this machine: it uses it and does not touch it.
- Something missing: evaluation names it ("The option
  `monad.host.role.workstation.disks.main' was accessed but has no value
  defined"). The installer reads the raw data (`import`) to find the
  missing fields, asks only those, and rewrites the file whole.
- Valid but wrong for this machine, which evaluation cannot see. It compares
  with the hardware, and rewrites the file whole after the answer:
  - a `/dev/disk/by-id/…` that does not exist here: it asks again;
  - the `type` of a disk, or `battery`, that does not match: it proposes the
    right value. The same host can move to a machine with other disks, and a
    wrong `type` formats them with the wrong settings.
- `user`, `timeZone`, `hibernation` and `holds` are choices: it asks them only
  when they are missing.
- A `stateVersion` already there is kept; moving it on a reinstall is the
  user's choice.

How it reads the machine:

- The type of a disk: `lsblk --nodeps --output NAME,TRAN,ROTA,SIZE,MODEL`.
  `TRAN` `nvme` is `nvme`; `sata` or `usb`, or eMMC, with `ROTA` 0 is
  `ssd`; `ROTA` 1 is `hdd`.
- The battery: a `BAT*` entry in `/sys/class/power_supply`.
- Always `/dev/disk/by-id/…`, never `/dev/sdX`: the order changes between
  boots. Take the link to the whole disk, not a `-partN`.
- Of the links of one disk, take `nvme-eui.…`, `nvme-uuid.…` or `wwn-…`: they
  name one disk only, like the others, without its model and serial, and
  `host.nix` is public. Not `nvme-nvme.…`: for a disk without an
  identifier the kernel builds that name from the serial, in hexadecimal
  (`wwid_show` in `drivers/nvme/host/sysfs.c` of Linux 6.18).
- The path of the disk matters only when disko formats: the installed system
  finds its disks by partition label (`disk-main-system`).

The installer is optional, as in NixOS. Without it: write `host.nix` and
run nixos-facter through the filter by hand. Same files, same checks.

### The disks slice

- Every value of the layout is the user's, chosen by benchmark, and never
  changes without the user. Every percentage below is against the default
  of disko (AES with 512-byte sectors, dm-crypt queues on, crc32c,
  `relatime`, no compression, no TRIM).

  | File | What it holds |
  | --- | --- |
  | `options.nix` | the schema: `monad.disks.enable`, `main`, `bulk`, `hibernation`, `battery`, and the type of a disk |
  | `layout.nix` | `disko.devices`, and the assertions on the RAM and that the persistence slice is on |
  | `report.nix` | what the slice reads from the facter report: `aes` and `memoryBytes` |
  | `keys.nix` | where the key of the bulk disk is kept on the system |
  | `home.nix` | `@home` mounted in the initrd |
  | `crypttab.nix` | the line of the bulk disk in `/etc/crypttab` |
  | `initrd.nix` | the Adiantum modules the initrd loads on demand, without AES |

- disko produces three NixOS settings outside `disko.devices`, and each has
  its own file and its own condition: `home.nix` (always), `crypttab.nix`
  (with a bulk disk), `initrd.nix` (without AES).
- The layout mounts under `monad.persistence.root`, the path the
  persistence slice owns: `@persist` there, `@home` and `@cache` below it.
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
  (`@nix`, `@persist`, `@home`, `@cache`, `@snapshots`, and `@swap`) are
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
  `noatime`, metadata in two copies; `/` and `/tmp` on tmpfs; an ESP of
  4 GiB with `noexec,nosuid,nodev,nosymfollow`; `nosuid` and `nodev` on
  every subvolume but `@cache`, and `noexec` on `@persist`, `@snapshots`
  and `@swap`.
- AES: `lib.all (cpu: lib.elem "aes" cpu.features) cpus`, with an assertion
  that the report lists a CPU. No `or` fallback: a missing field fails.
- The swap file is as large as the RAM: the `phys_mem` resources of
  `report.hardware.memory`, rounded up to MiB (`swapSize`): suspend +194%,
  resume +110%. The size is used only by the format script of disko, never
  by the system, so a sum of zero is caught twice, with one message
  (`noMemory`): a NixOS assertion, so the host and `nix flake check` fail;
  and an `assert` in `swapSize`, because `disko --flake` builds
  `system.build.diskoScript`, not the toplevel, and never checks the NixOS
  assertions (verified in `cli.nix` of the pinned disko). Without
  hibernation the RAM is never read. The size is derived (principle 9),
  so the role setting is the bool `hibernation`.
- Hibernation: disko sets no `resume=` for a btrfs swap file, only
  `swapDevices` (verified in `btrfs.nix`). systemd 262.2 does the rest: at
  hibernation `systemd-sleep` computes the physical offset of the swap file
  on btrfs and writes the EFI variable `HibernateLocation`, and the initrd
  reads it at boot (`sleep.c`, `hibernate-util.c`). So there is no
  `resume_offset` to record, and the VM needs no `noresume`. With `resume=`,
  systemd would wait for the device forever
  (`hibernate-resume-generator.c`), and `task vm` would hang.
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
  names with its serial, which `host.nix` would publish. The installer must
  say so; what to write then is not decided.
- nixos-facter has not been run through the filter on a real machine: the
  filter is tried on reports already written.
- Adiantum is not tested by a boot: that dm-crypt in the initrd of a CPU
  without AES uses `nhpoly1305-avx2` or `nhpoly1305-sse2` (`/proc/crypto`)
  is verified on the sources and the module closure only.
- Hibernation is not tested on hardware. Through `HibernateLocation`
  systemd waits at most 2 minutes for the device; whether that time
  includes the LUKS prompt is not verified.
- Not measured: an HDD as the system disk, the wear of the SSD, and the
  CPU saved in hours of battery.
- The programs that use `@models` and `@vms` (`OLLAMA_MODELS`, `HF_HOME`,
  the pool of libvirt) are pointed there outside disko, by the slice that
  installs them.
- Later phases: the installer itself, then TPM, an offline store and a CI
  ISO release.

## Persistence and users

### The persistence slice

  | File | What it holds |
  | --- | --- |
  | `options.nix` | the options |
  | `state.nix` | what always survives, the bind mounts of impermanence, the assertion on the paths that cannot be bound, `/persist` in the VM |
  | `etc.nix` | the read-only `/etc`, the assertions on what it needs, and the machine id |
  | `home.nix` | the workaround for the owners of the directories of a home |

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
- With the slice on, `/etc` is read-only (`system.etc.overlay.mutable =
  false`), and userborn keeps `passwd`, `group` and `shadow` in
  `/var/lib/nixos` (`services.userborn.passwordFilesLocation`). Always
  persisted: `/var/lib/nixos`, `/var/lib/systemd`, `/var/log` and
  `/etc/machine-id`.
- `/etc/machine-id` is bound by a systemd mount in the initrd, over the
  empty placeholder of nixpkgs (`etc-activation.nix`), and not by
  impermanence: its `mount-file.bash` runs `touch` on the target first,
  which fails on a read-only `/etc`, and the id changed at every boot. The
  release notes of NixOS 26.11 give this method. Verified in a VM with a
  persistent disk and a reboot: the id stays the same.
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
  after `userborn.service` and `local-fs.target`, and the line on a bound
  directory changes its source. Verified in a VM where every boot is a
  first boot. It goes when impermanence merges the fix, by the steps of the
  note at the top of the root `README.md`: it is alone in `home.nix`, so
  the file goes with it.
- The VM puts `/persist` on a tmpfs, so every boot of `task vm` starts
  clean.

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
  the wrapper refused to `nobody`, and the autologin of `root` in `task vm`
  still working with `root` locked.

### Open points

- A bad password file locks the machine, because `root` is locked too, and
  only the ISO gets back in. A file missing on the first boot: userborn
  logs "Failed to read hashedPasswordFile" and the account has no line in
  the shadow file (seen in the VM). An empty file, at any boot: no
  password, which `login` refuses. A file that goes missing later does no
  harm: userborn keeps the last hash. The installer must write and check
  the file.
- The display managers of nixpkgs have their own PAM service, and some
  accept an empty password (`cosmic-greeter.nix`, `plasma6.nix`): the
  slice that installs one must refuse it too.
- The emergency shell with `root` locked is not tested.
- On the first boot the persistent side `/persist/home/<user>` stays
  `root:root 0700`: the tmpfiles lines fix the side of the home. The user
  reaches the data through the bound directories only.
- With `/etc` read-only, `systemd-tmpfiles` logs at every boot that it
  cannot create `/etc/credstore` and `/etc/credstore.encrypted` (seen in
  the VM; the unit does not fail).
- Every path of the home not listed lives on the 2 GiB tmpfs of `/`: a
  large download there fills it. The media folders (`Pictures`, `Music`,
  `Videos`) wait for the decision on `@data`.
- A directory removed from the list keeps its data on `@home`, out of
  sight: nothing deletes it.

## Network

### The network slice

  | File | What it holds |
  | --- | --- |
  | `options.nix` | the option |
  | `addresses.nix` | systemd-networkd and DHCP |
  | `dns.nix` | systemd-resolved and Quad9 |
  | `firewall.nix` | nftables |
  | `tcp.nix` | `bbr` and the send buffer |
  | `wifi.nix` | iwd, its state, and the privacy of the Wi-Fi |

- `modules/network/`: one option, `monad.network.enable`, turned on by the
  workstation. It is a slice and not part of `core/`, because a server may
  want another network.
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
  unit.

### Open points

- A real Wi-Fi card, IPv6 and the login page of a public network are not
  tested.
- After the access point goes away and comes back, iwd took 83 seconds to
  reconnect: it waits longer between scans, up to 300 seconds
  (`MaximumPeriodicScanInterval`). With 10 seconds it took 57, in one run.
- The cable still sends the host name to the DHCP server.
- The VPN is a slice of its own, not started: the provider is not chosen,
  and its key needs a place outside the repo.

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
  decided). The older ones stay on the disk until they are collected, but
  after three bad rebuilds in a row only the ISO gets back in. `nixos-rebuild
  test` tries a change without adding a generation.
- The kernels are copied to the ESP: GRUB cannot read them on the encrypted
  disk, and NixOS copies them when `/boot` is another file system. Kernel and
  initrd of vader are 48 MiB per generation.
- `Windows` is an entry of our own in `extraEntries`: GRUB looks for
  `/EFI/Microsoft/Boot/bootmgfw.efi` on every disk at every boot, so the entry
  comes and goes with the disk, without a rebuild. GRUB sees only the disks
  the firmware has started: with a "fast boot" one can be missing.
- `Firmware` restarts into the settings of the firmware (`fwsetup`), the way to
  any other system.
- The ESP must be mounted at `boot.loader.efi.efiSysMountPoint`, or GRUB would
  be written on the tmpfs of `/` and lost: an assertion refuses the host.
- `task vm` starts the kernel without a boot loader and has no ESP, so the slice
  turns GRUB off there. It does so with `lib.mkVMOverride`, the priority nixpkgs
  has for this. Plymouth stays on in the VM.
- `UseSimpledrm=1`: Plymouth ignores the display of the firmware for 8 seconds,
  waiting for the driver of the graphics card. With a driver that is not in
  the initrd, as NVIDIA's, the prompt for the passphrase came after 9.9
  seconds; with the option, after 2.1. The price is a possible flicker when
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
  install of vader with the script of disko, two encrypted disks and `/` on a
  tmpfs, then the menu, the passphrase typed in Plymouth and the system up
  with no failed unit; and apart, a stand-in for Windows on a second disk found
  and started. The ESP was 512 MiB and there was no swap, to fit the disks of
  the test.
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
- Nothing sets the keyboard layout, so the passphrase of the disk is typed on
  the US one: on a Swiss keyboard Y and Z are swapped. Plymouth follows
  `console.keyMap` (tried with `sg`). It comes next, as a field of the host,
  before the first install.
- Not tested: real hardware, NVIDIA, a real Windows, and hibernation with GRUB.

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
| Folders to group the slices in `modules/` | not needed with five slices |
| A man page on the machines | brings the documentation of other packages, or extra machinery; not needed now |
| The docs generator outside `docs/` | the convention keeps it next to what it generates |
| `install.json` for the facts of the installation | it splits the choices across two files; the user wants every choice in `host.nix` |
| The installer patching the text of `host.nix`, or writing Nix from Bash | fragile; it rewrites the whole file from its value through `lib.generators.toPretty` and nixfmt |
| Install-time settings such as `hibernation` in a separate file | it splits the choices; the description of the option warns instead |
| The five earlier layouts of the user as a base plus deltas | replaced by one layout built from the settings, with measured values (the user decided) |
| A default for `monad.disks.bulk` (`null`) or any setting of the disks | every fact is stated (the user decided); a forgotten one fails instead of becoming `null` or `[ ]` |
| `swapSize` as a setting | the RAM is in the facter report; the size is derived, the choice is `hibernation` |
| `battery` read from the chassis type of the facter report | the chassis is a guess; the pinned nixos-facter drops the SMBIOS battery table |
| The same-device check as a NixOS assertion | `disko --flake` never checks assertions; the `apply` of `bulk` throws on every path |
| `resume=` with `noresume` in the VM | systemd finds a btrfs swap file through `HibernateLocation` |
| `inputs` through `specialArgs` | any slice could reach any input; the composition root wires disko |
| `disks` in the host contract, for every role | the server has another structure; the disks are a setting of the workstation role (the user decided) |
| The disks slice reading `monad.host.role.workstation` | a module never reads a role; the role sets `monad.disks.*` |
| The `disk` type written again in the role | two copies of one type; the role takes it from `options.monad.disks` |
| Formatting `facter.json` with biome | it is generated; biome would become a second owner |
| `facter.json` out of the repo | CI, Renovate and every other machine evaluate the host from it, a Git flake does not see an ignored file, and a new report can give another system |
| sops or git-crypt for `facter.json` | sops decrypts on the running machine, but Nix reads the file at evaluation; with git-crypt CI needs the key |
| The filter of `facter.json` in jq | the contract checks the report too, so the rule would be written twice |
| Keeping in `facter.json` only the fields NixOS reads | a field that a later nixpkgs reads would be missing without a word |
| A `task facter` that writes the report | no machine needs it yet; to look at again with the installer (the user decided) |
| `REUSE.toml` for `docs/options.md` | a `.license` file, as for the other generated files |
| The Adiantum modules in `boot.initrd.kernelModules`, by module name | the generic `nhpoly1305` registers first, so the kernel never loads the SSE2 or AVX2 one, and they never enter the initrd |
| The path of `/persist` and its `neededForBoot` in the disks slice | the persistence slice uses the path, so it owns it; the layout only mounts there |
| A slice other than persistence setting `environment.persistence` | impermanence would run even with the persistence slice off; every slice goes through `monad.persistence.*` |
| impermanence pinned to an unmerged pull request (#334) | unreviewed code; the tmpfiles lines fix the owners until the fix is merged |
| sudo | sudo-rs is memory-safe, with the same command and rules |
| run0 with its `sudo` shim | no setuid binary, but it needs polkit, a daemon with a JavaScript rules engine; the user chose sudo |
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
| NetworkManager | about 80 MiB more, with polkit and ModemManager; networkd and iwd do what is needed |
| `DNSOverTLS = "opportunistic"` | whoever blocks the encryption gets the names in clear, with no warning |
| The DNS server of each network | who runs the network sees every name (the user decided for Quad9) |
| DNSSEC in resolved | Quad9 already validates, and the connection to it is authenticated |
| `fq` as the default qdisc | with `bbr`, the same speed as the default `fq_codel` in three runs each |
| `tcp_rmem` at 16 MiB | it lowers the maximum: the kernel already sets about 30 MiB in the VM |
| `rmem_max` and `wmem_max` at 16 MiB | they bound only the programs that set their own buffer, and none here does |
| `checkReversePath = "strict"` | it can drop valid traffic with the cable and the Wi-Fi both up |
| Refusing `ping` | it hides little and makes a fault harder to find |
| The VPN in the network slice | another capability, and an optional one; it needs a provider and a key |
| Limine | the user prefers the look of GRUB. Limine has Secure Boot as an option and restarts into Windows by name, but its menu is text: icons and free placement need undocumented tricks |
| A GRUB patched for animations (`a1ive/grub`) | no longer maintained, its code stops in 2023; Plymouth animates the boot instead |
| lanzaboote | it is built on systemd-boot, and the boot loader is GRUB |
| `useOSProber` | it looks for other systems at the rebuild, not at boot, and the menu depends on the disks connected at that moment |
| A password for GRUB | without Secure Boot a USB stick gets around it; the encryption of the disk protects the data |
| `default = "saved"` in GRUB | an old generation would start again without a word |
