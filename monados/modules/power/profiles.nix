# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.power;
in
{
  config = lib.mkIf cfg.enable {
    hardware.cpu.x86.msr.enable = lib.mkForce false;

    services.tlp = {
      enable = true;
      settings = {
        TLP_DISABLE_DEFAULTS = 1;
        TLP_AUTO_SWITCH = if cfg.battery then 1 else 0;
        TLP_PROFILE_DEFAULT = "PRF";
        TLP_PROFILE_AC = "PRF";
        TLP_PROFILE_BAT = "SAV";

        CPU_MIN_PERF_ON_AC = 100;
        CPU_MIN_PERF_ON_SAV = 0;
        CPU_BOOST_ON_AC = 1;
        CPU_BOOST_ON_SAV = 0;
        CPU_ENERGY_PERF_POLICY_ON_AC = "performance";
        CPU_ENERGY_PERF_POLICY_ON_SAV = "power";
        PLATFORM_PROFILE_ON_AC = "performance";
        PLATFORM_PROFILE_ON_SAV = "balanced";

        INTEL_GPU_POWER_PROFILE_ON_AC = "base";
        INTEL_GPU_POWER_PROFILE_ON_SAV = "power_saving";
        RADEON_DPM_PERF_LEVEL_ON_AC = "auto";
        RADEON_DPM_PERF_LEVEL_ON_SAV = "low";

        PCIE_ASPM_ON_AC = "performance";
        PCIE_ASPM_ON_SAV = "default";
      };
    };
  };
}
