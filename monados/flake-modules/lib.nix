# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, ... }: {
  options.flake.lib = lib.mkOption {
    type = lib.types.lazyAttrsOf lib.types.raw;
    description = "What the scripts read by evaluating it, and no machine holds: the unit tests, the tests in virtual machines and the benchmarks that a check evaluates one by one, and the plan of the secrets.";
  };
}
