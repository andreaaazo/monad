# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  lib,
  options,
  people,
  readWhole,
}:
let
  noLogins = lib.filter (name: !options.monad.users.name.type.check name) (
    lib.attrNames people
  );

  evaluated = lib.evalModules {
    modules = [
      {
        _file = toString ./people.nix;
        options.monad.people = lib.mkOption { inherit (options.monad.people) type; };
      }
    ]
    ++ lib.filter (person: builtins.pathExists person._file) (
      lib.attrValues people
    );
  };

  areRight =
    builtins.addErrorContext
      "while reading people/ for the ISO: mend the file that the error names. If it says sshKeys, write there ssh-ed25519 AAAA..., the first two words of the .pub file that ssh-keygen -t ed25519 makes"
      (readWhole {
        inherit lib;
        inherit (evaluated.options.monad) people;
      });
in
lib.throwIf (noLogins != [ ])
  "No login can have the name of ${
    lib.concatMapStringsSep ", " (name: "people/${name}") noLogins
  }: rename the folder, with small letters, digits, - and _ alone, 31 at most, and a letter or _ first. Then write the new name as user in the host.nix of each machine of that person."
  (builtins.seq areRight lib.id)
