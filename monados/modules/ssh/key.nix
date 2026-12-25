# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  file,
  lib,
  openssh,
}:
let
  refusal = ''
    monad-ssh: error: no key of this machine in ${file}: SSH needs an Ed25519 key with no passphrase that only root owns and reads, or nobody enters from another machine after this switch.
    If the file is there, give it to root alone, and switch again:
      sudo chown root:root ${file} && sudo chmod 600 ${file}
    If that is not enough, make another key; the one there is kept beside it:
      sudo sh -c 'umask 077 && mkdir -p ${dirOf file} && if [ -e ${file} ]; then mv --backup=numbered ${file} ${file}.old; fi && ssh-keygen -q -t ed25519 -N "" -C "" -f ${file}'
    Each device that enters then says that the key of this machine changed: compare what it shows with what this prints here:
      sudo ssh-keygen -l -f ${file}
  '';
in
''
  if ! [[
    -O ${lib.escapeShellArg file}
    && $(${lib.getExe' openssh "ssh-keygen"} -y -P "" -f ${lib.escapeShellArg file} 2>/dev/null) == 'ssh-ed25519 '*
  ]]; then
    printf '%s' ${lib.escapeShellArg refusal} >&2
    exit 1
  fi
''
