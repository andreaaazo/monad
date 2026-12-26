// SPDX-FileCopyrightText: 2026 Andrea Zorzi
// SPDX-License-Identifier: AGPL-3.0-or-later

import fs from "node:fs";
import http from "node:http";
import path from "node:path";

const [, , P, T, NAMES = "all", THEME = "light"] = process.argv;
const S = {
  antd: {
    btn: '<button class="ant-btn css-var-root ant-btn-css-var ant-btn-default ant-btn-color-default ant-btn-variant-outlined" {A}><span>Save</span></button>',
    css: [
      "antd/dist/reset.css",
      "antd/dist/antd.css",
    ],
    inp: '<input class="ant-input css-var-root ant-input-css-var ant-input-outlined {D:ant-input-disabled}" {A} value="Text">',
  },
  blueprint: {
    btn: '<button class="bp6-button bp6-outlined {D:bp6-disabled}" {A}>Save</button>',
    css: [
      "blueprintjs_core/lib/css/blueprint.css",
    ],
    dark: {
      body: "bp6-dark",
    },
    inp: '<input class="bp6-input {D:bp6-disabled}" {A} value="Text">',
  },
  carbon: {
    btn: '<button class="cds--btn cds--btn--tertiary cds--layout--size-md" {A}>Save</button>',
    css: [
      "carbon_styles/css/styles.min.css",
    ],
    dark: {
      body: "cds--g100",
      html: 'class="cds--g100"',
    },
    inp: '<input class="cds--text-input cds--layout--size-md" {A} value="Text">',
  },
  gitlab: {
    btn: '<button class="btn gl-button btn-default btn-md" {A}><span class="gl-button-text">Save</span></button>',
    css: [
      "gitlab_ui/dist/index.css",
      "gitlab_ui/dist/tailwind.css",
    ],
    dark: {
      html: 'class="gl-dark"',
    },
    inp: '<input class="form-control gl-form-input" {A} value="Text">',
  },
  govuk: {
    btn: '<button class="govuk-button govuk-button--secondary" {A}>Save</button>',
    css: [
      "govuk-frontend/dist/govuk/govuk-frontend.min.css",
    ],
    html: 'class="govuk-template"',
    inp: '<input class="govuk-input" {A} value="Text">',
  },
  nhs: {
    btn: '<button class="nhsuk-button nhsuk-button--secondary" {A}>Save</button>',
    css: [
      "nhsuk-frontend/dist/nhsuk/nhsuk-frontend.min.css",
    ],
    inp: '<input class="nhsuk-input" {A} value="Text">',
  },
  patternfly: {
    btn: '<button class="pf-v6-c-button pf-m-secondary {D:pf-m-disabled}" {A}><span class="pf-v6-c-button__text">Save</span></button>',
    css: [
      "patternfly_patternfly/patternfly.css",
    ],
    dark: {
      html: 'class="pf-v6-theme-dark"',
    },
    inp: '<span class="pf-v6-c-form-control {D:pf-m-disabled}"><input {A} value="Text"></span>',
    pseudoBtn: "::after",
    pseudoInp: "::after",
  },
  primer: {
    btn: '<button class="prc-Button-ButtonBase-9n-Xk" data-variant="default" data-size="medium" {A}><span class="prc-Button-Label-FWkx3">Save</span></button>',
    css: [
      "primer_primitives/dist/css/primitives.css",
      "primer_primitives/dist/css/functional/themes/light.css",
      "primer_primitives/dist/css/functional/themes/dark.css",
      "primer_primitives/dist/css/functional/size/size.css",
      "primer_primitives/dist/css/functional/size/border.css",
      "primer_primitives/dist/css/functional/size/radius.css",
      "primer_primitives/dist/css/base/size/size.css",
      "primer_react/dist/Button/*",
      "primer_css/dist/primer.css",
    ],
    dark: {
      html: 'data-color-mode="dark" data-light-theme="light" data-dark-theme="dark"',
    },
    html: 'data-color-mode="light" data-light-theme="light" data-dark-theme="dark"',
    inp: '<input class="form-control" {A} value="Text">',
  },
  radix: {
    btn: '<button class="rt-reset rt-BaseButton rt-r-size-2 rt-variant-outline rt-Button" data-accent-color="gray" {A} {D2}>Save</button>',
    css: [
      "radix-ui_themes/styles.css",
    ],
    dark: {
      wrap: '<div class="radix-themes dark" data-accent-color="indigo" data-gray-color="slate" data-has-background="false" data-panel-background="translucent" data-radius="medium" data-scaling="100%">{X}</div>',
    },
    inp: '<div class="rt-TextFieldRoot rt-r-size-2 rt-variant-surface"><input class="rt-reset rt-TextFieldInput" {A} value="Text"></div>',
    inpHost: ".rt-TextFieldRoot",
    wrap: '<div class="radix-themes light" data-accent-color="indigo" data-gray-color="slate" data-has-background="false" data-panel-background="translucent" data-radius="medium" data-scaling="100%">{X}</div>',
  },
  salt: {
    btn: '<button class="saltButton saltButton-bordered saltButton-neutral {D:saltButton-disabled}" {A}>Save</button>',
    css: [
      "salt-ds_theme/index.css",
      "salt-ds_core/css/salt-core.css",
    ],
    dark: {
      wrap: '<div class="salt-provider salt-theme salt-theme-next salt-density-medium" data-mode="dark" data-corner="sharp" data-accent="blue" data-action-font="Open Sans" data-heading-font="Open Sans">{X}</div>',
    },
    inp: '<div class="saltInput saltInput-bordered saltInput-primary {D:saltInput-disabled}"><input class="saltInput-input" {A} value="Text"></div>',
    inpHost: ".saltInput",
    wrap: '<div class="salt-provider salt-theme salt-theme-next salt-density-medium" data-mode="light" data-corner="sharp" data-accent="blue" data-action-font="Open Sans" data-heading-font="Open Sans">{X}</div>',
  },
  slds: {
    btn: '<button class="slds-button slds-button_neutral" {A}>Save</button>',
    css: [
      "_x/slds.css",
    ],
    inp: '<input class="slds-input" {A} value="Text">',
  },
  uswds: {
    btn: '<button class="usa-button usa-button--outline" {A}>Save</button>',
    css: [
      "uswds_uswds/dist/css/uswds.min.css",
    ],
    inp: '<input class="usa-input" {A} value="Text">',
  },
  vanilla: {
    btn: '<button class="p-button" {A}>Save</button>',
    css: [
      "_x/vanilla.css",
    ],
    dark: {
      body: "is-dark",
    },
    inp: '<input type="text" class="p-form-validation__input" {A} value="Text">',
  },
};
const srv = http
  .createServer((q, r) => {
    const u = decodeURIComponent(new URL(q.url, "http://x").pathname);
    if (u.startsWith("/page/")) {
      const k = u.slice(6);
      const s = {
        ...S[k],
      };
      if (DARK) Object.assign(s, S[k].dark || {});
      const mk = (t, dis) =>
        t
          .replace("{A}", dis ? "disabled" : "")
          .replace("{D2}", dis ? 'data-disabled="true"' : "")
          .replace(/\{D:([^}]*)\}/g, dis ? "$1" : "");
      let css = [];
      for (const c of s.css) {
        if (c.endsWith("*")) {
          const d = c.slice(0, -1);
          for (const f of fs.readdirSync(P + "/" + d))
            if (f.endsWith(".css")) css.push(d + f);
        } else css.push(c);
      }
      const MM = {
        blueprint: [
          '<div class="bp6-popover"><div class="bp6-popover-content" data-m><ul class="bp6-menu"><li>Rename</li></ul></div></div><div class="bp6-overlay-backdrop" data-v></div><div class="bp6-dialog" data-d>Dialog</div>',
        ],
        carbon: [
          '<ul class="cds--menu cds--menu--open cds--menu--shown" style="position:static;opacity:1" data-m><li class="cds--menu-item">Rename</li></ul><div class="cds--modal is-visible" data-v><div class="cds--modal-container" data-d>Dialog</div></div>',
        ],
        gitlab: [
          '<div class="gl-new-dropdown-panel" style="display:block" data-m>Rename</div><div class="modal-backdrop show" data-v></div><div class="modal gl-modal show" style="display:block"><div class="modal-dialog"><div class="modal-content" data-d>Dialog</div></div></div>',
        ],
        patternfly: [
          '<div class="pf-v6-c-menu" data-m>Rename</div><div class="pf-v6-c-backdrop" data-v></div><div class="pf-v6-c-modal-box" data-d>Dialog</div>',
        ],
        primer: [
          '<div class="Popover-message Box color-shadow-large" data-x></div><div class="prc-Overlay-Overlay-jfs-T" data-m data-visibility-visible>Rename</div><div class="Box Box--overlay" data-d>Dialog</div><div class="prc-Dialog-Backdrop-5Nt2U" data-v></div>',
        ],
        radix: [
          '<div class="rt-PopperContent rt-BaseMenuContent rt-DropdownMenuContent rt-r-size-2 rt-variant-solid" data-m>Rename</div><div class="rt-BaseDialogOverlay rt-DialogOverlay" data-v></div><div class="rt-BaseDialogContent rt-DialogContent rt-r-size-3" data-d>Dialog</div>',
        ],
        salt: [
          '<div class="saltMenuPanel" data-m>Rename</div><div class="saltScrim" data-v></div><div class="saltDialog saltOverlayPanel" data-d>Dialog</div>',
        ],
        slds: [
          '<div class="slds-dropdown" data-m>Rename</div><div class="slds-backdrop slds-backdrop_open" data-v></div><div class="slds-modal slds-fade-in-open"><div class="slds-modal__container"><div class="slds-modal__content" data-d>Dialog</div></div></div>',
        ],
        uswds: [
          '<div class="usa-modal-wrapper is-visible"><div class="usa-modal-overlay" data-v><div class="usa-modal" data-d>Dialog</div></div></div><ul class="usa-nav__submenu" data-m><li>Rename</li></ul>',
        ],
        vanilla: [
          '<span class="p-contextual-menu"><span class="p-contextual-menu__dropdown" aria-hidden="false" style="position:static" data-m>Rename</span></span><div class="p-modal" data-v><div class="p-modal__dialog" data-d>Dialog</div></div>',
        ],
      };
      const cells = MM[k]
        ? MM[k][0]
        : [
            "btn",
            "inp",
          ]
            .map(
              (t) =>
                `<div style="padding:40px;display:block"><div id="${t}" style="width:220px">${mk(s[t], 0)}</div></div><div style="padding:40px"><div id="${t}d" style="width:220px">${mk(s[t], 1)}</div></div>`,
            )
            .join("");
      const X = (s.wrap || "{X}").replace("{X}", cells);
      r.setHeader("content-type", "text/html");
      r.end(
        `<!doctype html><html lang="en" ${s.html || ""}><head><meta charset="utf-8">${css.map((c) => `<link rel="stylesheet" href="/f/${c}">`).join("")}</head><body class="${s.body || ""}" style="margin:0">${X}</body></html>`,
      );
      return;
    }
    if (u.startsWith("/f/")) {
      const f = path.resolve(P, u.slice(3));
      if (
        !f.startsWith(path.resolve(P)) ||
        !fs.existsSync(f) ||
        fs.statSync(f).isDirectory()
      ) {
        r.statusCode = 404;
        r.end();
        return;
      }
      r.setHeader(
        "content-type",
        f.endsWith(".css") ? "text/css" : "application/octet-stream",
      );
      r.end(fs.readFileSync(f));
      return;
    }
    r.statusCode = 404;
    r.end();
  })
  .listen(9471, "127.0.0.1");
const base = "http://127.0.0.1:9377";
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
async function open() {
  const t = await (
    await fetch(`${base}/json/new?about:blank`, {
      method: "PUT",
    })
  ).json();
  const ws = new WebSocket(t.webSocketDebuggerUrl);
  await new Promise((r, j) => {
    ws.onopen = r;
    ws.onerror = j;
  });
  let id = 0;
  const w = new Map();
  ws.onmessage = (m) => {
    const d = JSON.parse(m.data);
    if (d.id) {
      const p = w.get(d.id);
      w.delete(d.id);
      d.error ? p[1](new Error(d.error.message)) : p[0](d.result);
    }
  };
  return {
    close: async () => {
      ws.close();
      await fetch(`${base}/json/close/${t.id}`);
    },
    send: (method, params = {}) =>
      new Promise((r, j) => {
        const n = ++id;
        w.set(n, [
          r,
          j,
        ]);
        ws.send(
          JSON.stringify({
            id: n,
            method,
            params,
          }),
        );
      }),
  };
}
const only = NAMES !== "all" ? NAMES.split(",") : Object.keys(S);
const DARK = THEME === "dark";
const tag = DARK ? "-dark" : "";
const res = {};

async function one(k) {
  const p = await open();
  try {
    await p.send("Page.enable");
    await p.send("Runtime.enable");
    await p.send("Emulation.setDeviceMetricsOverride", {
      deviceScaleFactor: 1,
      height: 700,
      mobile: false,
      width: 900,
    });
    await p.send("Page.navigate", {
      url: "http://127.0.0.1:9471/page/" + k,
    });
    await sleep(2200);
    const e = `(()=>{const o={page:getComputedStyle(document.body).backgroundColor,wrap:(()=>{const w=document.querySelector('.radix-themes,.salt-theme');return w?getComputedStyle(w).backgroundColor:''})()};for(const a of ['m','d','v']){const el=document.querySelector('[data-'+a+']');if(!el)continue;const c=getComputedStyle(el),b=getComputedStyle(el,'::before'),f=getComputedStyle(el,'::after');o[a]={bg:c.backgroundColor,bd:c.borderTopWidth+' '+c.borderTopStyle+' '+c.borderTopColor,ol:c.outlineStyle==='none'?'':c.outlineWidth+' '+c.outlineStyle+' '+c.outlineColor,sh:c.boxShadow+(c.filter!=='none'?' FILTER '+c.filter:''),r:c.borderTopLeftRadius,bf:c.backdropFilter==='none'?'':c.backdropFilter,pb:[b,f].map(x=>x.content!=='none'?x.backgroundColor+' '+x.boxShadow+' '+x.borderTopWidth+' '+x.borderTopColor:'').join(' | ')}}return o})()`;
    const r = await p.send("Runtime.evaluate", {
      expression: e,
      returnByValue: true,
    });
    res[k] = r.result.value;
  } catch (e) {
    res[k] = "ERR " + e.message;
  } finally {
    await p.close().catch(() => {});
  }
}
const names = Object.keys(S).filter(
  (k) =>
    [
      "carbon",
      "uswds",
      "patternfly",
      "primer",
      "vanilla",
      "blueprint",
      "radix",
      "salt",
      "gitlab",
      "slds",
    ].includes(k) &&
    (!DARK || S[k].dark),
);
await Promise.all(names.map(one));
fs.writeFileSync(T + `/overlays${tag}.json`, JSON.stringify(res, null, 1));
for (const k in res) {
  console.log("==", k, "page", res[k].page, res[k].wrap);
  for (const a of [
    "m",
    "d",
    "v",
  ])
    if (res[k][a]) {
      const x = res[k][a];
      console.log(
        "  ",
        a,
        "bg",
        x.bg,
        "| bd",
        x.bd,
        x.ol,
        "| r",
        x.r,
        "| sh",
        x.sh.slice(0, 230),
        x.bf,
        "|",
        x.pb.length > 4 ? x.pb.slice(0, 200) : "",
      );
    }
}
srv.close();
process.exit(0);
