# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  pkgs,
  python,
  toPythonModule,
}:
files:
toPythonModule (
  pkgs.runCommand "modules-of-a-driver"
    {
      inherit files;
      nativeBuildInputs = [ pkgs.ty ];
    }
    ''
      folder=$out/${python.sitePackages}
      mkdir -p "$folder"
      cd "$folder"
      for file in $files; do
        cp "$file" "$(stripHash "$file")"
      done
      ty check --extra-search-path ${pkgs.path + "/nixos/lib/test-driver/src"}
    ''
)
