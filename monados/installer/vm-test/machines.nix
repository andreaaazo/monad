# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  hostPkgs,
  iso,
  lib,
  revision,
  ...
}:
let
  hosts = import ./hosts.nix { inherit lib; };

  folder = hostPkgs.linkFarm "hosts" (
    lib.concatMapAttrs (name: files: {
      "${name}/facter.json" = builtins.toFile "facter.json" (
        builtins.toJSON files.facter
      );
      "${name}/host.nix" = builtins.toFile "host.nix" (
        lib.generators.toPretty { } files.host
      );
    }) hosts
  );

  disc = hostPkgs.runCommand "hosts.img" {
    nativeBuildInputs = [ hostPkgs.erofs-utils ];
  } "cp --dereference --recursive ${folder} hosts && mkfs.erofs $out hosts";

  paths = {
    emulator =
      "${lib.getExe' hostPkgs.util-linux "enosys"} --syscall io_uring_setup"
      + " ${hostPkgs.qemu_test}/bin/qemu-system-x86_64";
    firmware = "${hostPkgs.OVMFFull.fd}/FV";
    hosts = disc;
    iso = "${iso}/iso/${iso.name}";
    variables = "${lib.getExe' hostPkgs.python3Packages.virt-firmware "virt-fw-vars"}";
  };
in
{
  name = "installer";

  globalTimeout = 60 * 60;

  qemu.forceAccel = true;

  extraPythonPackages = python: [
    (python.callPackage ../../tests/python.nix { } [ ./steps.py ])
  ];

  nodes = { };

  testScript = ''
    ${builtins.readFile ./machines.py}
    main(create_machine, ${builtins.toJSON paths}, "${toString revision}")
  '';
}
