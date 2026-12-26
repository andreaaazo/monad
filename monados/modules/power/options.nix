# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, ... }: {
  options.monad.power = {
    enable = lib.mkEnableOption "the two power profiles of the machine: `performance` on mains, `power-saver` on battery. `performance` holds the speed of the processor up, with a battery only where `power-saver` can let it go again";
    battery = lib.mkOption {
      type = lib.types.bool;
      description = "Whether the machine has a battery. With one the profile follows the charger. Without one it is always `performance`, and the SATA links stay at full power.";
    };
    server.enable = lib.mkEnableOption "the processor of a server, left to the kernel: at rest nothing holds its speed up, and under load nothing caps it. Not with `enable`";
  };
}
