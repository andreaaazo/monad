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
    (modulesPath + "/installer/cd-dvd/iso-image.nix")
    (modulesPath + "/profiles/minimal.nix")
    (modulesPath + "/profiles/perlless.nix")
  ];

  isoImage = {
    edition = "monados";
    grubTheme = null;
    makeBiosBootable = false;
    makeEfiBootable = true;
    squashfsCompression = "xz -Xdict-size 100% -Xbcj x86";
  };

  system = {
    build.image = lib.mkForce (
      config.system.build.isoImage.override {
        usbBootable = true;
        isohybridMbrImage = "${pkgs.syslinux}/share/syslinux/isohdpfx.bin";
      }
    );
    stateVersion = lib.trivial.release;
  };
}
