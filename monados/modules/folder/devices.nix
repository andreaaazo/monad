# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib }:
let
  space = "[[:space:]]*";

  field = "${space}\"[a-z]+\":${space}(\"[^\"\\\\]*\"|[0-9]+)${space}";

  words =
    text:
    lib.concatLists (lib.filter lib.isList (builtins.split "\"([a-z]+)\":" text));

  isFlat =
    text:
    lib.stringLength text < 8192
    && builtins.match "[{]${field}(,${field})*[}]${space}" text != null
    && lib.allUnique (words text);

  flat = lib.filterAttrs (_: isFlat);

  isServer = lib.hasInfix "\"address\"";

  signs = builtins.match ".*\"signs\": ?\"(ssh-ed25519 [A-Za-z0-9+/]+)\".*";
in
{
  meetsAnother =
    name: devices:
    lib.any (device: builtins.match ".*\"meets\": \"[^\"].*" device != null) (
      lib.attrValues (flat (removeAttrs devices [ "${name}.json" ]))
    );

  signersOf =
    devices:
    lib.sort lib.lessThan (
      lib.unique (
        lib.concatMap (device: lib.defaultTo [ ] (signs device)) (
          lib.filter (device: !isServer device) (lib.attrValues (flat devices))
        )
      )
    );
}
