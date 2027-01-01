# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  lib,
  modulesPath,
  pkgs,
  ...
}:
let
  inherit (import (modulesPath + "/hardware/facter/lib.nix") lib)
    hasAmdCpu
    hasIntelCpu
    ;

  inherit (config.hardware.facter) detected report;

  cfg = config.monad.firmware;
in
{
  config =
    lib.mkIf
      (cfg.enable && cfg.server.enable && detected.virtualisation.none.enable)
      {
        hardware = {
          cpu = {
            amd.updateMicrocode = hasAmdCpu report;
            intel.updateMicrocode = hasIntelCpu report;
          };
          enableRedistributableFirmware = false;
          firmware = [
            (pkgs.runCommandLocal "${pkgs.linux-firmware.name}-server"
              { inherit (pkgs.linux-firmware) meta version; }
              ''
                cp --recursive --no-preserve=mode -- ${pkgs.linux-firmware} "$out"
                rm --recursive -- "$out"/lib/firmware/{ar3k,ath{6k,9k_htc,10k,11k,12k},brcm,cirrus,cypress,intel/{avs,catpt,ibt-*,iwlwifi},libertas,mediatek,mrvl/*.bin,mwl8k,mwlwifi,nxp,qca,rsi,rtl_bt,rtlwifi,rtw88,rtw89,ti-connectivity,ti/audio,wfx}
                find "$out" -xtype l -delete
              ''
            )
          ];
        };
      };
}
