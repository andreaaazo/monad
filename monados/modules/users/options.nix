# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, ... }:
let
  inherit (lib) types;
in
{
  options.monad.users = {
    enable = lib.mkEnableOption "the person who uses the machine, with `root` locked and `sudo` for `wheel` only";
    name = lib.mkOption {
      type = types.strMatching "[a-z_][a-z0-9_-]{0,30}";
      description = "Login name of the person who uses the machine, the only member of `wheel`. The hash of the password is read at every boot from `passwords/<name>` under `monad.persistence.root`: without it, a switch is refused.";
      example = "alice";
    };
  };
}
