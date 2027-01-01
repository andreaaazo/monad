# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  age,
  buildGoModule,
  command ? "installer",
  gnupg,
  lib,
  stdenvNoCC,
}:
buildGoModule.override { stdenv = stdenvNoCC; } {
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
  env.CGO_ENABLED = 0;
  ldflags = [
    "-s"
    "-w"
  ];
  passthru = { inherit age gnupg; };
  meta.mainProgram = command;
}
