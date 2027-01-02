# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  cloudHost,
  evaluate,
  example,
  keyed,
  laptop,
  lib,
  machine,
  onEachRole,
  serverHost,
  workstation,
  ...
}:
let
  roles = role: example // { inherit role; };

  settings = (serverHost { }).role.server;

  built =
    changes:
    (machine (
      {
        host = serverHost { };
        person = keyed;
      }
      // changes
    )).config;

  key = builtins.toFile "key.pub" "age1pq1server\n";

  server = built { settings.monad.host.recipient = lib.mkForce key; };

  cloud = built {
    host = cloudHost { };
    virtualisation = "kvm";
  };

  slicesOf =
    config:
    lib.attrNames (lib.filterAttrs (_: slice: slice.enable or false) config.monad);

  disk = set: type: name: {
    device = "/dev/disk/by-id/${name}";
    inherit set type;
  };

  layouts = [
    {
      disks = [ (disk "fast" "ssd" "a") ];
      fastStack = "md";
    }
    { }
    {
      disks = [
        (disk "fast" "nvme" "a")
        (disk "none" "hdd" "b")
      ];
      fastStack = "md";
      partner = {
        device = "/dev/disk/by-id/b";
        size = 2048;
      };
    }
    {
      disks = [
        (disk "fast" "nvme" "a")
        (disk "fast" "nvme" "b")
        (disk "none" "ssd" "c")
      ]
      ++ lib.genList (number: disk "large" "hdd" "large-${toString number}") 9;
    }
  ];

  named = names: lib.genAttrs names (_: true);

  seen = config: {
    etc = lib.mapAttrs (_: file: toString file.source) (
      lib.filterAttrs (_: file: file.enable) config.environment.etc
    );
    programs = lib.listToAttrs (
      map (
        program: lib.nameValuePair (lib.getName program) (toString program)
      ) config.environment.systemPackages
    );
    start = lib.mapAttrs (_: unit: unit.text) config.boot.initrd.systemd.units;
    startModules = named (
      config.boot.initrd.availableKernelModules ++ config.boot.initrd.kernelModules
    );
    startParameters = named config.boot.kernelParams;
    units = lib.mapAttrs (_: unit: unit.text) config.systemd.units;
  };

  base = seen (built { });

  others =
    config:
    let
      now = seen config;
    in
    lib.mapAttrs (
      kind: before:
      lib.filter (name: before.${name} or null != now.${kind}.${name} or null) (
        lib.attrNames (before // now.${kind})
      )
    ) base;

  onAnyDisks = map (
    disks:
    let
      config = built { host = serverHost { disks = settings.disks // disks; }; };

      read = {
        differs = others config;
        made = config.system.build.toplevel.type;
        starts = lib.length config.monad.boot.server.partitions;
      };
    in
    lib.deepSeq read read
  ) layouts;

  kinds = [
    "path"
    "service"
    "socket"
    "timer"
  ];

  starts =
    { targets, units, ... }:
    lib.filter (name: lib.any (kind: lib.hasSuffix ".${kind}" name) kinds) (
      lib.attrNames (
        lib.filterAttrs (
          name: unit:
          unit.enable
          && (
            !lib.hasSuffix ".service" name
            || unit.wantedBy ++ unit.requiredBy ++ unit.upheldBy != [ ]
          )
        ) units
      )
      ++ lib.concatMap (target: target.wants ++ target.requires) (
        lib.attrValues targets
      )
    );

  startsAtHome =
    home:
    lib.concatMap (
      kind:
      map (name: "${name}.${kind}") (
        lib.attrNames (
          lib.filterAttrs (_: unit: unit ? Install) home.systemd.user."${kind}s"
        )
      )
    ) kinds;

  sorted = names: lib.naturalSort (lib.unique names);

  paths = map (kept: kept.dirPath or kept.filePath);

  acts = config: {
    homes = lib.mapAttrs (
      _: user: sorted user.directories
    ) config.monad.persistence.users;
    kept = lib.mapAttrs (_: kept: {
      directories = sorted (paths kept.directories);
      files = paths kept.files;
      users = lib.attrNames kept.users;
    }) config.environment.persistence;
    lost =
      let
        kept = lib.concatMap (kept: paths kept.directories) (
          lib.attrValues config.environment.persistence
        );
      in
      lib.filter
        (state: !lib.any (path: lib.hasPrefix "${path}/" "/var/lib/${state}/") kept)
        (
          lib.concatMap (
            service:
            lib.concatMap (lib.splitString " ") (
              lib.toList (service.serviceConfig.StateDirectory or [ ])
            )
          ) (lib.attrValues config.systemd.services)
        );
    starts = {
      forThePerson = sorted (
        starts config.systemd.user
        ++ lib.concatMap startsAtHome (
          lib.attrValues (config.home-manager.users or { })
        )
      );
      forTheSystem = sorted (starts config.systemd);
    };
  };

  withDevices = {
    person = keyed;
    settings.monad.folder.signers = lib.attrValues keyed.sshKeys;
  };

  whole =
    lib.mapAttrs
      (
        _: changes:
        let
          read = acts (machine changes).config;
        in
        lib.deepSeq read read
      )
      {
        cloud = withDevices // {
          host = cloudHost { };
          virtualisation = "kvm";
        };
        server = withDevices // {
          host = serverHost { };
          virtualisation = "none";
        };
        workstation = {
          hardware = laptop;
          host = workstation {
            battery = true;
            disks.bulk = {
              device = "/dev/disk/by-id/ata-example";
              holds = [ "data" ];
              type = "hdd";
            };
            hibernation = true;
          };
          settings.monad.folder.others = true;
          virtualisation = "none";
        };
      };

  processors =
    vendor: count: features:
    lib.genList (_: {
      inherit features;
      vendor_name = vendor;
    }) count;

  gibibytes = lib.mul 1073741824;

  guestOf = virtualisation: {
    inherit virtualisation;
    cpus = processors "AuthenticAMD" 4 [ "aes" ];
    hardware = { inherit (laptop) monitor; };
  };

  withoutNumber = lib.replaceStrings (map toString (lib.range 0 9)) (
    lib.replicate 10 ""
  );
in
{
  testRefusesTwoRoles = {
    expr = evaluate { host = roles (example.role // (serverHost { }).role); };
    expectedError.msg = "monad.host.role' is not of type";
  };

  testNamesAMissingSetting = {
    expr = evaluate {
      host = roles {
        workstation = removeAttrs example.role.workstation [ "battery" ];
      };
    };
    expectedError.msg = "monad.host.role.workstation.battery' was accessed but has no value defined";
  };

  testLetsAWorkstationAnswerAnywhere = {
    expr = (machine { }).config.monad.network.clients;
    expected = "anywhere";
  };

  testKeepsTheSshFolderOnAWorkstationAlone = {
    expr = onEachRole (
      config: lib.mapAttrs (_: user: user.private) config.monad.persistence.users
    );
    expected = {
      cloud = { };
      server = { };
      workstation.alice = [ ".ssh" ];
    };
  };

  testKeepsThesePathsOnEachRole = {
    expr = lib.mapAttrs (_: role: { inherit (role) homes kept; }) whole;
    expected =
      let
        keeps = own: {
          homes = { };
          kept."/persist" = {
            directories = lib.naturalSort (
              [
                "/var/lib/chrony"
                "/var/lib/monad-folder"
                "/var/lib/nixos"
                "/var/lib/systemd"
                "/var/log"
              ]
              ++ own
            );
            files = [ ];
            users = [ ];
          };
        };
      in
      {
        cloud = keeps [ "/var/lib/monad-boot" ];
        server = keeps [
          "/var/lib/btrfs"
          "/var/lib/monad-boot"
          "/var/lib/monad-disks"
        ];
        workstation =
          keeps [
            "/var/lib/bluetooth"
            "/var/lib/iwd"
          ]
          // {
            homes.alice = [
              ".local/state/home-manager"
              ".local/state/wireplumber"
            ];
          };
      };
  };

  testKeepsWhatEachServiceWritesButTheRadiosOfTlp = {
    expr = lib.mapAttrs (_: role: role.lost) whole;
    expected = {
      cloud = [ ];
      server = [ ];
      workstation = [ "tlp" ];
    };
  };

  testStartsTheseUnitsOnEachRole = {
    expr = lib.mapAttrs (_: role: role.starts) whole;
    expected =
      let
        joined = lib.zipAttrsWith (_: names: lib.naturalSort (lib.concatLists names));

        every = {
          forThePerson = [
            "dbus.socket"
            "nixos-activation.service"
            "systemd-tmpfiles-clean.timer"
            "systemd-tmpfiles-setup.service"
          ];
          forTheSystem = [
            "autovt@tty1.service"
            "chronyd.service"
            "fstrim.timer"
            "generate-shutdown-ramfs.service"
            "linger-users.service"
            "nftables.service"
            "nh-clean.timer"
            "nix-daemon.socket"
            "nscd.service"
            "post-boot.service"
            "reload-systemd-vconsole-setup.service"
            "sleep-actions.service"
            "suid-sgid-wrappers.service"
            "systemd-coredumpd.service"
            "systemd-journald-audit.socket"
            "systemd-modules-load.service"
            "systemd-networkd-varlink-metrics.socket"
            "systemd-networkd-wait-online.service"
            "systemd-networkd.service"
            "systemd-networkd.socket"
            "systemd-pstore.service"
            "systemd-resolved.service"
            "systemd-sysctl.service"
            "systemd-tmpfiles-resetup.service"
            "userborn.service"
          ];
        };

        servers.forTheSystem = [
          "monad-boot-align-0.service"
          "monad-boot-restarts.service"
          "nix-leftovers.service"
          "sshd-vsock.socket"
          "sshd.service"
        ];
      in
      {
        cloud = joined [
          every
          servers
        ];
        server = joined [
          every
          servers
          {
            forTheSystem = [
              "btrfs-scrub@-.timer"
              "btrfs-scrub@.timer"
              "btrfs-scrub@persist-fast.timer"
              "monad-boot-align-1.service"
              "monad-disks-md-check@.timer"
              "monad-disks-md-check@md_system.timer"
              "monad-disks-replace.service"
              "monad-disks-return.service"
              "monad-disks-try-stick.timer"
              "unlock-fast-0.service"
              "unlock-fast-1.service"
            ];
          }
        ];
        workstation = joined [
          every
          {
            forThePerson = [
              "pipewire-pulse.socket"
              "pipewire.service"
              "pipewire.socket"
              "wireplumber.service"
            ];
            forTheSystem = [
              "bind-kept-folders.service"
              "bluetooth.service"
              "home-manager-alice.service"
              "iwd.service"
              "lock-data-folders.service"
              "monad-folder-carry.path"
              "monad-folder-hear.socket"
              "monad-folder-key.socket"
              "monad-folder-news.path"
              "monad-folder-visit.path"
              "monad-folder.path"
              "monad-folder.timer"
              "nixos-sysfs@.path"
              "nixos-sysfs@sys-module-zswap-parameters-accept_threshold_percent.path"
              "nixos-sysfs@sys-module-zswap-parameters-compressor.path"
              "nixos-sysfs@sys-module-zswap-parameters-enabled.path"
              "nixos-sysfs@sys-module-zswap-parameters-max_pool_percent.path"
              "nixos-sysfs@sys-module-zswap-parameters-shrinker_enabled.path"
              "nvidia-powerd.service"
              "plymouth-halt.service"
              "plymouth-kexec.service"
              "plymouth-poweroff.service"
              "plymouth-quit-wait.service"
              "plymouth-quit.service"
              "plymouth-read-write.service"
              "plymouth-reboot.service"
              "polkit-agent-helper.socket"
              "prepare-kexec.service"
              "systemd-ask-password-plymouth.path"
              "systemd-ask-password-plymouth.service"
              "systemd-pcrextend.socket"
              "tlp-sleep.service"
              "tlp.service"
            ];
          }
        ];
      };
  };

  testTurnsTheseSlicesOnForEveryRole = {
    expr = lib.foldl' lib.intersectLists (slicesOf server) (
      lib.attrValues (onEachRole slicesOf)
    );
    expected = [
      "boot"
      "disks"
      "memory"
      "network"
      "nix"
      "persistence"
      "secrets"
      "users"
    ];
  };

  testLeavesToEachRoleOnlyWhatIsItsOwn = {
    expr = onEachRole (
      config: lib.mapAttrs (_: lib.attrNames) config.monad.host.role
    );
    expected = {
      cloud.cloud = [ "disk" ];
      server.server = [ "disks" ];
      workstation.workstation = [
        "audio"
        "battery"
        "bluetooth"
        "desktop"
        "disks"
        "hibernation"
        "keyboard"
        "wifi"
      ];
    };
  };

  testRefusesInARoleThePersonOfTheHost = {
    expr = evaluate { host = serverHost { user = "alice"; }; };
    expectedError.msg = "The option `monad.host.role.server.user' does not exist";
  };

  testMakesAWholeServerOfItsSettings = {
    expr = {
      inherit (server.monad.boot.server)
        choice
        menu
        minutes
        partitions
        wayBack
        ;
      inherit (server.monad.network) clients;
      inherit (server.monad.ssh) keys;
      inherit (server.monad.secrets) recipient;
      inherit (server.monad.users) name;
      disks = server.monad.disks.server;
      followsTheLoad =
        server.boot.kernelPackages.kernel.configfile.structuredConfig.CPU_FREQ_DEFAULT_GOV_SCHEDUTIL.tristate;
      asksTheStart = server.monad.disks.startProgram == server.monad.boot.program;
      asksTheDisks =
        server.monad.boot.server.disksProgram == server.monad.disks.program;
      notes = server.monad.disks.startNotes;
      readsOfAPerson = server.monad.nix.part.fields;
      rests = server.monad.power.server.enable;
      enabled = slicesOf server;
    };
    expected = {
      inherit (settings) disks;
      asksTheDisks = true;
      asksTheStart = true;
      choice = "/run/monad-disks-start";
      clients = "wired";
      notes = "/run/monad-boot-start/notes";
      enabled = [
        "awake"
        "boot"
        "disks"
        "firmware"
        "headless"
        "health"
        "journal"
        "memory"
        "network"
        "nix"
        "persistence"
        "secrets"
        "ssh"
        "users"
      ];
      followsTheLoad = "y";
      keys = keyed.sshKeys;
      menu = 2;
      minutes = 10;
      name = "alice";
      readsOfAPerson = [ "sshKeys" ];
      recipient = key;
      rests = true;
      partitions = [
        "/boot/esp-0"
        "/boot/esp-1"
      ];
      wayBack = "restart";
    };
  };

  testSendsToTheBenchmarksForHowMuchAServerCosts = {
    expr =
      let
        role = ((machine { }).options.monad.host.type.getSubOptions [ ]).role.type;
        inherit ((role.getSubOptions [ ]).server) description;
        found =
          pattern: map lib.head (lib.filter lib.isList (lib.split pattern description));
        pages = found "`([a-z-]+)[.]md`";
      in
      {
        measures = found "([0-9.]+ ?(%|ms|s|seconds?|MiB))[^a-z]";
        missing = lib.filter (
          page: !lib.pathExists (../docs/benchmarks + "/${page}.md")
        ) pages;
        sends = pages != [ ];
      };
    expected = {
      measures = [ ];
      missing = [ ];
      sends = true;
    };
  };

  testLetsAStartWriteItsOwnDiskAloneAndNoneInTheCloud = {
    expr =
      map
        (
          { systemd, ... }:
          map (name: systemd.services.${name}.serviceConfig.DeviceAllow) (
            lib.filter (lib.hasPrefix "monad-boot-align-") (lib.attrNames systemd.services)
          )
        )
        [
          server
          cloud
        ];
    expected = [
      [
        [
          "block-* r"
          "/dev/disk/by-id/nvme-a rw"
        ]
        [
          "block-* r"
          "/dev/disk/by-id/nvme-b rw"
        ]
      ]
      [ [ "block-* r" ] ]
    ];
  };

  testNamesToTheDisksTheUnitThatWritesEachStart = {
    expr =
      let
        typed =
          name: file:
          lib.head (
            lib.elemAt (lib.split "[[:space:]]${name}[[:space:]]+= \"([^\"]*)\"" (
              lib.readFile (../modules/disks/program/internal/sets + "/${file}.go")
            )) 1
          );
        shown = lib.match ".*--unit='([^*]*)[*]'.*" (typed "whyNot" "start");
      in
      map
        ({ monad, systemd, ... }: {
          restarts = lib.imap0 (
            number: _:
            systemd.units.${
              lib.replaceStrings [ "%d" ] [ (toString number) ] (typed "numbers" "keep")
            }.wantedBy or null
          ) monad.disks.startPartitions;
          shows = lib.length (
            lib.filter (lib.hasPrefix (lib.head shown)) (lib.attrNames systemd.services)
          );
        })
        [
          server
          cloud
        ];
    expected = [
      {
        restarts = [
          [ "boot-esp\\x2d0.mount" ]
          [ "boot-esp\\x2d1.mount" ]
        ];
        shows = 2;
      }
      {
        restarts = [ [ "boot.mount" ] ];
        shows = 1;
      }
    ];
  };

  testMakesAWholeCloudServerOfItsSettings = {
    expr = {
      inherit (cloud.monad.boot.server)
        choice
        disksProgram
        menu
        minutes
        partitions
        ;
      inherit (cloud.monad.disks) virtual;
      inherit (cloud.monad.network) clients;
      inherit (cloud.monad.ssh) keys;
      inherit (cloud.monad.users) name;
      inherit (cloud.system.build.toplevel) type;
      waysBack = lib.filter (lib.hasPrefix "monad.back=") cloud.boot.kernelParams;
      entersTheSystem = lib.any (
        program: lib.getName program == "util-linux"
      ) cloud.environment.systemPackages;
      lacks = lib.subtractLists (slicesOf cloud) (slicesOf server);
      more = lib.subtractLists (slicesOf server) (slicesOf cloud);
      notes = cloud.monad.disks.startNotes;
      readsOfAPerson = cloud.monad.nix.part.fields;
      rests = cloud.monad.power.server.enable;
      networkBeforeTheDiskIsOpen =
        cloud.boot.initrd.network.enable || cloud.boot.initrd.systemd.network.enable;
    };
    expected = {
      choice = "/run/monad-disks-start";
      disksProgram = null;
      entersTheSystem = true;
      clients = "anywhere";
      keys = keyed.sshKeys;
      lacks = [ "firmware" ];
      menu = 30;
      minutes = 10;
      more = [ ];
      name = "alice";
      networkBeforeTheDiskIsOpen = false;
      notes = "/run/monad-boot-start/notes";
      readsOfAPerson = [ "sshKeys" ];
      rests = false;
      partitions = [ "/boot" ];
      type = "derivation";
      virtual = "/dev/disk/by-path/pci-0000:00:05.0-scsi-0:0:0:0";
      waysBack = [ "monad.back=switch" ];
    };
  };

  testGivesBothServersWhatTheirStartTakesFromNixOS = {
    expr =
      map
        (
          {
            boot,
            console,
            fileSystems,
            services,
            systemd,
            ...
          }:
          {
            asksOnItsScreen = console.enable && services.getty.enable;
            closedScreens = lib.filter (
              name:
              (lib.hasPrefix "autovt@" name || lib.hasPrefix "getty@" name)
              && !systemd.services.${name}.enable
            ) (lib.attrNames systemd.services);
            keyboards = lib.intersectLists [
              "atkbd"
              "hid_generic"
              "i8042"
              "usbhid"
              "xhci_pci"
            ] boot.initrd.availableKernelModules;
            otherConsoles = lib.filter (lib.hasPrefix "console=") boot.kernelParams;
            otherWaits = lib.intersectLists [
              "DefaultDeviceTimeoutSec"
              "DefaultTimeoutStartSec"
            ] (lib.attrNames systemd.settings.Manager);
            restarts = {
              running = systemd.services ? monad-boot-restarts;
              starting = lib.filter (lib.hasInfix "panic") boot.kernelParams;
            };
            tells = boot.consoleLogLevel;
            unchecked = lib.attrNames (
              lib.filterAttrs (
                _: fileSystem: fileSystem.fsType == "vfat" && fileSystem.noCheck
              ) fileSystems
            );
          }
        )
        [
          cloud
          server
        ];
    expected = lib.replicate 2 {
      asksOnItsScreen = true;
      closedScreens = [ ];
      keyboards = [
        "atkbd"
        "hid_generic"
        "i8042"
        "usbhid"
        "xhci_pci"
      ];
      otherConsoles = [ ];
      otherWaits = [ ];
      restarts = {
        running = true;
        starting = [
          "boot.panic_on_fail"
          "panic=10"
        ];
      };
      tells = 4;
      unchecked = [ ];
    };
  };

  testKeepsOnBothServersTheDefencesOfNixOS = {
    expr =
      map
        ({ boot, nix, ... }: {
          inherit (nix.settings) require-sigs sandbox;
          weakened = lib.filter (lib.hasPrefix "mitigations=") boot.kernelParams;
        })
        [
          cloud
          server
        ];
    expected = lib.replicate 2 {
      require-sigs = true;
      sandbox = true;
      weakened = [ ];
    };
  };

  testShowsOnTheScreenOfBothServersWhoTheyAre = {
    expr =
      map
        ({ environment, systemd, ... }: {
          address = environment.etc ? "issue.d/addresses.issue";
          identity = systemd.services.sshd.serviceConfig ? ExecStartPost;
        })
        [
          cloud
          server
        ];
    expected = lib.replicate 2 {
      address = true;
      identity = true;
    };
  };

  testLetsWhoEntersAServerInWithItsDataClosed = {
    expr =
      lib.filter
        (name: lib.hasInfix "persist/fast" server.systemd.units."${name}.service".text)
        [
          "dbus-broker"
          "sshd"
          "systemd-logind"
          "systemd-networkd"
          "systemd-user-sessions"
        ];
    expected = [ ];
  };

  testLetsThePanelOfAProviderChangeNothing = {
    expr = {
      agent = cloud.services.qemuGuest.enable;
      cloudInit = cloud.services.cloud-init.enable;
    };
    expected = {
      agent = false;
      cloudInit = false;
    };
  };

  testLetsNoWatchdogRestartAServer = {
    expr =
      map
        (
          config:
          lib.filterAttrs (
            name: value: lib.hasInfix "Watchdog" name && value != null
          ) config.systemd.settings.Manager
        )
        [
          server
          cloud
        ];
    expected = [
      { }
      { }
    ];
  };

  testRefusesInTheCloudWhatOnlyTheHomeHas = {
    expr = evaluate { host = cloudHost { stick = "5d4b1808"; }; };
    expectedError.msg = "The option `monad.host.role.cloud.stick' does not exist";
  };

  testRefusesTheAddressOfACloudMachine = {
    expr = evaluate { host = cloudHost { address = "192.0.2.7"; }; };
    expectedError.msg = "The option `monad.host.role.cloud.address' does not exist";
  };

  testRefusesACloudDiskNamedByItsNumber = {
    expr = evaluate {
      host = cloudHost {
        disk = "/dev/disk/by-id/scsi-0QEMU_QEMU_HARDDISK_12345678";
      };
    };
    expectedError.msg = "monad.host.role.cloud.disk' is not of type `path of a whole disk in /dev/disk/by-path";
  };

  testMakesAServerOfAnyDisks = {
    expr = map (server: { inherit (server) made starts; }) onAnyDisks;
    expected =
      map
        (starts: {
          made = "derivation";
          inherit starts;
        })
        [
          1
          2
          2
          12
        ];
  };

  testMakesTheSameServerOnEveryHardware = {
    expr = lib.mapAttrs (_: hardware: others (built hardware)) {
      amdServer = {
        cpus = processors "AuthenticAMD" 384 [
          "aes"
          "svm"
        ];
        hardware = {
          graphics_card = [
            {
              device.value = 8192;
              driver_modules = [ "ast" ];
              vendor.hex = "1a03";
            }
          ];
          network_controller = [
            {
              driver_modules = [ "ixgbe" ];
              sub_class.name = "Ethernet controller";
              unix_device_names = [ "enp1s0" ];
            }
          ];
          network_interface = [
            {
              sub_class.name = "Ethernet";
              unix_device_names = [ "enp1s0" ];
            }
          ];
          storage_controller = [
            { driver_modules = [ "megaraid_sas" ]; }
            { driver_modules = [ "ahci" ]; }
          ];
        };
        memoryBytes = gibibytes 1024;
        virtualisation = "none";
      };
      hyperV = guestOf "microsoft";
      laptop = {
        hardware = laptop;
        virtualisation = "none";
      };
      oldPc = {
        cpus = processors "GenuineIntel" 2 [ ];
        hardware.graphics_card = [ ];
        memoryBytes = gibibytes 4;
        virtualisation = "none";
      };
      parallels = guestOf "parallels";
      virtual = guestOf "kvm";
      virtualBox = guestOf "oracle";
      vmware = guestOf "vmware";
    };
    expected =
      let
        same = lib.mapAttrs (_: _: [ ]) base;
        drivers = same // {
          etc = [
            "modprobe.d/firmware.conf"
            "modules-load.d/nixos.conf"
            "systemd/system"
          ];
          units = [ "systemd-modules-load.service" ];
        };
      in
      {
        amdServer = drivers // {
          startParameters = [ "amd_pstate=active" ];
        };
        laptop = drivers;
        oldPc = same // {
          etc = [
            "modprobe.d/firmware.conf"
            "monad-disks/layout.json"
          ];
        };
        hyperV = same // {
          startModules = [
            "hv_netvsc"
            "hv_storvsc"
            "hv_utils"
            "hv_vmbus"
            "hyperv_keyboard"
          ];
        };
        parallels = same;
        virtualBox = same;
        vmware = same;
        virtual = same // {
          startModules = [
            "9p"
            "9pnet_virtio"
            "virtio_balloon"
            "virtio_blk"
            "virtio_console"
            "virtio_gpu"
            "virtio_mmio"
            "virtio_net"
            "virtio_pci"
            "virtio_rng"
          ];
        };
      };
  };

  testMakesTheSameServerOnAnyDisks = {
    expr = lib.zipAttrsWith (
      _: names:
      lib.naturalSort (lib.unique (map withoutNumber (lib.concatLists names)))
    ) (map (server: server.differs) onAnyDisks);
    expected = {
      etc = [
        "crypttab"
        "dbus-"
        "fstab"
        "monad-disks/layout.json"
        "monad-disks/start-program"
        "systemd/system"
        "systemd/user"
        "terminfo"
      ];
      programs = [ "monad-boot" ];
      start = [ "monad-arrays.service" ];
      startModules = [ ];
      startParameters = [ ];
      units = [
        "dbus-broker.service"
        "monad-boot-align-.service"
        "monad-disks-read.service"
        "monad-disks-replace.service"
        "monad-disks-return.service"
        "nix-leftovers.service"
        "systemd-cryptsetup@fast.service"
        "timers.target"
        "unlock-fast-.service"
        "unlock-large-.service"
      ];
    };
  };

  testAsksAProviderForNoKeyUnitOrNetwork = {
    expr = lib.mapAttrs (
      _: config:
      let
        start = config.boot.initrd.systemd;

        upstream = units: lib.splitString " " units.source.buildCommand;
      in
      lib.mapAttrs
        (
          _: names:
          lib.unique (
            lib.filter (
              name:
              lib.hasPrefix "systemd-imds" name
              || lib.elem name [
                "systemd-fstab-generator"
                "systemd-journald.socket"
              ]
            ) names
          )
        )
        {
          startHolds = map (path: baseNameOf "${path.source}") start.storePaths;
          startUnits =
            lib.attrNames start.units ++ upstream start.contents."/etc/systemd/system";
          units =
            lib.attrNames config.systemd.units
            ++ upstream config.environment.etc."systemd/system";
        }
    ) { inherit cloud server; };
    expected =
      let
        withoutTheProvider = {
          startHolds = [ "systemd-fstab-generator" ];
          startUnits = [ "systemd-journald.socket" ];
          units = [ "systemd-journald.socket" ];
        };
      in
      {
        cloud = withoutTheProvider;
        server = withoutTheProvider;
      };
  };
}
