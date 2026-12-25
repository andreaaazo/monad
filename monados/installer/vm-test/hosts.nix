# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib }:
let
  example = import ../../tests/host.nix;

  card = vendor: device: {
    vendor.hex = vendor;
    device.value = lib.fromHexString device;
  };

  amd = card "1002" "73bf";
  intel = card "8086" "46a6";
  oldNvidia = card "10de" "1b80";
  recentNvidia = card "10de" "2684";

  machine =
    {
      cards,
      features ? [ "aes" ],
      others ? [ ],
      settings ? { },
      vendor ? "GenuineIntel",
    }:
    {
      facter = {
        version = 1;
        system = "x86_64-linux";
        virtualisation = "none";
        hardware = {
          cpu = [
            {
              inherit features;
              vendor_name = vendor;
            }
          ];
          graphics_card = cards;
          memory = [
            {
              resources = [
                {
                  type = "phys_mem";
                  range = 17179869184;
                }
              ];
            }
          ];
          unknown = others;
        };
      };
      host = lib.recursiveUpdate example {
        role.workstation = settings // {
          user = "tester";
        };
      };
    };
in
lib.mapAttrs (_: machine) {
  amd = {
    cards = [ amd ];
    vendor = "AuthenticAMD";
  };

  intel.cards = [ intel ];

  laptop = {
    cards = [
      intel
      recentNvidia
    ];
    others = [
      {
        bus_type.name = "USB";
        device.value = lib.fromHexString "00bb";
        vendor.value = lib.fromHexString "045e";
      }
    ];
    settings = {
      battery = true;
      hibernation = true;
    };
  };

  old = {
    cards = [ oldNvidia ];
    features = [ ];
    settings.disks.bulk = {
      device = "/dev/disk/by-id/ata-Old_bulk";
      holds = [ "data" ];
      type = "hdd";
    };
  };
}
