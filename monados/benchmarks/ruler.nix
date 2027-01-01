# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib }:
let
  judges = [
    "history.py"
    "limits.py"
    "losses.py"
  ];

  isFile =
    path: builtins.pathExists path && builtins.readFileType path == "regular";

  named =
    file:
    lib.filter isFile (
      map (found: dirOf file + "/${lib.head found}") (
        lib.filter lib.isList (
          builtins.split "(\\.\\.?/[A-Za-z0-9_./-]*[A-Za-z0-9_-])" (
            builtins.readFile file
          )
        )
      )
    );

  entry = path: {
    key = toString path;
    inherit path;
  };

  reads =
    test:
    map (found: found.path) (
      builtins.genericClosure {
        startSet = [ (entry test) ];
        operator =
          { key, path }:
          map entry (lib.optionals (lib.hasSuffix ".nix" key) (named path));
      }
    );

  isPython = file: lib.hasSuffix ".py" (toString file);

  folder = file: baseNameOf (dirOf file);

  isMachine =
    file:
    !isPython file
    && lib.elem (folder file) [
      "benchmark"
      "tests"
      "vm-test"
    ];

  isMeasure =
    file:
    isPython file
    && lib.elem (folder file) [
      "benchmark"
      "benchmarks"
    ]
    && !lib.elem (baseNameOf file) judges;
in
rec {
  files = test: {
    machines = lib.filter isMachine (reads test);
    measures = lib.filter isMeasure (reads test);
  };

  hashes =
    test:
    lib.mapAttrs (
      _: read:
      lib.substring 0 12 (
        builtins.hashString "sha256" (
          lib.concatMapStrings (builtins.hashFile "sha256") read
        )
      )
    ) (files test);
}
