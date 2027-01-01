# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  alone,
  hdd,
  layoutOf,
  lib,
  machine,
  nvme,
  partnered,
  server,
  serverWith,
  stick,
  tiered,
  ...
}:
let
  namesOf = lib.mapAttrsRecursive (
    _: held: if lib.isList held then map (one: one.name) held else held
  );
in
{
  testTellsEveryServerWhereToWriteDisksThatRanApart = {
    expr = map (built: (layoutOf built).apart) [
      partnered
      tiered
    ];
    expected = lib.replicate 2 "/var/lib/monad-disks/apart";
  };

  testTellsOnlyAServerWithTwoFastDisksOnMdWhereACopyWaits = {
    expr = map (built: (layoutOf built).look or null) [
      partnered
      (server { })
      alone
    ];
    expected = [
      "/var/lib/monad-disks/look.json"
      null
      null
    ];
  };

  testTellsEveryServerWithTwoDisksWhereAReplaceIsWrittenDown = {
    expr = map (built: (layoutOf built).resume or null) [
      partnered
      (server { })
      alone
    ];
    expected =
      lib.replicate 2 {
        unit = "monad-disks-replace.service";
        result = "/var/lib/monad-disks/replace.json";
      }
      ++ [ null ];
  };

  testWritesTheLayoutForItsProgram = {
    expr = layoutOf alone // {
      sets = namesOf (layoutOf alone).sets;
    };
    expected = {
      disks = [
        {
          device = "/dev/disk/by-id/nvme-a";
          type = "nvme";
          set = "fast";
          partitions = {
            esp = "/dev/disk/by-id/nvme-a-part1";
            system = "/dev/disk/by-id/nvme-a-part2";
            data = "/dev/disk/by-id/nvme-a-part3";
          };
          table = "--align-end --new=1:0:+4096M --typecode=1:EF00 --change-name=1:esp-0 --new=2:0:+1536M --typecode=2:8300 --change-name=2:system-0 --new=3:0:-64M --typecode=3:8300 --change-name=3:data-0";
          format = [
            "udevadm settle --timeout=120"
            "mkfs.vfat -F 32 /dev/disk/by-id/nvme-a-part1"
            "integritysetup format --batch-mode --sector-size 4096 /dev/disk/by-id/nvme-a-part3"
            "integritysetup open --allow-discards /dev/disk/by-id/nvme-a-part3 integrity-fast-0"
            "integritysetup format --batch-mode --sector-size 4096 /dev/disk/by-id/nvme-a-part2"
            "integritysetup open --allow-discards /dev/disk/by-id/nvme-a-part2 integrity-system-0"
          ];
          open = {
            integrity-fast-0 = "integritysetup open --allow-discards /dev/disk/by-id/nvme-a-part3 integrity-fast-0";
            integrity-system-0 = "integritysetup open --allow-discards /dev/disk/by-id/nvme-a-part2 integrity-system-0";
          };
          recovery = null;
          start = "/boot/esp-0";
          writeMostly = false;
        }
      ];
      fastStack = "md";
      mounts.fast = "/persist/fast";
      apart = "/var/lib/monad-disks/apart";
      notes = "/run/monad-boot-start/notes";
      sets = {
        fast = {
          scrub = {
            unit = "btrfs-scrub@persist-fast.service";
            result = "/var/lib/monad-disks/fast.json";
          };
          array = "md_fast";
          members = [ "integrity-fast-0" ];
        };
        system = {
          scrub = {
            unit = "btrfs-scrub@-.service";
            result = "/var/lib/monad-disks/system.json";
          };
          array = "md_system";
          members = [ "integrity-system-0" ];
          spares = [ ];
        };
      };
      inherit stick;
      stickSize = 4096;
      try = {
        unit = "monad-disks-try-stick.service";
        result = "/var/lib/monad-disks/stick.json";
      };
      systemSize = 1536;
      partner = null;
      partnerSize = null;
    };
  };

  testGivesTheProgramTheDiskOfEachMember = {
    expr = {
      members = map (held: "${held.name} ${held.disk} ${baseNameOf held.partition}") (
        lib.concatMap (set: set.members ++ set.spares or [ ]) (
          lib.attrValues (layoutOf partnered).sets
          ++ lib.attrValues (layoutOf (server { })).sets
        )
      );
      programs = lib.count (package: lib.getName package == "monad-disks") (
        partnered.config.environment.systemPackages
        ++ (server { }).config.environment.systemPackages
      );
    };
    expected = {
      members = [
        "integrity-fast-0 /dev/disk/by-id/nvme-a nvme-a-part3"
        "integrity-fast-1 /dev/disk/by-id/ata-b ata-b-part4"
        "large-1 /dev/disk/by-id/ata-b ata-b-part3"
        "large-2 /dev/disk/by-id/ata-c ata-c-part3"
        "integrity-system-0 /dev/disk/by-id/nvme-a nvme-a-part2"
        "integrity-system-1 /dev/disk/by-id/ata-b ata-b-part2"
        "integrity-system-2 /dev/disk/by-id/ata-c ata-c-part2"
        "integrity-system-3 /dev/disk/by-id/ata-d ata-d-part2"
        "fast-0 /dev/disk/by-id/nvme-a nvme-a-part3"
        "fast-1 /dev/disk/by-id/nvme-b nvme-b-part3"
        "integrity-system-0 /dev/disk/by-id/nvme-a nvme-a-part2"
        "integrity-system-1 /dev/disk/by-id/nvme-b nvme-b-part2"
      ];
      programs = 2;
    };
  };

  testGivesTheProgramTheStepsOfASlowerDisk = {
    expr = {
      inherit (lib.elemAt (layoutOf partnered).disks 1)
        table
        format
        open
        recovery
        writeMostly
        ;
      spare = {
        inherit (lib.elemAt (layoutOf partnered).disks 3)
          format
          open
          recovery
          writeMostly
          ;
      };
    };
    expected = {
      table = "--align-end --new=1:0:+4096M --typecode=1:EF00 --change-name=1:esp-1 --new=2:0:+1536M --typecode=2:8300 --change-name=2:system-1 --new=3:0:-2600M --typecode=3:8300 --change-name=3:data-1 --new=4:0:-0 --typecode=4:8300 --change-name=4:partner-1";
      format = [
        "udevadm settle --timeout=120"
        "mkfs.vfat -F 32 /dev/disk/by-id/ata-b-part1"
        "integritysetup format --batch-mode --sector-size 4096 /dev/disk/by-id/ata-b-part4"
        "integritysetup open /dev/disk/by-id/ata-b-part4 integrity-fast-1"
        "integritysetup format --batch-mode --sector-size 4096 /dev/disk/by-id/ata-b-part2"
        "integritysetup open /dev/disk/by-id/ata-b-part2 integrity-system-1"
        "cryptsetup luksFormat --batch-mode --sector-size 4096 --luks2-metadata-size 64k --key-file /persist/keys/large.key /dev/disk/by-id/ata-b-part3"
        "cryptsetup open --persistent --key-file /persist/keys/large.key /dev/disk/by-id/ata-b-part3 large-1"
      ];
      open = {
        integrity-fast-1 = "integritysetup open /dev/disk/by-id/ata-b-part4 integrity-fast-1";
        integrity-system-1 = "integritysetup open /dev/disk/by-id/ata-b-part2 integrity-system-1";
        large-1 = "cryptsetup open --persistent --key-file /persist/keys/large.key /dev/disk/by-id/ata-b-part3 large-1";
      };
      recovery = "cryptsetup luksAddKey --batch-mode --key-file /persist/keys/large.key /dev/disk/by-id/ata-b-part3 -";
      writeMostly = true;
      spare = {
        format = [
          "udevadm settle --timeout=120"
          "mkfs.vfat -F 32 /dev/disk/by-id/ata-d-part1"
          "integritysetup format --batch-mode --sector-size 4096 /dev/disk/by-id/ata-d-part2"
          "integritysetup open /dev/disk/by-id/ata-d-part2 integrity-system-3"
        ];
        open.integrity-system-3 = "integritysetup open /dev/disk/by-id/ata-d-part2 integrity-system-3";
        recovery = null;
        writeMostly = true;
      };
    };
  };

  testGivesTheProgramTheStepsOfADiskOfABtrfs = {
    expr =
      let
        host = serverWith {
          disks = [
            (nvme "a")
            (nvme "b")
            (hdd "large" "c" // { type = "ssd"; })
            (hdd "large" "d")
            (nvme "e")
          ];
        };
        layouts = map layoutOf [
          (machine { inherit host; })
          (machine {
            inherit host;
            cpus = [ { features = [ ]; } ];
          })
        ];
      in
      {
        encryption = map (
          layout:
          map (place: lib.drop 4 (lib.elemAt layout.disks place).format) [
            2
            4
          ]
        ) layouts;
        recovery = map (disk: disk.recovery) (lib.head layouts).disks;
        metadata = lib.mapAttrs (_: set: set.metadata or null) (lib.head layouts).sets;
      };
    expected = {
      encryption = [
        [
          [
            "cryptsetup luksFormat --batch-mode --sector-size 4096 --luks2-metadata-size 64k --key-file /persist/keys/large.key /dev/disk/by-id/ata-c-part3"
            "cryptsetup open --persistent --allow-discards --perf-no_read_workqueue --perf-no_write_workqueue --key-file /persist/keys/large.key /dev/disk/by-id/ata-c-part3 large-2"
          ]
          [
            "cryptsetup luksFormat --batch-mode --sector-size 4096 --luks2-metadata-size 64k --key-file /persist/keys/fast.key /dev/disk/by-id/nvme-e-part3"
            "cryptsetup open --persistent --allow-discards --key-file /persist/keys/fast.key /dev/disk/by-id/nvme-e-part3 fast-4"
          ]
        ]
        [
          [
            "cryptsetup luksFormat --batch-mode --cipher xchacha12,aes-adiantum-plain64 --sector-size 4096 --luks2-metadata-size 64k --key-file /persist/keys/large.key /dev/disk/by-id/ata-c-part3"
            "cryptsetup open --persistent --allow-discards --key-file /persist/keys/large.key /dev/disk/by-id/ata-c-part3 large-2"
          ]
          [
            "cryptsetup luksFormat --batch-mode --cipher xchacha12,aes-adiantum-plain64 --sector-size 4096 --luks2-metadata-size 64k --key-file /persist/keys/fast.key /dev/disk/by-id/nvme-e-part3"
            "cryptsetup open --persistent --allow-discards --key-file /persist/keys/fast.key /dev/disk/by-id/nvme-e-part3 fast-4"
          ]
        ]
      ];
      recovery = [
        "cryptsetup luksAddKey --batch-mode --key-file /persist/keys/fast.key /dev/disk/by-id/nvme-a-part3 -"
        "cryptsetup luksAddKey --batch-mode --key-file /persist/keys/fast.key /dev/disk/by-id/nvme-b-part3 -"
        "cryptsetup luksAddKey --batch-mode --key-file /persist/keys/large.key /dev/disk/by-id/ata-c-part3 -"
        "cryptsetup luksAddKey --batch-mode --key-file /persist/keys/large.key /dev/disk/by-id/ata-d-part3 -"
        "cryptsetup luksAddKey --batch-mode --key-file /persist/keys/fast.key /dev/disk/by-id/nvme-e-part3 -"
      ];
      metadata = {
        fast = "raid1c3";
        large = "raid1";
        system = null;
      };
    };
  };

  testWritesTheLayoutOfAPartner = {
    expr =
      let
        layout = layoutOf partnered;
      in
      {
        inherit (layout) mounts partner partnerSize;
        sets = namesOf layout.sets;
        disks = map (disk: disk.set) layout.disks;
        partitions = map (disk: disk.partitions.partner or null) layout.disks;
      };
    expected = {
      mounts = {
        fast = "/persist/fast";
        large = "/persist/large";
      };
      partner = "/dev/disk/by-id/ata-b";
      partnerSize = 2600;
      sets = {
        fast = {
          check = {
            unit = "monad-disks-md-check@md_fast.service";
            result = "/var/lib/monad-disks/md_fast.json";
          };
          scrub = {
            unit = "btrfs-scrub@persist-fast.service";
            result = "/var/lib/monad-disks/fast.json";
          };
          read = {
            unit = "monad-disks-read.service";
            result = "/var/lib/monad-disks/md_fast-read.json";
            key = "/persist/keys/fast.key";
          };
          array = "md_fast";
          members = [
            "integrity-fast-0"
            "integrity-fast-1"
          ];
          return = "monad-disks-return.service";
          roll = "/var/lib/monad-disks/md_fast-roll";
        };
        large = {
          scrub = {
            unit = "btrfs-scrub@persist-large.service";
            result = "/var/lib/monad-disks/large.json";
          };
          metadata = "raid1";
          members = [
            "large-1"
            "large-2"
          ];
        };
        system = {
          check = {
            unit = "monad-disks-md-check@md_system.service";
            result = "/var/lib/monad-disks/md_system.json";
          };
          scrub = {
            unit = "btrfs-scrub@-.service";
            result = "/var/lib/monad-disks/system.json";
          };
          read = {
            unit = "monad-disks-read.service";
            result = "/var/lib/monad-disks/md_system-read.json";
          };
          array = "md_system";
          members = [
            "integrity-system-0"
            "integrity-system-1"
          ];
          spares = [
            "integrity-system-2"
            "integrity-system-3"
          ];
          return = "monad-disks-return.service";
          roll = "/var/lib/monad-disks/md_system-roll";
        };
      };
      disks = [
        "fast"
        "large"
        "large"
        "none"
      ];
      partitions = [
        null
        "/dev/disk/by-id/ata-b-part4"
        null
        null
      ];
    };
  };

  testCopiesTheSystemAndTheFastDataOnEveryFastDisk = {
    expr =
      let
        three = server {
          disks = map nvme [
            "a"
            "b"
            "c"
          ];
          fastStack = "md";
        };
      in
      {
        sets =
          lib.mapAttrs (_: set: map (held: held.name) set.members)
            (layoutOf three).sets;
        made = lib.mapAttrsToList (
          _: disk:
          map (part: disk.content.partitions.${part}.content.name) [
            "system"
            "data"
          ]
        ) three.config.disko.devices.disk;
        opened =
          lib.length (
            lib.splitString "\n"
              three.config.boot.initrd.systemd.contents."/etc/integritytab".text
          )
          - 1;
      };
    expected = {
      sets = {
        fast = [
          "integrity-fast-0"
          "integrity-fast-1"
          "integrity-fast-2"
        ];
        system = [
          "integrity-system-0"
          "integrity-system-1"
          "integrity-system-2"
        ];
      };
      made = lib.replicate 3 [
        "system"
        "fast"
      ];
      opened = 6;
    };
  };

  testFormatsADiskThatJoinsAsTheInstallerDoes = {
    expr =
      let
        commands = [
          "sgdisk --align-end "
          "mkfs.vfat "
          "integritysetup format "
          "cryptsetup -q luksFormat "
          "cryptsetup luksFormat "
          "cryptsetup open "
        ];

        options =
          text:
          lib.unique (
            lib.filter (lib.hasPrefix "--") (
              lib.concatMap (lib.splitString " ") (
                lib.filter (
                  line:
                  lib.any (command: lib.hasInfix command line) commands
                  && !lib.hasInfix "--test-passphrase" line
                ) (lib.splitString "\n" (lib.replaceStrings [ "\\\n" "\"" ] [ " " "" ] text))
              )
            )
          );

        differ =
          built: n: joined:
          let
            installer =
              options
                built.config.disko.devices.disk."disk-${toString n}"._create;
            join = options (
              lib.concatLines ([ "sgdisk ${joined.table}" ] ++ joined.format)
            );
          in
          {
            installer = lib.unique (
              map (option: lib.head (lib.splitString "=" option)) (
                lib.subtractLists join installer
              )
            );
            join = lib.subtractLists installer join;
          };
      in
      lib.unique (
        lib.concatMap (built: lib.imap0 (differ built) (layoutOf built).disks) [
          tiered
          (server {
            disks = [
              (nvme "a")
              (nvme "b")
              (hdd "large" "c" // { type = "ssd"; })
              (hdd "large" "d")
            ];
          })
        ]
      );
    expected = [
      {
        installer = [
          "--partition-guid"
          "--attributes"
          "--progress-json"
          "--progress-frequency"
          "--raw-output"
          "--unbuffered"
        ];
        join = [ ];
      }
    ];
  };

  testNamesInTheLayoutTheUnitThatUnlocksEachDisk = {
    expr = lib.mapAttrs (
      _: set: map (member: member.unlock or null) set.members
    ) (layoutOf tiered).sets;
    expected = {
      fast = [
        "unlock-fast-0.service"
        "unlock-fast-1.service"
      ];
      large = [
        "unlock-large-2.service"
        "unlock-large-3.service"
        "unlock-large-4.service"
      ];
      system = [
        null
        null
      ];
    };
  };
}
