# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  lib,
  ruler,
  slices,
  ...
}:
let
  person = "alice";

  soundCard = { config, pkgs, ... }: {
    environment = {
      etc."benchmark.json".text = builtins.toJSON {
        settings = {
          pipewire.wantedBy = config.systemd.user.services.pipewire.wantedBy;
          rtkit = config.security.rtkit.enable;
          wireplumber = config.services.pipewire.wireplumber.extraConfig;
        };
        versions = {
          NixOS = lib.version;
          Linux = config.boot.kernelPackages.kernel.version;
          PipeWire = config.services.pipewire.package.version;
          WirePlumber = config.services.pipewire.wireplumber.package.version;
        }
        // ruler ./machines.nix;
      };
      systemPackages = [
        pkgs.pulseaudio
        pkgs.stress-ng
      ];
    };

    services.getty.autologinUser = person;

    virtualisation = {
      cores = 2;
      graphics = false;
      qemu.options = [
        "-audiodev none,id=card"
        "-device intel-hda"
        "-device hda-duplex,audiodev=card"
      ];
      restrictNetwork = true;
      vlans = [ ];
    };
  };

  monados = mode: {
    imports = [
      soundCard
      slices
    ];

    monad = {
      audio = {
        enable = true;
        inherit mode;
      };
      persistence.enable = true;
      users = {
        enable = true;
        name = person;
      };
    };

    networking.resolvconf.enable = false;
    services.userborn.enable = true;
    time.timeZone = "UTC";
    users.users = {
      root.hashedPassword = lib.mkForce null;
      ${person}.hashedPasswordFile = lib.mkForce null;
    };

    virtualisation.fileSystems."/persist" = {
      device = "tmpfs";
      fsType = "tmpfs";
      neededForBoot = true;
    };
  };
in
{
  name = "audio";

  globalTimeout = 20 * 60;

  qemu.forceAccel = true;

  nodes = {
    nixos = {
      imports = [ soundCard ];

      services.pipewire = {
        enable = true;
        pulse.enable = true;
      };

      users.users.${person}.isNormalUser = true;
    };

    saving = monados "saving";

    fast = monados "fast";
  };

  testScript = ''
    ${builtins.readFile ./measures.py}
    main(driver, [nixos, saving, fast])
  '';
}
