# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, ... }:
let
  words = [
    "--iter-time"
    "--pbkdf"
    "disabledModules"
    "luksAddKey"
    "luksConvertKey"
    "luksFormat"
  ];

  names = file: lib.any (word: lib.hasInfix word (lib.readFile file)) words;

  code =
    file:
    lib.any file.hasExt [
      "go"
      "json"
      "nix"
      "py"
      "sh"
    ];

  sources = lib.fileset.toList (
    lib.fileset.intersection (lib.fileset.fileFilter code ../.) (
      lib.fileset.unions [
        ../contracts
        ../core
        ../flake-modules
        ../hosts
        ../installer
        ../modules
        ../people
        ../roles
      ]
    )
  );
in
{
  testOnlyTheseFilesCouldWeakenTheKeyOfADisk = {
    expr = map (lib.path.removePrefix ../.) (lib.filter names sources);
    expected = [
      "./core/tests.nix"
      "./core/true-keys.nix"
      "./installer/program/internal/installation/rekey.go"
      "./installer/program/internal/installation/rekey_test.go"
      "./installer/vm-test/node.nix"
      "./modules/boot/vm-test/splash.nix"
      "./modules/boot/vm-test/wide.nix"
      "./modules/disks/layout-file.nix"
      "./modules/disks/passphrase-test.nix"
      "./modules/disks/program/cmd/monad-disks/close_test.go"
      "./modules/disks/program/cmd/monad-disks/replace_test.go"
      "./modules/disks/program/cmd/monad-disks/stick_test.go"
      "./modules/disks/program/cmd/monad-disks/trial_test.go"
      "./modules/disks/program/internal/sets/stick.go"
      "./modules/disks/tests/layout-file.nix"
      "./modules/disks/vm-test/cleared.py"
      "./modules/disks/vm-test/joined.py"
      "./modules/disks/vm-test/quick-keys.nix"
      "./modules/disks/vm-test/stick.py"
    ];
  };
}
