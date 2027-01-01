# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib, ... }:
let
  cfg = config.monad.nix;

  copy =
    place: path:
    if builtins.pathExists path then
      { source = builtins.path { inherit path; }; }
    else
      throw "monad.nix.part: the folder of this machine has no ${place}, which it carries to update alone. For flake.lock, run in that folder: nix flake lock path:.";

  write = value: { text = lib.generators.toPretty { } value + "\n"; };

  read =
    person:
    if cfg.part.fields == null then person else lib.getAttrs cfg.part.fields person;

  contents = lib.mapAttrs (_: text: { inherit text; }) cfg.part.contents;

  hosts = lib.mapAttrs' (name: file: {
    name = "hosts/${name}/host.nix";
    value = write (import file);
  }) cfg.part.hosts;

  people = lib.mapAttrs' (name: file: {
    name = "people/${name}/person.nix";
    value = write (read (import file));
  }) cfg.part.people;
in
{
  config = lib.mkIf cfg.enable {
    environment.etc = lib.mapAttrs' (place: entry: {
      name = "monad/${place}";
      value = entry // {
        mode = "0444";
      };
    }) (lib.mapAttrs copy cfg.part.files // contents // hosts // people);
  };
}
