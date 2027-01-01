# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  gnupg,
  removeReferencesTo,
  runCommandLocal,
}:
runCommandLocal "gnupg-programs"
  {
    inherit (gnupg) version;
    disallowedReferences = [ gnupg ];
    nativeBuildInputs = [ removeReferencesTo ];
  }
  ''
    mkdir --parents "$out/bin"
    cp ${gnupg}/bin/{gpg,gpg-agent,gpg-connect-agent,gpgconf,gpgv} "$out/bin"
    chmod u+w "$out"/bin/*
    remove-references-to -t ${gnupg} "$out"/bin/*
    echo "rootdir = $out" >"$out/bin/gpgconf.ctl"
  ''
