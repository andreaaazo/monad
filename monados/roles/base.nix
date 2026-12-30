# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, role }: {
  awake.enable = true;
  boot = {
    enable = true;
    server = {
      choice = config.monad.disks.startChoice;
      partitions = config.monad.disks.startPartitions;
    };
  };
  disks = {
    enable = true;
    startNotes = config.monad.boot.startNotes;
  };
  headless.enable = true;
  journal.enable = true;
  memory = {
    enable = true;
    compressed = 32;
  };
  network.enable = true;
  nix = {
    enable = true;
    origin = role.repository;
    sources = false;
    tools = false;
  };
  persistence.enable = true;
  secrets = {
    enable = true;
    inherit (config.monad.host) recipient;
  };
  ssh = {
    enable = true;
    keys = config.monad.people.${role.user}.sshKeys;
  };
  users = {
    enable = true;
    name = role.user;
  };
}
