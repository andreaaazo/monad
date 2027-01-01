# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  extendModules,
  lib,
  pkgs,
  ...
}:
let
  programs = lib.makeScope pkgs.newScope (_: {
    buildGoModule.override =
      changed: program:
      pkgs.buildGoModule.override changed (program // { version = "next"; });
  });

  next = extendModules {
    modules = [
      {
        _module.args.pkgs = lib.mkForce (pkgs // { inherit (programs) callPackage; });
        boot.initrd.kernelModules = [ "nbd" ];
        specialisation = lib.mkForce { };
      }
    ];
  };

  inputs = pkgs.writeText "inputs" (
    builtins.toJSON (
      map (built: built.drvAttrs) [
        (pkgs.callPackage ../program { programs = [ "monad-boot" ]; })
        (pkgs.callPackage ../program/archive.nix { })
        config.environment.etc."dbus-1".source
        config.environment.etc."systemd/system".source
        config.environment.etc."systemd/user".source
        config.system.build.etc
        config.system.build.etcMetadataImage
        config.system.build.initialRamdisk
        config.system.build.modulesClosure
        config.system.build.toplevel
        config.system.path
      ]
    )
  );
in
{
  nix.settings.substituters = lib.mkForce [ ];

  system.build = {
    next = next.config.system.build.toplevel;
    tools = pkgs.closureInfo {
      rootPaths = [
        inputs
        pkgs.python3
        pkgs.shellcheck-minimal
      ];
    };
  };
}
