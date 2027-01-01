# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  coreutils,
  monad-boot ? "/run/current-system/sw/bin/monad-boot",
  monad-disks,
  util-linux,
  writeShellApplication,
}:
writeShellApplication {
  name = "monad-disks-greeting";
  inheritPath = false;
  runtimeInputs = [
    coreutils
    monad-disks
    util-linux
  ];
  text = ''
    readonly restart="run sudo systemctl reboot"

    ask() {
      local code=0 said
      said=$(timeout 2 "$@" 2>&1) || code=$?
      printf '%s\0%s\0' "$code" "$said"
    }

    unknown() {
      echo "disks: not known, for their state did not read. To look, run monad-disks status"
      exit 0
    }

    code="" said=""
    hear() {
      local answer
      exec {answer}< <(exec 2>/dev/null; ask "$@")
      IFS= read -r -d "" -t 3 -u "$answer" code && IFS= read -r -d "" -t 3 -u "$answer" said
    }

    hear ${monad-boot} stays || true
    waits=$code typed=$said
    hear setpriv --reuid=nobody --regid=nogroup --clear-groups monad-disks status || unknown

    faults="" red="" shown=""
    while IFS= read -r line; do
      case $line in
        "  "*) ;;
        *": whole") shown="" ;;
        *": whole, but "*)
          shown=""
          faults+=$line$'\n'
          ;;
        *": not whole") red=yes shown=yes ;;
        *) unknown ;;
      esac
      [[ -z $shown ]] || faults+=$line$'\n'
    done <<<"$said"

    case $code in
      0) [[ -z $red ]] || unknown ;;
      1) [[ -n $red ]] || unknown ;;
      3)
        [[ -z $red ]] || unknown
        faults+="disks: whole, but a read or the try of the key stick is late: run monad-disks status to see which"$'\n'
        ;;
      *) unknown ;;
    esac

    step=$restart
    case $waits in
      0 | 64 | 127) ;;
      65)
        step="after the command above, $restart"
        [[ $typed != *"sudo systemctl reboot"* ]] || step="the restart above is enough"
        ;;
      *) step="once sudo monad-boot status says that this version stays, $restart" ;;
    esac
    faults=''${faults//"$restart"/"$step"}
    printf '%s' "''${faults:-disks: whole$'\n'}"
  '';
}
