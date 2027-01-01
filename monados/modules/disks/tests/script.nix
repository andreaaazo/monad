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
  another = {
    compiler = _: prev: {
      writers = prev.writers // {
        makeScriptWriter = prev.writers.makeScriptWriter.override {
          makeBinaryWrapper = prev.hello;
        };
      };
    };
    zfs = _: prev: { zfs = prev.hello; };
  };

  holding =
    overlays: host:
    machine {
      inherit host;
      settings.nixpkgs = { inherit overlays; };
    };

  format = { config, ... }: config.system.build.diskoScript.drvPath;

  formatOfDisko =
    { config, pkgs, ... }:
    (config.disko.devices._scripts { inherit pkgs; }).diskoScript.drvPath;
in
{
  testMakesTheFormatOfEachRoleWithNoCompilerAndNoZfs = {
    expr =
      lib.mapAttrs
        (
          _: host:
          format (holding [ ] host) == format (holding (lib.attrValues another) host)
        )
        {
          cloud = cloudHost { };
          server = serverHost { };
          workstation = example;
        };
    expected = {
      cloud = true;
      server = true;
      workstation = true;
    };
  };

  testTheScriptOfDiskoStillAsksForBoth = {
    expr = lib.mapAttrs (
      _: overlay:
      formatOfDisko (holding [ ] example)
      != formatOfDisko (holding [ overlay ] example)
    ) another;
    expected = {
      compiler = true;
      zfs = true;
    };
  };
}
