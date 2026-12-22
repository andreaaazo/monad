# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ slices, ... }: {
  name = "power";

  globalTimeout = 5 * 60;

  qemu.forceAccel = true;

  nodes.monados = {
    imports = [ slices ];

    hardware.facter.report = {
      version = 1;
      system = "x86_64-linux";
      hardware.cpu = [ { features = [ "aes" ]; } ];
    };

    monad.power = {
      enable = true;
      battery = true;
    };

    boot.kernelModules = [ "test_power" ];
    boot.kernelParams = [ "ahci.mobile_lpm_policy=1" ];

    virtualisation = {
      qemu.options = [
        "-machine q35"
        "-audiodev none,id=card"
        "-device intel-hda"
        "-device hda-duplex,audiodev=card"
      ];
      graphics = false;
      restrictNetwork = true;
      vlans = [ ];
    };
  };

  testScript = ''
    ${builtins.readFile ./steps.py}
    main(monados)
  '';
}
