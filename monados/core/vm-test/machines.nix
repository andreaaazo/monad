# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  host,
  hostPkgs,
  lib,
  ...
}:
let
  keys = import (hostPkgs.path + "/nixos/tests/ssh-keys.nix") hostPkgs;

  inherit
    (host.extendModules {
      modules = [
        ({ config, ... }: {
          _file = toString ./machines.nix;
          monad.ssh = lib.mkIf config.monad.ssh.enable {
            keys.trial = lib.removeSuffix " snakeoil" keys.snakeOilEd25519PublicKey;
          };
        })
      ];
    })
    config
    options
    ;

  inherit (config) monad;

  person = monad.users.name;

  kept =
    if monad.home.enable then
      "${config.users.users.${person}.home}/${
        lib.head monad.persistence.users.${person}.directories
      }"
    else
      monad.disks.data.fast;

  sizes = import ../../tests/sizes.nix {
    inherit lib;
    pkgs = hostPkgs;
  };

  declared =
    lib.mapAttrs
      (
        _: units:
        lib.attrNames (
          lib.filterAttrs (
            _: unit: unit.wantedBy ++ unit.requiredBy ++ unit.upheldBy != [ ]
          ) units
        )
      )
      {
        system = config.systemd.units;
        user = config.systemd.user.units;
      };

  ofTheTpm = lib.optionals config.systemd.tpm2.enable [
    "systemd-tpm2-setup-early.service"
    "systemd-tpm2-setup.service"
  ];

  isCloud = options.monad.disks.virtual.isDefined;

  memory = toString (if isCloud then 2048 else 4096);
in
{
  name = "host";

  globalTimeout = (if isCloud then 22 else 16) * 60;

  extraPythonPackages = python: [
    (python.callPackage ../../tests/python.nix { } [
      ../../tests/keyboard.py
      ../../tests/rest.py
      ../../tests/sizes.py
    ])
  ];

  nodes = { };

  testScript = ''
    from sizes import weigh
    ${builtins.readFile ./steps.py}
    main(
        create_machine,
        Host(
            command="${lib.getExe config.system.build.vm} -m ${memory}",
            name="${monad.host.name}",
            person="${person}",
            kept="${kept}",
            ports="${lib.optionalString monad.ssh.enable "22"}",
            starts="${lib.optionalString options.monad.disks.server.isDefined (toString monad.disks.startPartitions)}",
            desktop=${if monad.desktop.enable then "True" else "False"},
            key="${lib.optionalString monad.ssh.enable keys.snakeOilEd25519PrivateKey}",
            ssh="${lib.getExe hostPkgs.openssh}",
            memory=${memory},
            asks=${
              if config.boot.initrd.luks.devices.system.keyFile == null then
                "True"
              else
                "False"
            },
        ),
    )
    name_what_starts(
        "${config.system.build.etc}/etc",
        ${builtins.toJSON (declared // { system = declared.system ++ ofTheTpm; })},
    )
    weigh("${sizes.host host}")
  '';
}
