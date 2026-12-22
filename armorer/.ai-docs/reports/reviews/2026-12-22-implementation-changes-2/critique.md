<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the fixes of the Go settings, 2026-12-22: the trial and the seeds

A part of `.ai-docs/reports/reviews/2026-12-22-implementation-changes-2.md`. It holds, word for word, the brief of the mutation trial and its reply, then the seeds. The verdicts are in the report.

## Brief

You run a mutation trial on a small change of a monorepo. You judge whether its checks catch faults; you do not fix anything.

Read first, in the worktree /home/andreaaazo/Dev/monad/.claude/worktrees/go-settings (read only: never write there, nor in /home/andreaaazo/Dev/monad): `armorer/CLAUDE.md`, "Subagents" of `armorer/.ai-docs/critique.md`, then the change, not yet committed: `git -C <worktree> diff HEAD -- tools monados/mise.toml`, and the whole of `tools/checks/scripts/go/lint` and `tools/checks/scripts/go/fmt` as they are now.

What it promises. Each `mise.toml` that pins Go (`monados/mise.toml`, which serves the module `monados/installer/program`, and `tools/monad-yamlfmt/mise.toml`) sets eleven variables under `[env]`, the ones of `GO_SETTINGS` in `lint`, so that no such setting of the machine reaches Go or golangci-lint, and `activate_aggressive = true` under `[settings]`, so that in a shell where mise is active a folder put in the `PATH` afterwards does not give golangci-lint another `go`. `lint <module>` fails with 78 when one of these twelve lines is missing or has another value, whatever the shell holds, and its message names the line to write and the value that arrived; with 69, and one message alone, when mise fails. `fmt`, which `check` runs first, names `GOTOOLCHAIN` in the same words when it is wrong.

Your scratch copy, your own:
- `D=$(mktemp -d)`; `git clone -q --no-hardlinks <worktree> $D/repo`; `git -C <worktree> diff --binary HEAD -- tools monados/mise.toml | git -C $D/repo apply`; then in the clone `git config commit.gpgsign false` and commit everything as the base.
- `export MISE_TRUSTED_CONFIG_PATHS=$D`, for your process only: never `mise trust`, never a global setting. If `python3` answers with an error of mise, use `/usr/bin/python3 -I`.

The project has no test of this script in a job: the check itself, run by `task check` on both modules, is the test. Beside it, `/home/andreaaazo/.claude/jobs/8e4ba0fa/tmp/seeds2.sh <folder that holds the clone as repo>` seeds 33 cases for each module, one at a time, resets the clone to its last commit between them, and ends with a line "N ok, M bad". `MODULES=tools/monad-yamlfmt:tools/monad-yamlfmt` in its environment keeps one module, in about ten seconds: enough for a fault of the scripts. It writes into its folder, so give each mutant its own clone, and run up to three mutants at the same time. Copy it, never change the original.

Make six small faults of your own choice, one at a time, each from the clean base:
1. Four in the logic of `lint` or `fmt`: a condition inverted, a value changed, a line left out, a command moved out of `mise exec`, an order changed. Commit each in its clone, run the check on the clean data of both modules, then the seeds. Say which case changed, or "survived". Make sure with `bash -n` that a mutant is not just a syntax error.
2. Two in the data the check guards (the two `mise.toml`, another file or variable that mise reads, or the shell of the person who runs it), each a plausible mistake or habit of a person that breaks the promise above, and that the seeds do not already hold: read them first. Run the check on each, and show with a real result (`go env`, `go test`, or an unused function that the lint stops seeing) whether the machine really gets in.

Run nothing long, no virtual machine, no `task check` of the whole repository, no WebFetch. Stop when the six are done.

Return, in under 500 words, a table: the number (M1 to M6), the fault word for word (file, before, after), the command run, its exit status and the message or "survived". Then, for each survivor, one line on whether a developer would really be harmed by it, with the evidence. Then the path of your scratch copy. Report what you saw, what goes against the change included.

## Reply

All six faults survived. **M6 breaks the promise silently**, M5 breaks its wording, and M3 is a real gap that predates this change.

"Check" is `tools/checks/scripts/go/check <module>`, run on both modules. The clean base gives 68 ok, 0 bad. As a control outside the six, moving `golangci-lint run` out of `mise exec` gives 4 bad, so the seeds can fail. They run `fmt` in one case per module only.

| | Fault (before → after) | Run | Result |
|---|---|---|---|
| M1 | `fmt`: `exec "${mise_bin}" -C "${module_dir}" exec -- "${golangci_bin}" fmt` → `exec "${golangci_bin}" fmt` | check, seeds | 0, 0; 68 ok: survived |
| M2 | `lint`: the calls to `check_go_settings` and `check_path_order` moved from before `config verify` to just after `golangci-lint run` | check, seeds | 0, 0; 68 ok: survived |
| M3 | `lint`: `if ((tidy_status != 0))` → `== 0` | check, seeds | 0, 0; 68 ok: survived |
| M4 | `fmt`: `[[ ${toolchain} == local ]]` → `!= auto` | check, seeds | 0, 0; 68 ok: survived |
| M5 | Both `mise.toml`: `activate_aggressive = true` → line deleted, while the person's global mise config sets it (or `MISE_ACTIVATE_AGGRESSIVE=1`) | check | 0, "0 issues.": survived. Without either: 78, names the line |
| M6 | No `mise.local.toml` → one beside `mise.toml` with `[env]` `_.path = ["<folder with another go>"]` | check, with an unused function seeded in a `_linux.go` file | 0, "0 issues.": survived. Without the file: 1, `unusedHelper` |

**Harm of each survivor**
- **M1: little, and loud in the case tried.** With the seeds' hostile shell and an unformatted file, the base exits 1 with the diff. The mutant exits 3, "can't load config … go env -json GOMOD".
- **M2: little.** With the `GOPACKAGESDRIVER` line missing and a driver in the shell, the mutant runs that driver once and prints its error. It still ends with 78 and the right message; the base never runs it.
- **M3: yes.** With one `// indirect` removed from `go.mod`, the base exits 1; the mutant prints the same diff and exits 0. `git grep` finds no other `go mod tidy` in the repo.
- **M4: little.** With `GOTOOLCHAIN = "path"` or `"go1.27.5+auto"`, `fmt` alone passes (base: 78). `check` still ends with 78, through `lint`.
- **M5: little, but it contradicts "whatever the shell holds".** That person is protected by their own setting, and anyone without it gets 78, so the fault shows late, not never. The missing line does matter: in an active shell with another `go` put first, `mise exec -- sh -c 'go env GOOS'` gives `windows`, and golangci-lint alone exits 0 without seeing the function.
- **M6: yes, silent.** `mise -C <module> exec -- go env GOOS` gives `windows` on both modules, and the lint stops seeing the function. The same `_.path` in the global mise config also gives 0. All twelve lines are right, but nothing checks which `go` is found. My `go` was a wrapper that sets `GOOS=windows`, as in the seeds. CI would not have the local file; it is not ignored by git, so it shows as untracked.

**Also against the change**
- With the line present and `MISE_ACTIVATE_AGGRESSIVE=0` in the shell, `lint` fails with 78 and asks for the line that is already there.

**Limits**
- I ran the seeds on M1 to M4 only; M5 and M6 are data faults, so they got the check and the Go results above.
- My first M3 trial was invalid: its `go.mod` also broke golangci-lint. The result above is from the second.

Scratch copy: `/tmp/tmp.O3gg3keEPt` (`m1` to `m6`, base in `m0`, control in `ctl`). M6's local file is removed from its clone; `globalpath.toml` and `mybin/` reproduce it. I wrote nothing in the worktree.

## The seeds

As they are after the trial: 42 cases for the installer, 43 for monad-yamlfmt. Run them with `bash seeds.sh <folder>`, where `<folder>/repo` is a clone with everything committed; `MODULES` and `MISE_BIN` choose the module and the mise.

```bash
#!/usr/bin/env bash
root=$(cd -- "$1" && pwd -P)
export MISE_TRUSTED_CONFIG_PATHS=${root}
mise_bin=${MISE_BIN:-$(type -P mise)}
mkdir -p "${root}/bin" "${root}/stub" "${root}/windows" "${root}/used"
ln -sf "${mise_bin}" "${root}/used/mise"
printf '#!/bin/sh\necho called >>%s/driver.log\nexit 1\n' "${root}" >"${root}/bin/gopackagesdriver"
printf '#!/bin/sh\necho called >>%s/go.log\nexit 1\n' "${root}" >"${root}/bin/go"
printf '#!/bin/sh\nGOOS=windows exec %s "$@"\n' "$("${mise_bin}" -C "${root}/repo/monados" which go)" >"${root}/windows/go"
printf '#!/usr/bin/env bash\ncase " $* " in *" --null "*) [[ ${BREAK} == exec ]] && exit 1 ;; *" settings get "*) [[ ${BREAK} == settings ]] && exit 1 ;; esac\nexec %s "$@"\n' "${mise_bin}" >"${root}/stub/mise"
chmod +x "${root}"/{bin,windows}/* "${root}/stub/mise"
printf 'GOFLAGS=-run=Nothing\nGOOS=windows\n' >"${root}/goenv"
printf 'go 1.99\nuse ./nothing\n' >"${root}/hostile.work"
printf 'eval "$(%s activate bash)"\ncd -- "$2" || exit 1\neval "$(%s hook-env --shell bash)"\nexport PATH="$1:${PATH}"\nshift 2\n"$@"\n' "${mise_bin}" "${mise_bin}" >"${root}/active.sh"
plain=(env -i HOME="${HOME}" TERM=dumb MISE_TRUSTED_CONFIG_PATHS="${root}")
clean_path=${root}/used:/usr/bin:/bin
hostile=("${plain[@]}" PATH="${root}/bin:${clean_path}" GOAMD64=v3 GOARCH=386 GOENV="${root}/goenv" GOEXPERIMENT=nosuch
  GOFIPS140=latest GOFLAGS=-run=Nothing GOLANGCI_DIFF_PROCESSOR_PATCH=x GOOS=windows
  GOPACKAGESDRIVER="${root}/bin/gopackagesdriver" GOTOOLCHAIN=go1.99 GOWORK="${root}/hostile.work")
cd -- "${root}/repo" || exit 1
ok=0
bad=0
case_of() {
  local -r name=$1 module=$2 want=$3 text=$4
  shift 4
  local out status
  out=$("$@" "${root}/repo/tools/checks/scripts/go/${script:-lint}" "${root}/repo/${module}" 2>&1)
  status=$?
  if [[ ${status} == "${want}" && ${out} == *"${text}"* && ${out} != *'exited with status'* ]]; then ok=$((ok + 1)); else
    bad=$((bad + 1))
    printf 'BAD  %s: %s\n%s\n' "${name}" "${status}" "${out}"
  fi
  git checkout --quiet .
  git clean --quiet --force -d
}
issue_only_linux_sees() {
  mkdir "$1/internal/zz"
  printf '// Package zz is a seed.\npackage zz\n' >"$1/internal/zz/zz.go"
  printf 'package zz\n\nfunc unusedHelper() {}\n' >"$1/internal/zz/zz_linux.go"
}
declare -A good=([GOAMD64]='' [GOARCH]='' [GOENV]=off [GOEXPERIMENT]='' [GOFIPS140]='' [GOFLAGS]='' [GOLANGCI_DIFF_PROCESSOR_PATCH]='' [GOOS]='' [GOPACKAGESDRIVER]=off [GOTOOLCHAIN]=local [GOWORK]=off)
declare -A near=([GOAMD64]=v1 [GOARCH]=amd64 [GOENV]='' [GOEXPERIMENT]=jsonv2 [GOFIPS140]=off [GOFLAGS]=-v [GOLANGCI_DIFF_PROCESSOR_PATCH]=x [GOOS]=linux [GOPACKAGESDRIVER]='' [GOTOOLCHAIN]=auto [GOWORK]='')
for pair in ${MODULES:-monados:monados/installer/program tools/monad-yamlfmt:tools/monad-yamlfmt}; do
  t=${pair%%:*}
  m=${pair#*:}
  case_of "$t clean" "$m" 0 '0 issues.'
  for n in "${!good[@]}"; do
    sed -i "/^$n = /d" "$t/mise.toml"
    case_of "$t without $n" "$m" 78 "under [env]: $n = \"${good[$n]}\", not \"from-the-machine\""
    sed -i "s/^$n = .*/$n = \"${near[$n]}\"/" "$t/mise.toml"
    case_of "$t $n=${near[$n]}" "$m" 78 "under [env]: $n = \"${good[$n]}\", not \"${near[$n]}\""
  done
  sed -i '/^GOFLAGS = /d; /^GOWORK = /d' "$t/mise.toml"
  case_of "$t two lines" "$m" 78 'GOFLAGS = "", not "from-the-machine"; GOWORK = "off", not "from-the-machine"'
  printf '[env]\nGOFLAGS = "-run=Nothing"\n' >"$t/mise.local.toml"
  case_of "$t mise.local.toml" "$m" 78 'GOFLAGS = "", not "-run=Nothing"'
  sed -i '/^activate_aggressive = /d' "$t/mise.toml"
  case_of "$t without activate_aggressive" "$m" 78 'under [settings]: activate_aggressive = true, not false'
  sed -i 's/^activate_aggressive = .*/activate_aggressive = false/' "$t/mise.toml"
  case_of "$t activate_aggressive = false" "$m" 78 'under [settings]: activate_aggressive = true, not false'
  sed -i '/^GOTOOLCHAIN = /d' "$t/mise.toml"
  script=check case_of "$t without GOTOOLCHAIN, by check" "$m" 78 'the mise files that apply to' env GOTOOLCHAIN=auto
  case_of "$t hostile shell" "$m" 0 '0 issues.' "${hostile[@]}"
  issue_only_linux_sees "$m"
  case_of "$t hostile shell, an issue only Linux sees" "$m" 1 'unusedHelper' "${hostile[@]}"
  issue_only_linux_sees "$m"
  case_of "$t another go in an active shell, the same issue" "$m" 1 'unusedHelper' \
    "${plain[@]}" PATH="${clean_path}" bash --noprofile --norc "${root}/active.sh" "${root}/windows" "${root}/repo/$m"
  mkdir -p "${root}/xdg/mise"
  printf '[settings]\nactivate_aggressive = true\n' >"${root}/xdg/mise/config.toml"
  sed -i '/^activate_aggressive = /d' "$t/mise.toml"
  case_of "$t M5 the line only in the global file" "$m" 78 'under [settings]: activate_aggressive = true, not false' "${plain[@]}" XDG_CONFIG_HOME="${root}/xdg" PATH="${clean_path}"
  sed -i '/^activate_aggressive = /d' "$t/mise.toml"
  case_of "$t M5 the line only in the shell" "$m" 78 'under [settings]: activate_aggressive = true, not false' "${plain[@]}" MISE_ACTIVATE_AGGRESSIVE=1 PATH="${clean_path}"
  issue_only_linux_sees "$m"
  case_of "$t the shell says no, another go in an active shell" "$m" 1 'unusedHelper' \
    "${plain[@]}" MISE_ACTIVATE_AGGRESSIVE=0 PATH="${clean_path}" bash --noprofile --norc "${root}/active.sh" "${root}/windows" "${root}/repo/$m"
  printf '[env]\n_.path = ["%s"]\n' "${root}/windows" >"${root}/xdg/mise/config.toml"
  issue_only_linux_sees "$m"
  case_of "$t M6 another go from the global file" "$m" 1 'unusedHelper' "${plain[@]}" XDG_CONFIG_HOME="${root}/xdg" PATH="${clean_path}"
  script=check case_of "$t M1 check in a hostile shell" "$m" 0 '0 issues.' "${hostile[@]}"
  sed -i '/^GOPACKAGESDRIVER = /d' "$t/mise.toml"
  case_of "$t M2 no driver line, hostile shell" "$m" 78 'GOPACKAGESDRIVER = "off"' "${hostile[@]}"
  printf '\nrequire example.com/nothing v1.0.0 // indirect\n' >>"$m/go.mod"
  [[ $t == monados ]] || sed -i '$d' "$m/go.mod"
  [[ $t == monados ]] || sed -i '0,/ \/\/ indirect/s///' "$m/go.mod"
  [[ $t == monados ]] || case_of "$t M3 go.mod not tidy" "$m" 1 'indirect'
  git checkout --quiet .
  sed -i 's/^GOTOOLCHAIN = .*/GOTOOLCHAIN = "path"/' "$t/mise.toml"
  script=fmt case_of "$t M4 fmt with another toolchain" "$m" 78 'GOTOOLCHAIN = "local", not "path"'
  case_of "$t mise fails to run" "$m" 69 'mise cannot run a command for' "${plain[@]}" BREAK=exec PATH="${root}/stub:${clean_path}"
  case_of "$t mise fails to read" "$m" 69 'mise cannot read its settings for' "${plain[@]}" BREAK=settings PATH="${root}/stub:${clean_path}"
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
