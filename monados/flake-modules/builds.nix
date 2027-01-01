# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  flake-parts-lib,
  lib,
  withSystem,
  ...
}:
let
  inherit (lib) mkOption types;
in
{
  options.perSystem = flake-parts-lib.mkPerSystemOption {
    options.builds = mkOption {
      type = types.lazyAttrsOf (
        types.submodule {
          options = {
            build = mkOption {
              type = types.package;
              description = "What is built: it ends only when its tests pass.";
            };

            fault = mkOption {
              type = types.strMatching "[^[:space:]][^\n]*";
              description = "What is wrong when it does not build, on one line: the unit tests end with it.";
              example = "a disk that does not read passes for a blank one";
            };
          };
        }
      );
      default = { };
      description = "What the unit tests build, each by the name of its package. One added here runs with no other list to change, and a broken one hides no other.";
    };
  };

  config = {
    flake.lib.builds = import ../tests/builds.nix {
      inherit lib;
      builds = withSystem "x86_64-linux" ({ config, ... }: config.builds);
    };

    perSystem = { config, ... }: {
      packages = lib.mapAttrs (_: test: test.build) config.builds;
    };
  };
}
