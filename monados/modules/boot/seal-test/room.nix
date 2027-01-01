# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

''
  refused() {
    grep --count --extended-regexp "error: $1 has [0-9]+ MiB for a version, .* /v3 takes [0-9]+: the versions there stay. Nothing there can go" \
      < <(sed "s|$store| |g" "$TMPDIR/mirror.log") || true
  }
  on_a_pc() {
    "$first_seal" --esp pc --slots | sed 's|/nix/store/||'
  }

  disks
  try 4 2
  truncate --size=8T "$store/i3x-initrd/initrd"
  cut mirror 3 70
  equal "the disks with no room for a version" "$(refused server/0)$(refused server/1)$(cuts || true)" "110"
  equal "the versions of a server with no room for another" "$(slots 0)$(slots 1)$(trials)" "2:2 1:1 2:2 1:1 3:4: 3:4: "
  truncate --size=9T server/0/monados/trial/initrd
  cut mirror 3 70
  equal "the disks with room once the trial leaves" "$(refused server/0)$(refused server/1)$(cuts)" "011"
  equal "the folder of the trial that left" "$(find server/0/monados -name trial)" ""
  equal "the versions, once one disk had room" "$(slots 0)$(slots 1)$(trials)" "2:2 2:2 1:1 3:4: "
  cut try 3 2 70
  equal "the disks with no room for a trial" "$(refused server/0)$(refused server/1)$(cuts || true)" "110"

  disks
  truncate --size=9T server/1/monados/a/large
  cut mirror 3 70
  equal "the disks with room once the older version leaves" "$(refused server/0)$(refused server/1)$(cuts)" "101"
  disks
  truncate --size=4K "$store/i3x-initrd/initrd"
  truncate --size=8T "$store/guard-3"
  cut mirror 3 70
  equal "the disks with no room for the guard" "$(refused server/0)$(refused server/1)$(cuts || true)" "110"
  truncate --size=4K "$store/guard-3"
  truncate --size=8T "$store/i3x-initrd/initrd"

  rm --recursive pc
  mkdir pc
  for n in 1 2; do exits 0 --esp pc --bootspec "$store/v$n.json" slot; done
  cut "$first_seal" --esp pc --bootspec "$store/v3.json" slot 2>"$TMPDIR/mirror.log" && exit 1
  if ! grep --quiet --fixed-strings "type sudo nh clean all --keep 2, then the same command again. Delete nothing by hand" "$TMPDIR/mirror.log"; then
    cat "$TMPDIR/mirror.log" >&2
    exit 1
  fi
  equal "the slots of a PC with no room for a version" "$(on_a_pc)" "$(printf 'a 1 v1\nb 2 v2')"
  rm "$store/i5x-initrd/initrd"
  exits 70 --esp pc --bootspec "$store/v5.json" slot
  equal "the slots of a PC whose new version lacks a file" "$(on_a_pc)" "$(printf 'a 1 v1\nb 2 v2')"
''
