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
  document.body.append(probe);
  const ink = (v) => {
    probe.style.color = `var(--color-${v})`;
    return getComputedStyle(probe).color;
  };
  const RUN = ink("data-series"),
    STEP = ink("data-step"),
    NODE = ink("mark-node");
  probe.remove();
  const parts = [
    ...document.querySelectorAll(".finding"),
  ];
  if (parts.length !== EXPECT.length)
    bad("every result", "", `${parts.length}`);
  EXPECT.forEach((w, i) => {
    const e = parts[i],
      where = w.measure,
      said = flat(e.innerText.replaceAll("\n", " ")),
      claim = e.querySelector(".claim"),
      words = flat(claim.textContent);
    if (words !== w.claim)
      bad("the claim", where, `"${words}" for "${w.claim}"`);
    const size = Number.parseFloat(getComputedStyle(claim).fontSize);
    if (w.size && size !== w.size)
      bad("the size of a cover that is not clear", where, `${size}`);
    if (claim.getClientRects()[0].height > size * 1.1)
      bad("the claim is one row", where, "");
    for (const s of w.says)
      if (
        ![
          s,
        ]
          .flat()
          .some((x) => said.toLowerCase().includes(x.toLowerCase()))
      )
        bad(
          "the words a result needs",
          where,
          [
            s,
          ].flat()[0],
        );
    if (w.way && !flat(e.querySelector(".proof").textContent).startsWith(w.way))
      bad("which way", where, w.way);
    const svg = e.querySelector("svg"),
      runs = [
        ...svg.querySelectorAll(".run"),
      ],
      zero = Math.max(
        ...[
          ...svg.querySelectorAll(".level"),
        ].map(mid),
      ),
      flatRuns = w.groups.flatMap((g) => g.runs.map(([v]) => v)),
      high = Math.max(...flatRuns),
      top = Math.min(...runs.map(mid)),
      y = (v) => zero - (v / high) * (zero - top);
    if (runs.length !== flatRuns.length)
      bad("every run is drawn", where, `${runs.length}`);
    runs.forEach((r, k) => {
      if (Math.abs(mid(r) - y(flatRuns[k])) > 1.6)
        bad(
          "a run stands at its value",
          where,
          `${flatRuns[k]}, ${(mid(r) - y(flatRuns[k])).toFixed(1)}`,
        );
      if (getComputedStyle(r).fill !== RUN) bad("the ink of a run", where, "");
      if (num(r, "width") < 1.25 * num(r, "height"))
        bad("a run is a line", where, `${num(r, "width")}`);
    });
    const [a, b] = w.groups.map((g) => g.level[0]),
      step = svg.querySelector(".step");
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
      if (getComputedStyle(step).fill !== STEP)
        bad("the ink of the step", where, "");
    }
    const node = e.querySelector(".node");
    if (Boolean(node) !== w.node)
      bad("one node, on the first that holds", where, `${Boolean(node)}`);
    if (node && getComputedStyle(node).backgroundColor !== NODE)
      bad("the ink of the node", where, "");
    const texts = [
        ...svg.querySelectorAll("text"),
      ],
      values = [
        ...svg.querySelectorAll(".value"),
      ];
    w.groups.forEach((g, k) => {
      if (values[k]?.textContent !== g.level[1])
        bad(
          "the value of a level",
          where,
          `${values[k]?.textContent} for ${g.level[1]}`,
        );
      const t = values[k]?.closest("text").getBBox(),
        off = (v) =>
          Math.max(
            t.y + 0.2 * t.height - y(v),
            y(v) - t.y - 0.85 * t.height,
            0,
          );
      const second = Math.min(
        ...runs.slice(w.groups[0].runs.length).map((r) => num(r, "x")),
      );
      if (
        t &&
        (k || t.x + t.width > second) &&
        off(g.level[0]) >= off(k ? a : b) &&
        a !== b
      )
        bad("a value stands nearest to its own level", where, g.level[1]);
      if (w.cover) return;
      const n = texts.find((x) => x.textContent.startsWith(g.name)),
        own = runs.filter((r, q) =>
          k ? q >= w.groups[0].runs.length : q < w.groups[0].runs.length,
        );
      if (!n) return bad("the name of a thing", where, g.name);
      const from = Math.min(...own.map((r) => num(r, "x")));
      if (Math.abs(n.getBBox().x - from) > 3)
        bad("a name starts with its runs", where, g.name);
    });
    const all = [
      ...e.querySelectorAll("svg text, .claim span, .proof, .label > *"),
    ].map((x) => [
      x.textContent,
      x.getBoundingClientRect(),
    ]);
    for (const [t, r] of all)
      if (
        r.right > innerWidth + 0.5 ||
        r.bottom > innerHeight + 0.5 ||
        r.left < 0
      )
        bad("inside the canvas", where, t);
    for (const [t, r] of all.filter(([, r]) => r.width))
      for (const n of runs.map((x) => x.getBoundingClientRect()))
        if (
          Math.min(r.right, n.right) - Math.max(r.left, n.left) > 0.5 &&
          Math.min(r.bottom - r.height * 0.3, n.bottom) -
            Math.max(r.top + r.height * 0.3, n.top) >
            0.5
        )
          bad("words off the runs", where, t);
  });
  return JSON.stringify({
    facts: [],
    out,
  });
})();
