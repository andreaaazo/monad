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
  cfg = config.monad.boot;

  greeting = pkgs.callPackage ./greeting.nix { };

  silent = pkgs.writeText "monad-boot-silent" ''
    monad-boot: not known whether a command is left to type, for its greeting failed. To look, type:
      sudo monad-boot status
  '';
in
{
  config = lib.mkIf (cfg.enable && options.monad.boot.server.isDefined) {
    security.pam.services = lib.genAttrs [ "login" "sshd" ] (service: {
      rules.session =
        let
          order = config.security.pam.services.${service}.rules.session.motd.order + 10;
        in
        {
          monad-boot = {
            inherit order;
            control = "[success=1 default=ignore]";
            modulePath = "${config.security.pam.package}/lib/security/pam_exec.so";
            args = [
              "quiet"
              "stdout"
              "type=open_session"
              (lib.getExe' pkgs.coreutils "timeout")
              "--kill-after=1"
              "3"
              (lib.getExe greeting)
            ];
          };
          monad-boot-silent = {
            order = order + 1;
            control = "optional";
            modulePath = "${config.security.pam.package}/lib/security/pam_echo.so";
            args = [ "file=${silent}" ];
          };
        };
    });
  };
}
