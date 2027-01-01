# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  alice,
  evaluate,
  example,
  lib,
  machine,
  onEachRole,
  ...
}:
let
  named =
    user:
    evaluate {
      host = example // {
        inherit user;
      };
      settings.monad.people.${user} = alice;
    };
in
{
  testAcceptsANameOf31Characters = {
    expr = named (lib.strings.replicate 31 "a");
    expected = "derivation";
  };

  testRefusesANameOf32Characters = {
    expr = named (lib.strings.replicate 32 "a");
    expectedError.msg = "monad.host.user' is not of type";
  };

  testRefusesACapitalLetter = {
    expr = named "Alice";
    expectedError.msg = "monad.host.user' is not of type";
  };

  testChecksThePasswordOfThePersonBeforeASwitch = {
    expr =
      (machine {
        host = example // {
          user = "bob";
        };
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
    expected = {
      cloud = "!";
      server = "!";
      workstation = "!";
    };
  };

  testGivesThePersonTheSameAccountOnEachRole = {
    expr = onEachRole (
      config:
      lib.filterAttrs
        (
          _: value:
          !lib.elem value [
            null
            false
            ""
            [ ]
            { }
          ]
        )
        (
          removeAttrs config.users.users.alice [
            "openssh"
            "packages"
            "shell"
          ]
        )
    );
    expected =
      let
        account = {
          autoSubUidGidRange = true;
          createHome = true;
          enable = true;
          extraGroups = [ "wheel" ];
          group = "users";
          hashedPasswordFile = "/persist/passwords/alice";
          home = "/home/alice";
          homeMode = "700";
          isNormalUser = true;
          name = "alice";
          uid = 1000;
          useDefaultShell = true;
        };
      in
      {
        cloud = account;
        server = account;
        workstation = account;
      };
  };

  testMakesRootOfThePersonAloneWithTheirPassword = {
    expr = onEachRole (config: {
      groups = lib.attrNames (
        lib.filterAttrs (_: group: lib.elem "alice" group.members) config.users.groups
      );
      nix = config.nix.settings.trusted-users;
      noPassword = lib.filter (
        rule: lib.any (command: lib.elem "NOPASSWD" command.options) rule.commands
      ) config.security.sudo-rs.extraRules;
      wheel = config.users.groups.wheel.members;
    });
    expected =
      let
        thePerson = {
          groups = [ "wheel" ];
          nix = [ "root" ];
          noPassword = [ ];
          wheel = [ "alice" ];
        };
      in
      {
        cloud = thePerson;
        server = thePerson;
        workstation = thePerson;
      };
  };

  testGivesPrivilegesToTheseProgramsAlone = {
    expr = onEachRole (
      config:
      lib.mapAttrs (_: program: {
        inherit (program)
          capabilities
          group
          owner
          permissions
          setgid
          setuid
          ;
      }) (lib.filterAttrs (_: program: program.enable) config.security.wrappers)
    );
    expected =
      let
        asRoot = {
          capabilities = "";
          group = "root";
          owner = "root";
          permissions = "u+rx,g+x,o+x";
          setgid = false;
          setuid = true;
        };
        ofWheel = asRoot // {
          group = "wheel";
          permissions = "u+rx,g+x";
        };
        withOne =
          capability:
          asRoot
          // {
            capabilities = "${capability}+ep";
            setuid = false;
          };
        everywhere = {
          newgidmap = withOne "cap_setgid";
          newuidmap = withOne "cap_setuid";
          sudo = ofWheel;
          sudoedit = ofWheel;
          unix_chkpwd = asRoot;
        };
      in
      {
        cloud = everywhere;
        server = everywhere;
        workstation = everywhere // {
          fusermount3 = asRoot;
        };
      };
  };

  testLetsNobodyInWithoutAPassword = {
    expr = onEachRole (config: {
      emptyPassword = lib.attrNames (
        lib.filterAttrs (
          _: service:
          service.enable
          && lib.any (line: lib.hasPrefix "auth" line && lib.hasInfix "nullok" line) (
            lib.splitString "\n" service.text
          )
        ) config.security.pam.services
      );
      inherit (config.services.getty) autologinUser;
    });
    expected =
      let
        nobody = {
          autologinUser = null;
          emptyPassword = [ ];
        };
      in
      {
        cloud = nobody;
        server = nobody;
        workstation = nobody;
      };
  };

  testTakesTheLastLoginAwayFromNobody = {
    expr = onEachRole (
      { security, systemd, ... }: {
        console = security.pam.services.login.lastlog.enable;
        takesItAway = systemd.services ? lastlog2-import;
      }
    );
    expected =
      let
        left = {
          console = false;
          takesItAway = false;
        };
      in
      {
        cloud = left;
        server = left;
        workstation = left;
      };
  };

  testNeedsPersistence = {
    expr = evaluate { settings.monad.persistence.enable = lib.mkForce false; };
    expectedError.msg = "monad.users reads the password hash under monad.persistence.root";
  };
}
