# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  lib,
  pkgs,
  server,
  workstation,
}:
let
  steps = lib.last (
    lib.splitString "\n### Somebody Saw the Passphrase of the Disks\n" (
      builtins.readFile ../../README.md
    )
  );

  commands = pkgs.writeText "commands" (
    lib.concatMapStringsSep "\n" (
      block: lib.trim (lib.head (lib.splitString "```" block))
    ) (lib.tail (lib.splitString "```bash\n" steps))
  );

  quick = "--pbkdf pbkdf2 --pbkdf-force-iterations 1000";

  cryptsetup = lib.getExe pkgs.cryptsetup;

  tools = [
    (pkgs.writeShellScriptBin "blkid" ''
      exec ${lib.getExe' pkgs.util-linux "blkid"} --cache-file /dev/null "$@" images/*
    '')
    (pkgs.writeShellScriptBin "cryptsetup" ''
      [[ $1 != luksAddKey ]] || set -- "$@" ${quick}
      exec ${cryptsetup} "$@"
    '')
    (pkgs.writeShellScriptBin "sudo" ''exec "$@"'')
    pkgs.bashInteractive
    pkgs.expect
    pkgs.systemd
  ];

  locked =
    { config, ... }:
    let
      inherit (config.disko) devices;
    in
    lib.filter (content: content.type or null == "luks") (
      map (array: array.content) (lib.attrValues devices.mdadm)
      ++ lib.concatMap (
        disk: map (part: part.content) (lib.attrValues disk.content.partitions)
      ) (lib.attrValues devices.disk)
    );

  make = luks: ''
    make ${luks.name} ${
      lib.boolToString (luks.settings ? keyFile || luks.additionalKeyFiles != [ ])
    } ${lib.boolToString luks.enrollRecovery} ${toString luks.extraFormatArgs}
  '';

  layout =
    {
      machine,
      names,
      new,
      old,
    }:
    ''
      cd "$(mktemp --directory)"
      mkdir images
      ${lib.getExe' pkgs.util-linux "mkswap"} --size 1M --file images/swap >/dev/null
      printf %s ${lib.escapeShellArg old} >old
      head --bytes=64 /dev/urandom >key
      ${lib.concatMapStrings make (locked machine)}
      expect ${./passphrase-test.exp} ${commands} ${lib.escapeShellArg old} ${lib.escapeShellArg new} >said \
        || fail 'a command does not end'
      changed ${toString names}
    '';
in
pkgs.runCommand "test-disks-passphrase" { nativeBuildInputs = tools; } ''
  set -o errexit -o nounset -o pipefail
  form='([cbdefghijklnrtuv]{8}-){7}[cbdefghijklnrtuv]{8}'

  fail() {
    printf 'the passphrase of the disks: %s; they said:\n' "$1" >&2
    cat said >&2
    exit 1
  }

  make() {
    local name=images/$1 has_key=$2 has_recovery=$3
    shift 3
    truncate --size=20M "$name"
    ${cryptsetup} luksFormat --batch-mode --type luks2 ${quick} "$@" --key-file old "$name"
    if [[ $has_key == true ]]; then
      ${cryptsetup} luksAddKey --batch-mode ${quick} --key-file old "$name" key
      echo "$name" >>keyed
    fi
    if [[ $has_recovery == true ]]; then
      systemd-cryptenroll --recovery-key --unlock-key-file=old "$name" 2>/dev/null >>recovery
    fi
  }

  opens() {
    ${cryptsetup} open --test-passphrase --key-file "$1" "$2" 2>/dev/null
  }

  changed() {
    local name number=0
    printf 'images/%s\n' "$@" | cmp --silent - listed || fail 'not each disk is listed alone'
    sed 's/$/ still opens/' listed | cmp --silent - <(sed 1d before) \
      || fail 'the old one leaves a disk that the new one did not open'
    ! grep ' still opens$' by-old || fail 'a disk is said to open with the old one'
    [[ $(grep --count '^No key available with this passphrase' by-old) == "$#" ]] \
      || fail 'the last try does not name each disk'
    while read -r name; do
      opens new "$name" || fail "$name does not open with the new one"
      ! opens old "$name" || fail "$name still opens with the old one"
    done <listed
    while read -r name; do
      opens key "$name" || fail "$name lost its key"
    done <keyed
    [[ -e recovery ]] || return 0
    grep --only-matching --extended-regexp "$form" renewed >renewals || fail 'no recovery key is shown'
    while read -r name; do
      ((++number))
      sed --quiet "$number{p;q}" renewals | tr --delete '\n' >paper
      opens paper "$name" || fail "$name does not open with its new recovery key"
      sed --quiet "$number{p;q}" recovery | tr --delete '\n' >paper
      ! opens paper "$name" || fail "$name opens with its old recovery key"
    done <listed
  }

  ${layout {
    machine = workstation;
    names = [
      "bulk"
      "system"
    ];
    new = "a longer word, with 'quotes' and $";
    old = "a word";
  }}
  ${layout {
    machine = server;
    names = [
      "fast-0"
      "fast-1"
      "system"
    ];
    new = "";
    old = "cbdefghi-jklnrtuv-cbdefghi-jklnrtuv-cbdefghi-jklnrtuv-cbdefghi-jklnrtuv";
  }}
  grep --extended-regexp --line-regexp --quiet "$form" new || fail 'the new one has another form'
  touch "$out"
''
