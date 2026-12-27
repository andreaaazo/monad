# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  callPackage,
  runCommand,
  testers,
}:
let
  sourceOf =
    bytes:
    runCommand "source" { } ''
      mkdir --parents "$out/notes/images"
      echo text >"$out/.hidden"
      truncate --size=${toString (bytes - 5)} "$out/notes/images/large"
    '';

  copyOf = source: callPackage ./repository.nix { inherit source; };

  largest = sourceOf 67108864;

  refused = testers.testBuildFailure (copyOf (sourceOf 67108865));
in
runCommand "test-installer-repository" { } ''
  diff --recursive ${largest} ${copyOf largest}
  [[ $(<${refused}/testBuildFailure.exit) == 1 ]]
  for said in \
    'holds 67108865 bytes, and the ISO carries 64 MiB at most' \
    ./notes/images \
    'leaves by * export-ignore in a .gitattributes of its own, once committed' \
    'with exportIgnore=1 in a git+file: one: task iso:build'; do
    grep --fixed-strings "$said" ${refused}/testBuildFailure.log
  done
  touch "$out"
''
