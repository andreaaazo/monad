# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  lib,
  nixosSystem,
  pkgs,
  slices,
}:
let
  inherit
    (nixosSystem {
      modules = [
        slices
        {
          _file = toString ./drivers-test.nix;
          monad.headless.enable = true;
          nixpkgs.hostPlatform = "x86_64-linux";
        }
      ];
    })
    config
    ;

  inherit (config.boot.kernelPackages) kernel;

  called = [
    "drivers/iio"
    "drivers/media"
    "drivers/net/wireless"
    "drivers/staging/media"
    "drivers/usb/gadget"
    "sound/soc"
  ];

  gone = called ++ [
    "drivers/gpu/drm/panel"
    "drivers/staging/rtl8723bs"
    "fs/gfs2"
    "fs/ocfs2"
    "kernel"
    "net/mac80211"
  ];

  kept = [
    "ax88179_178a"
    "btusb"
    "cdc_ether"
    "cdc_ncm"
    "r8152"
    "snd_hda_intel"
    "snd_usb_audio"
    "uvcvideo"
  ];
in
pkgs.runCommand "test-headless-drivers"
  {
    nativeBuildInputs = [ pkgs.kmod ];
    called = lib.concatLines called;
    expected = lib.concatLines gone;
    passAsFile = [
      "called"
      "expected"
    ];
  }
  ''
    set -o errexit -o nounset -o pipefail
    version=${kernel.modDirVersion}
    whole=${kernel.modules}/lib/modules/$version
    tree=${config.system.modulesTree}/lib/modules/$version

    drivers() {
      find "$1/kernel/" -name '*.ko.xz' -printf '%P\n' | sort
    }
    folders() {
      sed --regexp-extended 's#^(${lib.concatStringsSep "|" gone})/.*#\1#' | sort --unique
    }
    comm -23 <(drivers "$whole") <(drivers "$tree") >left
    folders <left >found
    sort "$expectedPath" | diff --unchanged-line-format= \
      --old-line-format='modules/headless/drivers.nix: nothing leaves this folder, %L' \
      --new-line-format='modules/headless/drivers.nix: this driver is gone, and no folder of its test names it, %L' \
      - found

    awk '
      NR == FNR { if ($2 ~ /^(acpi[*]?|auxiliary|hid|pci|usb|virtio|vmbus|xen):/) cards[$3]; next }
      { name = $0; sub(/.*\//, "", name); sub(/\.ko\.xz$/, "", name); gsub(/-/, "_", name) }
      name in cards
    ' "$whole/modules.alias" left | folders >answered
    sort "$calledPath" | diff --unchanged-line-format= \
      --old-line-format='modules/headless/drivers-test.nix: nothing calls a driver of this folder, %L' \
      --new-line-format='modules/headless/drivers.nix: a card or the firmware calls a driver that is gone, and its test does not say so, %L' \
      - answered

    depmod --dry-run --errsyms --filesyms=${kernel}/System.map \
      --basedir=${config.system.modulesTree} "$version" 2>&1 >/dev/null | tee missing
    [[ ! -s missing ]]

    for name in ${toString kept}; do
      modprobe --dirname=${config.system.modulesTree} --set-version="$version" \
        --config=/dev/null --show-depends "$name" >/dev/null
    done

    diff <(sed 's/$/.xz/' "$tree/modules.order" | sort) \
      <(cut --delimiter=: --fields=1 "$tree/modules.dep" | sort)
    touch "$out"
  ''
