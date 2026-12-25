# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  alice,
  evaluate,
  example,
  lib,
  machine,
  ...
}:
let
  key =
    letter:
    "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAI${lib.strings.replicate 43 letter}";

  laptop = key "A";

  desk = key "B";

  serverOf = server: {
    host = example // {
      role = { inherit server; };
    };
    settings = {
      boot.loader.grub.enable = false;
      fileSystems = lib.genAttrs [ "/" "/persist" ] (_: {
        device = "/dev/disk/by-id/example";
        fsType = "ext4";
      });
    };
  };

  server =
    keys: changes:
    lib.recursiveUpdate (
      serverOf { user = "alice"; }
      // {
        person = alice // {
          sshKeys = keys;
        };
      }
    ) changes;

  written = line: evaluate (server { laptop = line; } { });

  notAKey = "sshKeys.laptop' is not of type|monad.ssh.keys.laptop' is not of type";

  whole = machine (server { inherit desk laptop; } { });

  inherit (whole.config)
    services
    system
    systemd
    users
    ;
in
{
  testRefusesAServerThatNamesNobody = {
    expr = evaluate (serverOf { });
    expectedError.msg = "monad.host.role.server.user' was accessed but has no value defined";
  };

  testRefusesAServerWhosePersonHasNoFolder = {
    expr = evaluate (serverOf {
      user = "alic";
    });
    expectedError.msg = "monad.host.role.server.user' is not of type .name of a folder of people/";
  };

  testRefusesAPersonWithNoKey = {
    expr = evaluate (server { } { });
    expectedError.msg = "monad.ssh lets nobody in: alice has no key. Write one in sshKeys of their person.nix";
  };

  testRefusesAPersonWhoLeavesTheirKeysOut = {
    expr = evaluate (
      serverOf { user = "alice"; } // { person = removeAttrs alice [ "sshKeys" ]; }
    );
    expectedError.msg = "monad.people.alice.sshKeys' was accessed but has no value defined";
  };

  testAcceptsOneKeyOfEveryCharacter = {
    expr = written "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIP+/09AZaz${lib.strings.replicate 34 "A"}";
    expected = "derivation";
  };

  testRefusesAKeyOfAnotherType = {
    expr = written "ssh-rsa AAAAB3NzaC1yc2EAAAADAQABAAABAQ${lib.strings.replicate 338 "A"}==";
    expectedError.msg = notAKey;
  };

  testRefusesAKeyWithAComment = {
    expr = written "${laptop} alice@laptop";
    expectedError.msg = notAKey;
  };

  testRefusesAKeyWithAnOption = {
    expr = written "cert-authority ${laptop}";
    expectedError.msg = notAKey;
  };

  testRefusesALineOfTheRightLengthThatIsNoKey = {
    expr = written (key "Q");
    expectedError.msg = notAKey;
  };

  testRefusesAKeyCutShort = {
    expr = written (lib.removeSuffix "A" laptop);
    expectedError.msg = notAKey;
  };

  testRefusesAKeyTooLong = {
    expr = written "${laptop}A";
    expectedError.msg = notAKey;
  };

  testRefusesAPrivateKey = {
    expr = written "-----BEGIN OPENSSH PRIVATE KEY-----";
    expectedError.msg = notAKey;
  };

  testNeedsPersistence = {
    expr = evaluate (
      server { inherit laptop; } {
        settings.monad.persistence.enable = lib.mkForce false;
      }
    );
    expectedError.msg = "monad.ssh reads the key of this machine under monad.persistence.root";
  };

  testNeedsThePerson = {
    expr = evaluate (
      server { inherit laptop; } { settings.monad.users.enable = lib.mkForce false; }
    );
    expectedError.msg = "monad.ssh lets in the person of monad.users: enable monad.users";
  };

  testNeedsTheNetwork = {
    expr = evaluate (
      server { inherit laptop; } {
        settings = {
          monad.network.enable = lib.mkForce false;
          networking.nftables.enable = true;
        };
      }
    );
    expectedError.msg = "monad.ssh answers only the clients that monad.network lets through: enable monad.network";
  };

  testCountsTheClientsOfTheInternetByTheirNetwork = {
    expr =
      (machine (
        server { inherit laptop; } {
          settings.monad.network.clients = lib.mkForce "anywhere";
        }
      )).config.services.openssh.settings.PerSourceNetBlockSize;
    expected = "32:64";
  };

  testRefusesToMoveTheKeyOfTheMachine = {
    expr =
      (machine (
        server { inherit laptop; } { settings.monad.ssh.hostKey = "/elsewhere"; }
      )).config.monad.ssh.hostKey;
    expectedError.msg = "monad.ssh.hostKey' is read-only";
  };

  testChecksTheKeyOfTheMachineBeforeASwitch = {
    expr = system.preSwitchChecks.ssh;
    expected = import ./key.nix {
      inherit lib;
      inherit (whole) pkgs;
      file = "/persist/keys/ssh_host_ed25519_key";
      openssh = services.openssh.package;
    };
  };

  testTakesTheKeysOfNobodyElse = {
    expr =
      let
        inherit
          ((machine (
            server { inherit laptop; } {
              settings.monad.people = lib.genAttrs [ "aaron" "zoe" ] (
                _: alice // { sshKeys = { inherit desk; }; }
              );
            }
          )).config.monad
          )
          ssh
          users
          ;
      in
      {
        inherit (ssh) keys;
        inherit (users) name;
      };
    expected = {
      keys = { inherit laptop; };
      name = "alice";
    };
  };

  testLetsInThePersonOfTheHostAlone = {
    expr = {
      inherit (services.openssh) authorizedKeysInHomedir enable generateHostKeys;
      inherit (services.openssh.settings)
        AllowUsers
        KbdInteractiveAuthentication
        PasswordAuthentication
        PerSourceMaxStartups
        ;
      byNetwork = services.openssh.settings ? PerSourceNetBlockSize;
      generator = systemd.generators.systemd-ssh-generator;
      hostKeys = map (key: "${key.type} ${key.path}") services.openssh.hostKeys;
      keys = lib.filterAttrs (_: keys: keys != [ ]) (
        lib.mapAttrs (_: user: user.openssh.authorizedKeys.keys) users.users
      );
    };
    expected = {
      AllowUsers = [ "alice" ];
      KbdInteractiveAuthentication = false;
      PasswordAuthentication = false;
      PerSourceMaxStartups = 4;
      authorizedKeysInHomedir = false;
      byNetwork = false;
      enable = true;
      generateHostKeys = false;
      generator = "/dev/null";
      hostKeys = [ "ed25519 /persist/keys/ssh_host_ed25519_key" ];
      keys.alice = [
        desk
        laptop
      ];
    };
  };
}
