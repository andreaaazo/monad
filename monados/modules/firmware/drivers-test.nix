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
  system =
    firmware:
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
          monad = { inherit firmware; };
        }
      ];
    };

  foldersOf =
    firmware:
    lib.concatMapStringsSep " " (pack: "${pack}/lib/firmware") (
      lib.concatLists (system firmware).options.hardware.firmware.definitions
    );

  pc.enable = true;

  server = pc // {
    server.enable = true;
  };

  cards = [
    "drivers/accel/qaic"
    "drivers/bus/mhi"
    "drivers/net/ethernet/marvell/prestera"
    "drivers/net/ethernet/mellanox/mlxsw"
  ];

  radiosAndSound = [
    "drivers/bluetooth"
    "drivers/media"
    "drivers/net/wireless"
    "drivers/staging/media"
    "drivers/staging/rtl8723bs"
    "net/wireless"
    "sound"
  ];

  seeded = rec {
    pc = [ "drivers/kernel/drivers/nfc/seeded.ko:qcom/seeded.bin" ];
    server = pc ++ [
      "drivers/kernel/drivers/net/seeded.ko:=mt7601u.bin"
      "drivers/kernel/drivers/seeded.ko:regulatory.db"
      "drivers/kernel/drivers/staging/seeded.ko:\tAbrcm/seeded.bin"
      "drivers/kernel/net/seeded.ko:intel/sof-ace-tplg/seeded.tplg"
      "drivers/modules.builtin.modinfo:=brcm/seeded.bin"
    ];
  };

  check = firmware: file: folders: seeds: ''
    look ${file} '${lib.concatStringsSep "|" folders}' \
      ${
        pkgs.writeText "expected" (lib.concatLines (folders ++ seeds))
      } ${foldersOf firmware}
  '';
in
pkgs.runCommand "test-firmware-drivers" { } ''
  set -o errexit -o nounset -o pipefail

  cp --recursive --no-preserve=mode \
    ${(system server).config.boot.kernelPackages.kernel.modules}/lib/modules/* drivers
  find drivers -name '*.ko.xz' -print0 \
    | xargs --null --max-args=200 --max-procs="$NIX_BUILD_CORES" xz --decompress
  printf 'qcom/seeded.bin\0' >drivers/kernel/drivers/nfc/seeded.ko
  printf '\0firmware=mt7601u.bin\0' >drivers/kernel/drivers/net/seeded.ko
  printf 'regulatory.db\0' >drivers/kernel/drivers/seeded.ko
  printf '\0\tAbrcm/seeded.bin\0' >drivers/kernel/drivers/staging/seeded.ko
  printf '\0intel/sof-ace-tplg/seeded.tplg\0' >drivers/kernel/net/seeded.ko
  printf 'seeded.firmware=brcm/seeded.bin\0' >>drivers/modules.builtin.modinfo

  grep --null-data --text --only-matching 'nvidia/[[:graph:]]*-570[.]144[.]bin' \
    drivers/kernel/drivers/gpu/drm/nouveau/nouveau.ko | tr '\0' '\n' | sort --unique >first
  sed 's/570[.]144/535.113.01/' first >second
  mapfile -t newest <first
  (cd ${foldersOf server} && ls -d -- "''${newest[@]}" >/dev/null)

  names() {
    find "$@" -mindepth 1 \( -xtype d -printf '%P/\n' -o -printf '%P\n' \) \
      | sort --unique
  }

  look() {
    local -r file=$1 folders=$2 expected=$3
    shift 3
    comm -23 <(names ${foldersOf { }}) <(names "$@") \
      | awk 'folder && index($0, folder) == 1 { next } { folder = /\/$/ ? $0 : "" } 1' \
      | sed --regexp-extended \
        's/[].+*?(){}|^$\[]/\\&/g; s#/$#/[[:graph:]]*#' \
      | sed 's/.*/(^|[^[:alnum:]_\/.-]|[^[:print:]][[:print:]]*)(&)$/' >gone
    {
      grep --extended-regexp --file=gone --null-data --only-matching --recursive \
        --text drivers/kernel drivers/modules.builtin.modinfo || [[ $? == 1 ]]
    } | tr '\0\n' '\n ' >asked
    grep --invert-match --fixed-strings --file=second asked \
      | sed --regexp-extended "s#^drivers/kernel/($folders)/.*#\1#" \
      | sort --unique >found
    sort "$expected" | diff --unchanged-line-format= \
      --old-line-format='modules/firmware/drivers-test.nix: not found, so a folder leaves the list, and a seeded driver shows that the search is broken: %L' \
      --new-line-format="modules/firmware/$file: keep what this driver asks for, %L" \
      - found
  }

  ${check pc "unused.nix" cards seeded.pc}
  ${check server "server.nix" (cards ++ radiosAndSound) seeded.server}
  touch "$out"
''
