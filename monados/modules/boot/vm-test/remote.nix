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

  second =
    hostPkgs.runCommand "second"
      {
        nativeBuildInputs = [
          (hostPkgs.python3.withPackages (python: [ python.cryptography ]))
        ];
      }
      ''
        python3 ${./key.py} >"$out"
      '';

  source = import ./source.nix { inherit lib; };

  added = builtins.toFile "next.nix" ''
    { lib, self, ... }: {
      options.flake.lib = lib.mkOption {
        apply = given: given // {
          machines =
            folder:
            let
              made = given.machines folder;
              inherit (made.nixosConfigurations.monados.config) monad;
            in
            made // {
              nixosConfigurations.monados =
                self.legacyPackages.x86_64-linux.test-slice.entries.update-remote.nodes.monados.system.build.next monad;
            };
        };
      };
    }
  '';

  repository = hostPkgs.runCommand "repository" { } ''
    mkdir "$out"
    cp --recursive --no-preserve=mode ${source} "$out/monados"
    cp ${added} "$out/monados/next.nix"
    substituteInPlace "$out/monados/flake.nix" \
      --replace-fail '[ ./flake-modules ]' '[ ./flake-modules ./next.nix ]'
  '';

  folder = hostPkgs.linkFarm "machines" {
    "flake.nix" = ../../../template/flake.nix;
    "hosts/monados/facter.json" = ../../../installer/iso/reference.json;
    "hosts/monados/host.nix" = ../../../tests/server.nix;
    "hosts/monados/key.pub" = ../../secrets/vm-test/key.pub;
    "hosts/other/host.nix" = ../../../tests/host.nix;
    "hosts/other/other.sops.json" = secret;
    "people/alice/person.nix" = ./person.nix;
    "people/other/person.nix" = ../../../tests/person.nix;
  };

  newest = builtins.hashString "sha1" "${repository}";

  older = builtins.hashString "sha1" newest;

  lock = builtins.toJSON {
    nodes = {
      monad =
        let
          release = {
            dir = "monados";
            owner = "andreaaazo";
            repo = "monad";
            type = "github";
          };
        in
        {
          locked = release // {
            rev = older;
          };
          original = release // {
            ref = "stable";
          };
        };
      root.inputs.monad = "monad";
    };
    root = "root";
    version = 7;
  };

  certificate =
    hostPkgs.runCommand "certificate" { nativeBuildInputs = [ hostPkgs.openssl ]; }
      ''
        mkdir "$out"
        openssl req -x509 -newkey ed25519 -nodes -days 36500 -subj /CN=github.com \
          -addext subjectAltName=DNS:github.com,DNS:api.github.com \
          -keyout "$out/key" -out "$out/certificate"
      '';

  packages = {
    inherit ((lib.importJSON ../../../flake.lock).nodes.nixpkgs.locked) narHash rev;
  };

  nixpkgs = lib.findFirst (
    source: source == toString hostPkgs.path
  ) (throw "nixpkgs is not among the sources") sources;

  forge = hostPkgs.runCommand "forge" { } ''
    mkdir --parents "$out/repos/andreaaazo/monad/commits" "$out/andreaaazo/monad/archive" \
      "$out/NixOS/nixpkgs/archive"
    echo '{"sha":"${newest}","commit":{"tree":{"sha":"${newest}"}}}' \
      >"$out/repos/andreaaazo/monad/commits/stable"
    tar --create --gzip --file "$out/andreaaazo/monad/archive/${newest}.tar.gz" \
      --directory ${repository} --transform 's|^[.]|monad|' .
    ln --symbolic ${newest}.tar.gz "$out/andreaaazo/monad/archive/${older}.tar.gz"
    tar --create --directory ${builtins.storeDir} ${baseNameOf nixpkgs} \
      | gzip --fast >"$out/NixOS/nixpkgs/archive/${packages.rev}.tar.gz"
  '';

  reaches = address: {
    networking.hosts.${address} = [
      "api.github.com"
      "github.com"
    ];
    security.pki.certificateFiles = [ "${certificate}/certificate" ];
  };
in
{
  imports = [ ./parts.nix ];

  name = lib.mkOverride 40 "update-remote";
  passthru.pieces = lib.mkForce {
    update-alone = "pc_lost(installer, monados, client, server, remote)";
    update-cut = "pc_off(installer, monados, client, server, remote)";
    update-remote = "by_the_steps(installer, monados, client, server, remote)";
  };
  extraPythonPackages = python: [
    (python.callPackage ../../../tests/python.nix { } [ ../../../tests/typed.py ])
  ];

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
        imports = [ (reaches "192.0.2.1") ];

        environment.etc."monad/flake.lock" =
          lib.mkIf (!config.monad.nix.part.files ? "flake.lock")
            {
              mode = "0444";
              text = lock;
            };

        monad = {
          boot.server.minutes = 5;
          journal.enable = true;
          nix = {
            enable = true;
            folder = false;
            nixpkgs = packages;
            origin = "alice/monad";
            part = {
              fields = [ "sshKeys" ];
              files = {
                "flake.nix" = ../../../template/flake.nix;
                "hosts/monados/facter.json" = ../../../installer/iso/reference.json;
              };
              hosts.monados = ../../../tests/server.nix;
              people.alice = ./person.nix;
            };
            sources = false;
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
          ssh.keys = lib.mkForce (import ./person.nix).sshKeys;
        };

        nix.settings.substituters = lib.mkForce [ ];

        specialisation = lib.mkForce { };

        system.build = {
          next =
            monad:
            let
              system = extendModules {
                modules = [
                  {
                    monad = {
                      nix.part = lib.mapAttrs (_: lib.mkForce) {
                        inherit (monad.nix.part)
                          fields
                          files
                          hosts
                          people
                          ;
                      };
                      ssh.keys = lib.mkOverride 40 monad.ssh.keys;
                    };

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

          downloads = pkgs.closureInfo { rootPaths = sources ++ [ pkgs.age ]; };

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
      imports = [ (reaches "127.0.0.1") ];

      environment = {
        etc.typed.source = ../../../tests/typed.exp;
        systemPackages = [
          pkgs.expect
          pkgs.gitMinimal
        ];
      };

      nix.settings = {
        experimental-features = [ "flakes" ];
        flake-registry = "";
        substituters = lib.mkForce [ ];
      };

      services.nginx = {
        enable = true;
        virtualHosts."github.com" = {
          onlySSL = true;
          root = "/srv/forge";
          serverAliases = [ "api.github.com" ];
          sslCertificate = "${certificate}/certificate";
          sslCertificateKey = "${certificate}/key";
        };
      };

      systemd.tmpfiles.settings.owner = {
        "/home/owner/.ssh".d = {
          mode = "0700";
          user = "owner";
        };
        "/home/owner/.ssh/id_ed25519".C = {
          argument = "${keys.snakeOilEd25519PrivateKey}";
          mode = "0600";
          user = "owner";
        };
        "/srv/forge".C.argument = "${forge}";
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
      ${builtins.readFile ./remote.py}
      ${import ./server-script.nix {
        inherit hostPkgs lib;
        inherit (nodes) monados;
        inherit (servers) stick;
        second = nodes.monados;
      }}
      remote = Remote(
          readme="${
            builtins.path {
              path = ../../../README.md;
              name = "README.md";
            }
          }",
          guide="${
            builtins.path {
              path = ../../../installer/README.md;
              name = "guide.md";
            }
          }",
          folder="${folder}",
          older="${older}",
          newest="${newest}",
          key="${../../secrets/vm-test/key.txt}",
          public="${../../secrets/vm-test/key.pub}",
          second="${second}",
          tools="${nodes.monados.system.build.tools}",
          downloads="${nodes.monados.system.build.downloads}",
      )
      ${choose config}
    ''
  );
}
