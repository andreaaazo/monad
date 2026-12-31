# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  folder,
  hosts,
  lib,
}:
let
  ofSecrets = file: file.name == "owner.pub" || file.hasExt "sops.json";
in
lib.throwIfNot (builtins.pathExists (folder + "/flake.lock"))
  "The folder of this ISO has no flake.lock: run in that folder: nix flake update --flake path:."
  (
    lib.fileset.toSource {
      root = folder;
      fileset =
        lib.fileset.intersection (lib.fileset.fileFilter (file: !ofSecrets file) folder)
          (
            lib.fileset.unions (
              [
                (folder + "/flake.lock")
                (folder + "/flake.nix")
              ]
              ++ map (name: lib.fileset.maybeMissing (folder + "/${name}")) (
                [
                  ".gitignore"
                  "people"
                ]
                ++ map (host: "hosts/${host}") hosts
              )
            )
          );
    }
  )
