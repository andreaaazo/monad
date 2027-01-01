# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  example,
  lib,
  machine,
  serverHost,
  workstation,
  ...
}:
let
  bulk = {
    device = "/dev/disk/by-id/ata-example";
    holds = [ "data" ];
    type = "hdd";
  };

  disks = changes: workstation { disks = changes; };

  without =
    path: setting:
    lib.updateManyAttrsByPath [
      {
        path = [
          "role"
          "workstation"
          "disks"
        ]
        ++ path;
        update = settings: removeAttrs settings [ setting ];
      }
    ] example;

  devices = changes: (machine changes).config.disko.devices.disk;

  mounts =
    host:
    lib.mapAttrs (_: fileSystem: lib.remove "x-initrd.mount" fileSystem.options) (
      lib.filterAttrs (_: fileSystem: fileSystem.fsType == "btrfs")
        (machine { inherit host; }).config.fileSystems
    );

  stick = "5d4b1808-be76-774d-88af-03c4c3a41761";

  nvme = serial: {
    device = "/dev/disk/by-id/nvme-${serial}";
    type = "nvme";
    set = "fast";
  };

  hdd = set: serial: {
    device = "/dev/disk/by-id/ata-${serial}";
    type = "hdd";
    inherit set;
  };

  serverDisks = changes: (serverHost { }).role.server.disks // changes;

  serverWith = changes: serverHost { disks = serverDisks changes; };

  server = changes: machine { host = serverWith changes; };

  alone = server {
    disks = [ (nvme "a") ];
    fastStack = "md";
  };

  layoutOf =
    built:
    builtins.fromJSON built.config.environment.etc."monad-disks/layout.json".text;

  partnered = server {
    disks = [
      (nvme "a")
      (hdd "large" "b")
      (hdd "large" "c")
      (hdd "none" "d")
    ];
    partner = {
      device = "/dev/disk/by-id/ata-b";
      size = 2600;
    };
    fastStack = "md";
  };

  tiered = server {
    disks = [
      (nvme "a")
      (nvme "b")
      (hdd "large" "c")
      (hdd "large" "d")
      (hdd "large" "e")
    ];
  };

  script =
    text:
    lib.filter (line: line != "") (
      map lib.trim (
        lib.splitString "\n" (
          lib.concatStrings (
            lib.filter lib.isString (
              builtins.split "/nix/store/[^/ ]+/(bin|lib/systemd)/" text
            )
          )
        )
      )
    );
in
{
  inherit
    alone
    bulk
    devices
    disks
    hdd
    layoutOf
    mounts
    nvme
    partnered
    script
    server
    serverDisks
    serverWith
    stick
    tiered
    without
    ;
}
