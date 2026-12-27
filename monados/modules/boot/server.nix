# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  lib,
  options,
  ...
}:
let
  cfg = config.monad.boot;

  mounted = lib.filter (
    partition: config.fileSystems ? ${partition}
  ) cfg.server.partitions;
  unmounted = lib.subtractLists mounted cfg.server.partitions;
  later = lib.filter (
    partition: !(lib.hasSuffix "-part1" config.fileSystems.${partition}.device)
  ) mounted;

  opened = config.fileSystems."/nix".device;
in
{
  config = lib.mkIf (cfg.enable && options.monad.boot.server.isDefined) {
    assertions = [
      {
        assertion = unmounted == [ ];
        message = "monad.boot writes the start in ${lib.concatStringsSep ", " unmounted}, where no file system is mounted: name in monad.boot.server.partitions the EFI system partitions of the disks.";
      }
      {
        assertion = later == [ ];
        message = "monad.boot reads the versions on the first partition of each disk alone, and the device of ${lib.concatStringsSep ", " later} does not end in -part1: make it the first, and name it by its path.";
      }
    ];

    boot = {
      initrd.services.udev.rules = ''SYMLINK=="${lib.removePrefix "/dev/" opened}", IMPORT{cmdline}!="monad.base", SYSCTL{kernel/panic}="0"'';
      initrd.systemd.services = {
        panic-on-fail.unitConfig.ConditionPathExists = "!${opened}";

        monad-boot-stopped = {
          description = "Say why the start stopped, and what to do";
          wantedBy = [ "emergency.target" ];
          unitConfig = {
            ConditionPathExists = opened;
            DefaultDependencies = false;
          };
          enableStrictShellChecks = true;
          serviceConfig = {
            StandardOutput = "kmsg";
            SyslogLevel = "emerg";
            Type = "oneshot";
          };
          script = ''
            read -r -a words </proc/cmdline
            for word in "''${words[@]}"; do
              if [[ $word == init=* ]]; then
                version=$(dirname "''${word#init=}")
              fi
            done

            printf 'monad-boot: %s\n' \
              "the disks are open, but the system does not start. This failed, and the lines above say more:" \
              "$(systemctl list-units --failed --plain --no-legend)"
            if [[ -d /sysroot/nix/store && ! -d /sysroot$version ]]; then
              echo "monad-boot: monadOS of this number is not on the disks it opened: $version"
            fi
            echo "monad-boot: a version on trial goes back by itself, in minutes. Otherwise restart the server with Ctrl+Alt+Del or its power button, and choose in the menu a monadOS with another number, or start from another disk. Until then it stays off the network."
          '';
        };
      };
      kernelParams = [
        "boot.panic_on_fail"
        "panic=10"
      ];
      loader.timeout = cfg.server.menu;
    };

    systemd.enableEmergencyMode = false;
  };
}
