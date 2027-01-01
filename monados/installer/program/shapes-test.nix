# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  lib,
  nixosSystem,
  pkgs,
  slices,
}:
let
  shapes = map (line: map (lib.splitString " ") (lib.splitString " | " line)) (
    lib.splitString "\n" (lib.fileContents ./internal/layout/testdata/shapes.txt)
  );

  device = index: "/dev/disk/by-id/disk-${toString index}";

  copy = disk: if lib.length disk == 5 then lib.toInt (lib.last disk) else null;

  layoutOf =
    settings: disks:
    let
      partner = lib.lists.findFirstIndex (disk: copy disk != null) null disks;
    in
    {
      alone = lib.length disks == 1;
      disks = lib.imap0 (index: disk: {
        device = device index;
        type = lib.elemAt disk 0;
        set = lib.elemAt disk 2;
      }) disks;
      fastStack = lib.head settings;
      partner = if partner == null then null else device partner;
      partnerSize = if partner == null then null else copy (lib.elemAt disks partner);
      stick = "5d4b1808-be76-774d-88af-03c4c3a41761";
      systemSize = lib.toInt (lib.last settings);
    };

  cut =
    shape:
    let
      settings = lib.elemAt shape 1;

      disks = lib.drop 2 shape;

      built = nixosSystem {
        modules = [
          slices
          {
            _file = toString ./shapes-test.nix;
            hardware.facter.report = {
              version = 1;
              system = "x86_64-linux";
              hardware.cpu = [ { features = [ "aes" ]; } ];
            };
            monad.disks = {
              enable = true;
              server = layoutOf settings disks;
            };
          }
        ];
      };

      made =
        (builtins.fromJSON built.config.environment.etc."monad-disks/layout.json".text)
        .disks;
    in
    lib.zipListsWith (
      disk: held:
      "cut "
      + lib.escapeShellArgs [
        (toString (lib.head shape))
        (lib.elemAt disk 1)
        held.table
        (toString ([ 4096 ] ++ lib.tail settings ++ lib.drop 3 disk))
      ]
    ) disks made;
in
pkgs.runCommand "test-installer-shapes"
  { nativeBuildInputs = [ pkgs.gptfdisk ]; }
  ''
    cut() {
      truncate --size="$2" disk
      sgdisk --pretend $3 --print disk | tee made
      found=$(awk '/^ +[0-9]/ { print ($3 + 1 - $2) / 2048 }' made | xargs)
      rm disk
      if [[ $found != "$4" ]]; then
        echo "$1: a disk of $2 bytes is cut in $found MiB, not in $4" >&2
        exit 1
      fi
    }
    ${lib.concatLines (lib.concatMap cut shapes)}
    touch $out
  ''
