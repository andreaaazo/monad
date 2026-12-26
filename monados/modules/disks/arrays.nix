# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  disks,
  fast,
  lib,
  screen ? "/dev/kmsg",
  silent ? "/run/monad-disks-silent",
  system,
}:
let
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
  declare -A asked=() mute=() said=() used=()

  say() {
    echo "<3>monad-disks: $1." >>${screen} || true
  }

  ask() {
    udevadm wait --timeout=60 "$leg"
    monad-disk-answers "$leg"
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
    say "waiting up to 90 seconds for ''${late% }. Leave the server on${several ": it then starts without"}"
  }

  for leg in "''${legs[@]}"; do
    leg=$leg timeout --signal=KILL 90 "$BASH" -o errexit -c ask >"$RUNTIME_DIRECTORY/''${leg##*/}" &
    asked[$leg]=$!
  done
  remind 2>/dev/null &
  reminder=$!

  for leg in "''${legs[@]}"; do
    status=0
    wait "''${asked[$leg]}" || status=$?
    if ((status == 0)); then
      said[$leg]=$(<"$RUNTIME_DIRECTORY/''${leg##*/}")
    elif ((status == 137)); then
      mute[''${disks[$leg]}]=yes
    fi
  done
  kill "$reminder" 2>/dev/null || true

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

  start_alone() {
    local leg
    for leg in "$@"; do
      if mdadm --assemble --run --name=system /dev/md/system "$leg"; then return; fi
    done
    return 1
  }

  find_placed ${toString system}
  system=("''${placed[@]}")
  ${lib.optionalString (fast != [ ]) ''
    find_placed ${toString fast}
    fast=("''${placed[@]}")
  ''}

  for disk in "''${names[@]}"; do
    if [[ -n ''${used[$disk]:-} ]]; then
      echo "$disk used" >>${silent}
      say "$disk gave no answer in 90 seconds on a part of it: this start uses the rest, which no other disk holds, so leave it in"
    elif [[ -n ''${mute[$disk]:-} ]]; then
      echo "$disk out" >>${silent}
      say "$disk gave no answer in 90 seconds${out}"
    fi
  done

  if ((''${#system[@]} == 0)); then
    say "no disk that answers holds the system: the server does not start, and tries again by itself"
    exit 1
  fi
  mdadm --assemble --run --name=system /dev/md/system "''${system[@]}" || start_alone "''${system[@]}"
  ${lib.optionalString (fast != [ ]) ''
    ((''${#fast[@]} > 0))
    mdadm --assemble --name=fast /dev/md/fast "''${fast[@]}"
  ''}
''
