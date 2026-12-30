# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  python,
  toPythonModule,
  writeTextDir,
}:
file:
toPythonModule (
  writeTextDir "${python.sitePackages}/${baseNameOf file}" (
    builtins.readFile file
  )
)
