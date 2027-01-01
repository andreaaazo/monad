# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, pkgs }:
let
  copy = pkgs.writeShellScript "copy" ''
    echo "$*" >> asked
    printf '%b' "$SAYS" >&2
    [[ $ENDS != slow ]] || { ${lib.getExe' pkgs.coreutils "sleep"} 6; exit 0; }
    [[ $ENDS != KILL ]] || kill -KILL "$$"
    exit "$ENDS"
  '';

  util-linux = pkgs.symlinkJoin {
    name = "util-linux";
    paths = [
      (pkgs.writeShellScriptBin "findmnt" ''
        [[ $* == "--source /dev/sda1" ]] || exit 9
        [[ -n $MOUNTED ]]
      '')
      (pkgs.writeShellScriptBin "lsblk" ''
        [[ $* == "--noheadings --raw --output UUID /dev/sda1" ]] || exit 9
        printf '%b' "$UUIDS"
      '')
    ];
  };

  stick = import ./stick.nix {
    inherit lib;
    pkgs = pkgs // {
      inherit util-linux;
    };
    config = {
      monad = {
        folder = {
          inherit copy;
          enable = true;
          state = "/state";
        };
        nix.repository = "/folder";
        users.name = "alice";
      };
      systemd.package = pkgs.systemd;
    };
  };

  step = lib.head (
    lib.splitString " " (
      lib.removePrefix "-"
        stick.config.content.systemd.services."monad-folder-stick@".serviceConfig.ExecStart
    )
  );
in
pkgs.runCommand "test-folder-stick" { } ''
  export ENDS SAYS MOUNTED UUIDS RUNTIME_DIRECTORY=$PWD/run
  start="The folder of your machines"
  more=$'\nTo see all that it said, type: journalctl --unit unit@sda1'

  known() {
    UUIDS=$2
    local known=no
    ! ${step} known /dev/sda1 || known=yes
    if [[ $known != "$1" ]]; then
      printf 'a stick with the UUIDs %s: known %s, not %s\n' "$UUIDS" "$known" "$1" >&2
      exit 1
    fi
  }
  says() {
    local -r name=$1 expected=$2
    local said
    said=$(<run/line.txt)
    if [[ $said != "$expected" ]]; then
      printf 'after %s a terminal says:\n%s\nnot:\n%s\n' "$name" "$said" "$expected" >&2
      exit 1
    fi
  }
  copies() {
    rm --recursive --force run
    mkdir run
    ENDS=$1 SAYS=$2 MOUNTED=''${3-}
    ${step} copies "$PWD/place" unit@sda1
    says "the start" "$start is being copied on the stick: leave it in."
    ${step} ends /dev/sda1
  }

  mkdir devices place
  touch devices/stick-1a2b-3c4d.json devices/stick-.json
  known yes '1A2B-3C4D\n'
  known no '1A2B-3C4E\n'
  known no '\n'
  known no ""
  known no '1A2B-3C4D\n1A2B-3C4D\n'

  whole="$start is whole on the stick: take it out, and keep it away from this PC."
  made="The copy is whole, in:\\n  $PWD/place/machines-new.age\\nUnmount the stick\\n"
  touch place/machines-new.age place/machines.key.age
  copies 0 "$made"
  says "a copy" "$whole"
  [[ $(<asked) == "$PWD/place" ]]
  touch place/machines-other.age
  copies 0 "$made  '$PWD/place/machines-other.age'\\n"
  says "a copy beside one of another PC" "$whole"$'\nIt also holds a copy that this PC does not know, and that may be newer. Delete it only once your folder holds all that it does: machines-other.age'
  rm place/machines-other.age
  copies slow "$made"
  says "a slow stick" "$whole"
  edit="This folder holds an edit that is not in the copy: hosts/web/host.nix. Do what a new terminal says of it, or wait two minutes if it says nothing, and copy again."
  copies 0 "$made$edit\\n"
  says "an edit that waits" "$whole"$'\n'"$edit"
  copies 0 "$made" yes
  says "a stick in use" "The stick is still in use. Before you take it out, type: sudo umount /dev/sda1"
  copies 65 'copy: error: why' yes
  says "a refusal on a stick in use" "The stick is still in use. Before you take it out, type: sudo umount /dev/sda1"$'\n'"$start was not copied on the stick: why$more"
  copies 65 'nix: error: x\ncopy: error: a key is in this folder:\n./a\033[2Jb\nMove it out.\n'
  says "a refusal" "$start was not copied on the stick: a key is in this folder:"$'\n./a?[2Jb\nMove it out.'"$more"
  copies 65 'tar: gone'
  says "a program that failed" "$start was not copied on the stick: tar: gone$more"
  copies KILL ""
  says "a copy that was killed" "$start was not copied on the stick: it ended with 137$more"
  copies 124 ""
  says "five minutes" "$start was not copied on the stick: it took more than five minutes$more"
  rm --recursive run
  mkdir run
  ${step} ends /dev/sda1
  says "a step that was killed" "$start was not copied on the stick: it was stopped before its end."
  touch "$out"
''
