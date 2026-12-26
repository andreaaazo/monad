# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  evaluate,
  example,
  keyed,
  laptop,
  lib,
  machine,
  serverHost,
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

  disk = set: type: name: {
    device = "/dev/disk/by-id/${name}";
    inherit set type;
  };

  layouts = [
    {
      alone = true;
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
      partner = "/dev/disk/by-id/b";
      partnerSize = 2048;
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

  onLayouts = map (
    disks: built { host = serverHost { disks = settings.disks // disks; }; }
  ) layouts;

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

  processors =
    vendor: count: features:
    lib.genList (_: {
      inherit features;
      vendor_name = vendor;
    }) count;

  gibibytes = lib.mul 1073741824;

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

  testRefusesAServerThatNamesNoRepository = {
    expr = evaluate {
      host = serverHost { } // {
        role.server = removeAttrs settings [ "repository" ];
      };
      person = keyed;
    };
    expectedError.msg = "monad.host.role.server.repository' was accessed but has no value defined";
  };

  testMakesAWholeServerOfItsSettings = {
    expr = {
      inherit (server.monad.boot.server) menu partitions;
      inherit (server.monad.network) clients;
      inherit (server.monad.nix) origin;
      inherit (server.monad.ssh) keys;
      inherit (server.monad.secrets) recipient;
      inherit (server.monad.users) name;
      disks = server.monad.disks.server;
      rests = server.monad.power.server.enable;
      enabled = lib.attrNames (
        lib.filterAttrs (_: slice: slice.enable or false) server.monad
      );
    };
    expected = {
      inherit (settings) disks;
      clients = "wired";
      enabled = [
        "awake"
        "boot"
        "disks"
        "firmware"
        "headless"
        "journal"
        "memory"
        "network"
        "nix"
        "persistence"
        "secrets"
        "ssh"
        "users"
      ];
      keys = keyed.sshKeys;
      menu = 2;
      name = "alice";
      origin = "rossi/hosts";
      recipient = key;
      rests = true;
      partitions = [
        "/boot/esp-0"
        "/boot/esp-1"
      ];
    };
  };

  testMakesAServerOfAnyDisks = {
    expr = map (config: {
      made = config.system.build.toplevel.type;
      starts = lib.length config.monad.boot.server.partitions;
    }) onLayouts;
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
      virtual = {
        cpus = processors "AuthenticAMD" 4 [ "aes" ];
        hardware = { inherit (laptop) monitor; };
        virtualisation = "kvm";
      };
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
    ) (map others onLayouts);
    expected = {
      etc = [
        "crypttab"
        "fstab"
        "monad-disks/layout.json"
        "systemd/system"
      ];
      programs = [ ];
      start = [ "monad-arrays.service" ];
      startModules = [ ];
      startParameters = [ ];
      units = [
        "monad-boot-align-.service"
        "systemd-cryptsetup@fast.service"
        "timers.target"
        "unlock-fast-.service"
        "unlock-large-.service"
      ];
    };
  };

  testKeepsThesePathsOfAServer = {
    expr = lib.mapAttrs (_: kept: {
      directories = map (directory: directory.dirPath) kept.directories;
      files = map (file: file.filePath) kept.files;
      users = lib.attrNames kept.users;
    }) server.environment.persistence;
    expected."/persist" = {
      directories = [
        "/var/lib/nixos"
        "/var/lib/systemd"
        "/var/log"
        "/var/lib/chrony"
        "/var/lib/btrfs"
        "/var/lib/monad-disks"
      ];
      files = [ ];
      users = [ ];
    };
  };

  testOpensTheseSocketsOnAServer = {
    expr = lib.attrNames server.systemd.sockets;
    expected = [
      "nix-daemon"
      "sshd-vsock"
      "systemd-journald-audit"
      "systemd-networkd"
      "systemd-networkd-varlink-metrics"
      "systemd-pcrextend"
    ];
  };
}
