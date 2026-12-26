# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, pkgs }:
pkgs.runCommand "test-disks-cards"
  {
    listed = lib.concatLines (import ./cards.nix);
    passAsFile = [ "listed" ];
  }
  ''
    set -o errexit -o nounset -o pipefail
    cd ${pkgs.linuxPackages.kernel.modules}/lib/modules/*/

    sed --quiet --regexp-extended 's/^alias (pci|acpi\*?):.* //p' modules.alias \
      | tr - _ | sort --unique | grep --invert-match floppy >"$TMPDIR/cards"
    folders='ata|block|message|mmc/host|nvme|pci/controller|scsi|ufs'
    sed --quiet --regexp-extended \
      "s#^kernel/drivers/($folders)/([^:]*/)?([^/:]+)\.ko[^:]*:.*#\3#p" modules.dep \
      | tr - _ | sort --unique >"$TMPDIR/drivers"
    comm -12 "$TMPDIR/cards" "$TMPDIR/drivers" >"$TMPDIR/kernel"
    sort "$listedPath" >"$TMPDIR/list"
    diff --unchanged-line-format= --old-line-format='modules/disks/cards.nix: remove %L' \
      --new-line-format='modules/disks/cards.nix: add %L' "$TMPDIR/list" "$TMPDIR/kernel"
    touch "$out"
  ''
