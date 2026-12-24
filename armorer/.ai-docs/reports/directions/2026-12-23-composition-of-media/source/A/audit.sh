#!/bin/bash
# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
a() { node ../kit/tool.mjs audit "$@" --fixed || true; }
{
  a cover.html --factor 0.325 --w 1200 --h 630
  for p in slide-1 slide-2 slide-3 stylescape; do a "${p}".html --factor 0.6667 --w 1920 --h 1080; done
  for p in slide-2 slide-3; do a "${p}".html --factor 0.6667 --w 1920 --h 1080 --theme dark; done
  a page.html --a4 --w 794 --h 1123
  a brand.html --factor 0.6667 --w 2048 --h 1152
} >audit.txt 2>&1
