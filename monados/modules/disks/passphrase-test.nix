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
  steps = lib.head (
    lib.splitString "\n## " (
      lib.last (
        lib.splitString "\n### Somebody Saw the Passphrase of the Disks\n" (
          builtins.readFile ../../installer/README.md
        )
      )
    )
  );

  adds = "sudo cryptsetup luksAddKey <disk>";

  commands =
    lib.throwIfNot (lib.hasInfix "`${adds}`" steps)
      "the steps no longer say how the recovery key lets a new passphrase in"
      (
        pkgs.writeText "commands" (
          lib.concatMapStringsSep "\n" (
            block: lib.trim (lib.head (lib.splitString "```" block))
          ) (lib.tail (lib.splitString "```bash\n" steps))
          + "\n${adds}"
        )
      );

  quick = "--pbkdf pbkdf2 --pbkdf-force-iterations 1000";

  cryptsetup = lib.getExe pkgs.cryptsetup;

  tools = [
    (pkgs.writeShellScriptBin "blkid" ''
      exec ${lib.getExe' pkgs.util-linux "blkid"} -c /dev/null "$@" images/*
    '')
    (pkgs.writeShellScriptBin "cryptsetup" ''
      [[ " $* " != *' luks'*'Key '* ]] || set -- "$@" ${quick}
      exec ${cryptsetup} "$@"
    '')
    (pkgs.writeShellScriptBin "sudo" ''exec "$@"'')
    (pkgs.writeShellScriptBin "systemd-cryptenroll" ''
      mkdir --parents "$NIX_BUILD_TOP/run"
      export LD_PRELOAD=${pkgs.libredirect}/lib/libredirect.so
      export NIX_REDIRECTS=/run/systemd=$NIX_BUILD_TOP/run
      exec ${lib.getExe' pkgs.systemd "systemd-cryptenroll"} "$@"
    '')
    pkgs.bashInteractive
    pkgs.expect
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
    let
      luks = locked machine;
    in
    ''
      cd "$(mktemp --directory)"
      mkdir images
      ${lib.getExe' pkgs.util-linux "mkswap"} --size 1M --file images/swap >/dev/null
      printf %s ${lib.escapeShellArg old} >old
      head --bytes=64 /dev/urandom >key
      ${lib.concatMapStrings make luks}
      count >before
      expect ${./passphrase-test.exp} ${commands} ${lib.escapeShellArg old} ${lib.escapeShellArg new} \
        ${lib.boolToString (lib.any (each: each.enrollRecovery) luks)}
      changed ${toString names}
    '';
in
pkgs.runCommand "test-disks-passphrase" { nativeBuildInputs = tools; } ''
  set -o errexit -o nounset -o pipefail

  fail() {
    printf 'the passphrase of the disks: %s\n' "$1" >&2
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
      systemd-cryptenroll --recovery-key --unlock-key-file=old "$name" 2>/dev/null \
        | tr --delete '\n' >"$name.recovery"
    fi
  }

  count() {
    local name
    for name in images/*; do
      [[ $name == *swap || $name == *.recovery ]] \
        || ${cryptsetup} luksDump "$name" | grep --count '^  [0-9]*: luks2$'
    done
  }

  opens() {
    ${cryptsetup} open --test-passphrase --key-file "$1" "$2" 2>/dev/null
  }

  changed() {
    local name
    [[ $(<listed) == "$(printf 'images/%s\n' "$@")" ]] || fail 'not each disk is listed alone'
    grep --extended-regexp --line-regexp --quiet '([cbdefghijklnrtuv]{8}-){7}[cbdefghijklnrtuv]{8}' drawn \
      || fail 'the new one of a server has another form'
    for name in $(<listed); do
      opens new "$name" || fail "$name does not open with the new one"
      ! opens old "$name" || fail "$name still opens with the old one"
      [[ ! -e $name.recovery ]] || ! opens "$name.recovery" "$name" \
        || fail "$name opens with its old recovery key"
    done
    while read -r name; do
      opens key "$name" || fail "$name lost its key"
    done <keyed
    [[ $(count) == "$(<before)" ]] || fail 'a disk has more keys than before, or fewer'
  }

  ${layout {
    machine = workstation;
    names = [
      "bulk"
      "system"
    ];
    new = "a longer word, with 'quotes' and $";
    old = "a word, and a space after it ";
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
  touch "$out"
''
