# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  lib,
  options,
  pkgs,
  utils,
  ...
}:
let
  inherit (config.monad.disks) server;

  inherit (import ./legs.nix { inherit config lib; })
    check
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
    opening
    part
    partition
    partners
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

  program = pkgs.callPackage ./program { };

  formatted = disk: config.disko.devices.disk.${diskName disk}.content.partitions;

  table =
    disk:
    lib.concatStringsSep " " (
      [ "--align-end" ]
      ++
        map
          (
            name:
            let
              number = toString numbers.${name};
              held = (formatted disk).${name};
            in
            "--new=${number}:${held.start}:${held.end} --typecode=${number}:${held.type} --change-name=${number}:${held.label}"
          )
          (lib.sort (a: b: numbers.${a} < numbers.${b}) (lib.attrNames (formatted disk)))
    );

  unlocked = disk: "--key-file ${keys.${disk.set}} ${partition "data" disk}";

  encrypting =
    disk:
    "cryptsetup luksFormat --batch-mode ${toString (formatted disk).data.content.extraFormatArgs} ${unlocked disk}";

  unlocking =
    disk:
    let
      inherit ((formatted disk).data) content;
      inherit (content) settings;
    in
    toString (
      [ "cryptsetup open --persistent" ]
      ++ lib.optional (settings.allowDiscards or false) "--allow-discards"
      ++ lib.optionals (settings.bypassWorkqueues or false) [
        "--perf-no_read_workqueue"
        "--perf-no_write_workqueue"
      ]
      ++ [
        (unlocked disk)
        content.name
      ]
    );

  opens =
    disk:
    lib.listToAttrs (
      map (
        set: lib.nameValuePair (integrity set disk) "integritysetup ${opening set disk}"
      ) (setsOf disk)
    )
    // lib.optionalAttrs (onBtrfs disk) { ${leg disk} = unlocking disk; };

  steps =
    disk:
    [
      "udevadm settle --timeout=120"
      "mkfs.vfat ${toString (formatted disk).esp.content.extraArgs} ${partition "esp" disk}"
    ]
    ++ lib.concatMap (set: [
      "integritysetup ${formatting (partition (part set disk) disk)}"
      (opens disk).${integrity set disk}
    ]) (setsOf disk)
    ++ lib.optionals (onBtrfs disk) [
      (encrypting disk)
      (opens disk).${leg disk}
    ];

  layout = {
    inherit (server)
      systemSize
      partner
      partnerSize
      fastStack
      stick
      ;
    inherit stickSize;
    disks = map (disk: {
      inherit (disk) device type set;
      partitions = lib.genAttrs (
        [
          "esp"
          "system"
          "data"
        ]
        ++ lib.optional (isPartner disk) "partner"
      ) (part: partition part disk);
      table = table disk;
      format = steps disk;
      open = opens disk;
      start = startPartition disk;
      recovery =
        if onBtrfs disk then
          "cryptsetup luksAddKey --batch-mode ${unlocked disk} -"
        else
          null;
      writeMostly = slower disk;
    }) disks;
    sets = {
      system = {
        array = "md_system";
        members = map (integrityOf "system") (fast ++ partners);
        spares = map (integrityOf "system") spares;
        scrub = scrub "system" "/";
      }
      // mirrorOf "md_system";
      fast =
        if md then
          {
            array = "md_fast";
            members = map (integrityOf "fast") members.fast;
            scrub = scrub "fast" mounts.fast;
          }
          // mirrorOf "md_fast"
        else
          btrfsSet "fast";
    }
    // lib.optionalAttrs (large != [ ]) { large = btrfsSet "large"; };
    try = {
      unit = "${trying}.service";
      result = "/var/lib/${results}/stick.json";
    };
    inherit mounts;
    apart = "/var/lib/${results}/apart";
    notes = config.monad.disks.startNotes;
  }
  // lib.optionalAttrs (md && !server.alone) {
    look = "/var/lib/${results}/look.json";
  }
  // lib.optionalAttrs (!server.alone) {
    resume = {
      unit = "${renewing}.service";
      result = "/var/lib/${results}/replace.json";
    };
  };

  held = name: part: disk: {
    inherit name;
    disk = disk.device;
    partition = partition part disk;
  };

  integrityOf = set: disk: held (integrity set disk) (part set disk) disk;

  legOf =
    disk: held (leg disk) "data" disk // { unlock = "unlock-${leg disk}.service"; };

  btrfsSet = set: {
    metadata = metadata set;
    members = map legOf (inSet set);
    scrub = scrub set mounts.${set};
  };

  scrub = set: mount: {
    unit = "btrfs-scrub@${utils.escapeSystemdPath mount}.service";
    result = "/var/lib/${results}/${set}.json";
  };

  mirrorOf =
    array:
    lib.optionalAttrs (lib.elem array mirrors) {
      return = "${returning}.service";
      roll = "/var/lib/${results}/${array}-roll";
      check = {
        unit = "${check}${array}.service";
        result = "/var/lib/${results}/${array}.json";
      };
      read = {
        unit = "${reading}.service";
        result = "/var/lib/${results}/${array}-read.json";
      }
      // lib.optionalAttrs (array == "md_fast") { key = keys.fast; };
    };
in
{
  config =
    lib.mkIf (config.monad.disks.enable && options.monad.disks.server.isDefined)
      {
        environment.systemPackages = [ program ];

        environment.etc."monad-disks/layout.json".text = builtins.toJSON layout;
      };
}
