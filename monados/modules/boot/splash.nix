# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  lib,
  options,
  ...
}:
let
  cfg = config.monad.boot;
in
{
  config = lib.mkIf (cfg.enable && !options.monad.boot.server.isDefined) {
    boot.plymouth = {
      enable = true;
      extraConfig = "UseSimpledrm=1";
    };
  };
}
