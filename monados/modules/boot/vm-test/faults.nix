# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, pkgs }:
let
  ip = lib.getExe' pkgs.iproute2 "ip";
in
{
  inPart = {
    systemd.services.broken = {
      wantedBy = [ "multi-user.target" ];
      serviceConfig.ExecStart = lib.getExe' pkgs.coreutils "false";
    };
    virtualisation.fileSystems."/gone" = {
      device = "/dev/disk/by-id/gone";
      fsType = "ext4";
      options = [ "x-systemd.device-timeout=1s" ];
    };
  };

  ownWords =
    options:
    lib.concatMap (
      { file, value, ... }:
      if lib.hasSuffix "/test-instrumentation.nix" file then
        lib.subtractLists [ "boot.panic_on_fail" "panic=1" ] value
      else
        value
    ) options.boot.kernelParams.definitionsWithLocations;

  shutOut = {
    cable.configuration.systemd.services.cable = {
      wantedBy = [ "multi-user.target" ];
      serviceConfig = {
        ExecStart = "${ip} link set cable down";
        ExecStop = "${ip} link set cable up";
        RemainAfterExit = true;
        Type = "oneshot";
      };
    };
    key.configuration.monad.ssh.keys = lib.mkForce {
      other = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIME1tQ6XE3Yi7Ai/MDlpOeq4XtNRpQL5tcLXCZ5eJ0MW";
    };
    sudo.configuration.users.users.alice.extraGroups = lib.mkForce [ ];
  };
}
