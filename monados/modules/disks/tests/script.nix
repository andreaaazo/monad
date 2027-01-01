# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  cloudHost,
  example,
  lib,
  machine,
  partnered,
  serverHost,
  ...
}:
let
  another = {
    compiler = _: prev: {
      writers = prev.writers // {
        makeScriptWriter = prev.writers.makeScriptWriter.override {
          makeBinaryWrapper = prev.hello;
        };
      };
    };
    zfs = _: prev: { zfs = prev.hello; };
  };

  holding =
    overlays: host:
    machine {
      inherit host;
      settings.nixpkgs = { inherit overlays; };
    };

  format = { config, ... }: config.system.build.diskoScript.drvPath;

  roles = {
    cloud = cloudHost { };
    server = serverHost { };
    workstation = example;
  };

  scriptOf = host: (holding [ ] host).config.disko.devices._disko;

  formatOfDisko =
    { config, pkgs, ... }:
    (config.disko.devices._scripts { inherit pkgs; }).diskoScript.drvPath;
in
{
  testMakesTheFormatOfEachRoleWithNoCompilerAndNoZfs = {
    expr = lib.mapAttrs (
      _: host:
      format (holding [ ] host) == format (holding (lib.attrValues another) host)
    ) roles;
    expected = {
      cloud = true;
      server = true;
      workstation = true;
    };
  };

  testClearsEachDiskByItsPathAndLeavesOutTheProgramOfDiskoThatActsByNames = {
    expr = lib.mapAttrs (
      _: host:
      let
        inherit ((holding [ ] host).config.disko) devices;
        script = scriptOf host;
        cleared = builtins.match ".*/bin/monad-disk-clear ([^|]*) [|][|] exit\n.*" script;
      in
      {
        byName = lib.filter (name: lib.hasInfix "disk-deactivate" devices.${name}) [
          "_destroy"
          "_destroyFormatMount"
          "_disko"
          "_legacyDestroy"
        ];
        cleared = lib.splitString " " (lib.head cleared);
      }
    ) roles;
    expected = {
      cloud = {
        byName = [ ];
        cleared = [
          "/dev/disk/by-path/pci-0000:00:05.0-scsi-0:0:0:0"
          "/dev/mapper/system"
        ];
      };
      server = {
        byName = [ ];
        cleared = [
          "/dev/disk/by-id/nvme-a"
          "/dev/disk/by-id/nvme-b"
          "/dev/md/system"
          "/dev/mapper/integrity-system-0"
          "/dev/mapper/integrity-system-1"
          "/dev/mapper/fast-0"
          "/dev/mapper/fast-1"
          "/dev/mapper/system"
        ];
      };
      workstation = {
        byName = [ ];
        cleared = [
          "/dev/disk/by-id/nvme-example"
          "/dev/mapper/system"
        ];
      };
    };
  };

  testEndsAsOneThatErasedNothingOnlyBeforeItErases = {
    expr = lib.mapAttrs (_: host: lib.hasInfix "exit 117" (scriptOf host)) roles;
    expected = {
      cloud = false;
      server = false;
      workstation = false;
    };
  };

  testZeroesWhatIsUnderEachArraySoThatNothingOldComesBack = {
    expr =
      map
        (
          { config, ... }:
          let
            inherit (config.disko) devices;
            members = lib.filter (content: content.type or null == "mdraid") (
              lib.concatMap (
                disk:
                map (partition: partition.content) (lib.attrValues disk.content.partitions)
              ) (lib.attrValues devices.disk)
            );
          in
          {
            arrays = lib.attrNames devices.mdadm;
            members = lib.length members;
            zeroed = lib.count (
              member:
              lib.hasPrefix "/dev/mapper/" member.device
              && lib.hasInfix "/bin/integritysetup format " member.preCreateHook
            ) members;
          }
        )
        [
          (holding [ ] (serverHost { }))
          partnered
        ];
    expected = [
      {
        arrays = [ "system" ];
        members = 2;
        zeroed = 2;
      }
      {
        arrays = [
          "fast"
          "system"
        ];
        members = 2;
        zeroed = 2;
      }
    ];
  };

  testTheScriptOfDiskoStillAsksForBoth = {
    expr = lib.mapAttrs (
      _: overlay:
      formatOfDisko (holding [ ] example)
      != formatOfDisko (holding [ overlay ] example)
    ) another;
    expected = {
      compiler = true;
      zfs = true;
    };
  };
}
