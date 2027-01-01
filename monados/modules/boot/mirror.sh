# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

# shellcheck shell=bash # writeShellApplication runs it with bash, with no shebang of its own.
# shellcheck disable=SC2154 # The MONAD_ variables come from runtimeEnv of mirror.nix.

set -o errtrace -o noglob
shopt -s inherit_errexit
unset CDPATH

readonly EX_USAGE=64
readonly EX_SOFTWARE=70
readonly PROGRAM_NAME=monad-boot-mirror

unended=''

on_error() {
  local -r status=${1}
  local -r line=${2}
  local -r command=${3}
  if [[ -n ${unended} ]]; then
    printf '%s: error: %s\n' "${PROGRAM_NAME}" "${unended}" >&2
    exit "${EX_SOFTWARE}"
  fi
  printf '%s: error: line %d: command exited with status %d: %s\n' \
    "${PROGRAM_NAME}" "${line}" "${status}" "${command}" >&2
  exit "${EX_SOFTWARE}"
}

trap 'on_error "$?" "${LINENO}" "${BASH_COMMAND}"' ERR

usage() {
  cat <<EOF
Usage: ${PROGRAM_NAME} [-h | --help] [--roots DIR] [--trial TRIED] VERSION
       ${PROGRAM_NAME} [--roots DIR] --align PARTITION
       ${PROGRAM_NAME} [--roots DIR] --retire

Write VERSION, the store path of a system, as the newest one on the EFI system
partition of every disk that its boot.json names, one at a time, each by a seal
of its own. Each takes the same serial. One that is not mounted, fails, or whose copy
of the store has stopped or goes on, is named and left out, and its entry "monadOS <n>"
leaves the firmware, so that no start begins from an old disk. Each version a partition
holds is a root of the store, and so is the last one written, "newest-<serial>".
${MONAD_STATE}/kept names each version that a disk took since the start: the guard
of the start lets it run. A version on trial leaves every partition written.

Options:
  -h, --help         Show this help and exit.
  --roots DIR        Where the roots are; default: ${roots}.
  --trial TRIED      Then put TRIED, the store path of another system, beside VERSION
                     on each partition that took it, for the next start alone: from
                     then on VERSION starts again. ${MONAD_STATE}/waits names it:
                     the guard lets it run too.
  --align PARTITION  Bring the partition of one disk in line with the last version
                     this system wrote, once md holds the store whole on that disk,
                     or at once when it is the only one and on no md: give it its
                     entry and, for what is older, damaged or missing, the files of
                     another partition with their signatures, and outside its
                     partitions what BIOS loads from that disk. Nothing is signed. Once
                     it is in line, the records of older versions go, which a write
                     that was cut left. A version this system does not know is named,
                     and left alone; so is a partition that cannot be read, when it
                     shows fewer than two versions. monados/turn on it, a number, says
                     whose turn a start is:
                     GRUB starts the highest. Disks chosen by hand in its menu get one
                     below zero, those that start with another one away the time, and
                     never less than before, as do the disks that monad-disks keep
                     kept; clock=lost beside it says that this time could not be
                     right. ${MONAD_NOTES} says what the status of the disks tells of
                     this start.
  --retire           Let only the last version written start from now on: each one
                     before it leaves the partitions that hold the last one whole, and
                     any other as --align brings it in line. Their turn becomes the
                     highest. Each disk is named: those that start the last version
                     alone, and one left out, for it is not mounted, its copy of the
                     store is not whole, it does not hold that version whole, or it
                     failed. Any other disk of this server may still start an older one.

Exit status: 0 when at least one partition holds VERSION, and TRIED, or PARTITION is in line,
or each disk that holds the last version starts it alone, 64 for a wrong argument, 70 when none
does, PARTITION stays out of line or a program it runs fails.
EOF
}

die() {
  local -r status=${1}
  shift
  printf '%s: error: %s\n' "${PROGRAM_NAME}" "$*" >&2
  exit "${status}"
}

roots=/nix/var/nix/gcroots/monad-boot
version=
partition=
trial=
retiring=

while (($# > 0)); do
  case ${1} in
    -h | --help)
      usage
      exit 0
      ;;
    --roots)
      (($# >= 2)) || die "${EX_USAGE}" "--roots needs a directory"
      roots=${2}
      shift 2
      ;;
    --align)
      (($# >= 2)) || die "${EX_USAGE}" "--align needs a partition"
      partition=${2}
      shift 2
      ;;
    --trial)
      (($# >= 2)) || die "${EX_USAGE}" "--trial needs a version"
      trial=${2}
      shift 2
      ;;
    --retire)
      retiring=true
      shift
      ;;
    /*)
      [[ -z ${version} ]] || die "${EX_USAGE}" "one VERSION at a time"
      version=${1}
      shift
      ;;
    *)
      usage >&2
      die "${EX_USAGE}" "unknown argument: ${1}"
      ;;
  esac
done
[[ -z ${retiring} || -z ${version}${partition}${trial} ]] || die "${EX_USAGE}" "--retire goes alone"
[[ -n ${version}${partition}${retiring} ]] || die "${EX_USAGE}" "VERSION is missing"
[[ -z ${version} || -z ${partition} ]] || die "${EX_USAGE}" "VERSION or --align, not both"
[[ -z ${trial} || -n ${version} ]] || die "${EX_USAGE}" "--trial needs a VERSION to go back to"
readonly roots version partition trial retiring

work=$(mktemp --directory)
readonly work
trap 'rm --recursive --force -- "${work}"' EXIT

read_disks() {
  local esp device
  jq --exit-status --raw-output '."org.monados.boot.v1".disks[] | [.partition, .device] | @tsv' \
    "${version}/boot.json" >"${work}/disks" || die "${EX_SOFTWARE}" "${version}/boot.json names no disks"
  MONAD_ESPS=()
  MONAD_DEVICES=()
  while IFS=$'\t' read -r esp device; do
    MONAD_ESPS+=("${esp}")
    MONAD_DEVICES+=("${device}")
  done <"${work}/disks"
}

last_written() {
  local last
  find "${roots}" -mindepth 1 -maxdepth 1 -name 'newest-*' -printf '%f %l\n' >"${work}/records"
  sort --numeric-sort --key=1.8 --output="${work}/records" -- "${work}/records"
  last=$(tail --lines=1 -- "${work}/records")
  printf '%s' "${last#newest-}"
}

next_serial() {
  local n serial toplevel highest newest
  highest=$(last_written)
  read -r highest newest <<<"${highest:-0}"
  for n in "${!MONAD_ESPS[@]}"; do
    "${MONAD_SEAL}" --esp "${MONAD_ESPS[n]}" --slots --on-trial >"${work}/slots"
    while read -r _ serial toplevel; do
      if ((serial > highest)); then
        highest=${serial}
        newest=${toplevel}
      elif ((serial == highest)) && [[ ${toplevel} != "${newest}" ]]; then
        newest=
      fi
    done <"${work}/slots"
  done
  if [[ ${newest} == "${version}" ]]; then
    printf '%s' "${highest}"
  else
    printf '%s' "$((highest + 1))"
  fi
}

mounted() {
  findmnt --mountpoint "${MONAD_ESPS[${1}]}" >/dev/null
}

write() {
  local -r n=${1} serial=${2}
  "${MONAD_SEAL}" --esp "${MONAD_ESPS[n]}" --serial "${serial}" --label "monadOS ${n}" \
    --bootspec "${version}/boot.json"
}

try() {
  local -r n=${1}
  "${MONAD_SEAL}" --esp "${MONAD_ESPS[n]}" --serial "$((serial + 1))" \
    --bootspec "${trial}/boot.json" --base "${version}/boot.json" trial
}

root() {
  local -r n=${1}
  local slot serial toplevel newest=0
  "${MONAD_SEAL}" --esp "${MONAD_ESPS[n]}" --slots ${2:+"${2}"} >"${work}/slots"
  while read -r slot serial toplevel; do
    if [[ ${slot} != trial ]]; then
      ((serial <= newest)) || newest=${serial}
    elif ((serial <= newest)); then
      continue
    fi
    ln --symbolic --force --no-dereference -- "${toplevel}" "${roots}/${n}-${slot}"
  done <"${work}/slots"
  sync --file-system -- "${roots}"
}

forget_retired() {
  local -r n=${1}
  local floor slot
  [[ -f ${roots}-floor ]] || return 0
  floor=$(<"${roots}-floor")
  "${MONAD_SEAL}" --esp "${MONAD_ESPS[n]}" --serial "${floor}" retire
  for slot in a b trial; do
    [[ -d ${MONAD_ESPS[n]}/monados/${slot} ]] || rm --force -- "${roots}/${n}-${slot}"
  done
}

forget_entries() {
  local line
  efibootmgr >"${work}/entries"
  while IFS= read -r line; do
    if [[ ${line} =~ ^Boot([0-9A-F]{4})[*\ ]\ monadOS\ ([0-9]+)([[:space:]]|$) ]] \
      && [[ -z ${written[BASH_REMATCH[2]]:-} ]]; then
      efibootmgr --bootnum "${BASH_REMATCH[1]}" --delete-bootnum >/dev/null
    fi
  done <"${work}/entries"
}

forget_older() {
  local file
  find "${roots}" -mindepth 1 -maxdepth 1 -name 'newest-*' ! -name "newest-${1}" >"${work}/older"
  [[ -s ${work}/older ]] || return 0
  while IFS= read -r file; do
    rm --force -- "${file}"
  done <"${work}/older"
  sync --file-system -- "${roots}"
}

forget_roots() {
  local file name
  find "${roots}" -mindepth 1 -maxdepth 1 >"${work}/roots"
  while IFS= read -r file; do
    name=${file##*/}
    if [[ ${name} =~ ^(0|[1-9][0-9]*)-(a|b|trial)$ ]]; then
      [[ -z ${MONAD_ESPS[BASH_REMATCH[1]]:-} ]] || continue
    elif [[ ${name} == "newest-${serial}" ]]; then
      continue
    fi
    rm --force -- "${file}"
  done <"${work}/roots"
  sync --file-system -- "${roots}"
}

compare() {
  local -r n=${1} record=${2}
  local serial toplevel
  "${MONAD_SEAL}" --esp "${MONAD_ESPS[n]}" --slots >"${work}/slots"
  sort --numeric-sort --reverse --key=2 --output="${work}/slots" -- "${work}/slots"
  while read -r _ serial toplevel; do
    if [[ "${serial} ${toplevel}" == "${record}" ]]; then
      printf 'in line'
      return 0
    fi
    if ((serial >= ${record%% *})) || [[ ! -e ${toplevel} ]]; then
      printf 'foreign %d %s' "${serial}" "${toplevel}"
      return 0
    fi
  done <"${work}/slots"
  printf 'older'
}

holds_store() {
  local store part disk name member below state slot degraded
  store=$(findmnt --noheadings --nofsroot --output SOURCE --target "${roots}")
  part=$(findmnt --noheadings --output SOURCE --mountpoint "${MONAD_ESPS[${1}]}")
  disk=$(lsblk --noheadings --nodeps --output PKNAME -- "${part}")
  lsblk --noheadings --raw --inverse --output KNAME -- "${store}" >"${work}/stack"
  while read -r name; do
    [[ ! -d ${MONAD_BLOCKS}/${name}/md ]] || find "${MONAD_BLOCKS}/${name}/md" -maxdepth 1 -name 'dev-*'
  done <"${work}/stack" >"${work}/members"
  if [[ ! -s ${work}/members ]]; then
    ((${#MONAD_ESPS[@]} == 1)) || die "${EX_SOFTWARE}" "no md array holds ${roots}, so nothing says which disks hold the store whole"
    printf 'whole'
    return 0
  fi
  while read -r member; do
    below=$(lsblk --noheadings --raw --inverse --output KNAME -- "/dev/${member##*/dev-}") || continue
    [[ $'\n'${below}$'\n' == *$'\n'"${disk}"$'\n'* ]] || continue
    state=$(<"${member}/state")
    slot=$(<"${member}/slot")
    degraded=$(<"${member%/*}/degraded")
    if [[ ${state} == *in_sync* || "${state} ${slot} ${degraded}" == *"spare none 0" ]]; then
      printf 'whole'
      return 0
    fi
  done <"${work}/members"
}

held_by() {
  local held=''
  if [[ -f ${MONAD_ESPS[${1}]}/monados/turn ]]; then
    held=$(grub-editenv "${MONAD_ESPS[${1}]}/monados/turn" list) || held=
  fi
  printf '\n%s\n.' "${held}"
}

turn_of() {
  local held
  held=$(held_by "${1}")
  held=${held#*turn=}
  held=${held%%$'\n'*}
  [[ ${held} =~ ^-?[0-9]{1,10}$ ]] || held=0
  printf '%d\n' "${held}"
}

clock_of() {
  local held
  held=$(held_by "${1}")
  if [[ ${held} == *$'\n'clock=lost$'\n'* ]]; then printf 'lost'; fi
}

note_choice() {
  local n state turn word
  case ${choice} in
    menu) word=noted ;;
    kept) word=kept ;;
    *) return 0 ;;
  esac
  for n in "${!MONAD_ESPS[@]}"; do
    [[ -e ${MONAD_DEVICES[n]} ]] || continue
    mounted "${n}" || return 0
    state=$(holds_store "${n}")
    turn=$(turn_of "${n}")
    [[ ${state} != whole || ${turn} == "${1}" ]] || return 0
  done
  printf '%s\n' "${word}" >>"${MONAD_NOTES}"
}

note_undated() {
  local n state clock
  : >"${MONAD_NOTES}"
  for n in "${!MONAD_ESPS[@]}"; do
    mounted "${n}" || continue
    state=$(holds_store "${n}")
    clock=$(clock_of "${n}")
    [[ ${state} == whole || -z ${clock} ]] || printf 'undated %s\n' "${MONAD_ESPS[n]}" >>"${MONAD_NOTES}"
  done
}

highest_turn() {
  local n state turn highest=''
  for n in "${!MONAD_ESPS[@]}"; do
    mounted "${n}" || continue
    state=$(holds_store "${n}")
    [[ ${state} == "${1}" ]] || continue
    turn=$(turn_of "${n}")
    if [[ -z ${highest} ]] || ((turn > highest)); then
      highest=${turn}
    fi
  done
  printf '%d\n' "${highest:-0}"
}

away() {
  local n state=whole
  for n in "${!MONAD_ESPS[@]}"; do
    if mounted "${n}"; then
      state=$(holds_store "${n}")
    else
      state=
    fi
    [[ ${state} == whole ]] || break
  done
  [[ ${state} == whole ]] || printf 'away'
}

number_start() {
  local clock='' out others last turn
  note_undated
  others=$(highest_turn '')
  turn=$(highest_turn whole)
  turn=${turn#-}
  out=$(away)
  if [[ -n ${out} ]]; then
    last=$(stat --format=%Y -- "${roots}/newest-${1%% *}")
    if ((turn < others)); then turn=${others}; fi
    if ((started < last || started < turn)); then
      clock=lost
      printf 'clock %d\n' "$((last > turn ? last : turn))" >>"${MONAD_NOTES}"
    fi
    turn=$((turn + 1))
    if ((turn < started)); then turn=${started}; fi
  fi
  if [[ ${choice} == menu ]]; then turn=-$((${others#-} + 1)); fi
  printf '%d %s %s\n' "${turn}" "${choice:-none}" "${clock}" >"${MONAD_TURN}"
}

write_turn() {
  local -r file=${MONAD_ESPS[${1}]}/monados/turn turn=${2} clock=${3:-}
  mkdir --parents -- "${file%/*}"
  rm --force -- "${file}.new"
  grub-editenv "${file}.new" create
  grub-editenv "${file}.new" set "turn=${turn}" ${clock:+"clock=${clock}"}
  sync -- "${file}.new"
  mv --force -- "${file}.new" "${file}"
  sync --file-system -- "${MONAD_ESPS[${1}]}"
}

take_turn() {
  local clock held lost taken='' turn
  [[ ! -s ${MONAD_TURN} ]] || read -r turn taken clock <"${MONAD_TURN}"
  if [[ ${taken} != "${choice:-none}" ]]; then
    number_start "${2}"
    read -r turn taken clock <"${MONAD_TURN}"
  fi
  held=$(turn_of "${1}")
  lost=$(clock_of "${1}")
  if [[ "${held} ${lost}" != "${turn} ${clock}" ]]; then
    write_turn "${1}" "${turn}" "${clock}"
  fi
  note_choice "${turn}"
}

refuse_foreign() {
  local -r n=${1} record=${2}
  local state held look switch="nh os switch --continue-on-activation-failure"
  state=$(compare "${n}" "${record}")
  [[ ${state} == foreign* ]] || return 0
  state=${state#* }
  printf '%s: disk %d is left alone: %s holds %s, which this system did not write, so that disk has worked without the others.\n' \
    "${PROGRAM_NAME}" "${n}" "${MONAD_ESPS[n]}" "${state#* }" >&2
  look="To look for its data, restart and choose the last line of the menu, Files missing or old? Start from one disk: if it does not start, they are already gone."
  held=$(holds_store "${n}")
  if [[ ${held} == whole ]]; then
    die "${EX_SOFTWARE}" "before any restart, choose. ${look} To give them up, type ${switch}."
  fi
  die "${EX_SOFTWARE}" "a restart starts the other disks, if their monad-boot-align services ended well. Nothing more to do until that disk is back in the mirror, or replaced. ${look}"
}

refuse_unknown() {
  local -r n=${1} esp=${MONAD_ESPS[${1}]} record=${2}
  local device listed
  refuse_foreign "${n}" "${record}"
  listed=$(wc --lines <"${work}/slots")
  ((listed < 2)) || return 0
  device=$(findmnt --noheadings --output SOURCE --mountpoint "${esp}")
  if ! dd if="${device}" of=/dev/null bs=1M iflag=direct status=none \
    || ! ls -l --recursive -- "${esp}" >"${work}/names"; then
    die "${EX_SOFTWARE}" "disk ${n} is left alone: ${esp} cannot be read, and nothing was written to it. It may hold a version that this system did not write, and a switch may write over it. Check its cable and its port, then restart. If it still does not read, replace the disk."
  fi
  refuse_foreign "${n}" "${record}"
}

take_lock() {
  flock --timeout 300 "${lock}" || die "${EX_SOFTWARE}" "another run has held ${roots} for 5 minutes"
}

align() {
  local n record state target='' sources=()
  for n in "${!MONAD_ESPS[@]}"; do
    [[ ${MONAD_ESPS[n]} != "${partition}" ]] || target=${n}
  done
  [[ -n ${target} ]] || die "${EX_USAGE}" "${partition} is no partition of this server"
  mounted "${target}" || die "${EX_SOFTWARE}" "${partition} is not mounted"
  record=$(last_written)
  [[ -n ${record} ]] || die "${EX_SOFTWARE}" "${roots} does not say which version was written last: switch to one"
  [[ -n ${waiting} || ${choice} == menu ]] || refuse_unknown "${target}" "${record}"
  state=$(holds_store "${target}")
  if [[ ${state} != whole ]]; then
    [[ -n ${waiting} ]] || printf '%s: disk %d waits until md holds the store whole on it: /proc/mdstat says how far it is\n' "${PROGRAM_NAME}" "${target}"
    waiting=true
    return 0
  fi
  take_turn "${target}" "${record}"
  [[ -z ${waiting} && ${choice} != menu ]] || refuse_unknown "${target}" "${record}"
  for n in "${!MONAD_ESPS[@]}"; do
    [[ ${n} == "${target}" ]] || sources+=("${n}")
  done
  for n in "${sources[@]}" "${target}"; do
    mounted "${n}" || continue
    state=$(compare "${n}" "${record}")
    if [[ ${state} == "in line" ]] \
      && "${MONAD_SEAL}" --esp "${partition}" --from "${MONAD_ESPS[n]}" --label "monadOS ${target}"; then
      forget_retired "${target}"
      root "${target}" --on-trial
      forget_older "${record%% *}"
      exit 0
    fi
  done
  root "${target}" --on-trial
  die "${EX_SOFTWARE}" "disk ${target} lacks a whole copy of ${record#* }, the last version written, or of the one before, and no mounted partition gave one: switch to a new version, by nh os switch --continue-on-activation-failure"
}

retire_from() {
  write_turn "${1}" "${2}"
  forget_retired "${1}"
  sync --file-system -- "${MONAD_ESPS[${1}]}"
  sync --file-system -- "${roots}"
}

retire() {
  local n record state turn others list='' status=0 here=() out=() later=()
  record=$(last_written)
  [[ -n ${record} ]] || die "${EX_SOFTWARE}" "${roots} does not say which version was written last: switch to one"
  for n in "${!MONAD_ESPS[@]}"; do
    if ! mounted "${n}"; then
      out[n]="${MONAD_DEVICES[n]}, for ${MONAD_ESPS[n]}, is not mounted"
      later[n]="Once it is connected and the server restarts"
      continue
    fi
    state=$(holds_store "${n}")
    if [[ ${state} != whole ]]; then
      out[n]="md does not hold the store whole on it, as sudo monad-disks status says"
      later[n]="Once md does, at the next start if not before"
      continue
    fi
    state=$(compare "${n}" "${record}")
    if [[ ${state} != "in line" ]] || ! "${MONAD_SEAL}" --esp "${MONAD_ESPS[n]}" --serial "${record%% *}" whole; then
      out[n]="it does not hold ${record#* } whole"
      later[n]="At the next start"
      continue
    fi
    here+=("${n}")
  done
  ((${#here[@]} > 0)) || die "${EX_SOFTWARE}" "no disk here holds ${record#* }, the last version written, whole: nothing was retired. Switch to a new version, then type this again"
  turn=$(highest_turn whole)
  others=$(highest_turn '')
  if ((turn < others)); then turn=${others}; fi
  printf -v state '%(%s)T' -1
  turn=$((turn + 1 > state ? turn + 1 : state))
  printf '%s\n' "${record%% *}" >"${roots}-floor.new"
  sync -- "${roots}-floor.new"
  mv --force -- "${roots}-floor.new" "${roots}-floor"
  sync --file-system -- "${roots}"
  for n in "${here[@]}"; do
    retire_from "${n}" "${turn}" &
    if wait "$!"; then
      list+="${list:+ and }disk ${n}"
    else
      status=${EX_SOFTWARE}
      out[n]="it failed, and the error above says why"
      later[n]="At the next start"
    fi
  done
  for n in "${!out[@]}"; do
    printf '%s: warning: disk %d is left out: %s. %s, monad-boot-align-%d takes the older versions from it, or systemctl --failed names it. If the disk is lost for good, put a new one in its place: monad-disks --help says how.\n' \
      "${PROGRAM_NAME}" "${n}" "${out[n]}" "${later[n]}" "${n}" >&2
  done
  [[ -z ${list} ]] \
    || printf '%s: from now on only %s starts from %s. Any other disk that was ever in this server may still start an older version: never start the server from it.\n' \
      "${PROGRAM_NAME}" "${record#* }" "${list}" >&2
  exit "${status}"
}

mkdir --parents -- "${roots}" "${MONAD_LOCK%/*}"
(umask 0077 && : >>"${MONAD_LOCK}")
exec {lock}<"${MONAD_LOCK}"
take_lock
waiting=
choice=
started=0
if [[ -f ${MONAD_CHOICE} ]]; then
  choice=$(<"${MONAD_CHOICE}")
  started=$(stat --format=%Y -- "${MONAD_CHOICE}")
fi
if [[ -n ${retiring} ]]; then
  retire
fi
while [[ -n ${partition} ]]; do
  align
  flock --unlock "${lock}"
  sleep 10
  take_lock
done

read_disks
serial=$(next_serial)
ln --symbolic --force --no-dereference -- "${version}" "${roots}/newest-${serial}"
sync --file-system -- "${roots}"
written=()
later=()
for n in "${!MONAD_ESPS[@]}"; do
  state=missing
  if mounted "${n}"; then
    state=failed
    holds_store "${n}" >"${work}/held" &
    wait "$!" && state=$(<"${work}/held")
  fi
  if [[ ${state} == whole ]] && write "${n}" "${serial}"; then
    written[n]=true
  elif [[ -z ${state} ]]; then
    later[n]="once md does"
    printf '%s: warning: disk %d is left out: md does not hold the store whole on it, so alone it could not start this version. sudo monad-disks status says how it is.\n' \
      "${PROGRAM_NAME}" "${n}" >&2
  elif [[ ${state} == missing ]]; then
    later[n]="once it is mounted there again"
    printf '%s: warning: disk %d is left out: %s, for %s, is not mounted.\n' \
      "${PROGRAM_NAME}" "${n}" "${MONAD_DEVICES[n]}" "${MONAD_ESPS[n]}" >&2
  else
    later[n]="once that is mended, at the next start"
    printf '%s: warning: disk %d is left out: %s, for %s, failed, and the error above says why.\n' \
      "${PROGRAM_NAME}" "${n}" "${MONAD_DEVICES[n]}" "${MONAD_ESPS[n]}" >&2
  fi
done
((${#written[@]} > 0)) || die "${EX_SOFTWARE}" "no disk took ${version}: the server starts what it started before. Mend what is named above, then switch again"
for n in "${!later[@]}"; do
  printf '%s: warning: disk %d: %s, monad-boot-align-%d writes this version there, or says why not.\n' \
    "${PROGRAM_NAME}" "${n}" "${later[n]}" "${n}" >&2
done
install --directory --mode=0700 -- "${MONAD_STATE}"
printf '%s\n' "${version}" >>"${MONAD_STATE}/kept"
rm --force -- "${MONAD_STATE}/waits"

tried=()
if [[ -n ${trial} ]]; then
  for n in "${!written[@]}"; do
    if try "${n}"; then
      tried[n]=true
      printf '%s\n' "${trial}" >"${MONAD_STATE}/waits"
    else
      printf '%s: warning: disk %d holds no trial of %s: when it alone is left, %s starts.\n' \
        "${PROGRAM_NAME}" "${n}" "${trial}" "${version}" >&2
    fi
  done
fi

unended="the new version is on the disks, but this did not end, as the error above says: type the same command again"
find "${roots}" -mindepth 1 -maxdepth 1 -name '*-trial' -delete
for n in "${!MONAD_ESPS[@]}"; do
  if mounted "${n}"; then
    root "${n}" "${written[n]:+${trial:+--on-trial}}"
  fi
done
forget_roots
forget_entries
if [[ -z ${trial} ]]; then
  printf '%s: %s is written for good: each restart starts it from now on.\n' "${PROGRAM_NAME}" "${version}" >&2
  exit 0
fi
((${#tried[@]} > 0)) || die "${EX_SOFTWARE}" "no disk took ${trial}: the server starts ${version}"
printf '%s: %s starts once at the next restart, on trial: after that %s starts again, unless you confirm it. When the server can restart, type:\n  sudo systemctl reboot\n' \
  "${PROGRAM_NAME}" "${trial}" "${version}" >&2
