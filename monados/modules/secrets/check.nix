# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  declared,
  keyFile,
  lib,
  pkgs,
}:
pkgs.writeShellApplication {
  name = "monad-secrets-key";
  inheritPath = false;
  runtimeInputs = [
    pkgs.age
    pkgs.coreutils
  ];
  runtimeEnv = {
    MONAD_AGE_KEYGEN = lib.getExe' pkgs.age "age-keygen";
    MONAD_DECLARED = declared;
    MONAD_KEY = keyFile;
  };
  text = builtins.readFile ./check.sh;
}
