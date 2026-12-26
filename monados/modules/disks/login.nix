# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  lib,
  options,
  pkgs,
  ...
}:
let
  greeting = pkgs.callPackage ./greeting.nix {
    monad-disks = pkgs.callPackage ./program { };
  };

  after = 20;
in
{
  config =
    lib.mkIf (config.monad.disks.enable && options.monad.disks.server.isDefined)
      {
        security.pam.services = lib.genAttrs [ "login" "sshd" ] (service: {
          rules.session.monad-disks = {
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
            ];
          };
        });
      };
}
