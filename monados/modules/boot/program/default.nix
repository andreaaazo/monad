# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  buildGoModule,
  programs ? [ ],
  stdenvNoCC,
}:
buildGoModule.override { stdenv = stdenvNoCC; } {
  pname = "monad-guard";
  version = "1";
  src = ./.;
  vendorHash = null;
  subPackages = map (program: "cmd/${program}") programs;
  doCheck = false;
  env.CGO_ENABLED = 0;
  ldflags = [ "-s" ];
}
