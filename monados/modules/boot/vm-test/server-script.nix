# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  hostPkgs,
  lib,
  monados,
  second ? monados.specialisation.second.configuration,
  stick,
}:
''
  ${builtins.readFile ./steps.py}
  server = Server(
      target="${monados.monad.boot.keys}",
      template="${monados.virtualisation.efi.variables}",
      script="${monados.system.build.diskoScript}",
      stick="${stick}",
      partitions=(${
        lib.concatMapStrings (
          partition: "\"${partition}\", "
        ) monados.monad.boot.server.partitions
      }),
      editenv="${hostPkgs.grub2_efi}/bin/grub-editenv",
      efibootmgr="${hostPkgs.efibootmgr}/bin/efibootmgr",
      nh="${lib.getExe monados.programs.nh.package}",
      closure="${
        hostPkgs.closureInfo { rootPaths = monados.system.build.toplevel; }
      }",
      first="${monados.system.build.toplevel}",
      second="${second.system.build.toplevel}",
      wait=${toString second.monad.boot.server.menu},
      minutes=${toString monados.monad.boot.server.minutes},
  )
''
