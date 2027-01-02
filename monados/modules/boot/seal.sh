# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

# shellcheck shell=bash # writeShellApplication runs it with bash, with no shebang of its own.
# shellcheck disable=SC2154 # The MONAD_ variables come from runtimeEnv of seal.nix.

set -o errtrace -o noglob
shopt -s inherit_errexit
unset CDPATH

readonly EX_REFUSED=1
readonly EX_USAGE=64
readonly EX_DATAERR=65
readonly EX_SOFTWARE=70
readonly MIB=1048576
readonly PROGRAM_NAME=monad-boot-seal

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
Usage: ${PROGRAM_NAME} [-h | --help] [--steps] [--slots] [--on-trial] [--esp DIR]
                       [--from DIR] [--keys DIR] [--store DIR] [--bootspec FILE]
                       [--base FILE] [--serial N] [--label NAME] [STEP...]

Sign what GRUB reads on the ESP, so that at every moment one signed set starts:
  clear    what a power cut or a full ESP left goes: each FSCK<number>.REC at the top,
           where a check of the ESP saves what belongs to no file, and each copy
           of a kernel, of GRUB or of a slot that stopped halfway, of NixOS or of
           this program. On a PC it runs before NixOS copies the kernels, at a
           switch or a boot
  files    the file system of the store reaches the disk first; sbsign signs each
           kernel of kernels/ again from its store path, every other file there
           that differs comes back from it; GnuPG signs every file but the menu
  commit   checks the signatures of every file that files signs, then GnuPG
           signs grub/grub.cfg, last
  slot     a slot that is not whole, else the one of the lower serial, takes the
           version of --bootspec, the boot.json of the one that starts first, signed
           whole with the next serial; one that holds it whole only takes the
           next serial. On a server the archive of its guard follows the initrd,
           the kernel starts the guard, and a version on trial leaves the ESP
  trial    the version of --bootspec, signed whole beside the slots with the
           serial of --serial: GRUB starts it once, when no slot of any disk has
           that serial or a higher one. The guard is that of --base, whose version
           it brings back. GRUB writes in monados/trial/tried that it started it:
           with no such file, or where that write fails, it never does
  image    GRUB's image, signed, at EFI/monados and at the removable path, and
           the dispatcher monados/boot.cfg, when their content or a key changed
           or one of them on the ESP is not as written
  entry    the firmware's entry on the ESP's partition, made when missing
  whole    nothing changes: it fails when no slot of a serial at or past --serial
           is whole
  retire   each slot of a serial below --serial leaves the ESP, the trial too;
           where whole fails, none does
With no STEP, those of this machine: ${MONAD_STEPS[*]}.
At its end, every process of GnuPG stops.
commit, slot and image read what they check or wrote back from the disk: GRUB
before it replaces the old one; a menu or a slot that reads wrong loses its
signature, so that another set starts.

Options:
  -h, --help       Show this help and exit.
  --steps          Print the steps of this machine, in order, and exit.
  --slots          Print the name, the serial and the version of each signed slot
                   and exit.
  --on-trial       The same for the version on trial, tried or not.
  --esp DIR        The ESP; default: ${MONAD_ESP}.
  --from DIR       Another ESP: slot and image copy its files, with their
                   signatures, and sign nothing. The newest slot goes first, each
                   in the place of a damaged or an older one, once its copy reads
                   back whole.
  --keys DIR       The keys; default: ${MONAD_KEYS}.
  --store DIR      The store kernels/ comes from; default: /nix/store.
  --bootspec FILE  The boot.json that slot and trial copy.
  --base FILE      The boot.json of the version that trial goes back to.
  --serial N       The serial that slot and trial give; default: one more than the
                   highest slot of the ESP. whole and retire have no default.
  --label NAME     The name of the firmware's entry; default: monadOS.

Exit status: 0 when every step passed, 1 when the ESP holds a file that is not
from the store, the menu names an unsigned one or the ESP has no PARTUUID, 64
for a wrong argument, 65 when a boot.json lacks a field, 70 when a program it
runs fails, what it wrote does not read back, the ESP has no room for a version,
so that none left it, or lsblk finds no disk or no partition number for the ESP.
EOF
}

die() {
  local -r status=${1}
  shift
  printf '%s: error: %s\n' "${PROGRAM_NAME}" "$*" >&2
  exit "${status}"
}

esp=${MONAD_ESP}
from=
keys=${MONAD_KEYS}
store=/nix/store
bootspec=
before=
serial=0
label=monadOS
slots=()
steps=()

while (($# > 0)); do
  case ${1} in
    -h | --help)
      usage
      exit 0
      ;;
    --steps)
      printf '%s\n' "${MONAD_STEPS[@]}"
      exit 0
      ;;
    --slots)
      slots+=(a b)
      shift
      ;;
    --on-trial)
      slots+=(trial)
      shift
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
    --store)
      (($# >= 2)) || die "${EX_USAGE}" "--store needs a directory"
      store=${2}
      shift 2
      ;;
    --bootspec)
      (($# >= 2)) || die "${EX_USAGE}" "--bootspec needs a file"
      bootspec=${2}
      shift 2
      ;;
    --base)
      (($# >= 2)) || die "${EX_USAGE}" "--base needs a file"
      before=${2}
      shift 2
      ;;
    --serial)
      [[ ${2:-} =~ ^[1-9][0-9]*$ ]] || die "${EX_USAGE}" "--serial needs a positive number"
      serial=${2}
      shift 2
      ;;
    --label)
      (($# >= 2)) || die "${EX_USAGE}" "--label needs a name"
      label=${2}
      shift 2
      ;;
    clear | files | commit | slot | trial | image | entry | whole | retire)
      steps+=("${1}")
      shift
      ;;
    *)
      usage >&2
      die "${EX_USAGE}" "unknown argument: ${1}"
      ;;
  esac
done

readonly esp from keys store bootspec before serial label slots
readonly gnupg=${keys}/gnupg
work=$(mktemp --directory)
readonly work
stop() {
  gpgconf --homedir "${gnupg}" --kill all >/dev/null 2>&1 || true
  rm --recursive --force -- "${work}"
}
trap stop EXIT

sign_gpg() {
  local -r file=${1}
  gpg --homedir "${gnupg}" --batch --yes --ignore-time-conflict --detach-sign --digest-algo SHA512 \
    --output "${file}.sig.new" -- "${file}" \
    || die "${EX_SOFTWARE}" "GnuPG could not sign ${file}"
  sync -- "${file}.sig.new"
  mv --force -- "${file}.sig.new" "${file}.sig"
}

signed_gpg() {
  [[ -f ${1}.sig ]] \
    && gpg --homedir "${gnupg}" --batch --ignore-time-conflict --verify -- "${1}.sig" "${1}" >/dev/null 2>&1
}

sign_pe() {
  local -r said=${work}/sbsign
  if ! sbsign --key "${keys}/keys/db/db.key" --cert "${keys}/keys/db/db.pem" --output "${1}" \
    "${2}" >"${said}" 2>&1; then
    cat -- "${said}" >&2
  elif signed_pe "${1}"; then
    return 0
  else
    printf '%s: error: %s does not read back as signed: its disk may be full\n' "${PROGRAM_NAME}" "${1}" >&2
  fi
  rm --force -- "${1}"
  return 1
}

signed_pe() {
  sbverify --cert "${keys}/keys/db/db.pem" "${1}" >/dev/null 2>&1
}

uncache() {
  local file
  for file in "${@}"; do
    dd if="${file}" iflag=nocache count=0 status=none 2>/dev/null || return 1
  done
}

reads_signed() {
  uncache "${1}" "${1}.sig" && signed_gpg "${1}"
}

digest() {
  local sums
  sums=$(sha256sum -- "${@}") || return 1
  cut --delimiter=' ' --fields=1 <<<"${sums}"
}

reads_as() {
  local held
  uncache "${1}" && held=$(digest "${1}") && [[ ${held} == "${2}" ]]
}

keep_signed() {
  local -r file=${1}
  shift
  if ! "${@}"; then
    rm --force -- "${file}.sig"
    sync --file-system -- "${esp}"
    die "${EX_SOFTWARE}" "${file%/*} does not read back as written: ${file##*/} loses its signature"
  fi
}

replace() {
  local -r file=${1}
  sync -- "${file}.new"
  mv --force -- "${file}.new" "${file}"
}

from_store() {
  local -r file=${1}
  local -r name=${file##*/}
  local base=${name} source
  [[ ${name} == [0-9a-z]* ]] || die "${EX_REFUSED}" "${file} is not named after a path of ${store}"
  while [[ ${base} == *-* ]]; do
    base=${base%-*}
    source=${store}/${base}/${name#"${base}-"}
    if [[ -f ${source} ]]; then
      printf '%s' "${source}"
      return 0
    fi
  done
  die "${EX_REFUSED}" "${store} holds no file that ${file} is a copy of"
}

restore() {
  local -r file=${1}
  local source differs=0
  source=$(from_store "${file}") || exit
  if [[ ${file} == *-bzImage ]]; then
    sign_pe "${file}.new" "${source}" \
      || die "${EX_SOFTWARE}" "sbsign could not sign ${source} into ${file}"
  else
    cmp --silent -- "${source}" "${file}" || differs=$?
    case ${differs} in
      0) return 0 ;;
      1) cp -- "${source}" "${file}.new" ;;
      *) die "${EX_SOFTWARE}" "cmp could not compare ${file} with ${source}" ;;
    esac
  fi
  replace "${file}"
}

signed_files() {
  find "${esp}" -type f ! -path "${esp}/EFI/*" ! -path "${esp}/monados/*" \
    ! -path "${esp}/grub/grub.cfg" ! -name '*.sig' ! -name '*.new' ! -name '*.tmp' \
    -print0 >"${1}" || die "${EX_SOFTWARE}" "find could not list ${esp}"
}

step_files() {
  local -r list=${work}/files
  local file
  sync --file-system -- "${store}"
  signed_files "${list}"
  while IFS= read -r -d '' file; do
    if [[ ${file} == "${esp}/kernels/"* ]]; then
      restore "${file}"
    fi
    signed_gpg "${file}" || sign_gpg "${file}"
  done <"${list}"
  sync --file-system -- "${esp}"
}

step_commit() {
  local -r menu=${esp}/grub/grub.cfg list=${work}/signed
  local file
  [[ -f ${menu} ]] || die "${EX_REFUSED}" "no menu to commit: ${menu}"
  signed_files "${list}"
  while IFS= read -r -d '' file; do
    reads_signed "${file}" || die "${EX_REFUSED}" "GnuPG has not signed ${file}"
    if [[ ${file} == "${esp}/kernels/"*-bzImage ]]; then
      signed_pe "${file}" || die "${EX_REFUSED}" "sbsign has not signed ${file}"
    fi
  done <"${list}"
  sign_gpg "${menu}"
  sync --file-system -- "${esp}"
  keep_signed "${menu}" reads_signed "${menu}"
}

bootspec_field() {
  local -r file=${3:-${bootspec}}
  jq --exit-status --raw-output ".\"${2:-org.nixos.bootspec.v1}\".${1}" "${file}" \
    || die "${EX_DATAERR}" "${file} holds no ${1}"
}

slot_whole() {
  local -r folder=${esp}/monados/${1}
  local file
  for file in grub.cfg kernel initrd parameters; do
    reads_signed "${folder}/${file}" || return 1
  done
  signed_pe "${folder}/kernel"
}

slot_field() {
  local -r folder=${3:-${esp}}/monados/${1} pattern=$'(^|\n)'${2}$'=([^\n]*)(\n|$)'
  local held
  if ! signed_gpg "${folder}/grub.cfg" || ! signed_gpg "${folder}/parameters"; then
    return 0
  fi
  held=$(grub-editenv "${folder}/parameters" list) || held=
  if [[ ${held} =~ ${pattern} ]]; then
    printf '%s' "${BASH_REMATCH[2]}"
  fi
}

slot_holds() {
  local held
  slot_whole "${1}" || return 1
  held=$(slot_field "${1}" toplevel)
  [[ ${held} == "${2}" ]]
}

slot_serial() {
  local held
  held=$(slot_field "${1}" serial "${2:-${esp}}")
  printf '%s' "${held:-0}"
}

print_slots() {
  local slot held toplevel
  for slot in "${slots[@]}"; do
    held=$(slot_serial "${slot}")
    toplevel=$(slot_field "${slot}" toplevel)
    if ((held > 0)); then
      printf '%s %s %s\n' "${slot}" "${held}" "${toplevel}"
    fi
  done
}

next_serial() {
  local serial_a serial_b
  if ((serial > 0)); then
    printf '%s' "${serial}"
    return 0
  fi
  serial_a=$(slot_serial a)
  serial_b=$(slot_serial b)
  printf '%s' "$(((serial_a > serial_b ? serial_a : serial_b) + 1))"
}

renewed_slot() {
  local slot serial_a serial_b
  for slot in a b; do
    if ! slot_whole "${slot}"; then
      printf '%s' "${slot}"
      return 0
    fi
  done
  serial_a=$(slot_serial a)
  serial_b=$(slot_serial b)
  if ((serial_a <= serial_b)); then
    printf 'a'
  else
    printf 'b'
  fi
}

put_first() {
  local -r slot=${1} folder=${esp}/monados/${1}
  local other mine theirs next
  other=a
  if [[ ${slot} == a ]]; then
    other=b
  fi
  mine=$(slot_serial "${slot}")
  theirs=$(slot_serial "${other}")
  next=$(next_serial)
  if ((mine > theirs && (serial == 0 || mine == serial))); then
    return 0
  fi
  rm --force -- "${folder}/parameters.new" "${folder}/parameters.new.sig"
  cp -- "${folder}/parameters" "${folder}/parameters.new"
  grub-editenv "${folder}/parameters.new" set "serial=${next}"
  sign_gpg "${folder}/parameters.new"
  replace "${folder}/parameters"
  mv --force -- "${folder}/parameters.new.sig" "${folder}/parameters.sig"
  sync --file-system -- "${esp}"
  keep_signed "${folder}/grub.cfg" slot_whole "${slot}"
}

copy_slot() {
  local -r source=${from}/monados/${1} new=${esp}/monados/new
  local slot file here there folder
  [[ -f ${source}/grub.cfg.sig ]] || return 0
  for slot in a b; do
    if cmp --silent -- "${source}/parameters" "${esp}/monados/${slot}/parameters" && slot_whole "${slot}"; then
      return 0
    fi
  done
  slot=$(renewed_slot)
  here=$(slot_serial "${slot}")
  there=$(slot_serial "${1}" "${from}")
  if ((here > there)) && slot_whole "${slot}"; then
    return 0
  fi
  folder=${esp}/monados/${slot}
  rm --recursive --force -- "${new}"
  mkdir --parents -- "${new}"
  for file in kernel initrd parameters grub.cfg; do
    cp -- "${source}/${file}" "${source}/${file}.sig" "${new}"
  done
  sync --file-system -- "${esp}"
  slot_whole new || die "${EX_SOFTWARE}" "the copy of ${source} does not read back whole: ${folder} stays as it was"
  rm --force -- "${folder}/grub.cfg.sig"
  sync --file-system -- "${esp}"
  rm --recursive --force -- "${folder}"
  mv --no-target-directory -- "${new}" "${folder}"
  sync --file-system -- "${esp}"
}

copy_slots() {
  local serial_a serial_b
  serial_a=$(slot_serial a "${from}")
  serial_b=$(slot_serial b "${from}")
  if ((serial_a > serial_b)); then
    copy_slot a
    copy_slot b
  else
    copy_slot b
    copy_slot a
  fi
}

remove_slot() {
  rm --force -- "${esp}/monados/${1}/grub.cfg.sig"
  sync --file-system -- "${esp}"
  rm --recursive --force -- "${esp}/monados/${1}"
}

check_room() {
  local -r toplevel=${1} needed=$((${2}))
  shift 2
  local facts room slot next="Nothing there can go: only a version with a smaller start fits"
  [[ ${MONAD_GUARDED} == true ]] \
    || next="The older ones of the menu take room too: type sudo nh clean all --keep 2, then the same command again. Delete nothing by hand, as Windows may start from there"
  facts=$(stat --file-system --format='%a*%S' -- "${esp}")
  room=$((facts))
  for slot in "$@"; do
    if [[ -d ${esp}/monados/${slot} ]]; then
      facts=$(du --summarize --apparent-size --block-size=1 -- "${esp}/monados/${slot}")
      room=$((room + ${facts%%[[:space:]]*}))
    fi
  done
  ((needed <= room)) \
    || die "${EX_SOFTWARE}" "${esp} has $((room / MIB)) MiB for a version, those of what it replaces included, and ${toplevel} takes $((needed / MIB + 1)): the versions there stay. ${next}"
}

write_slot() {
  local -r slot=${1} guard=${2} words=${3} folder=${esp}/monados/${1} leaves=("${1}" "${@:4}")
  local toplevel kernel initrd init options next file sizes
  toplevel=$(bootspec_field toplevel) || exit
  kernel=$(bootspec_field kernel) || exit
  initrd=$(bootspec_field initrd) || exit
  init=$(bootspec_field init) || exit
  options=$(bootspec_field 'kernelParams | join(" ")')${words} || exit
  next=$(next_serial)
  grub-editenv "${work}/parameters" create
  grub-editenv "${work}/parameters" set "parameters=init=${init} ${options}" \
    "serial=${next}" "timeout=${MONAD_TIMEOUT}" "toplevel=${toplevel}" \
    || die "${EX_SOFTWARE}" "the start of ${toplevel} does not fit in a block of GRUB, whose 1024 bytes hold the words of its kernel: shorten its boot.kernelParams. Nothing was written in ${folder}"
  sizes=$(stat --dereference --printf='%s+' -- "${kernel}" "${initrd}" ${guard:+"${guard}"})
  check_room "${toplevel}" "${sizes}${MIB}" "${leaves[@]}"
  for file in "${leaves[@]}"; do
    remove_slot "${file}"
  done
  mkdir --parents -- "${folder}"
  sign_pe "${folder}/kernel" "${kernel}" \
    || die "${EX_SOFTWARE}" "sbsign could not sign ${kernel} into ${folder}"
  cat -- "${initrd}" ${guard:+"${guard}"} >"${folder}/initrd"
  cp -- "${work}/parameters" "${folder}/parameters"
  cp -- "${MONAD_GRUB_FILES}/slot.cfg" "${folder}/grub.cfg"
  for file in kernel initrd parameters; do
    sign_gpg "${folder}/${file}"
  done
  sync --file-system -- "${esp}"
  sign_gpg "${folder}/grub.cfg"
  sync --file-system -- "${esp}"
  keep_signed "${folder}/grub.cfg" slot_whole "${slot}"
}

step_slot() {
  local toplevel guard='' words='' slot
  if [[ -n ${from} ]]; then
    copy_slots
    return 0
  fi
  [[ -n ${bootspec} ]] || die "${EX_USAGE}" "slot needs --bootspec"
  toplevel=$(bootspec_field toplevel) || exit
  if [[ ${MONAD_GUARDED} == true ]]; then
    guard=$(bootspec_field guard org.monados.boot.v1) || exit
    words=" rdinit=/monad-guard"
  fi
  for slot in a b; do
    if slot_holds "${slot}" "${toplevel}"; then
      [[ -z ${guard} ]] || remove_slot trial
      put_first "${slot}"
      return 0
    fi
  done
  slot=$(renewed_slot)
  write_slot "${slot}" "${guard}" "${words}" ${guard:+trial}
}

step_trial() {
  local back guard minutes toplevel
  [[ -n ${bootspec} && -n ${before} ]] || die "${EX_USAGE}" "trial needs --bootspec and --base"
  bootspec_field guard org.monados.boot.v1 >/dev/null || exit
  guard=$(bootspec_field guard org.monados.boot.v1 "${before}") || exit
  minutes=$(bootspec_field 'kernelParams[] | select(startswith("monad.minutes="))' '' "${before}") || exit
  back=$(bootspec_field 'kernelParams | map(select(startswith("monad.back="))) | join(" ")' '' "${before}") || exit
  toplevel=$(bootspec_field toplevel '' "${before}") || exit
  write_slot trial "${guard}" " rdinit=/monad-guard ${minutes} ${back:+${back} }monad.base=${toplevel}"
  grub-editenv "${esp}/monados/trial/tried" create
  sync --file-system -- "${esp}"
}

step_clear() {
  find "${esp}" -mindepth 1 -maxdepth 1 -type f -name 'FSCK[0-9][0-9][0-9][0-9].REC*' -delete
  [[ ! -d ${esp}/kernels ]] || find "${esp}/kernels" -mindepth 1 -maxdepth 1 -type f '(' -name '*.tmp' -o -name '*.new' ')' -delete
  rm --recursive --force -- "${esp}/monados/new" "${esp}/EFI/monados/grubx64.efi.new" "${esp}/EFI/BOOT/BOOTX64.EFI.new"
  sync --file-system -- "${esp}"
}

step_whole() {
  local slot held
  ((serial > 0)) || die "${EX_USAGE}" "whole and retire need --serial"
  for slot in a b; do
    held=$(slot_serial "${slot}")
    if ((held >= serial)) && slot_whole "${slot}"; then
      return 0
    fi
  done
  die "${EX_SOFTWARE}" "${esp} holds no whole version from ${serial} on"
}

step_retire() {
  local slot held
  step_whole
  for slot in a b trial; do
    held=$(slot_serial "${slot}")
    ((held >= serial)) || remove_slot "${slot}"
  done
}

image_whole() {
  reads_signed "${esp}/monados/boot.cfg" && reads_as "${esp}/EFI/monados/grubx64.efi" "${1}" \
    && reads_as "${esp}/EFI/BOOT/BOOTX64.EFI" "${1}"
}

step_image() {
  local -r stamp=${esp}/EFI/monados/inputs image=${work}/grubx64.efi
  local dispatcher=${MONAD_GRUB_FILES}/${MONAD_DISPATCHER} ready=${image}.signed
  local inputs held='' signed file
  if [[ -n ${from} ]]; then
    dispatcher=${from}/monados/boot.cfg
    ready=${from}/EFI/monados/grubx64.efi
    signed=$(<"${from}/EFI/monados/inputs")
    inputs=${signed%$'\n'*}
    signed=${signed##*$'\n'}
  else
    # shellcheck disable=SC2086 # MONAD_GRUB_MODULES is a list of module names, split on purpose.
    grub-mkimage --directory="${MONAD_GRUB}" --format=x86_64-efi --output="${image}" --prefix=/grub \
      --config="${MONAD_GRUB_FILES}/early.cfg" --pubkey="${keys}/grub.pub" \
      --disable-shim-lock ${MONAD_GRUB_MODULES} \
      || die "${EX_SOFTWARE}" "grub-mkimage could not build GRUB's image"
    inputs=$(digest "${image}" "${dispatcher}" "${keys}/keys/db/db.pem")
  fi
  if [[ -f ${stamp} ]]; then
    held=$(<"${stamp}")
  fi
  if [[ ${held%$'\n'*} == "${inputs}" ]] && image_whole "${held##*$'\n'}"; then
    return 0
  fi
  mkdir --parents -- "${esp}/monados" "${esp}/EFI/monados" "${esp}/EFI/BOOT"
  rm --force -- "${stamp}"
  sync --file-system -- "${esp}"
  cp -- "${dispatcher}" "${esp}/monados/boot.cfg.new"
  if [[ -n ${from} ]]; then
    cp -- "${dispatcher}.sig" "${esp}/monados/boot.cfg.new.sig"
  else
    sign_gpg "${esp}/monados/boot.cfg.new"
  fi
  sync --file-system -- "${esp}"
  reads_signed "${esp}/monados/boot.cfg.new" \
    || die "${EX_SOFTWARE}" "${esp}/monados/boot.cfg.new does not read back as written"
  replace "${esp}/monados/boot.cfg"
  mv --force -- "${esp}/monados/boot.cfg.new.sig" "${esp}/monados/boot.cfg.sig"
  sync --file-system -- "${esp}"
  if [[ -z ${from} ]]; then
    sign_pe "${ready}" "${image}" \
      || die "${EX_SOFTWARE}" "sbsign could not sign GRUB's image"
    signed=$(digest "${ready}")
  fi
  for file in "${esp}/EFI/monados/grubx64.efi" "${esp}/EFI/BOOT/BOOTX64.EFI"; do
    cp -- "${ready}" "${file}.new"
    sync --file-system -- "${esp}"
    reads_as "${file}.new" "${signed}" \
      || die "${EX_SOFTWARE}" "${file}.new does not read back as written"
    replace "${file}"
    sync --file-system -- "${esp}"
  done
  printf '%s\n%s' "${inputs}" "${signed}" >"${stamp}.new"
  replace "${stamp}"
  sync --file-system -- "${esp}"
}

step_entry() {
  local source disk part partuuid entries ours line held=false
  source=$(findmnt --noheadings --output SOURCE --target "${esp}") \
    || die "${EX_SOFTWARE}" "no file system is mounted at ${esp}"
  disk=$(lsblk --noheadings --nodeps --output PKNAME -- "${source}") \
    || die "${EX_SOFTWARE}" "lsblk finds no disk under ${source}"
  part=$(lsblk --properties-by blkid --noheadings --nodeps --output PARTN -- "${source}") \
    || die "${EX_SOFTWARE}" "lsblk finds no partition number for ${source}"
  partuuid=$(lsblk --properties-by blkid --noheadings --nodeps --output PARTUUID -- "${source}") \
    || die "${EX_SOFTWARE}" "lsblk finds no PARTUUID for ${source}"
  partuuid=${partuuid// /}
  [[ -n ${partuuid} ]] || die "${EX_REFUSED}" "${source} has no PARTUUID: the ESP needs GPT"
  [[ -n ${disk} ]] || die "${EX_SOFTWARE}" "lsblk finds no disk under ${source}"
  [[ -n ${part} ]] || die "${EX_SOFTWARE}" "lsblk finds no partition number for ${source}"
  entries=$(efibootmgr) || die "${EX_SOFTWARE}" "efibootmgr cannot read the firmware's entries"
  ours=$(grep --extended-regexp "^Boot[0-9A-F]{4}[* ] ${label}([[:space:]]|$)" <<<"${entries}") \
    || (($? == 1)) || die "${EX_SOFTWARE}" "grep could not read the firmware's entries"
  while IFS= read -r line; do
    [[ -n ${line} ]] || continue
    if [[ ${line,,} == *"${partuuid,,}"* ]]; then
      held=true
    else
      efibootmgr --bootnum "${line:4:4}" --delete-bootnum >/dev/null \
        || die "${EX_SOFTWARE}" "efibootmgr could not delete Boot${line:4:4}"
    fi
  done <<<"${ours}"
  [[ ${held} == true ]] && return 0
  efibootmgr --create --disk "/dev/${disk// /}" --part "${part// /}" --label "${label}" \
    --loader '\EFI\monados\grubx64.efi' >/dev/null \
    || die "${EX_SOFTWARE}" "efibootmgr could not make the entry ${label} on /dev/${disk}"
}

if ((${#slots[@]} > 0)); then
  print_slots
  exit 0
fi

if ((${#steps[@]} == 0)); then
  steps=("${MONAD_STEPS[@]}")
fi

for step in "${steps[@]}"; do
  printf '%s: %s\n' "${PROGRAM_NAME}" "${step}" >&2
  "step_${step}"
done
