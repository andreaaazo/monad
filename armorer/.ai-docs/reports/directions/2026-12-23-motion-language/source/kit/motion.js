// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
const asked = new URLSearchParams(location.search);
const speed = Number(asked.get("speed") ?? 1);
if (!(speed > 0)) throw new Error("the speed is not a positive number");
const system = matchMedia("(prefers-reduced-motion: reduce)");
export const reduced = () =>
  asked.get("motion") === "reduced" || system.matches;
export const token = (name) =>
  getComputedStyle(document.documentElement)
    .getPropertyValue(`--${name}`)
    .trim();
const milliseconds = (name) => {
  const value = token(name);
  if (!/^[\d.]+ms$/.test(value))
    throw new Error(`--${name} is not a duration in ms: "${value}"`);
  return parseFloat(value) / speed;
};
const curve = (name) => {
  const value = token(name);
  if (!/^(cubic-bezier|linear|steps)\(/.test(value))
    throw new Error(`--${name} is not a curve: "${value}"`);
  return value;
};
export const play = (
  element,
  frames,
  { duration, easing, pseudo, fill = "backwards" },
) =>
  element.animate(frames, {
    duration: milliseconds(duration),
    easing: curve(easing),
    fill,
    pseudoElement: pseudo ?? null,
  });
export const settle = (...elements) => {
  for (const element of elements.flat())
    for (const running of element?.getAnimations({
      subtree: true,
    }) ?? [])
      running.finish();
};
export const place = (element) => element.getBoundingClientRect();
export const linger = (element, box = place(element)) => {
  const copy = element.cloneNode(true);
  copy.removeAttribute("id");
  for (const named of copy.querySelectorAll("[id], [name]"))
    named.removeAttribute(named.id ? "id" : "name");
  copy.inert = true;
  copy.setAttribute("aria-hidden", "true");
  copy.dataset.lingers = "";
  Object.assign(copy.style, {
    height: `${box.height}px`,
    left: `${box.left + scrollX}px`,
    margin: 0,
    position: "absolute",
    top: `${box.top + scrollY}px`,
    width: `${box.width}px`,
  });
  document.body.append(copy);
  return {
    copy,
    until: (running) =>
      running.finished.then(
        () => copy.remove(),
        () => copy.remove(),
      ),
  };
};
