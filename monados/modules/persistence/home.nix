# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.persistence;

  prefixes =
    subpath:
    let
      components = lib.path.subpath.components subpath;
    in
    lib.genList (n: lib.concatStringsSep "/" (lib.take (n + 1) components)) (
      lib.length components
    );
in
{
  config = lib.mkIf cfg.enable {
    systemd.tmpfiles.settings.persistence-users = lib.concatMapAttrs (
      name: user:
      let
        account = config.users.users.${name};
      in
      lib.genAttrs
        (map (subpath: "${account.home}/${subpath}") (
          lib.concatMap prefixes user.directories
        ))
        (_: {
          d = {
            user = name;
            inherit (account) group;
          };
        })
    ) cfg.users;
  };
}
