# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  lib,
  person,
  ...
}:
let
  inherit (config.monad.people.${person}) placeholder sshKeys;

  keys = lib.mapAttrsToList (device: key: "${key} ${device}") sshKeys;
in
{
  assertions = [
    {
      assertion = !placeholder;
      message = "The data of ${person} are invented: write the true ones in people/${person}/person.nix, then remove its line placeholder = true;";
    }
    {
      assertion = keys != [ ];
      message = "Nobody could enter the system in memory: ${person} has no key. Write one in people/${person}/person.nix, as sshKeys.laptop = \"ssh-ed25519 AAAA...\"; with the first two words of the .pub file that ssh-keygen -t ed25519 makes on their PC.";
    }
  ];

  security.sudo.enable = false;

  services.openssh = {
    enable = true;
    authorizedKeysInHomedir = false;
    generateHostKeys = false;
    hostKeys = [
      {
        path = "/run/credentials/@system/ssh.identity";
        type = "ed25519";
      }
    ];
    settings = {
      AllowUsers = [ "root" ];
      ClientAliveCountMax = 3;
      ClientAliveInterval = 15;
      KbdInteractiveAuthentication = false;
      PasswordAuthentication = false;
      PermitRootLogin = "prohibit-password";
    };
  };

  systemd.generators.systemd-ssh-generator = "/dev/null";

  users.users.root.openssh.authorizedKeys = { inherit keys; };
}
