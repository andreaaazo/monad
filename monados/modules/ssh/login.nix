# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.ssh;

  inherit (config.monad) users;
in
{
  config = lib.mkIf cfg.enable {
    assertions = [
      {
        assertion = users.enable;
        message = "monad.ssh lets in the person of monad.users: enable monad.users.";
      }
      {
        assertion = cfg.keys != { };
        message = "monad.ssh lets nobody in: ${users.name} has no key. Write one in people/${users.name}/person.nix, as sshKeys.laptop = \"ssh-ed25519 AAAA...\"; with the first two words of the .pub file that ssh-keygen -t ed25519 makes on their PC.";
      }
    ];

    services.openssh = {
      enable = true;
      authorizedKeysInHomedir = false;
      settings = {
        AllowUsers = [ users.name ];
        KbdInteractiveAuthentication = false;
        PasswordAuthentication = false;
      };
    };

    systemd.generators.systemd-ssh-generator = "/dev/null";

    users.users.${users.name}.openssh.authorizedKeys.keys = lib.attrValues cfg.keys;
  };
}
