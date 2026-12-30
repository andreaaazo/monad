# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

# shellcheck disable=SC2154 # The frame, sourced before, sets what is not set here.
readonly EX_CANTCREAT=73

work_dir=''

cleanup() {
  [[ -z ${work_dir} ]] || rm -rf -- "${work_dir}"
}

trap cleanup EXIT

selects() {
  case ${1} in
    .mise/locks/* | */.mise/locks/*) return 1 ;;
    *.toml) ;;
    *) return 1 ;;
  esac
}

enter_work_dir() {
  use_config toml/tombi.toml
  use_tool tombi
  find_files 'TOML files'
  files=("${files[@]/#/"${PWD}"/}")

  work_dir=$(mktemp -d) \
    || die "${EX_CANTCREAT}" 'cannot create a temporary directory'
  ln -s -- "${config}" "${work_dir}/tombi.toml"

  local schema installed
  for schema in mise-schema ruff-schema; do
    installed=$("${mise_bin}" -C "${CHECKS_DIR}" where "http:${schema}") \
      || die "${EX_UNAVAILABLE}" "http:${schema} is not pinned or not installed, run task bootstrap: ${CHECKS_DIR}"
    ln -s -- "${installed}" "${work_dir}/${schema}"
  done

  cd -- "${work_dir}"
}
