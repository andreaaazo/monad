# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, ... }: {
  _module.args.schema = import ../program/schema.nix {
    inherit lib;
    elsewhere = [ "cloud" ];
    notYet = [ ];
  };
}
