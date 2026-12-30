# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ inMemory, pkgs }:
let
  alice = import ../../tests/person.nix // {
    sshKeys.laptop = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIHBsYWNlaG9sZGVyOiBub2JvZHkgaGFzIHRoaXMga2V5";
  };

  tree =
    (inMemory "alice" { alice.monad.people = { inherit alice; }; })
    .config.system.build.memory;
in
pkgs.runCommand "test-installer-memory"
  { nativeBuildInputs = [ pkgs.binutils ]; }
  ''
    cd ${tree}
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
