# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ config, lib }:
let
  cards = config.hardware.facter.report.hardware.graphics_card or [ ];

  madeBy = vendor: lib.filter (card: card.vendor.hex == vendor) cards;

  nvidia = madeBy "10de";

  firstTuring = lib.fromHexString "1e02";
in
{
  listsACard = cards != [ ];

  hasIntel = madeBy "8086" != [ ];

  hasOnlyRecentNvidia =
    nvidia != [ ] && lib.all (card: card.device.value >= firstTuring) nvidia;
}
