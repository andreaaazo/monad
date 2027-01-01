# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  config,
  lib,
  modulesPath,
  ...
}:
{
  imports = [
    (modulesPath + "/profiles/minimal.nix")
    (modulesPath + "/profiles/perlless.nix")
  ];

  services.userborn.importLegacyState = false;

  system.forbiddenDependenciesRegexes = lib.mkForce (
    lib.optional (!config.boot.loader.grub.enable) "/[^-/]+-perl-[0-9.]+$"
  );
}
