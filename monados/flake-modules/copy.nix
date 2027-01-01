# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ inputs, lib, ... }: {
  _module.args.copyOn =
    pkgs: nix:
    let
      tools = {
        age = pkgs.callPackage ../modules/folder/age.nix { };
        inherit (pkgs) coreutils gitMinimal gnutar;
        "nix^out" = nix;
        "jq^bin" = lib.getBin pkgs.jq;
      };

      held = pkgs.writeText "held.bash" ''
        use_pinned() {
          case ''${1} in
          ${lib.concatStrings (
            lib.mapAttrsToList (name: tool: ''
              '${name}') pinned=${tool} ;;
            '') tools
          )}
            *) cannot_fetch 69 "this machine holds no ''${1}" ;;
          esac
        }
      '';
    in
    "${
      pkgs.runCommandLocal "monad-copy" { } ''
        mkdir --parents "$out/scripts"
        cp ${../scripts/copy} "$out/scripts/copy"
        cp ${../scripts/folder.bash} "$out/scripts/folder.bash"
        cp ${../scripts/frame.bash} "$out/scripts/frame.bash"
        cat ${../scripts/pinned.bash} ${held} >"$out/scripts/pinned.bash"
        patchShebangs "$out/scripts/copy"
        sed --quiet "s/.*use_pinned '\([^']*\)'.*/\1/p" "$out/scripts/copy" |
          while read -r tool; do
            bash -c 'source "$1/scripts/pinned.bash" && use_pinned "$2"' check "$out" "$tool"
          done
      ''
    }/scripts/copy";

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
          "hosts/, people/ or flake.nix changed after the last copy of this folder. Plug its stick in, on a PC with monadOS, or mount it and type, with the folder where it is in place of STICK: nix --extra-experimental-features 'nix-command flakes' run path:.#copy -- STICK";
    };

  perSystem = { pkgs, ... }: {
    packages.restore = pkgs.callPackage ../modules/folder/program/restore.nix { };
  };
}
