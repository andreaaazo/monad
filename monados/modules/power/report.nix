# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib }:
let
  cpus = config.hardware.facter.report.hardware.cpu;
in
{
  cppc =
    assert lib.assertMsg (cpus != [ ]) "The facter report lists no CPU.";
    lib.all (cpu: lib.elem "cppc" cpu.features) cpus;
}
