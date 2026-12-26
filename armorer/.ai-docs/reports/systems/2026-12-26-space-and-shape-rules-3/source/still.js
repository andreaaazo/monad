// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

const CHANGES = {
  ends: [
    "reading",
    {},
  ],
  fails: [
    "reading",
    {
      wrong: true,
    },
  ],
  later: [
    "whole",
    {
      wrong: true,
    },
  ],
  mended: [
    "unlike",
    {
      wrong: false,
    },
  ],
  short: [
    "one",
    {
      wrong: true,
    },
  ],
};
const PLACES = [
  "top",
  "half",
  "menu",
  "away",
];
globalThis.still = async (size, text, only = "", plant = "") => {
  const [width, height] = size;
  const frame = document.querySelector("iframe");
  frame.style.cssText = `width: ${width}px; height: ${height}px; border: 0`;
  const faults = [];
  const facts = [];
  const views = [];
  const turn = () => new Promise((done) => setTimeout(done, 30));
  for (const [change, [from, to]] of Object.entries(CHANGES))
    for (const place of PLACES) {
      const name = `${change}-${place}-${width}x${height}${text === 32 ? "-text200" : ""}`;
      if (only && !only.split("|").some((part) => name.includes(part)))
        continue;
      const say = (what, more) => faults.push(`${what} ${name}: ${more}`);
      const loaded = new Promise((done) => {
        frame.onload = done;
      });
      frame.src = `screen.html?page=files&rules=after&drawer=${from}&turn=${name}`;
      await loaded;
      const page = frame.contentDocument;
      const top = frame.contentWindow;
      for (
        let at = 0;
        at < 200 && page.documentElement.dataset.ready !== "yes";
        at += 1
      )
        await turn();
      await page.fonts.ready;
      if (plant) top.eval(plant);
      const rows = [
        ...page.querySelectorAll(".row"),
      ];
      const at = Math.min(
        {
          away: 8,
          half: 7,
        }[place] ?? 0,
        rows.length - 1,
      );
      const row = rows[at];
      const held = row.querySelector(
        place === "menu" ? "[aria-haspopup]" : ".go",
      );
      if (place !== "top") {
        const middle = row.getBoundingClientRect();
        top.scrollBy({
          behavior: "instant",
          top: (middle.top + middle.bottom - height) / 2,
        });
      }
      const taken = place === "away" ? rows[0].querySelector(".go") : held;
      taken.focus({
        preventScroll: true,
      });
      if (place === "menu") held.click();
      const look = () => {
        const r = held.getBoundingClientRect();
        const x = (r.left + r.right) / 2;
        const y = (r.top + r.bottom) / 2;
        const menu = page.querySelector(".menu");
        return {
          focus: page.activeElement,
          menu: menu.checkVisibility()
            ? menu.getBoundingClientRect().top
            : null,
          name: page.activeElement.textContent.trim(),
          scroll: top.scrollY,
          seen: r.top >= 0 && r.bottom <= height,
          top: r.top,
          touched: page.elementFromPoint(x, y)?.closest("tr") ?? null,
        };
      };
      const before = look();
      if (page.activeElement !== taken && place !== "menu")
        say("focus-elsewhere", "the row does not take the focus");
      const all = [
        ...page.querySelectorAll(".row"),
      ].map(({ dataset }) => dataset.file);
      const [file] = all;
      const heard = [];
      const live = page.querySelector("[aria-live]");
      const watch = new top.MutationObserver(() =>
        heard.push(live.textContent),
      );
      watch.observe(live, {
        characterData: true,
        childList: true,
        subtree: true,
      });
      top.told({
        read: all.length,
        unlike: to.wrong
          ? [
              file,
            ]
          : [],
      });
      await turn();
      watch.disconnect();
      const after = look();
      views.push(name);
      if (Math.abs(after.top - before.top) > 0.5)
        say("row-moves", `${(after.top - before.top).toFixed(1)} px`);
      if (before.seen && after.touched !== before.touched)
        say("other-under-finger", after.touched?.dataset.file ?? "nothing");
      if (after.focus !== before.focus) say("focus-lost", `on ${after.name}`);
      if (
        before.menu !== null &&
        !(after.menu !== null && Math.abs(after.menu - before.menu) <= 0.5)
      )
        say(
          "menu-moves",
          after.menu === null
            ? "it closes"
            : `${(after.menu - before.menu).toFixed(1)} px`,
        );
      const sentence = page.querySelector(".claims > .note");
      if (to.wrong) {
        if (!sentence?.checkVisibility()) say("not-seen", "no sentence");
        if (!live.textContent.includes(sentence?.textContent ?? "?"))
          say("not-told", `the live title says "${live.textContent}"`);
      }
      if (heard.length !== 1)
        say("told-again", `the live title is written ${heard.length} times`);
      if (after.scroll !== before.scroll)
        facts.push(
          `${name}: the page scrolls ${(after.scroll - before.scroll).toFixed(0)} px`,
        );
    }
  return JSON.stringify({
    engine: navigator.userAgent,
    facts,
    faults,
    views,
  });
};
globalThis.stillAt = async (sizes, text) => {
  const all = [];
  for (const size of sizes)
    all.push(JSON.parse(await globalThis.still(size, text)));
  return JSON.stringify({
    engine: navigator.userAgent,
    faults: all.flatMap(({ faults }) => faults),
    views: all.flatMap(({ views }) => views),
  });
};
