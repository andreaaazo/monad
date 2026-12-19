# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ machine, ... }: {
  testWritesTheKindOfMachineInTheReport = {
    expr =
      map
        (
          virtualisation:
          let
            detected =
              (machine { inherit virtualisation; })
              .config.hardware.facter.detected.virtualisation;
          in
          [
            detected.none.enable
            detected.qemu.enable
          ]
        )
        [
          "none"
          "kvm"
        ];
    expected = [
      [
        true
        false
      ]
      [
        false
        true
      ]
    ];
  };
}
