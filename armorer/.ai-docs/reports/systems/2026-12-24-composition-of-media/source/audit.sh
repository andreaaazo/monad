#!/bin/bash
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
set -euo pipefail
export NODE_NO_WARNINGS=1
audit() { node lib/tool.mjs audit "$@" || true; }
for name in cover-result cover-worse cover-open; do
  audit "${name}.html" --w 1200 --h 630 --fixed --factor 0.325
done
for name in water dry trend share unclear long method decision; do
  for theme in light dark; do
    audit "slide-${name}.html" --w 1920 --h 1080 --fixed --factor 0.6667 --theme "${theme}"
  done
done
audit slide-open.html --w 1920 --h 1080 --fixed --factor 0.6667
audit sheet-garden.html --w 794 --h 1123 --fixed --a4
audit brand-wide.html --w 2048 --h 1152 --fixed --factor 0.7
