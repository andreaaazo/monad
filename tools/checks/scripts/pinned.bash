# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

readonly -a NIX_FLAGS=(--extra-experimental-features 'nix-command flakes' --flake-registry '')

readonly TRIES=3

PINNED_BY=$(cd -P -- "${BASH_SOURCE[0]%/*}/.." && pwd)/flake.lock
readonly PINNED_BY

pinned=''

cannot_fetch() {
  printf '%s: error: %s\n' "${0##*/}" "${2}" >&2
  exit "${1}"
}

use_pinned() {
  local -r package=${1}
  local -r flake=${2}

  [[ -f ${PINNED_BY} && -r ${PINNED_BY} ]] \
    || cannot_fetch 78 "readable lock file not found: ${PINNED_BY}"

  local nix
  nix=$(type -P nix) \
    || cannot_fetch 69 'nix executable not found in PATH; see https://nixos.org/download'

  local try
  for ((try = 1; try <= TRIES; try++)); do
    # shellcheck disable=SC2034 # The scripts that source this file read it.
    pinned=$("${nix}" "${NIX_FLAGS[@]}" build --max-jobs 0 --no-link --no-warn-dirty \
      --print-out-paths --inputs-from "${flake}" "nixpkgs#${package}") && return
    printf '%s: try %d of %d: nix did not fetch %s\n' \
      "${0##*/}" "${try}" "${TRIES}" "${package}" >&2
  done

  cannot_fetch 69 "nix cannot fetch the ${package%^*} pinned by: ${PINNED_BY}"
}
