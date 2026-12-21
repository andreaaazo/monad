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

  trial = ./vm-test/trial.sops.json;

  trialKey = lib.trim (builtins.readFile ./vm-test/key.pub);

  metadata = [
    "age"
    "lastmodified"
    "mac"
    "unencrypted_suffix"
    "version"
  ];

  key =
    if cfg.recipient != null && builtins.pathExists cfg.recipient then
      lib.trim (builtins.readFile cfg.recipient)
    else
      null;

  read = file: builtins.fromJSON (builtins.readFile file);

  recipients = file: map (entry: entry.recipient) ((read file).sops.age or [ ]);

  listed = value: key != null && lib.elem key (recipients value.file);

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

  checkFile =
    file:
    let
      content = read file;
      held = lib.attrNames content;
      given = lib.remove "sops" held;
      beyond = lib.subtractLists metadata (lib.attrNames (content.sops or { }));
      named = namesOf file ++ [ "sops" ];
    in
    [
      {
        assertion = held == lib.sort lib.lessThan named;
        message = "monad.secrets: ${toString file} holds ${
          if given == [ ] then "no value" else lib.concatStringsSep ", " given
        }, but the values that name it are ${lib.concatStringsSep ", " (namesOf file)}.";
      }
      {
        assertion = lib.all (
          value: lib.isString value && lib.hasPrefix "ENC[AES256_GCM," value
        ) (lib.attrValues (removeAttrs content [ "sops" ]));
        message = "monad.secrets: ${toString file} holds a value that sops did not encrypt: encrypt it with sops.";
      }
      {
        assertion = lib.all (lib.hasPrefix "age1pq1") (recipients file);
        message = "monad.secrets: ${toString file} lists a key that is not a post-quantum age key, age1pq1: make one with age-keygen.";
      }
      {
        assertion = beyond == [ ];
        message = "monad.secrets: ${toString file} lists a reader beyond the age keys: ${lib.concatStringsSep ", " beyond}; remove it with sops.";
      }
      {
        assertion = file == trial || !lib.elem trialKey (recipients file);
        message = "monad.secrets: ${toString file} lists the key of the VM test, whose private half is in the repo: remove it with sops.";
      }
    ];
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
      "monad.secrets.values.${name}: ${toString value.file} does not list the key of this machine, ${toString cfg.recipient}: enroll the machine from the PC of the owner."
    ) (lib.filterAttrs (_: value: key != null && !listed value) cfg.values);

    assertions = [
      {
        assertion = !(cfg.values ? sops);
        message = "monad.secrets.values.sops: sops names the metadata of a file, not a value: give it another name.";
      }
    ]
    ++ lib.mapAttrsToList (name: value: {
      assertion = config.users.users ? ${value.user};
      message = "monad.secrets.values.${name}: ${value.user} is not an account of this machine.";
    }) cfg.values
    ++ lib.concatMap checkFile files;
  };
}
