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
  cfg = config.monad.boot;

  inherit (import ./mirror-of-host.nix { inherit config lib pkgs; }) disks mirror;

  confirm = pkgs.writeShellApplication {
    name = "monad-boot";
    passthru = { inherit mirror; };
    inheritPath = false;
    runtimeEnv.MONAD_DISKS = toString cfg.server.disksProgram;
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

    monad.boot.program = lib.getExe confirm;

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
  };
}
