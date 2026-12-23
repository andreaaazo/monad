# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ pkgs }:
pkgs.runCommand "microsoft-kek-2023.der" { } ''
  install -m 0444 \
    '${pkgs.sbctl.src}/certs/microsoft/KEK/microsoft corporation kek 2k ca 2023.der' "$out"
''
