# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  age,
  buildGoModule,
  gitMinimal,
  lib,
  makeBinaryWrapper,
  openssh,
}:
buildGoModule {
  pname = "restore";
  version = "1";
  src = ./.;
  vendorHash = null;
  doCheck = false;
  subPackages = [ "cmd/restore" ];
  env.CGO_ENABLED = 0;
  ldflags = [ "-s" ];
  nativeBuildInputs = [ makeBinaryWrapper ];
  postInstall = ''
    wrapProgram $out/bin/restore --set PATH ${
      lib.makeBinPath [
        age
        gitMinimal
        openssh
      ]
    }
  '';
  meta.mainProgram = "restore";
}
