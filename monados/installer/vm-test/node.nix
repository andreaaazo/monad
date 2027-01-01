# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  hostPkgs,
  installer,
  lib,
  machines ? null,
  reference,
  server,
  sources,
}:
files:
{ config, ... }:
let
  source = lib.fileset.toSource {
    root = ../../.;
    fileset = import ./copied.nix { inherit lib; };
  };

  data = import ./folder.nix { pkgs = hostPkgs; } files;

  repository = hostPkgs.runCommand "repository" { } ''
    mkdir "$out"
    cp --recursive ${source} "$out/monados"
  '';
in
{
  imports = [ ../iso ];

  disabledModules = [
    ../iso/grub.nix
    ../iso/squashfs.nix
    ../iso/syslinux.nix
  ];

  _module.args = {
    choices = { };
    inherit
      data
      installer
      reference
      server
      repository
      sources
      ;
    revision = null;
  };

  isoImage = {
    makeBiosBootable = lib.mkForce false;
    storeContents = lib.mkIf (machines != null) (
      lib.mkForce (
        import ../iso/closure.nix {
          inherit lib sources;
          inherit (reference) pkgs;
        } machines
      )
    );
  };

  systemd.services = {
    register-nix-paths.script = lib.mkForce ''
      [[ $(</proc/cmdline) =~ regInfo=([^ ]*) ]]
      ${lib.getExe' config.nix.package.out "nix-store"} --load-db <"''${BASH_REMATCH[1]}"
    '';
    "serial-getty@ttyS0".enable = lib.mkForce true;
  };

  users.users.root.hashedPasswordFile = lib.mkForce null;

  virtualisation = {
    additionalPaths = config.isoImage.storeContents;
    diskImage = null;
    graphics = false;
    memorySize = 4096;
    vlans = [ ];
  };
}
