# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

_:
let
  changed =
    before: now:
    import ./changed.nix {
      before = builtins.toJSON before;
      kind = "slice";
      now = builtins.toJSON now;
    };
in
{
  testChangedByAnotherDerivation = {
    expr =
      changed
        {
          boot = "boot.drv";
          power = "power.drv";
        }
        {
          boot = "boot.drv";
          power = "other.drv";
        };
    expected = [
      {
        changed = false;
        slice = "boot";
      }
      {
        changed = true;
        slice = "power";
      }
    ];
  };

  testChangedWhenNew = {
    expr = changed { power = "power.drv"; } {
      power = "power.drv";
      renamed = "power.drv";
    };
    expected = [
      {
        changed = false;
        slice = "power";
      }
      {
        changed = true;
        slice = "renamed";
      }
    ];
  };

  testLeavesOutWhatIsGone = {
    expr = changed {
      boot = "boot.drv";
      power = "power.drv";
    } { boot = "boot.drv"; };
    expected = [
      {
        changed = false;
        slice = "boot";
      }
    ];
  };
}
