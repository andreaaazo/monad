# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, machine, ... }:
let
  inherit (machine { }) config options;

  asked = import ./schema.nix { inherit lib; };

  plan = import ./internal/installation/nix/plan.nix;

  host = (asked options.monad.host.type).fields;

  person = asked options.monad.people.type.nestedTypes.elemType;

  inherit (host.role.fields.workstation.fields)
    disks
    hibernation
    repository
    user
    ;

  inherit (person.fields) git;

  tables =
    path: field:
    lib.optional (field.kind == "table") (lib.concatStringsSep "." path)
    ++ lib.concatLists (
      lib.mapAttrsToList (name: tables (path ++ [ name ])) (field.fields or { })
    );
in
{
  testAsksOnlyWhatAHostFileMaySay = {
    expr = lib.attrNames host;
    expected = [
      "role"
      "stateVersion"
      "timeZone"
    ];
  };

  testAsksAPersonOnlyWhoTheyAre = {
    expr = lib.attrNames person.fields;
    expected = [
      "git"
      "keyboards"
      "sshKeys"
    ];
  };

  testAsksWhoThePersonIsAndWhereTheHostsAre = {
    expr = lib.mapAttrs (_: field: removeAttrs field [ "description" ]) {
      inherit (git.fields) author email;
      inherit repository user;
    };
    expected = {
      author = {
        kind = "text";
        pattern = "[^[:cntrl:][:space:]<>]+( [^[:cntrl:][:space:]<>]+)*";
      };
      email = {
        kind = "text";
        pattern = "[^[:cntrl:][:space:]<>@]+@[^[:cntrl:][:space:]<>@]+";
      };
      repository = {
        kind = "text";
        pattern = "[A-Za-z0-9-]+/[A-Za-z0-9_-]+";
      };
      user = {
        kind = "text";
        pattern = "[a-z_][a-z0-9_-]{0,30}";
      };
    };
  };

  testLeavesTheKeyboardsAndTheKeysUnasked = {
    expr = {
      host = tables [ ] (asked options.monad.host.type);
      person = tables [ ] person;
    };
    expected = {
      host = [ ];
      person = [
        "keyboards"
        "sshKeys"
      ];
    };
  };

  testLetsThePersonLeaveOutTheSecondDisk = {
    expr = {
      bulk = disks.fields.bulk.optional;
      main = disks.fields.main ? optional;
    };
    expected = {
      bulk = true;
      main = false;
    };
  };

  testAsksForAtLeastOneKindOnTheSecondDisk = {
    expr = lib.mapAttrs (_: disk: disk.fields.holds.required) disks.fields;
    expected = {
      bulk = true;
      main = false;
    };
  };

  testOffersTheValuesOfTheSchema = {
    expr = disks.fields.main.fields.type.values;
    expected = [
      "nvme"
      "ssd"
      "hdd"
    ];
  };

  testExplainsEverySetting = {
    expr = lib.mapAttrs (_: field: field.description) {
      inherit (git.fields) author email;
      inherit hibernation repository;
    };
    expected = lib.mapAttrs (_: option: option.description) {
      inherit (options.monad.disks) hibernation;
      inherit (options.monad.home.git) author email;
      repository = options.monad.nix.origin;
    };
  };

  testRefusesATypeItCannotAskFor = {
    expr = asked lib.types.int;
    expectedError = {
      type = "ThrownError";
      msg = "The installer does not know how to ask for";
    };
  };

  testTiesTheCopyToTheRepositoryOfTheHost = {
    expr = (plan config).origin;
    expected = "https://github.com/rossi/hosts.git";
  };

  testPutsTheLogAtTheRootOfThePersistence = {
    expr = (plan config).log;
    expected = "/persist/installer.log";
  };

  testWritesTheKeyWhereTheSecretsReadIt = {
    expr = { inherit ((plan config)) key persistence; };
    expected = {
      key = "/persist/keys/age.txt";
      persistence = "/persist";
    };
  };
}
