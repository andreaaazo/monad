// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later
const VERTEX = `#version 300 es
in vec2 corner; in vec2 span; in vec3 quiet; in vec3 lit; in float alpha; in float row; in vec2 wide;
uniform vec2 size; uniform float half_width; uniform sampler2D state;
out vec3 light; out float across; out float strength; out float spread;
void main() {
  vec4 s = texelFetch(state, ivec2(int(row), 0), 0);
  float y = mix(span.x, span.y, s.r);
  light = mix(quiet, lit, s.g) * s.b;
  across = corner.y;
  strength = alpha;
  spread = mix(wide.x, wide.y, s.g);
  vec2 at = vec2(corner.x, y + corner.y * half_width);
  gl_Position = vec4(at.x / size.x * 2. - 1., 1. - at.y / size.y * 2., 0., 1.);
}`;
const FRAGMENT = `#version 300 es
precision highp float;
in vec3 light; in float across; in float strength; in float spread;
uniform float half_width; out vec4 colour;
void main() { float d = across * half_width; colour = vec4(light * strength * exp(-d * d / spread), 0.); }`;
const PLATE_VERTEX = `#version 300 es
in vec2 corner; out vec2 at;
void main() { at = vec2(corner.x, 1. - corner.y); gl_Position = vec4(corner * 2. - 1., 0., 1.); }`;
const PLATE_FRAGMENT = `#version 300 es
precision highp float;
in vec2 at; uniform sampler2D plate; uniform float weight; out vec4 colour;
void main() { colour = vec4(texture(plate, at).rgb, weight); }`;

const program = (gl, vertex, fragment) => {
  const p = gl.createProgram();
  for (const [type, source] of [
    [
      gl.VERTEX_SHADER,
      vertex,
    ],
    [
      gl.FRAGMENT_SHADER,
      fragment,
    ],
  ]) {
    const s = gl.createShader(type);
    gl.shaderSource(s, source);
    gl.compileShader(s);
    if (!gl.getShaderParameter(s, gl.COMPILE_STATUS))
      throw new Error(gl.getShaderInfoLog(s));
    gl.attachShader(p, s);
  }
  gl.linkProgram(p);
  if (!gl.getProgramParameter(p, gl.LINK_STATUS))
    throw new Error(gl.getProgramInfoLog(p));
  return p;
};
const plateOf = async (gl, url) => {
  const image = new Image();
  image.src = url;
  await image.decode();
  const t = gl.createTexture();
  gl.bindTexture(gl.TEXTURE_2D, t);
  gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGB8, gl.RGB, gl.UNSIGNED_BYTE, image);
  for (const [k, v] of [
    [
      gl.TEXTURE_MIN_FILTER,
      gl.LINEAR,
    ],
    [
      gl.TEXTURE_MAG_FILTER,
      gl.LINEAR,
    ],
    [
      gl.TEXTURE_WRAP_S,
      gl.CLAMP_TO_EDGE,
    ],
    [
      gl.TEXTURE_WRAP_T,
      gl.CLAMP_TO_EDGE,
    ],
  ])
    gl.texParameteri(gl.TEXTURE_2D, k, v);
  return t;
};

export const field = async (canvas, base) => {
  const gl = canvas.getContext("webgl2", {
    alpha: false,
    antialias: true,
    preserveDrawingBuffer: true,
  });
  if (!gl) return null;
  const data = await (await fetch(`${base}/field-lines.json`)).json();
  canvas.width = data.width;
  canvas.height = data.height;
  const [ground, picture] = await Promise.all([
    plateOf(gl, `${base}/field-ground.png`),
    plateOf(gl, `${base}/wallpaper-monogram.png`),
  ]);
  const lines = program(gl, VERTEX, FRAGMENT);
  const plate = program(gl, PLATE_VERTEX, PLATE_FRAGMENT);
  const vertices = [];
  const strips = [];
  data.lines.forEach((line, row) => {
    const first = vertices.length / 14;
    line.from.forEach((from, k) => {
      const x = line.x + k * line.step;
      for (const side of [
        -1,
        1,
      ])
        vertices.push(
          x,
          side,
          from,
          line.to[k],
          ...line.quiet[k].map((c) => c / 255),
          ...line.lit[k].map((c) => c / 255),
          line.alpha[k],
          row,
          ...line.wide[k],
        );
    });
    strips.push([
      first,
      line.from.length * 2,
    ]);
  });
  const buffer = gl.createBuffer();
  gl.bindBuffer(gl.ARRAY_BUFFER, buffer);
  gl.bufferData(gl.ARRAY_BUFFER, new Float32Array(vertices), gl.STATIC_DRAW);
  const lineArray = gl.createVertexArray();
  gl.bindVertexArray(lineArray);
  let offset = 0;
  for (const [name, count] of [
    [
      "corner",
      2,
    ],
    [
      "span",
      2,
    ],
    [
      "quiet",
      3,
    ],
    [
      "lit",
      3,
    ],
    [
      "alpha",
      1,
    ],
    [
      "row",
      1,
    ],
    [
      "wide",
      2,
    ],
  ]) {
    const at = gl.getAttribLocation(lines, name);
    if (at >= 0) {
      gl.enableVertexAttribArray(at);
      gl.vertexAttribPointer(at, count, gl.FLOAT, false, 56, offset * 4);
    }
    offset += count;
  }
  const quad = gl.createBuffer();
  gl.bindBuffer(gl.ARRAY_BUFFER, quad);
  gl.bufferData(
    gl.ARRAY_BUFFER,
    new Float32Array([
      0,
      0,
      1,
      0,
      0,
      1,
      1,
      1,
    ]),
    gl.STATIC_DRAW,
  );
  const plateArray = gl.createVertexArray();
  gl.bindVertexArray(plateArray);
  gl.enableVertexAttribArray(gl.getAttribLocation(plate, "corner"));
  gl.vertexAttribPointer(
    gl.getAttribLocation(plate, "corner"),
    2,
    gl.FLOAT,
    false,
    0,
    0,
  );
  const state = gl.createTexture();
  gl.getExtension("EXT_color_buffer_float");
  const lay = (texture, weight) => {
    gl.useProgram(plate);
    gl.bindVertexArray(plateArray);
    gl.activeTexture(gl.TEXTURE0);
    gl.bindTexture(gl.TEXTURE_2D, texture);
    gl.uniform1i(gl.getUniformLocation(plate, "plate"), 0);
    gl.uniform1f(gl.getUniformLocation(plate, "weight"), weight);
    gl.blendFunc(gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA);
    gl.drawArrays(gl.TRIANGLE_STRIP, 0, 4);
  };
  const draw = (of) => {
    const each = (say) =>
      data.lines.map((line, row) =>
        say(row, data.lines.length, line.x === 450 ? "A" : "Z"),
      );
    gl.viewport(0, 0, canvas.width, canvas.height);
    gl.enable(gl.BLEND);
    lay(of.over === "picture" ? picture : ground, 1);
    gl.useProgram(lines);
    gl.bindVertexArray(lineArray);
    gl.activeTexture(gl.TEXTURE1);
    gl.bindTexture(gl.TEXTURE_2D, state);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.NEAREST);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.NEAREST);
    gl.uniform1i(gl.getUniformLocation(lines, "state"), 1);
    gl.uniform2f(gl.getUniformLocation(lines, "size"), data.width, data.height);
    gl.uniform1f(gl.getUniformLocation(lines, "half_width"), 8);
    gl.blendEquation(gl.MAX);
    for (const rows of [
      of.trace && each(of.trace),
      each(of.line),
    ].filter(Boolean)) {
      gl.texImage2D(
        gl.TEXTURE_2D,
        0,
        gl.RGBA32F,
        rows.length,
        1,
        0,
        gl.RGBA,
        gl.FLOAT,
        new Float32Array(
          rows.flatMap(({ lift, light = lift, ink = 1 }) => [
            lift,
            light,
            ink,
            0,
          ]),
        ),
      );
      for (const [first, count] of strips)
        gl.drawArrays(gl.TRIANGLE_STRIP, first, count);
    }
    gl.blendEquation(gl.FUNC_ADD);
    if (of.picture > 0) lay(picture, of.picture);
  };
  return {
    count: data.lines.length,
    draw,
  };
};
