<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the DTCG mechanism, increment 2, 2026-12-22: the trial and the seeds

A part of `.ai-docs/reports/reviews/2026-12-22-implementation-dtcg-mechanism-2.md`. It holds, word for word, the brief and the reply of the mutation trial, then the seeds. The verdicts are in the report.

## Brief M

You run a mutation trial on a small change of a monorepo. You judge whether its checks catch faults; you do not fix anything.

Read first, in the worktree /home/andreaaazo/Dev/monad/.claude/worktrees/go-settings (read only: never write there, nor in /home/andreaaazo/Dev/monad): `armorer/CLAUDE.md`, "Subagents" of `armorer/.ai-docs/critique.md`, then the change, not yet committed: `git -C <worktree> diff HEAD -- tools monados/mise.toml`. Its heart is `tools/checks/scripts/go/lint`.

What it promises. Each `mise.toml` that pins Go (`monados/mise.toml`, which serves the module `monados/installer/program`, and `tools/monad-yamlfmt/mise.toml`) sets, under `[env]`, `GOARCH = ""`, `GOENV = "off"`, `GOEXPERIMENT = ""`, `GOFLAGS = ""`, `GOOS = ""`, `GOPACKAGESDRIVER = "off"`, `GOTOOLCHAIN = "local"` and `GOWORK = "off"`, so that no such setting of the machine (its shell, the file `GOENV` names, a `go.work` in a folder above) reaches Go or golangci-lint. `tools/checks/scripts/go/lint <module>` fails with 78, and names the line to write, when one of the eight is missing or has another value, whatever the shell of the person who runs it holds; it fails with 69 when mise cannot run. Every Go program the script starts runs through `mise exec` of the module.

Your scratch copy, your own:
- `D=$(mktemp -d)`; `git clone -q --no-hardlinks <worktree> $D/repo`; `git -C <worktree> diff --binary HEAD | git -C $D/repo apply`; then in the clone `git config commit.gpgsign false` and commit everything as the base.
- `export MISE_TRUSTED_CONFIG_PATHS=$D`, for your process only: never `mise trust`, never a global setting. If `python3` answers with an error of mise, use `/usr/bin/python3 -I`.

The project has no test of this script: the check itself, run by `task check` on both modules, is the test. Beside it, `/home/andreaaazo/.claude/jobs/8e4ba0fa/tmp/seeds.sh <folder that holds the clone as repo>` seeds 38 cases, one at a time, resets the clone to its last commit between them, and ends with a line "N ok, M bad" (about ten seconds). Copy it, never change the original.

Make six small faults of your own choice, one at a time, each from the clean base:
1. Three in the logic of `check_go_settings` or of `main` in `tools/checks/scripts/go/lint`: a condition inverted, a value changed, a line left out, a command moved out of `mise exec`. Commit each in the clone, run the check on the clean data of both modules, then `seeds.sh`, then, when it matters, the check with hostile values in the environment. Say which case changed, or "survived".
2. Three in the data the check guards (the two `mise.toml`, another configuration file that mise reads for the module, or the environment of the person who runs it), each a plausible mistake or habit of a person that breaks the promise above, and that `seeds.sh` does not already seed: read it first. Run the check on each, and show with `go env` or `go test` whether the setting really reaches Go.

Run nothing long, no virtual machine, no `task check` of the whole repository, no WebFetch. Independent commands may run at the same time. Stop when the six are done.

Return, in under 500 words, a table: the number (M1 to M6), the fault word for word (file, before, after), the command run, its exit status and the message or "survived". Then, for each survivor, one line on whether a developer would really be harmed by it, with the evidence. Then the path of your scratch copy. Report what you saw, what goes against the change included.

## Reply M

Six faults, each committed alone on the clean base (M6: shell only). M1 was caught; M2 to M6 survived the clean check on both modules and `seeds.sh`. The base gives 38 ok, 0 bad, and exits 0 on both modules with eight hostile values.

`lint` is `tools/checks/scripts/go/lint`; "clean" is `lint <module>` on both modules.

| # | Fault (before → after) | Run | Result |
| --- | --- | --- | --- |
| M1 | `lint`: `${names[@]/%/=seeded}` → `${names[@]/%/=}` | clean; `seeds.sh` | 0, 0; **caught**, 28 ok, 10 bad: "without" `GOARCH`, `GOEXPERIMENT`, `GOFLAGS`, `GOOS`, and "two lines" |
| M2 | `lint`: `wait "$!" \|\| die 69 "mise cannot run…"` → removed | clean; `seeds.sh` | 0, 0; 38 ok: **survived** |
| M3 | `lint`: `"${mise_bin}" -C "${module_dir}" exec -- "${golangci_bin}" run` → `"${golangci_bin}" run` | clean; `seeds.sh` | 0, 0; 38 ok: **survived** |
| M4 | new `mise.ci.toml` beside each `mise.toml`, by `mise set -E ci GOFLAGS=-run=Nothing` | clean; `seeds.sh` | 0, 0; 38 ok: **survived**; with `MISE_ENV=ci`, 78 `GOFLAGS = ""` |
| M5 | both `mise.toml`: `GOFLAGS = ""` → `GOFLAGS = "{{ get_env(name='MONAD_GOFLAGS', default='') }}"` | clean (`seeds.sh` not run) | 0, 0: **survived**; with `MONAD_GOFLAGS=-run=Nothing`, 78 |
| M6 | shell with `mise activate zsh`, already in the module: `export GOFLAGS=-run=Nothing` | `lint .` in that shell, both modules | 0, 0: **survived** |

Survivors, would a developer be harmed:

- **M2, little.** I pinned a locked but uninstalled `jq` with an unreachable host, so `which go` passes and `exec` fails. The base exits 69; the mutant exits 78 and asks for four lines already there. It still fails, with the wrong cause.
- **M3, yes, silently.** With an unused function in a new `probe_linux.go` and `GOOS=windows`, the mutant exits 0 with "0 issues."; the base exits 1 and names it. `GOFLAGS=-bogus`, `GOWORK=/tmp/none` and `GOPACKAGESDRIVER=/nope` make the mutant exit 3. No case of `seeds.sh` runs with a hostile shell.
- **M4, yes, for whoever sets `MISE_ENV=ci`.** `go env GOFLAGS` gives `-run=Nothing`; `tools/monad-yamlfmt/scripts/test` exits 0 with 16 of 16 packages "[no tests to run]". Nothing in `.github`, `scripts`, `tools/*/scripts` or the two Taskfiles I searched sets `MISE_ENV`, so CI would stay green.
- **M5, yes, for whoever sets that variable, but the least likely habit.** Same silent green: 16 of 16. The check sees it only in a shell that holds the variable.
- **M6, only for `go` typed by hand.** `go env GOFLAGS` gives `-run=Nothing`, and `go test` runs no test and passes. `mise exec` still gives an empty value, so the tasks are safe. Exported before entering the folder, it is shut out. I simulated the prompt by calling mise's hook.

Seen on the unmutated change:

- When mise fails, the base prints an extra line before its own message: `lint: error: line 138: command exited with status 1: …`. The command is at line 156; line 138 is the start of the function.
- A `mise.toml` in a folder below the module root (`tools/monad-yamlfmt/internal/fixer/`) sets `GOFLAGS` there, and the check exits 0.
- `CGO_ENABLED`, `GODEBUG`, `GOAMD64`, `GOPROXY` and `GO111MODULE` still reach Go from the shell. They are outside the eight, so outside the promise. Only `GO111MODULE=off` made the check fail (3).
- It holds against a `GOFLAGS` in mise's global `config.toml` (shut out), and catches one in `config.override.toml`, through `MISE_ENV_FILE`, or with `MISE_NO_ENV=1` (78).

Scratch copy: `/tmp/tmp.IoerwjD7tP`, with the clone in `repo`, back on its base. I wrote nothing in the worktree.

## The seeds

Run as `bash seeds.sh <folder>`, where `<folder>/repo` is a clone with the change committed. 46 cases, about 15 seconds. The trial had the first 38; the hostile shell, the mise that fails and the two logs came from its survivors.

```bash
#!/usr/bin/env bash
root=$(cd -- "$1" && pwd -P)
export MISE_TRUSTED_CONFIG_PATHS=${root}
mise_bin=$(type -P mise)
mkdir -p "${root}/bin" "${root}/stub"
printf '#!/bin/sh\necho called >>%s/driver.log\nexit 1\n' "${root}" >"${root}/bin/gopackagesdriver"
printf '#!/bin/sh\necho called >>%s/go.log\nexit 1\n' "${root}" >"${root}/bin/go"
printf '#!/usr/bin/env bash\nif [[ " $* " == *" --null "* ]]; then exit 1; fi\nexec %s "$@"\n' "${mise_bin}" >"${root}/stub/mise"
chmod +x "${root}"/bin/* "${root}/stub/mise"
printf 'GOFLAGS=-run=Nothing\nGOOS=windows\n' >"${root}/goenv"
printf 'go 1.99\nuse ./nothing\n' >"${root}/hostile.work"
plain=(env -i HOME="${HOME}" MISE_TRUSTED_CONFIG_PATHS="${root}")
clean_path=$(dirname -- "${mise_bin}"):/usr/bin:/bin
hostile=("${plain[@]}" PATH="${root}/bin:${clean_path}" GOARCH=386 GOENV="${root}/goenv" GOEXPERIMENT=nosuch
  GOFLAGS=-run=Nothing GOOS=windows GOPACKAGESDRIVER="${root}/bin/gopackagesdriver" GOTOOLCHAIN=go1.99 GOWORK="${root}/hostile.work")
broken=("${plain[@]}" PATH="${root}/stub:${clean_path}")
cd -- "${root}/repo" || exit 1
ok=0
bad=0
case_of() {
  local -r name=$1 module=$2 want=$3 text=$4
  shift 4
  local out status
  out=$("$@" tools/checks/scripts/go/lint "${module}" 2>&1)
  status=$?
  if [[ ${status} == "${want}" && ${out} == *"${text}"* ]]; then ok=$((ok + 1)); else
    bad=$((bad + 1))
    printf 'BAD  %s: %s\n%s\n' "${name}" "${status}" "${out}"
  fi
  git checkout --quiet .
  git clean --quiet --force -d
}
declare -A good=([GOARCH]='' [GOENV]=off [GOEXPERIMENT]='' [GOFLAGS]='' [GOOS]='' [GOPACKAGESDRIVER]=off [GOTOOLCHAIN]=local [GOWORK]=off)
declare -A near=([GOARCH]=amd64 [GOENV]='' [GOEXPERIMENT]=jsonv2 [GOFLAGS]=-v [GOOS]=linux [GOPACKAGESDRIVER]='' [GOTOOLCHAIN]=auto [GOWORK]='')
for pair in monados:monados/installer/program tools/monad-yamlfmt:tools/monad-yamlfmt; do
  t=${pair%%:*}
  m=${pair#*:}
  case_of "$t clean" "$m" 0 '0 issues.'
  for n in GOARCH GOENV GOEXPERIMENT GOFLAGS GOOS GOPACKAGESDRIVER GOTOOLCHAIN GOWORK; do
    sed -i "/^$n = /d" "$t/mise.toml"
    case_of "$t without $n" "$m" 78 "under [env]: $n = \"${good[$n]}\""
    sed -i "s/^$n = .*/$n = \"${near[$n]}\"/" "$t/mise.toml"
    case_of "$t $n=${near[$n]}" "$m" 78 "under [env]: $n = \"${good[$n]}\""
  done
  sed -i '/^GOFLAGS = /d; /^GOWORK = /d' "$t/mise.toml"
  case_of "$t two lines" "$m" 78 'under [env]: GOFLAGS = "", GOWORK = "off"'
  printf '[env]\nGOFLAGS = "-run=Nothing"\n' >"$t/mise.local.toml"
  case_of "$t mise.local.toml" "$m" 78 'under [env]: GOFLAGS = ""'
  case_of "$t hostile shell" "$m" 0 '0 issues.' "${hostile[@]}"
  mkdir "$m/internal/zz"
  printf 'package zz\n\nfunc unusedHelper() {}\n' >"$m/internal/zz/zz_linux.go"
  case_of "$t hostile shell, an issue only Linux sees" "$m" 1 'unusedHelper' "${hostile[@]}"
  case_of "$t mise fails" "$m" 69 'mise cannot run a command for' "${broken[@]}"
done
for log in driver.log go.log; do
  if [[ -e ${root}/${log} ]]; then
    bad=$((bad + 1))
    printf 'BAD  a program of the machine was run: %s\n' "${log}"
    rm -- "${root}/${log}"
  else ok=$((ok + 1)); fi
done
printf '%s ok, %s bad\n' "${ok}" "${bad}"
```
