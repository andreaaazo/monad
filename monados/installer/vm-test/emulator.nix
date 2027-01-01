# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ hostPkgs, lib }:
"${lib.getExe' hostPkgs.util-linux "enosys"} --syscall io_uring_setup"
+ " ${hostPkgs.qemu_test}/bin/qemu-system-x86_64"
