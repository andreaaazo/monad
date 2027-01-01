# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  lib,
  packages,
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
}
