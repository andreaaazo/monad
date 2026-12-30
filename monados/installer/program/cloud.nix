# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  cloud-server,
  cpio,
  gitMinimal,
  installer,
  lib,
  nixfmt,
  nixpkgs,
  openssh,
  options,
  pkgs,
  schema ? import ./schema.nix { inherit lib; },
  writeShellApplication,
  writeText,
}:
let
  questions = import ./questions.nix {
    inherit
      lib
      nixpkgs
      options
      pkgs
      schema
      ;
  };

  program = (installer.override { command = "cloud"; }).overrideAttrs {
    subPackages = [ "cmd/cloud" ];
  };
in
writeShellApplication {
  name = "cloud";
  passthru = { inherit questions; };
  runtimeEnv = {
    MONADOS_QUESTIONS = writeText "questions.json" (builtins.toJSON questions);
    MONADOS_SERVER = cloud-server;
  };
  runtimeInputs = [
    cpio
    gitMinimal
    nixfmt
    openssh
  ];
  text = ''exec ${lib.getExe program} "$@"'';
}
