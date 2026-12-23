# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ evaluate, workstation, ... }: {
  testRefusesALayoutThatCannotBeAName = {
    expr = evaluate { host = workstation { keyboard.layout = "ch-de"; }; };
    expectedError.msg = "monad.host.role.workstation.keyboard.layout' is not of type";
  };
}
