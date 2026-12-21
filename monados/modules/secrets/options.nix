# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }: {
  options.monad.secrets = {
    enable = lib.mkEnableOption "the secrets of the repo, encrypted with sops, which this machine decrypts with its own age key";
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
  };
}
