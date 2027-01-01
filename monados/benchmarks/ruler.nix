# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib }:
let
  root = ../.;

  judges = [
    "history.py"
    "limits.py"
    "losses.py"
  ];

  isFile =
    path:
    lib.path.hasPrefix root path
    && builtins.pathExists path
    && builtins.readFileType path == "regular";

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

  isBelow =
    folders: file:
    lib.any (lib.flip lib.elem folders) (
      lib.init (lib.splitString "/" (lib.path.removePrefix root file))
    );
in
rec {
  kind =
    file:
    if !lib.hasSuffix ".py" (toString file) then
      if isBelow [ "benchmark" "tests" "vm-test" ] file then "machines" else null
    else if
      isBelow [ "benchmark" "benchmarks" ] file && !lib.elem (baseNameOf file) judges
    then
      "measures"
    else
      null;

  files =
    test:
    let
      found = lib.genAttrs [ "machines" "measures" ] (
        wanted: lib.filter (file: kind file == wanted) (reads test)
      );
    in
    lib.mapAttrs (
      wanted: read:
      lib.throwIf (read == [ ])
        "the benchmark ${lib.path.removePrefix root test} names no file of its ${wanted}: those that measure are below a folder benchmark/, its machines there or below vm-test/ or tests/. No change of them would be told"
        read
    ) found;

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
