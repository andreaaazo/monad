# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  lib,
  pkgs,
  ...
}:
let
  cfg = config.monad.persistence;

  accounts = config.users.users;

  prefixes =
    subpath:
    let
      components = lib.path.subpath.components subpath;
    in
    lib.genList (n: lib.concatStringsSep "/" (lib.take (n + 1) components)) (
      lib.length components
    );

  within = name: map (subpath: "${accounts.${name}.home}/${subpath}");

  bound =
    name: subpaths:
    within name (map (subpath: lib.last (prefixes subpath)) subpaths);

  parents =
    name: subpaths:
    within name (lib.concatMap (subpath: lib.init (prefixes subpath)) subpaths);

  folders = lib.concatLists (
    lib.mapAttrsToList (
      name: user: bound name (user.directories ++ user.private)
    ) cfg.users
  );

  homes = lib.mapAttrsToList (_: account: account.home) (
    lib.filterAttrs (_: account: account.isNormalUser) accounts
  );

  inside = outer: path: lib.hasPrefix "${outer}/" "${path}/";

  misplaced =
    lib.filter (
      path: lib.any (folder: folder != path && inside folder path) folders
    ) folders
    ++ lib.filter (
      path: lib.any (home: inside home path || inside path home) homes
    ) (cfg.directories ++ cfg.files);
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
      {
        assertion = misplaced == [ ];
        message = "monad.persistence cannot bind ${lib.concatStringsSep ", " misplaced}: list each folder of a home in monad.persistence.users, none inside another, so that what holds it belongs to root.";
      }
    ];

    systemd = {
      services.bind-kept-folders = lib.mkIf (folders != [ ]) {
        description = "Bind the folders of a home that survive a reboot";
        wantedBy = [
          "sysinit.target"
          "sysinit-reactivation.target"
        ];
        after = [
          "systemd-tmpfiles-setup.service"
          "systemd-tmpfiles-resetup.service"
        ];
        before = [
          "sysinit.target"
          "sysinit-reactivation.target"
          "shutdown.target"
        ];
        conflicts = [ "shutdown.target" ];
        unitConfig.DefaultDependencies = false;
        serviceConfig = {
          CapabilityBoundingSet = [
            "CAP_DAC_READ_SEARCH"
            "CAP_SYS_ADMIN"
          ];
          RemainAfterExit = true;
          Type = "oneshot";
        };
        path = [ pkgs.util-linux ];
        enableStrictShellChecks = true;
        script = ''
          folders=(${lib.escapeShellArgs folders})
          failed=0
          for folder in "''${folders[@]}"; do
            kept=${cfg.root}$folder
            if ! {
              [[ $(realpath -- "$kept") == "$kept" ]] &&
                cd -- "$folder" &&
                [[ $(readlink /proc/self/cwd) == "$folder" ]] &&
                { [[ $kept -ef . ]] || mount --bind --no-canonicalize -- "$kept" .; } &&
                [[ $kept -ef $folder ]]
            }; then
              printf '%s\n' \
                "$folder is not kept: it is missing, or is not where it should be." \
                "Copy what you need from it, then restart the PC, which puts it back." \
                "If it says so again, look at $kept as root." >&2
              failed=1
            fi
          done
          exit "$failed"
        '';
      };

      tmpfiles.settings.persistence-users = lib.concatMapAttrs (
        name: user:
        let
          own = {
            user = name;
            inherit (accounts.${name}) group;
          };
          closed.mode = "0700";
          line =
            d: paths:
            lib.genAttrs paths (_: {
              inherit d;
            });
          kept = map (path: cfg.root + path);
          listed = user.directories ++ user.private;
        in
        line own (parents name listed ++ bound name listed)
        // line (
          closed
          // {
            user = "root";
            group = "root";
          }
        ) (kept ([ accounts.${name}.home ] ++ parents name listed))
        // line own (kept (bound name user.directories))
        // line (own // closed) (kept (bound name user.private))
      ) cfg.users;
    };
  };
}
