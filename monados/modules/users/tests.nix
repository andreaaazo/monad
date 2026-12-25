# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  alice,
  evaluate,
  example,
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

  onEachRole =
    see:
    lib.mapAttrs (_: changes: see (machine changes).config) {
      server = {
        host = example // {
          role.server.user = "alice";
        };
        settings.fileSystems."/persist" = {
          device = "/dev/disk/by-id/example";
          fsType = "ext4";
        };
      };
      workstation = { };
    };

  both = expected: {
    server = expected;
    workstation = expected;
  };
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
    expr = onEachRole (config: config.users.users.root.hashedPassword);
    expected = both "!";
  };

  testLetsOnlyWheelStartSudo = {
    expr = onEachRole (
      config:
      lib.mapAttrs (_: program: { inherit (program) group permissions; }) {
        inherit (config.security.wrappers) sudo sudoedit;
      }
    );
    expected = both {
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
    expr = onEachRole (
      config:
      lib.attrNames (
        lib.filterAttrs (_: program: program.enable) config.security.wrappers
      )
    );
    expected =
      let
        everywhere = [
          "mount"
          "newgidmap"
          "newuidmap"
          "sudo"
          "sudoedit"
          "umount"
          "unix_chkpwd"
        ];
      in
      {
        server = everywhere;
        workstation = [ "fusermount3" ] ++ everywhere;
      };
  };

  testRefusesAnEmptyPasswordInEveryService = {
    expr = onEachRole (
      config:
      lib.attrNames (
        lib.filterAttrs (
          _: service: service.allowNullPassword
        ) config.security.pam.services
      )
    );
    expected = both [ ];
  };

  testNeedsPersistence = {
    expr = evaluate { settings.monad.persistence.enable = lib.mkForce false; };
    expectedError.msg = "monad.users reads the password hash under monad.persistence.root";
  };
}
