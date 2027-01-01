# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  lib,
  modulesPath,
  pkgs,
  ...
}:
{
  imports = [
    (modulesPath + "/installer/netboot/netboot.nix")
    (modulesPath + "/profiles/minimal.nix")
    (modulesPath + "/profiles/perlless.nix")
  ];

  boot = {
    initrd = {
      includeDefaultModules = false;
      systemd.tpm2.enable = false;
    };
    kernelParams = [
      "console=ttyS0"
      "console=tty0"
      "gpt"
    ];
  };

  fonts.fontconfig.enable = false;

  netboot.squashfsCompression = "zstd -Xcompression-level 6";

  system = {
    build.memory = pkgs.linkFarm "installer-memory" (
      config.system.build.kexecTree.entries
      // {
        kexec = lib.getExe' pkgs.pkgsStatic.kexec-tools "kexec";
        keys = pkgs.writeText "keys" (
          lib.concatLines config.users.users.root.openssh.authorizedKeys.keys
        );
      }
    );
    stateVersion = lib.trivial.release;
  };
}
