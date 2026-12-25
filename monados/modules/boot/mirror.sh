# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

# shellcheck shell=bash # writeShellApplication runs it with bash, with no shebang of its own.
# shellcheck disable=SC2154 # The MONAD_ variables come from runtimeEnv of mirror.nix.

set -o errtrace -o noglob
shopt -s inherit_errexit
unset CDPATH

readonly EX_USAGE=64
readonly EX_SOFTWARE=70
readonly PROGRAM_NAME=monad-boot-mirror

on_error() {
  local -r status=${1}
  local -r line=${2}
  local -r command=${3}
  printf '%s: error: line %d: command exited with status %d: %s\n' \
    "${PROGRAM_NAME}" "${line}" "${status}" "${command}" >&2
  exit "${EX_SOFTWARE}"
}

trap 'on_error "$?" "${LINENO}" "${BASH_COMMAND}"' ERR

usage() {
  cat <<EOF
Usage: ${PROGRAM_NAME} [-h | --help] [--roots DIR] VERSION

Write VERSION, the store path of a system, as the newest one on the EFI system
partition of every disk, one at a time, each by a seal of its own:
  ${MONAD_ESPS[*]}
Each takes the same serial. One that is not mounted, or fails, is named and left
out, and its entry "monadOS <n>" leaves the firmware, so that no start begins from
an old disk. Each version a partition holds is a root of the store.

Options:
  -h, --help   Show this help and exit.
  --roots DIR  Where the roots are; default: ${roots}.

Exit status: 0 when at least one partition holds VERSION, 64 for a wrong
argument, 70 when none does or a program it runs fails.
EOF
}

die() {
  local -r status=${1}
  shift
  printf '%s: error: %s\n' "${PROGRAM_NAME}" "$*" >&2
  exit "${status}"
}

roots=/nix/var/nix/gcroots/monad-boot
version=

while (($# > 0)); do
  case ${1} in
    -h | --help)
      usage
      exit 0
      ;;
    --roots)
      (($# >= 2)) || die "${EX_USAGE}" "--roots needs a directory"
      roots=${2}
      shift 2
      ;;
    /*)
      [[ -z ${version} ]] || die "${EX_USAGE}" "one VERSION at a time"
      version=${1}
      shift
      ;;
    *)
      usage >&2
      die "${EX_USAGE}" "unknown argument: ${1}"
      ;;
  esac
done
[[ -n ${version} ]] || die "${EX_USAGE}" "VERSION is missing"
readonly roots version

work=$(mktemp --directory)
readonly work
trap 'rm --recursive --force -- "${work}"' EXIT

next_serial() {
  local n serial toplevel highest=0 newest=
  for n in "${!MONAD_ESPS[@]}"; do
    "${MONAD_SEAL}" --esp "${MONAD_ESPS[n]}" --slots >"${work}/slots"
    while read -r _ serial toplevel; do
      if ((serial > highest)); then
        highest=${serial}
        newest=${toplevel}
      elif ((serial == highest)) && [[ ${toplevel} != "${newest}" ]]; then
        newest=
      fi
    done <"${work}/slots"
  done
  if [[ ${newest} == "${version}" ]]; then
    printf '%s' "${highest}"
  else
    printf '%s' "$((highest + 1))"
  fi
}

write() {
  local -r n=${1} serial=${2}
  findmnt --mountpoint "${MONAD_ESPS[n]}" >/dev/null \
    && "${MONAD_SEAL}" --esp "${MONAD_ESPS[n]}" --serial "${serial}" --label "monadOS ${n}" \
      --bootspec "${version}/boot.json"
}

root() {
  local -r n=${1}
  local slot toplevel
  "${MONAD_SEAL}" --esp "${MONAD_ESPS[n]}" --slots >"${work}/slots"
  while read -r slot _ toplevel; do
    ln --symbolic --force --no-dereference -- "${toplevel}" "${roots}/${n}-${slot}"
  done <"${work}/slots"
}

forget_entries() {
  local line
  efibootmgr >"${work}/entries"
  while IFS= read -r line; do
    if [[ ${line} =~ ^Boot([0-9A-F]{4})[*\ ]\ monadOS\ ([0-9]+)([[:space:]]|$) ]] \
      && [[ -z ${written[BASH_REMATCH[2]]:-} ]]; then
      efibootmgr --bootnum "${BASH_REMATCH[1]}" --delete-bootnum >/dev/null
    fi
  done <"${work}/entries"
}

forget_roots() {
  local file name
  find "${roots}" -mindepth 1 -maxdepth 1 >"${work}/roots"
  while IFS= read -r file; do
    name=${file##*/}
    [[ -n ${MONAD_ESPS[${name%-*}]:-} ]] || rm --force -- "${file}"
  done <"${work}/roots"
}

serial=$(next_serial)
written=()
for n in "${!MONAD_ESPS[@]}"; do
  if write "${n}" "${serial}"; then
    written[n]=true
  else
    printf '%s: warning: disk %d is left out: %s, for %s, is missing or failed. Once it is mounted there again, the next switch writes it.\n' \
      "${PROGRAM_NAME}" "${n}" "${MONAD_DEVICES[n]}" "${MONAD_ESPS[n]}" >&2
  fi
done
((${#written[@]} > 0)) || die "${EX_SOFTWARE}" "no disk took ${version}: the server starts what it started before"

mkdir --parents -- "${roots}"
for n in "${!written[@]}"; do
  root "${n}"
done
forget_roots
forget_entries
