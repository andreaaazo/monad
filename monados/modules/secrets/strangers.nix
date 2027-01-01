# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  keys,
  lib,
  people,
  root,
}:
let
  secretFiles = import ./files.nix { inherit lib; };

  hostKeys = map secretFiles.readKey (lib.filter secretFiles.holdsKey keys);

  listed =
    file:
    lib.concatMap (found: if lib.isList found then found else [ ]) (
      builtins.split "\"recipient\": *\"([^\"]*)\"" (builtins.readFile file)
    );

  strangersOf =
    person:
    lib.optionals (secretFiles.holdsKey person.owner) (
      map (file: {
        inherit file;
        keys = lib.subtractLists (hostKeys ++ [ (secretFiles.readKey person.owner) ]) (
          listed file
        );
      }) person.files
    );

  strange = lib.filter (entry: entry.keys != [ ]) (
    lib.concatMap strangersOf (lib.attrValues people)
  );

  describe =
    entry:
    "${lib.removePrefix "${toString root}/" (toString entry.file)}, by the key that ends in ${
      lib.concatMapStringsSep " and in " (
        key: lib.substring (lib.max 0 (lib.stringLength key - 12)) 12 key
      ) entry.keys
    }";
in
lib.warnIf (strange != [ ])
  "monad.secrets: whoever has a key that is of no machine and no owner here still opens ${
    lib.concatMapStringsSep "; " describe strange
  }. Run nix run path:.#secrets -- sync COPY, with a copy of the key of the owner, then change the values."
