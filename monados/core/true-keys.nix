# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, ... }: {
  options.disko.devices = lib.mkOption {
    apply =
      devices:
      let
        weakens =
          line:
          builtins.match ".*luksFormat.* (--iter-time|--pbkdf|-[[:alpha:]]*i).*" line
          != null;
      in
      lib.throwIf (lib.any weakens (lib.splitString "\n" devices._create))
        "disko.devices formats a disk with --pbkdf, --iter-time or -i, so its key is quick to guess: only the machines of the tests may. Take them out of its extraFormatArgs."
        devices;
  };
}
