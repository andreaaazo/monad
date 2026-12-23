# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib }:
let
  cards = config.hardware.facter.report.hardware.graphics_card or [ ];

  madeBy = vendor: lib.filter (card: card.vendor.hex == vendor) cards;

  nvidia = madeBy "10de";

  firstTuring = lib.fromHexString "1e02";
  firstTu117 = lib.fromHexString "1f80";
  firstGa102 = lib.fromHexString "2200";

  address =
    card:
    let
      parts = map (part: toString (lib.fromHexString part)) (
        lib.match "(.*):(.*):(.*)[.](.*)" card.sysfs_bus_id
      );
      part = lib.elemAt parts;
    in
    "PCI:${part 1}@${part 0}:${part 2}:${part 3}";

  addressOf = vendor: lib.concatMapStrings address (madeBy vendor);
in
{
  addresses = {
    amdgpuBusId = addressOf "1002";
    intelBusId = addressOf "8086";
    nvidiaBusId = addressOf "10de";
  };

  leavesTheNvidiaOnBesideAnother =
    lib.length cards == 2
    && madeBy "1002" ++ madeBy "8086" != [ ]
    && lib.any (
      card: card.device.value >= firstTu117 && card.device.value < firstGa102
    ) nvidia;

  listsACard = cards != [ ];

  hasIntel = madeBy "8086" != [ ];

  hasNvidiaFromGa102 = lib.any (card: card.device.value >= firstGa102) nvidia;

  hasOnlyRecentNvidia =
    nvidia != [ ] && lib.all (card: card.device.value >= firstTuring) nvidia;
}
