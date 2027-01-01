# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }: {
  options.monad.secrets = {
    enable = lib.mkEnableOption "the secrets of the people in the folder of the owner, encrypted with sops, which this machine decrypts with its own age key";
    keyFile = lib.mkOption {
      type = lib.types.pathWith {
        absolute = true;
        inStore = false;
      };
      readOnly = true;
      default = "${config.monad.persistence.root}/keys/age.txt";
      defaultText = lib.literalExpression ''"''${config.monad.persistence.root}/keys/age.txt"'';
      description = "Where sops-nix reads the age key of this machine: a post-quantum key under the persistence root, readable by root only, which the installer writes.";
    };
    recipient = lib.mkOption {
      type = lib.types.nullOr lib.types.path // {
        emptyValue = { };
      };
      description = "Path of `key.pub`, the public age key of this machine, which does not exist before its install; `null` for a machine that is never installed. A file that is not one line with one post-quantum key, `age1pq1`, stops the evaluation.";
    };
    values = lib.mkOption {
      type = lib.types.attrsOf (
        lib.types.submodule (
          { name, ... }: {
            options = {
              file = lib.mkOption {
                type = lib.types.path;
                description = "The file, encrypted with sops as JSON, that holds the value under its name. It lies in the folder of a person in `people/`, whose `owner.pub` says who owns it.";
              };
              user = lib.mkOption {
                type = lib.types.str;
                description = "The account that reads the value.";
              };
              path = lib.mkOption {
                type = lib.types.pathWith {
                  absolute = true;
                  inStore = false;
                };
                readOnly = true;
                default = "/run/secrets/${name}";
                defaultText = lib.literalExpression ''"/run/secrets/''${name}"'';
                description = "Where the value is, readable by `user` alone, once this machine decrypts it. A service that reads it starts only when it exists, with `ConditionPathExists=` and `After=sops-install-secrets.service`.";
              };
            };
          }
        )
      );
      default = { };
      description = "The values this machine decrypts, by name. One is declared only when its file lists the key at `recipient`; when that key exists and the file does not list it, the evaluation warns. With one declared, the machine compares its own key with `recipient` at each start and before each switch: another key skips the values and warns, until a release declares it; a missing or damaged key fails their unit and refuses the switch.";
    };
  };
}
