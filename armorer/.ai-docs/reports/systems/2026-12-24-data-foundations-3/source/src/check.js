// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
(() => {
  const out = [],
    facts = [];
  const bad = (rule, where, what) =>
    out.push({
      rule,
      what,
      where,
    });
  const px = (v) => Number.parseFloat(v) || 0;
  const flat = (t) => t.replace(/\s+/g, " ").trim();
  const probe = document.createElement("i");
  document.querySelector(".page").append(probe);
  const ink = (role) => {
      probe.style.color = `var(--color-${role})`;
      return getComputedStyle(probe).color;
    },
    long = (name) => {
      probe.style.cssText = `position:absolute;width:var(--${name})`;
      return px(getComputedStyle(probe).width);
    },
    space = (name) => long(`space-${name}`);
  const INK = {
      claim: ink("text-display"),
      mark: ink("mark-node"),
      ring: ink("mark-ring"),
      run: ink("data-series"),
      scale: ink("border-structure"),
      second: ink("text-secondary"),
      step: ink("data-step"),
      text: ink("text-primary"),
    },
    SIZE = {
      node: long("mark-node"),
      ring: long("mark-ring"),
      row: long("data-row-height"),
      run: long("data-run-thickness"),
      small: long("data-run-small-thickness"),
      step: long("data-step-thickness"),
      tall: long("data-plot-height"),
    },
    SPACE = {
      names: long("page-names"),
      next: space("next"),
      part: space("part"),
      within: space("within"),
    };
  probe.remove();
  for (const [k, v] of Object.entries(SIZE))
    if (!v) bad("a token has a value", k, "none");
  const box = (e) => e.getBoundingClientRect();
  const seen = (e) => {
    const s = getComputedStyle(e),
      b = box(e);
    return (
      s.visibility !== "hidden" &&
      s.display !== "none" &&
      !e.closest(".hidden") &&
      ![
        ".d-value",
        "thead",
        ".t-unit",
        ".t-runs",
      ].some((q) => {
        const p = e.closest(q);
        return p && getComputedStyle(p).clipPath !== "none";
      }) &&
      b.width > 1.5 &&
      b.height > 1.5
    );
  };
  const mark = (e) => {
    const b = box(e),
      s = getComputedStyle(e, "::before");
    if (s.borderTopStyle === "none" || !px(s.borderTopWidth)) return null;
    const t = px(s.borderTopWidth),
      bottom = b.bottom - px(s.bottom);
    return {
      bottom,
      ink: s.borderTopColor,
      left: b.left + px(s.left),
      mid: bottom - t / 2,
      right: b.right - px(s.right),
      t,
      top: bottom - t,
    };
  };
  const words = (root) => {
    const list = [],
      walk = document.createTreeWalker(root, NodeFilter.SHOW_TEXT);
    while (walk.nextNode()) {
      const n = walk.currentNode;
      if (!n.data.trim() || !seen(n.parentElement)) continue;
      const g = document.createRange();
      g.selectNodeContents(n);
      const s = getComputedStyle(n.parentElement),
        f = px(s.fontSize);
      for (const b of g.getClientRects())
        if (b.width > 1.5) {
          const m = (b.top + b.bottom) / 2;
          list.push({
            bottom: m + f * 0.38,
            f,
            ink: s.color,
            left: b.left,
            node: n,
            right: b.right,
            text: flat(n.data),
            top: m - f * 0.38,
          });
        }
      for (const w of n.data.matchAll(/[^\s\u00a0]+/g)) {
        g.setStart(n, w.index);
        g.setEnd(n, w.index + w[0].length);
        const tops = [
          ...g.getClientRects(),
        ]
          .filter((r) => r.width > 0.5)
          .map((r) => Math.round(r.top));
        if (new Set(tops).size > 1 && !/[-/−]/.test(w[0]))
          bad("a word stays whole", w[0], `${new Set(tops).size} rows`);
      }
    }
    return list;
  };
  const cross = (a, b, by = 0.5) =>
    Math.min(a.right, b.right) - Math.max(a.left, b.left) > by &&
    Math.min(a.bottom, b.bottom) - Math.max(a.top, b.top) > by;
  const same = (rule, where, got, want) => {
    if (flat(got ?? "") !== flat(want ?? ""))
      bad(rule, where, `"${flat(got ?? "")}" for "${flat(want ?? "")}"`);
  };
  const line = (e, side) => px(getComputedStyle(e)[`border${side}Width`]);
  const colour = (e, side = "Top") => getComputedStyle(e)[`border${side}Color`];
  const roots = [
    ...document.querySelectorAll(".plot:not(.row), .d-trend, .d-table"),
  ].filter((e) => !e.closest(".not"));
  if (roots.length !== EXPECT.figures.length)
    bad(
      "every drawing",
      location.pathname,
      `${roots.length} for ${EXPECT.figures.length}`,
    );

  const stepOf = (where, s, y, middle, want) => {
    const rise = s.querySelector(".rise"),
      r = box(rise),
      w = line(rise, "Left"),
      x = (r.left + r.right) / 2,
      ends = [
        y(want.from),
        y(want.to),
      ].sort((a, b) => a - b);
    if (
      Math.abs(r.top + w / 2 - ends[0]) > 1.51 ||
      Math.abs(r.bottom - w / 2 - ends[1]) > 1.51
    )
      bad(
        "the step goes from level to level",
        where,
        `${(r.top + w / 2).toFixed(1)} to ${(r.bottom - w / 2).toFixed(1)} for ${ends.map((v) => v.toFixed(1)).join(" to ")}`,
      );
    if (middle !== null && Math.abs(x - middle) > 1)
      bad(
        "the step stands in the gap",
        where,
        `${(x - middle).toFixed(1)} px off`,
      );
    const foot = s.querySelector(".from"),
      a = box(foot);
    if (Math.abs(a.top + line(foot, "Top") / 2 - y(want.from)) > 1.51)
      bad(
        "the step leaves from the first level",
        where,
        (a.top - y(want.from)).toFixed(1),
      );
    if (Math.abs(a.right - x) > SIZE.step + 0.5)
      bad("the step is one line", where, "its first part does not reach it");
    for (const p of s.querySelectorAll(".rise, .from, .to, .cap"))
      if (colour(p, p.matches(".rise") ? "Left" : "Top") !== INK.step)
        bad("the ink of the step", where, colour(p));
    if (Math.abs(w - SIZE.step) > 0.3)
      bad("the weight of the step", where, `${w}`);
    return x;
  };
  const nodeOf = (where, n, x, level) => {
    const b = box(n),
      s = getComputedStyle(n);
    if (
      Math.abs((b.left + b.right) / 2 - x) > 1 ||
      Math.abs((b.top + b.bottom) / 2 - level) > 1.51
    )
      bad(
        "the node stands at the level it names",
        where,
        `${((b.left + b.right) / 2 - x).toFixed(1)}, ${((b.top + b.bottom) / 2 - level).toFixed(1)}`,
      );
    if (
      Math.abs(b.width - SIZE.node) > 0.6 ||
      Math.abs(b.width - b.height) > 0.6
    )
      bad("the size of the node", where, `${b.width}`);
    if (s.backgroundColor !== INK.mark || s.borderTopColor !== INK.ring)
      bad("the ink of the node", where, s.backgroundColor);
  };
  const marksOf = (where, marks, runs, y, list) => {
    if (marks.length !== runs.length)
      bad("every run is drawn", where, `${marks.length} for ${runs.length}`);
    runs.forEach((v, i) => {
      const m = marks[i];
      if (!m) return;
      if (Math.abs(m.mid - y(v)) > 1.01)
        bad(
          "a run stands at its value",
          where,
          `${v} is ${(m.mid - y(v)).toFixed(2)} px off`,
        );
      if (m.ink !== INK.run) bad("the ink of a run", where, m.ink);
      if (
        ![
          SIZE.run,
          SIZE.small,
          2,
          3,
        ].some((t) => Math.abs(m.t - t) < 0.3)
      )
        bad("the weight of a run", where, `${m.t}`);
      if (m.right - m.left < 2.5 || m.right - m.left < 1.25 * m.t)
        bad(
          "a run is a line",
          where,
          `${(m.right - m.left).toFixed(1)} by ${m.t}`,
        );
      if (i && marks[i - 1] && m.left - marks[i - 1].right < 0.9)
        bad(
          "runs can be counted",
          where,
          `${(m.left - marks[i - 1].right).toFixed(2)} px`,
        );
    });
    facts.push({
      kind: list,
      length: Math.min(...marks.filter(Boolean).map((m) => m.right - m.left)),
      name: where,
      thick: marks[0]?.t,
    });
  };

  const plot = (p, want, i) => {
    const where = `${i + 1} ${want.measure}`,
      groups = [
        ...p.querySelectorAll(".d-group"),
      ],
      base = box(p.querySelector(".d-base")),
      zero = (base.top + base.bottom) / 2,
      tall = box(groups[0]).height,
      size = tall / (want.high - want.low || 1),
      y = (v) => zero - v * size;
    if (tall < SIZE.tall - 0.6)
      bad("the plot keeps its height", where, `${tall}`);
    same(
      "the name of a drawing",
      where,
      p.querySelector("table").getAttribute("aria-label"),
      want.label,
    );
    if (colour(p.querySelector(".d-base")) !== INK.scale)
      bad("the ink of the zero", where, "");
    same(
      "the words of the foot",
      where,
      p.querySelector(".d-scale").textContent,
      want.foot,
    );
    if (!seen(p.querySelector(".d-scale"))) bad("the foot is seen", where, "");
    if (groups.length !== want.groups.length)
      return bad(
        "every thing",
        where,
        `${groups.length} for ${want.groups.length}`,
      );
    want.groups.forEach((g, k) => {
      const e = groups[k],
        th = e.querySelector("th"),
        own = `${where}, ${g.name || k + 1}`,
        cells = [
          ...e.querySelectorAll(".d-run"),
        ],
        level = e.querySelector(".d-level"),
        bits = (q) => th.querySelector(q)?.textContent ?? "";
      const rest = [
        ".d-ends",
        ".d-size",
        ".d-verdict",
      ].map(bits);
      same(
        "the name of a thing",
        own,
        th.textContent.slice(0, th.textContent.length - rest.join("").length),
        want.parts && k
          ? want.groups[0].name
          : want.form === "pairs"
            ? th.textContent
            : g.name,
      );
      same("the range of a thing", own, rest[0], g.range);
      same("how many", own, rest[1], g.size);
      same("the verdict of a thing", own, rest[2], g.verdict);
      if (g.name && !seen(th)) bad("the name is seen", own, "");
      const marks = cells.map(mark);
      marksOf(
        own,
        marks,
        g.runs.map(([v]) => v),
        y,
        "run",
      );
      if (
        g.runs.length &&
        marks.some(
          (m, q) => q && m && marks[q - 1] && m.mid > marks[q - 1].mid + 1.01,
        )
      )
        bad("lowest first", own, "");
      cells.forEach((c, q) => {
        const v = c.querySelector(".d-value"),
          main = v.classList.contains("mid"),
          say = main ? g.level[1] + want.unit : g.runs[q][1];
        same("the value of a run", own, v.textContent, say);
      });
      if (Boolean(level) !== Boolean(g.own && g.level))
        bad("a level between two runs has its line", own, `${Boolean(level)}`);
      if (level) {
        const m = mark(level);
        same(
          "the value of a level",
          own,
          level.textContent.replace(/^(median|mean) /, ""),
          g.level[1] + want.unit,
        );
        if (Math.abs(m.mid - y(g.level[0])) > 1.01)
          bad(
            "a level stands at its value",
            own,
            (m.mid - y(g.level[0])).toFixed(2),
          );
        if (m.ink !== INK.step) bad("the ink of a level", own, m.ink);
      }
      const shown = [
        ...e.querySelectorAll(".d-value"),
      ].filter(seen);
      if (
        g.runs.length > 1 &&
        shown.length < g.runs.length &&
        g.range &&
        !seen(th.querySelector(".d-ends"))
      )
        bad(
          "every value, or their range",
          own,
          `${shown.length} of ${g.runs.length}`,
        );
      const mid = e.querySelector(".mid");
      if (g.level) {
        if (!mid || !seen(mid)) bad("the value of the level is seen", own, "");
        else {
          const b = words(mid)[0],
            at = y(g.level[0]),
            half = marks[0].t / 2,
            lifted =
              getComputedStyle(mid).getPropertyValue("--lift") !== "" &&
              Math.abs(box(mid).left - marks[0].left) < 1.5 &&
              g.runs.length > 1 &&
              mid.closest("td") !== cells[0];
          if (Number(getComputedStyle(mid.querySelector("b")).fontWeight) < 600)
            bad("the level is the strongest number", own, "");
          const over = at - half - b.bottom;
          if (!lifted && (over < 0 || over > 0.6 * b.f))
            bad(
              "a value stands over its own line",
              own,
              `${over.toFixed(1)} px`,
            );
          if (lifted) {
            const near = Math.min(
              at - b.bottom,
              ...marks
                .filter((m) => m.left < b.right + 4)
                .map((m) => Math.abs(m.top - b.bottom)),
            );
            if (Math.abs(b.left - marks[0].left) > 1.5 || near > 0.6 * b.f)
              bad("a wide value heads its group", own, `${near.toFixed(1)} px`);
            facts.push({
              kind: "lifted",
              name: own,
              off: at - half - b.bottom,
            });
          }
        }
      }
      const block = words(th),
        first = block[0];
      if (
        g.name &&
        first &&
        !want.parts &&
        Math.abs(first.left - box(e).left) > 1.5
      )
        bad(
          "a name starts with its runs",
          own,
          `${(first.left - box(e).left).toFixed(1)} px`,
        );
      if (first && marks.length) {
        const beside = [
            ...block,
            ...[
              ...e.querySelectorAll(".d-value"),
            ]
              .filter(seen)
              .flatMap(words),
          ],
          far = (m) =>
            Math.min(
              ...beside.map((b) =>
                Math.hypot(
                  Math.max(m.left - b.right, b.left - m.right, 0),
                  Math.max(m.top - b.bottom, b.top - m.bottom, 0),
                ),
              ),
            ),
          mine = Math.min(...marks.map(far));
        groups.forEach((o, q) => {
          if (q === k) return;
          const theirs = Math.min(
            ...[
              ...o.querySelectorAll(".d-run"),
            ]
              .map(mark)
              .filter(Boolean)
              .map(far),
            1e9,
          );
          if (theirs < mine)
            bad(
              "a name is nearest to its own runs",
              own,
              `${mine.toFixed()} px, ${theirs.toFixed()} px from another`,
            );
        });
      }
    });
    const steps = [
      ...p.querySelectorAll(".d-step"),
    ];
    if (steps.length !== want.steps.length)
      bad(
        "a step where a difference holds",
        where,
        `${steps.length} for ${want.steps.length}`,
      );
    want.steps.forEach((s, q) => {
      const e = steps[q];
      if (!e) return;
      const middle = (box(groups[s.k - 1]).right + box(groups[s.k]).left) / 2,
        x = stepOf(where, e, y, middle, s),
        node = e.querySelector(".node"),
        to = e.querySelector(".to"),
        ask = e.querySelector(".asked");
      if (Boolean(node) !== s.node)
        bad("one node, on the first that holds", where, `${Boolean(node)}`);
      if (node) nodeOf(where, node, x, y(s.to));
      if (s.holds !== Boolean(to)) bad("a step that holds arrives", where, "");
      if (to && Math.abs(box(to).top + line(to, "Top") / 2 - y(s.to)) > 1.51)
        bad("the step arrives at the second level", where, "");
      same("how much was asked", where, ask?.textContent, s.asked);
      if (ask && !seen(ask)) bad("how much was asked is seen", where, "");
      if (!s.holds) {
        const cap = e.querySelector(".cap");
        if (
          !cap ||
          Math.abs(box(cap).top + line(cap, "Top") / 2 - y(s.to)) > 1.51
        )
          bad("the cap stands at what was asked", where, "");
      }
    });
    const loose = [
      ...p.querySelectorAll(".d-word"),
    ];
    if (loose.length !== want.words.length)
      bad("every line has its words", where, `${loose.length}`);
    want.words.forEach(([v, say], q) => {
      same("the words of a line", where, loose[q]?.textContent, say);
      if (!loose[q]) return;
      const b = words(loose[q])[0],
        off = Math.min(Math.abs(y(v) - b.bottom), Math.abs(b.top - y(v)));
      if (off > 0.6 * b.f)
        bad("words stand on their line", where, `${say}, ${off.toFixed(1)} px`);
    });
    if (want.form === "closer") {
      const l = p.querySelector(".d-limit");
      if (!l || Math.abs(box(l).top + 0.5 - y(want.words[1][0])) > 1.51)
        bad("the line of what is asked", where, "");
    }
    return groups;
  };

  const trend = (p, want, i) => {
    const where = `${i + 1} ${want.measure}`,
      tracks = [
        ...p.querySelectorAll(".d-track"),
      ];
    same(
      "the words of the foot",
      where,
      p.parentElement.querySelector("figcaption p")?.textContent,
      want.foot,
    );
    same(
      "the source of a trend",
      where,
      p.parentElement.querySelector("figcaption p + p")?.textContent,
      want.source,
    );
    const note = p.parentElement.querySelector("figcaption");
    if (
      Math.abs(box(note).left - box(p).left) > 1.5 ||
      box(note).top < box(p).bottom - 0.5
    )
      bad("the foot stands under its drawing", where, "");
    if (tracks.length !== want.rows.length)
      return bad("every series", where, `${tracks.length}`);
    want.rows.forEach((s, k) => {
      const t = tracks[k],
        own = `${where}, ${s.head.slice(0, 14)}`,
        field = box(t.querySelector(".d-field td")),
        lines = [
          ...t.querySelectorAll(".d-line"),
        ],
        nums = lines.map((l) => Number(l.textContent.replaceAll(",", ""))),
        top = Math.max(...nums),
        size = field.height / top,
        y = (v) => field.bottom - v * size;
      same(
        "the name of a drawing",
        own,
        t.querySelector("table").getAttribute("aria-label"),
        s.label,
      );
      same(
        "the head of a series",
        own,
        t.querySelector(".d-head").textContent,
        s.head,
      );
      if (nums[0] !== 0) bad("the grid starts from zero", own, `${nums[0]}`);
      if (top < want.high)
        bad("the grid holds every value", own, `${top} under ${want.high}`);
      if (lines.length > 5) bad("at most five lines", own, `${lines.length}`);
      nums.forEach((v, q) => {
        const l = box(lines[q]);
        if (Math.abs(l.top + 0.5 - y(v)) > 1.51)
          bad("a line stands at its number", own, `${v}`);
        if (colour(lines[q]) !== INK.scale)
          bad("the ink of the grid", own, `${v}`);
        if (q && Math.abs(nums[q] - nums[q - 1] - (nums[1] - nums[0])) > 1e-6)
          bad("lines are evenly apart", own, `${v}`);
      });
      const cells = [
          ...t.querySelectorAll("td"),
        ],
        marks = cells.map((c) =>
          c.classList.contains("d-run") ? mark(c) : null,
        ),
        known = s.runs.flatMap((r, q) =>
          r
            ? [
                q,
              ]
            : [],
        );
      if (cells.length !== s.runs.length)
        bad("every mark of time", own, `${cells.length}`);
      marksOf(
        own,
        known.map((q) => marks[q]),
        known.map((q) => s.runs[q][0]),
        y,
        "trend",
      );
      s.runs.forEach((r, q) => {
        same(
          "the value of a run",
          own,
          cells[q].textContent,
          r ? r[1] : "no value",
        );
        const th = cells[q].previousElementSibling;
        same(
          "the date of a value",
          own,
          th.querySelector(".hidden").textContent,
          want.full[q],
        );
        const say = th.querySelector("span:not(.hidden)");
        if (say) {
          same("the date on the axis", own, say.textContent, want.dates[q]);
          if (seen(say) && marks[q]) {
            const b = words(say)[0];
            if (
              Math.min(marks[q].right, b.right) -
                Math.max(marks[q].left, b.left) <
              (marks[q].right - marks[q].left) / 2
            )
              bad("a date stands under its mark", own, say.textContent);
          }
        }
      });
      const e = t.querySelector(".d-turn");
      if (Boolean(e) !== Boolean(s.step))
        bad("a step where a trend holds", own, `${Boolean(e)}`);
      if (e && s.step) {
        const lane = marks[1].left - marks[0].left,
          at = (q) => marks[0].left + q * lane,
          x = stepOf(own, e, y, at(s.step.b), s.step),
          a = box(e.querySelector(".from")),
          to = box(e.querySelector(".to")),
          node = e.querySelector(".node");
        if (Math.abs(a.left - at(s.step.a)) > 1.51)
          bad(
            "the step starts after the first values",
            own,
            `${(a.left - at(s.step.a)).toFixed(1)}`,
          );
        if (Math.abs(to.top + SIZE.step / 2 - y(s.step.to)) > 1.51)
          bad("the step arrives at the second level", own, "");
        if (Boolean(node) !== s.step.node)
          bad("one node, on the first that holds", own, `${Boolean(node)}`);
        if (node) {
          const b = box(node);
          nodeOf(own, node, (b.left + b.right) / 2, y(s.step.to));
          if (
            marks.some((m) => m && m.right > b.left + 0.5 && m.left < b.right)
          )
            bad("the node covers no value", own, "");
          if (Math.abs(to.right - b.left) > 3)
            bad(
              "the node ends the step",
              own,
              `${(to.right - b.left).toFixed(1)}`,
            );
        }
      }
      const part = box(t.querySelector("table")).width / box(t).width;
      if (part < 2 / 3)
        bad("two thirds of the width are data", own, part.toFixed(2));
    });
  };

  const table = (p, want, i) => {
    const rows = [
        ...p.querySelectorAll(".t-row"),
      ],
      heads = [
        ...p.querySelectorAll("thead .t-mid"),
      ];
    same(
      "the words over a table",
      want.names.join(),
      p.closest(".plot-box").querySelector(".t-lead")?.textContent,
      want.lead,
    );
    same(
      "the name of a drawing",
      want.names.join(),
      p.getAttribute("aria-label"),
      want.label,
    );
    want.names.forEach((n, k) =>
      same("the name of a column", n, heads[k]?.textContent, n),
    );
    const over = [
      ...p.querySelectorAll("thead .t-things span"),
    ];
    want.names.forEach((n, k) =>
      same("the name over the runs", n, over[k]?.textContent, n),
    );
    if (rows.length !== want.rows.length)
      return bad(
        "every row",
        want.names.join(),
        `${rows.length} for ${want.rows.length}`,
      );
    let kind = "";
    want.rows.forEach((r, q) => {
      const e = rows[q],
        where = `${i + 1} ${r.measure}`,
        unit = e.querySelector(".t-unit");
      if (unit) kind = unit.firstChild.data;
      same("the unit of a row", where, kind, r.kind);
      same(
        "the unit beside a measure",
        where,
        e.querySelector(".t-with").textContent,
        r.kind,
      );
      if (
        !seen(e.querySelector(".t-with")) &&
        ![
          ...e.parentElement.querySelectorAll(".t-unit"),
        ].some(seen)
      )
        bad("the unit is seen", where, "");
      same(
        "the measure of a row",
        where,
        e.querySelector(".t-what").firstChild.data,
        r.measure,
      );
      r.cells.forEach((c, k) => {
        same(
          "the value of a row",
          where,
          e.querySelector(`.t-mid.t-${k} b`).textContent,
          c.value,
        );
        same(
          "the name in a row",
          where,
          e.querySelector(`.t-mid.t-${k} .t-of`).textContent,
          want.names[k],
        );
        const range = e.querySelector(`.t-range.t-${k}`),
          each = range.querySelector(".t-each");
        same("the verdict of a thing", where, each?.textContent, c.verdict);
        same(
          "the range of a row",
          where,
          range.textContent.slice(
            0,
            range.textContent.length - (each?.textContent.length ?? 0),
          ),
          c.range,
        );
      });
      same(
        "the difference of a row",
        where,
        e.querySelector(".t-change")?.textContent,
        r.change,
      );
      const small = e.querySelector(".plot.row");
      if (Boolean(small) !== r.runs.some((g) => g.length))
        return bad("the runs of a row", where, "");
      if (!small) return;
      const groups = [
          ...small.querySelectorAll(".d-group"),
        ],
        b = box(groups[0]),
        high = Math.max(...r.runs.flat(), 0),
        y = (v) => b.bottom - (high ? v / high : 0) * b.height;
      if (Math.abs(b.height - SIZE.row) > 0.6)
        bad("the height of a row", where, `${b.height}`);
      const ruled = [
          e,
          ...e.children,
        ].filter((c) => line(c, "Bottom") && box(c).width > 1.5),
        under = Math.min(...ruled.map((c) => box(c).bottom), box(e).bottom),
        lowest = Math.max(
          ...[
            ...small.querySelectorAll(".d-run"),
          ]
            .map(mark)
            .map((m) => m.bottom),
        );
      if (under - lowest < 1.9)
        bad(
          "a run stands off the rule of its row",
          where,
          `${(under - lowest).toFixed(1)} px`,
        );
      r.runs.forEach((g, k) =>
        marksOf(
          where,
          [
            ...groups[k].querySelectorAll(".d-run"),
          ].map(mark),
          g,
          y,
          "row",
        ),
      );
      const steps = [
        ...small.querySelectorAll(".d-step"),
      ];
      if (steps.length !== r.steps.length)
        bad(
          "a step where a difference holds",
          where,
          `${steps.length} for ${r.steps.length}`,
        );
      r.steps.forEach(([k, from, to], s) => {
        if (steps[s])
          stepOf(
            where,
            steps[s],
            y,
            (box(groups[k - 1]).right + box(groups[k]).left) / 2,
            {
              from,
              to,
            },
          );
      });
      if (small.querySelector(".node")) bad("no node in a row", where, "");
    });
  };

  roots.forEach((p, i) => {
    const want = EXPECT.figures[i];
    if (!want) return;
    try {
      (want.form === "table" ? table : want.form === "trend" ? trend : plot)(
        p,
        want,
        i,
      );
    } catch (e) {
      bad("a drawing can be read", `${i + 1} ${want.measure ?? ""}`, e.message);
    }
  });
  document.querySelectorAll(".plot-box, .d-trend").forEach((p, i) => {
    const list = words(p),
      runs = [
        ...p.querySelectorAll(".d-run, .d-level"),
      ]
        .filter((e) => e.offsetWidth)
        .map(mark)
        .filter(Boolean),
      lines = [
        ...p.querySelectorAll(".rise, .from, .to, .cap, .node"),
      ].map(box),
      where = `${i + 1} ${p.querySelector("table")?.getAttribute("aria-label")}`,
      edge = box(p),
      scrolls =
        CTX.spacing &&
        p.scrollWidth > p.clientWidth &&
        getComputedStyle(p).overflowX === "auto";
    if (
      !CTX.spacing &&
      p.matches(".plot-box") &&
      p.scrollWidth > p.clientWidth + 0.5
    )
      bad(
        "a table needs no scroll",
        where,
        `${p.scrollWidth} in ${p.clientWidth}`,
      );
    list.forEach((a, q) => {
      list.slice(q + 1).forEach((b) => {
        if (cross(a, b)) bad("words apart", where, `${a.text} × ${b.text}`);
      });
      if (runs.some((b) => cross(a, b)))
        bad("words off the runs", where, a.text);
      if (lines.some((b) => cross(a, b)))
        bad("words off the step", where, a.text);
      if (!scrolls && (a.right > edge.right + 0.5 || a.left < edge.left - 0.5))
        bad("words inside their drawing", where, a.text);
    });
    const base = p.querySelector(".d-base");
    if (base) {
      const y = box(base).top;
      list.forEach((a) => {
        if (a.top < y - 0.5 && a.bottom > y + 0.5)
          bad("words off the zero", where, a.text);
      });
    }
  });
  const INKS = [
    INK.claim,
    INK.second,
    INK.step,
    INK.text,
  ];
  words(document.body).forEach((a) => {
    if (a.node.parentElement.closest(".not")) return;
    if (!INKS.includes(a.ink)) bad("the ink of a word", a.text, a.ink);
    if (a.f < CTX.least - 0.01) bad("text size", a.text, `${a.f}`);
    const own = getComputedStyle(a.node.parentElement);
    if (own.color === INK.second && Number(own.fontWeight) < 500)
      bad("the secondary ink is for a label", a.text, own.fontWeight);
    const box_ = a.node.parentElement.closest(".plot-box"),
      reached = CTX.spacing && box_ && box_.scrollWidth > box_.clientWidth;
    if (!reached && (a.right > innerWidth + 0.5 || a.left < -0.5))
      bad(
        "inside the page",
        a.text,
        `${a.left.toFixed()} to ${a.right.toFixed()} of ${innerWidth}`,
      );
  });
  if (document.documentElement.scrollWidth > innerWidth)
    bad(
      "no sideways scroll",
      location.pathname,
      `${document.documentElement.scrollWidth}`,
    );
  if (CTX.view) {
    const nodes = [
      ...document.querySelectorAll(".node"),
    ]
      .map((n) => box(n).top + scrollY)
      .sort((a, b) => a - b);
    nodes.slice(1).forEach((y, i) => {
      if (y - nodes[i] < CTX.view)
        facts.push({
          kind: "near nodes",
          name: location.pathname,
          off: y - nodes[i],
        });
    });
  }
  const cases = [
    ...document.querySelectorAll(".case, .shot, .says:not(.not)"),
  ];
  const apart = (rule, where, got, want) => {
    if (Math.abs(got - want) > 1.01)
      bad(rule, where, `${got.toFixed(1)} px for ${want}`);
  };
  EXPECT.stories.forEach(([head, claim, proof, source], i) => {
    const e = cases[i],
      where = head;
    if (!e) return bad("every part", where, "");
    if (e.matches(".shot"))
      return same(
        "the title says what the data says",
        where,
        e.querySelector(".strong").textContent,
        head,
      );
    if (e.matches(".says"))
      return same(
        "the sentence of the proof",
        where,
        e.lastElementChild.textContent,
        proof,
      );
    same(
      "the source of a trend",
      where,
      e.querySelector("figcaption p + p")?.textContent,
      source,
    );
    const h = box(e.querySelector("h2")),
      said = box(e.querySelector(".unit, .plain")),
      drawn = box(e.querySelector(".unit, .plain").nextElementSibling);
    if (!CTX.spacing) {
      apart(
        "the space between two parts",
        where,
        box(e).top - box(e.previousElementSibling).bottom,
        SPACE.part,
      );
      apart(
        "the title, then what it says",
        where,
        said.top - h.bottom,
        SPACE.within,
      );
      apart(
        "what is said, then its drawing",
        where,
        drawn.top - said.bottom,
        SPACE.next,
      );
      if (CTX.wide)
        apart(
          "the proof beside its claim",
          where,
          box(e.querySelector(".unit .proof, .plain")).left - box(e).left,
          SPACE.names + SPACE.within,
        );
    }
    same(
      "the title says what the data says",
      where,
      e.querySelector("h2").textContent,
      head,
    );
    same("the claim", where, e.querySelector(".claim")?.textContent, claim);
    same(
      "the sentence of the proof",
      where,
      e.querySelector(".unit .proof, .plain")?.textContent,
      proof,
    );
    const c = e.querySelector(".claim");
    if (!c) return;
    if (!seen(c)) bad("the claim is seen", where, "");
    const p = words(e.querySelector(".unit .proof")),
      rows = new Set(p.map((w) => Math.round(w.top))).size,
      b = box(c),
      f = p[0].f,
      top = Math.min(...p.map((w) => (w.top + w.bottom) / 2)) - 0.36375 * f,
      foot = Math.max(...p.map((w) => (w.top + w.bottom) / 2)) + 0.36375 * f;
    facts.push({
      claim: b.height,
      kind: "claim",
      name: claim,
      proof: foot - top,
      rows,
    });
    if (CTX.wide && Math.abs(b.bottom - foot) > 2.5)
      bad(
        "the claim stands on the last line of its proof",
        where,
        (b.bottom - foot).toFixed(1),
      );
    if (CTX.wide && b.height > foot - top + 2.5)
      bad(
        "the claim is no taller than its proof",
        where,
        `${b.height.toFixed(1)} for ${(foot - top).toFixed(1)}`,
      );
    if (c.getClientRects().length && box(c).left < box(e).left - 1)
      bad("the claim stays in its field", where, "");
  });
  for (const e of document.querySelectorAll(
    ".case .proof, .plain, figcaption p, .d-scale, .opening .body, .t-lead, .case h2",
  )) {
    if (CTX.spacing || e.closest(".not") || !seen(e)) continue;
    const all = words(e),
      foot = Math.max(...all.map((w) => w.bottom)),
      last = all.filter((w) => foot - w.bottom < w.f / 2),
      wide = last.reduce((sum, w) => sum + w.right - w.left, 0),
      text = e.textContent.trim().split(/\s+/).at(-1),
      g = document.createElement("canvas").getContext("2d");
    g.font = getComputedStyle(e).font;
    if (last.length < all.length && wide < g.measureText(text).width * 1.2)
      bad(
        "no last line of one word",
        e.closest(".case")?.id ?? location.pathname,
        text,
      );
  }
  const doc = document.scrollingElement;
  for (const s of document.querySelectorAll(".d-turn")) {
    const runs = [
      ...s.parentElement.querySelectorAll(".d-run"),
    ];
    for (const i of s.querySelectorAll(".from, .to")) {
      doc.scrollTop += box(i).top - innerHeight / 2;
      const r = runs.find((c) => {
        const m = mark(c);
        return m && cross(m, box(i), 1);
      });
      if (!r) continue;
      const m = mark(r),
        b = box(i),
        order = document.elementsFromPoint(
          (Math.max(m.left, b.left) + Math.min(m.right, b.right)) / 2,
          (Math.max(m.top, b.top) + Math.min(m.bottom, b.bottom)) / 2,
        ),
        under = order.indexOf(i);
      if (under >= 0 && under < order.indexOf(r))
        bad(
          "the step passes under the values",
          r.closest("table").getAttribute("aria-label"),
          "",
        );
    }
  }
  return JSON.stringify({
    facts,
    out,
  });
})();
