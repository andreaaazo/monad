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

  key = "${dirOf cfg.key}/folder_age";

  make = pkgs.writeShellApplication {
    name = "monad-folder-opens";
    runtimeInputs = [
      pkgs.age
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
      services = {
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
