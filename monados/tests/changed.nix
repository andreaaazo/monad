# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ before, now }:
let
  known = builtins.fromJSON before;
in
builtins.attrValues (
  builtins.mapAttrs (slice: derivation: {
    changed = (known.${slice} or null) != derivation;
    inherit slice;
  }) (builtins.fromJSON now)
)
