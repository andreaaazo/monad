# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

# shellcheck shell=bash # writeShellApplication runs it with bash, with no shebang of its own.
# shellcheck disable=SC2154 # The MONAD_ variables come from runtimeEnv of bios.nix.

set -o errtrace -o noglob
shopt -s inherit_errexit
unset CDPATH

readonly ACTIVE=462
readonly CODE=440
readonly EX_REFUSED=1
readonly EX_USAGE=64
readonly EX_SOFTWARE=70
readonly GAP=34
readonly HALF=1007
readonly KIND=21686148-6449-6e6f-744e-656564454649
readonly OLDER='Mounting the disk again does not help: restart, choose the older version in the menu, and update from there with the flake.lock of that version.'
readonly PROGRAM_NAME=monad-boot-bios
readonly SECTOR=512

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
Usage: ${PROGRAM_NAME} [-h | --help] [--keys DIR] [--from DIR] --esp DIR

Let the disk of the ESP start by BIOS, which reads no file: it loads the first sector
of the disk, and this one the core of GRUB, which knows our key and reads the menu on
the ESP, as by UEFI; with none there, on the first partition of the second disk. The
core goes between the table of the disk and its first partition, in two halves of
${HALF} sectors, from sector ${GAP}. When the half in use holds another core, the new one
goes in the other half and is read back; only then the first ${CODE} bytes of the disk,
before its table, name that half. So at every moment a whole core starts. On the ESP
${MONAD_STAMP}, the size and the hash of that core and of those bytes, says that
they are whole: it goes away before the first write, and comes back last.

When BIOS started the machine, the second entry of the table for old programs, in the
first sector, becomes active, with no type: some BIOS start no disk without one. A disk
with sectors of 4096 bytes, which no BIOS starts, is left as it is.

Options:
  -h, --help  Show this help and exit.
  --esp DIR   Where the ESP is mounted.
  --from DIR  The ESP of another disk, whose core is copied when it is whole. When it is
              not, a whole one here stays, and one is built when neither is. With the DIR
              of --esp nothing is written: the core here is whole, or this fails.
  --keys DIR  The keys; default: ${MONAD_KEYS}.

Exit status: 0 when the disk starts from this core, or no BIOS starts it, 1 when a
partition that is not of type EF02 begins where the core goes, or GRUB is not laid out
as this program knows, and nothing was written; 64 for a wrong argument; 70 when a
program it runs fails, what it wrote does not read back, or the core it only checks is
not whole.
EOF
}

die() {
  local -r status=${1}
  shift
  printf '%s: error: %s\n' "${PROGRAM_NAME}" "$*" >&2
  exit "${status}"
}

esp=
from=
keys=${MONAD_KEYS}

while (($# > 0)); do
  case ${1} in
    -h | --help)
      usage
      exit 0
      ;;
    --esp)
      (($# >= 2)) || die "${EX_USAGE}" "--esp needs a directory"
      esp=${2}
      shift 2
      ;;
    --from)
      (($# >= 2)) || die "${EX_USAGE}" "--from needs a directory"
      from=${2}
      shift 2
      ;;
    --keys)
      (($# >= 2)) || die "${EX_USAGE}" "--keys needs a directory"
      keys=${2}
      shift 2
      ;;
    *)
      usage >&2
      die "${EX_USAGE}" "unknown argument: ${1}"
      ;;
  esac
done
[[ -n ${esp} ]] || die "${EX_USAGE}" "--esp is missing"
readonly esp from keys

work=$(mktemp --directory)
readonly work
trap 'rm --recursive --force -- "${work}"' EXIT

disk_of() {
  local source
  source=$(findmnt --noheadings --output SOURCE --target "${1}") \
    || die "${EX_SOFTWARE}" "no file system is mounted at ${1}"
  lsblk --noheadings --nodeps --paths --output PKNAME -- "${source}" \
    || die "${EX_SOFTWARE}" "lsblk finds no disk under ${source}"
}

starts_by_bios() {
  local size
  size=$(lsblk --noheadings --nodeps --output LOG-SEC -- "${disk}") || size=
  case ${size// /} in
    "${SECTOR}") return 0 ;;
    4096) return 1 ;;
    *) die "${EX_SOFTWARE}" "lsblk does not say how large the sectors of ${disk} are" ;;
  esac
}

check_gap() {
  local path first kind
  lsblk --noheadings --list --paths --output PATH,START -- "${disk}" >"${work}/partitions" \
    || die "${EX_SOFTWARE}" "lsblk cannot list the partitions of ${disk}"
  while read -r path first; do
    if [[ -z ${first} ]] || ((first >= GAP + 2 * HALF)); then
      continue
    fi
    kind=$(lsblk --properties-by blkid --noheadings --nodeps --output PARTTYPE -- "${path}") || kind=
    [[ ${kind} == "${KIND}" ]] \
      || die "${EX_REFUSED}" "${path} begins at sector ${first} of ${disk}, where the core of GRUB goes, and is not of type EF02. Mounting it again does not help: only a new installation of that disk makes the room."
  done <"${work}/partitions"
}

number() {
  od --address-radix=n --endian=little --format="u${3}" --skip-bytes="${2}" --read-bytes="${3}" -- "${1}"
}

put_number() {
  local -r file=${1} offset=${2} value=${3}
  local byte bytes=''
  for byte in {0..7}; do
    printf -v bytes '%s\\x%02x' "${bytes}" "$(((value >> (8 * byte)) & 255))"
  done
  printf '%b' "${bytes}" | dd of="${file}" bs=1 seek="${offset}" conv=notrunc status=none
}

stamp_of() {
  local size sum
  size=$(stat --format=%s -- "${1}/core")
  cat -- "${1}/code" "${1}/core" >"${1}/both"
  sum=$(sha256sum -- "${1}/both")
  printf '%s %s' "${size}" "${sum%% *}"
}

take_bytes() {
  dd if="${1}" of="${4}" bs=1M iflag=fullblock skip="${2}B" count="${3}B" status=none 2>/dev/null
}

read_core() {
  local -r folder=${2}
  local device stamp first next held
  whole=
  device=$(disk_of "${1}") || exit
  stamp=$(cat -- "${1}/${MONAD_STAMP}" 2>/dev/null) || return 0
  [[ ${stamp} =~ ^[1-9][0-9]{4,5}\ [0-9a-f]{64}$ ]] && ((${stamp% *} <= HALF * SECTOR)) || return 0
  dd if="${device}" iflag=nocache count=0 status=none 2>/dev/null || return 0
  take_bytes "${device}" 0 "${CODE}" "${folder}/code" || return 0
  first=$(number "${folder}/code" 92 8)
  ((first == GAP || first == GAP + HALF)) || return 0
  take_bytes "${device}" "$((first * SECTOR))" "${stamp% *}" "${folder}/core" || return 0
  next=$(number "${folder}/core" 500 8)
  ((next == first + 1)) || return 0
  put_number "${folder}/code" 92 0
  put_number "${folder}/core" 500 0
  held=$(stamp_of "${folder}")
  if [[ ${held} == "${stamp}" ]]; then
    whole=${stamp}
  fi
}

build_core() {
  local -r folder=${1}
  local size code drive next
  grub-mkimage --directory="${MONAD_PLATFORM}" --format=i386-pc --output="${folder}/core" \
    --prefix='(,gpt1)/grub' --config="${MONAD_EARLY}" --pubkey="${keys}/grub.pub" "${MONAD_MODULES[@]}" \
    || die "${EX_SOFTWARE}" "grub-mkimage could not build the core of GRUB"
  size=$(stat --format=%s -- "${folder}/core")
  ((size <= HALF * SECTOR)) \
    || die "${EX_REFUSED}" "the core of GRUB takes ${size} bytes, and a half holds $((HALF * SECTOR)). ${OLDER}"
  code=$(number "${MONAD_PLATFORM}/boot.img" 92 8)
  drive=$(number "${MONAD_PLATFORM}/boot.img" 102 2)
  next=$(number "${folder}/core" 500 8)
  ((code == 1 && drive == 1515 && next == 2)) \
    || die "${EX_REFUSED}" "GRUB keeps where its core is in other bytes than this program knows. ${OLDER}"
  head --bytes="${CODE}" -- "${MONAD_PLATFORM}/boot.img" >"${folder}/code"
  printf '\x90\x90' | dd of="${folder}/code" bs=1 seek=102 conv=notrunc status=none
  put_number "${folder}/code" 92 0
  put_number "${folder}/core" 500 0
}

holds() {
  local -r offset=${1} wanted=${2}
  local size
  size=$(stat --format=%s -- "${wanted}")
  dd if="${disk}" iflag=nocache count=0 status=none 2>/dev/null \
    && cmp --silent --ignore-initial="${offset}:0" --bytes="${size}" -- "${disk}" "${wanted}"
}

put() {
  local -r offset=${1} wanted=${2}
  dd if="${wanted}" of="${disk}" bs=1M seek="${offset}B" conv=notrunc status=none
  sync -- "${disk}"
  holds "${offset}" "${wanted}" || die "${EX_SOFTWARE}" "${disk} does not read back as written"
}

write_core() {
  local -r folder=${1} stamp=${2} file=${esp}/${MONAD_STAMP}
  local pointer first
  pointer=$(number "${disk}" 92 8)
  first=$((pointer == GAP ? GAP + HALF : GAP))
  put_number "${folder}/code" 92 "${first}"
  put_number "${folder}/core" 500 "$((first + 1))"
  rm --force -- "${file}"
  sync --file-system -- "${esp}"
  put "$((first * SECTOR))" "${folder}/core"
  put 0 "${folder}/code"
  printf '%s' "${stamp}" >"${file}.new"
  sync -- "${file}.new"
  mv --force -- "${file}.new" "${file}"
  sync --file-system -- "${esp}"
}

activate() {
  local -r entry=${work}/entry
  [[ ! -d ${MONAD_UEFI} ]] || return 0
  printf '\x80\0\0\0\0\0\0\0\0\0\0\0\x01\0\0\0' >"${entry}"
  holds "${ACTIVE}" "${entry}" || put "${ACTIVE}" "${entry}"
}

disk=$(disk_of "${esp}") || exit
readonly disk
starts_by_bios || exit 0
check_gap
mkdir -- "${work}/here" "${work}/new"
read_core "${esp}" "${work}/here"
here=${whole}
if [[ ${from} == "${esp}" ]]; then
  [[ -n ${here} ]] || die "${EX_SOFTWARE}" "what BIOS loads from ${disk} is not whole, and no other disk gives it: the next switch writes it"
  exit 0
fi
wanted=
if [[ -n ${from} ]]; then
  read_core "${from}" "${work}/new"
  wanted=${whole:-${here}}
fi
if [[ -z ${wanted} ]]; then
  build_core "${work}/new"
  wanted=$(stamp_of "${work}/new")
fi
[[ ${here} == "${wanted}" ]] || write_core "${work}/new" "${wanted}"
activate
