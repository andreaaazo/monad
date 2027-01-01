# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  cloud,
  cloud-server,
  inMemory,
  iso,
  lib,
  monad-disks,
  monad-folder,
  pkgs,
  server,
}:
let
  alice = import ./person.nix // {
    sshKeys.laptop = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIHBsYWNlaG9sZGVyOiBub2JvZHkgaGFzIHRoaXMga2V5";
  };

  memory = (inMemory "alice" { alice.monad.people = { inherit alice; }; }).config;

  run = lib.makeBinPath [
    (pkgs.callPackage ../modules/disks/answers.nix { })
    (pkgs.callPackage ../modules/disks/readable.nix { })
    iso.system.build.nixos-install
    pkgs.age
    pkgs.bashInteractive
    pkgs.btrfs-progs
    pkgs.cryptsetup
    pkgs.dosfstools
    pkgs.gitMinimal
    pkgs.gnupg
    pkgs.gptfdisk
    pkgs.iproute2
    pkgs.kbd
    pkgs.lvm2
    pkgs.mdadm
    pkgs.mkpasswd
    pkgs.nftables
    pkgs.nix
    pkgs.nixos-enter
    pkgs.nixos-facter
    pkgs.openssh
    pkgs.procps
    pkgs.sbctl
    pkgs.systemd
    pkgs.util-linux
    pkgs.wireguard-tools
  ];

  typed = lib.concatStringsSep ":" [
    run
    (lib.makeBinPath [
      pkgs.chrony
      pkgs.coreutils
      pkgs.curl
      pkgs.diffutils
      pkgs.gawk
      pkgs.gnugrep
      pkgs.gnused
      pkgs.less
      pkgs.nano
      pkgs.nh
      pkgs.sudo-rs
    ])
  ];

  layout = pkgs.writeText "layout.json" (
    builtins.unsafeDiscardStringContext
      server.environment.etc."monad-disks/layout.json".text
  );

  help = pkgs.writeText "help" iso.services.getty.helpLine;
in
pkgs.runCommand "test-programs" { } ''
  words() {
    grep --recursive --no-filename --include='*.go' --exclude='*_test.go' \
      --exclude-dir=testdata --exclude-dir=trial --extended-regexp --invert-match \
      '^(import )?[[:space:]]*"[a-z0-9/]+"$' "$1" |
      grep --only-matching --extended-regexp '"[a-z][a-z0-9.+-]*"' | tr --delete '"'
  }

  page=${../installer/README.md}
  code() {
    awk -v from="## $1" '
      /^## / { on = $0 == from; next }
      !on { next }
      /^ *```/ { block = !block; next }
      block { print; next }
      {
        while (match($0, /`[^`]+`/)) {
          print substr($0, RSTART + 1, RLENGTH - 2)
          $0 = substr($0, RSTART + RLENGTH)
        }
      }
    ' "$page" | sed 's/nixpkgs#[^ ]*//g; s#/[^ ]*##g' |
      grep --only-matching --extended-regexp '[a-z][a-z0-9.+-]*'
  }

  holds() {
    local -a folders
    IFS=: read -r -a folders <<<"$1"
    find -L "''${folders[@]}" -mindepth 1 -maxdepth 1 -printf '%f\n' | sort --unique
  }

  path_of() {
    tr '\0' '\n' <"$1" | tr --delete "\"'" |
      sed --quiet --regexp-extended 's/^(export )?PATH=([^$]*[^$:]).*$/\2/p'
  }

  wrong=
  tells() {
    [[ -z $3 ]] || wrong+="$1 $2: ''${3//$'\n'/, }"$'\n'
  }

  check() {
    local lacks
    sort --unique --output=words -
    comm -12 words <(holds "$2") >programs
    [[ -s programs ]] || tells "$1" 'names no program' 'mend how this test reads it'
    lacks=$(comm -23 programs <(holds "$3"))
    tells "$1" 'lacks' "$(comm -23 <(echo "$lacks") <(printf '%s\n' "''${@:4}"))"
    tells "$1" 'does not lack, as this test says,' "$(comm -13 <(echo "$lacks") <(printf '%s\n' "''${@:4}"))"
  }

  steps() {
    check "$1, for the steps of \"$2\"," ${typed} "$3" "''${@:4}" < <(code "$2")
  }

  disks=$(path_of ${monad-disks}/bin/monad-disks)
  check 'the PATH of monad-disks' ${run}:${lib.getBin pkgs.coreutils}/bin "$disks" \
    < <(words ${../modules/disks/program})
  check 'the PATH of monad-disks, for the layout,' ${run} "$disks" \
    < <(grep --only-matching --extended-regexp '"[a-z][a-z0-9.+-]* ' ${layout} | tr --delete '" ')

  check 'the PATH of monad-folder' ${run} "$(path_of ${monad-folder}/bin/monad-folder)" sh uptime \
    < <(words ${../modules/folder/program})

  check 'the ISO' ${run} ${iso.system.path}/bin < <(words ${../installer/program})
  check 'the help of the ISO' ${typed} ${iso.system.path}/bin < <(tr ' ' '\n' <${help})
  steps 'the ISO' 'A Machine with Secure Boot On Does Not Start' ${iso.system.path}/bin git
  steps 'the ISO' 'The PC Does Not Find Its Disk' ${iso.system.path}/bin nh

  check 'the system in the memory of a cloud server' ${run} \
    "$(path_of ${lib.getExe cloud-server}):${memory.system.path}/bin" \
    < <(words ${../installer/program})

  steps 'a server' 'Install a Server' ${server.system.path}/bin
  steps 'a server' 'Update a Server without Your PC' ${server.system.path}/bin
  steps 'a server' 'Take the Keys of monadOS Out of the Firmware' ${server.system.path}/bin
  steps 'a cloud server' 'Give a Server in the Cloud a Larger Disk' ${cloud.system.path}/bin
  steps 'a cloud server' 'Update a Server without Your PC' ${cloud.system.path}/bin
  page=${../installer/first-servers.md}
  steps 'a server' 'At Home' ${server.system.path}/bin
  steps 'a cloud server' 'In the Cloud' ${cloud.system.path}/bin

  printf '%s' "$wrong" >&2
  [[ -z $wrong ]]
  touch "$out"
''
