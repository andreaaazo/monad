# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.persistence;
in
{
  config = lib.mkIf cfg.enable {
    system.activationScripts = {
      createPersistentStorageDirs.deps = [ "monad-persistence" ];
      monad-persistence = "env --chdir=${cfg.root} mkdir --parents ${
        lib.escapeShellArgs (
          map (path: ".${path}") (cfg.directories ++ map dirOf cfg.files)
        )
      }";
    };
  };
}
