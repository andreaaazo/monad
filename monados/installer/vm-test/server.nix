# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  hostPkgs,
  installer,
  lib,
  reference,
  server,
  slices,
  sources,
  ...
}:
let
  node = import ./node.nix {
    inherit
      hostPkgs
      installer
      lib
      reference
      server
      sources
      ;
  };

  stick = "5d4b1808-be76-774d-88af-03c4c3a41761";

  person = data: builtins.toFile "person.nix" (lib.generators.toPretty { } data);

  sshKeys.laptop = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIHBsYWNlaG9sZGVyOiBub2JvZHkgaGFzIHRoaXMga2V5";

  sizes = {
    other = 40960;
    quick = 40960;
    slow = 38147;
  };

  pair = hostPkgs.nixos [
    slices
    {
      hardware.facter.report = {
        version = 1;
        system = "x86_64-linux";
        hardware = {
          cpu = [ { features = [ ]; } ];
          memory = [ ];
        };
      };
      monad = {
        disks = {
          enable = true;
          server = lib.importJSON ./pair.json // {
            inherit stick;
          };
        };
        persistence.enable = true;
      };
    }
  ];
in
{
  name = "installer-server";

  globalTimeout = 25 * 60;

  qemu.forceAccel = true;

  nodes.installer = {
    imports = [
      ./with-server.nix
      (node {
        "people/alice/person.nix" = person { inherit sshKeys; };
        "people/luke/person.nix" = person {
          inherit sshKeys;
          placeholder = true;
        };
      })
    ];

    virtualisation = {
      cores = 2;
      emptyDiskImages = [
        {
          size = 64;
          driveConfig.deviceExtraOpts.serial = "stick";
        }
      ];
      qemu = {
        networkingOptions = lib.mkForce [ "-nic none -device e1000e,romfile=" ];
        options = [
          "-cpu max,-aes"
        ]
        ++ map (
          name:
          "-drive if=none,id=${name},format=raw,file=${name},discard=unmap,detect-zeroes=unmap"
        ) (lib.attrNames sizes)
        ++ [
          "-device ich9-ahci,id=sata"
          "-device ide-hd,drive=slow,bus=sata.0,serial=slow,rotation_rate=1"
          "-device nvme,drive=quick,serial=quick"
          "-device virtio-blk-pci,drive=other,serial=other"
        ];
      };
    };
  };

  testScript = ''
    ${builtins.readFile ./steps.py}
    prepare_servers(
        installer,
        ${builtins.toJSON sizes},
        json.loads("""${builtins.readFile ./pair.json}"""),
        ("${pair.config.system.build.diskoScript}", "${stick}"),
    )
  '';
}
