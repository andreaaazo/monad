# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  lib,
  options,
  ...
}:
let
  cfg = config.monad.disks;

  persist = config.monad.persistence.root;

  sets =
    if options.monad.disks.server.isDefined then
      [ "fast" ]
      ++ lib.optional (lib.any (disk: disk.set == "large") cfg.server.disks) "large"
    else
      lib.optional options.monad.disks.virtual.isDefined "fast";
in
{
  config = lib.mkIf cfg.enable {
    assertions = [
      {
        assertion = config.monad.persistence.enable;
        message = "monad.disks empties / at every boot, so only monad.persistence keeps the state of the system: enable monad.persistence.";
      }
    ];

    monad.disks = {
      data = lib.genAttrs sets (set: "${persist}/${set}");
      startPartitions =
        if options.monad.disks.server.isDefined then
          lib.imap0 (index: _: "/boot/esp-${toString index}") cfg.server.disks
        else
          [ "/boot" ];
    };
  };
}
