# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, options, ... }: {
  options.monad.people = lib.mkOption {
    type = lib.types.attrsOf (
      lib.types.submodule {
        options = {
          git = {
            author = lib.mkOption {
              inherit (options.monad.home.git.author) type description;
            };
            email = lib.mkOption {
              inherit (options.monad.home.git.email) type description;
            };
          };
          keyboards = lib.mkOption {
            inherit (options.monad.home.keyboards) type description;
          };
          sshKeys = lib.mkOption { inherit (options.monad.ssh.keys) type description; };
        };
      }
    );
  };
}
