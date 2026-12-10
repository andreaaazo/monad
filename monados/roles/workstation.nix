# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }: {
  options.monad.host = lib.mkOption {
    type = lib.types.submodule {
      options.role = lib.mkOption { type = lib.types.enum [ "workstation" ]; };
    };
  };

  config = lib.mkIf (config.monad.host.role == "workstation") { };
}
