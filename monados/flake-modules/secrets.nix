# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ inputs, lib, ... }:
let
  encryptedIn =
    folder:
    lib.fileset.toList (
      lib.fileset.fileFilter (file: file.hasExt "sops.json") folder
    );
in
{
  _module.args.secretsOf =
    {
      folder,
      hosts,
      people,
    }:
    let
      owned = lib.genAttrs people (
        name:
        let
          dir = folder + "/people/${name}";
        in
        {
          files = encryptedIn dir;
          owner = dir + "/owner.pub";
        }
      );
    in
    {
      command = {
        meta.description = "Make the key of a person, and encrypt the secrets for their readers";
        program = "${inputs.self}/scripts/secrets/secrets";
        type = "app";
      };

      plan = import ../modules/secrets/plan.nix {
        files = encryptedIn folder;
        inherit hosts lib;
        people = owned;
        root = folder;
      };

      warnOfStrangers = import ../modules/secrets/strangers.nix {
        inherit lib;
        keys = map (name: folder + "/hosts/${name}/key.pub") (lib.attrNames hosts);
        people = owned;
        root = folder;
      };
    };
}
