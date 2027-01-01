# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ lib, pkgs }:
let
  whole = pkgs.grub2_efi;
in
{
  font = pkgs.runCommandLocal "unicode.pf2" {
    inherit (whole) version;
  } "cp ${whole}/share/grub/unicode.pf2 $out";

  platform =
    {
      format,
      from ? whole,
      images,
      modules,
    }:
    pkgs.runCommandLocal "grub-${format}" { inherit (from) version; } ''
      mkdir "$out"
      cd ${from}/lib/grub/${format}
      cp moddep.lst ${lib.escapeShellArgs images} "$out"
      declare -A needs
      while IFS=: read -r module others; do needs[$module]=$others; done <moddep.lst
      take() {
        local module
        for module; do
          if [[ ! -e $out/$module.mod ]]; then
            cp "$module.mod" "$out"
            take ''${needs[$module]-}
          fi
        done
      }
      take ${lib.escapeShellArgs modules}
    '';

  programs =
    pkgs.runCommandLocal "grub-programs"
      {
        inherit (whole) version;
        disallowedReferences = [ whole ];
        nativeBuildInputs = [ pkgs.removeReferencesTo ];
      }
      ''
        mkdir --parents "$out/bin"
        cp ${whole}/bin/{grub-editenv,grub-mkimage} "$out/bin"
        chmod u+w "$out"/bin/*
        remove-references-to -t ${whole} "$out"/bin/*
      '';
}
