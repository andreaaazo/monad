# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, modulesPath, ... }: {
  imports = [
    (modulesPath + "/profiles/minimal.nix")
    (modulesPath + "/profiles/perlless.nix")
  ];

  # perlless also refuses any package that needs Perl (git, Firefox,
  # GNOME...): keep its Perl-free boot.
  system.forbiddenDependenciesRegexes = lib.mkForce [ ];
}
