// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

const where = ([before, next], of) => {
  if (before && next) return `between ${of(before)} and ${of(next)}`;
  return before ? `after ${of(before)}` : `before ${of(next)}`;
};
export const say = (status, { name, near, of, after }) => {
  const link = status.querySelector("[data-place]");
  const [before, next] = near;
  const beside = next ?? before;
  beside.id ||= `place-${of(beside).toLowerCase()}`;
  status.querySelector("[data-name]").textContent = name;
  status.querySelector("[data-after]").textContent = after;
  link.textContent = where(near, of);
  link.href = `#${beside.id}`;
  link.onclick = (event) => {
    event.preventDefault();
    beside.scrollIntoView({
      block: "center",
    });
    const field = beside.querySelector("input") ?? beside;
    if (field === beside) beside.tabIndex = -1;
    field.focus({
      preventScroll: true,
    });
  };
  status.hidden = false;
  status.scrollIntoView({
    block: "nearest",
  });
};
