// SPDX-FileCopyrightText: 2026 Andrea Zorzi
//
// SPDX-License-Identifier: AGPL-3.0-or-later

// Invented data: a controller that waters a garden by what the soil measures, against a timer.
// Run: node data.mjs > data.json
import { writeFileSync } from "node:fs";

const random = (seed) => () => {
  seed = (seed + 0x6d2b79f5) | 0;
  let t = Math.imul(seed ^ (seed >>> 15), 1 | seed);
  t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
  return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
};
const next = random(20261223);
const normal = () =>
  Math.sqrt(-2 * Math.log(1 - next())) * Math.cos(2 * Math.PI * next());
const clamp = (x, low, high) => Math.min(high, Math.max(low, x));

const days = 60;
const pairs = 12;
const plan = {
  daily: 8,
  dry: 14,
  full: 40,
  litresPerPoint: 3.1,
  metres: 2,
  pour: 11,
  threshold: 17,
  when: "1 June to 30 July 2026",
};
const hot = (day) => day > 35 && day < 44;
const weather = Array.from(
  {
    length: days,
  },
  (_, day) => ({
    loss:
      clamp(
        1.95 + 0.75 * Math.sin((day / days) * Math.PI) + 0.45 * normal(),
        0.6,
        3.6,
      ) + (hot(day) ? 2.4 : 0),
    rain: next() < 0.13 ? 2 + 7 * next() : 0,
  }),
);

const grow = (bed, watered) => {
  let soil = 26;
  let litres = 0;
  let dryDays = 0;
  const pours = [];
  const water = [];
  for (const { loss, rain } of weather) {
    const pour = watered(soil + bed.error + 0.7 * normal());
    litres += pour * bed.flow;
    pours.push(Math.round(100 * pour * bed.flow) / 100);
    soil = clamp(
      soil + (pour * bed.flow) / plan.litresPerPoint + rain,
      0,
      plan.full,
    );
    soil = clamp(soil - loss * bed.thirst * (0.55 + soil / 58), 0, plan.full);
    if (soil < plan.dry) dryDays += 1;
    water.push(Math.round(soil * 10) / 10);
  }
  return {
    dryDays,
    litres: Math.round(litres),
    pours,
    water,
  };
};
const beds = Array.from(
  {
    length: pairs,
  },
  (_, index) => {
    const thirst = clamp(1.12 + 0.08 * normal(), 0.8, 1.5);
    const bed = () => ({
      error: normal() + 0.4,
      flow: clamp(1 + 0.035 * normal(), 0.9, 1.1),
      thirst: thirst * clamp(1 + 0.05 * normal(), 0.9, 1.1),
    });
    return {
      pair: index + 1,
      soil: grow(bed(), (read) => (read < plan.threshold ? plan.pour : 0)),
      timer: grow(bed(), () => plan.daily),
    };
  },
);

const mean = (list) => list.reduce((sum, x) => sum + x, 0) / list.length;
const again = random(7);
const resample = (measure) => {
  const out = Array.from(
    {
      length: 10000,
    },
    () => {
      const pick = Array.from(
        {
          length: pairs,
        },
        () => beds[Math.floor(again() * pairs)],
      );
      return measure(pick);
    },
  ).sort((a, b) => a - b);
  return [
    out[249],
    out[9749],
  ];
};
const saved = (list) =>
  1 -
  mean(list.map((b) => b.soil.litres)) / mean(list.map((b) => b.timer.litres));
const drier = (list) =>
  mean(list.map((b) => b.soil.dryDays)) -
  mean(list.map((b) => b.timer.dryDays));

const weigh = random(41);
const bell = () =>
  Math.sqrt(-2 * Math.log(1 - weigh())) * Math.cos(2 * Math.PI * weigh());
for (const bed of beds) {
  const ground = 2.35 + 0.3 * bell();
  bed.soil.weeds = Math.round(100 * (ground - 0.04 + 0.22 * bell())) / 100;
  bed.timer.weeds = Math.round(100 * (ground + 0.22 * bell())) / 100;
}

const weeds = (list) =>
  1 -
  mean(list.map((b) => b.soil.weeds)) / mean(list.map((b) => b.timer.weeds));
const total = (side) => beds.reduce((sum, bed) => sum + bed[side].litres, 0);

const result = {
  beds,
  days,
  dry: {
    difference: drier(beds),
    interval: resample(drier),
    soil: mean(beds.map((b) => b.soil.dryDays)),
    timer: mean(beds.map((b) => b.timer.dryDays)),
    worse: beds.filter((b) => b.soil.dryDays > b.timer.dryDays).length,
  },
  hot: weather.flatMap((_, day) =>
    hot(day)
      ? [
          day,
        ]
      : [],
  ),
  invented: true,
  plan,
  rain: weather.map(({ rain }) => Math.round(10 * rain) / 10),
  total: {
    soil: total("soil"),
    timer: total("timer"),
  },
  water: {
    interval: resample(saved),
    less: beds.filter((b) => b.soil.litres < b.timer.litres).length,
    saved: saved(beds),
    soil: mean(beds.map((b) => b.soil.litres)),
    timer: mean(beds.map((b) => b.timer.litres)),
  },
  weeds: {
    interval: resample(weeds),
    less: beds.filter((b) => b.soil.weeds < b.timer.weeds).length,
    saved: weeds(beds),
    soil: mean(beds.map((b) => b.soil.weeds)),
    timer: mean(beds.map((b) => b.timer.weeds)),
  },
};
writeFileSync(1, `${JSON.stringify(result, null, 2)}\n`);
