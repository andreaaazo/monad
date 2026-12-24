// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
import { reduced } from "./motion.js";
import { sign } from "./opening.js";
import { say } from "./say.js";

const asked = new URLSearchParams(location.search);
const route = asked.get("route") ?? "route";
if (!/^[\w-]+$/.test(route))
  throw new Error("the name of the route is not a folder");
if (asked.get("theme"))
  document.documentElement.dataset.theme = asked.get("theme");
const sheet = (name) =>
  new Promise((ready, fail) => {
    const link = Object.assign(document.createElement("link"), {
      href: `../../${route}/${name}.css`,
      onerror: fail,
      onload: ready,
      rel: "stylesheet",
    });
    document.head.append(link);
  });
await Promise.all([
  sheet("tokens"),
  sheet("route"),
]);
const { follow, motion } = await import(`../${route}/motion.js`);
document.documentElement.dataset.motion = reduced() ? "reduced" : "full";
const context =
  document.documentElement.dataset.context ?? document.body.dataset.context;
const act = (name, change, about) => {
  const detail = {
    ...about,
    context,
    reduced: reduced(),
  };
  const seen = motion[name]?.before?.(detail);
  change();
  motion[name]?.after?.(detail, seen);
};
const $ = (query, from = document) => from.querySelector(query);
const $$ = (query, from = document) => [
  ...from.querySelectorAll(query),
];

for (const button of $$("[data-note]")) {
  const panel = document.getElementById(button.getAttribute("aria-controls"));
  button.addEventListener("click", () => {
    const opening = panel.hidden;
    act(
      "note",
      () => {
        panel.hidden = !opening;
        button.setAttribute("aria-expanded", opening);
      },
      {
        button,
        opening,
        panel,
      },
    );
  });
}

const list = $(".runs");
if (list) {
  const status = $("[data-status]");
  const button = $("button", status);
  const dialog = $("dialog");
  const waits = new Map();
  let chosen = $(".run.on", list);
  let removed = null;
  const rows = () => $$(".run", list);
  const named = (row) => $("h2", row).textContent;
  const part = (row, name) => $(`[data-part="${name}"]`, row);
  const show = (row, name) => {
    for (const each of $$("[data-part]", row))
      each.hidden = each.dataset.part !== name;
  };
  const stop = (row) => {
    clearTimeout(waits.get(row));
    waits.delete(row);
  };
  const read = (row, count = 0) => {
    const words = $("[data-count]", row);
    const parts = Number(row.dataset.parts);
    words.textContent = row.dataset.wait.replace("{n}", count);
    const pace = Number(asked.get("pace") ?? 900);
    waits.set(
      row,
      setTimeout(() => {
        if (row.dataset.fails !== undefined)
          act("status", () => show(row, "failed"), {
            box: part(row, "failed"),
            kind: "failed",
            row,
            rows: rows(),
          });
        else if (count + 1 < parts) read(row, count + 1);
        else
          act(
            "status",
            () => {
              show(row, "result");
              row.dataset.read = "";
            },
            {
              box: part(row, "result"),
              kind: "read",
              row,
              rows: rows(),
            },
          );
      }, pace),
    );
  };
  const open = (row, byKey) => {
    const from = chosen;
    if (from === row) return;
    act(
      "choose",
      () => {
        if (from) {
          from.classList.remove("on");
          stop(from);
          show(from, null);
        }
        row.classList.add("on");
        $("input", row).checked = true;
        chosen = row;
        if (row.dataset.read !== undefined) show(row, "result");
        else {
          show(row, "waiting");
          read(row);
        }
      },
      {
        byKey,
        from,
        rows: rows(),
        to: row,
      },
    );
  };
  let key = false;
  addEventListener(
    "keydown",
    () => {
      key = true;
    },
    true,
  );
  addEventListener(
    "pointerdown",
    () => {
      key = false;
    },
    true,
  );
  list.addEventListener("change", (event) =>
    open(event.target.closest(".run"), key),
  );
  list.addEventListener("click", (event) => {
    if (!event.target.closest("[data-again]")) return;
    const row = event.target.closest(".run");
    act(
      "status",
      () => {
        show(row, "waiting");
        read(row);
      },
      {
        box: part(row, "waiting"),
        kind: "waiting",
        row,
        rows: rows(),
      },
    );
  });
  const ask = (opening) =>
    act("dialog", () => (opening ? dialog.showModal() : dialog.close()), {
      dialog,
      opening,
    });
  $("[data-ask]").addEventListener("click", () => {
    if (!chosen) return;
    $("[data-name]", dialog).textContent = $("h2", chosen).textContent;
    $("[data-entry]", dialog).textContent = $(
      ".when",
      chosen,
    ).firstChild.textContent;
    ask(true);
  });
  dialog.addEventListener("cancel", (event) => {
    event.preventDefault();
    ask(false);
  });
  $("[data-keep]").addEventListener("click", () => ask(false));
  $("[data-remove]").addEventListener("click", () => {
    const row = chosen;
    ask(false);
    act(
      "remove",
      () => {
        const around = [
          row.previousElementSibling,
          row.nextElementSibling,
        ];
        removed = {
          around,
          row,
        };
        stop(row);
        row.remove();
        chosen = null;
        button.hidden = false;
        say(status, {
          after: "is no longer in this list.",
          name: named(row),
          near: around,
          of: named,
        });
        button.focus();
      },
      {
        row,
        rows: rows(),
        status,
      },
    );
  });
  button.addEventListener("click", () => {
    const { around, row } = removed;
    act(
      "restore",
      () => {
        if (chosen) {
          chosen.classList.remove("on");
          stop(chosen);
          show(chosen, null);
        }
        list.insertBefore(row, around[1]);
        chosen = row;
        row.classList.add("on");
        $("input", row).checked = true;
        say(status, {
          after: "is back in this list.",
          name: named(row),
          near: around,
          of: named,
        });
        button.hidden = true;
        $("input", row).focus();
      },
      {
        row,
        rows: rows(),
        status,
      },
    );
  });
}
const art = $("[data-opening]");
if (art) window.opening = await sign(art, motion.signature, follow);
document.documentElement.dataset.ready = "";
