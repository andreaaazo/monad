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

readonly EX_USAGE=64
readonly EX_NOINPUT=66
readonly EX_UNAVAILABLE=69
readonly EX_SOFTWARE=70
readonly EX_CONFIG=78

readonly PROGRAM_NAME=${0##*/}

check_only=false
target_dir=''
config=''
tool=''
files=()
mise_bin=''
git_bin=''

on_error() {
  local -r status=${1}
  local -r place=${2}
  local -r command=${3}

  printf '%s: error: %s: command exited with status %d: %s\n' \
    "${PROGRAM_NAME}" "${place}" "${status}" "${command}" >&2
  exit "${EX_SOFTWARE}"
}

trap 'on_error "$?" "${BASH_SOURCE[0]}:${LINENO}" "${BASH_COMMAND}"' ERR

CHECKS_DIR=$(cd -P -- "${BASH_SOURCE[0]%/*}/.." && pwd)
readonly CHECKS_DIR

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

parse_arguments() {
  local -a operands=()

  while (($# > 0)); do
    case ${1} in
      -h | --help)
        usage
        exit 0
        ;;

      --check)
        [[ ${PROGRAM_NAME} == @(fmt|lock) ]] || usage_error "unknown option: ${1}"
        check_only=true
        shift
        ;;

      --)
        shift
        operands+=("$@")
        break
        ;;

      -*)
        usage_error "unknown option: ${1}"
        ;;

      *)
        operands+=("${1}")
        shift
        ;;
    esac
  done

  ((${#operands[@]} > 0)) || usage_error 'missing required argument: DIRECTORY'
  ((${#operands[@]} == 1)) || usage_error "unexpected argument: ${operands[1]}"

  target_dir=${operands[0]}
  # shellcheck disable=SC2034 # The scripts that source this file read it.
  readonly check_only target_dir

  [[ -d ${target_dir} && -r ${target_dir} && -x ${target_dir} ]] \
    || die "${EX_NOINPUT}" "readable directory not found: ${target_dir}"
}

starts_with() {
  local -r program=${1}
  local first_line=''
  [[ -r ${2} ]] || return 2
  IFS= read -r -n 256 first_line <"${2}" || true
  [[ ${first_line} =~ ^#!.*[/[:space:]]${program}([[:space:]]|$) ]]
}

use_config() {
  config=${CHECKS_DIR}/config/${1}
  [[ -f ${config} && -r ${config} ]] \
    || die "${EX_CONFIG}" "readable configuration not found: ${config}"
}

use_tool() {
  mise_bin=$(type -P mise) \
    || die "${EX_UNAVAILABLE}" 'mise executable not found in PATH'

  # shellcheck disable=SC2034 # The scripts that source this file read it.
  tool=$("${mise_bin}" -C "${CHECKS_DIR}" which "${1}") \
    || die "${EX_UNAVAILABLE}" "${1} is not pinned or not installed for: ${CHECKS_DIR}"
}

list_files() {
  local -r folder=${1}
  local path status

  GIT_ATTR_NOSYSTEM=1 GIT_LITERAL_PATHSPECS=0 "${git_bin}" -c core.attributesFile=/dev/null \
    ls-files -z --cached --others --exclude-standard \
    -- ":(literal)${folder}" ':(top,exclude,attr:-check)' \
    | LC_ALL=C sort -z -u \
    | while IFS= read -r -d '' path; do
      [[ -f ${path} && ! -L ${path} ]] || continue
      status=0
      selects "${path}" || status=$?
      ((status <= 1)) || die "${EX_SOFTWARE}" "cannot tell whether to read: ${path}"
      ((status == 1)) || printf '%s\0' "${path}"
    done
}

find_files() {
  local -r kind=${1}
  local -r folder=${2:-${target_dir}}

  git_bin=$(type -P git) \
    || die "${EX_UNAVAILABLE}" 'git executable not found in PATH'

  local inside_work_tree
  inside_work_tree=$("${git_bin}" rev-parse --is-inside-work-tree) \
    || inside_work_tree=false
  [[ ${inside_work_tree} == true ]] \
    || die "${EX_USAGE}" "not inside a usable Git work tree: ${PWD}"

  # shellcheck disable=SC2312 # The pipeline's status is checked by `wait "$!"`.
  mapfile -d '' -t files < <(list_files "${folder}")
  wait "$!" || die "${EX_SOFTWARE}" "cannot list the files of: ${target_dir}"

  if ((${#files[@]} == 0)); then
    printf '%s: no %s found in %s\n' "${PROGRAM_NAME}" "${kind}" "${target_dir}" >&2
    exit 0
  fi
}
