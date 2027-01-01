# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  folder,
  hosts,
  lib,
  secrets,
}:
let
  within = place: folder + "/${place}";

  ofSecrets = file: file.name == "owner.pub" || file.hasExt "sops.json";

  carried = lib.fileset.unions (
    map within [
      "flake.lock"
      "flake.nix"
    ]
    ++ map (place: lib.fileset.maybeMissing (within place)) (
      [
        ".gitignore"
        "devices"
        "people"
      ]
      ++ map (host: "hosts/${host}") hosts
    )
  );
in
lib.throwIfNot (builtins.pathExists (within "flake.lock"))
  "The folder of this ISO has no flake.lock: run in that folder: nix flake update --flake path:."
  (
    lib.fileset.toSource {
      root = folder;
      fileset = lib.fileset.union (lib.fileset.unions (map within secrets)) (
        lib.fileset.intersection carried (
          lib.fileset.fileFilter (file: !ofSecrets file) folder
        )
      );
    }
  )
