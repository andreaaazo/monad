# SPDX-FileCopyrightText: 2027 Andrea Zorzi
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
  pname = "stories";
  version = "1";
  src = ./.;
  vendorHash = null;
  doCheck = false;
  env.CGO_ENABLED = 0;
  nativeBuildInputs = [ makeBinaryWrapper ];
  buildPhase = ''
    runHook preBuild
    go test -c -o stories ./internal/look
    runHook postBuild
  '';
  installPhase = ''
    runHook preInstall
    install -D --target-directory=$out/bin stories
    wrapProgram $out/bin/stories --prefix PATH : ${
      lib.makeBinPath [
        age
        gitMinimal
        openssh
        util-linux
      ]
    }
    runHook postInstall
  '';
  meta.mainProgram = "stories";
}
