# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.folder;
in
{
  config = lib.mkIf cfg.enable {
    programs.bash.interactiveShellInit = ''
      for monad_line in ${cfg.state}/notices.txt /run/monad-folder-stick/*/line.txt; do
        [[ ! -s $monad_line ]] || printf '%s\n' "$(<"$monad_line")"
      done
      unset monad_line
    '';
  };
}
