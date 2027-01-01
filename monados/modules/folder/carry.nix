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
  cfg = config.monad.folder;

  inherit (config.monad) nix users;

  asked = "/run/monad-folder/carry.json";

  key = "${dirOf cfg.key}/folder_age";

  program = pkgs.callPackage ./program { nix = config.nix.package; };

  make = pkgs.writeShellApplication {
    name = "monad-folder-opens";
    runtimeInputs = [
      (pkgs.callPackage ./age.nix { })
      pkgs.coreutils
    ];
    text = ''
      key=$1
      if [[ ! -e $key ]]; then
        folder=$(dirname -- "$key")
        umask 077
        mkdir --parents -- "$folder"
        age-keygen -pq >"$key.new" 2>/dev/null
        sync -- "$key.new"
        mv --no-target-directory -- "$key.new" "$key"
        sync -- "$folder"
        umask 022
      fi
      age-keygen -y "$key" >"$RUNTIME_DIRECTORY/key.new"
      mv --no-target-directory -- "$RUNTIME_DIRECTORY/key.new" "$RUNTIME_DIRECTORY/key"
    '';
  };
in
{
  config = lib.mkIf cfg.enable {
    systemd = {
      paths.monad-folder-carry = {
        description = "Visit the servers that carry the folder once a look asks for it";
        wantedBy = [ "paths.target" ];
        pathConfig.PathExists = asked;
      };

      services = {
        monad-folder-carry = {
          description = "Leave the owner's folder on their servers, sealed, and take what the other devices left";
          requires = [ "monad-folder-key.service" ];
          after = [ "monad-folder-key.service" ];
          restartIfChanged = false;
          startLimitIntervalSec = 0;
          unitConfig.RequiresMountsFor = [
            cfg.state
            nix.repository
          ];
          serviceConfig =
            import ./confined.nix
            // import ./sight.nix { inherit (config) monad; }
            // {
              BindReadOnlyPaths = [ nix.repository ];
              CapabilityBoundingSet = [ "" ];
              ExecStart = "-${lib.getExe' program "monad-folder"} /etc/monad-folder.json carry";
              KillMode = "mixed";
              MemoryMax = "2G";
              OOMPolicy = "continue";
              OpenFile = "${key}:opens:read-only,graceful";
              ReadWritePaths = [ (dirOf asked) ];
              RestrictAddressFamilies = [
                "AF_INET"
                "AF_INET6"
                "AF_NETLINK"
                "AF_UNIX"
              ];
              StateDirectory = baseNameOf cfg.state;
              StateDirectoryMode = "0700";
              TimeoutStartSec = "10min";
              Type = "oneshot";
              User = users.name;
            };
        };

        monad-folder = {
          wants = [ "monad-folder-opens.service" ];
          after = [ "monad-folder-opens.service" ];
        };

        monad-folder-opens = {
          description = "Make the key that opens what the other devices of the folder seal for this one";
          restartIfChanged = false;
          startLimitIntervalSec = 0;
          unitConfig = {
            ConditionPathExists = "!/run/monad-folder-opens/key";
            RequiresMountsFor = [ key ];
          };
          serviceConfig = import ./confined.nix // {
            CapabilityBoundingSet = [ "" ];
            ExecStart = "-${lib.getExe make} ${key}";
            PrivateNetwork = true;
            ReadWritePaths = [ config.monad.persistence.root ];
            RestrictAddressFamilies = "none";
            RuntimeDirectory = "monad-folder-opens";
            RuntimeDirectoryPreserve = true;
            Type = "oneshot";
          };
        };
      };
    };
  };
}
