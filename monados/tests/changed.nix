# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  before,
  kind,
  now,
}:
let
  read =
    lines:
    builtins.foldl' (known: line: known // builtins.fromJSON line) { } (
      builtins.filter (line: builtins.isString line && line != "") (
        builtins.split "\n" lines
      )
    );

  known = read before;
in
builtins.attrValues (
  builtins.mapAttrs (name: derivation: {
    changed = (known.${name} or null) != derivation;
    ${kind} = name;
  }) (read now)
)
