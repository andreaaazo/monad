# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ inputs, lib, ... }: {
  _module.args.copyOf =
    folder:
    let
      places = lib.filter (place: builtins.pathExists (folder + "/${place}")) [
        "flake.nix"
        "hosts"
        "people"
      ];

      state = builtins.hashString "sha256" (
        toString (
          map (
            place:
            builtins.path {
              name = place;
              path = folder + "/${place}";
            }
          ) places
        )
      );

      copied = folder + "/copied";
    in
    {
      command = {
        meta.description = "Copy the folder of your machines on a USB stick, encrypted with a passphrase";
        program = "${inputs.self}/scripts/copy";
        type = "app";
      };

      inherit state;

      warnOfChanges =
        lib.warnIf (builtins.pathExists copied && lib.fileContents copied != state)
          "hosts/, people/ or flake.nix changed after the last copy of this folder. Copy it again, with the folder where the stick is mounted in place of STICK: nix --extra-experimental-features 'nix-command flakes' run path:.#copy -- STICK";
    };
}
