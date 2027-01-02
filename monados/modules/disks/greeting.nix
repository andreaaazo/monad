# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  coreutils,
  monad-disks,
  startProgram ? "/etc/monad-disks/start-program",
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

    hear ${startProgram} left-to-type || true
    left="$code $said"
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
    case $left in
      "0 nothing") ;;
      "0 restart") step="the restart above is enough" ;;
      "0 command") step="after the command above, $restart" ;;
      *) step="once sudo monad-boot status says that this version stays, $restart" ;;
    esac
    faults=''${faults//"$restart"/"$step"}
    printf '%s' "''${faults:-disks: whole$'\n'}"
  '';
}
