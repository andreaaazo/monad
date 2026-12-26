# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ btrfs-progs, writeShellApplication }:
writeShellApplication {
  name = "monad-scrub-cancel";
  runtimeInputs = [ btrfs-progs ];
  text = ''
    status=0
    said=$(btrfs scrub cancel "$1" 2>&1) || status=$?
    ((status != 2)) || exit 0
    printf '%s\n' "$said" >&2
    exit "$status"
  '';
}
