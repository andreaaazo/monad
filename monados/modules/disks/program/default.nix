# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ buildGoModule }:
buildGoModule {
  pname = "monad-disks";
  version = "1";
  src = ./.;
  vendorHash = null;
}
