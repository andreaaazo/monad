# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ entrySeal, lib }: ''
  entry_seal=${lib.getExe entrySeal}
  export PKNAME PARTN PARTUUID
  entry() {
    local -r case=$1 wanted=$2 message=$3 calls=$4
    local status=0
    : >"$CALLS"
    "$entry_seal" entry 2>"$TMPDIR/seal.log" || status=$?
    if ((status != wanted)) || [[ $(<"$CALLS") != "$calls" ]] ||
      ! grep --quiet --fixed-strings -- "$message" "$TMPDIR/seal.log"; then
      cat "$TMPDIR/seal.log" "$CALLS" >&2
      echo "$case: exited $status, not $wanted with \"$message\" and the calls \"$calls\"" >&2
      exit 1
    fi
  }
  stale=$'Boot000A* monadOS\tHD(2,GPT,bbbb-02,0x800,0x32000)/grubx64.efi'
  ours=$'Boot0004* monadOS\tHD(2,GPT,cccc-02,0x800,0x32000)/grubx64.efi'
  delete="--bootnum 000A --delete-bootnum"
  create="--create --disk /dev/vdb --part 2 --label monadOS --loader \EFI\monados\grubx64.efi"
  PKNAME=vdb PARTN=2 PARTUUID=cccc-02
  ENTRIES=$windows
  entry "a firmware with no entry of ours" 0 "monad-boot-seal: entry" "$create"
  ENTRIES=$windows$'\n'$stale
  entry "an entry of another partition" 0 "monad-boot-seal: entry" "$delete"$'\n'"$create"
  PARTUUID="" entry "an ESP with no PARTUUID" 1 "/dev/vdb2 has no PARTUUID" ""
  PKNAME="" entry "an ESP under no disk" 70 "lsblk finds no disk under /dev/vdb2" ""
  PARTN="" entry "an ESP with no partition number" 70 "lsblk finds no partition number for /dev/vdb2" ""
  ENTRIES=$windows$'\n'$ours$'\n'$stale
  entry "an entry of the ESP before another" 0 "monad-boot-seal: entry" "$delete"
''
