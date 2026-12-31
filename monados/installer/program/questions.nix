# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  lib,
  nixpkgs,
  options,
  pkgs,
  schema,
}:
{
  inherit nixpkgs;
  folders = {
    layout = "${pkgs.xkeyboard_config}/share/X11/xkb/symbols";
    timeZone = "${pkgs.tzdata}/share/zoneinfo";
  };
  person = schema options.monad.people.type.nestedTypes.elemType;
  redact = builtins.readFile ../../contracts/host/redact.nix;
  release = lib.trivial.release;
  schema = schema options.monad.host.type;
}
