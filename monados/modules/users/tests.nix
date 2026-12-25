# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  alice,
  evaluate,
  lib,
  machine,
  workstation,
  ...
}:
let
  named =
    user:
    evaluate {
      host = workstation { inherit user; };
      settings.monad.people.${user} = alice;
    };

  inherit (machine { }) config;
in
{
  testAcceptsANameOf31Characters = {
    expr = named (lib.strings.replicate 31 "a");
    expected = "derivation";
  };

  testRefusesANameOf32Characters = {
    expr = named (lib.strings.replicate 32 "a");
    expectedError.msg = "monad.host.role.workstation.user' is not of type";
  };

  testRefusesACapitalLetter = {
    expr = named "Alice";
    expectedError.msg = "monad.host.role.workstation.user' is not of type";
  };

  testChecksThePasswordOfThePersonBeforeASwitch = {
    expr =
      (machine {
        host = workstation { user = "bob"; };
        settings.monad.people.bob = alice;
      }).config.system.preSwitchChecks.users;
    expected = import ./password.nix {
      file = "/persist/passwords/bob";
      name = "bob";
      inherit lib;
    };
  };

  testLocksRoot = {
    expr = config.users.users.root.hashedPassword;
    expected = "!";
  };

  testLetsOnlyWheelStartSudo = {
    expr = lib.mapAttrs (_: program: { inherit (program) group permissions; }) {
      inherit (config.security.wrappers) sudo sudoedit;
    };
    expected = {
      sudo = {
        group = "wheel";
        permissions = "u+rx,g+x";
      };
      sudoedit = {
        group = "wheel";
        permissions = "u+rx,g+x";
      };
    };
  };

  testGivesPrivilegesToTheseProgramsAlone = {
    expr = lib.attrNames (
      lib.filterAttrs (_: program: program.enable) config.security.wrappers
    );
    expected = [
      "fusermount3"
      "mount"
      "newgidmap"
      "newuidmap"
      "sudo"
      "sudoedit"
      "umount"
      "unix_chkpwd"
    ];
  };

  testRefusesAnEmptyPasswordInEveryService = {
    expr = lib.attrNames (
      lib.filterAttrs (
        _: service: service.allowNullPassword
      ) config.security.pam.services
    );
    expected = [ ];
  };

  testNeedsPersistence = {
    expr = evaluate { settings.monad.persistence.enable = lib.mkForce false; };
    expectedError.msg = "monad.users reads the password hash under monad.persistence.root";
  };
}
