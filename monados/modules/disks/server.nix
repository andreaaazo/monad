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
  inherit (config.monad.disks) server startPartitions;

  mounts = config.monad.disks.data;

  persist = config.monad.persistence.root;

  inherit (config.monad.nix) repository;

  inherit (import ./report.nix { inherit config lib; }) aes;

  inherit
    (import ./shared.nix {
      inherit lib aes;
      reader = config.monad.disks.readable;
    })
    bootSize
    esp
    hardened
    btrfs
    luks
    readable
    root
    subvolumes
    ;

  system = import ./system.nix { inherit persist repository; };

  keys = import ./keys.nix { inherit persist; };

  integritysetup = lib.getExe' pkgs.cryptsetup "integritysetup";

  installKey = set: "/tmp/${set}.key";

  recovery = "/tmp/recovery";

  stick = "/dev/disk/by-partuuid/${server.stick}";

  stickSize = 4096;

  numbers = {
    esp = 1;
    system = 2;
    data = 3;
    partner = 4;
  };

  startPartition = disk: lib.elemAt startPartitions (lib.toInt disk.n);

  program = pkgs.callPackage ./program { };

  answers = pkgs.callPackage ./answers.nix { };

  results = "monad-disks";

  check = "monad-disks-md-check@";

  returning = "monad-disks-return";

  reading = "monad-disks-read";

  md = server.fastStack == "md";

  mirrors = lib.optionals (!server.alone) (
    [ "md_system" ] ++ lib.optional md "md_fast"
  );

  disks = lib.imap0 (index: disk: disk // { n = toString index; }) server.disks;

  inSet = set: lib.filter (disk: disk.set == set) disks;

  fast = inSet "fast";

  large = inSet "large";

  isPartner = disk: disk.device == server.partner;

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

  kind = lib.findFirst (disk: !slower disk) null active;

  slowest = legs: lib.findFirst (disk: disk.type == "hdd") (lib.head legs) legs;

  diskName = disk: "disk-${disk.n}";

  carrier = set: lib.last (lib.sort (a: b: diskName a < diskName b) (inSet set));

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

  formatting = held: "format --batch-mode --sector-size 4096 ${held}";

  progress = ''"\(.device): \(100 * (.device_bytes | tonumber) / (.device_size | tonumber) | floor)% written, \((.eta_ms | tonumber) / 60000 | ceil) minutes left"'';

  open = set: disk: ''
    ${integritysetup} ${opening set disk}
  '';

  opened = set: disk: "/dev/mapper/${integrity set disk}";

  every = set: lib.concatMapStringsSep " " (opened set) members.${set};

  reopen = set: disk: ''
    [ -e ${opened set disk} ] || ${open set disk}
  '';

  format =
    set: disk:
    let
      held = partition (part set disk) disk;
    in
    ''
      ${readable held}
      signature=$(head -c 7 ${held})
      if [ "$signature" = integrt ]; then
        ${reopen set disk}
        mdadm --examine ${opened set disk} > /dev/null || {
          echo "${held}: a format cut halfway, or blocks that do not read, so it was not formatted. If it may hold data, check its cable and its port, then try again. To give up all that every disk holds, destroy the layout and format it again." >&2
          exit 1
        }
      else
        ${integritysetup} ${formatting held} --progress-json --progress-frequency 30 > >(${lib.getExe pkgs.jq} --raw-output --unbuffered '${progress}')
        ${open set disk}
      fi
    '';

  member = set: disk: {
    type = "mdraid";
    name = set;
    device = opened set disk;
    preCreateHook = format set disk;
  };

  joins =
    disk:
    lib.optional (disk.set != "fast") "system"
    ++ lib.optional (isPartner disk) "fast";

  avoid = set: disk: ''
    member=/sys/class/block/$(basename "$(realpath /dev/md/${set})")/md/dev-$(basename "$(realpath ${opened set disk})")
    ${lib.optionalString (slower disk) ''echo writemostly > "$member/state"''}
  '';

  spare = set: disk: ''
    ${readable (opened set disk)}
    mdadm --examine ${opened set disk} > /dev/null 2>&1 || mdadm /dev/md/${set} --add-spare ${opened set disk}
    ${avoid set disk}
  '';

  mirror = set: disk: ''
    ${spare set disk}
    mdadm --grow /dev/md/${set} --raid-devices=2
    timeout 30 sh -c 'until [ "$(cat "$1")" != none ]; do sleep 0.1; done' sh "$member/slot"
  '';

  array = set: content: {
    type = "mdadm";
    level = 1;
    extraArgs = [
      "--assume-clean"
      "--bitmap=internal"
    ];
    preCreateHook = ''
      if [ ! -e /dev/md/${set} ]; then
        ${readable (every set)}
        if { ${
          lib.concatMapStringsSep " || " (
            disk: "mdadm --examine ${opened set disk}"
          ) members.${set}
        }; } > /dev/null 2>&1; then
          mdadm --assemble /dev/md/${set} ${every set}
        fi
      fi
    '';
    postCreateHook =
      lib.concatMapStrings (mirror set) partners
      + lib.optionalString (set == "system") (lib.concatMapStrings (spare set) spares)
      + lib.concatMapStrings (avoid set) (lib.filter slower fast);
    preMountHook = lib.concatMapStrings (reopen set) members.${set};
    inherit content;
  };

  recoverable = ''
    [ -e ${recovery} ] || [ -n "''${MONAD_RECOVERY_KEPT+x}" ] || (set +x && umask 077 && head -c 4096 /dev/urandom | tr -dc cbdefghijklnrtuv | head -c 64 | fold -w 8 | paste -s -d - | tr -d '\n' > ${recovery}.new && mv ${recovery}.new ${recovery})
    grep -Eqx '([cbdefghijklnrtuv]{8}-){7}[cbdefghijklnrtuv]{8}' ${recovery}
  '';

  keyed =
    {
      name,
      set,
      disk,
      content,
    }:
    let
      base = luks {
        inherit name disk content;
        battery = false;
        prepare = ''
          [ -e ${installKey set} ] || (umask 077 && dd if=/dev/urandom of=${installKey set} bs=64 count=1 status=none)
          ${recoverable}
        '';
      };
    in
    base
    // {
      settings = base.settings // {
        keyFile = installKey set;
      };
      initrdUnlock = false;
      enrollRecovery = false;
      additionalKeyFiles = [ recovery ];
    };

  systemdWaits = 90;

  slowestOpening = 15;

  everyOpening =
    slowestOpening * (lib.count onBtrfs disks + (if md then 1 else 0));

  filesystem = set: extraArgs: {
    type = "btrfs";
    extraArgs = [
      "--csum"
      "xxhash"
      "-L"
      set
    ]
    ++ extraArgs;
    postMountHook = ''
      [ ! -e ${installKey set} ] || install -D -m 0400 ${installKey set} ${config.disko.rootMountPoint}${keys.${set}}
    '';
    subvolumes."@${set}" = {
      mountpoint = mounts.${set};
      mountOptions =
        btrfs (if set == "fast" then kind else slowest (inSet set)) false
        ++ hardened
        ++ [ "nofail" ]
        ++ (
          if set == "fast" && md then
            [
              "x-systemd.device-timeout=${toString (lib.max 180 everyOpening)}"
              "x-systemd.requires=systemd-cryptsetup@fast.service"
            ]
          else
            lib.optional (
              everyOpening > systemdWaits
            ) "x-systemd.device-timeout=${toString everyOpening}"
            ++ map (disk: "x-systemd.after=unlock-${leg disk}.service") (inSet set)
        );
    };
  };

  systemLuks =
    let
      base = luks {
        name = "system";
        disk = kind;
        battery = false;
        prepare = recoverable;
        content = root // {
          subvolumes = subvolumes kind system;
        };
      };
    in
    base
    // {
      settings = base.settings // {
        keyFile = stick;
        keyFileSize = stickSize;
        keyFileTimeout = 10;
        crypttabExtraOpts = [
          "tries=0"
          "x-systemd.device-timeout=150"
        ];
      };
      enrollRecovery = false;
      additionalKeyFiles = [ recovery ];
      postCreateHook = ''
        if [ -z "''${MONAD_RECOVERY_KEPT+x}" ]; then
          (set +x && echo "Recovery passphrase of every disk of this server, kept apart from the stick: $(cat ${recovery})")
          [ -n "''${IN_DISKO_TEST+x}" ] || read -r -p "Press Enter once the recovery passphrase is kept safe."
        fi
      '';
    };

  leg = disk: "${disk.set}-${disk.n}";

  onBtrfs = disk: disk.set == "large" || (disk.set == "fast" && !md);

  metadata = set: if lib.length (inSet set) > 2 then "raid1c3" else "raid1";

  unlock =
    disk:
    let
      name = leg disk;
      member = partition "data" disk;
      device = "${utils.escapeSystemdPath member}.device";
      mapped = utils.escapeSystemdPath "/dev/mapper/${name}";
      blockdev = "blockdev@${mapped}.target";
      cryptsetup = "${config.systemd.package}/lib/systemd/systemd-cryptsetup";
    in
    lib.nameValuePair "unlock-${name}" {
      description = "Unlock ${name}, and keep it when its disk dies";
      requires = [ device ];
      wants = [ blockdev ];
      after = [
        device
        "cryptsetup-pre.target"
        "systemd-udevd-kernel.socket"
        "systemd-udevd.service"
      ];
      before = [
        blockdev
        "umount.target"
      ];
      conflicts = [ "umount.target" ];
      wantedBy = [
        "cryptsetup.target"
        "${mapped}.device"
      ];
      restartIfChanged = false;
      unitConfig = {
        DefaultDependencies = false;
        IgnoreOnIsolate = true;
        RequiresMountsFor = keys.${disk.set};
      };
      serviceConfig = {
        Type = "oneshot";
        RemainAfterExit = true;
        TimeoutSec = "infinity";
        KeyringMode = "shared";
        OOMScoreAdjust = 500;
        ExecStart = "${cryptsetup} attach ${name} ${member} ${keys.${disk.set}} luks,password-cache=yes";
        ExecStop = "${cryptsetup} detach ${name}";
      };
    };

  dataContent =
    disk:
    if disk.set == "none" then
      null
    else if !onBtrfs disk then
      member "fast" disk
    else
      let
        legs = inSet disk.set;
      in
      keyed {
        name = leg disk;
        inherit (disk) set;
        inherit disk;
        content =
          if disk == carrier disk.set then
            filesystem disk.set (
              [
                "-d"
                "raid1"
                "-m"
                (metadata disk.set)
              ]
              ++ map (other: "/dev/mapper/${leg other}") (lib.tail legs)
            )
            // {
              device = "/dev/mapper/${leg (lib.head legs)}";
              preCreateHook = readable (
                lib.concatMapStringsSep " " (other: "/dev/mapper/${leg other}") legs
              );
            }
          else
            null;
      };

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

  encryption =
    disk:
    let
      inherit ((formatted disk).data) content;
      inherit (content) settings;
    in
    [
      "cryptsetup luksFormat --batch-mode ${toString content.extraFormatArgs} ${unlocked disk}"
      (toString (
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
      ))
    ];

  confined = {
    Type = "oneshot";
    StateDirectory = results;
    CapabilityBoundingSet = [ "CAP_SYS_ADMIN" ];
    LockPersonality = true;
    MemoryDenyWriteExecute = true;
    NoNewPrivileges = true;
    PrivateNetwork = true;
    PrivateTmp = true;
    ProtectClock = true;
    ProtectControlGroups = true;
    ProtectHome = true;
    ProtectHostname = true;
    ProtectKernelLogs = true;
    ProtectKernelModules = true;
    ProtectSystem = "strict";
    RestrictNamespaces = true;
    RestrictRealtime = true;
    RestrictSUIDSGID = true;
    SystemCallArchitectures = "native";
    SystemCallFilter = [ "@system-service" ];
  };

  adding = confined // {
    KillMode = "process";
    TimeoutStopSec = 10;
    DeviceAllow = [
      "block-device-mapper rw"
      "block-md rw"
    ];
    DevicePolicy = "closed";
    ReadWritePaths = [
      "-/run/mdadm"
      "-/run/monad-disks-ran"
    ];
    RestrictAddressFamilies = "AF_UNIX";
  };

  reads =
    adding
    // {
      RuntimeDirectory = reading;
    }
    // lib.optionalAttrs md {
      DeviceAllow = adding.DeviceAllow ++ [
        "/dev/loop-control rw"
        "/dev/mapper/control rw"
        "block-loop rw"
      ];
      SystemCallFilter = adding.SystemCallFilter ++ [ "@mount" ];
    };

  steps =
    disk:
    [
      "udevadm settle --timeout=120"
      "mkfs.vfat ${toString (formatted disk).esp.content.extraArgs} ${partition "esp" disk}"
    ]
    ++ lib.concatMap (set: [
      "integritysetup ${formatting (partition (part set disk) disk)}"
      "integritysetup ${opening set disk}"
    ]) (setsOf disk)
    ++ lib.optionals (onBtrfs disk) (encryption disk);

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
    inherit mounts;
    apart = "/var/lib/${results}/apart";
    notes = config.monad.disks.startNotes;
  }
  // lib.optionalAttrs (md && !server.alone) {
    look = "/var/lib/${results}/look.json";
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
      check = {
        unit = "${check}${array}.service";
        result = "/var/lib/${results}/${array}.json";
      };
    }
    // lib.optionalAttrs (lib.elem array mirrors) {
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
        assertions = [
          {
            assertion =
              server.alone
              || lib.all (swap: lib.hasPrefix "/dev/" swap.device) config.swapDevices;
            message = "monad.disks.server has two disks or more, and swaps to a file: the read before an old disk comes back skips the blocks around it.";
          }
        ];

        monad.persistence.directories = [
          "/var/lib/btrfs"
          "/var/lib/${results}"
        ];

        services.btrfs.autoScrub = {
          enable = true;
          fileSystems = [ "/" ] ++ lib.attrValues mounts;
        };

        disko.devices = {
          disk = lib.listToAttrs (
            map (
              disk:
              lib.nameValuePair (diskName disk) {
                type = "disk";
                inherit (disk) device;
                preCreateHook = readable (
                  lib.concatMapStringsSep " " (other: other.device) disks
                );
                postCreateHook = lib.concatMapStrings (set: format set disk) (joins disk);
                content = {
                  type = "gpt";
                  partitions = {
                    esp = {
                      label = "esp-${disk.n}";
                      priority = numbers.esp;
                      device = partition "esp" disk;
                      size = "${toString bootSize}M";
                      type = "EF00";
                      content = esp (startPartition disk) [ "nofail" ];
                    };
                    system = {
                      label = "system-${disk.n}";
                      priority = numbers.system;
                      device = partition "system" disk;
                      size = "${toString server.systemSize}M";
                      content = if disk.set == "fast" then member "system" disk else null;
                    };
                    data = {
                      label = "data-${disk.n}";
                      priority = numbers.data;
                      device = partition "data" disk;
                      end =
                        if isPartner disk then
                          "-${toString server.partnerSize}M"
                        else if fast == [ disk ] then
                          "-64M"
                        else
                          "-0";
                      content = dataContent disk;
                    };
                  }
                  // lib.optionalAttrs (isPartner disk) {
                    partner = {
                      label = "partner-${disk.n}";
                      priority = numbers.partner;
                      device = partition "partner" disk;
                      size = "100%";
                    };
                  };
                };
              }
            ) disks
          );

          mdadm = {
            system = array "system" systemLuks;
          }
          // lib.optionalAttrs md {
            fast = array "fast" (keyed {
              name = "fast";
              set = "fast";
              disk = kind;
              content = filesystem "fast" [ ];
            });
          };
        };

        boot = {
          kernelParams = [ "module.async_probe=1" ];

          swraid.mdadmConf = ''
            AUTO -all
            CREATE names=yes
            PROGRAM ${lib.getExe' pkgs.util-linux "logger"}
          '';

          initrd = {
            availableKernelModules = [
              "dm_integrity"
              "usb_storage"
              "uas"
            ]
            ++ import ./cards.nix;

            systemd = {
              additionalUpstreamUnits = [
                "integritysetup-pre.target"
                "integritysetup.target"
              ];

              storePaths = [
                "${config.boot.initrd.systemd.package}/lib/systemd/systemd-integritysetup"
                "${config.boot.initrd.systemd.package}/lib/systemd/system-generators/systemd-integritysetup-generator"
              ];

              contents."/etc/integritytab".text = lib.concatMapStrings (
                set:
                lib.concatMapStrings (disk: ''
                  ${integrity set disk} ${partition (part set disk) disk} - nofail${lib.optionalString (discards disk) ",allow-discards"}
                '') members.${set}
              ) ([ "system" ] ++ lib.optional md "fast");

              extraBin = {
                blockdev = lib.getExe' pkgs.util-linux "blockdev";
                monad-arrays = lib.getExe' program "monad-arrays";
                monad-disk-answers = lib.getExe answers;
              };

              services = {
                systemd-udevd.serviceConfig.TimeoutStopSec = 5;

                monad-arrays = {
                  description = "Start each array from the disks that ran together";
                  wantedBy = [ "initrd.target" ];
                  before = [ "initrd.target" ];
                  unitConfig.DefaultDependencies = false;
                  enableStrictShellChecks = true;
                  serviceConfig = {
                    Type = "oneshot";
                    RemainAfterExit = true;
                    KillMode = "process";
                    RuntimeDirectory = "monad-arrays";
                    TimeoutStartSec = 120;
                  };
                  script = import ./arrays.nix {
                    inherit lib;
                    chosen = config.monad.disks.startChoice;
                    disks = map (disk: {
                      inherit (disk) device;
                      legs = map (set: opened set disk) (setsOf disk);
                    }) disks;
                    fast = map (opened "fast") (members.fast or [ ]);
                    system = map (opened "system") members.system;
                  };
                };
              };
            };
          };
        };

        systemd = {
          services =
            lib.listToAttrs (map unlock (lib.optionals (!md) fast ++ large))
            // {
              "btrfs-scrub@" = {
                after = [ "${reading}.service" ];
                restartIfChanged = false;
                serviceConfig = {
                  ExecStop = lib.mkForce "${lib.getExe (pkgs.callPackage ./cancel.nix { })} %f";
                  ExecStopPost = "${lib.getExe' program "monad-disks"} record-scrub %f \${EXIT_STATUS}";
                  StateDirectory = [ results ];
                };
              };
              ${check} = {
                description = "Read both copies of each block of %i";
                restartIfChanged = false;
                serviceConfig = confined // {
                  ExecStart = "${lib.getExe' program "monad-disks"} check-array %i";
                  KillMode = "mixed";
                  PrivateDevices = true;
                  RestrictAddressFamilies = "none";
                };
              };
            }
            // lib.optionalAttrs (!server.alone) {
              ${returning} = {
                description = "Add again the disks that the start left out of their arrays";
                wantedBy = [ "multi-user.target" ];
                before = [
                  "systemd-user-sessions.service"
                ]
                ++ lib.optional md "systemd-cryptsetup@fast.service";
                restartIfChanged = false;
                serviceConfig = adding // {
                  ExecStart = "${lib.getExe' program "monad-disks"} return-disks";
                  RemainAfterExit = true;
                  TimeoutStartSec = 50;
                  RuntimeDirectory = returning;
                  RuntimeDirectoryPreserve = true;
                };
              };
              ${reading} = {
                description = "Read what the disks in use hold before an old disk comes back";
                wants = lib.optional md "modprobe@loop.service";
                after = [ "${returning}.service" ] ++ lib.optional md "modprobe@loop.service";
                restartIfChanged = false;
                serviceConfig = reads // {
                  ExecStart = "${lib.getExe' program "monad-disks"} read-disks";
                };
              };
            }
            // lib.optionalAttrs md {
              "systemd-cryptsetup@fast" = {
                overrideStrategy = "asDropin";
                restartIfChanged = false;
                preStart = ''
                  slots=(/sys/block/md_fast/md/rd*)
                  read -r expected < /sys/block/md_fast/md/raid_disks
                  if ((''${#slots[@]} != expected)); then
                    echo "md_fast holds ''${#slots[@]} of its $expected disks: its data stay closed until the one that is out is back or replaced. monad-disks status names it. Then sudo systemctl start ${mounts.fast} default.target opens them." >&2
                    exit 1
                  fi
                '';
              };
            };
          timers.${check} = {
            description = "Read both copies of each block of %i each month";
            timerConfig = {
              OnCalendar = "monthly";
              AccuracySec = "1d";
              Persistent = true;
            };
          };
          targets.timers.wants = map (array: "${check}${array}.timer") mirrors;
        };

        services.udev.extraRules = ''
          SUBSYSTEM=="block", ENV{DM_NAME}=="fast-*|large-*", ENV{ID_FS_USAGE}=="", IMPORT{db}="ID_FS_USAGE"
        '';

        environment.systemPackages = [ program ];

        system.preSwitchChecks.monad-disks = "${lib.getExe' program "monad-disks"} lets-update";

        environment.etc = {
          "monad-disks/layout.json".text = builtins.toJSON layout;
        }
        // lib.optionalAttrs md {
          crypttab.text = ''
            fast /dev/md/fast ${keys.fast} nofail,password-cache=yes
          '';
        };
      };
}
