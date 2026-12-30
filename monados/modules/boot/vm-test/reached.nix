# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib }:
let
  keys = pkgs: import (pkgs.path + "/nixos/tests/ssh-keys.nix") pkgs;

  trial = pkgs: {
    trial = lib.removeSuffix " snakeoil" (keys pkgs).snakeOilEd25519PublicKey;
  };
in
{
  keys = trial;

  server = { pkgs, ... }: {
    monad = {
      network = {
        enable = true;
        clients = "wired";
        wifi = "saving";
      };
      ssh = {
        enable = true;
        keys = trial pkgs;
      };
      users = {
        enable = true;
        name = "alice";
      };
    };

    networking = {
      interfaces = lib.mkForce { };
      useNetworkd = true;
      wireless.iwd.enable = lib.mkForce false;
    };

    services.chrony.enable = lib.mkForce false;
  };

  client = { pkgs, ... }: {
    environment.etc.key = {
      mode = "0400";
      source = (keys pkgs).snakeOilEd25519PrivateKey;
    };
    networking = {
      firewall.enable = false;
      useNetworkd = true;
    };
    systemd.network.networks."10-cable" = {
      address = [ "192.0.2.1/24" ];
      matchConfig.Name = "eth1";
      networkConfig.DHCPServer = true;
    };
    virtualisation = {
      graphics = false;
      restrictNetwork = true;
      vlans = [ 1 ];
    };
  };
}
