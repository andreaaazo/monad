# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  lib,
  nixosOptionsDoc,
  options,
}:
let
  root = toString ./.. + "/";
in
(nixosOptionsDoc {
  options = { inherit (options) monad; };
  transformOptions =
    option:
    option
    // {
      declarations = map (
        declaration:
        let
          name = lib.removePrefix root (toString declaration);
        in
        {
          inherit name;
          url = "../${name}";
        }
      ) option.declarations;
    };
}).optionsCommonMark
