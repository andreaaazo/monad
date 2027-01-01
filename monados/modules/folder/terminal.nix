# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.folder;

  lines = "${cfg.state}/notices.txt";
in
{
  config = lib.mkIf cfg.enable {
    programs.bash.interactiveShellInit = ''
      [[ ! -s ${lines} ]] || printf '%s\n' "$(<${lines})"
    '';
  };
}
