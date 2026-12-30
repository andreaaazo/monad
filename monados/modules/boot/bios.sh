# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

# shellcheck shell=bash # writeShellApplication runs it with bash, with no shebang of its own.
# shellcheck disable=SC2154 # The MONAD_ variables come from runtimeEnv of bios.nix.

set -o errtrace -o noglob
shopt -s inherit_errexit
unset CDPATH

readonly CODE=440
readonly EX_REFUSED=1
readonly EX_USAGE=64
readonly EX_SOFTWARE=70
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
Usage: ${PROGRAM_NAME} [-h | --help] [--keys DIR] --esp DIR

Let the disk of the ESP start by BIOS, which reads no file: it loads the first sector
of the disk, and this one the core of GRUB, which knows our key and reads the menu on
the ESP, as by UEFI. The core goes in the partition of type EF02 of that disk, which
holds two halves of ${HALF} sectors. When the half in use holds another core, the new
one goes in the other half and is read back; only then the first ${CODE} bytes of the
disk, before its table, name that half. So at every moment a whole core starts.

Options:
  -h, --help  Show this help and exit.
  --esp DIR   Where the ESP is mounted.
  --keys DIR  The keys; default: ${MONAD_KEYS}.

Exit status: 0 when the disk starts from this core, 1 when it has no such partition
or GRUB is not laid out as this program knows, and nothing was written; 64 for a wrong
argument; 70 when a program it runs fails or what it wrote does not read back.
EOF
}

die() {
  local -r status=${1}
  shift
  printf '%s: error: %s\n' "${PROGRAM_NAME}" "$*" >&2
  exit "${status}"
}

esp=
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
readonly esp keys

work=$(mktemp --directory)
readonly work
trap 'rm --recursive --force -- "${work}"' EXIT

find_partition() {
  local source path first size kind
  source=$(findmnt --noheadings --output SOURCE --target "${esp}") \
    || die "${EX_SOFTWARE}" "no file system is mounted at ${esp}"
  disk=$(lsblk --noheadings --nodeps --paths --output PKNAME -- "${source}") \
    || die "${EX_SOFTWARE}" "lsblk finds no disk under ${source}"
  lsblk --properties-by blkid --noheadings --list --paths --bytes \
    --output PATH,START,SIZE,PARTTYPE -- "${disk}" >"${work}/partitions" \
    || die "${EX_SOFTWARE}" "lsblk cannot list the partitions of ${disk}"
  while read -r path first size kind; do
    if [[ ${kind} == "${KIND}" ]] && ((size == 2 * HALF * SECTOR)); then
      partition=${path}
      start=${first}
    fi
  done <"${work}/partitions"
  [[ -n ${partition} ]] \
    || die "${EX_REFUSED}" "${disk} has no partition of type EF02 and $((2 * HALF * SECTOR)) bytes, where the core of GRUB goes. Mounting it again does not help: only a new installation makes that partition."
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

build() {
  local size code drive next
  grub-mkimage --directory="${MONAD_PLATFORM}" --format=i386-pc --output="${work}/core" \
    --prefix='(,gpt1)/grub' --config="${MONAD_EARLY}" --pubkey="${keys}/grub.pub" "${MONAD_MODULES[@]}" \
    || die "${EX_SOFTWARE}" "grub-mkimage could not build the core of GRUB"
  size=$(stat --format=%s -- "${work}/core")
  ((size <= HALF * SECTOR)) \
    || die "${EX_REFUSED}" "the core of GRUB takes ${size} bytes, and a half holds $((HALF * SECTOR)). ${OLDER}"
  code=$(number "${MONAD_PLATFORM}/boot.img" 92 8)
  drive=$(number "${MONAD_PLATFORM}/boot.img" 102 2)
  next=$(number "${work}/core" 500 8)
  ((code == 1 && drive == 1515 && next == 2)) \
    || die "${EX_REFUSED}" "GRUB keeps where its core is in other bytes than this program knows. ${OLDER}"
}

lay_out() {
  local -r half=${1}
  local -r first=$((start + half * HALF))
  cp -- "${work}/core" "${work}/core-${half}"
  put_number "${work}/core-${half}" 500 "$((first + 1))"
  head --bytes="${CODE}" -- "${MONAD_PLATFORM}/boot.img" >"${work}/sector-${half}"
  put_number "${work}/sector-${half}" 92 "${first}"
  printf '\x90\x90' | dd of="${work}/sector-${half}" bs=1 seek=102 conv=notrunc status=none
}

holds() {
  local -r device=${1} offset=${2} wanted=${3}
  local size
  size=$(stat --format=%s -- "${wanted}")
  dd if="${device}" iflag=nocache count=0 status=none 2>/dev/null \
    && cmp --silent --ignore-initial="${offset}:0" --bytes="${size}" -- "${device}" "${wanted}"
}

put() {
  local -r device=${1} offset=${2} wanted=${3}
  dd if="${wanted}" of="${device}" bs=1M seek="${offset}B" conv=notrunc status=none
  sync -- "${device}"
  holds "${device}" "${offset}" "${wanted}" \
    || die "${EX_SOFTWARE}" "${device} does not read back as written"
}

disk=
partition=
start=
find_partition
readonly disk partition start
build
pointer=$(number "${disk}" 92 8)
used=$((pointer == start ? 0 : 1))
half=$((1 - used))
lay_out "${used}"
if holds "${disk}" 0 "${work}/sector-${used}" \
  && holds "${partition}" "$((used * HALF * SECTOR))" "${work}/core-${used}"; then
  exit 0
fi
lay_out "${half}"
put "${partition}" "$((half * HALF * SECTOR))" "${work}/core-${half}"
put "${disk}" 0 "${work}/sector-${half}"
