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
  cfg = config.monad.disks;

  inherit (config.disko.devices) disk;

  section = "The PC Does Not Find Its Disk";

  steps = "https://github.com/andreaaazo/monad/blob/stable/monados/installer/README.md";

  nameMain = pkgs.writeShellScript "name-the-missing-disk" ''
    if [[ ! -e ${disk.main.content.partitions.system.device} ]]; then
      printf '\n%s\n' \
        "monadOS does not find its disk: ${cfg.main.device}" \
        "Turn the PC off, connect that disk the same way as before, and start again." \
        "If you cannot, turn Secure Boot off in the settings of the firmware, with no" \
        "change to its keys, start from the USB stick of the installer, and type:" \
        "less /etc/installer.md" \
        "The steps are under \"${section}\"." >/dev/console
    fi
  '';

  notice = "/run/missing-data-disk";

  folders = lib.mapAttrsToList (
    _: subvolume: subvolume.mountpoint
  ) disk.bulk.content.partitions.bulk.content.content.subvolumes;

  mounts = map (folder: "${utils.escapeSystemdPath folder}.mount") folders;
in
{
  config = lib.mkIf (cfg.enable && options.monad.disks.main.isDefined) (
    lib.mkMerge [
      {
        boot.initrd = {
          availableKernelModules = [
            "uas"
            "usb_storage"
          ];
          systemd = {
            services.emergency.serviceConfig.ExecStartPre = lib.mkAfter [ nameMain ];
            storePaths = [ nameMain ];
          };
        };
      }
      (lib.mkIf (cfg.bulk != null) {
        programs.bash.interactiveShellInit = ''
          [[ ! -e ${notice} ]] || cat ${notice}
        '';
        systemd = {
          services = {
            lock-data-folders = {
              description = "Refuse what is written to the data disk while it is not mounted";
              wantedBy = mounts;
              before = mounts;
              unitConfig = {
                DefaultDependencies = false;
                RequiresMountsFor = config.monad.persistence.root;
              };
              serviceConfig.Type = "oneshot";
              path = [
                pkgs.e2fsprogs
                pkgs.util-linux
              ];
              script = ''
                for folder in ${toString folders}; do
                  if ! mountpoint --quiet "$folder"; then
                    mkdir --parents "$folder"
                    chattr +i "$folder"
                  fi
                done
              '';
            };
            missing-data-disk = {
              description = "Say that the data disk is not mounted";
              serviceConfig.Type = "oneshot";
              script = ''
                printf '%s\n' \
                  "The data disk is not mounted: ${cfg.bulk.device}" \
                  "Until it is, nothing can be saved in its folders: ${toString folders}" \
                  "Connect it the same way as before, and restart. If that does not help, read" \
                  "\"${section}\" in ${steps}" |
                  tee ${notice} >&2
                exit 1
              '';
            };
          };
          units = lib.genAttrs mounts (_: {
            overrideStrategy = "asDropin";
            text = "[Unit]\nOnFailure=missing-data-disk.service\n";
          });
        };
      })
    ]
  );
}
