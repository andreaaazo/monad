# SPDX-FileCopyrightText: 2027 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, onEachRole, ... }: {
  testRegistersNoCacheThatADiskSaysItIs = {
    expr = onEachRole (
      {
        boot,
        environment,
        services,
        ...
      }:
      lib.filter (name: name == "bcache-tools") (
        map lib.getName (
          environment.systemPackages
          ++ services.udev.packages
          ++ boot.initrd.services.udev.packages
          ++ boot.initrd.services.udev.binPackages
        )
      )
    );
    expected = {
      cloud = [ ];
      server = [ ];
      workstation = [ ];
    };
  };
}
