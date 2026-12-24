// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
(() => {
  const out = [];
  const bad = (rule, where, what) =>
    out.push({
      rule,
      what,
      where,
    });
  const flat = (t) => (t ?? "").replace(/\s+/g, " ").trim();
  const num = (e, k) => Number(e.getAttribute(k));
  const mid = (e) => num(e, "y") + num(e, "height") / 2;
  const probe = document.createElement("i");
  document.querySelector(".piece").append(probe);
  const ink = (v) => {
    probe.style.color = `var(--color-${v})`;
    return getComputedStyle(probe).color;
  };
  const INK = {
    claim: ink("text-display"),
    level: ink("border-structure"),
    node: ink("mark-node"),
    run: ink("data-series"),
    step: ink("data-step"),
    text: ink("text-primary"),
  };
  probe.remove();
  const rows = (e) => {
    const kept = [
      "",
    ];
    for (const n of e.childNodes)
      if (n.nodeName === "BR") kept.push("");
      else kept[kept.length - 1] += n.textContent;
    return kept.map(flat);
  };
  const over = (a, b) =>
    Math.min(a.right, b.right) - Math.max(a.left, b.left) > 0.5 &&
    Math.min(a.bottom, b.bottom) - Math.max(a.top, b.top) > 0.5;
  let values = 0,
    named = 0;
  const one = (e, w, box, zoom) => {
    const where = `${w.measure}, ${w.labels[0].slice(-60)}`,
      claim = e.querySelector(".claim"),
      proof = e.querySelector(".proof"),
      own = [
        ...e.querySelectorAll(".label > .limits, .label > section"),
      ],
      said = flat(claim.textContent),
      way = rows(proof).join(" "),
      label = flat(
        own
          .map((x) =>
            [
              ...(x.matches("section")
                ? x.children
                : [
                    x,
                  ]),
            ]
              .map((y) => rows(y).join(" "))
              .join(" "),
          )
          .join(" "),
      );
    if (
      !w.ways.some(([c, t]) =>
        c === null ? `${said} ${way}` === t : c === said && t === way,
      )
    )
      bad("the sentence of a canvas", where, `${said} | ${way}`);
    if (!w.labels.includes(label)) bad("the label of a canvas", where, label);
    for (const x of [
      proof,
      ...own.map((s) => s.querySelector("p") ?? s),
    ]) {
      const r = rows(x);
      if (r.length > 1 && !r.at(-1).includes(" "))
        bad("no last line of one word", where, r.at(-1));
      if (x.getClientRects().length !== 1)
        bad("a paragraph in one block", where, r[0]);
    }
    const size = Number.parseFloat(getComputedStyle(claim).fontSize);
    if (w.size && size !== w.size)
      bad("the size of a cover that is not clear", where, `${size}`);
    if (claim.getClientRects()[0].height > size * 1.1 * zoom)
      bad("the claim is one row", where, "");
    const svg = e.querySelector("svg"),
      runs = [
        ...svg.querySelectorAll(".run"),
      ],
      levels = [
        ...svg.querySelectorAll(".level"),
      ],
      zero = Math.max(...levels.map(mid)),
      all = w.groups.flatMap((g) => g.runs.map(([v]) => v)),
      high = Math.max(...all),
      top = Math.min(...runs.map(mid)),
      y = (v) => zero - (v / high) * (zero - top);
    if (svg.getAttribute("aria-label") !== w.alt)
      bad(
        "a reader hears each run and each median",
        where,
        svg.getAttribute("aria-label"),
      );
    if (runs.length !== all.length)
      bad("every run is drawn", where, `${runs.length}`);
    runs.forEach((r, k) => {
      if (Math.abs(mid(r) - y(all[k])) > 1.6)
        bad(
          "a run stands at its value",
          where,
          `${all[k]}, ${(mid(r) - y(all[k])).toFixed(1)}`,
        );
      if (getComputedStyle(r).fill !== INK.run)
        bad("the ink of a run", where, "");
      if (num(r, "width") < 1.25 * num(r, "height"))
        bad("a run is a line", where, `${num(r, "width")}`);
    });
    if (levels.some((x) => getComputedStyle(x).fill !== INK.level))
      bad("the ink of a level", where, "");
    const [a, b] = w.groups.map((g) => g.level[0]);
    for (const v of [
      a,
      b,
      0,
    ])
      if (!levels.some((x) => Math.abs(mid(x) - y(v)) < 1.6))
        bad("a line at each level and at zero", where, `${v}`);
    const step = svg.querySelector(".step");
    if (Boolean(step) !== w.holds)
      bad("a step where a difference holds", where, "");
    if (step) {
      const want = Math.abs(y(a) - y(b));
      if (
        Math.abs(num(step, "height") - want) > 4 ||
        Math.abs(num(step, "y") - Math.min(y(a), y(b))) > 3
      )
        bad(
          "the step goes from level to level",
          where,
          `${num(step, "height")} for ${want.toFixed(1)}`,
        );
      if (getComputedStyle(step).fill !== INK.step)
        bad("the ink of the step", where, "");
    }
    const node = e.querySelector(".node");
    if (Boolean(node) !== w.node)
      bad("one node, on the first that holds", where, `${Boolean(node)}`);
    if (node && getComputedStyle(node).backgroundColor !== INK.node)
      bad("the ink of the node", where, "");
    const texts = [
        ...svg.querySelectorAll("text"),
      ],
      bold = [
        ...svg.querySelectorAll(".value"),
      ],
      count = w.groups[0].runs.length;
    if (bold.length !== 2) bad("a value for each thing", where, "");
    w.groups.forEach((g, k) => {
      if (bold[k]?.textContent !== g.level[1])
        bad(
          "the value of a level",
          where,
          `${bold[k]?.textContent} for ${g.level[1]}`,
        );
      const t = bold[k]?.closest("text").getBBox(),
        mine = runs.slice(k * count, k * count + g.runs.length),
        from = num(mine[0], "x"),
        to = num(mine.at(-1), "x") + num(mine.at(-1), "width"),
        off = (v) =>
          Math.max(
            t.y + 0.2 * t.height - y(v),
            y(v) - t.y - 0.85 * t.height,
            0,
          );
      if (t) {
        values++;
        const m = mine[Math.floor(count / 2)],
          shared =
            Math.min(t.x + t.width, num(m, "x") + num(m, "width")) -
            Math.max(t.x, num(m, "x"));
        if (shared >= Math.min(num(m, "width"), t.width) / 2) named++;
        if (Math.min(t.x + t.width, to) - Math.max(t.x, from) < 1)
          bad("a value stands over its own runs", where, g.level[1]);
        if (
          (k || t.x + t.width > num(runs[count], "x")) &&
          off(g.level[0]) >= off(k ? a : b) &&
          Math.abs(y(a) - y(b)) > 1.6
        )
          bad("a value stands nearest to its own level", where, g.level[1]);
      }
      if (w.cover) return;
      const n = texts.find((x) =>
        [
          g.name,
          `${g.level[1]} ${g.name}`,
        ].includes(x.textContent),
      );
      if (!n) return bad("the name of a thing", where, g.name);
      const r = n.getBBox();
      if (Math.min(r.x + r.width, to) - Math.max(r.x, from) < 1)
        bad("a name stands over its own runs", where, g.name);
    });
    const placed = bold.map((x) => x.closest("text").getBBox()),
      middle = placed.map((r) => r.y + r.height / 2),
      lines = [
        y(a),
        y(b),
      ],
      upper = lines[0] < lines[1] ? 0 : 1;
    if (
      placed.length === 2 &&
      Math.abs(lines[0] - lines[1]) > 1.6 &&
      middle[upper] > lines[upper] &&
      middle[1 - upper] < lines[1 - upper] &&
      Math.abs(middle[0] - middle[1]) < 0.7 * placed[0].height
    )
      bad(
        "two values never stand side by side between two lines",
        where,
        w.groups.map((g) => g.level[1]).join(", "),
      );
    const rest = texts
      .map((x) => x.textContent)
      .filter(
        (t) => !w.groups.some((g) => t.includes(g.level[1]) || t === g.name),
      );
    if (!w.zeros.includes(rest.join(" ")) || rest.length > 1)
      bad("the words at the zero", where, rest.join(" | "));
    const words = [
      ...e.querySelectorAll(
        "svg text, .claim span, .proof, .label > p, .label > section > *",
      ),
    ].map((x) => [
      x.textContent,
      x.getBoundingClientRect(),
      x,
    ]);
    for (const [t, r, x] of words) {
      if (
        r.right > box.right + 0.5 ||
        r.bottom > box.bottom + 0.5 ||
        r.left < box.left ||
        r.top < box.top
      )
        bad("inside the canvas", where, t);
      const c = getComputedStyle(x),
        want = x.closest(".claim") ? INK.claim : INK.text;
      if (
        !x.matches(".from, .whose") &&
        (x.closest("svg") ? c.fill : c.color) !== want
      )
        bad("the ink of a word", where, t);
      const core = {
        bottom: r.bottom - r.height * 0.3,
        left: r.left,
        right: r.right,
        top: r.top + r.height * 0.3,
      };
      if (
        [
          ...runs,
          ...svg.querySelectorAll(".step, .tie"),
        ].some((n) => over(core, n.getBoundingClientRect()))
      )
        bad("words off the runs", where, t);
      if (
        words.some(([, q, z]) => {
          if (z === x) return false;
          const gap = x.closest("svg") && z.closest("svg") ? 4 * zoom : 0;
          return over(
            {
              ...core,
              left: core.left - gap,
              right: core.right + gap,
            },
            {
              bottom: q.bottom - q.height * 0.3,
              left: q.left,
              right: q.right,
              top: q.top + q.height * 0.3,
            },
          );
        })
      )
        bad("words apart from words", where, t);
    }
  };
  const pieces = [
    ...document.querySelectorAll(".piece"),
  ];
  if (pieces.length !== EXPECT.length)
    bad("every piece", "", `${pieces.length} for ${EXPECT.length}`);
  EXPECT.forEach((list, i) => {
    const found = [
        ...pieces[i].querySelectorAll(".finding"),
      ],
      box = pieces[i].getBoundingClientRect(),
      zoom = Number(getComputedStyle(pieces[i]).zoom);
    if (found.length !== list.length)
      bad("every result", "", `${found.length}`);
    list.forEach((w, k) => {
      one(found[k], w, box, zoom);
    });
    if (
      pieces[i].querySelectorAll(".node").length !==
      Number(list.some((w) => w.holds))
    )
      bad("one node on a piece", list[0].measure, "");
  });
  return JSON.stringify({
    facts: [
      {
        kind: "pieces",
        what: `${pieces.length} pieces, ${values} values, ${named} at the run of their median`,
      },
    ],
    out,
  });
})();
