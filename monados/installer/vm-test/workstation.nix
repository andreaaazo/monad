# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  hostPkgs,
  installer,
  lib,
  reference,
  sources,
  ...
}:
let
  host = lib.recursiveUpdate (import ../../tests/host.nix) {
    role.workstation = {
      disks.main = {
        device = "/dev/disk/by-id/virtio-main";
        type = "hdd";
      };
      user = "tester";
    };
  };

  source = lib.fileset.toSource {
    root = ../../.;
    fileset = lib.fileset.unions [
      ../../contracts
      ../../core
      ../../flake-modules
      ../../flake.lock
      ../../flake.nix
      ../../modules
      ../../roles
    ];
  };

  repository = hostPkgs.runCommand "repository" { } ''
    mkdir --parents "$out/monados/hosts/trial" "$out/monados/people/tester"
    cp --recursive ${source}/. "$out/monados"
    cp ${
      builtins.toFile "host.nix" (lib.generators.toPretty { } host)
    } "$out/monados/hosts/trial/host.nix"
    cp ${../../tests/person.nix} "$out/monados/people/tester/person.nix"
  '';
in
{
  name = "installer-workstation";

  globalTimeout = 25 * 60;

  qemu.forceAccel = true;

  nodes.installer = { config, ... }: {
    imports = [ ../iso ];

    disabledModules = [ ../iso/squashfs.nix ];

    _module.args = {
      inherit
        installer
        reference
        repository
        sources
        ;
      revision = "trial";
    };

    systemd.services = {
      register-nix-paths.script = lib.mkForce ''
        [[ $(</proc/cmdline) =~ regInfo=([^ ]*) ]]
        ${lib.getExe' config.nix.package.out "nix-store"} --load-db <"''${BASH_REMATCH[1]}"
      '';
      "serial-getty@ttyS0".enable = lib.mkForce true;
    };

    users.users.root.hashedPasswordFile = lib.mkForce null;

    virtualisation = {
      additionalPaths = config.isoImage.storeContents;
      cores = 4;
      diskImage = null;
      efi.keepVariables = false;
      emptyDiskImages = [
        {
          size = 16384;
          driveConfig.deviceExtraOpts.serial = "main";
        }
      ];
      graphics = false;
      memorySize = 4096;
      qemu.networkingOptions = lib.mkForce [ "-nic none" ];
      useEFIBoot = true;
      vlans = [ ];
    };
  };

  testScript = { nodes, ... }: ''
    ${builtins.readFile ./steps.py}
    cut_and_install(
        installer,
        create_machine,
        "${hostPkgs.qemu_test}/bin/qemu-system-x86_64",
        "${nodes.installer.virtualisation.efi.firmware}",
    )
  '';
}
