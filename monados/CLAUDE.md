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
  whole repo), `tools/commits` (commitlint), `tools/monad-yamlfmt` (YAML
  formatter in Go), the root `Taskfile.yml`, and `.github/` (CI, Renovate).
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
  | `core/` | the contract, NixOS | roles, the internals of slices |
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
  installer writes (`default.nix` must match it).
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
  machine (role, its settings such as the disks, `stateVersion`) in its
  `default.nix`, the type of a setting passed to a module in the option of
  that module.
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

- Hosts are data. A host has one file of choices, `default.nix`, and one
  generated file, `facter.json`, written by nixos-facter.
- A program never patches the text of a file, and never assembles Nix as
  text from Bash. A generated file has one owner and is rewritten whole.
- The installer may write `default.nix`, but only whole: it reads its value,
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
| `flake.nix` | inputs `nixpkgs` (nixos-unstable), `disko` and `flake-parts`; `disko/nixpkgs` and `flake-parts/nixpkgs-lib` follow `nixpkgs`; `systems = [ "x86_64-linux" ]` | imports `./flake-modules` only |
| `flake-modules/` | the composition root: `hosts.nix`, `installer.nix`, `docs.nix` | wiring only, no logic |
| `contracts/host/` | the schema of `monad.host`: what a host may say | |
| `core/` | always on, on every machine: `base.nix`, `hardware.nix`, `identity.nix`, `vm.nix` | |
| `modules/` | bricks, each behind an `enable` switch, off by default; `modules/disks/` holds the disko layout of the workstation and the three NixOS settings it needs outside disko | a host never turns them on |
| `roles/` | switches only: a role turns modules on | |
| `hosts/<name>/` | the data of one machine: `default.nix` and `facter.json` | data, never a module |
| `installer/` | the installer ISO | does not import `core/` |
| `docs/` | `default.nix` builds `options.md` | `options.md` is generated |
| `scripts/` | one Bash script per task | bounded to `monados/` |

The folder is named `core/`, not `common/`: the user chose it.

### flake-modules: the composition root

- `hosts.nix` defines `flake.nixosModules.default`, the one list of what
  every machine is made of: `inputs.disko.nixosModules.disko`,
  `../contracts/host`, `../core`, `../modules`, `../roles`. disko is a
  framework, so the composition root wires it; passing `inputs` to the
  modules through `specialArgs` would let any slice reach any input.
- `mkHost` builds `nixosConfigurations.<name>` for every folder of `hosts/`
  from that module plus two data modules:
  `{ _file = …/hosts/<name>/default.nix; monad.host = import dir; }` and
  `{ _file = ./hosts.nix; monad.host = { inherit name; facter = dir + "/facter.json"; }; }`.
  `_file` names the file where a definition is written, so an error points
  at it. `name` and `facter` belong to `hosts.nix`: no host file contains
  them, they follow from the folder. `facter` is only the path: NixOS reads
  the report itself.
- `installer.nix` builds `packages.<system>.iso`.
- `docs.nix` builds `packages.<system>.docs` (see Documentation).
- The composition root must stay free of logic: no conversions, no
  conditions. The user rejected a shorthand conversion in `mkHost` for this
  reason.

### The host contract and the hosts

- `contracts/host/default.nix` declares `monad.host` as a closed submodule.
  Every option has a description.

  | Field | Type | Written in |
  | --- | --- | --- |
  | `name` | `uniq str`, the folder name | `hosts.nix` |
  | `facter` | `uniq path`, the path of `facter.json` | `hosts.nix` |
  | `stateVersion` | `str` | `default.nix` |
  | `role` | `attrTag`, one variant per file of `roles/` | `default.nix` |

  The contract holds only what every host has. There is no `system`: the
  facter module of NixOS sets `nixpkgs.hostPlatform` with `mkDefault` from
  the report. There are no disks: they are a setting of the workstation
  role, because the server has another structure (the user decided).
- `name` and `facter` are `lib.types.uniq`, so a host file that sets them
  fails, even with the same value. Without `uniq`, `str` and `path` accept
  equal definitions from two files without a word; only different values
  conflict (verified). Each field has one owner, and `uniq` enforces it.
- The contract reads the whole host with `builtins.deepSeq` in an assertion,
  role settings included. A type is checked only when its value is read,
  and the device of a disk is not part of the toplevel: without the
  `deepSeq`, a `/dev/nvme0n1` passed.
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
      };
    };
    stateVersion = "27.05";
  }
  ```

- So a host can set only contract fields. Anything else is rejected, for
  example "The option `monad.host.desktop' does not exist". This is what
  makes the host choose only through its role. A host written as a module
  could set any NixOS option and bypass the roles.
- One host is one machine at a time. Reinstalling a machine reuses its host
  folder: the installer keeps `default.nix`, completing it when something
  is missing, and rewrites `facter.json`.
- vader is a placeholder for a future machine (the user decided). Its
  `default.nix` holds fictitious data, so the whole `monad.host` namespace
  can be seen: the main disk `/dev/disk/by-id/nvme-vader-main` (`nvme`,
  holding `ai` and `vms`) and the bulk disk
  `/dev/disk/by-id/ata-vader-bulk` (`hdd`, holding `data` and `gaming`),
  which match no real disk, `hibernation = true` and `battery = false`. Its `facter.json` is a placeholder too: a real
  report (format `version` 1) of the pinned nixos-facter 0.4.4, taken in a
  throwaway QEMU VM with `-cpu qemu64,+aes`, 16 GiB of RAM and no disk, so
  it holds only virtual hardware (QEMU, SeaBIOS). With them vader
  evaluates with no warnings. The real choices and report replace them when
  the machine exists. Never fill its data from the machine monados is
  developed on: that machine must not be touched.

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
              description = "Workstation. Its settings shape the disks at install: changing one later needs a reinstall.";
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
                };
              };
            };
          };
        };
      };
    };

    config = lib.mkIf (cfg != null) {
      monad.disks = {
        enable = true;
        inherit (cfg.disks) main bulk;
        inherit (cfg) hibernation battery;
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
  the description of the role says so; it stays in `default.nix` with every
  other choice.
- Exactly one role matters because the disko layout depends on the role.
  Only the workstation turns `monad.disks` on. The server has no disks and
  no layout yet, so a server host does not evaluate ("The ‘fileSystems’
  option does not specify your root file system").

### core

- `base.nix` imports the `minimal` and `perlless` profiles of nixpkgs and
  sets `system.forbiddenDependenciesRegexes = lib.mkForce [ ];`. The minimal
  profile turns every documentation off, man pages included. perlless keeps
  the boot free of Perl, but its `forbiddenDependenciesRegexes = [ "perl" ]`
  also refuses every package that needs Perl (git, Firefox, GNOME). The
  option is a list, and lists concatenate, so only a priority can empty
  it: this is why `mkForce` is there (principle 6).
- `hardware.nix` sets `hardware.facter.reportPath = config.monad.host.facter;`.
- `identity.nix` maps the contract to NixOS: `networking.hostName` and
  `system.stateVersion`.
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
  Renovate refreshes every `flake.lock` once a day (`lockFileMaintenance`).
- Evaluating a `path:` flake whose lock is stale rewrites `flake.lock`
  ("warning: updating lock file"). So builds and evaluations pass
  `--no-update-lock-file`, and pinned tools are never run through a devShell
  or `nix run`.
- A `path:` flake includes untracked files; a `git+file:` flake does not.
- Rejected: running everything in Docker, and pinning through a devShell.
- CI installs Nix with `cachix/install-nix-action`, pinned by commit, in the
  Checks and Lockfiles jobs (`enable_kvm: false`).

## Scripts and tasks

- `monados/Taskfile.yml` (run `task` from `monados/`; the root includes it as
  internal): `docs`, `docs:check`, `iso`, `lock`, `lock:check`, `outdated`,
  `update -- <input>`, `vm -- <host>`. Keys are in alphabetical order.
- The root `Taskfile.yml`: `check` runs `checks:check`, `monad-yamlfmt:check`
  and `monados:docs:check`; `lock`, `lock:check` and `outdated` include
  monados; `verify` runs check, commit lint, lock check and tests.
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
2. Unit: nix-unit (in the pinned nixpkgs, supports `expectedError.msg`) on
   the contract, the roles and the disk layout, behind a monados `test` task
   wired into the root `task test`, with Nix in the CI Test job. Planned.
3. Evaluation: `nix flake check --no-build`. A workstation host has a root
   file system, so it evaluates as soon as it has its `facter.json` and its
   settings. It passes on the repo with the placeholder vader. Needs its
   task and its CI job. Planned.
4. Build. Planned.
5. VM tests, with `enable_kvm: true` in CI. Planned.

## Disks, facter and the installer

### What is chosen and what is measured

| Kind | Examples | Decided by | Lives in |
| --- | --- | --- | --- |
| Facts about the hardware | CPU has AES, RAM, drivers, disks present | the machine | `hosts/<name>/facter.json` |
| Everything chosen | role and its settings (for a workstation, the disks to install on, their type and what each holds, hibernation, battery), `stateVersion` | the user, or the installer for them | `hosts/<name>/default.nix` |

The user decided: one file of choices per host, and no `install.json`. How
many disks to install on cannot be derived from the hardware, so it is a
choice in `default.nix`, and the layout follows from it. The disks are a
setting of the workstation role; the server will have its own structure.
The type of a disk and the battery are facts, but the pinned nixos-facter
does not report them: it has no rotational field, and it drops the SMBIOS
battery table ("currently not supported" in `pkg/facter/smbios.go`), so
they are settings, which the installer reads from `/sys`.

### Files of a host

- `default.nix`: everything chosen. Written by the user, or by the installer
  under the rule of principle 12. Writing it by hand in the canonical form
  (keys sorted, attribute sets nested) keeps a reinstall from changing its
  look.
- `facter.json`: the report of nixos-facter, run as root on the machine
  itself, with the pinned nixos-facter:
  `sudo "${facter}/bin/nixos-facter" > hosts/<name>/facter.json`. Without
  `--output` it writes to standard output, so the file belongs to the user.
  It replaces `hardware-configuration.nix`: NixOS reads it through
  `hardware.facter.reportPath`, the parsed report is
  `config.hardware.facter.report`, and NixOS sets `nixpkgs.hostPlatform`
  from it with `mkDefault`. Never edited; rewritten whole on every install.
- A host without its `facter.json` does not evaluate ("opening file
  …/facter.json: No such file or directory").

### The installer (planned)

- disko formats from the evaluated host: `disko --flake .#<name>` reads
  `nixosConfigurations.<name>.config.disko.devices` (verified in `cli.nix`
  of the pinned disko). So the installer reads the choices of `default.nix`
  and asks only what is missing.
- No `default.nix`: it asks everything and generates the file. It asks the
  role first, then the settings of that role.
- A complete `default.nix`: it uses it and does not touch it; it writes only
  `facter.json`.
- Something missing: evaluation names it ("The option
  `monad.host.role.workstation.disks.main' was accessed but has no value
  defined"). The installer reads the raw data (`import`) to find the
  missing fields, asks only those, and rewrites the file whole.
- Valid but wrong for this machine, which evaluation cannot see: a
  `/dev/disk/by-id/…` that does not exist here. The installer checks every
  device, asks again, and rewrites the file whole.
- A `stateVersion` already there is kept; moving it on a reinstall is the
  user's choice.
- The type of a disk: `lsblk --nodeps --output NAME,TRAN,ROTA,SIZE,MODEL`.
  `TRAN` `nvme` is `nvme`; `sata` or `usb`, or eMMC, with `ROTA` 0 is
  `ssd`; `ROTA` 1 is `hdd`.
- The battery: a `BAT*` entry in `/sys/class/power_supply`.
- Always `/dev/disk/by-id/…`, never `/dev/sdX`: the order changes between
  boots. Take the link to the whole disk, not a `-partN`.
- The installer is optional, as in NixOS. Without it: write `default.nix`
  and run nixos-facter by hand. Same files, same checks.

### The disks slice

- Every value of the layout is the user's, chosen by benchmark, and never
  changes without the user. Every percentage below is against the default
  of disko (AES with 512-byte sectors, dm-crypt queues on, crc32c,
  `relatime`, no compression, no TRIM).

  | File | What it holds |
  | --- | --- |
  | `default.nix` | the schema: `monad.disks.enable`, `main`, `bulk`, `hibernation`, `battery`, and the type of a disk; it imports the other files |
  | `layout.nix` | `disko.devices`, and the assertion on the RAM |
  | `report.nix` | what the slice reads from the facter report: `aes` and `memoryBytes` |
  | `keys.nix` | where the key of the bulk disk is kept on the system |
  | `persist.nix` | `fileSystems."/persist".neededForBoot` |
  | `crypttab.nix` | the line of the bulk disk in `/etc/crypttab` |
  | `initrd.nix` | the Adiantum modules of the initrd, without AES |

- disko produces three NixOS settings outside `disko.devices`, and each has
  its own file and its own condition: `persist.nix` (always), `crypttab.nix`
  (with a bulk disk), `initrd.nix` (without AES).
- `report.nix` (a function `{ config, lib }`) and `keys.nix` (an
  attribute set) are values, not modules: two files of the slice import
  each, so AES and the path of the bulk key are written in one place.
  nixpkgs does the same (`import ./helpers.nix { inherit config lib; }` in
  `nat-iptables.nix` and `firewall-iptables.nix`). The path is shared by
  `layout.nix`, which copies the key there, and `crypttab.nix`, which reads
  it: two copies could drift, and `nofail` would hide the locked disk.
- No option of the slice has a default (the user decided), `bulk` included:
  a host states `bulk = null`, `holds = [ ]`, `false`. Every value goes
  through `declared`, a function in the `let` of `default.nix` that drops
  `emptyValue`, as nixpkgs does for `nonEmptyListOf` in `lib/types.nix`; it
  also wraps `substSubModules`, or the rebuilt type would lose it. Without
  it, a missing list or `nullOr` would be read as `[ ]` or `null` without a
  word, and a missing disk would fail as "The option `type' was accessed",
  without its path.
- A disk is `{ device; type; holds; }`:
  - `device` matches `/dev/disk/by-id/[^/]+`;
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

- Privacy: `facter.json` carries the `serial` of each disk (SMBIOS serials
  are left out), and the by-id paths in `default.nix` contain serials too.
  Decide before committing the data of a host if the repo is public.
- The file names of the Adiantum modules (`chacha` above all) are not
  verified on the pinned kernel 6.18.67; its config builds
  `CRYPTO_ADIANTUM`, `CRYPTO_CHACHA20` and `CRYPTO_NHPOLY1305` as modules. A
  wrong name fails the build of the initrd.
- Hibernation is not tested on hardware. Through `HibernateLocation`
  systemd waits at most 2 minutes for the device; whether that time
  includes the LUKS prompt is not verified.
- Not measured: an HDD as the system disk, the wear of the SSD, and the
  CPU saved in hours of battery.
- The programs that use `@models` and `@vms` (`OLLAMA_MODELS`, `HF_HOME`,
  the pool of libvirt) are pointed there outside disko, by the slice that
  installs them.
- Later phases: the installer itself, then TPM, an offline store, a CI ISO
  release and lanzaboote.

## Decisions rejected, and why

| Proposal | Why not |
| --- | --- |
| `role = "workstation"` | `types.coercedTo` cannot merge with other declarations, and a conversion in `mkHost` is logic in the composition root |
| `role.<name>.enable` | allows two roles at once; the disk layout needs exactly one |
| Host files as NixOS modules | they could set any option and bypass the roles |
| Docker or a devShell to pin Nix | the bootstrap through `flake.lock` pins it without either |
| `nil diagnostics` for the static check | built from source, its own parser, unstable output |
| A man page on the machines | brings the documentation of other packages, or extra machinery; not needed now |
| The docs generator outside `docs/` | the convention keeps it next to what it generates |
| `install.json` for the facts of the installation | it splits the choices across two files; the user wants every choice in `default.nix` |
| The installer patching the text of `default.nix`, or writing Nix from Bash | fragile; it rewrites the whole file from its value through `lib.generators.toPretty` and nixfmt |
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
| `REUSE.toml` for `docs/options.md` | a `.license` file, as for the other generated files |
