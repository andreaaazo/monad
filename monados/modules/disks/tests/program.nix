# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  lib,
  machine,
  packages,
  serverHost,
  ...
}:
{
  testBuildsItsProgramsWithGoAlone = {
    expr = import ../../../tests/recipe.nix { inherit lib; } packages.monad-disks;
    expected = [
      "bash"
      "bash-interactive"
      "btrfs-progs"
      "coreutils"
      "cryptsetup"
      "default-builder.sh"
      "dosfstools"
      "go"
      "gptfdisk"
      "lvm2"
      "make-shell-wrapper-hook"
      "mdadm"
      "monad-disk-answers"
      "monad-disk-readable"
      "program"
      "source-stdenv.sh"
      "stdenv-linux-no-cc"
      "systemd"
      "util-linux"
    ];
  };

  testKeepsTheProgramOfTheStartOutOfTheSystem = {
    expr =
      let
        inherit ((machine { host = serverHost { }; }).config) environment monad;
      in
      {
        start = builtins.match ".*-monad-disks-[0-9]+-(.*)/bin/(.*)" monad.disks.arrays;
        system = lib.concatMap (package: package.meta.outputsToInstall) (
          lib.filter (
            package: lib.getName package == "monad-disks"
          ) environment.systemPackages
        );
      };
    expected = {
      start = [
        "arrays"
        "monad-arrays"
      ];
      system = [ "out" ];
    };
  };
}
