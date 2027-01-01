# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  age,
  buildGoModule,
  command ? "installer",
  gitMinimal,
  lib,
}:
buildGoModule {
  pname = command;
  version = "1";
  src = lib.fileset.toSource {
    root = ./.;
    fileset = lib.fileset.unions [
      (./cmd + "/${command}")
      ./go.mod
      ./internal
    ];
  };
  vendorHash = null;
  doCheck = false;
  nativeCheckInputs = [ gitMinimal ];
  env.CGO_ENABLED = 0;
  ldflags = [
    "-s"
    "-w"
  ];
  passthru = { inherit age; };
  meta.mainProgram = command;
}
