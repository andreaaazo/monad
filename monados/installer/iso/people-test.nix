# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  inputs,
  keyed,
  lib,
  offline,
  ...
}:
let
  isoOf =
    folder: (inputs.self.lib.machines folder).packages.x86_64-linux.iso.type;

  isoWith =
    files:
    isoOf (
      import ../vm-test/folder.nix { inherit (offline.reference) pkgs; } (
        lib.mapAttrs' (
          name: text: lib.nameValuePair "people/${name}" (builtins.toFile "file" text)
        ) files
      )
    );

  long = lib.strings.replicate 31 "a";

  right = lib.generators.toPretty { } keyed;
in
{
  testMakesAnIsoOfTheInventedPeopleAndOfAFolderWithNobody = {
    expr = map isoOf [
      ../../.
      ../../template
    ];
    expected = [
      "derivation"
      "derivation"
    ];
  };

  testMakesAnIsoOfWhoeverTheInstallerCanStillAsk = {
    expr = isoWith {
      "${long}/person.nix" = right;
      "_bob-2/person.nix" = "{ }";
      "carol/owner.pub" = "age1pq1carol";
    };
    expected = "derivation";
  };

  testRefusesAPersonWhoseFolderHasANameThatNoLoginCanHave = {
    expr = isoWith {
      "2nd/person.nix" = right;
      "Andrea/person.nix" = right;
      "a${long}/person.nix" = right;
      "bob/person.nix" = right;
      "dave.r/owner.pub" = "age1pq1dave";
    };
    expectedError.msg = "the name of people/2nd, people/Andrea, people/a${long}, people/dave.r: ";
  };

  testRefusesAPersonWhoseFileDoesNotParse = {
    expr = isoWith { "bob/person.nix" = "{\n  sshKeys = { }\n}\n"; };
    expectedError.msg = "syntax error, unexpected '}', expecting ';'";
  };

  testRefusesAKeyThatIsNotEd25519AndNamesItsFile = {
    expr = isoWith {
      "bob/person.nix" = ''{ sshKeys.laptop = "ssh-rsa AAAAB3NzaC1yc2E"; }'';
    };
    expectedError.msg = "monad.people.bob.sshKeys.laptop' is not of type (.|\n)*/people/bob/person.nix': \"ssh-rsa ";
  };
}
