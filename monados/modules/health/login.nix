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
  onDisks = lib.filter (
    fileSystem: lib.hasPrefix "/dev/" (toString fileSystem.device)
  ) (lib.attrValues config.fileSystems);

  greeting = pkgs.callPackage ./greeting.nix {
    systemd = config.systemd.package;
  };

  types = lib.unique (map (fileSystem: fileSystem.fsType) onDisks);

  after = 30;
in
{
  config = lib.mkIf config.monad.health.enable {
    assertions = [
      {
        assertion = config.services.chrony.enable;
        message = "monad.health sends who reads that the clock is wrong to chronyc: enable monad.network.";
      }
    ];

    security.pam.services = lib.genAttrs [ "login" "sshd" ] (service: {
      rules.session.monad-health = {
        order =
          config.security.pam.services.${service}.rules.session.motd.order + after;
        control = "optional";
        modulePath = "${config.security.pam.package}/lib/security/pam_exec.so";
        args = [
          "quiet"
          "quiet_log"
          "stdout"
          "type=open_session"
          (lib.getExe greeting)
          (lib.concatStringsSep "," types)
        ];
      };
    });
  };
}
