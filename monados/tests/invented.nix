# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, ... }:
let
  hashesIn =
    folder:
    lib.listToAttrs (
      map (file: {
        name = lib.removePrefix "${toString ../.}/" (toString file);
        value = builtins.hashFile "sha256" file;
      }) (lib.filesystem.listFilesRecursive folder)
    );

  marksIn =
    file: folder:
    lib.mapAttrs (
      name: _: (import (folder + "/${name}/${file}")).placeholder or false
    ) (builtins.readDir folder);
in
{
  testHoldsTheseInventedFilesAlone = {
    expr = hashesIn ../hosts // hashesIn ../people;
    expected = {
      "hosts/lando/facter.json" =
        "68c5e9834e3e435fd0f7db9c5543e6e53d132a97cdc6bc1fb9cebaad8c433e14";
      "hosts/lando/host.nix" =
        "1972ecf595490738b52298b854cd2c813538e33cde75aa2b98a1344e5b8c7bc3";
      "hosts/lando/key.pub" =
        "0189ae2d18061365254088b8ed9bf02ccf8bd7bf98cba63992ab492e9e205b5c";
      "hosts/r2d2/facter.json" =
        "070a2036d535ab0aaf6a8446c1d463e4d3d1def8b4d81f06bfce4dbd547467fe";
      "hosts/r2d2/host.nix" =
        "29e5af1739a3bb27e1a1b7a4f9a2ac1b4154cc3394c3b3894387d440176851b5";
      "hosts/r2d2/key.pub" =
        "89389a74745bf90d702f7edb040a979e459c5bca8ee2611c00a939c7bda65e70";
      "hosts/vader/facter.json" =
        "63cff4e0b42f3eb42e58931b8173e17c5ce26f922dd37713c331878e43701733";
      "hosts/vader/host.nix" =
        "319e4e703df1edb4b780aa0cf853b70e5b3c9b9ec3eab7a40930ac9a070d097a";
      "hosts/vader/key.pub" =
        "973f1d1443ec7e32049531820c19ae84fd51d9b590f46bba443ff8592152fadd";
      "people/luke/person.nix" =
        "ef3407cd313aae6568041b8e5f2e12f53a72f6438c9e5302ac3301d14f915088";
      "people/vader/person.nix" =
        "96fac8912c52d538f4df632cd94477f009f1e8cc67ec70673fad60be480a49b9";
    };
  };

  testMarksEachHostAndPersonAsInvented = {
    expr = {
      hosts = marksIn "host.nix" ../hosts;
      people = marksIn "person.nix" ../people;
    };
    expected = {
      hosts = {
        lando = true;
        r2d2 = true;
        vader = true;
      };
      people = {
        luke = true;
        vader = true;
      };
    };
  };
}
