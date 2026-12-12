# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ evaluate, example, ... }: {
  testExampleEvaluates = {
    expr = evaluate { };
    expected = "derivation";
  };

  testRefusesAnUnknownField = {
    expr = evaluate {
      host = example // {
        desktop = "gnome";
      };
    };
    expectedError.msg = "The option `monad.host.desktop' does not exist";
  };

  testRefusesANameInTheHostFile = {
    expr = evaluate {
      host = example // {
        name = "example";
      };
    };
    expectedError.msg = "monad.host.name' is defined multiple times";
  };

  testRefusesAStateVersionNewerThanNixpkgs = {
    expr = evaluate {
      host = example // {
        stateVersion = "99.11";
      };
    };
    expectedError.msg = "monad.host.stateVersion is 99.11, newer than the pinned nixpkgs";
  };

  testRefusesATimeZoneWithoutItsArea = {
    expr = evaluate {
      host = example // {
        timeZone = "Zurich";
      };
    };
    expectedError.msg = "monad.host.timeZone' is not of type";
  };
}
