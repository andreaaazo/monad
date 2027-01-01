# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

since=origin/main
base=''

parse_since() {
  while (($# > 0)); do
    case ${1} in
      -h | --help)
        usage
        exit 0
        ;;

      --since)
        (($# > 1)) || usage_error 'missing value for: --since'
        since=${2}
        shift 2
        ;;

      *)
        usage_error "unexpected argument: ${1}"
        ;;
    esac
  done

  [[ -n ${since} ]] || usage_error 'empty value for: --since'
  readonly since
}

find_base() {
  local -r git_bin=${1}

  local commit
  commit=$("${git_bin}" -C "${MODULE_DIR}" rev-parse --verify --quiet --end-of-options "${since}^{commit}") \
    || die "${EX_UNAVAILABLE}" "no such commit here: ${since}"
  readonly commit

  base=$("${git_bin}" -C "${MODULE_DIR}" merge-base "${commit}" HEAD) \
    || die "${EX_UNAVAILABLE}" "this work and ${since} have no commit in common here"
  # shellcheck disable=SC2034 # The scripts that source this file read it.
  readonly base
}
