# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  callPackage,
  emptyFile,
  lib,
  makeInitrdNG,
}:
makeInitrdNG {
  name = "monad-guard";
  compressor = "zstd";
  contents = [
    {
      source = lib.getExe' (callPackage ./. {
        programs = [ "monad-guard" ];
      }) "monad-guard";
      target = "/monad-guard";
    }
    {
      source = emptyFile;
      target = "/dev/null";
    }
  ];
  symlinks = { };
}
