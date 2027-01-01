<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The thirty runs

How to count the runs after which monadOS leaves the slices to CI (the user decided, ADR
0188). A part of `claude_docs/topics/ci.md`; it goes with the count.

## The count

- From the root of the repo, this prints each run that ended in both, the newest last, with
  the slices red in monadOS alone, at any attempt:

```bash
set -euo pipefail
shopt -s inherit_errexit
runs() {
  local status
  for status in success failure; do
    gh run list --workflow "$1" --branch main --event push --status "${status}" --limit 1000 \
      --created '>2026-12-30T06:30:35Z' --json createdAt,databaseId,headSha \
      --jq '.[] | "\(.headSha) \(.databaseId) \(.createdAt)"'
  done | sort
}
slices() {
  gh api --paginate "repos/{owner}/{repo}/actions/runs/$1/jobs?per_page=100&filter=all" \
    --jq '.jobs[] | select(.name | startswith("VM (slices) (")) | "\(.conclusion) \(.name | sub("(true|false), "; ""))"'
}
red() { sed -n '/^\(success\|skipped\) /!s/^[^ ]* //p' <<<"$1" | sort -u; }
monados=$(runs monados.yml) ci=$(runs ci.yml)
join <(echo "${monados}") <(echo "${ci}") | sort -k 3 | while read -r commit monados at ci _; do
  in_monados=$(slices "${monados}") in_ci=$(slices "${ci}")
  echo "${at} ${commit}: $(grep -c . <<<"${in_monados}") slices, red alone: $(comm -23 <(red "${in_monados}") <(red "${in_ci}") | paste -sd,)"
done
```

- Run it with `bash`, as a file: it takes 37 s for 8 runs. An exit other than 0 is no
  count: GitHub refused an answer.
- A run counts with nothing after "red alone" and as many slices as the others, 40 on
  2026-12-31: fewer means that its list failed.
- One slice red alone starts the count again, from the run after it.

## So far

| Read on | Equal runs in a row |
| --- | --- |
| 2026-12-31 | 8 |
| 2027-01-01 | 2, after 31 runs: a slice was red alone in three |
