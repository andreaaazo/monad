# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  far,
  lib,
  person,
  slices,
}:
number: more: { pkgs, ... }: {
  imports = [
    slices
    ../../../tests/without-a-role.nix
    more
  ];

  monad = {
    folder.enable = true;
    network = {
      enable = true;
      clients = "anywhere";
      wifi = "saving";
    };
    nix = {
      enable = true;
      folder = true;
      leftovers = true;
    };
    persistence.enable = true;
    users = {
      enable = true;
      name = person;
    };
  };

  environment.systemPackages = [
    pkgs.gitMinimal
    pkgs.wireguard-tools
  ];
  networking.interfaces = lib.mkForce { };
  services.chrony.enable = lib.mkForce false;
  systemd.network.networks."10-link" = {
    address = [ "192.0.2.${toString number}/24" ];
    gateway = [ far ];
    matchConfig.Name = "eth1";
  };
  users.users.${person} = {
    hashedPasswordFile = lib.mkForce null;
    password = "disko";
  };

  virtualisation = {
    diskImage = null;
    emptyDiskImages = [ 256 ];
    fileSystems."/persist" = {
      autoFormat = true;
      device = "/dev/vda";
      fsType = "ext4";
      neededForBoot = true;
    };
    graphics = false;
    memorySize = 2048;
    restrictNetwork = true;
    vlans = [ 1 ];
  };
}
