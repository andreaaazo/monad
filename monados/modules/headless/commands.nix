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
  leftOut = [
    "bind"
    "cpio"
    "libressl"
    "patch"
  ];

  oneCoreutils =
    package:
    if lib.getName package == "coreutils-full" then
      lib.setPrio package.meta.priority pkgs.coreutils
    else
      package;
in
{
  options.environment.corePackages = lib.mkOption {
    apply =
      packages:
      if config.monad.headless.enable then
        map oneCoreutils (
          lib.filter (package: !lib.elem (lib.getName package) leftOut) packages
        )
      else
        packages;
  };
}
