# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  inputs,
  laptop,
  lib,
  machine,
  serverHost,
  ...
}:
let
  names =
    changes:
    map lib.getName (
      lib.concatLists (machine changes).options.hardware.firmware.definitions
    );

  server =
    changes:
    {
      host = serverHost { };
      virtualisation = "none";
    }
    // changes;

  cpu = vendor: [
    {
      features = [ "aes" ];
      vendor_name = vendor;
    }
  ];

  brought = [
    "alsa-firmware"
    "ipw2200-firmware"
    "libreelec-dvb-firmware"
    "linux-firmware"
    "rt5677-firmware"
    "rtl8192su-firmware"
    "rtl8761b-firmware"
    "sof-firmware"
    "wireless-regdb"
    "zd1211-firmware"
  ];
in
{
  testTakesFromAServerAllThatNixosBringsButOneFirmware = {
    expr = {
      server = names (server { });
      serverWithoutTheCut = lib.naturalSort (
        names (server {
          settings.monad.firmware.server.enable = lib.mkForce false;
        })
      );
      virtual = names (server {
        virtualisation = "kvm";
      });
      workstation = lib.naturalSort (names {
        virtualisation = "none";
      });
    };
    expected = {
      server = [ "linux-firmware" ];
      serverWithoutTheCut = brought;
      virtual = [ ];
      workstation = brought;
    };
  };

  testLeavesOutOfAPcWhatNoneUses = {
    expr = lib.tail (
      lib.splitString "\n" (machine { }).pkgs.linux-firmware.buildCommand
    );
    expected = [
      "rm --recursive -- \"$out\"/lib/firmware/{amlogic,amphion,arm,cnm,dpaa2,mediatek/mt8*,mellanox,meson,morsemicro,mrvl/prestera,nvidia/{ga102,tu102}/gsp/gsp-535.113.01.bin,nvidia/tegra*,powervr,qcom,rockchip,s5p-mfc*,vxge}"
      "find \"$out\" -xtype l -delete"
      ""
    ];
  };

  testTakesTheMicrocodeOfAmdAsTheCacheHasIt = {
    expr = map (changes: (machine changes).pkgs.microcode-amd.drvPath) [
      { }
      (server { })
    ];
    expected = lib.replicate 2 inputs.nixpkgs.legacyPackages.x86_64-linux.microcode-amd.drvPath;
  };

  testMakesALaptopWhoseCameraAsksForAnUnfreeFirmware = {
    expr =
      let
        inherit
          ((machine {
            hardware = laptop;
            virtualisation = "none";
          }).config
          )
          hardware
          system
          ;
      in
      {
        camera = hardware.ipu6.enable;
        made = lib.hasSuffix ".drv" system.build.toplevel.drvPath;
      };
    expected = {
      camera = false;
      made = true;
    };
  };

  testLeavesOutOfAServerWhatRadiosAndSoundAsk = {
    expr =
      let
        inherit (machine (server { })) options pkgs;
      in
      map (
        pack:
        lib.splitString "\n" (
          lib.replaceStrings [ "${pkgs.linux-firmware}" ] [ "PC" ] pack.buildCommand
        )
      ) (lib.concatLists options.hardware.firmware.definitions);
    expected = [
      [
        "cp --recursive --no-preserve=mode -- PC \"$out\""
        "rm --recursive -- \"$out\"/lib/firmware/{ar3k,ath{6k,9k_htc,10k,11k,12k},brcm,cirrus,cypress,intel/{avs,catpt,ibt-*,iwlwifi},libertas,mediatek,mrvl/*.bin,mwl8k,mwlwifi,nxp,qca,rsi,rtl_bt,rtlwifi,rtw88,rtw89,ti-connectivity,ti/audio,wfx}"
        "find \"$out\" -xtype l -delete"
        ""
      ]
    ];
  };

  testKeepsTheFirmwareThatAServiceOfAServerAdds = {
    expr = names (server {
      settings = { pkgs, ... }: { hardware.firmware = [ pkgs.hello ]; };
    });
    expected = [
      "linux-firmware"
      "hello"
    ];
  };

  testKeepsTheMicrocodeOfAServer = {
    expr =
      map
        (
          vendor:
          let
            inherit
              ((machine (server {
                cpus = cpu vendor;
              })).config.hardware.cpu
              )
              amd
              intel
              ;
          in
          {
            amd = amd.updateMicrocode;
            intel = intel.updateMicrocode;
          }
        )
        [
          "AuthenticAMD"
          "GenuineIntel"
        ];
    expected = [
      {
        amd = true;
        intel = false;
      }
      {
        amd = false;
        intel = true;
      }
    ];
  };
}
