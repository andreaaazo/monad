// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
window.ARMORER_ROLES = [
  {
    a: "surface.pressed",
    b: "surface.pressed",
    c: "surface.raised",
    part: "Button, list of choices and segment, under the pointer or open",
  },
  {
    a: "surface.pressed",
    b: "surface.pressed",
    c: "surface.raised",
    part: "Quiet button, under the pointer or open",
  },
  {
    a: "surface.pressed",
    b: "surface.raised",
    c: "surface.raised",
    part: "Row and tab, under the pointer",
  },
  {
    a: "none",
    b: "none",
    c: "surface.raised",
    part: "Row chosen",
  },
  {
    a: "surface.pressed",
    b: "surface.page",
    c: "surface.raised",
    part: "Entry of a menu, under the pointer",
  },
  {
    a: "none",
    b: "none",
    c: "surface.raised",
    part: "Entry of a menu, chosen",
  },
  {
    a: "surface.page",
    b: "surface.raised",
    c: "surface.page",
    part: "Menu and tip",
  },
  {
    a: "its own, under a veil",
    b: "its own, under a veil",
    c: "text.disabled, with no veil",
    part: "Text of the page behind a dialog (it belongs to the elevation, and moves with it)",
  },
];
