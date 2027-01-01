# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, pkgs }:
let
  clear = pkgs.callPackage ./clear.nix {
    lvm2 = pkgs.writeShellScriptBin "dmsetup" "[[ $1 != load || ! -v HELD ]]";
    systemd = pkgs.writeShellScriptBin "udevadm" "";
    util-linux = pkgs.symlinkJoin {
      name = "false-disks";
      paths = [
        (pkgs.writeShellScriptBin "findmnt" "exit 1")
        (pkgs.writeShellScriptBin "swapoff" ''
          ! grep --quiet --fixed-strings --line-regexp -- "$*" off && echo "$*" >>off
        '')
        (pkgs.writeShellScriptBin "lsblk" ''
          case $* in
            *--fs*) echo photo ;;
            *--inverse*) echo "''${ABOVE:-''${!#}} disk " ;;
            *)
              cat listed
              [[ ! -e left ]] || mv left listed
              ;;
          esac
        '')
        (pkgs.writeShellScriptBin "wipefs" ''
          echo "$*" >>wiped
          [[ "$*" != *"''${BREAKS:-none}" ]]
        '')
      ];
    };
  };
in
pkgs.runCommand "test-disk-clear" { } ''
  disk=$PWD/disk

  fail() {
    printf 'monad-disk-clear: %s; it said:\n%s\n' "$1" "$(<said)" >&2
    exit 1
  }
  ends() {
    local -r expected=$1 told=$2
    local found=0
    shift 2
    printf '%s disk \n%s-part1 part \n%s-part2 part \n' "$disk" "$disk" "$disk" >listed
    [[ -z ''${TWICE-} ]] || printf '%s\n' "$TWICE" "$TWICE" >>listed
    rm --force wiped left
    : >off
    [[ -z ''${LEFT-} ]] || echo "$LEFT" >left
    truncate --size=1M "$disk"
    env "$@" ${lib.getExe clear} "$disk" /dev/md/none /dev/mapper/none 2>said || found=$?
    [[ $found == "$expected" ]] || fail "with [$*] it exits $found, not $expected"
    if [[ $expected == 117 ]]; then
      [[ ! -e wiped ]] || fail "with [$*] it wipes: $(<wiped)"
      grep --quiet --fixed-strings -- "$told, then start again." said || fail "it does not say: $told"
    else
      ! grep --quiet 'Nothing was erased' said || fail "with [$*] it says that nothing was erased"
    fi
  }

  restart='Restart the machine that has these disks'

  ends 0 ""
  [[ $(grep --count photo said) == 2 ]] || fail 'it does not show the disks before and after'
  diff - wiped <<<"--all -- $disk-part2 $disk-part1
  --all --force -- $disk-part2 $disk-part1 $disk" || fail 'it wipes in another order'
  ends 1 "" BREAKS="$disk-part1"
  ends 1 "" BREAKS=" $disk"
  ends 117 "a part of $disk is still in use. Nothing was erased. $restart" HELD=1
  LEFT="$disk part /home" ends 117 "$disk is still in use. Nothing was erased. $restart"
  LEFT="/dev/bcache0 disk " ends 117 "/dev/bcache0 is still open. Nothing was erased. $restart"
  ends 117 " is on /dev/other too, which stays. Nothing was erased. Erase that disk too, or detach it" ABOVE=/dev/other
  LEFT="$disk disk " TWICE="/dev/md9 raid1 [SWAP]" ends 0 ""
  diff - off <<<"-- /dev/md9" || fail 'it does not turn off once the swap that it meets twice'
  touch "$out"
''
