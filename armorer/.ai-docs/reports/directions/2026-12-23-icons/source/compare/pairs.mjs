// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { APCAcontrast, sRGBtoY } from "../kit/apca/package/src/apca-w3.js";

const themes = {
  dark: {
    error: "#EABFB9",
    grounds: {
      page: "#121319",
      raised: "#1E1F26",
    },
    primary: "#F0EDF1",
    success: "#ADD7B5",
    warning: "#DCC8A6",
  },
  light: {
    error: "#8A423B",
    grounds: {
      page: "#F3F1F4",
      raised: "#FDFBFE",
    },
    primary: "#15161C",
    success: "#376040",
    warning: "#67522D",
  },
};
const rgb = (h) =>
  [
    1,
    3,
    5,
  ].map((i) => Number.parseInt(h.slice(i, i + 2), 16));
const oklch = (h) => {
  const [r, g, b] = rgb(h).map((v) =>
    v / 255 <= 0.04045 ? v / 255 / 12.92 : ((v / 255 + 0.055) / 1.055) ** 2.4,
  );
  const l = Math.cbrt(0.4122214708 * r + 0.5363325363 * g + 0.0514459929 * b);
  const m = Math.cbrt(0.2119034982 * r + 0.6806995451 * g + 0.1073969566 * b);
  const s = Math.cbrt(0.0883024619 * r + 0.2817188376 * g + 0.6299787005 * b);
  const a = 1.9779984951 * l - 2.428592205 * m + 0.4505937099 * s;
  const c = 0.0259040371 * l + 0.7827717662 * m - 0.808675766 * s;
  const hue = (Math.atan2(c, a) * 180) / Math.PI;
  return `${(0.2104542553 * l + 0.793617785 * m - 0.0040720468 * s).toFixed(3)} ${Math.hypot(a, c).toFixed(3)} ${((hue + 360) % 360).toFixed(1)}`;
};
for (const [theme, { grounds, ...inks }] of Object.entries(themes))
  for (const [ink, h] of Object.entries(inks))
    console.log(
      theme,
      ink,
      h,
      oklch(h),
      ...Object.entries(grounds).map(
        ([n, g]) =>
          `${n} ${g} ${Number(APCAcontrast(sRGBtoY(rgb(h)), sRGBtoY(rgb(g)))).toFixed(1)}`,
      ),
    );
