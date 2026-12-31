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
        line = {
          user = name;
          inherit (account) group;
        };
        inHome = map (subpath: "${account.home}/${subpath}");
        directories = inHome (
          lib.concatMap prefixes (user.directories ++ user.private)
        );
        private = inHome user.private;
        kept = map (path: cfg.root + path);
      in
      lib.genAttrs (directories ++ kept ([ account.home ] ++ directories)) (_: {
        d = line;
      })
      // lib.genAttrs (private ++ kept private) (_: {
        d = line // {
          mode = "0700";
        };
      })
    ) cfg.users;
  };
}
