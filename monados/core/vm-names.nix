# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ disk, lib }:
lib.concatStrings (
  lib.zipListsWith (
    letter: name:
    let
      link = lib.removePrefix "/dev/" disk.${name}.device;
      rule =
        type: suffix:
        "ENV{DEVTYPE}==\"${type}\", ENV{ID_SERIAL}==\"${name}\", SYMLINK+=\"${link}${suffix}\"\n";
    in
    ''
      KERNEL=="vd${letter}*", ENV{ID_SERIAL}=="", ENV{ID_SERIAL}="${name}"
    ''
    + rule "disk" ""
    + rule "partition" "-part%n"
  ) lib.lowerChars (lib.attrNames disk)
)
