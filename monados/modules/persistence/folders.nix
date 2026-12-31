# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.persistence;

  create =
    options: paths:
    "env --chdir=${cfg.root} mkdir --parents ${options}${
      lib.escapeShellArgs (map (path: ".${path}") paths)
    }";

  createHome =
    name: user:
    let
      inherit (config.users.users.${name}) home;
      subpaths = user.directories ++ user.private;
    in
    lib.optionalString (subpaths != [ ]) ''
      if ! getent passwd ${lib.escapeShellArg name} >/dev/null; then
        ${create "--mode=0700 " [ home ]}
        ${create "" (map (subpath: "${home}/${subpath}") subpaths)}
      fi
    '';
in
{
  config = lib.mkIf cfg.enable {
    system.activationScripts = {
      createPersistentStorageDirs.deps = [ "monad-persistence" ];
      monad-persistence = lib.concatLines (
        [ (create "" (cfg.directories ++ map dirOf cfg.files)) ]
        ++ lib.mapAttrsToList createHome cfg.users
      );
    };
  };
}
