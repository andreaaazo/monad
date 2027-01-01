# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  lib,
  pkgs,
  ...
}:
let
  packages = lib.unique (
    [ config.systemd.package ] ++ config.services.udev.packages
  );

  hwdb = pkgs.runCommandLocal "hwdb-without-names.bin" { } ''
    shopt -s nullglob
    mkdir --parents etc/udev/hwdb.d
    for file in ${
      lib.concatMapStringsSep " " (
        package: "${package}/{etc,lib}/udev/hwdb.d/*"
      ) packages
    }; do
      if grep --quiet --perl-regexp \
        '^ (?!ID_(MODEL|OUI|PRODUCT|VENDOR)_FROM_DATABASE=)' "$file"; then
        cp --no-preserve=mode "$file" etc/udev/hwdb.d
      fi
    done
    ${pkgs.buildPackages.systemd}/bin/systemd-hwdb --root="$PWD" --strict update
    mv etc/udev/hwdb.bin "$out"
  '';
in
{
  config = lib.mkIf config.monad.headless.enable {
    environment.etc."udev/hwdb.bin".source = lib.mkForce hwdb;
  };
}
