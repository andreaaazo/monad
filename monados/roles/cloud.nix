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
  cfg = config.monad.host.role.cloud or null;
in
{
  options.monad.host = lib.mkOption {
    type = lib.types.submodule {
      options.role = lib.mkOption {
        type = lib.types.attrTag {
          cloud = lib.mkOption {
            description = "Server on a virtual machine of a provider, whole with `disk` and `monad.host.user` alone: of any provider with a screen console, a start by UEFI or BIOS, addresses by DHCP or static on one network card, a disk on the PCI bus with sectors of 512 bytes and 2 GiB of memory, the least tried. After every restart, one by the provider too, it stands still and answers nothing until you type the passphrase of its disk on that console. No update that `nh os switch` writes restarts it: a new kernel waits for the restart you choose, when you are at the console. One that you do not confirm gives way to the one before, with no restart, after the minutes of `monad.boot.server.minutes`; after a restart they count from the passphrase. When the provider stops it for a while its clock falls behind, and is right again in one step, by an estimate within half an hour: no time server alone can move it. The Internet reaches one port, 22, by key alone: the keys of `monad.host.user` enter the machine, and who has one of them, or of `monad.folder.signers`, enters the account `monad-folder` by SFTP, and can only read, write and delete there. A service is a slice of `modules/`, which this role turns on in `roles/cloud.nix`, or `roles/base.nix` for the server at home too; it opens its own port, and its data go in `monad.disks.data.fast`, as at home.";
            type = lib.types.submodule {
              options = {
                disk = lib.mkOption {
                  inherit (options.monad.disks.virtual) type description example;
                };
              };
            };
          };
        };
      };
    };
  };

  config = lib.mkIf (cfg != null) {
    monad = lib.mkMerge [
      (import ./base.nix { inherit config; })
      {
        boot.server = {
          menu = 30;
          wayBack = "switch";
        };
        disks.virtual = cfg.disk;
        network = {
          clients = "anywhere";
          hosted = true;
        };
      }
    ];
  };
}
