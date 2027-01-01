# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  bios,
  choose,
  cloud,
  config,
  hostPkgs,
  inMemory,
  lib,
  reference,
  sources,
  ...
}:
let
  closure = import ../iso/closure.nix {
    inherit lib sources;
    inherit (reference) pkgs;
  };

  inputs = reference.pkgs.writeText "inputs" (
    builtins.toJSON (
      map (built: built.drvAttrs) [
        reference.config.environment.etc."dbus-1".source
        reference.config.environment.etc."systemd/system".source
        reference.config.environment.etc."systemd/user".source
        reference.config.system.path
      ]
    )
  );

  tools = reference.pkgs.closureInfo {
    rootPaths = with reference.pkgs; [
      composefs.dev
      erofs-utils
      inputs
      installShellFiles
      jq.dev
      libcap-text-verifier
      makeShellWrapper
      python3
      stdenvNoCC
    ];
  };

  keys = import (hostPkgs.path + "/nixos/tests/ssh-keys.nix") hostPkgs;

  address = if bios then "198.51.100.7" else "192.0.2.2";

  address6 = "2001:db8:1::7";

  gateways = [
    "172.31.1.1"
    "fe80::1"
  ];

  at = prefixLength: address: { inherit address prefixLength; };

  disks = [
    "-drive if=none,id=seed,format=raw,readonly=on,file=${seed}"
  ]
  ++ (
    if bios then
      [
        "-device virtio-blk-pci,drive=main,addr=5,bootindex=1"
        "-device ide-cd,drive=seed"
      ]
    else
      [
        "-device virtio-scsi-pci,addr=5"
        "-device scsi-hd,drive=main,bootindex=1"
        "-device scsi-cd,drive=seed"
      ]
  );

  seed =
    hostPkgs.runCommand "seed.iso" { nativeBuildInputs = [ hostPkgs.cdrkit ]; }
      ''
        cp ${builtins.toFile "meta-data" "instance-id: provider"} meta-data
        cp ${hostPkgs.writeText "user-data" ''
          #cloud-config
          ${builtins.toJSON {
            chpasswd = {
              expire = false;
              users = [
                {
                  name = "root";
                  password = "panel";
                  type = "text";
                }
              ];
            };
            runcmd = [ "touch /root/ran-by-the-panel" ];
            ssh_deletekeys = false;
            ssh_pwauth = true;
            users = [
              {
                name = "root";
                ssh_authorized_keys = [
                  keys.snakeOilEd25519PublicKey
                  keys.snakeOilPublicKey
                ];
              }
            ];
          }}
        ''} user-data
        ${lib.optionalString bios ''
          cp ${
            hostPkgs.writeText "network-config" (
              builtins.toJSON {
                ethernets.eth1 = {
                  addresses = [
                    "${address}/32"
                    "${address6}/128"
                  ];
                  gateway4 = lib.head gateways;
                  gateway6 = lib.last gateways;
                };
                version = 2;
              }
            )
          } network-config
        ''}
        genisoimage -joliet -rock -volid cidata -output "$out" *-*
      '';

  public =
    key:
    lib.concatStringsSep " " (
      lib.take 2 (lib.splitString " " (builtins.readFile (key + ".pub")))
    );

  found = hostPkgs.path + "/nixos/tests/initrd-network-ssh/id_ed25519";

  second = hostPkgs.path + "/nixos/tests/initrd-network-ssh/ssh_host_ed25519_key";

  alice = import ../../tests/person.nix // {
    sshKeys = {
      laptop = lib.removeSuffix " snakeoil" keys.snakeOilEd25519PublicKey;
      second = public second;
    };
  };

  mended = lib.recursiveUpdate alice { sshKeys.laptop = public found; };

  memoryOf =
    person:
    (inMemory "alice" { alice.monad.people.alice = person; })
    .config.system.build.memory;

  repository = lib.fileset.toSource {
    root = ../../.;
    fileset = import ./cloud-copied.nix { inherit lib; };
  };

  hanging = hostPkgs.runCommand "hanging" { } ''
    cp --recursive --no-preserve=mode ${repository} "$out"
    substituteInPlace "$out/modules/boot/bios.nix" \
      --replace-fail 'MONAD_PLATFORM = platform;' 'MONAD_PLATFORM = platform.overrideAttrs (old: {
        buildCommand = old.buildCommand + "
          chmod u+w $out/lzma_decompress.img
          printf \"\\353\\376\" | dd of=$out/lzma_decompress.img conv=notrunc
        ";
      });'
  '';

  device = hostPkgs.writeText "desk.json" (builtins.toJSON (import ./device.nix));

  person = hostPkgs.writeText "person.nix" (
    lib.generators.toPretty { } { inherit (alice) sshKeys; }
  );
in
{
  name = if bios then "cloud-bios" else "cloud-uefi";

  passthru.pieces =
    if bios then
      {
        cloud-bios = "by_bios(*given)";
        cloud-mended = "mended_by_bios(*given)";
      }
    else
      { cloud-uefi = "from_the_pc(*given)"; };

  extraPythonPackages = python: [
    (python.callPackage ../../tests/python.nix { } [
      ../../tests/keyboard.py
      ../../tests/typed.py
      ./steps.py
    ])
  ];

  globalTimeout = (if bios then 25 else 40) * 60;

  qemu.forceAccel = true;

  nodes = {
    provider = { pkgs, ... }: {
      boot.supportedFilesystems.btrfs = true;

      environment.systemPackages = [ pkgs.cryptsetup ];

      networking = {
        interfaces = lib.mkForce { };
        useNetworkd = true;
      };

      services = {
        cloud-init = {
          enable = true;
          network.enable = true;
        };
        openssh = {
          enable = true;
          settings.PermitRootLogin = "yes";
        };
      };

      virtualisation = {
        cores = 2;
        diskSize = 40960;
        efi.keepVariables = false;
        memorySize = 2048;
        qemu = {
          drives = lib.mkForce [ ];
          networkingOptions = lib.mkForce [ ];
          options = [
            ''-drive if=none,id=main,format=qcow2,discard=unmap,file="$NIX_DISK_IMAGE"''
          ]
          ++ disks;
        };
        useEFIBoot = !bios;
      };
    };

    pc = { pkgs, ... }: {
      environment = {
        etc = {
          found = {
            mode = "0400";
            source = found;
          };
          "found.pub".source = found + ".pub";
          owner = {
            mode = "0400";
            source = keys.snakeOilEd25519PrivateKey;
          };
          panel = {
            mode = "0400";
            source = keys.snakeOilPrivateKey;
          };
          second = {
            mode = "0400";
            source = second;
          };
          typed.source = ../../tests/typed.exp;
        };
        systemPackages = [
          pkgs.dnsmasq
          pkgs.expect
          pkgs.gitMinimal
          pkgs.netcat
        ];
      };

      networking = {
        firewall.enable = false;
        interfaces = lib.mkForce {
          eth1 = lib.mkMerge [
            { ipv4.addresses = [ (at 24 "192.0.2.1") ]; }
            (lib.mkIf bios {
              ipv4 = {
                addresses = map (at 32) [
                  "9.9.9.9"
                  (lib.head gateways)
                ];
                routes = [ (at 32 address) ];
              };
              ipv6 = {
                addresses = map (at 128) [
                  "2001:db8::1"
                  "2620:fe::fe"
                  (lib.last gateways)
                ];
                routes = [ (at 128 address6) ];
              };
            })
          ];
        };
      };

      nix.settings = {
        experimental-features = [
          "flakes"
          "nix-command"
        ];
        flake-registry = "";
        substituters = lib.mkForce [ ];
      };

      services = {
        dnsmasq = {
          enable = !bios;
          settings = {
            dhcp-ignore-clid = true;
            dhcp-option = "option:dns-server,192.0.2.1";
            dhcp-range = "${address},${address}";
            interface = "eth1";
            port = 0;
          };
        };
        getty.autologinUser = "root";
      };

      systemd.services."serial-getty@ttyS0".enable = lib.mkForce true;

      users.users.owner.isNormalUser = true;

      virtualisation = {
        additionalPaths =
          lib.optional bios hanging
          ++ [
            cloud
            device
            person
            reference.pkgs.nh
            repository
            tools
            (memoryOf alice)
            (memoryOf mended)
          ]
          ++ closure [ reference ];
        cores = 2;
        diskSize = 4096;
        memorySize = 3072;
      };
    };
  };

  testScript =
    { nodes, ... }:
    let
      inherit (nodes.provider.virtualisation) efi;
      paths = {
        inherit (efi) firmware variables;
        inherit
          address6
          device
          hanging
          person
          repository
          tools
          ;
        cloud = lib.getExe cloud;
        disks = toString disks;
        emulator = "${hostPkgs.qemu_test}/bin/qemu-system-x86_64";
        images = "${hostPkgs.qemu_test}/bin/qemu-img";
        provider = "${nodes.provider.system.build.vm}/bin/run-provider-vm";
        steps = "${../README.md}";
        updates = "${builtins.path {
          path = ../../README.md;
          name = "README.md";
        }}";
      };
    in
    ''
      ${builtins.readFile ./cloud.py}
      paths = ${builtins.toJSON paths}
      given = (create_machine, provider, pc, "${address}", paths)
      ${choose config}
    '';
}
