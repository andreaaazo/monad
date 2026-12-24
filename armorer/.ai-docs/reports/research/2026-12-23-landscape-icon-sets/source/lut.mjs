// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { writeFileSync } from "node:fs";
import { APCAcontrast, sRGBtoY } from "apca-w3";

const channels = (hex) =>
  [
    1,
    3,
    5,
  ].map((start) => Number.parseInt(hex.slice(start, start + 2), 16));
const themes = {
  dark: {
    control: "#9F9DA5",
    error: "#EABFB9",
    page: "#121319",
    primary: "#F0EDF1",
    secondary: "#D2D0D5",
    success: "#ADD7B5",
    warning: "#DCC8A6",
  },
  light: {
    control: "#817F88",
    error: "#8A423B",
    page: "#F3F1F4",
    primary: "#15161C",
    secondary: "#41414C",
    success: "#376040",
    warning: "#67522D",
  },
};
const table = {};
for (const [theme, colours] of Object.entries(themes)) {
  const page = channels(colours.page);
  for (const [role, hex] of Object.entries(colours)) {
    if (role === "page") continue;
    const ink = channels(hex);
    table[`${theme}/${role}`] = Array.from(
      {
        length: 101,
      },
      (_, percent) => {
        const cover = percent / 100;
        const mixed = ink.map((value, index) =>
          Math.round(value * cover + page[index] * (1 - cover)),
        );
        return +Math.abs(APCAcontrast(sRGBtoY(mixed), sRGBtoY(page))).toFixed(
          1,
        );
      },
    );
  }
}
writeFileSync(`${process.env.WORK}/out/lut.json`, JSON.stringify(table));
