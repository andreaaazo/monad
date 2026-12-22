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

  persist = config.monad.persistence.root;

  inherit (config.monad.nix) repository;

  inherit (import ./report.nix { inherit config lib; }) aes;

  inherit (import ./shared.nix { inherit lib aes; })
    bootSize
    espOptions
    hardened
    btrfs
    luks
    subvolumes
    ;

  system = import ./system.nix { inherit persist repository; };

  keys = import ./keys.nix { inherit persist; };

  integritysetup = lib.getExe' pkgs.cryptsetup "integritysetup";

  installKey = "/tmp/fast.key";

  recovery = "/tmp/recovery";

  stick = "/dev/disk/by-partuuid/${server.stick}";

  numbers = {
    esp = 1;
    system = 2;
    data = 3;
  };

  fastMount = "${persist}/fast";

  md = server.fastStack == "md";

  disks = lib.imap0 (index: disk: disk // { n = toString index; }) server.disks;

  kind = lib.head server.disks;

  diskName = disk: "disk-${disk.n}";

  carrier = lib.last (lib.sort (a: b: diskName a < diskName b) disks);

  partition = part: disk: "${disk.device}-part${toString numbers.${part}}";

  parts = {
    system = "system";
    fast = "data";
  };

  sets = [ "system" ] ++ lib.optional md "fast";

  integrity = set: disk: "integrity-${set}-${disk.n}";

  discards = kind.type != "hdd";

  open = set: disk: ''
    ${integritysetup} open ${lib.optionalString discards "--allow-discards "}${partition parts.${set} disk} ${integrity set disk}
  '';

  opened = set: disk: "/dev/mapper/${integrity set disk}";

  reopen = set: disk: ''
    [ -e ${opened set disk} ] || ${open set disk}
  '';

  member =
    set: disk:
    let
      held = partition parts.${set} disk;
    in
    {
      type = "mdraid";
      name = set;
      device = opened set disk;
      preCreateHook = ''
        signature=$(head -c 7 ${held})
        if [ "$signature" = integrt ]; then
          ${reopen set disk}
          mdadm --examine ${opened set disk} > /dev/null || {
            echo "${held}: a format cut halfway, or a block that does not read. Destroy the layout to format it again." >&2
            exit 1
          }
        else
          ${integritysetup} format --batch-mode --sector-size 4096 ${held}
          ${open set disk}
        fi
      '';
    };

  array = set: content: {
    type = "mdadm";
    level = 1;
    extraArgs = [
      "--assume-clean"
      "--bitmap=internal"
    ];
    preCreateHook = ''
      if [ ! -e /dev/md/${set} ] && { ${
        lib.concatMapStringsSep " || " (
          disk: "mdadm --examine ${opened set disk}"
        ) disks
      }; } > /dev/null 2>&1; then
        mdadm --assemble /dev/md/${set} ${
          lib.concatMapStringsSep " " (opened set) disks
        }
      fi
    '';
    preMountHook = lib.concatMapStrings (reopen set) disks;
    inherit content;
  };

  recoverable = ''
    [ -e ${recovery} ] || (set +x && umask 077 && head -c 4096 /dev/urandom | tr -dc cbdefghijklnrtuv | head -c 64 | fold -w 8 | paste -s -d - | tr -d '\n' > ${recovery}.new && mv ${recovery}.new ${recovery})
    grep -Eqx '([cbdefghijklnrtuv]{8}-){7}[cbdefghijklnrtuv]{8}' ${recovery}
  '';

  keyed =
    name: content:
    let
      base = luks {
        inherit name content;
        disk = kind;
        battery = false;
      };
    in
    base
    // {
      settings = base.settings // {
        keyFile = installKey;
      };
      initrdUnlock = false;
      enrollRecovery = false;
      additionalKeyFiles = [ recovery ];
      preCreateHook = ''
        [ -e ${installKey} ] || (umask 077 && dd if=/dev/urandom of=${installKey} bs=64 count=1 status=none)
        ${recoverable}
      '';
    };

  fastFilesystem = extraArgs: {
    type = "btrfs";
    extraArgs = [
      "-f"
      "--csum"
      "xxhash"
      "-L"
      "fast"
    ]
    ++ extraArgs;
    postMountHook = ''
      [ ! -e ${installKey} ] || install -D -m 0400 ${installKey} ${config.disko.rootMountPoint}${keys.fast}
    '';
    subvolumes."@fast" = {
      mountpoint = fastMount;
      mountOptions = btrfs kind false ++ hardened ++ [ "nofail" ];
    };
  };

  systemLuks =
    let
      base = luks {
        name = "system";
        disk = kind;
        battery = false;
        content = {
          type = "btrfs";
          extraArgs = [
            "-f"
            "--csum"
            "xxhash"
            "-L"
            "monad"
          ];
          subvolumes = subvolumes kind system;
        };
      };
    in
    base
    // {
      settings = base.settings // {
        keyFile = stick;
        keyFileSize = 4096;
        keyFileTimeout = 10;
      };
      enrollRecovery = false;
      additionalKeyFiles = [ recovery ];
      preCreateHook = recoverable;
      postCreateHook = ''
        (set +x && echo "Recovery passphrase of every disk of this server, kept apart from the stick: $(cat ${recovery})")
        [ -n "''${IN_DISKO_TEST+x}" ] || read -r -p "Press Enter once the recovery passphrase is kept safe."
      '';
    };

  fastLuks = disk: "fast-${disk.n}";

  unlock =
    disk:
    let
      name = fastLuks disk;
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
        RequiresMountsFor = keys.fast;
      };
      serviceConfig = {
        Type = "oneshot";
        RemainAfterExit = true;
        TimeoutSec = "infinity";
        KeyringMode = "shared";
        OOMScoreAdjust = 500;
        ExecStart = "${cryptsetup} attach ${name} ${member} ${keys.fast} luks,password-cache=yes";
        ExecStop = "${cryptsetup} detach ${name}";
      };
    };

  dataContent =
    disk:
    if md then
      member "fast" disk
    else
      keyed (fastLuks disk) (
        if disk == carrier then
          fastFilesystem (
            [
              "-d"
              "raid1"
              "-m"
              "raid1"
            ]
            ++ map (other: "/dev/mapper/${fastLuks other}") (lib.remove carrier disks)
          )
        else
          null
      );

  layout = {
    inherit (server) systemSize fastStack stick;
    disks = map (disk: {
      inherit (disk) device type;
      partitions = lib.genAttrs [ "esp" "system" "data" ] (part: partition part disk);
    }) disks;
    sets = {
      system = {
        array = "md_system";
        members = map (integrity "system") disks;
      };
      fast =
        if md then
          {
            array = "md_fast";
            members = map (integrity "fast") disks;
          }
        else
          { members = map fastLuks disks; };
    };
    mounts.fast = fastMount;
  };
in
{
  config =
    lib.mkIf (config.monad.disks.enable && options.monad.disks.server.isDefined)
      {
        monad.disks.data.fast = fastMount;

        disko.devices = {
          disk = lib.listToAttrs (
            map (
              disk:
              lib.nameValuePair (diskName disk) {
                type = "disk";
                inherit (disk) device;
                content = {
                  type = "gpt";
                  partitions = {
                    esp = {
                      label = "esp-${disk.n}";
                      priority = numbers.esp;
                      device = partition "esp" disk;
                      size = "${toString bootSize}M";
                      type = "EF00";
                      content = {
                        type = "filesystem";
                        format = "vfat";
                        extraArgs = [
                          "-F"
                          "32"
                        ];
                        mountpoint = "/boot/esp-${disk.n}";
                        mountOptions = espOptions ++ [ "nofail" ];
                      };
                    };
                    system = {
                      label = "system-${disk.n}";
                      priority = numbers.system;
                      device = partition "system" disk;
                      size = "${toString server.systemSize}M";
                      content = member "system" disk;
                    };
                    data = {
                      label = "data-${disk.n}";
                      priority = numbers.data;
                      device = partition "data" disk;
                      size = "100%";
                      content = dataContent disk;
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
            fast = array "fast" (keyed "fast" (fastFilesystem [ ]));
          };
        };

        boot = {
          swraid.mdadmConf = ''
            CREATE names=yes
            PROGRAM ${lib.getExe' pkgs.util-linux "logger"}
          '';

          initrd = {
            availableKernelModules = [
              "dm_integrity"
              "usb_storage"
              "uas"
            ];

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
                  ${integrity set disk} ${partition parts.${set} disk} - nofail${lib.optionalString discards ",allow-discards"}
                '') disks
              ) sets;

              units = lib.optionalAttrs md {
                "mdadm-last-resort@md_fast.timer".enable = false;
              };
            };
          };
        };

        systemd = {
          units = lib.optionalAttrs md {
            "mdadm-last-resort@md_fast.timer".enable = false;
          };
          services = lib.optionalAttrs (!md) (lib.listToAttrs (map unlock disks));
        };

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
