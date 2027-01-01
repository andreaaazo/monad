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

  arguments = {
    inherit
      alice
      builds
      example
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
        cloud.host = import ./cloud.nix;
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
{
  audio = import ../modules/audio/tests.nix arguments;
  awake = import ../modules/awake/tests.nix arguments;
  benchmarks = import ../benchmarks/tests.nix arguments;
  bluetooth = import ../modules/bluetooth/tests.nix arguments;
  boot = import ../modules/boot/tests.nix arguments;
  builds = import ./builds-test.nix arguments;
  changed = import ./changed-test.nix arguments;
  choices = import ../installer/iso/choices-test.nix arguments;
  contract = import ../contracts/host/tests.nix arguments;
  copied = import ../installer/vm-test/copied-test.nix arguments;
  copies = import ./copies-test.nix arguments;
  core = import ../core/tests.nix arguments;
  desktop = import ../modules/desktop/tests.nix arguments;
  disks = import ../modules/disks/tests arguments;
  evaluated = import ./evaluated-test.nix arguments;
  firmware = import ../modules/firmware/tests.nix arguments;
  folder = import ../modules/folder/tests.nix arguments;
  graphics = import ../modules/graphics/tests.nix arguments;
  headless = import ../modules/headless/tests.nix arguments;
  health = import ../modules/health/tests.nix arguments;
  home = import ../modules/home/tests.nix arguments;
  inMemory = import ../installer/memory/tests.nix arguments;
  installer = import ../installer/program/tests.nix arguments;
  invented = import ./invented.nix arguments;
  iso = import ../installer/iso/tests.nix arguments;
  journal = import ../modules/journal/tests.nix arguments;
  keyboard = import ../modules/keyboard/tests.nix arguments;
  keys = import ./keys.nix arguments;
  limits = import ./limits.nix arguments;
  machine = import ./machine.nix arguments;
  memory = import ../modules/memory/tests.nix arguments;
  network = import ../modules/network/tests.nix arguments;
  nix = import ../modules/nix/tests.nix arguments;
  nodes = import ./nodes-test.nix arguments;
  persistence = import ../modules/persistence/tests.nix arguments;
  pieces = import ./pieces.nix arguments;
  person = import ../contracts/person/tests.nix arguments;
  power = import ../modules/power/tests.nix arguments;
  parts = import ../roles/parts-test.nix arguments;
  roles = import ../roles/tests.nix arguments;
  secrets = import ../modules/secrets/tests.nix arguments;
  slices = import ./slices.nix arguments;
  ssh = import ../modules/ssh/tests.nix arguments;
  template = import ./template.nix arguments;
  users = import ../modules/users/tests.nix arguments;
}
