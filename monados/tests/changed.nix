# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  before,
  kind,
  now,
}:
let
  known = builtins.fromJSON before;
in
builtins.attrValues (
  builtins.mapAttrs (name: derivation: {
    changed = (known.${name} or null) != derivation;
    ${kind} = name;
  }) (builtins.fromJSON now)
)
