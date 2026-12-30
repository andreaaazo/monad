# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  lib,
  pkgs,
  kept ? lib.importJSON ./sizes.json,
}:
{
  host =
    { config, ... }:
    let
      role = lib.head (lib.attrNames config.monad.host.role);
    in
    pkgs.runCommand "sizes-of-${role}.json"
      {
        __structuredAttrs = true;
        exportReferencesGraph.closure = [ config.system.build.toplevel ];
        nativeBuildInputs = [ pkgs.jq ];
      }
      ''
        jq --arg name ${role} \
          --argjson kept ${lib.escapeShellArg (builtins.toJSON kept.${role})} \
          '{
            $kept,
            $name,
            contents: [.closure[] | [(.path | sub("^/nix/store/[^-]+-"; "")), .narSize]] | sort
          }' "$NIX_ATTRS_JSON_FILE" >"$out"
      '';
}
