# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ age, runCommandLocal }:
runCommandLocal "age-without-plugins-${age.version}" { } ''
  mkdir --parents "$out/bin"
  cp ${age}/bin/{age,age-keygen} "$out/bin"
''
