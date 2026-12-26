# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  alice,
  evaluate,
  lib,
  machine,
  serverHost,
  ...
}:
let
  key =
    letter:
    "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAI${lib.strings.replicate 43 letter}";

  laptop = key "A";

  desk = key "B";

  server =
    keys: changes:
    lib.recursiveUpdate {
      host = serverHost { };
      person = alice // {
        sshKeys = keys;
      };
    } changes;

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
    expr = evaluate {
      host.role.server = removeAttrs (serverHost { }).role.server [ "user" ];
    };
    expectedError.msg = "monad.host.role.server.user' was accessed but has no value defined";
  };

  testRefusesAServerWhosePersonHasNoFolder = {
    expr = evaluate { host = serverHost { user = "alic"; }; };
    expectedError.msg = "monad.host.role.server.user' is not of type .name of a folder of people/, which holds their person.nix, written as people/luke/person.nix";
  };

  testRefusesAPersonWithNoKey = {
    expr = evaluate (server { } { });
    expectedError.msg = "monad.ssh lets nobody in: alice has no key. Write one in people/alice/person.nix, as sshKeys.laptop = \"ssh-ed25519 ";
  };

  testRefusesAPersonWhoLeavesTheirKeysOut = {
    expr = evaluate {
      host = serverHost { };
      person = removeAttrs alice [ "sshKeys" ];
    };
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
          (machine (
            server { inherit laptop; } {
              settings.monad.people = lib.genAttrs [ "aaron" "zoe" ] (
                _: alice // { sshKeys = { inherit desk; }; }
              );
            }
          ))
          config
          ;
      in
      {
        inherit (config.monad.ssh) keys;
        inherit (config.monad.users) name;
        letsIn = config.users.users.alice.openssh.authorizedKeys.keys;
      };
    expected = {
      keys = { inherit laptop; };
      letsIn = [ laptop ];
      name = "alice";
    };
  };

  testShowsWhoTheMachineIsOnItsScreenAlone = {
    expr = {
      inherit (whole.config.environment.etc."issue.d/addresses.issue") text;
      banner = services.openssh.settings.Banner;
      cards = lib.hasInfix ''ATTR{type}=="1", ENV{DEVTYPE}!="wlan", RUN+='' services.udev.extraRules;
      names = lib.hasInfix ''$name $attr{address}"'' services.udev.extraRules;
      ends = lib.hasPrefix "-" systemd.services.sshd.serviceConfig.ExecStartPost;
      elsewhere = lib.filter (lib.hasPrefix "issue") (
        lib.attrNames (machine { }).config.environment.etc
      );
    };
    expected = {
      text = "Other machines reach this one by ssh, at these addresses once a cable is in:\n\\a\n";
      banner = null;
      cards = true;
      names = true;
      ends = true;
      elsewhere = [ "issue" ];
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
