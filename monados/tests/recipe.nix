# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib }:
program:
let
  paths = lib.attrNames (builtins.getContext (builtins.toJSON program.drvAttrs));

  nameOf =
    path:
    (builtins.parseDrvName (lib.removeSuffix ".drv" (lib.substring 44 (-1) path)))
    .name;
in
lib.sort lib.lessThan (map nameOf paths)
