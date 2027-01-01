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
  util-linux,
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
    wrapProgram $out/bin/restore \
      --set MONAD_FOLDER_DOOR ${lib.escapeShellArg (builtins.toJSON (import ../door.nix))} \
      --set PATH ${
        lib.makeBinPath [
          age
          gitMinimal
          openssh
          util-linux
        ]
      }
  '';
  meta.mainProgram = "restore";
}
