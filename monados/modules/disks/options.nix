# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  lib,
  options,
  pkgs,
  ...
}:
let
  inherit (lib) types;

  declared =
    type:
    type
    // {
      emptyValue = { };
      substSubModules = modules: declared (type.substSubModules modules);
    };

  eachOnce =
    type:
    types.addCheck type lib.allUnique
    // {
      description = "${type.description}, each at most once";
    };

  wholeDisk =
    types.addCheck (types.strMatching "/dev/disk/by-id/[^/]+") (
      device:
      builtins.match ".*-part[0-9]+" device == null
      && builtins.match ".*/(nvme-eui[.]|nvme-uuid[.]|wwn-)[^/]*" device == null
    )
    // {
      description = "path of a whole disk in /dev/disk/by-id, not of a partition, and not by the number of its maker (nvme-eui., nvme-uuid., wwn-), which equal disks can share";
    };

  systemRoom = types.addCheck types.ints.positive (size: size >= 512) // {
    description = "integer of 512 or more";
  };

  place =
    types.strMatching "/dev/disk/by-path/pci-[0-9a-f]{4}(:[0-9a-f]{2}){2}[.][0-7](-scsi-[0-9]+(:[0-9]+){3}|-ata-[0-9]+([.][0-9]+)?|-nvme-[0-9]+)?"
    // {
      description = "path of a whole disk in /dev/disk/by-path, by its place on the PCI bus, which holds no number or address of its machine";
    };

  diskType = types.enum [
    "nvme"
    "ssd"
    "hdd"
  ];

  kindOf =
    device:
    lib.mkOption {
      type = diskType;
      apply =
        type:
        lib.throwIf (lib.hasPrefix "/dev/disk/by-id/nvme-" device && type != "nvme")
          "The type of ${device} is ${type} in host.nix, and its name says that it is an NVMe disk: write nvme, or the name of the right disk."
          type;
      description = "Kind of disk: `nvme`, as each disk whose name starts with `nvme-`; `ssd` for a SATA or USB SSD or eMMC; `hdd` for a rotational disk.";
    };

  kind = types.enum [
    "ai"
    "data"
    "gaming"
    "vms"
  ];

  disk =
    holds:
    declared (
      types.submodule (
        { config, ... }: {
          options = {
            device = lib.mkOption {
              type = wholeDisk;
              description = "Path of the whole disk in `/dev/disk/by-id`, by its name with the model and the serial number, if it has one.";
              example = "/dev/disk/by-id/nvme-Samsung_SSD_990_PRO_2TB_S7KHNJ0X000000X";
            };
            type = kindOf config.device;
            holds = lib.mkOption {
              type = declared (eachOnce holds);
              description = ''
                What the disk holds besides the system, each in a subvolume at `/persist/<dir>`, or `/persist/bulk/<dir>` on the bulk disk:

                - `ai`: local models, in `models`.
                - `data`: media, archives and backups, in `data`.
                - `gaming`: games, in `gaming`.
                - `vms`: VM images and databases, in `vms`, without copy-on-write.

                At each start every folder, not what is in it, is given to the person who uses the machine, or left as it is without `monad.users`.
              '';
            };
          };
        }
      )
    );
  serverDisk = declared (
    types.submodule (
      { config, ... }: {
        options = {
          device = lib.mkOption {
            type = wholeDisk;
            description = "Path of the whole disk in `/dev/disk/by-id`, by its name with the model and the serial number, if it has one.";
            example = "/dev/disk/by-id/nvme-Samsung_SSD_990_PRO_2TB_S7KHNJ0X000000X";
          };
          type = kindOf config.device;
          set = lib.mkOption {
            type = types.enum [
              "fast"
              "large"
              "none"
            ];
            description = ''
              Which data the partition `data-<n>` of the disk holds:

              - `fast`: services, builds and games, at `/persist/fast`. Disks of one kind: the fastest at format, or one slower and larger, whose partner is faster.
              - `large`: archives, at `/persist/large`, on two disks or more. Each block has two copies: the space is half of the disks, or the sum of the others when one is larger than all of them.
              - `none`: nothing, until a second disk makes the large data with it.

              The system is mirrored on the `fast` disks and on the partner. Every other disk holds a spare of it, which takes the place of a disk that dies.
            '';
          };
        };
      }
    )
  );

  checked =
    check: type:
    types.addCheck type check
    // {
      substSubModules = modules: checked check (type.substSubModules modules);
    };

  isWrittenOnce =
    server:
    let
      pair = "{ device = \"/dev/disk/by-id/…\"; size = <MiB>; }";
    in
    lib.foldr
      (
        old: lib.throwIf old.when "In the disks of the server in host.nix, ${old.cure}."
      )
      true
      [
        {
          when = server ? alone;
          cure = "delete alone: their list says it";
        }
        {
          when = server ? partnerSize;
          cure = "delete partnerSize: partner holds it, as ${pair}, or is null";
        }
        {
          when = lib.isString (server.partner or null);
          cure = "write partner as ${pair}: the disk, and the size of its copy";
        }
      ];

  partner = types.submodule {
    options = {
      device = lib.mkOption {
        type = wholeDisk;
        description = "Path of the partner, as in `disks`, where it is out of `fast` and of another kind.";
        example = "/dev/disk/by-id/ata-WDC_WD40EFPX-68C6CN0_WD-WX12D3000000";
      };
      size = lib.mkOption {
        type = types.ints.positive;
        description = "Size of `partner-<n>`, the copy of the fast data on the partner, in MiB. It is at least that of `data-<n>` on the fast disk, or the format may stop. The rest of the partner is its own `data-<n>`. The fast disk leaves its last 64 MiB free, so a disk of the same size, or a few MiB smaller, holds the copy.";
      };
    };
  };

  refuse =
    server:
    let
      count = lib.length server.disks;
      inSet = set: lib.filter (disk: disk.set == set) server.disks;
      fast = inSet "fast";
      kinds = lib.unique (map (disk: disk.type) fast);
      mirrors = lib.any (
        disk: disk.device == server.partner.device && !lib.elem disk.type kinds
      ) server.disks;
    in
    lib.foldr (check: value: lib.throwIf check.when check.message value) server [
      {
        when = options.monad.disks.main.isDefined;
        message = "monad.disks.server and monad.disks.main are two layouts: set one of them.";
      }
      {
        when = count == 1 && server.fastStack != "md";
        message = "monad.disks.server.fastStack is md on a server of one disk, so that a second can join its data.";
      }
      {
        when = !lib.allUnique (map (disk: disk.device) server.disks);
        message = "monad.disks.server lists a disk twice.";
      }
      {
        when = fast == [ ];
        message = "monad.disks.server has no disk in its fast set.";
      }
      {
        when = lib.length kinds > 1;
        message = "monad.disks.server mixes kinds of disk in its fast set (${lib.concatStringsSep ", " kinds}).";
      }
      {
        when = lib.length (inSet "large") == 1;
        message = "monad.disks.server has one disk in its large set, which would hold no copy: set it to none until a second joins.";
      }
      {
        when = server.partner == null && count > 1 && lib.length fast == 1;
        message = "monad.disks.server has one disk in its fast set: name the partner that mirrors it.";
      }
      {
        when = server.partner != null && lib.length fast > 1;
        message = "monad.disks.server.partner mirrors a lone disk of the fast set, which has ${toString (lib.length fast)}.";
      }
      {
        when = server.partner != null && !mirrors;
        message = "monad.disks.server.partner is not one of its disks out of the fast set, of another kind than the fast one.";
      }
      {
        when = server.partner != null && server.fastStack != "md";
        message = "monad.disks.server.fastStack is md with a partner, which btrfs would read from as much as from the fast disk.";
      }
    ];
in
{
  options.monad.disks = {
    enable = lib.mkEnableOption "the disk layout, built by disko. No layout has a bcache: a disk that says it is part of one is not joined by itself";
    main = lib.mkOption {
      type = disk (types.listOf kind);
      description = "System disk.";
    };
    bulk = lib.mkOption {
      type = declared (types.nullOr (disk (types.nonEmptyListOf kind)));
      apply =
        bulk:
        lib.throwIf (
          bulk != null && bulk.device == config.monad.disks.main.device
        ) "monad.disks.bulk.device is the same disk as monad.disks.main.device." bulk;
      description = "Second disk, under `/persist/bulk`, or `null`. The boot never waits for it.";
    };
    server = lib.mkOption {
      type = declared (
        checked isWrittenOnce (
          types.submodule {
            options = {
              disks = lib.mkOption {
                type = declared (types.nonEmptyListOf serverDisk);
                description = "The disks, in their order at format: disk `<n>` holds the partitions `esp-<n>`, `system-<n>` and `data-<n>`, and the partner `partner-<n>`. A new disk is added at the end. With one disk alone, its death loses everything.";
              };
              systemSize = lib.mkOption {
                type = systemRoom;
                description = "Size of the member of the system on each disk, in MiB: 512 is the least tried, and the installer gives 24 GiB or more. The rest of the disk, after its ESP, holds its data. With `fastStack = \"md\"`, an old disk of the fast data comes back by itself only while 1 GiB of the system is free.";
              };
              partner = lib.mkOption {
                type = declared (types.nullOr partner);
                description = "Disk that mirrors a lone `fast` disk, for the system and the fast data, or `null`. Each write waits for both, and reads come from the faster of the two.";
              };
              fastStack = lib.mkOption {
                type = types.enum [
                  "md"
                  "btrfs"
                ];
                description = "How the fast data were formatted, which a disk that joins keeps: `md`, RAID1 over dm-integrity under LUKS and btrfs; `btrfs`, RAID1 of btrfs over LUKS on each disk.";
              };
              stick = lib.mkOption {
                type = types.strMatching "[0-9a-f]{8}-([0-9a-f]{4}-){3}[0-9a-f]{12}";
                description = "PARTUUID of the GPT partition of the USB stick whose first 4096 bytes unlock the system. Without the stick, the boot asks for the recovery passphrase. Each month the server tries the stick, without a write, and `monad-disks status` says when it is gone or does not open. When it breaks, `sudo monad-disks stick <USB stick>`, on the server in use, makes another one with this same name: it asks the recovery passphrase, and erases the stick once `erase` is typed. Then it says how many older keys still open the system, and closes them once `close` is typed: from then on only this stick and the recovery passphrase open the disks in use, with no way back. Without that word the older sticks still open them, and the same command, with the new stick, asks again.";
              };
            };
          }
        )
      );
      apply = refuse;
      description = "Disks of a server: the system on md RAID1 over dm-integrity, the fast data, and the large data. Not with `main`. Who enters reads which of them are not whole, which disk of a whole one gave blocks that did not read since the last monthly check began, and that the key stick is gone or did not open the system when it was last tried. `monad-disks status`, for any account, says the same, when the stick last opened the system, and whether each of them is whole, names the disk that is not, or whose start partition is not mounted, and says when the monthly scrub last read its btrfs whole and, on md, when the monthly check last read both copies. When disks ran one without the other, it says which of them this start took, why, when each was last written, and how to look at the others. `sudo monad-disks keep <disk>`, for a disk in use, then erases for good what was set aside of its sets: it first reads, for hours on a large disk, all that the disks in use hold, stops when a file does not read, and erases once `erase` is typed. `sudo monad-disks join <disk>` formats a blank disk, declared and deployed before, and adds it to its sets, in use; for one of a btrfs set it asks the recovery passphrase and spreads the data on it. It makes no new set. `sudo monad-disks replace <old> <new>` gives a blank disk, declared in the place of a dead one and deployed, the copies that the dead one held; the data stay in use, or come back if a reboot left them unmounted. When the server stops in the middle, its next start goes on with the copies by itself, once the new disk is formatted; before that, the same command formats it again. A btrfs with no room for the copy stops it; one with no room for two copies of all it holds keeps the new disk and gives the data back, but it ends in error. Both say how to make room. A disk that was away while another one ran comes back by itself, to its place too when a spare took it, once every block that the system in use holds was read: `monad-disks status` says how much is left. When a block does not read, its copy of the system stays out, as it may be the last good one, and `monad-disks status` says how to put the file back: leave the disk connected, as its fast data may be in use. So a server of two disks or more takes no swap file. `join` and `replace` end by mounting the start partition of the disk, or in error when it does not mount; right after a start, `replace` may ask to try again in a minute. While one of them, `keep` or `stick` runs, no update starts, but one to a monadOS from before this check, and neither starts during an update: the second stops at once and names the first. A monadOS from before the disk was declared, from the start menu, starts without it and may leave the data of its sets unmounted: they are still there, and come back once the newer one starts again. `nh os rollback` and `nh os switch` refuse to write one, as `monad.boot.server` says.";
    };
    virtual = lib.mkOption {
      type = place;
      description = "Path of the one disk of a virtual machine at a provider, in `/dev/disk/by-path`, by its place and not by a name that holds the number of the machine. The format alone reads it: an installed machine finds its partitions by their labels, wherever the provider moves the disk. Not with `main` or `server`. Everything but the start is encrypted, and at each start the passphrase is asked on the screen of the machine, with no limit of time or of wrong ones. The format reads it from `/tmp/recovery`, 64 letters of `cbdefghijklnrtuv` and nothing after them, and stops before it writes when they are not that. Nothing else opens the disk: lost, all it holds is gone. The disk is never told which of the encrypted space is free, so a copy of it does not show it either. Made larger at the provider, its new space is there after the next restart, for good: it never gets smaller again.";
      example = "/dev/disk/by-path/pci-0000:00:05.0-scsi-0:0:0:0";
    };
    data = lib.mkOption {
      type = types.attrsOf types.path;
      readOnly = true;
      description = "Mount point of each data set of a server, for the `RequiresMountsFor` of the services that use it: a set whose disk is missing stays unmounted.";
    };
    startPartitions = lib.mkOption {
      type = types.nonEmptyListOf types.path;
      readOnly = true;
      description = "Mount point of the EFI system partition of each disk that starts the machine, in the order of the disks, for `monad.boot.server.partitions`. Each is the first partition of its disk.";
    };
    readable = lib.mkOption {
      type = types.package;
      readOnly = true;
      default = pkgs.callPackage ./readable.nix { };
      defaultText = lib.literalMD "the program of `modules/disks/readable.nix`";
      description = "The program that reads both ends of each device given to it, and stops with the reason when one does not answer: a device counts as blank only after it. The format runs it before its first write, and the installer before it asks to erase.";
    };
    arrays = lib.mkOption {
      type = types.path;
      readOnly = true;
      default = lib.getExe' (pkgs.callPackage ./program { }) "monad-arrays";
      defaultText = lib.literalMD "`monad-arrays` of `modules/disks/program`";
      description = "The program that says which copies of an array may start together, by the superblock of each, and refuses when one of them may hold what the others lack. The start of a server asks it, and so does the installer before it opens the disks of one.";
    };
    program = lib.mkOption {
      type = types.nullOr types.path;
      readOnly = true;
      default =
        if options.monad.disks.server.isDefined then
          lib.getExe' (pkgs.callPackage ./program { }) "monad-disks"
        else
          null;
      defaultText = lib.literalMD "`monad-disks` of `modules/disks/program` with `server`, else null";
      description = "The command `monad-disks` of this version, for what asks it which disks in use another version does not declare, as `monad.boot.server.disksProgram` does. Null without `server`, whose disks alone are in sets.";
    };
    startChoice = lib.mkOption {
      type = types.path;
      readOnly = true;
      default = "/run/monad-disks-start";
      description = "File where the start of a server says why it runs from these disks and not from the others: `menu`, a person chose them; `version`, they hold the version that started; `latest`, they wrote last; `mdadm`, it could not judge them, or start those it chose, and mdadm shows these written last; `alone`, the disks written after them did not start; `kept`, `sudo monad-disks keep` erased the others since.";
    };
    startNotes = lib.mkOption {
      type = types.nullOr types.path;
      default = null;
      description = "File where what starts the machine says, a line each, what `monad-disks status` cannot see of a start, as `monad.boot.startNotes` does. Once it is there, that start is judged. `noted`: the choice made in the menu is for this start alone. `kept`: the disks kept by `sudo monad-disks keep` take the next starts too. `clock <seconds>`: this start had lost the time, for a disk or a version of that time, in seconds since 1970, was there before. `undated <mount point>`: the last start from the disk of that start partition had lost it too. Null, the status says nothing of the clock.";
      example = "/run/monad-boot-start/notes";
    };
    startProgram = lib.mkOption {
      type = types.path;
      description = "Program of what starts a server, as `monad.boot.program`, which says whether an update is open. Asked `left-to-type`, it answers any account with one word: with any but `nothing`, and when it does not answer, `monad-disks status` names no restart before its command. Asked `stays` by root, it fails with 65 while a restart may start another version, and then no disk enters; when no disk that is here would start another, one enters, as it may be the only way on. A server that declares `server` and sets none does not build.";
    };
    hibernation = lib.mkOption {
      type = types.bool;
      description = "Whether to add a swap file twice as large as the RAM, to hibernate to. The system also swaps to it when the RAM is full.";
    };
    battery = lib.mkOption {
      type = types.bool;
      description = "Whether the machine has a battery: a `BAT*` in `/sys/class/power_supply`.";
    };
    reservedSize = lib.mkOption {
      type = types.ints.positive;
      readOnly = true;
      description = "What the layout takes on the main disk before any file, in MiB: `/boot` and the swap file. The installer refuses a disk that has no room for it and for the system.";
    };
  };
}
