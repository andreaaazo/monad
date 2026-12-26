# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  coreutils,
  mdadm,
  util-linux,
  writeShellApplication,
}:
writeShellApplication {
  name = "monad-disk-answers";
  runtimeInputs = [
    coreutils
    mdadm
    util-linux
  ];
  text = ''
    ends=$((8 * 1024 * 1024)) places=64
    size=$(blockdev --getsize64 "$1")
    step=$((size / 4096 / places))

    ask() {
      dd if="$1" of=/dev/null bs="$2" count=1 iflag=direct skip="$3B" status=none || true
    }

    ask "$1" "$ends" 0
    ask "$1" "$ends" "$((size - ends))"
    for ((place = 1; place < places; place++)); do
      ask "$1" 4096 "$((place * step * 4096))"
    done
    dd if="$1" of="$1" bs=4096 count=1 iflag=direct oflag=direct conv=notrunc,fsync status=none || true
    mdadm --examine "$1"
  '';
}
