<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the fixes of the relock check, 2026-12-22: the trial and the seeds

A part of `.ai-docs/reports/reviews/2026-12-22-implementation-changes.md`. It holds, word for word, the brief and the reply of the mutation trial, then the seeds. The verdicts are in the report.

## Brief M

You run a mutation trial on a small change of a monorepo. You judge whether its checks catch faults; you do not fix anything.

Read first, in the worktree /home/andreaaazo/Dev/monad/.claude/worktrees/maps-relock-check (read only: never write there, nor in /home/andreaaazo/Dev/monad): `armorer/CLAUDE.md`, "Subagents" of `armorer/.ai-docs/critique.md`, then `tools/maps/templates/modules.tmpl`, `tools/maps/templates/relock.tmpl` and `tools/maps/scripts/docs` as they are now in the worktree, with the change not yet committed: `git -C <worktree> diff HEAD`.

What they promise. `modules.tmpl`: every `mise.toml` that git tracks, but the root one, has its folder in `config_roots` of the root `mise.toml`, its `Taskfile.yml` in the includes of the root `Taskfile.yml`, and each of its tasks whose name the root has too, but `default` and `verify`, called by a task of the root. `relock.tmpl`: Renovate relocks the root and every module of `config_roots` after an update of its tools, by the one rule with `postUpgradeTasks` of `.github/renovate.json` and by `RENOVATE_ALLOWED_COMMANDS` of `.github/workflows/renovate.yml`.

Your scratch copy, your own:
- `D=$(mktemp -d)`; `git clone -q --no-hardlinks <worktree> $D/repo`; `git -C <worktree> diff --binary HEAD | git -C $D/repo apply`; then in the clone `git config commit.gpgsign false` and commit everything as the base.
- `export MISE_TRUSTED_CONFIG_PATHS=$D`, for your process only: never `mise trust`, never a global setting. If `python3` answers with an error of mise, use `/usr/bin/python3`.

The project has no test of these templates. The check itself, from the root of the clone, is `tools/maps/scripts/docs --check --commitlint "$PWD/tools/commits/scripts/lint"` (half a second; 0 in line, 65 a rule broken, 69 a tool failed). Beside it, `/tmp/maps-relock-src/seeds.sh <path of a clone>` seeds 37 cases, one at a time, resets the clone to its last commit between them, and ends with a line "N of 37 as wanted" (about half a minute). Copy it, never change the original.

Make six small faults of your own choice, one at a time, each from the clean base:
1. Three in the logic of the two templates or of what `docs` gives them: a condition inverted, a value changed, a line left out. Commit each in the clone, run `seeds.sh` on it, and say which case changed, or "survived".
2. Three in the data the check guards (the root `mise.toml` and `Taskfile.yml`, `.github/renovate.json`, `.github/workflows/renovate.yml`, a module tracked by git), each a plausible mistake of a person that breaks the promise above, and that `seeds.sh` does not already seed: read it first. Run the check on each.

Run nothing long, no virtual machine, no `task check` of the whole repository, no WebFetch. Stop when the six are done.

Return, in under 500 words, a table: the number (M1 to M6), the fault word for word (file, before, after), the command run, and the result: the case or the message that caught it, or "survived". For each survivor, one line on whether it does real harm, with the evidence. Then the path of your scratch copy. Report all you saw, what goes against the change included.

## Reply M

Two of the six faults were caught (M1, M2) and four survived (M3 to M6). On the clean base the check exits 0 and `seeds.sh` gives 37 of 37.

M1 to M3 ran `seeds.sh <clone>`; M4 to M6 ran `tools/maps/scripts/docs --check --commitlint "$PWD/tools/commits/scripts/lint"`.

| # | Fault (file: before → after) | Result |
|---|---|---|
| M1 | `relock.tmpl`, "globbed": `if path.Match . $file` → `if not (path.Match . $file)` | Caught, 36 of 37, only by "the root out of matchFileNames" (exit 0, wanted 65) |
| M2 | `modules.tmpl`, last assert: `(has $calls (printf "%s:%s" $name $task))` → `... (path.Base $module) $task` | Caught, 36 of 37, only by "8 an accent, whole" (exit 65, wanted 0) |
| M3 | `relock.tmpl`: the line `test.Assert (printf "Renovate does not commit %s: add it to fileFilters..." $lock) ...` left out | **Survived**, 37 of 37 |
| M4 | `tools/monad-yamlfmt/` deleted with its include and calls in the root and `tools/checks` Taskfiles; left in `config_roots` and in `commands` of `renovate.json` | **Survived**, exit 0 |
| M5 | `renovate.json`, `postUpgradeTasks`: nothing → `"workingDirTemplate": "{{{packageFileDir}}}"` | **Survived**, exit 0 |
| M6 | `renovate.yml`: `RENOVATE_ALLOWED_COMMANDS` moved from the `env` of "Run Renovate" to a new `env` of "Read the version of mise used by CI" | **Survived**, exit 0 |

**Harm of the survivors**
- **M3: real, a gap in `seeds.sh`, not in the change.** With `"tools/*/mise.lock"` out of `fileFilters`, M3's code exits 0 and the base exits 65. That edit is the missing case. "+ matchFileNames" still exits 65 because the `commands` assertion fails next; only its message changed.
- **M4: real.** `mise -C tools/monad-yamlfmt lock --bump` exits 1: "Directory specified with --cd does not exist". Renovate records a failed command as an artifact error. `task --list` still exits 0. The only sign is a mise WARN that the folder does not exist. `modules.tmpl` checks tracked `mise.toml` → `config_roots`, never the reverse.
- **M5: real if the template gives a module's folder.** In `/tmp/maps-relock-src/execute-post-upgrade-commands.ts` (lines 139-177) it becomes the cwd of every command. From `monados/`, `mise -C monados lock --bump` exits 1. I did not verify what `packageFileDir` resolves to in branch mode; if empty, the commands run from the root and nothing breaks. `relock.tmpl` limits the keys of the rule, not those of `postUpgradeTasks`.
- **M6: real, by reading, not run.** A step's `env` reaches that step only, and `allowedCommands` defaults to `[]` (`index.ts:213`), so Renovate would refuse every command. `relock.tmpl:29` takes the variable from any step of the job.

**Also seen**
- `seeds.sh` compares only exit statuses. In M1 two more cases stayed "as wanted" with a different message, so a case can pass for the wrong reason.
- By reading, not run: `$calls` pools the calls of all root tasks. `monad-yamlfmt:test` is called by both `test` and `test:unit`, so dropping it from one would pass. The seed deletes both. This fits the wording "called by a task of the root".
- When `commits:lint` is not called, the message says "call it from lint", but today it is called from `lint:commits`.

**Procedure:** the permission check refused my first command, which reset one clone between faults with `git reset --hard` and `git clean`. I used a new clone per fault instead. `seeds.sh` still does its own resets, inside the scratch clones only. The worktree's status and the original `seeds.sh` are unchanged.

Scratch copy: `/tmp/tmp.nXogz3uXLp` (`repo` is the base, `M1` to `M6` the faults, `M3h` and `baseh` the M3 harm test, `*.log` the seed runs).
## The seeds

`seeds.sh <clone>`, run with Bash on a clone of the repository with its work committed and `commit.gpgsign` off, never on the repository: it resets the clone after each case. The folder above the clone holds nothing else. The two Python files stand in `/tmp/maps-relock-src/`, where the script reads them.

`seeds.sh`:

```bash
#!/usr/bin/env bash
set -u
cd "$1"; export MISE_TRUSTED_CONFIG_PATHS=$(dirname "$1")
want=0 got=0
run() { local out s m; out=$(tools/maps/scripts/docs --check --commitlint "$PWD/tools/commits/scripts/lint" 2>&1); s=$?; got=$((got+1)); m=$(printf '%s\n' "$out" | grep -o 'assertion failed: .*\|docs: error: git.*\|error calling Read.*' | head -1 | sed 's/^assertion failed: //'); if [[ $s == "$2" && $m == *"${3-}"* && ( $s == 0 || -n ${3-} ) ]]; then want=$((want+1)); echo "ok   [$1] exit $s"; else echo "NOT  [$1] exit $s, wanted $2 with: ${3-}"; fi; [[ -z $m ]] || printf '     %.110s\n' "$m"; }
reset() { git reset -q --hard; git clean -qfd; }
jqi() { jq "$1" $R >r.new && mv r.new $R; }
py() { /usr/bin/python3 -c "$1"; }
R=.github/renovate.json; W=.github/workflows/renovate.yml; RULE='(.packageRules[]|select(.postUpgradeTasks))'; T=$RULE.postUpgradeTasks
new() { mkdir -p "$1"; cp tools/maps/mise.toml "$1/"; printf 'version: "3"\ntasks:\n  lock:\n    cmds:\n      - "true"\n  lock:check:\n    cmds:\n      - "true"\n' >"$1/Taskfile.yml"; git add "$1"; }
root() { sed -i "s|^  \"monados\",|  \"monados\",\n  \"$1\",|" mise.toml; }
include() { sed -i "s|^includes:|includes:\n  $2:\n    internal: true\n    taskfile: ./$1/Taskfile.yml|" Taskfile.yml; }
call() { sed -i "s|^      - task: maps:$2\$|      - task: maps:$2\n      - task: $1:$2|" Taskfile.yml; }
relock() { jqi "$T.commands |= (. + [\"env MISE_SAFE=1 mise -C $1 lock --bump\"] | (.[0:1] + (.[1:]|sort_by(split(\" -C \")[1]|split(\" \")[0]))))"; }
run "today" 0
tools/maps/scripts/docs --commitlint "$PWD/tools/commits/scripts/lint"; echo "    lines of CONTRIBUTING.md changed: $(git diff CONTRIBUTING.md | wc -l)"
new armorer; run "armorer, in no list" 65 'does not list armorer'; root armorer; run "+ config_roots" 65 'no include of Taskfile.yml'; include armorer armorer; run "+ include" 65 'calls armorer:lock:'; call armorer lock; run "+ lock" 65 'calls armorer:lock:check'; call armorer lock:check; run "+ lock:check" 65 'after an update of armorer/mise.toml'
jqi "$RULE.matchFileNames += [\"armorer/mise.toml\"]"; run "+ matchFileNames" 65 'does not commit armorer/mise.lock'; jqi "$T.fileFilters += [\"armorer/mise.lock\"]"; run "+ fileFilters" 65 'do not relock the root and every module'; relock armorer; run "+ command" 65 'may not run env MISE_SAFE=1 mise -C armorer lock'; sed -i 's/(\\\\\.|monados|/(\\\\.|armorer|monados|/' $W; run "+ allowed" 0; reset
new "tools/café"; root "tools/café"; include "tools/café" cafe; call cafe lock; call cafe lock:check; relock "tools/café"; run "8 an accent, every list but the pattern of the workflow" 65 'may not run env MISE_SAFE=1 mise -C tools/café'; sed -i 's/tools\/\[a-z\]\[a-z0-9-\]\*/tools\/[a-zé][a-zé0-9-]*/' $W; run "8 an accent, whole" 0; reset
new "tools/a b"; root "tools/a b"; include "tools/a b" ab; run "a space, not called" 65 'calls ab:lock:'; reset
sed -i 's#tools/\*/.mise/locks/\*\*#tools/*/.mise/locks/*#' $R; run "1 one star" 65 'does not commit tools/checks/.mise/locks'; reset
jqi "$T.fileFilters -= [\"tools/*/.mise/locks/**\"]"; run "1 no filter of .mise/locks" 65 'does not commit tools/checks/.mise/locks'; reset
sed -i '/install --locked uv/d' $R; run "2 uv not installed" 65 'do not relock the root'; reset
py "p='$W'; s=open(p).read(); a='\"^env MISE_SAFE=1 mise -C tools/checks install --locked uv\$\", '; assert a in s; open(p,'w').write(s.replace(a,''))"; run "2 uv not allowed" 65 'may not run env MISE_SAFE=1 mise -C tools/checks install'; reset
jqi "del($T.installTools)"; run "2 no installTools" 65 'must have commands, executionMode'; reset
jqi "$T.commands |= [.[0],.[1],.[3],.[2],.[4],.[5],.[6]]"; run "2 uv after the lock" 65 'do not relock the root'; reset
sed -i '/task: maps:lock:check/d' Taskfile.yml; run "3 maps:lock:check not called" 65 'calls maps:lock:check'; reset
sed -i '/task: monad-yamlfmt:lint$/d' Taskfile.yml; run "3 monad-yamlfmt:lint not called" 65 'calls monad-yamlfmt:lint'; reset
sed -i '/task: monad-yamlfmt:test$/d' Taskfile.yml; run "3 monad-yamlfmt:test not called" 65 'calls monad-yamlfmt:test'; reset
sed -i '/task: commits:lint$/d' Taskfile.yml; run "3 commits:lint not called by lint:commits" 65 'calls commits:lint: call it from one'; reset
jqi "$RULE.matchFileNames += [\"!tools/maps/mise.toml\"]"; run "4 an exclusion" 65 'leaves out files with a !'; reset
jqi "$T.commands += [\"env MISE_SAFE=1 mise -C tools/gone lock --bump\"]"; run "5 a removed module" 65 'do not relock the root'; reset
sed -i '/"description": "Relock the root/d' $R; run "6 no description" 65 'must have description'; reset
py "s=open('Taskfile.yml').read(); a='  maps:\n    internal: true\n    taskfile: ./tools/maps/Taskfile.yml\n'; assert a in s; open('Taskfile.yml','w').write(s.replace(a,'  maps: ./tools/maps/Taskfile.yml\n'))"; run "6 the short include" 65 'no include of Taskfile.yml has taskfile'; reset
jqi "$RULE.matchManagers = [\"mise\"]"; run "another matcher" 65 'must have description'; reset
sed -i '/mise -C tools\/maps lock --bump/d' $R; run "a command of today deleted" 65 'do not relock the root'; reset
jqi "del($RULE)"; run "no rule" 65 '0 rules'; reset
jqi '.packageRules += [{"matchFileNames":["x"],"postUpgradeTasks":{"commands":["true"]}}]'; run "two rules" 65 '2 rules'; reset
jqi "$RULE.matchFileNames -= [\"mise.toml\"]"; run "the root out of matchFileNames" 65 'after an update of mise.toml'; reset
jqi "$RULE.matchFileNames += [\"tools/maps/mise.toml\"]"; run "a file two patterns match" 0; reset
sed -i 's/RENOVATE_ALLOWED_COMMANDS/RENOVATE_OTHER/' $W; run "no RENOVATE_ALLOWED_COMMANDS" 65 'may not run'; reset
git rm -rq tools/monad-yamlfmt; /usr/bin/python3 /tmp/maps-relock-src/m4.py; run "M4 a module removed, but in config_roots" 65 'where git tracks no mise.toml'; reset
jqi "$T.fileFilters -= [\"tools/*/mise.lock\"]"; run "M3 no filter of mise.lock" 65 'does not commit tools/checks/mise.lock'; reset
jqi "$T.workingDirTemplate = \"{{{packageFileDir}}}\""; run "M5 another folder for the commands" 65 'must have commands, executionMode'; reset
/usr/bin/python3 /tmp/maps-relock-src/survivors2.py; run "M6 the commands allowed in another step" 65 'may not run'; reset
git rm -q --cached mise.toml; run "the root mise.toml not tracked" 65 'at the root'; git reset -q --hard
git rm -q tools/maps/templates/relock.tmpl; sed -i '/relock/d' tools/maps/templates/contributing.tmpl tools/maps/config/gomplate.yml; jqi "del($RULE)"; run "9 the note of README.md, followed" 0; reset
mv .git .nogit; run "no git repository" 69 'git cannot list'; mv .nogit .git
echo "$want of $got as wanted"
```

`m4.py`:

```python
import re
s=open('Taskfile.yml').read()
a="  monad-yamlfmt:\n    internal: true\n    taskfile: ./tools/monad-yamlfmt/Taskfile.yml\n"; assert s.count(a)==1
s=s.replace(a,''); s=re.sub(r'      - task: monad-yamlfmt:\S+\n','',s); open('Taskfile.yml','w').write(s)
```

`survivors2.py`:

```python
import sys
p='.github/workflows/renovate.yml'; s=open(p).read()
i=s.index('          RENOVATE_ALLOWED_COMMANDS: >-'); j=s.index('          RENOVATE_BINARY_SOURCE')
v=s[i:j]; s=s[:i]+s[j:]
a='      - id: mise\n'; assert s.count(a)==1
open(p,'w').write(s.replace(a,'      - env:\n'+v+'        id: mise\n'))
```
