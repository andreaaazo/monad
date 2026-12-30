# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  nixpkgs.overlays = [
    (_: prev: {
      makeInitrdNG = arguments: prev.makeInitrdNG ({ symlinks = { }; } // arguments);
    })
  ];
}
