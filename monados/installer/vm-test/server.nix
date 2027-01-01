# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  bios,
  choose,
  config,
  hostPkgs,
  installer,
  lib,
  reference,
  server,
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

  keys = import (hostPkgs.path + "/nixos/tests/ssh-keys.nix") hostPkgs;

  person = data: builtins.toFile "person.nix" (lib.generators.toPretty { } data);

  sshKeys.laptop = lib.removeSuffix " snakeoil" keys.snakeOilEd25519PublicKey;

  sizes = {
    other = 40960;
    quick = 40960;
    slow = 38147;
    stick = 1024;
  };

  disks = [
    "-cpu max,-aes"
  ]
  ++ map (
    name:
    "-drive if=none,id=${name},format=raw,file=${name},discard=unmap,detect-zeroes=unmap"
  ) (lib.attrNames sizes)
  ++ [
    "-device ich9-ahci,id=sata"
    "-device ide-hd,drive=slow,bus=sata.0,serial=slow,rotation_rate=1${lib.optionalString bios ",bootindex=1"}"
    "-device nvme,drive=quick,serial=quick"
    "-device nvme,drive=other,serial=other"
    "-device qemu-xhci"
    "-device usb-storage,drive=stick,serial=stick,id=key"
  ];
in
{
  name = if bios then "installer-bios" else "installer-server";

  passthru.pieces = {
    installer-bios = "install_by_bios(installer, create_machine, sizes, paths)";
    installer-cut = "cut_format(installer, create_machine, sizes, paths)";
    installer-cut-start = "cut_starts(installer, create_machine, sizes, paths)";
    installer-repair = "repair_pair(installer, create_machine, sizes, paths)";
    installer-server = "install_servers(installer, create_machine, sizes, pair, paths)";
  }
  // lib.genAttrs (map (seed: "installer-loop-${toString seed}") (lib.range 1 8)) (
    name: "loop_cuts(installer, create_machine, sizes, paths, ${lib.removePrefix "installer-loop-" name})"
  );

  globalTimeout = 48 * 60;

  qemu.forceAccel = true;

  extraPythonPackages = python: [
    (python.callPackage ../../tests/python.nix { } [
      ../../tests/typed.py
      ./steps.py
    ])
  ];

  nodes.installer = {
    imports = [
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
      efi.keepVariables = false;
      qemu = {
        networkingOptions = lib.mkForce [ "-nic none -device e1000e,romfile=" ];
        options = disks;
      };
      useEFIBoot = !bios;
    };
  };

  testScript =
    { nodes, ... }:
    let
      inherit (nodes.installer.virtualisation) efi;
      paths = {
        inherit (efi) firmware variables;
        disks = toString disks;
        emulator = "${hostPkgs.qemu_test}/bin/qemu-system-x86_64";
        key = keys.snakeOilEd25519PrivateKey;
        ssh = lib.getExe hostPkgs.openssh;
      };
    in
    ''
      ${builtins.readFile ./server.py}
      sizes = ${builtins.toJSON sizes}
      pair = json.loads("""${builtins.readFile ./pair.json}""")
      paths = ${builtins.toJSON paths}
      ${choose config}
    '';
}
