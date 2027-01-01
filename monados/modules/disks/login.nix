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
    monad-disks = pkgs.callPackage ./program { programs = [ "monad-disks" ]; };
  };

  after = 20;
in
{
  config =
    lib.mkIf (config.monad.disks.enable && options.monad.disks.server.isDefined)
      {
        security.pam.services = lib.genAttrs [ "login" "sshd" ] (service: {
          rules.session =
            let
              order =
                config.security.pam.services.${service}.rules.session.motd.order + after;
            in
            {
              monad-disks = {
                inherit order;
                control = "[success=1 default=ignore]";
                modulePath = "${config.security.pam.package}/lib/security/pam_exec.so";
                args = [
                  "quiet"
                  "stdout"
                  "type=open_session"
                  (lib.getExe' pkgs.coreutils "timeout")
                  "--kill-after=1"
                  "8"
                  (lib.getExe greeting)
                ];
              };
              monad-disks-silent = {
                order = order + 1;
                control = "optional";
                modulePath = "${config.security.pam.package}/lib/security/pam_echo.so";
                args = [
                  "disks: not known, for their greeting failed. To look, run monad-disks status"
                ];
              };
            };
        });
      };
}
