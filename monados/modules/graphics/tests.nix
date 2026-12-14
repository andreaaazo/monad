# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  evaluate,
  lib,
  machine,
  workstation,
  ...
}:
let
  card = vendor: device: {
    vendor.hex = vendor;
    device.value = lib.fromHexString device;
  };

  amd = card "1002" "73bf" // {
    driver_modules = [ "amdgpu" ];
  };
  intel = card "8086" "a7a0";
  oldNvidia = card "10de" "1b80";
  recentNvidia = card "10de" "1e02";

  withCards = cards: { hardware.graphics_card = cards; };

  system = cards: (machine (withCards cards)).config;

  decodesWithIntel =
    cards:
    lib.elem "intel-media-driver" (
      map lib.getName (system cards).hardware.graphics.extraPackages
    );

  usesTheNvidiaDriver =
    cards: lib.elem "nvidia" (system cards).services.xserver.videoDrivers;

  sharesThePower =
    battery:
    (machine (
      withCards [
        intel
        recentNvidia
      ]
      // {
        host = workstation { inherit battery; };
      }
    )).config.hardware.nvidia.dynamicBoost.enable;
in
{
  testAddsTheVideoDriverOfIntel = {
    expr = decodesWithIntel [ intel ];
    expected = true;
  };

  testLeavesTheVideoDriverOfIntelOutWithoutIntel = {
    expr = decodesWithIntel [ amd ];
    expected = false;
  };

  testUsesTheNvidiaDriverOnARecentCard = {
    expr = usesTheNvidiaDriver [
      intel
      recentNvidia
    ];
    expected = true;
  };

  testUsesMesaOnAnOldNvidia = {
    expr = usesTheNvidiaDriver [ oldNvidia ];
    expected = false;
  };

  testUsesMesaWhenOneNvidiaIsOld = {
    expr = usesTheNvidiaDriver [
      recentNvidia
      oldNvidia
    ];
    expected = false;
  };

  testSharesThePowerWithTheNvidiaCardOfALaptop = {
    expr = sharesThePower true;
    expected = true;
  };

  testLeavesThePowerOfADesktopAlone = {
    expr = sharesThePower false;
    expected = false;
  };

  testAcceptsTheLicenseOfNvidia = {
    expr = evaluate (withCards [ recentNvidia ]);
    expected = "derivation";
  };

  testKeepsTheDriverOutOfTheInitrd = {
    expr =
      lib.elem "amdgpu"
        (machine {
          hardware = {
            graphics_card = [ amd ];
            monitor = [ { } ];
          };
        }).config.boot.initrd.kernelModules;
    expected = false;
  };

  testNeedsACard = {
    expr = evaluate (withCards [ ]);
    expectedError.msg = "monad.graphics chooses the drivers from the facter report";
  };
}
