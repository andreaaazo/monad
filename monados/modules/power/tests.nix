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
  slice = system: {
    inherit (system.config.services.tlp) enable settings;
    daemon = system.config.services.tlp.pd.enable;
    powertop = system.config.powerManagement.powertop.enable;
    registers = system.config.hardware.cpu.x86.msr.enable;
    sata = lib.filter (lib.hasPrefix "ahci.") system.config.boot.kernelParams;
  };

  holds = settings: sata: {
    enable = true;
    inherit settings sata;
    daemon = false;
    powertop = false;
    registers = false;
  };

  forALaptop = holds laptop [ ];

  forADesktop = holds desktop [ "ahci.mobile_lpm_policy=1" ];

  real =
    {
      host,
      devices ? { },
      cpu,
      cards,
      form_factor,
      network ? [ ],
    }:
    slice (machine {
      inherit host;
      cpus = [ cpu ];
      hardware = {
        graphics_card = cards;
        network_controller = network;
        system = { inherit form_factor; };
      }
      // devices;
      virtualisation = "none";
    });

  virtual =
    {
      host,
      cpu,
      cards,
      system ? { },
      hypervisor ? "kvm",
    }:
    slice (machine {
      inherit host;
      cpus = [ cpu ];
      hardware = {
        graphics_card = cards;
        inherit system;
      };
      virtualisation = hypervisor;
    });

  fast = {
    audio = "fast";
    bluetooth = "fast";
    hibernation = true;
    wifi = "fast";
  };

  vader = {
    role.workstation = fast // {
      battery = false;
      desktop = "hyprland";
      disks = {
        bulk = {
          device = "/dev/disk/by-id/ata-vader-bulk";
          holds = [
            "data"
            "gaming"
          ];
          type = "hdd";
        };
        main = {
          device = "/dev/disk/by-id/nvme-vader-main";
          holds = [
            "ai"
            "vms"
          ];
          type = "nvme";
        };
      };
      keyboard.layout = "ch";
    };
    stateVersion = "27.05";
    timeZone = "Europe/Zurich";
    user = "alice";
  };

  aLaptop = real {
    host = workstation { battery = true; };
    cpu = {
      features = [
        "hwp"
        "hwp_epp"
      ];
      vendor_name = "GenuineIntel";
    };
    cards = [
      intel
      nvidia
    ];
    network = [ ax210 ];
    form_factor = "laptop";
  };

  anOldIntelLaptop = real {
    host = workstation {
      battery = true;
      disks.main = {
        device = "/dev/disk/by-id/ata-example";
        type = "hdd";
      };
    };
    cpu = {
      features = [ "aes" ];
      vendor_name = "GenuineIntel";
    };
    cards = [
      haswell
      maxwell
    ];
    network = [ realtek ];
    form_factor = "laptop";
  };

  aLaptopWithoutItsBattery = real {
    host = workstation { battery = false; };
    cpu = {
      features = [
        "hwp"
        "hwp_epp"
      ];
      vendor_name = "GenuineIntel";
    };
    cards = [ intel ];
    form_factor = "laptop";
  };

  aLaptopWithAmd = real {
    host = workstation { battery = true; };
    cpu = zenPlus;
    cards = [ picasso ];
    form_factor = "laptop";
  };

  aRecentLaptopWithAmd = real {
    host = workstation (fast // { battery = true; });
    cpu = zen;
    cards = [
      amd
      nvidia
    ];
    devices = {
      network_controller = [ mt7922 ];
      sound = [ acp ];
    };
    form_factor = "laptop";
  };

  aDesktop = real {
    host = workstation (fast // { battery = false; });
    cpu = zenPlus;
    cards = [ amd ];
    form_factor = "desktop";
  };

  aDesktopWithNvidiaAlone = real {
    host = workstation (fast // { battery = false; });
    cpu = zen;
    cards = [ nvidia ];
    form_factor = "desktop";
  };

  anIntelDesktop = real {
    host = workstation {
      battery = false;
      disks.main = {
        device = "/dev/disk/by-id/disk-example";
        type = "ssd";
      };
    };
    cpu = {
      features = [
        "hwp"
        "hwp_epp"
      ];
      vendor_name = "GenuineIntel";
    };
    cards = [
      intel
      nvidia
    ];
    form_factor = "desktop";
  };

  aVirtualLaptop = virtual {
    host = workstation { battery = true; };
    cpu = virtualIntel;
    cards = [ emulated ];
  };

  aVirtualDesktop = virtual {
    host = workstation { battery = false; };
    hypervisor = "oracle";
    cpu = virtualIntel;
    cards = [ intel ];
  };

  aVirtualDesktopLikeVader = virtual {
    host = vader;
    cpu = {
      features = [
        "fpu"
        "de"
        "pse"
        "tsc"
        "msr"
        "pae"
        "mce"
        "cx8"
        "apic"
        "sep"
        "mtrr"
        "pge"
        "mca"
        "cmov"
        "pat"
        "pse36"
        "clflush"
        "mmx"
        "fxsr"
        "sse"
        "sse2"
        "ht"
        "syscall"
        "nx"
        "lm"
        "rep_good"
        "nopl"
        "xtopology"
        "cpuid"
        "extd_apicid"
        "tsc_known_freq"
        "pni"
        "cx16"
        "x2apic"
        "aes"
        "hypervisor"
        "lahf_lm"
        "cmp_legacy"
        "3dnowprefetch"
        "vmmcall"
      ];
      vendor_name = "AuthenticAMD";
    };
    cards = [ emulated ];
    system.form_factor = "desktop";
  };

  machineWith =
    { battery, form_factor }:
    changes:
    slice (
      machine (
        {
          cpus = [ zen ];
          hardware = {
            graphics_card = [ amd ];
            system = { inherit form_factor; };
          };
          host = workstation { inherit battery; };
          virtualisation = "none";
        }
        // changes
      )
    );

  laptopWith = machineWith {
    battery = true;
    form_factor = "laptop";
  };

  desktopWith = machineWith {
    battery = false;
    form_factor = "desktop";
  };

  started = mode: {
    settings.boot.kernelParams = lib.mkAfter [ "amd_pstate=${mode}" ];
  };

  notActive = [
    "disable"
    "guided"
    "passive"
  ];

  aDesktopWithTwoOldProcessors = desktopWith {
    cpus = [
      intelWithoutHwp
      intelWithoutHwp
    ];
  };

  aLaptopWithTwoProcessors = laptopWith {
    cpus = [
      zen
      zenPlus
    ];
  };

  aLaptopWhoseKernelGetsNoMode = laptopWith { virtualisation = "kvm"; };

  aLaptopWithNoProcessor = laptopWith { cpus = [ ]; };

  serverWith =
    cpu:
    machine {
      cpus = [ cpu ];
      virtualisation = "none";
      settings.monad.power = {
        enable = lib.mkForce false;
        server.enable = true;
      };
    };

  zen = {
    features = [ "cppc" ];
    vendor_name = "AuthenticAMD";
  };

  zenPlus = {
    features = [
      "aes"
      "hw_pstate"
    ];
    vendor_name = "AuthenticAMD";
  };

  intelWithoutHwp = {
    features = [ "aes" ];
    vendor_name = "GenuineIntel";
  };

  virtualIntel = {
    features = [
      "aes"
      "hypervisor"
    ];
    vendor_name = "GenuineIntel";
  };

  intel = card "8086" "a7a0";
  haswell = card "8086" "0416";
  maxwell = card "10de" "1392";
  realtek = card "10ec" "8168";
  ax210 = card "8086" "2725";
  amd = card "1002" "73bf";
  mt7922 = card "14c3" "0616" // {
    driver = "mt7921e";
    driver_modules = [ "mt7921e" ];
    drivers = [ "mt7921e" ];
  };
  acp = card "1022" "15e2" // {
    driver = "snd_pci_ps";
    driver_modules = [ "snd_pci_ps" ];
    drivers = [ "snd_pci_ps" ];
  };
  emulated = card "1234" "1111";
  nvidia = card "10de" "1e02";
  picasso = card "1002" "15d8";

  everywhere = {
    CPU_BOOST_ON_AC = 1;
    CPU_BOOST_ON_SAV = 0;
    CPU_ENERGY_PERF_POLICY_ON_AC = "performance";
    CPU_ENERGY_PERF_POLICY_ON_SAV = "power";
    CPU_MIN_PERF_ON_AC = 100;
    CPU_MIN_PERF_ON_SAV = 0;
    INTEL_GPU_POWER_PROFILE_ON_AC = "base";
    INTEL_GPU_POWER_PROFILE_ON_SAV = "power_saving";
    PCIE_ASPM_ON_AC = "performance";
    PCIE_ASPM_ON_SAV = "default";
    PLATFORM_PROFILE_ON_AC = "performance";
    PLATFORM_PROFILE_ON_SAV = "balanced";
    RADEON_DPM_PERF_LEVEL_ON_AC = "auto";
    RADEON_DPM_PERF_LEVEL_ON_SAV = "low";
    RUNTIME_PM_DRIVER_DENYLIST = [
      "amdgpu"
      "ehci-pci"
      "i2c-designware-pci"
      "i915"
      "mei_me"
      "nouveau"
      "nvidia"
      "nvidia-gpu"
      "ohci-pci"
      "pcieport"
      "radeon"
      "snd_hda_intel"
      "uhci_hcd"
      "xe"
      "xhci-pci-renesas"
      "xhci_hcd"
    ];
    RUNTIME_PM_ON_AC = "on";
    RUNTIME_PM_ON_BAT = "auto";
    TLP_DISABLE_DEFAULTS = 1;
    TLP_PROFILE_AC = "PRF";
    TLP_PROFILE_BAT = "SAV";
    TLP_PROFILE_DEFAULT = "PRF";
  };

  laptop = everywhere // {
    TLP_AUTO_SWITCH = 1;
  };

  governor = {
    CPU_SCALING_GOVERNOR_ON_AC = "performance";
    CPU_SCALING_GOVERNOR_ON_SAV = "powersave";
  };

  desktop = everywhere // governor // { TLP_AUTO_SWITCH = 0; };

  known =
    let
      source = (machine { }).config.services.tlp.package.src;
    in
    lib.concatMap
      (
        file:
        lib.filter lib.isString (builtins.split "[^A-Z0-9_]+" (builtins.readFile file))
      )
      (
        [
          "${source}/rename.conf"
          "${source}/tlp-func-base.in"
          "${source}/tlp-readconfs.in"
        ]
        ++ lib.filesystem.listFilesRecursive "${source}/func.d"
      );
in
rec {
  testHoldsALaptop = {
    expr = aLaptop;
    expected = forALaptop;
  };

  testHoldsAnOldIntelLaptop = {
    expr = anOldIntelLaptop;
    expected = forALaptop;
  };

  testHoldsALaptopWithoutItsBattery = {
    expr = aLaptopWithoutItsBattery;
    expected = forADesktop;
  };

  testHoldsALaptopWithAmd = {
    expr = aLaptopWithAmd;
    expected = forALaptop;
  };

  testHoldsADesktop = {
    expr = aDesktop;
    expected = forADesktop;
  };

  testHoldsADesktopWithNvidiaAlone = {
    expr = aDesktopWithNvidiaAlone;
    inherit (testHoldsADesktop) expected;
  };

  testHoldsAnIntelDesktop = {
    expr = anIntelDesktop;
    expected = forADesktop;
  };

  testHoldsAVirtualLaptop = {
    expr = aVirtualLaptop;
    expected = forALaptop;
  };

  testHoldsAVirtualDesktopWithIntel = {
    expr = aVirtualDesktop;
    expected = forADesktop;
  };

  testHoldsAVirtualDesktopLikeVader = {
    expr = aVirtualDesktopLikeVader;
    expected = forADesktop;
  };

  testHoldsTheGovernorOfARecentLaptopWithAmd = {
    expr = aRecentLaptopWithAmd;
    expected = aLaptop // {
      settings = laptop // governor;
    };
  };

  testHoldsTheGovernorOfASavingLaptopWithOneCard = {
    expr = (laptopWith { }).settings;
    expected = laptop // governor;
  };

  testHoldsTheGovernorOfADesktopNotStartedActive = {
    expr = map (mode: (desktopWith (started mode)).settings) notActive;
    expected = [
      desktop
      desktop
      desktop
    ];
  };

  testHoldsTheGovernorOfADesktopWithTwoOldProcessors = {
    expr = aDesktopWithTwoOldProcessors.settings;
    expected = desktop;
  };

  testLeavesTheGovernorOfALaptopNotStartedActive = {
    expr = map (mode: (laptopWith (started mode)).settings) notActive;
    expected = [
      laptop
      laptop
      laptop
    ];
  };

  testLeavesTheGovernorWhenOneProcessorOfTwoLacksCppc = {
    expr = aLaptopWithTwoProcessors.settings;
    expected = laptop;
  };

  testLeavesTheGovernorOfALaptopWhoseKernelGetsNoMode = {
    expr = aLaptopWhoseKernelGetsNoMode.settings;
    expected = laptop;
  };

  testRefusesALaptopWhoseReportListsNoProcessor = {
    expr = aLaptopWithNoProcessor.settings;
    expectedError.msg = "The facter report lists no CPU.";
  };

  testLetsTheProcessorOfAServerRest = {
    expr =
      map
        (
          cpu:
          let
            inherit ((serverWith cpu).config) boot powerManagement services;
          in
          {
            modes = lib.filter (lib.hasPrefix "amd_pstate=") boot.kernelParams;
            governor = powerManagement.cpuFreqGovernor;
            profiles = services.tlp.enable;
          }
        )
        [
          zen
          intelWithoutHwp
        ];
    expected =
      map
        (modes: {
          inherit modes;
          governor = null;
          profiles = false;
        })
        [
          [
            "amd_pstate=active"
            "amd_pstate=passive"
          ]
          [ "amd_pstate=passive" ]
        ];
  };

  testRefusesTheTwoProfilesOnAServer = {
    expr = evaluate { settings.monad.power.server.enable = true; };
    expectedError.msg = "monad.power.server.enable lets it rest: turn on one of them.";
  };

  testRefusesTheTwoProfilesOnAServerWithABattery = {
    expr = evaluate {
      settings.monad.power = {
        battery = lib.mkForce true;
        server.enable = true;
      };
    };
    inherit (testRefusesTheTwoProfilesOnAServer) expectedError;
  };

  testWritesOnlyTheKeysThatTlpReads = {
    expr = lib.subtractLists known (lib.attrNames aDesktop.settings);
    expected = [ ];
  };
}
