# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

_:
let
  judge =
    green: before: now:
    import ./changed.nix {
      before = builtins.toJSON before;
      green = builtins.toJSON green;
      kind = "slice";
      now = builtins.toJSON now;
    };

  changed = before: now: (judge null before now).list;

  both = {
    boot = "boot.drv";
    power = "power.drv";
  };
in
{
  testReadsEachLine = {
    expr =
      (import ./changed.nix {
        before = "{\"boot\":\"boot.drv\"}\n{\"power\":\"power.drv\"}";
        green = "null";
        kind = "slice";
        now = "{\"power\":\"power.drv\"}\n{}\n{\"boot\":\"other.drv\"}";
      }).list;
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

  testChangedWhenNotGreen = {
    expr = judge {
      host = [ "boot" ];
      slice = [ "power" ];
    } both both;
    expected = {
      doubted = "boot";
      list = [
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
  };

  testDoubtsOnlyWhatIsTheSame = {
    expr =
      (judge {
        host = [ ];
        slice = [ ];
      } both (both // { power = "other.drv"; })).doubted;
    expected = "boot";
  };

  testDoubtsNothingWithNoList = {
    expr = (judge null both both).doubted;
    expected = "";
  };
}
