// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
async () => {
  const signs = JSON.parse(document.querySelector("#signs").textContent);
  const names = Object.keys(signs);
  const pixels = async (inside, size) => {
    const image = new Image();
    image.src = `data:image/svg+xml,${encodeURIComponent(`<svg xmlns="http://www.w3.org/2000/svg" width="${size}" height="${size}" viewBox="0 0 16 16" fill="none" color="#000">${inside}</svg>`)}`;
    await image.decode();
    const canvas = new OffscreenCanvas(size + 8, size + 8);
    const context = canvas.getContext("2d");
    context.drawImage(image, 4, 4, size, size);
    const { data } = context.getImageData(0, 0, size + 8, size + 8);
    return data.filter((_, i) => i % 4 === 3);
  };
  const alike = (a, b) => {
    const mean = (v) => v.reduce((s, x) => s + x, 0) / v.length;
    const [p, q] = [
      mean(a),
      mean(b),
    ];
    let [ab, aa, bb] = [
      0,
      0,
      0,
    ];
    a.forEach((x, i) => {
      ab += (x - p) * (b[i] - q);
      aa += (x - p) ** 2;
      bb += (b[i] - q) ** 2;
    });
    return ab / Math.sqrt(aa * bb);
  };
  const out = {};
  for (const size of [
    16,
    18,
    20,
  ]) {
    const drawn = {};
    for (const name of names) drawn[name] = await pixels(signs[name], size);
    names.forEach((a, i) =>
      names.slice(i + 1).forEach((b) => {
        const r = alike(drawn[a], drawn[b]);
        const key = `${a}/${b}`;
        if (r > (out[key]?.[0] ?? -1))
          out[key] = [
            Number(r.toFixed(3)),
            size,
          ];
      }),
    );
  }
  return Object.entries(out).sort((a, b) => b[1][0] - a[1][0]);
};
