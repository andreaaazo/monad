# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ monad }: {
  InaccessiblePaths = [
    "/dev/pts"
    "/dev/shm"
    "/var/log"
    "-/media"
    "-/mnt"
    "-/run/log"
    "-/run/media"
    "-/run/secrets.d"
  ];
  PrivatePIDs = true;
  TemporaryFileSystem = "${monad.persistence.root}:ro";
}
