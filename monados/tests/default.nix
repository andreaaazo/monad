# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  builds,
  inMemory,
  inputs,
  isoOf,
  lib,
  module,
  nixosSystem,
  offline,
  packages,
}:
let
  example = import ./host.nix;

  alice = import ./person.nix;

  machine =
    {
      host ? example,
      person ? alice,
      cpus ? [ { features = [ "aes" ]; } ],
      memoryBytes ? 1073741824,
      hardware ? { },
      virtualisation ? null,
      settings ? { },
    }:
    nixosSystem {
      modules = [
        module
        {
          _file = toString ./default.nix;
          monad.host = {
            name = "example";
            recipient = null;
            facter = builtins.toFile "facter.json" (
              builtins.toJSON (
                {
                  version = 1;
                  system = "x86_64-linux";
                  hardware = {
                    cpu = cpus;
                    graphics_card = [
                      {
                        vendor.hex = "1002";
                        device.value = 29631;
                      }
                    ];
                    memory = [
                      {
                        resources = [
                          {
                            type = "phys_mem";
                            range = memoryBytes;
                          }
                        ];
                      }
                    ];
                  }
                  // hardware;
                }
                // lib.optionalAttrs (virtualisation != null) { inherit virtualisation; }
              )
            );
          };
        }
        {
          _file = toString ./host.nix;
          monad.host = host;
        }
        {
          _file = toString ./person.nix;
          monad.people.alice = person;
        }
        settings
      ];
    };

  files = {
    audio = ../modules/audio/tests.nix;
    awake = ../modules/awake/tests.nix;
    benchmarks = ../benchmarks/tests.nix;
    bluetooth = ../modules/bluetooth/tests.nix;
    boot = ../modules/boot/tests.nix;
    builds = ./builds-test.nix;
    changed = ./changed-test.nix;
    choices = ../installer/iso/choices-test.nix;
    contract = ../contracts/host/tests.nix;
    copied = ../installer/vm-test/copied-test.nix;
    copies = ./copies-test.nix;
    core = ../core/tests.nix;
    desktop = ../modules/desktop/tests.nix;
    disks = ../modules/disks/tests;
    evaluated = ./evaluated-test.nix;
    firmware = ../modules/firmware/tests.nix;
    folder = ../modules/folder/tests.nix;
    graphics = ../modules/graphics/tests.nix;
    headless = ../modules/headless/tests.nix;
    health = ../modules/health/tests.nix;
    home = ../modules/home/tests.nix;
    imports = ./imports.nix;
    inMemory = ../installer/memory/tests.nix;
    installer = ../installer/program/tests.nix;
    invented = ./invented.nix;
    iso = ../installer/iso/tests.nix;
    journal = ../modules/journal/tests.nix;
    keyboard = ../modules/keyboard/tests.nix;
    keys = ./keys.nix;
    limits = ./limits.nix;
    machine = ./machine.nix;
    memory = ../modules/memory/tests.nix;
    network = ../modules/network/tests.nix;
    nix = ../modules/nix/tests.nix;
    nodes = ./nodes-test.nix;
    people = ../installer/iso/people-test.nix;
    persistence = ../modules/persistence/tests.nix;
    pieces = ./pieces.nix;
    person = ../contracts/person/tests.nix;
    power = ../modules/power/tests.nix;
    parts = ../roles/parts-test.nix;
    roles = ../roles/tests.nix;
    secrets = ../modules/secrets/tests.nix;
    slices = ./slices.nix;
    ssh = ../modules/ssh/tests.nix;
    steps = ../installer/tests.nix;
    template = ./template.nix;
    users = ../modules/users/tests.nix;
  };

  arguments = {
    inherit
      alice
      builds
      example
      files
      inMemory
      inputs
      isoOf
      lib
      machine
      nixosSystem
      offline
      packages
      ;

    laptop = import ./laptop.nix;

    card = vendor: device: {
      vendor.hex = vendor;
      device.value = lib.fromHexString device;
    };

    serverHost =
      changes:
      let
        base = import ./server.nix;
      in
      base // { role.server = base.role.server // changes; };

    cloudHost =
      changes:
      let
        base = import ./cloud.nix;
      in
      base // { role.cloud = base.role.cloud // changes; };

    workstation =
      changes: lib.recursiveUpdate example { role.workstation = changes; };

    keyed = alice // {
      sshKeys.laptop = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAI${lib.strings.replicate 43 "A"}";
    };

    onEachRole =
      see:
      lib.mapAttrs (_: changes: see (machine changes).config) {
        cloud = {
          host = import ./cloud.nix;
          virtualisation = "kvm";
        };
        server.host = import ./server.nix;
        workstation = { };
      };

    evaluate = changes: (machine changes).config.system.build.toplevel.type;

    withoutThePerson = {
      monad = {
        folder.enable = lib.mkForce false;
        home.enable = lib.mkForce false;
        users.enable = lib.mkForce false;
      };
      users = {
        allowNoPasswordLogin = true;
        mutableUsers = false;
      };
    };
  };
in
lib.mapAttrs (_: file: import file arguments) files
