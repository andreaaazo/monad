# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ buildGoModule, stdenvNoCC }:
buildGoModule.override { stdenv = stdenvNoCC; } {
  pname = "monad-guard";
  version = "1";
  src = ./.;
  vendorHash = null;
  doCheck = false;
  env.CGO_ENABLED = 0;
  ldflags = [ "-s" ];
}
