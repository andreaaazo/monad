# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  lib,
  pkgs,
  kept ? lib.importJSON ./sizes.json,
}:
let
  largest = { lib, ... }: {
    _file = toString ./sizes.nix;
    boot.initrd.availableKernelModules = import ../modules/disks/cards.nix;
    hardware = {
      cpu.intel.updateMicrocode = lib.mkForce true;
      enableRedistributableFirmware = lib.mkDefault true;
    };
  };
in
{
  host =
    host:
    let
      inherit (host) config;

      role = lib.head (lib.attrNames config.monad.host.role);

      started =
        if role == "cloud" then
          config
        else
          (host.extendModules { modules = [ largest ]; }).config;

      inherit (started.boot) bootspec kernelPackages loader;

      partition = lib.findFirst (held: held.type == "EF00") null (
        lib.concatMap (disk: lib.attrValues disk.content.partitions) (
          lib.attrValues config.disko.devices.disk
        )
      );

      start = {
        files = [
          "${kernelPackages.kernel}/${started.system.boot.loader.kernelFile}"
          "${started.system.build.initialRamdisk}/${started.system.boot.loader.initrdFile}"
        ]
        ++ lib.optional (
          bootspec.extensions ? "org.monados.boot.v1"
        ) bootspec.extensions."org.monados.boot.v1".guard;
        room = lib.toInt (lib.removeSuffix "M" partition.size);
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
          --argjson bytes "$(cat ${lib.escapeShellArgs start.files} | wc --bytes)" \
          '{
            $kept,
            $name,
            contents: [.closure[] | [(.path | sub("^/nix/store/[^-]+-"; "")), .narSize]] | sort,
            start: {$bytes, room: ${toString start.room}, versions: ${toString start.versions}}
          }' "$NIX_ATTRS_JSON_FILE" >"$out"
      '';
}
