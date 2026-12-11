# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib }:
let
  inherit (config.hardware.facter) report;

  cpus = report.hardware.cpu;
in
{
  aes =
    assert lib.assertMsg (cpus != [ ]) "The facter report lists no CPU.";
    lib.all (cpu: lib.elem "aes" cpu.features) cpus;

  memoryBytes = lib.foldl' (sum: resource: sum + resource.range) 0 (
    lib.filter (resource: resource.type == "phys_mem") (
      lib.concatMap (memory: memory.resources) report.hardware.memory
    )
  );
}
