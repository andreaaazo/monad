# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  file,
  lib,
  name,
}:
let
  refusal = ''
    monad-users: error: ${file} is missing or holds no password: ${name} could be locked out of this system, and root is locked.
    If the name of the person changed, put the old one back, as user of the host and as their folder in people/: only a new install takes a new name. Made with nh os boot or nixos-rebuild, this version still enters the boot menu: if it starts, nobody can log in until you restart into another.
    If it did not change, write the file again, with the password this machine has now:
      sudo sh -c 'umask 077 && mkdir -p ${dirOf file} && getent shadow ${name} | cut -d: -f2 >${file}'
  '';
in
''
  if [[ ! -s ${lib.escapeShellArg file} || $(<${lib.escapeShellArg file}) != '$'* ]]; then
    printf '%s' ${lib.escapeShellArg refusal} >&2
    exit 1
  fi
''
