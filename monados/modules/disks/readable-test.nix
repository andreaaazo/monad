# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  formatScript,
  lib,
  pkgs,
}:
let
  readable = pkgs.callPackage ./readable.nix {
    seconds = 2;
    util-linux = pkgs.symlinkJoin {
      name = "false-disk";
      paths = [
        (pkgs.writeShellScriptBin "blockdev" ''
          [[ $1 == --getsize64 ]] || exit 1
          [[ $2 != *-silent ]] || sleep 60
          exec stat --format=%s -- "$2"
        '')
        (pkgs.writeShellScriptBin "lsblk" ''
          case $* in
            *MOUNTPOINTS*-mounted) printf 'disk \npart /boot\n' ;;
            *MOUNTPOINTS*-mapped) printf 'disk \npart \ncrypt \n' ;;
            *MOUNTPOINTS*-gone) exit 32 ;;
            *MOUNTPOINTS*) printf 'disk \npart \n' ;;
            *) echo "$*: a model, a serial" ;;
          esac
        '')
      ];
    };
  };

  bad = pkgs.writeText "bad.c" ''
    #define _GNU_SOURCE
    #include <dlfcn.h>
    #include <errno.h>
    #include <fcntl.h>
    #include <signal.h>
    #include <stdlib.h>
    #include <unistd.h>

    ssize_t read(int file, void *into, size_t count) {
      ssize_t (*real)(int, void *, size_t) = dlsym(RTLD_NEXT, "read");
      const char *bad = getenv("BAD");
      off_t at = lseek(file, 0, SEEK_CUR);
      sigset_t every;

      if (!bad || !(fcntl(file, F_GETFL) & O_DIRECT) || at > atoll(bad) ||
          at + (off_t)count <= atoll(bad))
        return real(file, into, count);
      sigfillset(&every);
      sigprocmask(SIG_BLOCK, &every, NULL);
      while (getenv("HANGS"))
        pause();
      errno = EIO;
      return -1;
    }

    ssize_t __read_chk(int file, void *into, size_t count, size_t size) {
      return read(file, into, count);
    }
  '';
in
pkgs.runCommandCC "test-disk-readable" { } ''
  $CC -shared -fPIC -o bad.so ${bad}
  disk=$PWD/disk
  size=$(((64 << 20) + 4096))
  truncate --size="$size" "$disk"

  fail() {
    printf 'monad-disk-readable: %s; it said:\n%s\n' "$1" "$(<said)" >&2
    exit 1
  }
  reads() {
    local -r expected=$1 bad=$2
    local found=0
    shift 2
    env LD_PRELOAD="$PWD/bad.so" $bad timeout 20 ${lib.getExe readable} "$@" 2>said || found=$?
    [[ $found == "$expected" ]] || fail "with [$bad] on [$*] it exits $found, not $expected"
  }
  says() {
    grep --quiet --fixed-strings -- "$1" said || fail "it does not say: $1"
  }
  erase='To give up all it may hold, write zeros over it, which can take hours: blkdiscard --force --zeroout'

  reads 0 "" "$disk"
  [[ ! -s said ]] || fail 'a disk that reads is not silent'
  reads 0 BAD=$((32 << 20)) "$disk"
  for at in 0 $(((8 << 20) - 1)) $((size - (8 << 20))) $((size - 1)); do
    reads 74 BAD=$at "$disk"
    says "$disk does not read. It may hold data that looks like none, so it was not formatted. Check its cable and its port, then try again; if it still fails, use another disk."
    says "$erase $disk"
    says "$disk: a model, a serial"
  done
  reads 74 "BAD=0 HANGS=1" "$disk"
  says "$disk gave no answer in 2 seconds"
  reads 74 "" "$disk" "$disk-silent"
  says "$disk-silent gave no answer in 2 seconds"
  for used in mounted mapped gone; do
    reads 74 "" "$disk-$used"
    says "$disk-$used does not read"
    ! grep --quiet blkdiscard said || fail 'it erases what is in use'
  done
  reads 64 ""

  sed "s|/dev/disk/by-path/[^\" ]*|$disk|g; s|/nix/store/[^ ]*/monad-disk-readable|${lib.getExe readable}|" ${formatScript} >format
  formats() {
    truncate --size=0 "$disk"
    truncate --size="$size" "$disk"
    env LD_PRELOAD="$PWD/bad.so" $1 bash format >said 2>&1 || true
  }
  for at in 0 $((size - 1)); do
    formats BAD=$at
    says "$disk does not read"
    cmp --bytes="$size" "$disk" /dev/zero || fail 'a format writes on a disk that does not read'
  done
  printf wrong >/tmp/recovery
  formats ""
  cmp --bytes="$size" "$disk" /dev/zero || fail 'a format writes with a passphrase that no console takes'
  printf 'cbdefghi%.0s' 1 2 3 4 5 6 7 8 >/tmp/recovery
  formats ""
  ! cmp --quiet --bytes="$size" "$disk" /dev/zero || fail 'a format leaves a disk that reads as it was'
  touch "$out"
''
