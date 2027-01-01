# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib }:
let
  inherit (config.monad.disks) server startPartitions;

  mounts = config.monad.disks.data;

  keys = import ./keys.nix { persist = config.monad.persistence.root; };

  stickSize = 4096;

  numbers = {
    esp = 1;
    system = 2;
    data = 3;
    partner = 4;
  };

  startPartition = disk: lib.elemAt startPartitions (lib.toInt disk.n);

  results = "monad-disks";

  behind = "/run/monad-disks-behind";

  ran = "/run/monad-disks-ran";

  check = "monad-disks-md-check@";

  trying = "monad-disks-try-stick";

  returning = "monad-disks-return";

  reading = "monad-disks-read";

  renewing = "monad-disks-replace";

  md = server.fastStack == "md";

  alone = lib.length server.disks == 1;

  mirrors = lib.optionals (!alone) ([ "md_system" ] ++ lib.optional md "md_fast");

  disks = lib.imap0 (index: disk: disk // { n = toString index; }) server.disks;

  inSet = set: lib.filter (disk: disk.set == set) disks;

  fast = inSet "fast";

  large = inSet "large";

  isPartner =
    disk: server.partner != null && disk.device == server.partner.device;

  partners = lib.filter isPartner disks;

  spares = lib.filter (disk: disk.set != "fast" && !isPartner disk) disks;

  active = fast ++ partners;

  speeds = {
    hdd = 0;
    ssd = 1;
    nvme = 2;
  };

  slower =
    disk: lib.any (other: speeds.${disk.type} < speeds.${other.type}) active;

  diskName = disk: "disk-${disk.n}";

  partition = part: disk: "${disk.device}-part${toString numbers.${part}}";

  part =
    set: disk:
    if set == "system" then
      "system"
    else if isPartner disk then
      "partner"
    else
      "data";

  members = {
    system = disks;
  }
  // lib.optionalAttrs md { fast = active; };

  setsOf =
    disk: lib.filter (set: lib.elem disk members.${set}) (lib.attrNames members);

  integrity = set: disk: "integrity-${set}-${disk.n}";

  discards = disk: disk.type != "hdd";

  opening =
    set: disk:
    "open ${lib.optionalString (discards disk) "--allow-discards "}${partition (part set disk) disk} ${integrity set disk}";

  light =
    disk: lib.length fast > 1 || disk.type == "nvme" || !lib.elem disk active;

  formatting =
    set: disk:
    "format --batch-mode ${lib.optionalString (light disk) "--journal-size 8M "}--sector-size 4096 ${partition (part set disk) disk}";

  opened = set: disk: "/dev/mapper/${integrity set disk}";

  leg = disk: "${disk.set}-${disk.n}";

  onBtrfs = disk: disk.set == "large" || (disk.set == "fast" && !md);

  metadata = set: if lib.length (inSet set) > 2 then "raid1c3" else "raid1";
in
{
  inherit
    active
    alone
    behind
    check
    discards
    diskName
    disks
    fast
    formatting
    inSet
    integrity
    isPartner
    keys
    large
    leg
    md
    members
    metadata
    mirrors
    mounts
    numbers
    onBtrfs
    opened
    opening
    part
    partition
    partners
    ran
    reading
    renewing
    results
    returning
    setsOf
    slower
    spares
    startPartition
    stickSize
    trying
    ;
}
