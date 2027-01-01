# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  buildGoModule,
  callPackage,
  gitMinimal,
  iproute2,
  lib,
  makeBinaryWrapper,
  nftables,
  nix,
  openssh,
  systemd,
  util-linux,
  wireguard-tools,
}:
let
  age = callPackage ../age.nix { };
in
buildGoModule {
  pname = "monad-folder";
  version = "1";
  src = ./.;
  vendorHash = null;
  doCheck = false;
  subPackages = [ "cmd/monad-folder" ];
  env.CGO_ENABLED = 0;
  ldflags = [ "-s" ];
  nativeBuildInputs = [ makeBinaryWrapper ];
  nativeCheckInputs = [
    age
    gitMinimal
    nix
    openssh
    util-linux
  ];
  postInstall = ''
    wrapProgram $out/bin/monad-folder --set PATH ${
      lib.makeBinPath [
        age
        gitMinimal
        iproute2
        nftables
        nix
        openssh
        systemd
        util-linux
        wireguard-tools
      ]
    }
  '';
}
