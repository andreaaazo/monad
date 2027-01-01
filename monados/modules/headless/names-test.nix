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
  machine =
    enable:
    (nixosSystem {
      modules = [
        slices
        {
          _file = toString ./names-test.nix;
          monad.headless = { inherit enable; };
          nixpkgs.hostPlatform = "x86_64-linux";
          system.stateVersion = lib.trivial.release;
        }
      ];
    }).config;

  hwdb = enable: (machine enable).environment.etc."udev/hwdb.bin".source;
in
pkgs.runCommand "test-headless-names" { } ''
  set -o errexit -o nounset -o pipefail
  mkdir --parents {whole,cut}/etc/udev
  ln --symbolic ${hwdb false} whole/etc/udev/hwdb.bin
  ln --symbolic ${hwdb true} cut/etc/udev/hwdb.bin

  ask() {
    ${lib.getExe' pkgs.systemd "systemd-hwdb"} --root="$PWD/$1" query "$2"
  }
  card='pci:v00008086d00001533'
  [[ $(ask whole "$card") == *ID_MODEL_FROM_DATABASE=I210* ]]
  [[ -z $(ask cut "$card") ]]

  answered=0
  for file in ${pkgs.systemd}/lib/udev/hwdb.d/*.hwdb; do
    part=$(sed --quiet '/^[^# ]/{s/\[\(.\)[^]]*\]/\1/g;s/[*?]//g;p;q}' "$file")
    whole=$(ask whole "$part" | sed '/^ID_\(MODEL\|OUI\|PRODUCT\|VENDOR\)_FROM_DATABASE=/d')
    cut=$(ask cut "$part")
    if [[ $cut != "$whole" ]]; then
      echo "modules/headless/names.nix: udev learns $whole of $part, and a server $cut"
      exit 1
    fi
    [[ -z $cut ]] || answered=$((answered + 1))
  done
  ((answered > 20))
  touch "$out"
''
