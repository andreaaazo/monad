# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  evaluate,
  lib,
  machine,
  ...
}:
{
  testKeepsTheJournalWithinItsLimits = {
    expr =
      (machine { settings.monad.journal.enable = true; })
      .config.services.journald.settings.Journal;
    expected = {
      Audit = "keep";
      MaxFileSec = "7day";
      MaxRetentionSec = "90day";
      SplitMode = "none";
      Storage = "persistent";
      SystemMaxUse = "1G";
    };
  };

  testLeavesTheJournalOfAWorkstationOnTheDisk = {
    expr = (machine { }).config.services.journald.settings.Journal;
    expected.Audit = "keep";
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
