# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  evaluate,
  lib,
  onEachRole,
  ...
}:
{
  testKeepsTheJournalOfAServerWithinItsLimits = {
    expr = onEachRole (config: config.services.journald.settings.Journal);
    expected =
      let
        server = {
          Audit = "keep";
          MaxFileSec = "7day";
          MaxRetentionSec = "90day";
          SplitMode = "none";
          Storage = "persistent";
          SystemMaxUse = "1G";
        };
      in
      {
        inherit server;
        cloud = server;
        workstation.Audit = "keep";
      };
  };

  testKeepsNoOtherRecordOfWhoEnters = {
    expr = onEachRole (
      config: config.systemd.tmpfiles.settings.monad-journal or { }
    );
    expected =
      let
        line = type: {
          inherit type;
          age = "-";
          argument = "";
          group = "-";
          mode = "-";
          user = "-";
        };
        gone = {
          "L?" = line "L?";
          r = line "r";
        };
        none = {
          "/var/log/btmp" = gone;
          "/var/log/wtmp" = gone;
        };
      in
      {
        cloud = none;
        server = none;
        workstation = { };
      };
  };

  testNeedsPersistence = {
    expr = evaluate {
      settings.monad = {
        journal.enable = true;
        persistence.enable = lib.mkForce false;
      };
    };
    expectedError.msg = "monad.journal keeps the journal under monad.persistence.root: enable monad.persistence";
  };
}
