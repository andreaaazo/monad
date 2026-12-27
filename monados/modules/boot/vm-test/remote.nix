# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  choose,
  config,
  hostPkgs,
  lib,
  slices,
  sources,
  ...
}:
let
  servers = import ../../disks/vm-test/server-nodes.nix { inherit lib slices; };

  secret = ../../secrets/vm-test/trial.sops.json;

  keys = import (hostPkgs.path + "/nixos/tests/ssh-keys.nix") hostPkgs;

  source = lib.fileset.toSource {
    root = ../../../.;
    fileset = lib.fileset.unions [
      ../../../contracts
      ../../../core
      ../../../flake-modules
      ../../../flake.lock
      ../../../flake.nix
      ../../../modules
      ../../../roles
    ];
  };

  added = builtins.toFile "next.nix" ''
    { self, ... }: {
      flake.nixosConfigurations.monados =
        self.legacyPackages.x86_64-linux.test-slice.entries.update-remote.nodes.monados.system.build.next;
    }
  '';

  repository = hostPkgs.runCommand "repository" { } ''
    mkdir --parents "$out/monados/hosts/other" "$out/monados/people/other"
    cp --recursive --no-preserve=mode ${source}/. "$out/monados"
    cp ${added} "$out/monados/next.nix"
    cp ${../../../tests/host.nix} "$out/monados/hosts/other/host.nix"
    cp ${secret} "$out/monados/hosts/other/other.sops.json"
    cp ${../../../tests/person.nix} "$out/monados/people/other/person.nix"
    substituteInPlace "$out/monados/flake.nix" \
      --replace-fail '[ ./flake-modules ]' '[ ./flake-modules ./next.nix ]'
  '';

  commit = builtins.hashString "sha1" "${repository}";

  forge =
    hostPkgs.runCommand "forge" { nativeBuildInputs = [ hostPkgs.openssl ]; }
      ''
        mkdir --parents "$out/repos/alice/monad/commits" "$out/alice/monad/archive"
        echo '{"sha":"${commit}","commit":{"tree":{"sha":"${commit}"}}}' \
          >"$out/repos/alice/monad/commits/stable"
        tar --create --gzip --file "$out/alice/monad/archive/${commit}.tar.gz" \
          --directory ${repository} --transform 's|^[.]|monad|' .
        openssl req -x509 -newkey ed25519 -nodes -days 36500 -subj /CN=github.com \
          -addext subjectAltName=DNS:github.com,DNS:api.github.com \
          -keyout "$out/key" -out "$out/certificate"
      '';
in
{
  imports = [ ./parts.nix ];

  name = lib.mkOverride 40 "update-remote";
  passthru.pieces = lib.mkForce {
    update-cut = "pc_off(installer, monados, client, server, remote)";
    update-remote = "by_the_steps(installer, monados, client, server, remote)";
  };
  globalTimeout = lib.mkForce (40 * 60);

  nodes = {
    monados =
      {
        config,
        extendModules,
        pkgs,
        ...
      }:
      {
        monad = {
          boot.server.minutes = 5;
          journal.enable = true;
          nix = {
            enable = true;
            origin = "alice/monad";
            tools = false;
          };
          secrets = {
            enable = true;
            recipient = ../../secrets/vm-test/key.pub;
            values.trial = {
              file = secret;
              user = "alice";
            };
          };
        };

        nix.settings.substituters = lib.mkForce [ ];

        specialisation = lib.mkForce { };

        system.build = {
          next =
            let
              system = extendModules {
                modules = [
                  {
                    environment.etc.newer.source = pkgs.runCommand "newer" { } ''
                      sleep 15
                      echo newer >"$out"
                    '';
                  }
                ];
              };
            in
            {
              inherit (system) config;
              inherit (system._module.args) pkgs;
            };

          tools = pkgs.closureInfo {
            rootPaths = [
              pkgs.python3
            ]
            ++ map (built: built.inputDerivation) [
              config.system.build.etc
              config.system.build.etcMetadataImage
              config.system.build.toplevel
            ];
          };
        };

        virtualisation = {
          cores = lib.mkForce 2;
          memorySize = 4096;
          interfaces.cable.vlan = 1;
        };
      };

    client = { pkgs, ... }: {
      environment = {
        etc.typed.source = ./typed.exp;
        systemPackages = [ pkgs.expect ];
      };

      networking.hosts."127.0.0.1" = [
        "api.github.com"
        "github.com"
      ];

      nix.settings = {
        experimental-features = [ "flakes" ];
        flake-registry = "";
        substituters = lib.mkForce [ ];
      };

      security.pki.certificateFiles = [ "${forge}/certificate" ];

      services.nginx = {
        enable = true;
        virtualHosts."github.com" = {
          onlySSL = true;
          root = forge;
          serverAliases = [ "api.github.com" ];
          sslCertificate = "${forge}/certificate";
          sslCertificateKey = "${forge}/key";
        };
      };

      systemd.tmpfiles.settings.key = {
        "/home/owner/.ssh".d = {
          mode = "0700";
          user = "owner";
        };
        "/home/owner/.ssh/id_ed25519".C = {
          argument = "${keys.snakeOilEd25519PrivateKey}";
          mode = "0600";
          user = "owner";
        };
      };

      users.users.owner.isNormalUser = true;

      virtualisation = {
        additionalPaths = sources ++ [ pkgs.nh ];
        cores = 2;
        memorySize = 3072;
        writableStoreUseTmpfs = false;
      };
    };
  };

  testScript = lib.mkOverride 40 (
    { nodes, ... }: ''
      ${import ./server-script.nix {
        inherit hostPkgs lib;
        inherit (nodes) monados;
        inherit (servers) stick;
        second = nodes.monados.system.build.next.config;
      }}
      remote = Remote(
          readme="${
            builtins.path {
              path = ../../../README.md;
              name = "README.md";
            }
          }",
          commit="${commit}",
          key="${../../secrets/vm-test/key.txt}",
          tools="${nodes.monados.system.build.tools}",
      )
      ${choose config}
    ''
  );
}
