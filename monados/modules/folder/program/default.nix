# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  age,
  buildGoModule,
  gitMinimal,
  lib,
  makeBinaryWrapper,
  nix,
  openssh,
}:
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
    openssh
  ];
  postInstall = ''
    wrapProgram $out/bin/monad-folder --set PATH ${
      lib.makeBinPath [
        gitMinimal
        nix
        openssh
      ]
    }
  '';
}
