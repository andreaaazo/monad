# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  lib,
  machine,
  onEachRole,
  workstation,
  ...
}:
let
  fastConnectable =
    bluetooth:
    (machine { host = workstation { inherit bluetooth; }; })
    .config.hardware.bluetooth.settings.General.FastConnectable;
in
{
  testKeepsThePairingsOfAWorkstation = {
    expr = onEachRole (
      config: lib.elem "/var/lib/bluetooth" config.monad.persistence.directories
    );
    expected = {
      cloud = false;
      server = false;
      workstation = true;
    };
  };

  testRunsOnAWorkstationWhoseReportListsNoAdapter = {
    expr = onEachRole (config: config.hardware.bluetooth.enable);
    expected = {
      cloud = false;
      server = false;
      workstation = true;
    };
  };

  testListensOftenWhenFast = {
    expr = fastConnectable "fast";
    expected = true;
  };

  testListensSeldomWhenSaving = {
    expr = fastConnectable "saving";
    expected = false;
  };

  testAddsToBluezTheFixesThatItsVersionLacks = {
    expr =
      let
        inherit (machine { }) config pkgs;
      in
      map (patch: patch.name) (
        lib.lists.removePrefix pkgs.bluez.patches config.hardware.bluetooth.package.patches
      );
    expected = [
      "985e643d78b09afc81d606bc0a08581fc05b1b15.patch"
      "ae6c543e892f1fc55d16584ce1ef02e1969352af.patch"
      "308e3536688c0011e11b2d9bfdc94cb38e52c060.patch"
      "bd8989620ed6e80755f06cfdb18f5b4a3913493c.patch"
      "97521ab4dd79a38b2c30d8d664b4e11f86680e88.patch"
      "58088149872d014684a582fdb7ad01a5180c9bc5.patch"
      "381b5d0d208972586282116d333865ba93b8dec2.patch"
      "73ccf6d83e6a1c65bd4971c6e35da16520f7d74e.patch"
      "b21c216d580cf303681bfe9eab60a5414d8b6cc0.patch"
      "f0ddbc7aaaf60f12871eacf05ad132e98e058a83.patch"
      "6475b75e7e0e4f62b032e743df11a6f76836d564.patch"
    ];
  };

  testLeavesBluezAsItIsOnceItsVersionHasTheFixes = {
    expr =
      let
        inherit
          (machine {
            settings.nixpkgs.overlays = [
              (_: prev: {
                bluez = prev.bluez // {
                  version = "5.88";
                };
              })
            ];
          })
          config
          pkgs
          ;
      in
      {
        inherit (config.hardware.bluetooth.package) version;
        untouched = config.hardware.bluetooth.package == pkgs.bluez;
      };
    expected = {
      version = "5.88";
      untouched = true;
    };
  };
}
