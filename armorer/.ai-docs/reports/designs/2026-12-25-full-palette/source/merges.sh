#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# merges.sh REPO SCRATCH: lays the increments on origin/main in clones of REPO under SCRATCH, then
# merges each other work over both, and prints the conflicts, the tests that fail and the generated
# files out of line. In CHANGELOG.md it keeps both sides and drops the old entry on the primitives.
# GO_BIN and CHROME_BIN are those of env.sh, beside this file; JOBS is how many run at once, 2 at first.
set -euo pipefail

here=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
repo=${1} scratch=${2}
made=armorer/tokens/generated/chromatic.tokens.json
commit=(git -c user.name=trial -c user.email=trial@invalid -c commit.gpgsign=false commit -q)

lay() {
  local folder=${scratch}/${1} name
  shift
  git clone -q --no-checkout "${repo}" "${folder}"
  cd -- "${folder}"
  git fetch -q origin refs/remotes/origin/main
  git checkout -q --detach FETCH_HEAD
  for name in "$@"; do
    git apply --index "${here}/increments/${name}.diff"
  done
  if [[ -e armorer/tokens/rules/chromatic.json ]]; then
    (cd armorer && "${here}/env.sh" go run ./cmd/generate tokens generated/chromatic.tokens.json) >"${folder}.made"
    mv -- "${folder}.made" "${made}"
    git add -- "${made}"
  fi
  "${commit[@]}" -m trial
}

join() {
  local branch=${1} commit_of hurt
  commit_of=$(git rev-parse --short "origin/${branch}")
  if git -c user.name=trial -c user.email=trial@invalid -c commit.gpgsign=false merge -q --no-edit "origin/${branch}" &>/dev/null; then
    echo "${branch} ${commit_of}: no conflict"
    return
  fi
  hurt=$(git diff --name-only --diff-filter=U)
  echo "${branch} ${commit_of}: conflict in ${hurt//$'\n'/, }"
  sed -i '/^<<<<<<< /d; /^=======$/d; /^>>>>>>> /d' armorer/CHANGELOG.md
  sed -i '/^- The primitives under the roles, which no product reads: the brand colours, the chromatic$/,/^\(- \|$\)/{/^- The primitives under/d; /^  /d}' armorer/CHANGELOG.md
  git add -A
  "${commit[@]}" -m trial
}

try() {
  local file folder=${PWD}
  cd armorer
  "${here}/env.sh" go vet ./...
  if "${here}/env.sh" go test ./... >"${folder}.said" 2>&1; then
    echo "all tests pass"
  else
    grep -v -e '^ok' -e 'no test files' "${folder}.said" | cut -c1-200
  fi
  for file in tokens/generated/*.json tokens/generated/*.css; do
    "${here}/env.sh" go run ./cmd/generate tokens "generated/${file##*/}" >"${folder}.made"
    cmp -s "${folder}.made" "${file}" || echo "out of line: ${file}"
  done
}

work() {
  local name=${1} branch
  shift
  echo "== ${name}"
  if [[ ${name} == first ]]; then
    lay "${name}" 1-rule
  else
    lay "${name}" 1-rule 2-families
  fi
  for branch in "$@"; do
    join "${branch}"
  done
  try
}

main=$(git -C "${repo}" rev-parse --short refs/remotes/origin/main)
echo "main ${main}"
works=("first" "both" "type worktree-type-tokens" "result worktree-result-contract" "rest worktree-render-command worktree-person-and-machine-4")
started=0
for entry in "${works[@]}"; do
  read -r -a words <<<"${entry}"
  (work "${words[@]}") >"${scratch}/${words[0]}.txt" 2>&1 &
  ((++started < ${JOBS:-2})) || wait -n || true
done
wait
for entry in "${works[@]}"; do cat -- "${scratch}/${entry%% *}.txt"; done
