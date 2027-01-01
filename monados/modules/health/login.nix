# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  lib,
  options,
  pkgs,
  ...
}:
let
  onDisks = lib.filter (
    fileSystem: lib.hasPrefix "/dev/" (toString fileSystem.device)
  ) (lib.attrValues config.fileSystems);

  greeting = pkgs.callPackage ./greeting.nix {
    systemd = config.systemd.package;
  };

  types = lib.unique (map (fileSystem: fileSystem.fsType) onDisks);

  ofEachDisk = lib.groupBy (fileSystem: toString fileSystem.device) (
    lib.filter (fileSystem: fileSystem.fsType == "btrfs") onDisks
  );

  disks = lib.optionals (!options.monad.disks.server.isDefined) (
    map (held: lib.head (lib.naturalSort (map (each: each.mountPoint) held))) (
      lib.attrValues ofEachDisk
    )
  );

  after = 30;

  tellsTheKernel = lib.any (
    line:
    builtins.match "[[:space:]]*rtcsync[[:space:]]*" (lib.toLower line) != null
  ) (lib.splitString "\n" config.services.chrony.extraConfig);
in
{
  config = lib.mkIf config.monad.health.enable {
    assertions = [
      {
        assertion = config.services.chrony.enable;
        message = "monad.health sends who reads that the clock is wrong to chronyc: enable monad.network.";
      }
      {
        assertion = !config.services.chrony.enable || tellsTheKernel;
        message = "monad.health asks the kernel whether the clock is right, and chronyd tells it only with rtcsync: add that line to services.chrony.extraConfig, and set services.chrony.enableRTCTrimming = false.";
      }
    ];

    security.pam.services = lib.genAttrs [ "login" "sshd" ] (service: {
      rules.session =
        let
          order =
            config.security.pam.services.${service}.rules.session.motd.order + after;
        in
        {
          monad-health = {
            inherit order;
            control = "[success=1 default=ignore]";
            modulePath = "${config.security.pam.package}/lib/security/pam_exec.so";
            args = [
              "quiet"
              "stdout"
              "type=open_session"
              (lib.getExe' pkgs.coreutils "timeout")
              "--kill-after=1"
              "8"
              (lib.getExe greeting)
              (lib.concatStringsSep "," types)
            ]
            ++ disks;
          };
          monad-health-silent = {
            order = order + 1;
            control = "optional";
            modulePath = "${config.security.pam.package}/lib/security/pam_echo.so";
            args = [
              "services, clock, space: not known, for their greeting failed. To look, run systemctl --failed; timedatectl; df --human-readable"
            ];
          };
        };
    });
  };
}
