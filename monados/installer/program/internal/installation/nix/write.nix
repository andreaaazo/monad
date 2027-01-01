# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ host, nixpkgs }:
(import (nixpkgs + "/lib")).generators.toPretty { } (builtins.fromJSON host)
+ "\n"
