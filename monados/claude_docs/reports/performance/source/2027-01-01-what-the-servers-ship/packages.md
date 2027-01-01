<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# What the two servers hold, package by package

MiB of NAR on the systems of `f32a7521`, and what the audit says of each.

| Package | Outputs | Cloud | Home | Verdict | Why |
| --- | --- | --- | --- | --- | --- |
| `linux-firmware` | pc-server-zstd | – | 204.16 | narrowed | 204 to 156: no driver reads the rest. Graphics stay (ADR 0172) |
| `linux` | modules | 160.62 | 160.62 | narrowed | modules 138.4: 32.7 of Wi-Fi, TV, radio and laptop sound go; `System.map` 8.9, upstream |
| `systemd` |  | 48.68 | 48.68 | needed | the system; parts unused come whole |
| `initrd-linux` |  | 28.16 | 39.79 | narrowed | opens the disk; TPM and bcache out of it with the work on units at rest |
| `icu4c` |  | 39.69 | 39.69 | upstream | Nix needs three small libraries of Boost; text for nixpkgs written |
| `grub` |  | 38.55 | 38.55 | narrowed | writes the start; cut by the work on what we chose |
| `glibc` | 94, 94-bin, 94-getent | 36.91 | 36.91 | needed | the C and C++ libraries; character sets 23.1 and sanitizers 6.2 have no option |
| `util-linux` | bin, lastlog, lib, login, mount, swap | 24.43 | 24.43 | needed | `mount`, `lsblk`, `findmnt`, `nsenter` of the way back; 11.9 are translations |
| `boost` |  | 16.12 | 16.12 | upstream | Nix needs three small libraries of Boost; text for nixpkgs written |
| `nh` |  | 14.27 | 14.27 | needed | the weekly cleanup and the update (nh); what changes in it (dix) |
| `gnupg` |  | 14.22 | 14.22 | narrowed | signs the start; cut by the same work; 1.3 more is systemd-importd's |
| `hwdb.bin` |  | 13.24 | 13.24 | narrowed | 13.2 to 0.4: names of makers go, every rule with an effect stays |
| `coreutils-full` |  | 12.59 | 12.59 | gone | the plain one is there already, with the same commands; 10.7 were translations |
| `util-linux-minimal` | bin, lib, login, mount, swap | 11.48 | 11.48 | shared | systemd links it; its commands 8.9 could go once GRUB is cut |
| `file` |  | 10.54 | 10.54 | stays, decided | an owner mends the address of a cloud server at its console with no network |
| `gcc` | lib, libgcc | 10.51 | 10.51 | needed | the C and C++ libraries; character sets 23.1 and sanitizers 6.2 have no option |
| `aws-lc` | bin, dev | 10.24 | 10.24 | shared | TLS of `nh` and of Nix's S3; its headers 5.1 are a leak, upstream |
| `sbctl` |  | 10.02 | 10.02 | goes | signs the start, as `sbsign` does; by the same work |
| `openssl` |  | 9.00 | 9.00 | shared | SSH, the disk, downloads |
| `openssh` |  | 8.82 | 8.82 | needed | the way in |
| `db` |  | 7.84 | 7.84 | shared | PAM, iproute2, SASL: two versions, no option |
| `linux-headers-static` |  | 7.27 | 7.27 | upstream | leaked by the setuid wrappers; text written |
| `bash-interactive` |  | 7.10 | 7.10 | needed | the shell of who works on the server, and of our scripts |
| `nix-store` |  | 6.79 | 6.79 | needed | builds and keeps the versions |
| `btrfs-progs` |  | 6.47 | 6.47 | needed | the file system; `btrfs-convert` brings e2fsprogs 4.9, a build of ours to drop |
| `sqlite` |  | 5.99 | 5.99 | shared | library of dix, gnupg, nh |
| `monad-guard` |  | 5.85 | 5.85 | needed | ours: writes the start, guards and confirms a version |
| `p11-kit` |  | 5.80 | 5.80 | shared | library of gnutls, systemd |
| `monad-disks` |  | – | 5.75 | needed | ours: the disks; `monad-arrays`, 1.7, leaves the running system |
| `e2fsprogs` |  | 4.85 | 4.85 | upstream | of `btrfs-convert` alone |
| `nix` |  | 4.67 | 4.67 | needed | builds and keeps the versions |
| `openldap` |  | 4.51 | 4.51 | shared | library of gnupg |
| `shadow` |  | 4.43 | 4.43 | needed | accounts, login and `sudo` |
| `elfutils` |  | 4.42 | 4.42 | shared | libraries of systemd, SSH and coreutils |
| `iproute2` |  | 4.39 | 4.39 | needed | `ip`, `ss`, `ping`: steps and tests type them |
| `bind` | host, lib | 4.24 | 4.24 | goes | `host`, `nc`, `cpio`, `patch`: nobody calls them |
| `gnutls` |  | 4.17 | 4.17 | shared | library of chrony, gnupg, libmicrohttpd |
| `ncurses` |  | 3.70 | 3.70 | needed | the shell of who works on the server, and of our scripts |
| `cryptsetup` | bin | 3.63 | 3.63 | needed | opens the disk; the rules of device-mapper |
| (configuration) |  | 3.52 | 3.63 | needed | units, `/etc`, PAM, udev rules: written by NixOS from our options |
| `gawk` |  | 3.60 | 3.60 | needed | the shell of who works on the server, and of our scripts |
| `tpm2-tss` |  | 3.44 | 3.44 | shared | systemd links it; out of the initrd with the work on units at rest |
| `nix-expr` |  | 3.40 | 3.40 | needed | builds and keeps the versions |
| `lvm2` | bin, lib, scripts | 3.32 | 3.32 | needed | opens the disk; the rules of device-mapper |
| `libressl` | nc | 3.03 | 3.03 | goes | `host`, `nc`, `cpio`, `patch`: nobody calls them |
| `glibc-locales` | 94 | 2.93 | 2.93 | shared | the language `en_US`, a default: `C.UTF-8` is inside glibc; not verified that nothing sorts by it |
| `krb5` | lib | 2.80 | 2.80 | shared | library of bind, curl |
| `switch-to-configuration` |  | 2.80 | 2.80 | needed | starts, switches and stops the system |
| `nix-util` |  | 2.77 | 2.77 | needed | builds and keeps the versions |
| `gnutar` |  | 2.73 | 2.73 | needed | the shell of who works on the server, and of our scripts |
| `nano` |  | 2.68 | 2.68 | stays, decided | an owner mends the address of a cloud server at its console with no network |
| `sudo-rs` |  | 2.64 | 2.64 | needed | accounts, login and `sudo` |
| `kbd` |  | 2.62 | 2.62 | needed | the keyboard of the console |
| `libx11` |  | 2.61 | 2.61 | upstream | D-Bus is built with X11; ours would rebuild systemd |
| `grub-i386-pc` |  | 2.36 | 2.36 | narrowed | writes the start; cut by the work on what we chose |
| `procps` |  | 2.32 | 2.32 | needed | the shell of who works on the server, and of our scripts |
| `systemd-minimal-libs` |  | 2.32 | 2.32 | needed | the system; parts unused come whole |
| `freetype` |  | 2.23 | 2.23 | shared | library of fontconfig, grub |
| `libbpf` |  | 2.19 | 2.19 | shared | libraries of systemd, SSH and coreutils |
| `iptables` | lib | 2.18 | 2.18 | needed | the firewall |
| `libcap` | lib | 2.12 | 2.12 | shared | `setcap` for two wrappers, which another work takes away |
| `tzdata` |  | 2.03 | 2.03 | needed | certificates, names of ports, time zones |
| `pcre2` |  | 2.02 | 2.02 | shared | libraries of systemd, SSH and coreutils |
| `libunistring` |  | 1.99 | 1.99 | shared | library of gnutls, libidn2, libpsl |
| `fontconfig` | bin, lib | 1.94 | 1.94 | goes | no screen; with the work on units at rest |
| `linux-pam` |  | 1.90 | 1.90 | needed | accounts, login and `sudo` |
| `libgcrypt` | lib | 1.86 | 1.86 | shared | library of gnupg |
| `findutils` |  | 1.84 | 1.84 | needed | the shell of who works on the server, and of our scripts |
| `bash` |  | 1.80 | 1.80 | needed | the shell of who works on the server, and of our scripts |
| `coreutils` |  | 1.67 | 1.67 | needed | the shell of who works on the server, and of our scripts |
| `libgit2` | lib | 1.67 | 1.67 | shared | library of nix-fetchers |
| `nix-fetchers` |  | 1.59 | 1.59 | needed | builds and keeps the versions |
| `diffutils` |  | 1.56 | 1.56 | needed | the shell of who works on the server, and of our scripts |
| `curl` | bin | 1.55 | 1.55 | shared | Nix, systemd; the command, 0.3, for who looks at the network |
| `s2n-tls` |  | 1.54 | 1.54 | shared | library of aws-c-auth, aws-c-event-stream, aws-c-http |
| `gmp-with-cxx` |  | 1.50 | 1.50 | shared | libraries of systemd, SSH and coreutils |
| `nsncd` |  | 1.48 | 1.48 | needed | accounts, login and `sudo` |
| `libxml2` |  | 1.46 | 1.46 | shared | library of bind, libarchive |
| `libxcb` |  | 1.38 | 1.38 | upstream | D-Bus is built with X11; ours would rebuild systemd |
| `dix` |  | 1.35 | 1.35 | needed | the weekly cleanup and the update (nh); what changes in it (dix) |
| `zstd` | bin | 1.26 | 1.26 | needed | the shell of who works on the server, and of our scripts |
| `bash-completion` |  | 1.21 | 1.21 | can go | tools of an installer, and completions: 1.4 MiB, not proposed |
| `aws-c-common` |  | 1.19 | 1.19 | shared | library of aws-c-auth, aws-c-cal, aws-c-compression |
| `mdadm` |  | – | 1.18 | needed | the arrays and the partitions of a server at home |
| `aws-crt-cpp` |  | 1.16 | 1.16 | shared | library of nix-store |
| `libtpms` | unstable-2026-05-06 | 1.15 | 1.15 | shared | systemd links it; out of the initrd with the work on units at rest |
| `cpio` |  | 1.11 | 1.11 | goes | `host`, `nc`, `cpio`, `patch`: nobody calls them |
| `make-initrd-ng` |  | 1.08 | 1.08 | needed | starts, switches and stops the system |
| `nix-cmd` |  | 1.07 | 1.07 | needed | builds and keeps the versions |
| `xz` | bin | 1.05 | 1.05 | needed | the shell of who works on the server, and of our scripts |
| `nss-cacert` | p11kit | 1.04 | 1.04 | needed | certificates, names of ports, time zones |
| `jemalloc` |  | 1.03 | 1.03 | shared | library of bind |
| `mimalloc` |  | 1.03 | 1.03 | shared | library of nix |
| `libfido2` |  | 1.03 | 1.03 | shared | library of openssh, systemd |
| `dbus` | lib | 1.02 | 1.02 | needed | the bus of systemd |
| `nix-flake` |  | 0.97 | 0.97 | needed | builds and keeps the versions |
| `zram-generator` |  | 0.97 | 0.97 | needed | starts, switches and stops the system |
| `brotli` | lib | 0.95 | 0.95 | shared | library of curl, fontconfig |
| `libarchive` | lib | 0.92 | 0.92 | shared | library of nix-util, systemd |
| `gptfdisk` |  | – | 0.92 | needed | the arrays and the partitions of a server at home |
| `gnugrep` |  | 0.91 | 0.91 | needed | the shell of who works on the server, and of our scripts |
| `cracklib` |  | 0.90 | 0.90 | shared | library of libpwquality |
| `libgpg-error` |  | 0.87 | 0.87 | shared | library of gnupg, libassuan, libgcrypt |
| `aws-c-io` |  | 0.80 | 0.80 | shared | library of aws-c-auth, aws-c-event-stream, aws-c-http |
| `dejavu-fonts-minimal` |  | 0.73 | 0.73 | goes | no screen; with the work on units at rest |
| `nettle` |  | 0.71 | 0.71 | shared | library of chrony, gnutls |
| `gnused` |  | 0.70 | 0.70 | needed | the shell of who works on the server, and of our scripts |
| `iputils` |  | 0.69 | 0.69 | needed | `ip`, `ss`, `ping`: steps and tests type them |
| `oniguruma` | lib | 0.68 | 0.68 | shared | library of jq |
| `nixos-init` |  | 0.68 | 0.68 | needed | starts, switches and stops the system |
| `libsodium` | unstable-2026-11-26 | 0.67 | 0.67 | shared | library of nix-util, openldap |
| `aws-c-http` |  | 0.65 | 0.65 | shared | library of aws-c-auth, aws-c-mqtt, aws-c-s3 |
| `cyrus-sasl` |  | 0.62 | 0.62 | shared | library of openldap |
| `onetbb` |  | 0.62 | 0.62 | shared | library of libblake3 |
| `libapparmor` |  | 0.60 | 0.60 | shared | libraries of systemd, SSH and coreutils |
| `aws-c-mqtt` |  | 0.58 | 0.58 | shared | library of aws-crt-cpp |
| `chrony` |  | 0.57 | 0.57 | needed | the clock |
| `userborn` |  | 0.55 | 0.55 | needed | accounts, login and `sudo` |
| `iana-etc` |  | 0.54 | 0.54 | needed | certificates, names of ports, time zones |
| `aws-c-s3` |  | 0.53 | 0.53 | shared | library of aws-crt-cpp |
| `ngtcp2` |  | 0.52 | 0.52 | shared | library of curl |
| `readline` |  | 0.49 | 0.49 | shared | library of bash-interactive, gnupg |
| `libxt` |  | 0.48 | 0.48 | can go | X11 through `su`; an option, 1.0 MiB |
| `jq` | bin | 0.47 | 0.47 | needed | the writer of the start |
| `hwloc` | lib | 0.47 | 0.47 | shared | library of onetbb |
| `sbsigntool` |  | 0.44 | 0.44 | needed | the writer of the start |
| `aws-c-auth` |  | 0.43 | 0.43 | shared | library of aws-c-s3, aws-crt-cpp, nix-store |
| `audit` | lib | 0.43 | 0.43 | shared | libraries of systemd, SSH and coreutils |
| `dbus-broker` |  | 0.41 | 0.41 | needed | the bus of systemd |
| `efivar` |  | 0.41 | 0.41 | needed | the writer of the start |
| `nix-main` |  | 0.38 | 0.38 | needed | builds and keeps the versions |
| `fuse` |  | 0.38 | 0.38 | shared | library of grub |
| `libpwquality` | lib | 0.37 | 0.37 | shared | library of systemd |
| `less` |  | 0.36 | 0.36 | needed | the shell of who works on the server, and of our scripts |
| `liburcu` |  | 0.36 | 0.36 | shared | library of bind |
| `expat` |  | 0.36 | 0.36 | shared | library of dbus, dbus-broker, fontconfig |
| `libidn2` |  | 0.36 | 0.36 | shared | library of bind, curl |
| `lowdown` | lib | 0.34 | 0.34 | shared | library of nix-cmd |
| `publicsuffix-list` | unstable-2026-12-01 | 0.34 | 0.34 | shared | library of libpsl |
| `kmod` | lib | 0.33 | 0.33 | needed | loads the drivers |
| `libcpuid` |  | 0.33 | 0.33 | shared | library of nix-expr, nix-util |
| `libssh2` |  | 0.33 | 0.33 | shared | library of curl, libgit2 |
| `libksba` |  | 0.33 | 0.33 | shared | library of gnupg |
| `libnftnl` |  | 0.32 | 0.32 | needed | the firewall |
| `boehm-gc` |  | 0.31 | 0.31 | shared | library of nix, nix-cmd, nix-expr |
| `libuv` |  | 0.28 | 0.28 | shared | library of bind |
| `libpng-apng` |  | 0.27 | 0.27 | shared | library of fontconfig, freetype |
| `libmicrohttpd` |  | 0.27 | 0.27 | shared | library of systemd |
| `mtools` |  | 0.27 | 0.27 | needed | checks the start partition; `mtools` comes beside it |
| `libedit` | 3.1 | 0.27 | 0.27 | shared | libraries of systemd, SSH and coreutils |
| `kexec-tools` |  | 0.26 | 0.26 | not verified | `prepare-kexec`, a default that no step uses |
| `lz4` | lib | 0.26 | 0.26 | shared | library of systemd, systemd-minimal-libs |
| `json-c` |  | 0.25 | 0.25 | shared | library of bind, cryptsetup, elfutils |
| `acl` | bin | 0.24 | 0.24 | needed | the shell of who works on the server, and of our scripts |
| `busybox` |  | 0.23 | 0.23 | needed | the shell of Nix's sandbox |
| `nghttp3` |  | 0.23 | 0.23 | shared | library of curl |
| `dosfstools` |  | 0.23 | 0.23 | needed | checks the start partition; `mtools` comes beside it |
| `nghttp2` | lib | 0.22 | 0.22 | shared | library of bind, curl |
| `libnetfilter_conntrack` |  | 0.20 | 0.20 | shared | library of iptables |
| `patch` |  | 0.20 | 0.20 | goes | `host`, `nc`, `cpio`, `patch`: nobody calls them |
| `libseccomp` | lib | 0.19 | 0.19 | shared | libraries of systemd, SSH and coreutils |
| `xgcc` | libgcc | 0.19 | 0.19 | needed | the C and C++ libraries; character sets 23.1 and sanitizers 6.2 have no option |
| `aws-c-sdkutils` |  | 0.19 | 0.19 | shared | library of aws-c-auth, aws-c-s3, aws-crt-cpp |
| `aws-c-event-stream` |  | 0.18 | 0.18 | shared | library of aws-crt-cpp |
| `aws-c-cal` |  | 0.18 | 0.18 | shared | library of aws-c-auth, aws-c-event-stream, aws-c-http |
| `gzip` |  | 0.17 | 0.17 | needed | the shell of who works on the server, and of our scripts |
| `libcap-ng` |  | 0.17 | 0.17 | shared | library of audit, dbus, util-linux |
| `attr` | bin | 0.17 | 0.17 | needed | the shell of who works on the server, and of our scripts |
| `aws-checksums` |  | 0.17 | 0.17 | shared | library of aws-c-event-stream, aws-c-s3, aws-crt-cpp |
| `lzo` |  | 0.16 | 0.16 | shared | library of btrfs-progs |
| `libxmu` |  | 0.16 | 0.16 | can go | X11 through `su`; an option, 1.0 MiB |
| `libusb` |  | 0.16 | 0.16 | shared | library of gnupg |
| `popt` |  | 0.16 | 0.16 | shared | library of cryptsetup, efibootmgr, gptfdisk |
| `bzip2` | bin | 0.15 | 0.15 | needed | the shell of who works on the server, and of our scripts |
| `libxcrypt` |  | 0.15 | 0.15 | shared | library of cyrus-sasl, linux-pam, mkpasswd |
| `ed` |  | 0.14 | 0.14 | goes | `host`, `nc`, `cpio`, `patch`: nobody calls them |
| `llhttp` |  | 0.14 | 0.14 | shared | library of libgit2 |
| `zlib` |  | 0.13 | 0.13 | shared | library of boost, btrfs-progs, cracklib |
| `jansson` |  | 0.13 | 0.13 | needed | the firewall |
| `libice` |  | 0.12 | 0.12 | can go | X11 through `su`; an option, 1.0 MiB |
| `nix-nswrapper` |  | 0.12 | 0.12 | needed | builds and keeps the versions |
| `bcache-tools` |  | 0.12 | 0.12 | goes | no layout has bcache; same work |
| `c-dvar` |  | 0.12 | 0.12 | shared | library of dbus-broker |
| `libpsl` |  | 0.12 | 0.12 | shared | library of curl |
| `mailcap` |  | 0.11 | 0.11 | shared | library of sbctl |
| `pcsclite` | lib | 0.11 | 0.11 | shared | library of gnupg, libfido2, sbctl |
| `libblake3` |  | 0.11 | 0.11 | shared | library of nix-util |
| `nss_wrapper` |  | 0.11 | 0.11 | needed | starts, switches and stops the system |
| `libassuan` |  | 0.10 | 0.10 | shared | library of gnupg |
| `libbsd` |  | 0.10 | 0.10 | shared | library of shadow |
| `libtasn1` |  | 0.10 | 0.10 | shared | library of gnutls, p11-kit |
| `libffi` |  | 0.10 | 0.10 | shared | library of p11-kit |
| `libxext` |  | 0.10 | 0.10 | can go | X11 through `su`; an option, 1.0 MiB |
| `libcbor` |  | 0.09 | 0.09 | shared | library of libfido2 |
| `tcb` |  | 0.09 | 0.09 | needed | accounts, login and `sudo` |
| `efibootmgr` |  | 0.08 | 0.08 | needed | the writer of the start |
| `libmd` |  | 0.08 | 0.08 | shared | library of libbsd |
| `xauth` |  | 0.07 | 0.07 | can go | X11 through `su`; an option, 1.0 MiB |
| `qrencode` |  | 0.06 | 0.06 | shared | library of systemd |
| `fstrm` |  | 0.06 | 0.06 | shared | library of bind |
| `c-ini` |  | 0.06 | 0.06 | shared | library of dbus-broker |
| `editline` | unstable-2025-05-24 | 0.06 | 0.06 | shared | library of nix-cmd |
| `nix-bash-completions` |  | 0.06 | 0.06 | can go | tools of an installer, and completions: 1.4 MiB, not proposed |
| `libtool` | lib | 0.06 | 0.06 | shared | library of openldap |
| `libnfnetlink` |  | 0.06 | 0.06 | shared | library of iptables, libnetfilter_conntrack |
| `c-rbtree` |  | 0.06 | 0.06 | shared | library of c-ini, dbus-broker |
| `npth` |  | 0.05 | 0.05 | shared | library of gnupg |
| `protobuf-c` | lib | 0.05 | 0.05 | shared | library of bind |
| `libsm` |  | 0.05 | 0.05 | can go | X11 through `su`; an option, 1.0 MiB |
| `libaio` |  | 0.04 | 0.04 | shared | library of lvm2 |
| `keyutils` | lib | 0.04 | 0.04 | shared | library of krb5 |
| `c-shquote` |  | 0.04 | 0.04 | shared | library of dbus-broker |
| `which` |  | 0.04 | 0.04 | needed | the shell of who works on the server, and of our scripts |
| `hostname-debian` | man | 0.03 | 0.03 | needed | the shell of who works on the server, and of our scripts |
| `libmnl` |  | 0.03 | 0.03 | needed | the firewall |
| `aws-c-compression` |  | 0.03 | 0.03 | shared | library of aws-c-auth, aws-c-http, aws-c-mqtt |
| `libxdmcp` |  | 0.03 | 0.03 | upstream | D-Bus is built with X11; ours would rebuild systemd |
| `time` |  | 0.03 | 0.03 | needed | the shell of who works on the server, and of our scripts |
| `mkpasswd` |  | 0.03 | 0.03 | needed | makes the hash of a password |
| `libxau` |  | 0.03 | 0.03 | upstream | D-Bus is built with X11; ours would rebuild systemd |
| `monad-boot-seal` |  | 0.02 | 0.02 | needed | ours: writes the start, guards and confirms a version |
| `monad-boot-mirror` |  | 0.02 | 0.02 | needed | ours: writes the start, guards and confirms a version |
| `c-utf8` |  | 0.02 | 0.02 | shared | library of c-dvar |
| `nixos-install` |  | 0.01 | 0.01 | can go | tools of an installer, and completions: 1.4 MiB, not proposed |
| `monad-boot-bios` |  | 0.01 | 0.01 | needed | ours: writes the start, guards and confirms a version |
| `nixos-enter` |  | 0.01 | 0.01 | can go | tools of an installer, and completions: 1.4 MiB, not proposed |
| `nix-info` |  | 0.00 | 0.00 | can go | tools of an installer, and completions: 1.4 MiB, not proposed |
| `monad-health-greeting` |  | 0.00 | 0.00 | needed | ours: the sealed folder, the greeting, the identity |
| `monad-disks-greeting` |  | – | 0.00 | needed | ours: the disks; `monad-arrays`, 1.7, leaves the running system |
| `monad-disk-readable` |  | – | 0.00 | needed | ours: the disks; `monad-arrays`, 1.7, leaves the running system |
| `monad-files` |  | 0.00 | 0.00 | needed | ours: the sealed folder, the greeting, the identity |
| `monad-disk-answers` |  | – | 0.00 | needed | ours: the disks; `monad-arrays`, 1.7, leaves the running system |
| `monad-ssh-show` |  | 0.00 | 0.00 | needed | ours: the sealed folder, the greeting, the identity |
| `monad-boot-hook` |  | 0.00 | 0.00 | needed | ours: writes the start, guards and confirms a version |
| `sshd.conf-final` |  | 0.00 | 0.00 | needed | the settings of SSH |
| `system-sendmail` |  | – | 0.00 | shared | library of mdadm |
| `monad-boot` |  | 0.00 | 0.00 | needed | ours: writes the start, guards and confirms a version |
| `monad-scrub-cancel` |  | – | 0.00 | needed | ours: the disks; `monad-arrays`, 1.7, leaves the running system |
| `monad-boot-greeting` |  | 0.00 | 0.00 | needed | ours: writes the start, guards and confirms a version |
| `monad-boot-silent` |  | 0.00 | 0.00 | needed | ours: writes the start, guards and confirms a version |

## By kind of file

MiB of the files themselves, before (`f32a7521`) and after all five proposals; a NAR adds some 6.

| Kind | Cloud before | Cloud after | Home before | Home after |
| --- | --- | --- | --- | --- |
| libraries | 219.0 | 209.5 | 219.0 | 209.5 |
| firmware | 0.0 | 0.0 | 203.5 | 155.0 |
| programs | 163.3 | 160.8 | 171.1 | 168.6 |
| drivers of the kernel | 126.6 | 95.9 | 126.6 | 95.9 |
| languages and time zones | 89.6 | 78.1 | 89.6 | 78.1 |
| other data | 58.6 | 57.2 | 58.7 | 57.3 |
| kernel and start image | 43.4 | 43.5 | 55.0 | 55.0 |
| headers and static libraries | 24.2 | 24.2 | 24.2 | 24.2 |
| names of parts | 13.2 | 0.0 | 13.2 | 0.0 |
| GRUB, its modules | 11.8 | 11.8 | 11.8 | 11.8 |
| manuals | 3.1 | 2.8 | 3.1 | 2.8 |
| total | 752.9 | 683.7 | 976.0 | 858.2 |

The 0.4 that is left of `hwdb.bin` is in "other data".

## Headers and static libraries, 24.2

None comes from a program of ours, nor from its build: each is in a package of nixpkgs that puts them in the output that programs link.

| Package | MiB | Who holds it |
| --- | --- | --- |
| `linux-headers-static` | 7.1 | the setuid wrappers, by `propagated-build-inputs` alone |
| `aws-lc`, `dev` | 3.1 | `aws-c-cal`, likewise, for Nix's S3 |
| `boost`, `sqlite`, `elfutils`, `freetype`, `e2fsprogs` | 8.6 | static libraries beside the shared ones, which Nix, `nh`, systemd, GRUB and btrfs link |
| `libbpf`, `libfido2`, `mimalloc`, `json-c` | 2.7 | iproute2 and systemd, OpenSSH, Nix, cryptsetup |
| the rest, `aws-c-*` most of it | 2.7 | Nix's S3 |

To cut one here builds its package, and all that links it, on each server at each update.
