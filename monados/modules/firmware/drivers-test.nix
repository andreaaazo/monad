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
  server =
    cut:
    nixosSystem {
      modules = [
        slices
        {
          _file = toString ./drivers-test.nix;
          hardware.facter.report = {
            version = 1;
            system = "x86_64-linux";
            virtualisation = "none";
          };
          monad.firmware = {
            enable = true;
            server.enable = cut;
          };
        }
      ];
    };

  firmware =
    cut:
    lib.concatMapStringsSep " " (pack: "${pack}/lib/firmware") (
      lib.concatLists (server cut).options.hardware.firmware.definitions
    );

  radiosAndSound = [
    "drivers/bluetooth"
    "drivers/media"
    "drivers/net/wireless"
    "drivers/staging/media"
    "drivers/staging/rtl8723bs"
    "net/wireless"
    "sound"
  ];

  seeded = [
    "drivers/kernel/drivers/net/seeded.ko:=mt7601u.bin"
    "drivers/kernel/drivers/seeded.ko:regulatory.db"
    "drivers/kernel/drivers/staging/seeded.ko:\tAbrcm/seeded.bin"
    "drivers/kernel/net/seeded.ko:intel/sof-ace-tplg/seeded.tplg"
    "drivers/modules.builtin.modinfo:=brcm/seeded.bin"
  ];
in
pkgs.runCommand "test-firmware-drivers"
  {
    expected = lib.concatLines (radiosAndSound ++ seeded);
    passAsFile = [ "expected" ];
  }
  ''
    set -o errexit -o nounset -o pipefail

    names() {
      find "$@" -mindepth 1 \( -xtype d -printf '%P/\n' -o -printf '%P\n' \) \
        | sort --unique
    }
    comm -23 <(names ${firmware false}) <(names ${firmware true}) \
      | awk 'folder && index($0, folder) == 1 { next } { folder = /\/$/ ? $0 : "" } 1' \
      | sed --regexp-extended \
        's/[].+*?(){}|^$\\[]/\\&/g; s#/$#/[[:graph:]]*#' \
      | sed 's/.*/(^|[^[:alnum:]_\/.-]|[^[:print:]][[:print:]]*)(&)$/' >gone

    cp --recursive --no-preserve=mode \
      ${(server true).config.boot.kernelPackages.kernel.modules}/lib/modules/* drivers
    find drivers -name '*.ko.xz' -print0 \
      | xargs --null --max-args=200 --max-procs="$NIX_BUILD_CORES" xz --decompress
    printf '\0firmware=mt7601u.bin\0' >drivers/kernel/drivers/net/seeded.ko
    printf 'regulatory.db\0' >drivers/kernel/drivers/seeded.ko
    printf '\0\tAbrcm/seeded.bin\0' >drivers/kernel/drivers/staging/seeded.ko
    printf '\0intel/sof-ace-tplg/seeded.tplg\0' >drivers/kernel/net/seeded.ko
    printf 'seeded.firmware=brcm/seeded.bin\0' >>drivers/modules.builtin.modinfo

    {
      grep --extended-regexp --file=gone --null-data --only-matching --recursive \
        --text drivers/kernel drivers/modules.builtin.modinfo || [[ $? == 1 ]]
    } | tr '\0\n' '\n ' >asked
    sed --regexp-extended \
      's#^drivers/kernel/(${lib.concatStringsSep "|" radiosAndSound})/.*#\1#' asked \
      | sort --unique >found
    sort "$expectedPath" | diff --unchanged-line-format= \
      --old-line-format='modules/firmware/drivers-test.nix: not found, so a folder leaves the list, and a seeded driver shows that the search is broken: %L' \
      --new-line-format='modules/firmware/server.nix: keep what this driver asks for, %L' \
      - found
    touch "$out"
  ''
