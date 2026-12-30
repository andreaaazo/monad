# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  before,
  green,
  kind,
  now,
}:
let
  read =
    lines:
    builtins.foldl' (known: line: known // builtins.fromJSON line) { } (
      builtins.filter (line: builtins.isString line && line != "") (
        builtins.split "\n" lines
      )
    );

  known = read before;
  tests = read now;
  passed = builtins.fromJSON green;

  same = name: (known.${name} or null) == tests.${name};
  isGreen = name: passed == null || builtins.elem name passed.${kind};

  names = builtins.attrNames tests;
in
{
  doubted = builtins.concatStringsSep "\n" (
    builtins.filter (name: same name && !isGreen name) names
  );
  list = map (name: {
    changed = !(same name && isGreen name);
    ${kind} = name;
  }) names;
}
