# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

config:
let
  disks = config.disko.devices.disk;
  labels =
    name:
    map (partition: partition.label) (
      builtins.attrValues disks.${name}.content.partitions
    );
  person = config.users.users.${config.monad.users.name};
in
{
  disks = map (name: disks.${name}.device) (builtins.attrNames disks);
  format = config.system.build.diskoScript.drvPath;
  group = config.users.groups.${person.group}.gid;
  key = config.monad.secrets.keyFile;
  keyMap = "${config.console.keyMap}";
  keys = if config.monad.boot.enable then config.monad.boot.keys else null;
  labels = builtins.concatMap labels (builtins.attrNames disks);
  log = "${config.monad.persistence.root}/installer.log";
  mainDisk = config.monad.disks.main.device;
  name = config.monad.users.name;
  origin = "https://github.com/${config.monad.nix.origin}.git";
  password = person.hashedPasswordFile;
  persistence = config.monad.persistence.root;
  repository = config.monad.nix.repository;
  reserved = config.monad.disks.reservedSize;
  system = config.system.build.toplevel.drvPath;
  user = person.uid;
}
