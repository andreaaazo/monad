# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, slices, ... }:
let
  person = "alice";

  greeted = "/run/greeted";

  addresses = {
    desk = "192.0.2.1";
    lap = "192.0.2.2";
    r2d2 = "192.0.2.3";
  };

  keys = pkgs: import (pkgs.path + "/nixos/tests/ssh-keys.nix") pkgs;

  public =
    pkgs: lib.removeSuffix " snakeoil" (keys pkgs).snakeOilEd25519PublicKey;

  common = { config, ... }: {
    imports = [ slices ];

    monad = {
      network.enable = true;
      persistence.enable = true;
      users = {
        enable = true;
        name = person;
      };
    };

    networking = {
      interfaces = lib.mkForce { };
      resolvconf.enable = false;
      wireless.iwd.enable = lib.mkForce false;
    };
    services = {
      chrony.enable = lib.mkForce false;
      userborn.enable = true;
    };
    systemd.network.networks."20-wire" = {
      address = [ "${addresses.${config.networking.hostName}}/24" ];
      matchConfig.Name = "eth1";
    };
    time.timeZone = "UTC";
    users.users = {
      root.hashedPassword = lib.mkForce null;
      ${person} = {
        hashedPasswordFile = lib.mkForce null;
        password = "disko";
      };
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
      restrictNetwork = true;
      vlans = [ 1 ];
    };
  };

  pc = { pkgs, ... }: {
    imports = [ common ];

    monad = {
      folder = {
        enable = true;
        others = true;
      };
      network = {
        clients = "anywhere";
        wifi = "saving";
      };
      nix.enable = true;
    };

    environment = {
      etc.key = {
        mode = "0444";
        source = (keys pkgs).snakeOilEd25519PrivateKey;
      };
      systemPackages = [
        pkgs.age
        pkgs.expect
        pkgs.gitMinimal
      ];
    };
    virtualisation.memorySize = 2048;
  };
in
{
  name = "folder-carry";

  globalTimeout = 10 * 60;

  qemu.forceAccel = true;

  nodes = {
    desk = pc;
    lap = pc;

    r2d2 = { config, pkgs, ... }: {
      imports = [ common ];

      monad = {
        folder = {
          carry = true;
          signers = [ (public pkgs) ];
        };
        network.clients = "anywhere";
        nix = {
          enable = true;
          folder = false;
          part.fields = [ "sshKeys" ];
        };
        ssh = {
          enable = true;
          keys.trial = public pkgs;
        };
      };

      security.pam.services.sshd.rules.session.greets = {
        args = [
          "type=open_session"
          "${pkgs.writeShellScript "greets" ''echo "$PAM_USER" >>${greeted}''}"
        ];
        control = "required";
        modulePath = "${config.security.pam.package}/lib/security/pam_exec.so";
        order = config.security.pam.services.sshd.rules.session.motd.order + 10;
      };
    };
  };

  testScript = { nodes, ... }: ''
    ${builtins.readFile ./carry.py}
    main(desk, lap, r2d2, "${person}", ${
      builtins.toJSON (
        addresses
        // {
          inherit greeted;
          restore = lib.getExe (
            nodes.desk.nixpkgs.pkgs.callPackage ../program/restore.nix { }
          );
        }
      )
    })
  '';
}
