# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  lib,
  pkgs,
}:
let
  inherit (config.monad.disks) server;

  gib = {
    data = 4;
    start = 4;
    system = 4;
  };
in
{
  _file = toString ./vm-server.nix;

  boot.initrd.services.udev.rules = import ./vm-names.nix {
    inherit (config.disko.devices) disk;
    inherit lib;
  };

  disko = {
    devices.disk =
      lib.mapAttrs (_: disk: {
        imageSize =
          let
            partner = lib.optional (
              server.partner != null && disk.device == server.partner.device
            ) gib.data;
          in
          "${toString (lib.foldl' lib.add 0 (lib.attrValues gib ++ partner))}G";
      }) config.disko.devices.disk
      // {
        stick = {
          type = "disk";
          device = "/dev/disk/by-id/stick";
          imageSize = "16M";
          content = {
            type = "gpt";
            partitions.key = {
              size = "100%";
              uuid = server.stick;
            };
          };
        };
      };
    imageBuilder = {
      extraRootModules = [ "btrfs" ];
      qemu = "${lib.getExe pkgs.qemu_kvm} -machine accel=kvm:tcg -cpu max -smp 4";
    };
  };

  monad.disks.server = lib.mkForce (
    server
    // {
      systemSize = gib.system * 1024;
      partner = lib.mapNullable (
        partner: partner // { size = gib.data * 1024; }
      ) server.partner;
    }
  );
}
