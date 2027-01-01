# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  copyOf,
  inMemory,
  inputs,
  isoOf,
  lib,
  offline,
  secretsOf,
  ...
}:
let
  namesIn =
    folder:
    lib.optionals (builtins.pathExists folder) (
      lib.attrNames (
        lib.filterAttrs (_: type: type == "directory") (builtins.readDir folder)
      )
    );

  peopleOf =
    folder:
    lib.genAttrs (namesIn (folder + "/people")) (
      name:
      let
        file = folder + "/people/${name}/person.nix";
      in
      {
        _file = toString file;
        monad.people.${name} = import file;
      }
    );

  filesOf =
    folder: name:
    let
      key = "hosts/${name}/key.pub";
      places = [
        "flake.lock"
        "flake.nix"
        "hosts/${name}/facter.json"
      ]
      ++ lib.optional (builtins.pathExists (folder + "/${key}")) key;
    in
    lib.genAttrs places (place: folder + "/${place}");

  secretsReadBy =
    folder: machine:
    map (value: lib.removePrefix "${toString folder}/" (toString value.file)) (
      lib.attrValues machine.monad.secrets.values
    );

  isLeft = lib.hasPrefix ".monad-folder-";

  devicesOf =
    folder:
    let
      devices = folder + "/devices";
    in
    lib.optionalAttrs (builtins.pathExists devices) (
      lib.mapAttrs (file: _: lib.readFile (devices + "/${file}")) (
        lib.filterAttrs (
          file: _: builtins.match "(.+)[.]json" file != null && !isLeft file
        ) (builtins.readDir devices)
      )
    );

  meetsAnother =
    folder: name:
    lib.any (device: builtins.match ".*\"meets\": \"[^\"].*" device != null) (
      lib.attrValues (removeAttrs (devicesOf folder) [ "${name}.json" ])
    );

  signersOf =
    folder:
    let
      isServer = lib.hasInfix "\"address\"";
      signs = builtins.match ".*\"signs\": ?\"(ssh-ed25519 [A-Za-z0-9+/]+)\".*";
    in
    lib.sort lib.lessThan (
      lib.unique (
        lib.concatMap (device: lib.defaultTo [ ] (signs device)) (
          lib.filter (device: !isServer device) (lib.attrValues (devicesOf folder))
        )
      )
    );

  mkHost =
    folder: name:
    let
      dir = folder + "/hosts/${name}";
    in
    inputs.nixpkgs.lib.nixosSystem {
      modules = [
        config.flake.nixosModules.default
        {
          _file = toString (dir + "/host.nix");
          monad.host = import (dir + "/host.nix");
        }
        (
          { config, ... }:
          let
            inherit (config.monad.host) user;
          in
          {
            _file = toString ./hosts.nix;
            monad = {
              folder = {
                others = meetsAnother folder name;
                signers = signersOf folder;
              };
              host = {
                inherit name;
                facter = dir + "/facter.json";
                recipient = dir + "/key.pub";
              };
              nix.part = {
                files =
                  filesOf folder name
                  // lib.genAttrs (secretsReadBy folder config) (place: folder + "/${place}");
                hosts.${name} = dir + "/host.nix";
                people.${user} = folder + "/people/${user}/person.nix";
              };
            };
            system.configurationRevision = inputs.self.rev or inputs.self.dirtyRev or null;
          }
        )
      ]
      ++ lib.attrValues (peopleOf folder);
    };

  machines =
    folder:
    let
      copy = copyOf path;
      hosts = namesIn (folder + "/hosts");
      choices = import ../installer/iso/choices.nix {
        inherit lib;
        hosts = lib.mapAttrs (_: host: host.config.monad.host) (
          lib.filterAttrs (
            name: _: builtins.pathExists (folder + "/hosts/${name}/host.nix")
          ) nixosConfigurations
        );
      };
      imageOf =
        hosts:
        refuseWrongPeople
          (isoOf {
            inherit choices;
            data = import ../installer/iso/data.nix {
              folder = path;
              inherit hosts lib;
              secrets = lib.concatMap (
                host: secretsReadBy folder nixosConfigurations.${host}.config
              ) hosts;
            };
          }).config.system.build.image;
      nixosConfigurations = lib.genAttrs hosts (mkHost folder);
      path =
        (lib.path.splitRoot ./.).root
        + builtins.unsafeDiscardStringContext (toString folder);
      people = peopleOf folder;
      refuseWrongPeople = import ../installer/iso/people.nix {
        inherit lib people;
        inherit (offline.reference) options;
        readWhole = import ../contracts/person/whole.nix;
      };
      secrets = secretsOf {
        folder = path;
        hosts = nixosConfigurations;
        people = lib.attrNames people;
      };
    in
    {
      apps.x86_64-linux = {
        copy = copy.command;
        secrets = secrets.command;
      };
      lib = {
        copy = { inherit (copy) state; };
        inMemory = lib.mapAttrs (
          person: _: (inMemory person people).config.system.build.memory
        ) people;
        secrets = { inherit (secrets) plan; };
      };
      nixosConfigurations = copy.warnOfChanges (
        secrets.warnOfStrangers nixosConfigurations
      );
      packages.x86_64-linux = {
        inherit (config.flake.packages.x86_64-linux) cloud;
        iso = imageOf [ ];
      }
      // lib.listToAttrs (
        map (host: lib.nameValuePair "iso-${host}" (imageOf [ host ])) hosts
      );
    };
in
{
  flake = {
    lib = { inherit machines; };
    inherit (machines ../.) nixosConfigurations;
    templates.default = {
      description = "The folder of your machines and of the people who use them";
      path = ../template;
    };
  };

  perSystem.checks = lib.mapAttrs (
    _: host: host.config.system.build.toplevel
  ) config.flake.nixosConfigurations;
}
