# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }: {
  flake.lib.secrets.plan = import ../modules/secrets/plan.nix {
    files = lib.fileset.toList (
      lib.fileset.fileFilter (file: file.hasExt "sops.json") ../.
    );
    hosts = config.flake.nixosConfigurations;
    inherit lib;
    owner = ../modules/secrets/owner.pub;
    root = ../.;
  };
}
