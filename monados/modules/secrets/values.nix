# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  lib,
  pkgs,
  ...
}:
let
  cfg = config.monad.secrets;

  secretFiles = import ./files.nix { inherit lib; };

  isInstalled = cfg.recipient != null && builtins.pathExists cfg.recipient;

  key = if isInstalled then secretFiles.readKey cfg.recipient else null;

  listed = value: key != null && lib.elem key (secretFiles.recipients value.file);

  declared = lib.filterAttrs (_: listed) cfg.values;

  check = lib.getExe (
    import ./check.nix {
      declared = key;
      inherit (cfg) keyFile;
      inherit lib pkgs;
    }
  );

  files = lib.unique (map (value: value.file) (lib.attrValues cfg.values));

  namesOf =
    file:
    lib.sort lib.lessThan (
      lib.attrNames (lib.filterAttrs (_: value: value.file == file) cfg.values)
    );

  checkNames =
    file:
    let
      held = lib.attrNames (secretFiles.read file);
      given = lib.remove "sops" held;
      named = namesOf file ++ [ "sops" ];
    in
    {
      assertion = held == lib.sort lib.lessThan named;
      message = "monad.secrets: ${toString file} holds ${
        if given == [ ] then "no value" else lib.concatStringsSep ", " given
      }, but the values that name it are ${lib.concatStringsSep ", " (namesOf file)}.";
    };
in
{
  config = lib.mkIf cfg.enable {
    sops.secrets = lib.mapAttrs (_: value: {
      format = "json";
      owner = value.user;
      inherit (value) path;
      sopsFile = value.file;
    }) declared;

    systemd.services = lib.mkIf (declared != { }) {
      sops-install-secrets.serviceConfig.ExecCondition = check;
    };

    system.preSwitchChecks = lib.mkIf (declared != { }) {
      secrets = "${check} --switch";
    };

    warnings = lib.mapAttrsToList (
      name: value:
      "monad.secrets.values.${name}: ${toString value.file} does not list the key of this machine, ${toString cfg.recipient}: in your folder, on your PC, run nix run path:.#secrets -- sync COPY, with a copy of the key of the owner."
    ) (lib.filterAttrs (_: value: key != null && !listed value) cfg.values);

    assertions = [
      {
        assertion = !(cfg.values ? sops);
        message = "monad.secrets.values.sops: sops names the metadata of a file, not a value: give it another name.";
      }
    ]
    ++ lib.optional isInstalled (secretFiles.checkKey cfg.recipient)
    ++ lib.mapAttrsToList (name: value: {
      assertion = config.users.users ? ${value.user};
      message = "monad.secrets.values.${name}: ${value.user} is not an account of this machine.";
    }) cfg.values
    ++ lib.concatMap (file: [ (checkNames file) ] ++ secretFiles.check file) files;
  };
}
