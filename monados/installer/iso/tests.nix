# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  lib,
  machine,
  nixosSystem,
  ...
}:
let
  iso = nixosSystem {
    modules = [
      ./.
      {
        _file = toString ./tests.nix;
        nixpkgs.hostPlatform = "x86_64-linux";
      }
    ];
  };

  program =
    reference:
    import ./program.nix {
      inherit lib reference;
      inherit (iso) config pkgs;
      installer = null;
      repository = null;
      revision = null;
    };

  written = builtins.fromJSON (
    builtins.unsafeDiscardStringContext
      (program (machine { })).environment.etc."installer.json".text
  );

  pathsOf =
    path: field:
    if field ? fields then
      lib.concatLists (
        lib.mapAttrsToList (name: pathsOf (path ++ [ name ])) field.fields
      )
    else
      [ path ];
in
{
  testIsCompressedWithoutTheRacesOfMksquashfs = {
    expr =
      let
        inherit (iso.pkgs.squashfs-tools) patches version;
        names = map (patch: patch.name) patches;
      in
      lib.versionAtLeast version "4.7.6"
      || lib.all (fix: lib.elem "${fix}.patch" names) [
        "58f659e105c6f42343805b9204ecd6657c482dc2"
        "c96f0ecd47aabedd489dc0f8241894c8d068ce4f"
      ];
    expected = true;
  };

  testCarriesWhatMakesEachFileAndCheckOfTheHome = {
    expr =
      let
        offline = import ./offline.nix {
          inherit lib;
          reference = machine {
            settings.home-manager.users.alice =
              { pkgs, ... }:
              let
                example = name: pkgs.runCommandLocal "example-${name}" { } "touch $out";
              in
              {
                home = {
                  checks = map example [
                    "check"
                    "other-check"
                  ];
                  file = {
                    example.source = example "file";
                    example-off.enable = false;
                  };
                };
                xdg.configFile.example.source = example "setting";
              };
          };
          sources = [ ];
        };
      in
      lib.sort lib.lessThan (
        lib.filter (lib.hasPrefix "inputDerivation-example-") (
          lib.catAttrs "name" (lib.filter lib.isDerivation offline.isoImage.storeContents)
        )
      );
    expected = [
      "inputDerivation-example-check"
      "inputDerivation-example-file"
      "inputDerivation-example-other-check"
      "inputDerivation-example-setting"
    ];
  };

  testStartsFromAUsbStick = {
    expr = iso.config.system.build.image.usbBootable;
    expected = true;
  };

  testCarriesTheKeyThatMicrosoftPublishes = {
    expr = builtins.hashFile "sha1" (
      import ./microsoft-kek.nix { inherit (iso) pkgs; }
    );
    expected = "459ab6fb5e284d272d5e3e6abc8ed663829d632b";
  };

  testKnowsWhichNamesExistForEachSettingThatTakesOne = {
    expr = map (lib.concatStringsSep ".") (
      lib.filter (path: written.folders ? ${lib.last path}) (
        pathsOf [ ] written.schema
      )
    );
    expected = [
      "role.workstation.keyboard.layout"
      "timeZone"
    ];
  };

  testSaysOnWhichLayoutItTypes = {
    expr = written.keyMap;
    expected = "us";
  };

  testSaysWhereAnInstalledMachineKeepsItsKeys = {
    expr = written.installed;
    expected = {
      device = "/dev/disk/by-partlabel/disk-main-system";
      keys = "/persist/keys/sbctl";
      mounts = [
        {
          device = "/dev/mapper/system";
          options = "x-initrd.mount,noatime,compress=zstd:1,nosuid,nodev,subvol=@nix";
          path = "/nix";
        }
        {
          device = "/dev/mapper/system";
          options = "x-initrd.mount,noatime,compress=zstd:1,nosuid,nodev,noexec,subvol=@persist";
          path = "/persist";
        }
      ];
      name = "system";
    };
  };

  testCarriesTheProgramsThatMakeAndEnrollTheKeys = {
    expr = map (package: package.pname) (
      lib.subtractLists (program null).environment.systemPackages [
        iso.pkgs.age
        iso.pkgs.gnupg
        iso.pkgs.sbctl
      ]
    );
    expected = [ ];
  };
}
