# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ report }:
let
  identifies =
    value:
    builtins.isString value
    && builtins.match "/dev/.*|.*(en|wl|ww)x[0-9a-f]{12}.*" value != null;

  redact =
    value:
    if builtins.isAttrs value then
      builtins.mapAttrs (_: redact) (
        removeAttrs value (
          builtins.filter (name: name == "serial" || identifies value.${name}) (
            builtins.attrNames value
          )
        )
      )
    else if builtins.isList value then
      map redact (builtins.filter (item: !identifies item) value)
    else
      value;
in
redact (removeAttrs (builtins.fromJSON report) [ "smbios" ])
