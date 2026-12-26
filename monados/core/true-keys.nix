# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  weakens =
    line:
    builtins.match ".*luksFormat.* (--iter-time|--pbkdf|-[[:alpha:]]*i).*" line
    != null;
in
{
  options.disko.devices = lib.mkOption {
    type = lib.types.submodule {
      options._create = lib.mkOption {
        apply =
          script:
          lib.throwIf (lib.any weakens (lib.splitString "\n" script))
            "disko.devices formats a disk with --pbkdf, --iter-time or -i, so its key is quick to guess: only the machines of the tests may. Take them out of its extraFormatArgs."
            script;
      };
    };
  };

  config.assertions = lib.seq config.disko.devices._create [ ];
}
