# SPDX-FileCopyrightText: 2027 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, slices, ... }:
let
  person = "alice";
in
{
  name = "desktop";

  globalTimeout = 5 * 60;

  node.pkgsReadOnly = false;

  qemu.forceAccel = true;

  extraPythonPackages = python: [
    (python.callPackage ../../../tests/python.nix { } [
      ../../home/vm-test/steps.py
    ])
  ];

  nodes.monados = { pkgs, ... }: {
    imports = [ slices ];

    monad = {
      desktop = {
        enable = true;
        compositor = "hyprland";
      };
      graphics = {
        enable = true;
        battery = false;
      };
      home = {
        enable = true;
        git = {
          author = "Alice Rossi";
          email = "alice@example.org";
        };
        keyboards = { };
      };
      keyboard = {
        enable = true;
        layout = "us";
      };
      persistence.enable = true;
      users = {
        enable = true;
        name = person;
      };
    };

    environment.systemPackages = [
      pkgs.imagemagick
      pkgs.vulkan-tools
      (pkgs.writers.writePython3Bin "ask-the-portal" {
        libraries = python: [
          python.dbus-python
          python.pygobject3
        ];
      } (builtins.readFile ./ask.py))
      (pkgs.writeShellApplication {
        name = "take-a-frame";
        runtimeEnv.GST_PLUGIN_SYSTEM_PATH_1_0 = lib.makeSearchPath "lib/gstreamer-1.0" [
          pkgs.gst_all_1.gst-plugins-base
          pkgs.gst_all_1.gst-plugins-good
          pkgs.gst_all_1.gstreamer.out
          pkgs.pipewire
        ];
        text = ''
          ${lib.getExe' pkgs.gst_all_1.gstreamer.bin "gst-launch-1.0"} --quiet \
            pipewiresrc path="$1" num-buffers=3 ! videoconvert ! pngenc snapshot=true ! filesink location="$2"
        '';
      })
    ];

    hardware.facter.report.hardware.graphics_card = [ { vendor.hex = "1234"; } ];
    networking.resolvconf.enable = false;
    services.userborn.enable = true;
    time.timeZone = "UTC";
    users.users = {
      root.hashedPassword = lib.mkForce null;
      ${person} = {
        hashedPasswordFile = lib.mkForce null;
        password = "disko";
      };
    };

    virtualisation = {
      cores = 2;
      memorySize = 2048;
      restrictNetwork = true;
      vlans = [ ];
    };
  };

  testScript = ''
    ${builtins.readFile ./steps.py}
    main(monados, "${person}")
  '';
}
