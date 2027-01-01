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
  inherit (import ./legs.nix { inherit config lib; })
    behind
    discards
    disks
    fast
    integrity
    keys
    large
    leg
    md
    members
    mounts
    opened
    part
    partition
    ran
    setsOf
    ;

  answers = pkgs.callPackage ./answers.nix { };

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
in
{
  config =
    lib.mkIf (config.monad.disks.enable && options.monad.disks.server.isDefined)
      {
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
                monad-arrays = config.monad.disks.arrays;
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
                    inherit behind lib ran;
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

        systemd.services =
          lib.listToAttrs (map unlock (lib.optionals (!md) fast ++ large))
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

        services.udev.extraRules = ''
          SUBSYSTEM=="block", ENV{DM_NAME}=="fast-*|large-*", ENV{ID_FS_USAGE}=="", IMPORT{db}="ID_FS_USAGE"
        '';

        environment.etc = lib.mkIf md {
          crypttab.text = ''
            fast /dev/md/fast ${keys.fast} nofail,password-cache=yes
          '';
        };
      };
}
