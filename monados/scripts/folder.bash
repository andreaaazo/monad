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

find_disks() {
  local -r place=${1}
  local found kind path known=''

  found=$(findmnt --noheadings --nofsroot --output SOURCE,FSTYPE --target "${place}") \
    || die 69 "findmnt, of util-linux, does not tell the disk of: ${place}"
  read -r source kind <<<"${found##*$'\n'}"
  [[ -n ${kind} ]] || die 69 "findmnt, of util-linux, does not tell what holds: ${place}"

  disks=()
  if [[ ${source} == /dev/* ]]; then
    local -a parts
    IFS=: read -ra parts <<<"${source}"
    found=$(lsblk --noheadings --inverse --list --output PATH,TYPE "${parts[@]}") \
      || die 69 "lsblk, of util-linux, does not tell which disk holds: ${source}"
    while read -r path kind; do
      [[ ${kind} == disk && ${path} != /dev/nbd+([0-9]) ]] || continue
      known=${path}
      [[ ${path} == /dev/?(z)ram+([0-9]) ]] || disks+=("${path}")
    done <<<"${found}"
    [[ -n ${known} ]] || die 69 "no disk is below ${source}, which holds ${place}: a file mounted as one is on a disk that it does not tell"
  elif [[ ${kind} == zfs ]]; then
    disks=("${source%%/*}")
  elif [[ ${kind} == @(cifs|fuse.sshfs|nfs|nfs4|smb3) ]]; then
    found=${source#//}
    found=${found%%/*}
    found=${found#*@}
    found=${found%:*}
    disks=("${found,,}")
  elif [[ ${kind} != @(devtmpfs|overlay|ramfs|tmpfs) ]]; then
    die 69 "nothing tells which disk holds ${place}: it is on ${source}, a file system of type ${kind}"
  fi
}

find_shared() {
  local -r place=${1}
  shift

  shared=''
  find_disks "${place}"
  local mine theirs
  for theirs in "$@"; do
    for mine in "${disks[@]}"; do
      # shellcheck disable=SC2034 # The scripts that source this file read it.
      [[ ${mine} != "${theirs}" ]] || shared=${mine}
    done
  done
}
