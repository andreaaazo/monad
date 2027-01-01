# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  flake-parts-lib,
  lib,
  withSystem,
  ...
}:
let
  inherit (lib) mkOption types;
in
{
  options.perSystem = flake-parts-lib.mkPerSystemOption (
    { pkgs, ... }: {
      options.builds = mkOption {
        type = types.lazyAttrsOf (
          types.submodule (
            { config, ... }: {
              options = {
                arguments = mkOption {
                  type = types.lazyAttrsOf types.raw;
                  default = { };
                  description = "What `file` takes beyond the packages and the `lib` of nixpkgs.";
                };

                build = mkOption {
                  type = types.package;
                  description = "What is built: it ends only when its tests pass. `file` gives it, or it is set here, never both.";
                };

                fault = mkOption {
                  type = types.strMatching "[^[:space:]][^\n]*";
                  description = "What is wrong when it does not build, on one line: the unit tests end with it.";
                  example = "a disk that does not read passes for a blank one";
                };

                file = mkOption {
                  type = types.nullOr types.path;
                  default = null;
                  description = "The file that gives the build, called with `arguments`. A `*-test.nix` that no build and no test in Nix names is refused.";
                };
              };

              config = lib.mkIf (config.file != null) {
                build = pkgs.callPackage config.file config.arguments;
              };
            }
          )
        );
        default = { };
        description = "What the unit tests build, each by the name of its package. One added here runs with no other list to change, and a broken one hides no other.";
      };
    }
  );

  config = {
    flake.lib.builds = import ../tests/builds.nix {
      inherit lib;
      builds = withSystem (lib.head config.systems) ({ config, ... }: config.builds);
    };

    perSystem = { config, ... }: {
      packages = lib.mapAttrs (_: test: test.build) config.builds;
    };
  };
}
