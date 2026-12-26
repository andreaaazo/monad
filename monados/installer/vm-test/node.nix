# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  hostPkgs,
  installer,
  lib,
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

  repository = hostPkgs.runCommand "repository" { } ''
    mkdir --parents "$out/monados/hosts"
    cp --recursive ${source}/. "$out/monados"
    cp --dereference --recursive ${hostPkgs.linkFarm "files" files}/. "$out/monados"
  '';
in
{
  imports = [ ../iso ];

  disabledModules = [ ../iso/squashfs.nix ];

  _module.args = {
    inherit
      installer
      reference
      server
      repository
      sources
      ;
    revision = "trial";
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
