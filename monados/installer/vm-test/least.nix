# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  hostPkgs,
  iso,
  lib,
  ...
}:
let
  inherit (hostPkgs) OVMFFull;

  keys = import (hostPkgs.path + "/nixos/tests/ssh-keys.nix") hostPkgs;

  sizes = {
    ssd = 38147;
    stick = 1024;
  };

  paths = {
    inherit (OVMFFull) firmware variables;
    disks = toString [
      "-cpu max,-aes"
      "-drive if=none,id=ssd,format=raw,file=ssd,discard=unmap,detect-zeroes=unmap"
      "-device ide-hd,drive=ssd,bus=ide.0,serial=ssd,rotation_rate=1"
      "-device qemu-xhci"
      "-drive if=none,id=stick,format=raw,file=stick"
      "-device usb-storage,drive=stick,serial=stick"
    ];
    emulator = import ./emulator.nix { inherit hostPkgs lib; };
    key = keys.snakeOilEd25519PrivateKey;
    medium = toString [
      "-vga std"
      "-nic none"
      "-device e1000e,romfile="
      "-drive if=none,id=iso,format=raw,readonly=on,file=${iso}/iso/${iso.name}"
      "-device usb-storage,drive=iso,bootindex=0"
    ];
    public = lib.removeSuffix " snakeoil" keys.snakeOilEd25519PublicKey;
    ssh = lib.getExe hostPkgs.openssh;
  };
in
{
  name = "installer-least";

  globalTimeout = 30 * 60;

  qemu.forceAccel = true;

  extraPythonPackages = python: [
    (python.callPackage ../../tests/python.nix { } [
      ../../tests/keyboard.py
      ../../tests/typed.py
      ./machines.py
      ./server.py
      ./steps.py
    ])
  ];

  nodes = { };

  testScript = ''
    ${builtins.readFile ./least.py}
    install_least(create_machine, ${builtins.toJSON sizes}, ${builtins.toJSON paths})
  '';
}
