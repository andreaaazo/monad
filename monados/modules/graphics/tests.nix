# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  card,
  evaluate,
  lib,
  machine,
  workstation,
  ...
}:
let
  amd = card "1002" "73bf" // {
    driver_modules = [ "amdgpu" ];
  };
  intel = card "8086" "a7a0";
  oldNvidia = card "10de" "1b80";
  recentNvidia = card "10de" "1e02";

  withCards = cards: { hardware.graphics_card = cards; };

  system = cards: (machine (withCards cards)).config;

  decodesWithIntel =
    cards:
    lib.elem "intel-media-driver" (
      map lib.getName (system cards).hardware.graphics.extraPackages
    );

  usesTheNvidiaDriver =
    cards: lib.elem "nvidia" (system cards).services.xserver.videoDrivers;

  parametersOfTheNvidiaDriver =
    battery: cards:
    (machine (
      withCards cards
      // {
        host = workstation { inherit battery; };
        virtualisation = "none";
      }
    )).config.hardware.nvidia.moduleParams.nvidia or { };

  sharesThePower =
    battery:
    (machine (
      withCards [
        intel
        recentNvidia
      ]
      // {
        host = workstation { inherit battery; };
      }
    )).config.hardware.nvidia.dynamicBoost.enable;

  at = sysfs_bus_id: card: card // { inherit sysfs_bus_id; };

  gtx16 = at "0000:01:00.0" (card "10de" "1f91");

  virtual = card "1234" "1111";

  idleNvidiaOf =
    {
      battery ? true,
      cards,
    }:
    let
      inherit
        (machine (
          withCards cards
          // {
            cpus = [
              {
                features = [ "aes" ];
                vendor_name = "GenuineIntel";
              }
            ];
            host = workstation { inherit battery; };
            virtualisation = "none";
          }
        ))
        config
        ;
      inherit (config.hardware.nvidia) powerManagement prime;
    in
    {
      evaluates = config.system.build.toplevel.type;
      inherit (powerManagement) finegrained;
      offload = prime.offload.enable;
      command = prime.offload.enableOffloadCmd;
      inherit (prime) amdgpuBusId intelBusId nvidiaBusId;
    };

  leftToItsDriver = {
    finegrained = false;
    offload = false;
    command = false;
    amdgpuBusId = "";
    intelBusId = "";
    nvidiaBusId = "";
  };
in
{
  testAddsTheVideoDriverOfIntel = {
    expr = decodesWithIntel [ intel ];
    expected = true;
  };

  testLeavesTheVideoDriverOfIntelOutWithoutIntel = {
    expr = decodesWithIntel [ amd ];
    expected = false;
  };

  testUsesTheNvidiaDriverOnARecentCard = {
    expr = usesTheNvidiaDriver [
      intel
      recentNvidia
    ];
    expected = true;
  };

  testRunsARecentNvidiaOnItsOpenModulesAlone = {
    expr =
      let
        inherit (system [ recentNvidia ]) hardware services;
      in
      {
        inherit (hardware.nvidia) nvidiaSettings open;
        acpid = services.acpid.enable;
      };
    expected = {
      acpid = false;
      nvidiaSettings = false;
      open = true;
    };
  };

  testUsesMesaOnAnOldNvidia = {
    expr = usesTheNvidiaDriver [ oldNvidia ];
    expected = false;
  };

  testUsesMesaWhenOneNvidiaIsOld = {
    expr = usesTheNvidiaDriver [
      recentNvidia
      oldNvidia
    ];
    expected = false;
  };

  testSharesThePowerWithTheNvidiaCardOfALaptop = {
    expr = sharesThePower true;
    expected = true;
  };

  testLeavesThePowerOfADesktopAlone = {
    expr = sharesThePower false;
    expected = false;
  };

  testTurnsTheNvidiaCardOffBesideAnIntelOne = {
    expr =
      map
        (
          device:
          idleNvidiaOf {
            cards = [
              (at "0000:00:02.0" intel)
              (at "0001:c1:1f.7" (card "10de" device))
            ];
          }
        )
        [
          "1f80"
          "21ff"
        ];
    expected = lib.replicate 2 {
      evaluates = "derivation";
      finegrained = true;
      offload = true;
      command = false;
      amdgpuBusId = "";
      intelBusId = "PCI:0@0:2:0";
      nvidiaBusId = "PCI:193@1:31:7";
    };
  };

  testTurnsTheNvidiaCardOffBesideAnAmdOne = {
    expr = idleNvidiaOf {
      cards = [
        gtx16
        (at "0000:05:00.0" amd)
      ];
    };
    expected = {
      evaluates = "derivation";
      finegrained = true;
      offload = true;
      command = false;
      amdgpuBusId = "PCI:5@0:0:0";
      intelBusId = "";
      nvidiaBusId = "PCI:1@0:0:0";
    };
  };

  testNeedsTheAddressOfACardItTurnsOff = {
    expr = idleNvidiaOf {
      cards = [
        intel
        gtx16
      ];
    };
    expectedError.msg = "sysfs_bus_id";
  };

  testLeavesTheNvidiaCardToItsDriver = {
    expr = map (settings: removeAttrs (idleNvidiaOf settings) [ "evaluates" ]) [
      {
        cards = [
          intel
          (card "10de" "1f7f")
        ];
      }
      {
        cards = [
          intel
          (card "10de" "2200")
        ];
      }
      { cards = [ gtx16 ]; }
      {
        cards = [
          gtx16
          gtx16
        ];
      }
      {
        cards = [
          intel
          amd
          gtx16
        ];
      }
      {
        cards = [
          intel
          gtx16
          gtx16
        ];
      }
      {
        cards = [
          virtual
          gtx16
        ];
      }
      {
        cards = [
          intel
          gtx16
          virtual
        ];
      }
      {
        battery = false;
        cards = [
          intel
          gtx16
        ];
      }
      {
        battery = false;
        cards = [
          amd
          gtx16
        ];
      }
    ];
    expected = lib.replicate 10 leftToItsDriver;
  };

  testAcceptsTheLicenseOfNvidia = {
    expr = evaluate (withCards [ recentNvidia ]);
    expected = "derivation";
  };

  testLetsTheNvidiaCardOfALaptopTurnOffInSuspendFromGa102 = {
    expr = map (parametersOfTheNvidiaDriver true) [
      [
        intel
        (card "10de" "2200")
      ]
      [
        (card "10de" "2c19")
        amd
      ]
      [ (card "10de" "2200") ]
      [
        recentNvidia
        (card "10de" "2200")
      ]
    ];
    expected = lib.replicate 4 { NVreg_EnableS0ixPowerManagement = 1; };
  };

  testLeavesTheSuspendOfAnOlderNvidiaCardToItsDriver = {
    expr = map (parametersOfTheNvidiaDriver true) [
      [ (card "10de" "21ff") ]
      [
        intel
        recentNvidia
      ]
      [
        oldNvidia
        (card "10de" "2200")
      ]
    ];
    expected = lib.replicate 3 { };
  };

  testLeavesTheSuspendOfADesktopToItsDriver = {
    expr = map (parametersOfTheNvidiaDriver false) [
      [
        intel
        (card "10de" "2200")
      ]
      [ (card "10de" "2200") ]
    ];
    expected = lib.replicate 2 { };
  };

  testLeavesOutOfMesaTheVulkanDriversOfNoPc = {
    expr =
      let
        system = machine (withCards [ amd ]);
      in
      {
        known = lib.naturalSort system.pkgs.mesa.vulkanDrivers;
        leftOut =
          lib.filter
            (
              driver:
              lib.hasInfix " share/vulkan/icd.d/${driver}_icd.x86_64.json" system.config.hardware.graphics.package.buildCommand
            )
            [
              "asahi"
              "broadcom"
              "dzn"
              "freedreno"
              "gfxstream_vk"
              "intel"
              "intel_hasvk"
              "lvp"
              "nouveau"
              "panfrost"
              "powervr_mesa"
              "radeon"
              "virtio"
            ];
      };
    expected = {
      known = [
        "amd"
        "asahi"
        "broadcom"
        "freedreno"
        "gfxstream"
        "imagination"
        "intel"
        "intel_hasvk"
        "microsoft-experimental"
        "nouveau"
        "panfrost"
        "swrast"
        "virtio"
      ];
      leftOut = [
        "asahi"
        "broadcom"
        "dzn"
        "freedreno"
        "panfrost"
        "powervr_mesa"
      ];
    };
  };

  testKeepsTheDriverOutOfTheInitrd = {
    expr =
      lib.elem "amdgpu"
        (machine {
          hardware = {
            graphics_card = [ amd ];
            monitor = [ { } ];
          };
        }).config.boot.initrd.kernelModules;
    expected = false;
  };

  testStartsTheDriverOfAmdCardsWithAbmOffOnEveryMachine = {
    expr =
      map
        (
          changes:
          lib.filter (lib.hasPrefix "amdgpu.abmlevel") (machine changes)
          .config.boot.kernelParams
        )
        [
          {
            cpus = [
              {
                vendor_name = "AuthenticAMD";
                features = [
                  "aes"
                  "cppc"
                ];
              }
            ];
            hardware.graphics_card = [ amd ];
            host = workstation { battery = false; };
            virtualisation = "none";
          }
          {
            cpus = [
              {
                vendor_name = "GenuineIntel";
                features = [ "aes" ];
              }
            ];
            hardware.graphics_card = [ intel ];
            host = workstation { battery = true; };
            virtualisation = "none";
          }
          {
            cpus = [
              {
                vendor_name = "GenuineIntel";
                features = [ "aes" ];
              }
            ];
            hardware.graphics_card = [
              amd
              recentNvidia
            ];
            host = workstation { battery = false; };
            virtualisation = "none";
          }
          {
            cpus = [
              {
                vendor_name = "AuthenticAMD";
                features = [
                  "aes"
                  "cppc"
                ];
              }
            ];
            hardware.graphics_card = [
              amd
              oldNvidia
            ];
            host = workstation { battery = true; };
            virtualisation = "none";
          }
          {
            cpus = [
              {
                vendor_name = "AuthenticAMD";
                features = [
                  "aes"
                  "hypervisor"
                ];
              }
            ];
            hardware = {
              graphics_card = [ virtual ];
              monitor = [ { detail.width_millimetres = 600; } ];
              system.form_factor = "desktop";
            };
            host = workstation { hibernation = true; };
            virtualisation = "kvm";
          }
        ];
    expected = lib.replicate 5 [ "amdgpu.abmlevel=0" ];
  };

  testNeedsACard = {
    expr = evaluate (withCards [ ]);
    expectedError.msg = "monad.graphics chooses the drivers from the facter report";
  };
}
