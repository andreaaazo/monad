# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  lib,
  elsewhere ? [ ],
  notYet ? [ "server" ],
}:
let
  group =
    options:
    lib.mapAttrs (_: field) (
      removeAttrs options [
        "_module"
        "facter"
        "name"
        "placeholder"
        "recipient"
      ]
    );

  field =
    option:
    if lib.isOption option then
      describe option.type // { description = option.description or ""; }
    else
      {
        kind = "group";
        fields = group option;
      };

  describe =
    type:
    let
      element = describe type.nestedTypes.elemType;
    in
    if type.name == "submodule" then
      {
        kind = "group";
        fields = group (type.getSubOptions [ ]);
      }
    else if type.name == "attrTag" then
      {
        kind = "variant";
        fields = lib.mapAttrs (_: field) (
          removeAttrs type.functor.payload.tags (elsewhere ++ notYet)
        );
        notYet = lib.filter (tag: type.functor.payload.tags ? ${tag}) notYet;
      }
    else if type.name == "nullOr" then
      element // { optional = true; }
    else if
      type.name == "positiveInt" || type.name == "listOf" && element.kind == "group"
    then
      { kind = "worked"; }
    else if type.name == "listOf" then
      {
        inherit (element) values;
        kind = "list";
        required = lib.hasPrefix "non-empty" type.description;
      }
    else if type.name == "enum" then
      {
        inherit (type.functor.payload) values;
        kind = "choice";
      }
    else if type.name == "attrsOf" then
      { kind = "table"; }
    else if type.name == "bool" then
      { kind = "switch"; }
    else if type.name == "str" || lib.hasPrefix "strMatching" type.name then
      {
        kind = "text";
        pattern = type.functor.payload.pattern or "";
      }
    else
      throw "The installer does not know how to ask for ${type.description}: add it to installer/program/schema.nix.";
in
describe
