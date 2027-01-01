# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  outputs =
    _:
    let
      says = file: import (../. + "/${file}");
      host = said: {
        role = builtins.mapAttrs (_: _: { }) (said.role or { });
        user = said.user or "";
      };
    in
    {
      data = builtins.mapAttrs (
        _: file:
        if builtins.substring 0 6 file == "hosts/" then host (says file) else says file
      ) (builtins.fromJSON (builtins.readFile ./files.json));
    };
}
