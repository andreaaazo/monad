# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config }: {
  awake.enable = true;
  boot.server = {
    choice = config.monad.disks.startChoice;
    partitions = config.monad.disks.startPartitions;
  };
  disks = { inherit (config.monad.boot) startNotes; };
  folder.carry = true;
  headless.enable = true;
  health.enable = true;
  journal.enable = true;
  memory = {
    compressed = 16;
    endsThrashing = true;
  };
  nix = {
    folder = false;
    leftovers = false;
    part.fields = [ "sshKeys" ];
  };
  ssh = {
    enable = true;
    keys = config.monad.people.${config.monad.host.user}.sshKeys;
  };
}
