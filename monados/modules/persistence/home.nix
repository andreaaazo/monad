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
    assertions = [
      {
        assertion = lib.all (person: person.home.persistence == { }) (
          lib.attrValues (config.home-manager.users or { })
        );
        message = "monad.persistence refuses home.persistence, which leaves the directories of the home to root: use monad.persistence.users.";
      }
    ];

    systemd.tmpfiles.settings.persistence-users = lib.concatMapAttrs (
      name: user:
      let
        account = config.users.users.${name};
        directories = map (subpath: "${account.home}/${subpath}") (
          lib.concatMap prefixes user.directories
        );
      in
      lib.genAttrs
        (directories ++ map (path: cfg.root + path) ([ account.home ] ++ directories))
        (_: {
          d = {
            user = name;
            inherit (account) group;
          };
        })
    ) cfg.users;
  };
}
