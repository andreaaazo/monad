# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  cloudHost,
  example,
  lib,
  machine,
  serverHost,
  ...
}:
let
  lacks = {
    compiler = _: prev: {
      writers = prev.writers // {
        makeScriptWriter = prev.writers.makeScriptWriter.override {
          makeBinaryWrapper = throw "The format asks for the compiler.";
        };
      };
    };
    zfs = _: _: { zfs = throw "The format asks for ZFS."; };
  };

  made = script: (builtins.tryEval script.drvPath).success;
in
{
  testMakesTheFormatOfEachRoleWithNoCompilerAndNoZfs = {
    expr =
      lib.mapAttrs
        (
          _: host:
          lib.mapAttrs (
            _: lack:
            made
              (machine {
                inherit host;
                settings.nixpkgs.overlays = [ lack ];
              }).config.system.build.diskoScript
          ) lacks
        )
        {
          cloud = cloudHost { };
          server = serverHost { };
          workstation = example;
        };
    expected = lib.genAttrs [ "cloud" "server" "workstation" ] (_: {
      compiler = true;
      zfs = true;
    });
  };

  testTheScriptOfDiskoStillAsksForBoth = {
    expr = lib.mapAttrs (
      _: lack:
      let
        inherit (machine { settings.nixpkgs.overlays = [ lack ]; }) config pkgs;
      in
      made (config.disko.devices._scripts { inherit pkgs; }).diskoScript
    ) lacks;
    expected = {
      compiler = false;
      zfs = false;
    };
  };
}
