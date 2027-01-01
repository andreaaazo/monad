# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  lib,
  pam,
  pkgs,
}:
pkgs.runCommand "test-login-greetings"
  {
    nativeBuildInputs = [ pkgs.python3 ];
    login = pam.services.login.text;
    sshd = pam.services.sshd.text;
    passAsFile = [
      "login"
      "sshd"
    ];
  }
  ''
    died() {
      printf "$1%s\n" \
        $'monad-boot: not known whether a command is left to type, for its greeting failed. To look, type:\n  sudo monad-boot status' \
        "disks: not known, for their greeting failed. To look, run monad-disks status" \
        "services, clock, space: not known, for their greeting failed. To look, run systemctl --failed; timedatectl; df --human-readable"
      printf ended
    }

    enters() {
      local -r service=$1 state=$2 expected=$3
      local -r folder=$PWD/$service-$state
      local rules="$service"Path said
      mkdir "$folder"
      cp "$state" "$folder/greeting"
      [[ $state != unreadable ]] || chmod 0 "$folder/greeting"
      echo 'session required ${pam.package}/lib/security/pam_permit.so' >"$folder/$service"
      grep '^session .* # monad-' "''${!rules}" |
        sed --regexp-extended "s|/nix/store/[^ ]*/bin/monad-[a-z]+-greeting|$folder/greeting|" >>"$folder/$service"
      said=$(python3 ${./greetings.py} ${pam.package}/lib/libpam.so.0 "$folder" "$service" 2>&1 && echo ended) || said+=" and it fails"
      if [[ $said != "$expected" ]]; then
        printf 'who enters by %s, with each greeting %s, reads:\n%s\nnot:\n%s\n' "$service" "$state" "$said" "$expected" >&2
        return 1
      fi
    }

    printf '#!%s\n%s\n' "$SHELL" 'echo "it speaks: $*"' >sound
    printf '#!%s\n%s\n' "$SHELL" 'kill -KILL $$' >killed
    printf '#!%s\n%s\n' "$SHELL" 'trap "" TERM; ${lib.getExe' pkgs.coreutils "sleep"} 60; echo late' >endless
    cp sound unreadable
    chmod +x sound killed endless unreadable

    running=()
    for service in login sshd; do
      enters "$service" sound $'it speaks: \nit speaks: \nit speaks: btrfs,vfat\nended' & running+=($!)
      enters "$service" killed "$(died "")" & running+=($!)
      enters "$service" endless "$(died "")" & running+=($!)
      enters "$service" unreadable \
        "$(died "timeout: failed to run command '$PWD/$service-unreadable/greeting': Permission denied\n")" & running+=($!)
    done
    for each in "''${running[@]}"; do
      wait "$each"
    done
    touch "$out"
  ''
