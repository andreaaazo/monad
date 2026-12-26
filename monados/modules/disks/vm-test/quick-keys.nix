# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  type = "luks";
  extraFormatArgs = [
    "--pbkdf pbkdf2"
    "--pbkdf-force-iterations 1000"
  ];
}
