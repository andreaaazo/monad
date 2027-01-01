# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  leftOut = [
    "bind"
    "cpio"
    "libressl"
    "patch"
  ];
in
{
  options.environment.corePackages = lib.mkOption {
    apply =
      packages:
      if config.monad.headless.enable then
        lib.filter (package: !lib.elem (lib.getName package) leftOut) packages
      else
        packages;
  };
}
