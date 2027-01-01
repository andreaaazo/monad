# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, slices, ... }:
let
  person = "alice";

  address = "192.0.2.4";

  keys = pkgs: import (pkgs.path + "/nixos/tests/ssh-keys.nix") pkgs;

  sshKeys = pkgs: {
    desk = lib.removeSuffix " snakeoil" (keys pkgs).snakeOilEd25519PublicKey;
    lap = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIME1tQ6XE3Yi7Ai/MDlpOeq4XtNRpQL5tcLXCZ5eJ0MW";
  };

  pc = import ./pc.nix {
    inherit lib person slices;
    far = address;
  };

  makes =
    { nodes, pkgs }:
    let
      after = nodes.vader.specialisation.after.configuration.system.build.toplevel;
      link = "${pkgs.coreutils}/bin/ln --symbolic";
    in
    pkgs.writeShellScript "makes" ''
      set -o errexit
      export PATH=${pkgs.coreutils}/bin
      mkdir --parents "$out/bin"
      for each in ${after}/*; do
        [[ $each == */bin ]] || ${link} "$each" "$out"
      done
      cat >"$out/bin/switch-to-configuration" <<END
      #!${pkgs.runtimeShell}
      [[ \$1 != boot ]] || exit 0
      ${after}/bin/switch-to-configuration test
      ${link} --force --no-dereference $out /run/current-system
      END
      chmod +x "$out/bin/switch-to-configuration"
    '';

  boots =
    pkgs:
    pkgs.writeShellApplication {
      name = "monad-boot";
      text = ''
        [[ $* == stays ]]
        [[ ! -e /run/stays ]] || exit 0
        touch /run/stays
        echo 'monad-boot: type what is left'
        exit 65
      '';
    };

  flake =
    { pkgs, ... }@given:
    ''
      {
        inputs.monad.url = "path:/srv/monad";
        outputs = _: {
          lib.secrets.plan = { };
          nixosConfigurations = builtins.mapAttrs (name: _: {
            config.users.users.${person}.openssh.authorizedKeys = {
              keyFiles = [ ];
              keys = builtins.attrValues (import ./people/${person}/person.nix).sshKeys;
            };
            config.system.build.toplevel =
              if name == "vader" then
                derivation {
                  name = "vader";
                  builder = builtins.appendContext "${makes given}" {
                    "${makes given}".path = true;
                  };
                  system = "${pkgs.stdenv.hostPlatform.system}";
                }
              else
                let
                  made = (import (./hosts + "/''${name}/host.nix")).system;
                in
                if builtins.match "/nix/store/.*" made == null then
                  made
                else
                  builtins.appendContext made { ''${made}.path = true; };
          }) (builtins.readDir ./hosts);
        };
      }
    '';
in
{
  name = "folder-put-out";

  globalTimeout = 10 * 60;

  extraPythonPackages = python: [
    (python.callPackage ../../../tests/python.nix { } [ ./meet.py ])
  ];

  qemu.forceAccel = true;

  nodes = {
    desk = pc 1 (
      { nodes, pkgs, ... }: {
        environment = {
          etc = {
            key = {
              mode = "0444";
              source = (keys pkgs).snakeOilEd25519PrivateKey;
            };
            makes.text = flake { inherit nodes pkgs; };
            types.source = ./put-out.exp;
          };
          systemPackages = [ pkgs.expect ];
        };
        monad.folder.others = true;
      }
    );

    vader = pc 4 (
      { nodes, pkgs, ... }: {
        monad = {
          folder = {
            carry = true;
            enable = lib.mkForce false;
          };
          nix = {
            folder = lib.mkForce false;
            part.fields = [ "sshKeys" ];
          };
          ssh = {
            enable = true;
            keys = sshKeys pkgs;
          };
        };
        specialisation.after.configuration.monad.ssh.keys = lib.mkForce {
          inherit (sshKeys pkgs) desk;
        };
        environment.systemPackages = [ (boots pkgs) ];
        virtualisation = {
          additionalPaths = [ (makes { inherit nodes pkgs; }) ];
          fileSystems = {
            "/nix/.rw-store" = {
              depends = [ "/persist" ];
              device = "/dev/vda";
              fsType = "btrfs";
              neededForBoot = true;
            };
            "/persist".fsType = lib.mkForce "btrfs";
          };
          writableStoreUseTmpfs = false;
        };
      }
    );
  };

  testScript = { nodes, ... }: ''
    ${builtins.readFile ./put-out.py}
    main(
        desk,
        vader,
        "${person}",
        "${address}",
        ${builtins.toJSON nodes.vader.monad.ssh.keys},
    )
  '';
}
