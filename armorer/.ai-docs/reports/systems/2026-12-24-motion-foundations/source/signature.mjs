// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { end, open } from "./lab.mjs";

const read = async (route) => {
  const page = await open({
    page: "brand",
    route,
  });
  const seen = await page.evaluate(async (name) => {
    const { motion } = await import(`../../${name}/motion.js`);
    const all = [];
    for (let i = 0; i <= 260; i++) {
      const { line, picture } = motion.signature.at(i / 260);
      const { lift, light } = line(30, 61);
      all.push([
        lift,
        light,
        picture,
      ]);
    }
    return {
      all,
      duration: motion.signature.duration,
    };
  }, route);
  await page.close();
  return seen;
};
const [a, f] = await Promise.all([
  read("A"),
  read("F"),
]);
let far = 0;
a.all.forEach((row, i) =>
  row.forEach((v, k) => {
    far = Math.max(far, Math.abs(v - f.all[i][k]));
  }),
);
console.log(
  JSON.stringify({
    durations: [
      a.duration,
      f.duration,
    ],
    largest: far,
    moments: a.all.length,
  }),
);
await end();
