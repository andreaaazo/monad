# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ hosts, lib }:
let
  offered = [
    "role.workstation.audio"
    "role.workstation.bluetooth"
    "role.workstation.desktop"
    "role.workstation.keyboard.layout"
    "role.workstation.wifi"
    "timeZone"
  ];

  chosenBy =
    host:
    lib.optional (!host.placeholder) {
      inherit (host) user;
      choice = {
        answers = lib.concatMapAttrs (
          name: path:
          lib.optionalAttrs (lib.hasAttrByPath path host) {
            ${name} = lib.getAttrFromPath path host;
          }
        ) (lib.genAttrs offered (lib.splitString "."));
        battery = host.role.workstation.battery or false;
      };
    };

  readableIn =
    name: host:
    let
      chosen = chosenBy host;
      tried = builtins.tryEval (builtins.deepSeq chosen chosen);
    in
    if tried.success then
      tried.value
    else
      lib.warn
        "The ISO offers a new machine nothing of hosts/${name}: its host.nix lacks a value, or has a wrong one."
        [ ];
in
lib.mapAttrs (_: chosen: lib.unique (lib.catAttrs "choice" chosen)) (
  lib.groupBy (chosen: chosen.user) (
    lib.concatLists (lib.mapAttrsToList readableIn hosts)
  )
)
