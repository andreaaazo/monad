# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  behind ? "/run/monad-disks-behind",
  chosen,
  disks,
  fast,
  ids ? "/dev/disk/by-partuuid",
  lib,
  ran ? "/run/monad-disks-ran",
  screen ? "/dev/kmsg",
  silent ? "/run/monad-disks-silent",
  system,
  words ? "/proc/cmdline",
}:
let
  seconds = toString 90;

  several = lib.optionalString (lib.length disks > 1);

  out = several (
    ": this start leaves it out, and changes nothing on it. Once it answers, "
    + "sudo systemctl restart monad-disks-return.service brings it back, or its journal says why not"
  );
in
''
  names=(${toString (map (disk: disk.device) disks)})
  legs=(${toString (lib.concatMap (disk: disk.legs) disks)})
  declare -A disks=(${
    toString (
      lib.concatMap (disk: map (leg: "[${leg}]=${disk.device}") disk.legs) disks
    )
  })
  declare -A array=() asked=() counter=() mute=() said=() stamp=() state=() used=()

  say() {
    echo "<3>monad-disks: $1." >>${screen} || true
  }

  ask() {
    udevadm wait "$leg"
    monad-disk-answers "$leg"
    dd if="$leg" of="$RUNTIME_DIRECTORY/''${leg##*/}.md" bs=4096 skip=1 count=1 iflag=direct status=none || true
  }
  export -f ask

  remind() {
    sleep 5
    local leg late=
    for leg in "''${legs[@]}"; do
      if [[ $late != *"''${disks[$leg]} "* ]] && kill -0 "''${asked[$leg]}"; then
        late+="''${disks[$leg]} "
      fi
    done
    say "waiting up to ${seconds} seconds for ''${late% }. Leave the server on${several ": it then starts without"}"
  }

  for leg in "''${legs[@]}"; do
    leg=$leg timeout --signal=KILL ${seconds} "$BASH" -o errexit -c ask >"$RUNTIME_DIRECTORY/''${leg##*/}" &
    asked[$leg]=$!
  done
  remind 2>/dev/null &
  reminder=$!

  for leg in "''${legs[@]}"; do
    status=0
    wait "''${asked[$leg]}" || status=$?
    if ((status == 0)); then
      said[$leg]=$(<"$RUNTIME_DIRECTORY/''${leg##*/}")
    elif ((status == 137)) && [[ -e $leg ]]; then
      mute[''${disks[$leg]}]=yes
    fi
  done
  kill "$reminder" 2>/dev/null || true
  for leg in "''${legs[@]}"; do
    if [[ ''${said[$leg]:-} =~ Array\ UUID\ :\ ([0-9a-f:]+) ]]; then array[$leg]=''${BASH_REMATCH[1]}; fi
    if [[ ''${said[$leg]:-} =~ Events\ :\ ([0-9]+) ]]; then counter[$leg]=''${BASH_REMATCH[1]}; fi
    state[$leg]=""
    for word in "Array UUID" "Array State"; do
      if [[ ''${said[$leg]:-} =~ "$word : "([^$'\n']+) ]]; then state[$leg]+="''${BASH_REMATCH[1]};"; fi
    done
    stamp[$leg]=''${state[$leg]}
    for word in "Update Time" Events; do
      if [[ ''${said[$leg]:-} =~ "$word : "([^$'\n']+) ]]; then stamp[$leg]+="''${BASH_REMATCH[1]};"; fi
    done
  done

  find_placed() {
    placed=()
    local leg rest=()
    for leg in "$@"; do
      case ''${said[$leg]:-} in
        *"Device Role : Active device "* | *"Device Role : Replacement device "*)
          if [[ -z ''${mute[''${disks[$leg]}]:-} ]]; then
            placed+=("$leg")
          else
            rest+=("$leg")
          fi
          ;;
        "") echo "$leg is not here, or gives no answer, or its superblock does not read: this start leaves it out" >&2 ;;
        *) echo "$leg says no place in its array: this start leaves it out" >&2 ;;
      esac
    done
    if ((''${#placed[@]} == 0)); then
      placed=("''${rest[@]}")
      for leg in "''${rest[@]}"; do used[''${disks[$leg]}]=yes; done
    fi
  }

  find_alike() {
    local last=$1 leg
    alike=()
    for leg in "$@"; do
      if ((''${counter[$leg]:-0} > ''${counter[$last]:-0})); then last=$leg; fi
    done
    for leg in "$@"; do
      if [[ ''${stamp[$leg]} == "''${stamp[$last]}" ]]; then alike+=("$leg"); fi
    done
  }

  note_behind() {
    local each gap leg near used
    read -r -a used <<<"$1"
    for leg in "''${@:2}"; do
      near=""
      for each in "''${used[@]}"; do
        gap=$((''${counter[$leg]:-0} - ''${counter[$each]:-0}))
        if [[ $leg == "$each" || ''${state[$leg]} != "''${state[$each]}" ]] || ((''${gap#-} > 1)); then
          near=""
          break
        elif ((gap != 0)); then
          near=yes
        fi
      done
      if [[ -n $near ]]; then echo "''${leg##*/} ''${disks[$leg]}" >>${behind} || true; fi
    done
  }

  start_system() {
    mdadm --assemble --run --name=system /dev/md/system "$@"
  }

  start_alone() {
    local last="" leg left=() rest=("$@")
    while ((''${#rest[@]} > 0)); do
      find_alike "''${rest[@]}"
      last=''${last:-''${counter[''${alike[0]}]:-0}}
      if start_system "''${alike[0]}"; then
        half=("''${alike[0]}")
        if ((''${counter[''${alike[0]}]:-0} < last)); then why=alone; fi
        return
      fi
      left=()
      for leg in "''${rest[@]}"; do
        if [[ $leg != "''${alike[0]}" ]]; then left+=("$leg"); fi
      done
      rest=("''${left[@]}")
    done
    return 1
  }

  is_named() {
    local id wanted
    IFS=, read -r -a wanted <<<"$2"
    for id in "''${wanted[@]}"; do
      if [[ ${ids}/$id -ef $1-part1 ]]; then return; fi
    done
    return 1
  }

  may_match() {
    [[ -z $1 || -z $2 || $1 == "$2" ]]
  }

  may_start() {
    if [[ -n $2 ]]; then
      is_named "''${disks[$1]}" "$2"
    else
      may_match "$ours" "''${array[$1]:-}"
    fi
  }

  judge() {
    local file
    answer=""
    (
      cd "$RUNTIME_DIRECTORY"
      timeout --signal=KILL 5 monad-arrays "$@" >answer
    ) || return 1
    while read -r file; do answer+=" $file "; done <"$RUNTIME_DIRECTORY/answer"
  }

  choose() {
    local -A named=()
    local first=0 last=0 leg led="" others=() out=0 picks=() taken=() whole=""
    for leg in "''${system[@]}"; do
      [[ -n ''${counter[$leg]:-} ]] || return 1
      if may_start "$leg" "$1"; then
        named[$leg]=yes
        picks+=("''${leg##*/}.md")
        if ((counter[$leg] > first)); then first=''${counter[$leg]}; fi
      else
        others+=("''${leg##*/}.md")
      fi
    done
    judge "''${picks[@]}" -- "''${others[@]}" || return 1
    for leg in "''${system[@]}"; do
      if [[ $answer == *" ''${leg##*/}.md "* ]]; then taken+=("$leg"); fi
    done
    [[ -n ''${taken[*]} ]] || return 1
    for leg in "''${system[@]}"; do
      if ! may_match "''${array[$leg]:-}" "''${array[''${taken[0]}]:-}"; then continue; fi
      if [[ $answer != *" ''${leg##*/}.md "* ]]; then
        if ((counter[$leg] > out)); then out=''${counter[$leg]}; fi
        continue
      fi
      if [[ -n ''${named[$leg]:-} ]] && ((counter[$leg] == first)); then led=yes; fi
      if ((counter[$leg] > last)); then
        last=''${counter[$leg]} whole=""
        if [[ ''${said[$leg]} =~ Array\ State\ :\ [AR]+\  ]]; then whole=yes; fi
      fi
    done
    if [[ -z $led ]] || { [[ -n $whole ]] && ((out > last)); }; then return 1; fi
    half=("''${taken[@]}")
  }

  all_system=(${toString system})
  find_placed "''${all_system[@]}"
  system=("''${placed[@]}")
  ${lib.optionalString (fast != [ ]) ''
    all_fast=(${toString fast})
    find_placed "''${all_fast[@]}"
    fast=("''${placed[@]}")
  ''}

  for disk in "''${names[@]}"; do
    if [[ -n ''${used[$disk]:-} ]]; then
      echo "$disk used" >>${silent}
      say "$disk gave no answer in ${seconds} seconds on a part of it: this start uses the rest, which no other disk holds, so leave it in"
    elif [[ -n ''${mute[$disk]:-} ]]; then
      echo "$disk out" >>${silent}
      say "$disk gave no answer in ${seconds} seconds${out}"
    fi
  done

  if ((''${#system[@]} == 0)); then
    say "no disk that answers holds the system: the server does not start, and tries again by itself. If it never does, check the cables of its disks. Then turn Secure Boot off, start it from the USB stick of the installer and run installer open, to read what the disks still hold"
    exit 1
  fi
  for leg in "''${legs[@]}"; do
    echo "''${leg##*/} ''${disks[$leg]}"
  done >>${ran} || true
  for leg in "''${system[@]}"${
    lib.optionalString (fast != [ ]) " \"\${fast[@]}\""
  }; do
    [[ -n ''${counter[$leg]:-} && ''${said[$leg]} =~ Update\ Time\ :\ ([^$'\n']+) ]] || continue
    wrote=$(date --date="''${BASH_REMATCH[1]}" +%s) || continue
    echo "''${leg##*/} ''${disks[$leg]} $wrote ''${counter[$leg]}" >>${ran} || true
  done
  usual="" picked=""
  read -r -a words <${words} || true
  for word in "''${words[@]}"; do
    case $word in
      monad.disks=*) usual=''${word#*=} ;;
      monad.disk=*) picked=''${word#*=} ;;
    esac
  done
  ours=""
  for leg in "''${system[@]}"; do
    if [[ -n $usual ]] && is_named "''${disks[$leg]}" "$usual"; then ours=''${array[$leg]:-}; fi
  done
  half=("''${system[@]}") why=mdadm
  if [[ -n $usual ]] && choose "$usual"; then
    why=version
  elif choose ""; then
    why=latest
  fi
  first="''${half[*]}" unheard=""
  if [[ -n $picked ]] && ! choose "$picked"; then
    unheard=yes
  elif [[ "''${half[*]}" != "$first" ]]; then
    why=menu
  fi
  if [[ $why == mdadm ]] || ! start_system "''${half[@]}"; then
    why=mdadm unheard=$picked
    echo "the disks that ran together could not be judged, or did not start: this start takes those that mdadm shows written last by one update, then each alone" >&2
    half=()
    for leg in "''${system[@]}"; do
      if may_start "$leg" ""; then half+=("$leg"); fi
    done
    find_alike "''${half[@]}"
    if ((''${#alike[@]} > 1)) && start_system "''${alike[@]}"; then
      half=("''${alike[@]}")
    else
      start_alone "''${half[@]}"
    fi
  fi
  note_behind "''${half[*]}" "''${system[@]}"
  if [[ -n $unheard ]]; then
    say "the disk chosen in the menu did not start alone: it gives no answer, another disk went on from it, or its data could not be judged. This start chose its disks by itself: if it stops, restart the server"
  fi
  echo "$why" >${chosen} || true
  ${lib.optionalString (fast != [ ]) ''
    declare -A beside=()
    for leg in "''${all_system[@]}"; do beside[''${disks[$leg]}]=''${array[$leg]:-}; done
    mates=() run=(--run)
    for leg in "''${fast[@]}"; do
      if may_match "''${beside[''${disks[$leg]}]}" "''${array[''${half[0]}]:-}"; then
        mates+=("$leg")
      else
        echo "$leg is on a disk whose system is of another array: this start leaves it out" >&2
      fi
    done
    ((''${#mates[@]} > 0))
    for leg in "''${all_fast[@]}"; do
      if [[ -n ''${mute[''${disks[$leg]}]:-} || ''${array[$leg]:-none} != "''${array[''${mates[0]}]:-}" ]]; then run=(); fi
    done
    files=("''${mates[@]##*/}") one="''${array[''${mates[0]}]:-}" together=("''${mates[@]}")
    for leg in "''${mates[@]}"; do
      if [[ ''${array[$leg]:-} != "$one" ]]; then one=""; fi
    done
    if [[ -n $one ]] && ((''${#mates[@]} > 1)); then
      together=()
      if judge "''${files[@]/%/.md}" --; then
        for leg in "''${mates[@]}"; do
          if [[ $answer == *" ''${leg##*/}.md "* ]]; then together+=("$leg"); fi
        done
      fi
      if ((''${#together[@]} == 0)); then
        echo "the fast disks that ran together could not be judged: this start takes those that mdadm shows written last by one update" >&2
        find_alike "''${mates[@]}"
        together=("''${alike[@]}")
      fi
    fi
    note_behind "''${together[*]}" "''${mates[@]}"
    for leg in "''${mates[@]}"; do
      if [[ " ''${together[*]} " != *" $leg "* ]]; then
        echo "$leg: nothing shows that it ran to the end with the fast disks that this start uses, so it is left out" >&2
      fi
    done
    mdadm --assemble "''${run[@]}" --name=fast /dev/md/fast "''${together[@]}"
  ''}
''
