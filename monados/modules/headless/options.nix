# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, ... }: {
  options.monad.headless.enable = lib.mkEnableOption "a machine with nobody at its screen: a monitor, a Bluetooth adapter, a fingerprint reader or a webcam that its hardware report lists turns nothing on. Their kernel drivers still load. Who enters from a workstation of monadOS finds its terminal, kitty, known";
}
