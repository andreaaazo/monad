# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

config:
let
  inherit (config.disko.devices) disk mdadm;
  person = config.users.users.${config.monad.users.name};

  inherit (config.boot.loader) grub;

  inherit (config.monad) boot folder;

  inherit (config.monad.host) role;

  onMain = value: if role ? workstation then value else null;

  inherit (disk.main.content.partitions) start system;

  opened =
    if role ? server then
      mdadm.system.content.name
    else if role ? cloud then
      system.content.name
    else
      null;
in
{
  disks = map (name: disk.${name}.device) (builtins.attrNames disk);
  enter = if opened == null then null else config.monad.ssh.keys;
  format = config.system.build.diskoScript.drvPath;
  group = config.users.groups.${person.group}.gid;
  identity = config.monad.ssh.hostKey;
  key = config.monad.secrets.keyFile;
  keyMap = "${config.console.keyMap}";
  keys = if boot.enable then boot.keys else null;
  locked =
    if role ? cloud then
      {
        name = opened;
        start = start.label;
        system = system.label;
      }
    else
      null;
  log = "${config.monad.persistence.root}/installer.log";
  mainDisk = onMain config.monad.disks.main.device;
  menu = boot.enable && grub.enable;
  mounts =
    if opened == null then
      [ ]
    else
      map
        (mount: {
          inherit (mount) device;
          options = builtins.concatStringsSep "," mount.options;
          path = mount.mountPoint;
        })
        (
          builtins.filter (
            mount:
            mount.device == "/dev/mapper/${opened}"
            || builtins.elem mount.mountPoint boot.server.partitions
          ) config.system.build.fileSystems
        );
  name = config.monad.users.name;
  network =
    if role ? cloud then
      config.environment.etc."systemd/network/50-provider.network".source
    else
      null;
  password = person.hashedPasswordFile;
  persistence = config.monad.persistence.root;
  readable = "${config.monad.disks.readable}/bin/monad-disk-readable";
  recovery =
    if role ? server then
      builtins.head mdadm.system.content.additionalKeyFiles
    else if role ? cloud then
      system.content.passwordFile
    else
      null;
  repository = config.monad.nix.repository;
  reserved = onMain config.monad.disks.reservedSize;
  server =
    if role ? server then
      {
        arrays = map (name: "/dev/md/${name}") (builtins.attrNames mdadm);
        layout = config.monad.disks.server;
      }
    else
      null;
  signers = if folder.carry then folder.signers else [ ];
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
