# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  given,
  inMemory,
  pkgs,
}:
let
  alice = import ../../tests/person.nix // {
    sshKeys.laptop = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIHBsYWNlaG9sZGVyOiBub2JvZHkgaGFzIHRoaXMga2V5";
  };

  inherit
    ((inMemory "alice" { alice.monad.people = { inherit alice; }; }).config.system)
    build
    ;
in
pkgs.runCommand "test-installer-memory"
  {
    __structuredAttrs = true;
    exportReferencesGraph = {
      inherit given;
      held = [ build.toplevel ];
    };
    nativeBuildInputs = [
      pkgs.binutils
      pkgs.jq
    ];
  }
  ''
    jq 'INDEX(.held[]; .path) as $held | .given | map(select(.path | in($held) | not))' \
      "$NIX_ATTRS_JSON_FILE" >given
    size=$(jq 'map(.narSize) | add' given)
    echo "The installation adds $size bytes to the memory of the server."
    if ((size > 54 << 20)); then
      echo "Past 54 MiB, something new comes with the script of the format or the installer. The heaviest:"
      jq --raw-output 'sort_by(-.narSize)[:5][] | "\(.narSize) \(.path)"' given
      exit 1
    fi
    cd ${build.memory}
    size=$(cat bzImage initrd.gz kexec kexec-boot | wc --bytes)
    echo "The system in memory is $size bytes."
    if ((size > 450 << 20)); then
      echo "Past 450 MiB, a server of 2 GB may not hold it and format its disk."
      exit 1
    fi
    headers=$(readelf --program-headers kexec)
    if [[ $headers == *INTERP* ]]; then
      echo "kexec needs the libraries of Nix, which the Linux of a provider does not have."
      exit 1
    fi
    grep --quiet ' laptop$' keys
    touch "$out"
  ''
