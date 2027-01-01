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
  cfg = config.monad.boot;

  inherit (cfg.server) choice partitions;

  told = baseNameOf (dirOf cfg.startNotes);

  greeting = pkgs.callPackage ./greeting.nix { };

  silent = pkgs.writeText "monad-boot-silent" ''
    monad-boot: not known whether a command is left to type, for its greeting failed. To look, type:
      sudo monad-boot status
  '';

  disks = map (partition: {
    inherit partition;
    inherit (config.fileSystems.${partition}) device;
  }) partitions;

  mirror = import ./mirror.nix {
    inherit
      choice
      lib
      partitions
      pkgs
      ;
    inherit (cfg) keys;
    inherit (config.boot.loader) timeout;
    devices = map (disk: disk.device) disks;
    lock = "/run/${told}/lock";
    notes = cfg.startNotes;
    turn = "/run/${told}/turn";
  };

  confirm = pkgs.writeShellApplication {
    name = "monad-boot";
    passthru = { inherit mirror; };
    inheritPath = false;
    runtimeInputs = [
      mirror
      config.systemd.package
    ];
    text = ''exec ${
      lib.getExe' (pkgs.callPackage ./program {
        programs = [ "monad-boot" ];
      }) "monad-boot"
    } "$@"'';
  };

  mount = partition: "${utils.escapeSystemdPath partition}.mount";

  align =
    n: partition:
    lib.nameValuePair "monad-boot-align-${toString n}" {
      description = "Bring ${partition} in line with the last version written on this server";
      wantedBy = [ (mount partition) ];
      requires = [ (mount partition) ];
      after = map mount partitions;
      restartIfChanged = false;
      serviceConfig = {
        Type = "exec";
        ExecStart = "${lib.getExe mirror} --align ${partition}";
        CapabilityBoundingSet = [ "CAP_LINUX_IMMUTABLE" ];
        DeviceAllow = [
          "block-* r"
        ]
        ++
          lib.optional (lib.length partitions > 1)
            "${lib.removeSuffix "-part1" config.fileSystems.${partition}.device} rw";
        DevicePolicy = "closed";
        InaccessiblePaths = map (key: "${cfg.keys}/${key}") [
          "gnupg/private-keys-v1.d"
          "keys/KEK/KEK.key"
          "keys/PK/PK.key"
          "keys/db/db.key"
        ];
        LockPersonality = true;
        MemoryDenyWriteExecute = true;
        NoNewPrivileges = true;
        PrivateNetwork = true;
        PrivateTmp = true;
        ProtectClock = true;
        ProtectControlGroups = true;
        ProtectHome = true;
        ProtectHostname = true;
        ProtectKernelLogs = true;
        ProtectKernelModules = true;
        ProtectSystem = "strict";
        ReadWritePaths = [
          "${cfg.keys}/gnupg"
          "/nix/var/nix/gcroots"
          partition
        ];
        RestrictAddressFamilies = [ "AF_UNIX" ];
        RestrictNamespaces = true;
        RestrictRealtime = true;
        RestrictSUIDSGID = true;
        RuntimeDirectory = told;
        RuntimeDirectoryPreserve = true;
        SystemCallArchitectures = "native";
        SystemCallFilter = [ "@system-service" ];
      };
    };
in
{
  config = lib.mkIf (cfg.enable && options.monad.boot.server.isDefined) {
    boot = {
      bootspec.extensions."org.monados.boot.v1" = { inherit disks; };
      loader.external = {
        enable = true;
        installHook = lib.getExe (import ./hook.nix { inherit lib mirror pkgs; });
      };
    };

    environment = {
      sessionVariables.NH_CONTINUE_ON_ACTIVATION_FAILURE = "1";
      systemPackages = [ confirm ];
    };

    security.pam.services = lib.genAttrs [ "login" "sshd" ] (service: {
      rules.session =
        let
          order = config.security.pam.services.${service}.rules.session.motd.order + 10;
        in
        {
          monad-boot = {
            inherit order;
            control = "[success=1 default=ignore]";
            modulePath = "${config.security.pam.package}/lib/security/pam_exec.so";
            args = [
              "quiet"
              "stdout"
              "type=open_session"
              (lib.getExe' pkgs.coreutils "timeout")
              "--kill-after=1"
              "3"
              (lib.getExe greeting)
            ];
          };
          monad-boot-silent = {
            order = order + 1;
            control = "optional";
            modulePath = "${config.security.pam.package}/lib/security/pam_echo.so";
            args = [ "file=${silent}" ];
          };
        };
    });

    system.activationScripts.monad-boot = ''
      if [[ ''${NIXOS_ACTION-} == test && ! /run/current-system -ef $systemConfig ]]; then
        "$systemConfig/sw/bin/monad-boot" status "$systemConfig" || true
      fi
    '';

    system.preSwitchChecks.monad-boot = ''
      if [[ -x /run/booted-system/sw/bin/monad-boot ]]; then
        /run/booted-system/sw/bin/monad-boot before ||
          echo "monad-boot: which units fail before this version is not known: look at them now, by systemctl --failed, and again once it runs" >&2
      fi
    '';

    systemd.services = lib.listToAttrs (lib.imap0 align partitions);
  };
}
