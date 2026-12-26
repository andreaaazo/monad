// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

import { pathToFileURL } from "node:url";
import { browser, sleep } from "../shoot.mjs";

const [, , file, out = ""] = process.argv;
const b = await browser();
const faults = [];
const say = (kind, what) => faults.push(`${kind}: ${what}`);
const page = async (
  query,
  size = {
    height: 900,
    width: 1440,
  },
) => {
  const p = await b.page(size);
  await p.open(`${pathToFileURL(file)}${query}`);
  return p;
};
const press = async (p, key) => {
  const text = key === "Enter" ? "\r" : key;
  await p.send("Input.dispatchKeyEvent", {
    key,
    text,
    type: "keyDown",
  });
  await p.send("Input.dispatchKeyEvent", {
    key,
    type: "keyUp",
  });
};
const click = async (p, x, y) => {
  for (const type of [
    "mousePressed",
    "mouseReleased",
  ])
    await p.send("Input.dispatchMouseEvent", {
      button: "left",
      clickCount: 1,
      type,
      x,
      y,
    });
};
const until = async (p, what) => {
  for (let turn = 0; !(await p.evaluate(what)); turn += 1) {
    if (turn > 400) throw new Error(`waited too long for ${what}`);
    await sleep(10);
  }
};
const start = await page("");
const plans = {};
for (const person of [
  1,
  2,
  3,
]) {
  const p = await page(`?person=${person}`);
  plans[person] = await p.evaluate(`(() => {
    const read = (one) => { const box = document.createElement("div"); box.innerHTML = one.html; const front = box.querySelector(one.places.split(",").at(-1)); return { answer: one.answer, at: front?.getAttribute("style") ?? "", form: one.form, held: one.held, low: Boolean(one.low), name: one.name, states: [...box.querySelectorAll("[data-name]")].map((e) => e.dataset.s ?? (e.ariaChecked || e.ariaSelected ? "chosen" : "")).sort().join(), theme: one.theme, words: box.textContent.replace(/\\s+/g, " ") }; };
    return { answers: people.answers(), chosen: people.chosen().map(read), dense: people.dense().map(({ form, name }) => ({ form, name })), layers: people.layers().map(read), use: people.use().map((one) => ({ asks: one.asks.map(([, right]) => right.length), form: one.form, words: one.html.replace(/<input[^>]*value="([^"]*)"[^>]*>/g, "$1").replace(/<[^>]*>/g, " ").replace(/\\s+/g, " ") })) };
  })()`);
}
for (const [person, plan] of Object.entries(plans)) {
  if (plan.layers.length !== 18)
    say("count", `P${person}: ${plan.layers.length} pictures of layers`);
  if (plan.chosen.length !== 6)
    say(
      "count",
      `P${person}: ${plan.chosen.length} pictures of what is chosen`,
    );
  if (new Set(plan.layers.map((one) => one.name)).size !== 18)
    say("count", `P${person}: a picture twice`);
  for (const answer of new Set(plan.layers.map((one) => one.answer))) {
    const same = plan.layers.filter((one) => one.answer === answer);
    for (const [at, one] of same.entries())
      if (at && one.at === same[at - 1].at)
        say(
          "answer-stays",
          `P${person}: pictures ${same[at - 1].name} and ${one.name}`,
        );
  }
  for (const one of plan.chosen)
    if (one.states !== ",,chosen,focus,pointer,pressed")
      say("states", `P${person}, ${one.name}: ${one.states}`);
  for (const form of [
    0,
    1,
    2,
  ])
    if (plan.layers.filter((one) => one.form === form).length !== 6)
      say("count", `P${person}: form ${form}`);
  if (
    JSON.stringify(plan.use.map((one) => one.asks)) !==
    "[[6,3],[6,3],[6,3],[4],[4]]"
  )
    say(
      "count",
      `P${person}: ${JSON.stringify(plan.use.map((one) => one.asks))}`,
    );
}
const flat = Object.values(plans).flatMap((plan) => plan.layers);
const seen = (form) =>
  flat
    .filter((one) => one.form === form)
    .map((one) => `${one.theme}${one.low}${one.words}${one.at}`)
    .sort()
    .join("\n");
for (const form of [
  1,
  2,
])
  if (seen(form) !== seen(0))
    say(
      "not-alike",
      `form ${form} was not shown in the same words and places as form 0`,
    );
for (const range of [
  [
    0,
    3,
  ],
  [
    3,
    5,
  ],
])
  if (
    new Set(
      Object.values(plans).flatMap((plan) =>
        plan.use.slice(...range).map((one) => one.words),
      ),
    ).size !== 1
  )
    say("not-alike", `the pictures of test 4 do not say the same words`);
if (
  new Set(
    Object.values(plans).map((plan) =>
      plan.layers.map((one) => one.name).join(),
    ),
  ).size !== 3
)
  say("order", "two people see the same order");
const { answers } = plans[1];
if (answers.runs[0][0] === answers.runs[1][0])
  say("runs", "the two sets have the same answer");
for (const [run, failed, ahead] of answers.runs)
  if (ahead < 5 || failed < 2)
    say("runs", `${run}: ${failed} failed, ${ahead} minutes ahead`);
const drive = async (person, test, right) => {
  const p = await page(`?test=${test}&person=${person}`);
  const plan = plans[person][test === 1 ? "layers" : "chosen"];
  for (const one of plan) {
    await until(p, "Boolean(document.querySelector('.wait'))");
    await press(p, " ");
    await until(p, "Boolean(document.querySelector('.stage'))");
    const from = Date.now();
    const box = await p.evaluate(
      `(() => { const all = [...document.querySelectorAll("[data-name]")]; const rect = (e) => { const r = e.getBoundingClientRect(); return { x: r.left + r.width / 2, y: r.top + r.height / 2, name: e.dataset.name }; }; return all.map(rect); })()`,
    );
    if (test === 1) {
      const front = await p.evaluate(
        `(() => { const [a, b] = [...document.querySelectorAll("[data-name]")].map((e) => e.getBoundingClientRect()); const x = (Math.max(a.left, b.left) + Math.min(a.right, b.right)) / 2; const y = (Math.max(a.top, b.top) + Math.min(a.bottom, b.bottom)) / 2; return document.elementFromPoint(x, y)?.closest("[data-name]")?.dataset.name ?? "none"; })()`,
      );
      if (front !== one.answer)
        say(
          "not-in-front",
          `P${person}, ${one.name}: ${front} covers ${one.answer}`,
        );
    }
    if (out && person === 1 && right)
      await p.shot(`${out}/people-${test}-${one.name}.png`);
    await until(p, "Boolean(document.querySelector('.touch'))");
    const lasted = Date.now() - from;
    if (lasted < 900 || lasted > 1400)
      say("time", `test ${test}, ${one.name}: ${lasted} ms`);
    const left = await p.evaluate(
      "document.querySelectorAll('.stage [data-name]').length + document.querySelectorAll('.stage .label, .stage .menu').length",
    );
    if (left)
      say("not-blank", `test ${test}, ${one.name}: ${left} things left`);
    const target = right
      ? box.find((place) => place.name === one.answer)
      : {
          ...box.find((place) => place.name !== one.answer),
        };
    if (!right && test === 1) {
      target.x =
        box.find((place) => place.name !== one.answer).x <
        box.find((place) => place.name === one.answer).x
          ? 250
          : 1190;
      target.y = box.find((place) => place.name !== one.answer).y;
    }
    await click(p, target.x, target.y);
  }
  await until(p, "document.documentElement.dataset.ended === 'yes'");
  const lines = (
    await p.evaluate("document.querySelector('pre').textContent")
  ).split("\n");
  const good = lines.filter(
    (line) => line.split("|")[5].trim() === (right ? plans.yes : plans.no),
  ).length;
  if (good !== plan.length)
    say(
      "score",
      `P${person}, test ${test}, ${right ? "right" : "wrong"} answers: ${good} of ${plan.length} scored so`,
    );
  return `P${person}, test ${test}, ${right ? "right" : "wrong"} answers: ${good} of ${plan.length}`;
};
[plans.yes, plans.no] = await start.evaluate("[words.right, words.wrong]");
console.log(
  (
    await Promise.all([
      drive(1, 1, true),
      drive(2, 1, false),
      drive(1, 5, true),
      drive(3, 5, false),
    ])
  ).join("\n"),
);
const free = await page("?test=4&person=1");
await until(free, "Boolean(document.querySelector('.wait'))");
for (const [at, one] of plans[1].use.entries()) {
  await until(free, "Boolean(document.querySelector('.wait'))");
  await press(free, " ");
  for (const [to] of one.asks.entries()) {
    await until(
      free,
      `Boolean(document.querySelector('.touch')) && !document.querySelector('.pointed')`,
    );
    const spots = await free.evaluate(
      `people.use()[${at}].asks[${to}][1].map((name) => { const r = document.querySelector('[data-name="' + name + '"]').getBoundingClientRect(); return [r.left + r.width / 2, r.top + r.height / 2]; })`,
    );
    for (const [x, y] of at === 2 && to === 0 ? spots.slice(1) : spots)
      await click(free, x, y);
    if (out) await free.shot(`${out}/people-4-${at}-${to}.png`);
    await press(free, "Enter");
    await sleep(60);
  }
}
await until(free, "document.documentElement.dataset.ended === 'yes'");
const marks = (await free.evaluate("document.querySelector('pre').textContent"))
  .split("\n")
  .map((line) => line.split("|")[5].trim());
const wanted = marks.map((_, at) => (at === 4 ? plans.no : plans.yes));
if (marks.length !== 8 || marks.join() !== wanted.join())
  say("score", `test 4: ${marks.join()}`);
console.log(
  `P1, test 4: ${marks.length} lines, one missed on purpose is said missed: ${marks[4] === plans.no}`,
);
const other = async (test, person, does) => {
  const p = await page(
    `?test=${test}&person=${person}`,
    test === 3
      ? {
          height: 844,
          width: 390,
        }
      : undefined,
  );
  await does(p);
  await until(p, "document.documentElement.dataset.ended === 'yes'");
  return (await p.evaluate("document.querySelector('pre').textContent")).split(
    "\n",
  );
};
const others = await Promise.all([
  other(2, 1, async (p) => {
    for (const asks of [
      2,
      2,
      1,
      1,
    ]) {
      await until(p, "Boolean(document.querySelector('.wait'))");
      await press(p, " ");
      for (let at = 0; at < asks; at += 1) {
        await until(
          p,
          "document.querySelector('.tell')?.textContent === words.ask",
        );
        if (out && at === 0)
          await p.shot(
            `${out}/people-2-${asks}-${await p.evaluate("document.querySelector('.scroll, .board').className.replace(' ', '-')")}.png`,
          );
        await press(p, " ");
        await sleep(500);
        await press(p, " ");
        await sleep(30);
        await press(p, "g");
        await sleep(60);
      }
    }
  }),
  other(3, 1, async (p) => {
    for (const set of [
      0,
      1,
    ]) {
      await until(
        p,
        `Boolean(document.querySelector('[data-again]')) && !document.querySelector('[data-was]')`,
      );
      if (out) await p.shot(`${out}/people-3-${set}.png`);
      if ((await p.evaluate("document.documentElement.scrollWidth")) > 390)
        say("overflow", `test 3, set ${set}`);
      await p.evaluate(
        `document.querySelector('[data-again="${answers.phone[set][2]}"]').click(); document.querySelector('#next').dataset.was = "yes"; document.querySelector('#next').click()`,
      );
    }
  }),
  other(6, 1, async (p) => {
    for (const form of [
      1,
      0,
    ]) {
      await until(p, `Boolean(document.querySelector('.s${form}'))`);
      if (out) await p.shot(`${out}/people-6-${form}.png`);
      await p.evaluate(
        "document.querySelectorAll('[role=radiogroup]')[2].querySelectorAll('button')[2].click(); document.querySelector('#next').click()",
      );
    }
  }),
]);
for (const [at, count] of [
  6,
  2,
  2,
].entries())
  if (
    others[at].length !== count ||
    others[at].some((line) => line.split("|")[5].trim() !== plans.yes)
  )
    say("score", others[at].join("\n"));
if (others[0].some((line) => Math.abs(Number(line.split("|")[7]) - 0.5) > 0.15))
  say("clock", others[0].join("\n"));
console.log(
  `tests 2, 3 and 6: ${others.map((one) => one.length).join(", ")} lines`,
);
console.log(`answers: ${JSON.stringify(answers)}`);
console.log(`${faults.length} faults`);
if (faults.length) console.log(faults.join("\n"));
await b.close();
