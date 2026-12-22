# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ persist }: {
  bulk = "${persist}/keys/bulk.key";
  fast = "${persist}/keys/fast.key";
  large = "${persist}/keys/large.key";
}
