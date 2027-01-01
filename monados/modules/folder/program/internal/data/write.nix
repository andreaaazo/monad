# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, value }:
(import lib).generators.toPretty { } (
  builtins.fromJSON (builtins.readFile value)
)
+ "\n"
