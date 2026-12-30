# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  alice,
  inMemory,
  keyed,
  ...
}:
let
  key = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIHBsYWNlaG9sZGVyOiBub2JvZHkgaGFzIHRoaXMga2V5";

  system = inMemory "alice" {
    alice = keyed;
    luke = alice // {
      sshKeys.laptop = key;
    };
  };

  inherit (system) config;
in
{
  testLetsInTheOwnerAloneByKeyAlone = {
    expr = {
      inherit (config.services.openssh)
        authorizedKeysInHomedir
        generateHostKeys
        hostKeys
        startWhenNeeded
        ;
      inherit (config.services.openssh.settings)
        AllowUsers
        KbdInteractiveAuthentication
        PasswordAuthentication
        PermitRootLogin
        ;
      inherit (config.systemd.generators) systemd-ssh-generator;
      keys = config.users.users.root.openssh.authorizedKeys;
      firewall = {
        inherit (config.networking.firewall)
          allowedTCPPortRanges
          allowedTCPPorts
          allowedUDPPortRanges
          allowedUDPPorts
          enable
          ;
      };
      root = {
        inherit (config.users.users.root)
          hashedPassword
          hashedPasswordFile
          initialHashedPassword
          initialPassword
          password
          ;
      };
    };
    expected = {
      AllowUsers = [ "root" ];
      KbdInteractiveAuthentication = false;
      PasswordAuthentication = false;
      PermitRootLogin = "prohibit-password";
      authorizedKeysInHomedir = false;
      generateHostKeys = false;
      hostKeys = [
        {
          path = "/run/credentials/@system/ssh.identity";
          type = "ed25519";
        }
      ];
      keys = {
        keyFiles = [ ];
        keys = [ keyed.sshKeys.laptop ];
      };
      firewall = {
        allowedTCPPortRanges = [ ];
        allowedTCPPorts = [ 22 ];
        allowedUDPPortRanges = [ ];
        allowedUDPPorts = [ ];
        enable = true;
      };
      root = {
        hashedPassword = null;
        hashedPasswordFile = null;
        initialHashedPassword = null;
        initialPassword = null;
        password = null;
      };
      startWhenNeeded = false;
      systemd-ssh-generator = "/dev/null";
    };
  };

  testRefusesAnOwnerWithNoKey = {
    expr = (inMemory "alice" { inherit alice; }).config.system.build.toplevel.type;
    expectedError.msg = "Nobody could enter the system in memory: alice has no key";
  };

  testSpeaksOnTheScreenAndOnTheSerialLine = {
    expr = builtins.filter (
      parameter: builtins.match "console=.*" parameter != null
    ) config.boot.kernelParams;
    expected = [
      "console=ttyS0"
      "console=tty0"
    ];
  };
}
