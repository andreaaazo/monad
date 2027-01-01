# SPDX-FileCopyrightText: 2027 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, pkgs }:
{
  package,
  removed ? [ ],
  replaced ? { },
  unused ? [ ],
}:
let
  nameOf = path: baseNameOf (builtins.unsafeDiscardStringContext "${path}");

  empty =
    path:
    pkgs.runCommandLocal (lib.fixedWidthString (
      lib.stringLength (nameOf path) - 33
    ) "x" "left-out") { } ''mkdir "$out"'';

  pairs =
    map (path: {
      old = path;
      new = empty path;
    }) unused
    ++ lib.attrValues replaced;
in
pkgs.runCommandLocal package.name
  {
    inherit (package) meta version;
    passthru.whole = package;
  }
  ''
    cp --recursive -- ${package} "$out"
    chmod --recursive u+w -- "$out"

    change() {
      local old=''${1##*/} new=''${2##*/}
      if ((''${#old} != ''${#new})); then
        echo "''${new:33} does not fit in the place of ''${old:33}: its name needs as many letters." >&2
        exit 1
      fi
      if ! grep --recursive --files-with-matches --null --fixed-strings \
        -- "$old" "$out" >"$TMPDIR/files"; then
        echo "${package.name} no longer brings ''${old:33}: take it out of the modules, and the copy with the last one." >&2
        exit 1
      fi
      LC_ALL=C xargs --null sed --in-place "s|''${old//./\\.}|$new|g" <"$TMPDIR/files"
      if grep --recursive --quiet --fixed-strings -- "''${old:0:32}" "$out"; then
        echo "${package.name} still brings ''${old:33}, in a form this copy does not read." >&2
        exit 1
      fi
    }

    change ${package} "$out"
    ${lib.concatMapStrings (pair: ''
      change ${pair.old} ${pair.new}
    '') pairs}
    if [[ -n $(find "$out" -lname '${builtins.storeDir}/*') ]]; then
      echo "${package.name} has links out of itself, which this copy does not read." >&2
      exit 1
    fi
    ${lib.optionalString (removed != [ ]) ''
      cd "$out"
      rm -- ${toString removed}
    ''}
  ''
