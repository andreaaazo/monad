# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  disks,
  fast,
  lib,
  screen ? "/dev/kmsg",
  system,
}:
''
  legs=(${toString (lib.concatMap (disk: disk.legs) disks)})
  if ! udevadm wait --timeout=5 "''${legs[@]}"; then
    missing=()
    ${lib.concatMapStringsSep "\n  " (
      disk:
      "[[ ${
        lib.concatMapStringsSep " && " (leg: "-e ${leg}") disk.legs
      } ]] || missing+=(${disk.device})"
    ) disks}
    echo "<3>monad-disks: waiting up to a minute for ''${missing[*]:-the disks}. Leave the server on: it then starts without." >${screen} || true
    udevadm wait --timeout=55 "''${legs[@]}" || true
  fi

  find_placed() {
    placed=()
    local leg
    for leg in "$@"; do
      case $(mdadm --examine "$leg") in
        *"Device Role : Active device "* | *"Device Role : Replacement device "*) placed+=("$leg") ;;
        "") echo "$leg is not here, or its superblock does not read: this start leaves it out" >&2 ;;
        *) echo "$leg says no place in its array: this start leaves it out" >&2 ;;
      esac
    done
    ((''${#placed[@]} > 0))
  }

  start_alone() {
    local leg
    for leg in "$@"; do
      if mdadm --assemble --run --name=system /dev/md/system "$leg"; then return; fi
    done
    return 1
  }

  find_placed ${toString system}
  mdadm --assemble --run --name=system /dev/md/system "''${placed[@]}" || start_alone "''${placed[@]}"
  ${lib.optionalString (fast != [ ]) ''
    find_placed ${toString fast}
    mdadm --assemble --name=fast /dev/md/fast "''${placed[@]}"
  ''}
''
