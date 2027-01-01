# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ pkgs }:
pkgs.runCommand "another-monados"
  {
    nativeBuildInputs = [
      pkgs.dosfstools
      pkgs.gnupg
      pkgs.gptfdisk
      pkgs.grub2_efi
      pkgs.mtools
    ];
  }
  ''
    export GNUPGHOME=$TMPDIR/keys
    mkdir --mode=0700 "$GNUPGHOME"
    gpg --batch --passphrase "" --quick-gen-key "another monadOS" rsa4096 sign never

    mkdir --parents monados/a
    cp ${../grub/slot.cfg} monados/a/grub.cfg
    grub-editenv monados/a/parameters create
    grub-editenv monados/a/parameters set parameters=init=/nix/store/another/init \
      serial=99 timeout=2 toplevel=/nix/store/another
    for file in grub.cfg parameters; do
      gpg --batch --detach-sign "monados/a/$file"
    done
    gpgconf --kill all
    grub-editenv monados/turn create
    grub-editenv monados/turn set turn=9999999999

    truncate --size=64M "$out"
    sgdisk --new=1:2048:0 "$out"
    mkfs.vfat --offset=2048 "$out" "$((62 * 1024))"
    mcopy -s -i "$out@@1M" monados ::
  ''
