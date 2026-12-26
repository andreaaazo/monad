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
  cfg = config.monad.ssh;

  show = lib.getExe (
    pkgs.writeShellApplication {
      name = "monad-ssh-show";
      inheritPath = false;
      runtimeInputs = [
        config.services.openssh.package
        pkgs.coreutils
        pkgs.util-linux
      ];
      text = ''
        if (($# == 0)); then
          file=identity
          read -r _ identity _ < <(ssh-keygen -l -f ${lib.escapeShellArg cfg.hostKey})
          text="The first time, answer yes to ssh only if it shows this identity:"$'\n'"$identity"
        else
          file=network-$1
          text="Network card $1: MAC $2, for the router to keep its address."
        fi
        mkdir --parents /run/issue.d
        printf '%s\n' "$text" >"/run/issue.d/$file.new"
        mv "/run/issue.d/$file.new" "/run/issue.d/$file.issue"
        agetty --reload
      '';
    }
  );
in
{
  config = lib.mkIf cfg.enable {
    environment.etc."issue.d/addresses.issue".text = ''
      Other machines reach this one by ssh, at these addresses once a cable is in:
      \a
    '';

    services.udev.extraRules = ''
      ACTION=="add", SUBSYSTEM=="net", DEVPATH!="/devices/virtual/*", ATTR{type}=="1", ENV{DEVTYPE}!="wlan", RUN+="${show} $name $attr{address}"
    '';

    systemd.services.sshd.serviceConfig.ExecStartPost = "-${show}";
  };
}
