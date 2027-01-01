# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  lib,
  pkgs,
  ...
}:
let
  inherit (config.boot) extraModulePackages kernelPackages;
  inherit (kernelPackages) kernel;

  leftOut = [
    "drivers/gpu/drm/panel"
    "drivers/iio"
    "drivers/media"
    "drivers/net/wireless"
    "drivers/staging/media"
    "drivers/staging/rtl8723bs"
    "drivers/usb/gadget"
    "fs/gfs2"
    "fs/ocfs2"
    "kernel"
    "net/mac80211"
    "sound/soc"
  ];

  webcams = "drivers/media/usb/uvc";

  drivers =
    pkgs.runCommandLocal "${kernel.name}-modules-headless"
      { nativeBuildInputs = [ pkgs.kmod ]; }
      ''
        tree=$out/lib/modules/${kernel.modDirVersion}
        mkdir --parents "$tree"
        cd ${lib.getOutput "modules" kernel}/lib/modules/${kernel.modDirVersion}
        {
          grep --extended-regexp --invert-match '^kernel/(${lib.concatStringsSep "|" leftOut})/' modules.dep
          grep '^kernel/${webcams}/' modules.dep
        } | tr --delete : | tr ' ' '\n' | sort --unique >"$TMPDIR/kept"
        xargs cp --no-preserve=mode --parents --target-directory="$tree" <"$TMPDIR/kept"
        cp --no-preserve=mode modules.builtin modules.builtin.modinfo modules.cer "$tree"
        grep --fixed-strings --line-regexp --file=<(sed 's/[.]xz$//' "$TMPDIR/kept") \
          modules.order >"$tree/modules.order"
        depmod --basedir "$out" ${kernel.modDirVersion}
      '';
in
{
  config = lib.mkIf config.monad.headless.enable {
    system.modulesTree = lib.mkForce ([ drivers ] ++ extraModulePackages);
  };
}
