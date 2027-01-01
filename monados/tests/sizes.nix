# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  lib,
  pkgs,
  kept ? lib.importJSON ./sizes.json,
}:
{
  host =
    { config, ... }:
    let
      role = lib.head (lib.attrNames config.monad.host.role);

      inherit (config.boot) bootspec kernelPackages loader;

      partition = lib.findFirst (held: held.type == "EF00") null (
        lib.concatMap (disk: lib.attrValues disk.content.partitions) (
          lib.attrValues config.disko.devices.disk
        )
      );

      size = builtins.match "([0-9]+)([GM])" partition.size;

      start = {
        beside = if role == "cloud" then 7 else 300;
        files = [
          "${kernelPackages.kernel}/${config.system.boot.loader.kernelFile}"
          "${config.system.build.initialRamdisk}/${config.system.boot.loader.initrdFile}"
        ]
        ++ lib.optional start.microcode "${pkgs.microcode-intel}/intel-ucode.img"
        ++ lib.optional (
          bootspec.extensions ? "org.monados.boot.v1"
        ) bootspec.extensions."org.monados.boot.v1".guard;
        host = config.networking.hostName;
        microcode = role != "cloud" && !config.hardware.cpu.intel.updateMicrocode;
        room =
          lib.toInt (lib.head size)
          * {
            G = 1024;
            M = 1;
          }
          .${lib.last size};
        versions =
          if loader.grub.enable then
            loader.grub.configurationLimit + 4
          else
            config.monad.boot.versions + 2;
      };
    in
    pkgs.runCommand "sizes-of-${role}.json"
      {
        __structuredAttrs = true;
        exportReferencesGraph.closure = [ config.system.build.toplevel ];
        nativeBuildInputs = [ pkgs.jq ];
      }
      ''
        jq --arg name ${role} \
          --argjson kept ${lib.escapeShellArg (builtins.toJSON kept.${role})} \
          --argjson start ${
            lib.escapeShellArg (builtins.toJSON (removeAttrs start [ "files" ]))
          } \
          --argjson bytes "$(cat ${lib.escapeShellArgs start.files} | wc --bytes)" \
          '{
            $kept,
            $name,
            contents: [.closure[] | [(.path | sub("^/nix/store/[^-]+-"; "")), .narSize]] | sort,
            start: ($start + {$bytes})
          }' "$NIX_ATTRS_JSON_FILE" >"$out"
      '';
}
