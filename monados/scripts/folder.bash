# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

check_folder() {
  if [[ ! -f flake.nix || -e contracts/host ]]; then
    die 66 "not the folder of your machines, with a flake.nix that calls monad: ${PWD}"
  fi

  local found status=0
  found=$(grep --recursive --files-with-matches --extended-regexp \
    '^(age-encryption\.org/v1|-----BEGIN AGE ENCRYPTED FILE-----|PuTTY-User-Key-File-)|AGE-SECRET-KEY-(PQ-)?1|-----BEGIN [A-Z ]*PRIVATE KEY( BLOCK)?-----' .) \
    || status=$?

  ((status <= 1)) || die 66 "grep cannot read every file of: ${PWD}"
  [[ -z ${found} ]] || die 65 "a key is in this folder, which Nix already copied where every user of this PC reads:
${found}
Move it out, and replace one that no passphrase guards."
}

settle() {
  local -r file=${1}
  local -r place=${2}
  local -r programs=${3}

  "${programs}/sync" --file-system -- "${file}" \
    || die 73 "it did not reach ${place}: ${file}"
  "${programs}/dd" if="${file}" iflag=nocache count=0 status=none \
    || die 73 "it cannot be read back from ${place}: ${file}"
}
