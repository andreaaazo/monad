# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  bios,
  pkgs,
  seal,
}:
''
  called=$(sed --quiet 's/^export PATH="\(.*\)"$/\1/p' "$first_seal")
  as_the_seal() {
    env PATH="$called" "$@"
  }
  root=$(PATH=$called type -P gpg)
  root=''${root%/bin/gpg}
  if [[ $root == ${pkgs.gnupg} ]]; then
    echo "the seal calls the whole GnuPG" >&2
    exit 1
  fi

  same_image() {
    local -r format=$1 whole=$2 cut=$3
    shift 3
    ${pkgs.grub2_efi}/bin/grub-mkimage --directory="$whole" --format="$format" --output="$TMPDIR/whole" --prefix=/grub "$@"
    as_the_seal grub-mkimage --directory="$cut" --format="$format" --output="$TMPDIR/cut" --prefix=/grub "$@"
    if ! cmp "$TMPDIR/whole" "$TMPDIR/cut"; then
      echo "the cut GRUB makes another image of $format than the whole one" >&2
      exit 1
    fi
  }
  same_image x86_64-efi ${pkgs.grub2_efi}/lib/grub/x86_64-efi ${seal.platform} ${toString seal.modules}
  same_image i386-pc ${pkgs.grub2}/lib/grub/i386-pc ${bios.platform} ${toString bios.modules}

  editenv=$(sed --quiet '/^EDITENV = ($/{n;s/^ *"\(.*\)"$/\1/p}' ${../../../installer/vm-test/machines.py})
  if [[ ! -x $(eval "$editenv" "$first_seal")/grub-editenv ]]; then
    echo "the test of the ISO finds no grub-editenv in the seal, by EDITENV of installer/vm-test/machines.py" >&2
    exit 1
  fi

  components=$(as_the_seal gpgconf --list-components)
  if [[ $components != gpg:* ]] || grep --invert-match --quiet ":$root/" <<<"$components"; then
    printf 'the GnuPG of the seal looks for a program out of %s:\n%s\n' "$root" "$components" >&2
    exit 1
  fi

  gpgconf --homedir "$keys/gnupg" --kill all
  as_the_seal gpg --homedir "$keys/gnupg" --batch --yes --detach-sign --output "$TMPDIR/signature" "$TMPDIR/sbctl.conf"
  read -r _ agent < <(as_the_seal gpg-connect-agent --homedir "$keys/gnupg" 'GETINFO pid' /bye)
  if [[ $(readlink "/proc/$agent/exe") != "$root/bin/gpg-agent" ]]; then
    echo "the GnuPG of the seal signs by an agent of another one" >&2
    exit 1
  fi
  as_the_seal gpgconf --homedir "$keys/gnupg" --kill all
  for _ in {1..50}; do
    if [[ -e /proc/$agent ]]; then sleep 0.1; fi
  done
  if [[ -e /proc/$agent ]]; then
    echo "the GnuPG of the seal leaves its agent, with the key open" >&2
    exit 1
  fi
''
