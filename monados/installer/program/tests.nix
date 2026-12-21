# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, machine, ... }:
let
  inherit (machine { }) config options;

  asked = import ./schema.nix { inherit lib; };

  plan = import ./internal/installation/nix/plan.nix;

  host = (asked options.monad.host.type).fields;

  inherit (host.role.fields.workstation.fields) disks hibernation;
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
    expr = hibernation.description == options.monad.disks.hibernation.description;
    expected = true;
  };

  testRefusesATypeItCannotAskFor = {
    expr = asked lib.types.int;
    expectedError = {
      type = "ThrownError";
      msg = "The installer does not know how to ask for";
    };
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
