# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

# shellcheck shell=bash # writeShellApplication runs it with bash, with no shebang of its own.
# shellcheck disable=SC2154 # The MONAD_ variables come from runtimeEnv of check.nix.

set -o errtrace -o noglob
shopt -s inherit_errexit
unset CDPATH

readonly EX_ANOTHER=1
readonly EX_FAILED=255
readonly PROGRAM_NAME=monad-secrets-key

on_error() {
  local -r status=${1}
  local -r line=${2}
  local -r command=${3}
  printf '%s: error: line %d: command exited with status %d: %s\n' \
    "${PROGRAM_NAME}" "${line}" "${status}" "${command}" >&2
  exit "${EX_FAILED}"
}

trap 'on_error "$?" "${LINENO}" "${BASH_COMMAND}"' ERR

usage() {
  cat <<EOF
Usage: ${PROGRAM_NAME} [-h | --help] [--switch] [--key FILE]

Compare the age key of this machine with the one its release declares, for the
unit that installs the secrets: each message starts with its level, for the
journal.

Options:
  -h, --help  Show this help and exit.
  --switch    Before a switch: messages for a person, and 0 for another key.
  --key FILE  The key; default: ${MONAD_KEY}.

Exit status: 0 for the declared key, 1 for another one, which skips the unit,
255 when the key is missing or damaged, or for any other failure.
EOF
}

switch=false
key=${MONAD_KEY}

say() {
  local prefix="<${1}>"
  if [[ ${switch} == true ]]; then
    prefix=
  fi
  printf '%s%s: %s\n' "${prefix}" "${PROGRAM_NAME}" "${2}" >&2
}

while (($# > 0)); do
  case ${1} in
    -h | --help)
      usage
      exit 0
      ;;
    --switch)
      switch=true
      shift
      ;;
    --key)
      if (($# < 2)); then
        say 3 'error: --key needs a file'
        exit "${EX_FAILED}"
      fi
      key=${2}
      shift 2
      ;;
    *)
      say 3 "error: unknown argument: ${1}"
      exit "${EX_FAILED}"
      ;;
  esac
done
readonly switch key
readonly key_dir=${key%/*}

readonly enroll="send what ${MONAD_AGE_KEYGEN} -y ${key@Q} prints as the key.pub of this host, in a pull request, and on its branch, on the PC of the owner, run task secrets:sync -- COPY, with a copy of the key of the owner"

if ! found=$(age-keygen -y "${key}"); then
  say 3 "error: the key of this machine, ${key}, is missing or damaged. No reinstall is needed. As root, move it away if it is there, and make a new one: mkdir --parents --mode=0700 ${key_dir@Q} && ${MONAD_AGE_KEYGEN} -pq --output ${key@Q} && chmod 0400 ${key@Q}. Then ${enroll}."
  exit "${EX_FAILED}"
fi

if [[ ${found} != "${MONAD_DECLARED}" ]]; then
  say 4 "warning: the key of this machine is not the one this release declares, so its secrets wait: ${enroll}. The release that declares it reads them again."
  if [[ ${switch} == false ]]; then
    exit "${EX_ANOTHER}"
  fi
fi
