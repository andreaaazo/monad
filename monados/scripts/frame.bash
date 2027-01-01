# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

if ((BASH_VERSINFO[0] < 4 || (BASH_VERSINFO[0] == 4 && BASH_VERSINFO[1] < 4))); then
  printf '%s: error: Bash >= 4.4 required, found %s\n' \
    "${0##*/}" "${BASH_VERSION}" >&2
  exit 69
fi

if [[ ${BASH_SOURCE[1]} != "${0}" ]]; then
  printf '%s: error: this script must be executed as a file\n' \
    "${BASH_SOURCE[1]##*/}" >&2
  exit 69
fi

set -o errexit -o errtrace -o nounset -o pipefail -o noglob
shopt -s inherit_errexit

unset CDPATH

# shellcheck disable=SC2034 # The scripts that source this file read them.
readonly EX_USAGE=64 EX_DATAERR=65 EX_NOINPUT=66 EX_UNAVAILABLE=69 \
  EX_SOFTWARE=70 EX_CANTCREAT=73 EX_CONFIG=78

readonly PROGRAM_NAME=${0##*/}

work_dir=''

on_error() {
  local -r status=${1}
  local -r place=${2}
  local -r command=${3}

  printf '%s: error: %s: command exited with status %d: %s\n' \
    "${PROGRAM_NAME}" "${place}" "${status}" "${command}" >&2
  exit "${EX_SOFTWARE}"
}

trap 'on_error "$?" "${BASH_SOURCE[0]}:${LINENO}" "${BASH_COMMAND}"' ERR

MODULE_DIR=$(cd -P -- "${BASH_SOURCE[0]%/*}/.." && pwd)
# shellcheck disable=SC2034 # The scripts that source this file read it.
readonly MODULE_DIR

die() {
  local -r status=${1}
  local -r message=${2}

  printf '%s: error: %s\n' "${PROGRAM_NAME}" "${message}" >&2
  exit "${status}"
}

usage_error() {
  printf '%s: error: %s\n\n' "${PROGRAM_NAME}" "${1}" >&2
  usage >&2
  exit "${EX_USAGE}"
}

need_kvm() {
  [[ -r /dev/kvm && -w /dev/kvm ]] \
    || die "${EX_UNAVAILABLE}" '/dev/kvm is not readable and writable: KVM is off, or this user may not use it'
}

use_work_dir() {
  trap '[[ -z ${work_dir} ]] || rm -rf -- "${work_dir:?}"' EXIT
  trap 'exit 129' HUP
  trap 'exit 130' INT
  trap 'exit 143' TERM
  work_dir=$(mktemp --directory) \
    || die "${EX_CANTCREAT}" 'cannot create a temporary directory'
  readonly work_dir
}

take_no_argument() {
  (($# > 0)) || return 0
  case ${1} in
    -h | --help)
      usage
      exit 0
      ;;

    -*)
      usage_error "unknown option: ${1}"
      ;;

    *)
      usage_error "unexpected argument: ${1}"
      ;;
  esac
}
