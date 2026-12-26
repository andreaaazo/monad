# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  coreutils,
  seconds ? 60,
  util-linux,
  writeShellApplication,
}:
writeShellApplication {
  name = "monad-disk-readable";
  runtimeInputs = [
    coreutils
    util-linux
  ];
  text = ''
    refuse() {
      printf 'monad-disk-readable: %s %s. It may hold data that looks like none, so it was not formatted. Check its cable and its port, then try again; if it still fails, use another disk.\n' "$1" "$2" >&2
      if [[ $(lsblk --noheadings --raw --output TYPE,MOUNTPOINTS -- "$1") =~ ^((disk|part)\ ?($|[[:cntrl:]]))+$ ]]; then
        printf 'To give up all it may hold, write zeros over it, which can take hours: blkdiscard --force --zeroout %s\n' "$1" >&2
      fi
      lsblk --inverse --output NAME,MODEL,SERIAL -- "$1" >&2 || true
      exit 74
    }

    read_ends() {
      local size
      size=$(blockdev --getsize64 "$device")
      dd if="$device" of=/dev/null bs=1M count=8 iflag=direct
      dd if="$device" of=/dev/null bs=1M count=8 iflag=direct skip="$((size - 8 * 1024 * 1024))B"
    }
    export -f read_ends

    (($# > 0)) || exit 64
    for device in "$@"; do
      export device
      status=0
      {
        timeout --signal=KILL ${toString seconds} "$BASH" -o errexit -c read_ends || status=$?
      } >/dev/null 2>&1
      case $status in
        0) ;;
        137) refuse "$device" 'gave no answer in ${toString seconds} seconds' ;;
        *) refuse "$device" 'does not read' ;;
      esac
    done
  '';
}
