# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

config:
let
  disks = config.disko.devices.disk;
  person = config.users.users.${config.monad.users.name};

  inherit (config.boot.loader) grub;

  inherit (config.monad) boot;

  onMain = value: if config.monad.host.role ? workstation then value else null;
in
{
  disks = map (name: disks.${name}.device) (builtins.attrNames disks);
  format = config.system.build.diskoScript.drvPath;
  group = config.users.groups.${person.group}.gid;
  key = config.monad.secrets.keyFile;
  keyMap = "${config.console.keyMap}";
  keys = if boot.enable then boot.keys else null;
  log = "${config.monad.persistence.root}/installer.log";
  mainDisk = onMain config.monad.disks.main.device;
  menu = boot.enable && grub.enable;
  name = config.monad.users.name;
  origin = "https://github.com/${config.monad.nix.origin}.git";
  password = person.hashedPasswordFile;
  persistence = config.monad.persistence.root;
  repository = config.monad.nix.repository;
  reserved = onMain config.monad.disks.reservedSize;
  starts =
    if !boot.enable then
      [ ]
    else if grub.enable then
      map (menu: menu.path) grub.mirroredBoots
    else
      boot.server.partitions;
  system = config.system.build.toplevel.drvPath;
  user = person.uid;
}
