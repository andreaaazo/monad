# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ host, lib, ... }:
let
  inherit (host) config;

  person = config.monad.users.name;
in
{
  name = "host";

  globalTimeout = 40 * 60;

  nodes = { };

  testScript = ''
    ${builtins.readFile ./steps.py}
    main(
        create_machine,
        "${lib.getExe config.system.build.vm}",
        "${config.networking.hostName}",
        "${person}",
        "${lib.head config.monad.persistence.users.${person}.directories}",
    )
  '';
}
