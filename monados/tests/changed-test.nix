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
  testReadsEachLine = {
    expr = import ./changed.nix {
      before = "{\"boot\":\"boot.drv\"}\n{\"power\":\"power.drv\"}";
      kind = "slice";
      now = "{\"power\":\"power.drv\"}\n{}\n{\"boot\":\"other.drv\"}";
    };
    expected = [
      {
        changed = true;
        slice = "boot";
      }
      {
        changed = false;
        slice = "power";
      }
    ];
  };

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
