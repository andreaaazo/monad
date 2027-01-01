# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  bashInteractive,
  btrfs-progs,
  buildGoModule,
  callPackage,
  coreutils,
  cryptsetup,
  dosfstools,
  gptfdisk,
  lib,
  lvm2,
  makeShellWrapper,
  mdadm,
  stdenvNoCC,
  systemd,
  util-linux,
}:
buildGoModule.override { stdenv = stdenvNoCC; } {
  pname = "monad-disks";
  version = "1";
  src = ./.;
  vendorHash = null;
  doCheck = false;
  env.CGO_ENABLED = 0;
  ldflags = [ "-s" ];
  nativeBuildInputs = [ makeShellWrapper ];
  outputs = [
    "out"
    "arrays"
  ];
  postInstall = ''
    moveToOutput bin/monad-arrays "$arrays"
    wrapProgram $out/bin/monad-disks --set PATH ${
      lib.makeBinPath [
        bashInteractive
        btrfs-progs
        (callPackage ../answers.nix { })
        (callPackage ../readable.nix { })
        coreutils
        cryptsetup
        dosfstools
        gptfdisk
        lvm2
        mdadm
        systemd
        util-linux
      ]
    }
  '';
}
