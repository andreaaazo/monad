# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  kbd,
  lib,
  runCommand,
}:
let
  letters = lib.head (
    lib.match ".*\tletters +[=] \"([a-z]+)\"\n.*" (
      builtins.readFile ./internal/installation/passphrase.go
    )
  );
in
runCommand "test-installer-letters"
  {
    inherit letters;
    nativeBuildInputs = [ kbd ];
  }
  ''
    keys() {
      loadkeys --mktable "$1" \
        | sed --quiet '/ plain_map\[/,/}/p' \
        | grep --only-matching '0xf[0-9a-f]*' \
        | grep --line-number --ignore-case "0xfb\($codes\)$"
    }

    codes=$(printf %s "$letters" | od --address-radix=n --format=x1 --output-duplicates \
      | xargs | sed 's/ /\\|/g')
    keys us >expected
    test "$(wc --lines <expected)" = "''${#letters}"
    for layout in de es fr fr_CH it uk; do
      keys "$layout" | diff expected -
    done
    if keys dvorak | diff --brief expected -; then
      echo "nothing tells the keys of two layouts apart" >&2
      exit 1
    fi
    touch "$out"
  ''
