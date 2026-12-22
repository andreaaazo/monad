# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.power;
in
{
  config = lib.mkIf cfg.enable {
    services.tlp.settings = {
      RUNTIME_PM_ON_AC = "on";
      RUNTIME_PM_ON_BAT = "auto";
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
    };
  };
}
