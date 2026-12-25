#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
# Merges the increment with the draft of the type and with that of the motion, as git does with two branches, and runs the tests.
# merge.sh <scratch copy, its first commit tagged base> <increment.diff> <source/ of the type> <source/ of the motion>
set -euo pipefail
cd "$1"
readonly INCREMENT=$2 TYPE=$3 MOTION=$4
readonly -a FILES=(neutral.tokens.json armorer.css armorer.views.json)

mine() { git -c user.name=t -c user.email=t@t -c commit.gpgsign=false "$@"; }
start() {
  git checkout -q -f -B "$1" base
  git clean -fdq
}
write() {
  local file
  for file in "${FILES[@]}"; do
    (cd armorer && go run ./cmd/generate tokens "generated/${file}" >../written && cat ../written >"tokens/generated/${file}")
  done
  rm written
}

start mine
git apply --unidiff-zero "${INCREMENT}"
mine commit -qam mine
start type
git apply "${TYPE}/narrow.diff"
git apply "${TYPE}/type.diff"
write
git add -A
mine commit -qm type
start motion
git apply --directory=armorer "${MOTION}/motion-tokens.diff"
write
git add -A
mine commit -qm motion

echo "# the line of the changelog put last, then the draft of the type"
git checkout -q -f --detach mine
/usr/bin/python3 - <<'PYTHON'
import pathlib

path = pathlib.Path("armorer/CHANGELOG.md")
text = path.read_text()
start = text.index("- `color.action.destructive.pressed` says how")
end = text.index("- `color.border.structure` is no longer")
path.write_text(text[:start] + text[end:] + text[start:end])
PYTHON
git apply "${TYPE}/narrow.diff" 2>&1 | sed 's/^/  /' || true

for other in type motion; do
  echo "# the increment merged with the ${other}"
  git checkout -q -f --detach mine
  mine merge -q --no-edit "${other}" >/dev/null
  git diff --stat "${other}" HEAD | tail -1
  write
  changed=$(git status --short)
  echo "  generated files that change: ${changed:-none}"
  (cd armorer && go test -count=1 ./... || true) | sed -E 's/[[:space:]][0-9.]+s$//; s/^/  /'
  git checkout -q -f -- .
done
git checkout -q -f --detach base
