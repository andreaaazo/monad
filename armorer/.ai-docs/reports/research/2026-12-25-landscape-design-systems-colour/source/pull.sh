#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

set -euo pipefail

list=$(realpath "${1}")
target=${2}
mkdir -p "${target}/pkg" "${target}/shadcn"

pull() {
  local dir=${1} name=${2} version=${3} meta url wanted got
  meta=$(curl -sf "https://registry.npmjs.org/${name/\//%2f}/${version}")
  url=$(jq -r .dist.tarball <<<"${meta}")
  wanted=$(jq -r .dist.integrity <<<"${meta}")
  mkdir "${target}/pkg/${dir}"
  curl -sf -o "${target}/pkg/${dir}.tgz" "${url}"
  got="sha512-$(openssl dgst -sha512 -binary "${target}/pkg/${dir}.tgz" | base64 -w0)"
  if [[ ${got} != "${wanted}" ]]; then
    echo "${name} ${version}: wrong SHA-512" >&2
    return 1
  fi
  tar -xzf "${target}/pkg/${dir}.tgz" -C "${target}/pkg/${dir}" --strip-components=1
  echo "${name} ${version}"
}

pids=()
while read -r dir name version; do
  pull "${dir}" "${name}" "${version}" &
  pids+=("$!")
done <"${list}"
for pid in "${pids[@]}"; do
  wait "${pid}"
done

commit=3f0c4acdb926c227e3d39f500802815f8de261c3
for file in themes base-colors; do
  path=$(gh api "repos/shadcn-ui/ui/git/trees/${commit}?recursive=1" --jq ".tree[].path" | grep -E "registry/${file}\.ts$" | head -1)
  gh api "repos/shadcn-ui/ui/contents/${path}?ref=${commit}" -H "Accept: application/vnd.github.raw" >"${target}/shadcn/${file}.ts"
done
