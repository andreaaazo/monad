# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ runCommandLocal, source }:
runCommandLocal "repository" { mebibytes = 64; } ''
  cd ${source}
  bytes=$(find . -type f -printf '%s\n' | awk '{ sum += $1 } END { printf "%d", sum }')
  if ((bytes > mebibytes * 1048576)); then
    {
      echo "The repository holds $bytes bytes, and the ISO carries $mebibytes MiB at most."
      echo "Its largest folders, in MiB:"
      du --apparent-size --block-size=1M --max-depth=2 | sort --numeric-sort | tail --lines=6
      echo "A folder that no machine needs leaves by * export-ignore in a .gitattributes of its own, once committed."
      echo "Nix obeys it in a github: address, and with exportIgnore=1 in a git+file: one: task iso:build."
    } >&2
    exit 1
  fi
  cp --recursive . "$out"
''
