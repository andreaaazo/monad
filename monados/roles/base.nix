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
  memory.compressed = 32;
  nix = {
    folder = false;
    leftovers = false;
    part.fields = [ "sshKeys" ];
    sources = false;
    tools = false;
  };
  ssh = {
    enable = true;
    keys = config.monad.people.${config.monad.host.user}.sshKeys;
  };
}
