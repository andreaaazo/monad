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
        blueprint: {
          check:
            '<label class="bp6-control bp6-checkbox"><input type="checkbox"><span class="bp6-control-indicator" data-b></span><span data-t>Keep</span></label>',
          dense:
            '<table class="bp6-html-table bp6-html-table-condensed bp6-compact"><tbody><tr data-r><td>Row</td><td>2</td></tr></tbody></table>',
          field:
            '<div class="bp6-form-group"><label class="bp6-label" data-l>Name</label><div class="bp6-form-content"><input class="bp6-input" data-f></div></div>',
          menu: '<ul class="bp6-menu"><li><a class="bp6-menu-item" data-m><div class="bp6-fill">Rename</div></a></li></ul>',
          table:
            '<table class="bp6-html-table"><tbody><tr data-r><td>Row</td><td>2</td></tr></tbody></table>',
        },
        carbon: {
          check:
            '<div class="cds--form-item cds--checkbox-wrapper"><input type="checkbox" class="cds--checkbox" id="k"><label for="k" class="cds--checkbox-label"><span class="cds--checkbox-label-text" data-t>Keep</span></label></div>',
          dense:
            '<table class="cds--data-table cds--data-table--xs"><tbody><tr data-r><td>Row</td><td>2</td></tr></tbody></table>',
          field:
            '<div class="cds--form-item"><label class="cds--label" data-l>Name</label><input data-f class="cds--text-input cds--layout--size-md"></div>',
          menu: '<ul class="cds--menu cds--menu--open cds--menu--shown" style="position:static;opacity:1"><li class="cds--menu-item" data-m><div class="cds--menu-item__label">Rename</div></li><li class="cds--menu-item"><div class="cds--menu-item__label">Copy</div></li></ul>',
          pair: '<div class="cds--btn-set"><button class="cds--btn cds--btn--secondary">A</button><button class="cds--btn cds--btn--primary">B</button></div>',
          table:
            '<table class="cds--data-table cds--data-table--lg"><tbody><tr data-r><td>Row</td><td>2</td></tr></tbody></table>',
        },
        gitlab: {
          dense:
            '<table class="table b-table gl-table table-sm"><tbody><tr data-r><td>Row</td><td>2</td></tr></tbody></table>',
          field:
            '<div class="form-group gl-form-group"><label class="col-form-label" data-l>Name</label><div><input class="form-control gl-form-input" data-f></div></div>',
          table:
            '<table class="table b-table gl-table"><tbody><tr data-r><td>Row</td><td>2</td></tr></tbody></table>',
        },
        govuk: {
          check:
            '<div class="govuk-checkboxes"><div class="govuk-checkboxes__item"><input class="govuk-checkboxes__input" type="checkbox" data-b><label class="govuk-label govuk-checkboxes__label" data-t>Keep</label></div></div>',
          dense:
            '<table class="govuk-table govuk-table--small-text-until-tablet"><tbody class="govuk-table__body"><tr class="govuk-table__row" data-r><td class="govuk-table__cell">Row</td></tr></tbody></table>',
          field:
            '<div class="govuk-form-group"><label class="govuk-label" data-l>Name</label><input data-f class="govuk-input"></div>',
          pair: '<div class="govuk-button-group"><button class="govuk-button">A</button><button class="govuk-button govuk-button--secondary">B</button></div>',
          table:
            '<table class="govuk-table"><tbody class="govuk-table__body"><tr class="govuk-table__row" data-r><td class="govuk-table__cell">Row</td><td class="govuk-table__cell">2</td></tr></tbody></table>',
        },
        patternfly: {
          check:
            '<div class="pf-v6-c-check"><input class="pf-v6-c-check__input" type="checkbox" data-b><label class="pf-v6-c-check__label" data-t>Keep</label></div>',
          dense:
            '<table class="pf-v6-c-table pf-m-compact"><tbody class="pf-v6-c-table__tbody"><tr class="pf-v6-c-table__tr" data-r><td class="pf-v6-c-table__td">Row</td><td class="pf-v6-c-table__td">2</td></tr></tbody></table>',
          field:
            '<form class="pf-v6-c-form"><div class="pf-v6-c-form__group"><div class="pf-v6-c-form__group-label"><label class="pf-v6-c-form__label" data-l><span class="pf-v6-c-form__label-text">Name</span></label></div><div class="pf-v6-c-form__group-control"><span class="pf-v6-c-form-control" data-f><input></span></div></div></form>',
          menu: '<div class="pf-v6-c-menu"><div class="pf-v6-c-menu__content"><ul class="pf-v6-c-menu__list"><li class="pf-v6-c-menu__list-item" data-m><button class="pf-v6-c-menu__item"><span class="pf-v6-c-menu__item-main"><span class="pf-v6-c-menu__item-text">Rename</span></span></button></li></ul></div></div>',
          pair: '<div class="pf-v6-c-action-list"><div class="pf-v6-c-action-list__item"><button class="pf-v6-c-button pf-m-primary">A</button></div><div class="pf-v6-c-action-list__item"><button class="pf-v6-c-button pf-m-secondary">B</button></div></div>',
          table:
            '<table class="pf-v6-c-table"><tbody class="pf-v6-c-table__tbody"><tr class="pf-v6-c-table__tr" data-r><td class="pf-v6-c-table__td">Row</td><td class="pf-v6-c-table__td">2</td></tr></tbody></table>',
        },
        primer: {
          dense:
            '<div class="prc-DataTable-TableContainer-hn0p3"><table class="prc-DataTable-Table-7ux1n" data-cell-padding="condensed" style="--grid-template-columns:1fr 1fr"><tbody class="prc-DataTable-TableBody-QKQy2"><tr class="prc-DataTable-TableRow-Icc7F" data-r><td class="prc-DataTable-TableCell-Fk4ve">Row</td><td class="prc-DataTable-TableCell-Fk4ve">2</td></tr></tbody></table></div>',
          field:
            '<div class="prc-FormControl-ControlVerticalLayout-8YotI"><label class="prc-FormControl-Label" data-l>Name</label><input class="form-control" data-f></div>',
          menu: '<ul class="prc-ActionList-ActionList-rPFF2" data-variant="inset"><li class="prc-ActionList-ActionListItem-So4vC" data-m><button class="prc-ActionList-ActionListContent-KBb8-" data-size="medium"><span class="prc-ActionList-Spacer-4tR2m"></span><span class="prc-ActionList-ActionListSubContent-gKsFp"><span class="prc-ActionList-ItemLabel-81ohH">Rename</span></span></button></li></ul>',
          table:
            '<div class="prc-DataTable-TableContainer-hn0p3"><table class="prc-DataTable-Table-7ux1n" data-cell-padding="normal" style="--grid-template-columns:1fr 1fr"><tbody class="prc-DataTable-TableBody-QKQy2"><tr class="prc-DataTable-TableRow-Icc7F" data-r><td class="prc-DataTable-TableCell-Fk4ve">Row</td><td class="prc-DataTable-TableCell-Fk4ve">2</td></tr></tbody></table></div>',
        },
        radix: {
          dense:
            '<div class="rt-TableRoot rt-r-size-1 rt-variant-ghost"><table class="rt-TableRootTable"><tbody class="rt-TableBody"><tr class="rt-TableRow" data-r><td class="rt-TableCell">Row</td><td class="rt-TableCell">2</td></tr></tbody></table></div>',
          menu: '<div class="rt-PopperContent rt-BaseMenuContent rt-DropdownMenuContent rt-r-size-2 rt-variant-solid"><div class="rt-BaseMenuViewport"><div class="rt-reset rt-BaseMenuItem rt-DropdownMenuItem" data-m>Rename</div></div></div>',
          table:
            '<div class="rt-TableRoot rt-r-size-2 rt-variant-ghost"><table class="rt-TableRootTable"><tbody class="rt-TableBody"><tr class="rt-TableRow" data-r><td class="rt-TableCell">Row</td><td class="rt-TableCell">2</td></tr></tbody></table></div>',
        },
        salt: {
          check:
            '<label class="saltCheckbox"><input type="checkbox" class="saltCheckbox-input"><div class="saltCheckboxIcon" data-b></div><span data-t>Keep</span></label>',
          dense:
            '<div class="salt-provider salt-theme salt-theme-next salt-density-high" data-mode="light" data-corner="sharp"><table class="saltTable saltTable-primary saltTable-divider-tertiary"><tbody><tr data-r><td>Row</td><td>2</td></tr></tbody></table></div>',
          field:
            '<div class="saltFormField saltFormField-labelTop"><label class="saltFormFieldLabel" data-l>Name</label><div class="saltInput saltInput-bordered saltInput-primary" data-f><input class="saltInput-input"></div></div>',
          menu: '<div class="saltMenuPanel"><div class="saltMenuPanel-container"><div class="saltMenuItem" data-m>Rename</div></div></div>',
          table:
            '<table class="saltTable saltTable-primary saltTable-divider-tertiary"><tbody><tr data-r><td>Row</td><td>2</td></tr></tbody></table>',
        },
        slds: {
          check:
            '<div class="slds-checkbox"><input type="checkbox" id="k"><label class="slds-checkbox__label" for="k"><span class="slds-checkbox_faux" data-b></span><span class="slds-form-element__label" data-t>Keep</span></label></div>',
          field:
            '<div class="slds-form-element"><label class="slds-form-element__label" data-l>Name</label><div class="slds-form-element__control"><input class="slds-input" data-f></div></div>',
          menu: '<div class="slds-dropdown" style="position:static"><ul class="slds-dropdown__list"><li class="slds-dropdown__item"><a data-m><span class="slds-truncate">Rename</span></a></li></ul></div>',
          pair: '<div><button class="slds-button slds-button_neutral">A</button><button class="slds-button slds-button_brand">B</button></div>',
          table:
            '<table class="slds-table slds-table_cell-buffer slds-table_bordered"><tbody><tr data-r><td>Row</td><td>2</td></tr></tbody></table>',
        },
        uswds: {
          check:
            '<div class="usa-checkbox"><input class="usa-checkbox__input" id="k" type="checkbox"><label class="usa-checkbox__label" for="k" data-t>Keep</label></div>',
          dense:
            '<table class="usa-table usa-table--compact"><tbody><tr data-r><td>Row</td><td>2</td></tr></tbody></table>',
          field:
            '<div class="usa-form-group"><label class="usa-label" data-l>Name</label><input data-f class="usa-input"></div>',
          pair: '<ul class="usa-button-group"><li class="usa-button-group__item"><button class="usa-button">A</button></li><li class="usa-button-group__item"><button class="usa-button usa-button--outline">B</button></li></ul>',
          table:
            '<table class="usa-table"><tbody><tr data-r><td>Row</td><td>2</td></tr></tbody></table>',
        },
        vanilla: {
          check:
            '<label class="p-checkbox"><input type="checkbox" class="p-checkbox__input"><span class="p-checkbox__label" data-t>Keep</span></label>',
          dense:
            '<div class="u-dense is-dense"><table class="is-dense u-dense"><tbody><tr data-r><td>Row</td><td>2</td></tr></tbody></table></div>',
          field:
            '<div class="p-form__group"><label class="p-form__label" data-l>Name</label><div class="p-form__control"><input type="text" data-f></div></div>',
          menu: '<span class="p-contextual-menu"><span class="p-contextual-menu__dropdown" aria-hidden="false" style="position:static"><span class="p-contextual-menu__group"><button class="p-contextual-menu__link" data-m>Rename</button></span></span></span>',
          pair: '<div><button class="p-button">A</button><button class="p-button">B</button></div>',
          table:
            "<table><tbody><tr data-r><td>Row</td><td>2</td></tr></tbody></table>",
        },
      };
      const cells = true
        ? Object.entries(MM[k])
            .map(
              ([n, h]) =>
                `<section id="${n}" style="padding:16px;width:420px">${h}</section>`,
            )
            .join("")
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
const DARK = THEME === "dark";
const tag = DARK ? "-dark" : "";
const res = {};

async function one(k) {
  const p = await open();
  try {
    await p.send("Page.enable");
    await p.send("Runtime.enable");
    await p.send("Emulation.setDeviceMetricsOverride", {
      deviceScaleFactor: 1.5,
      height: 900,
      mobile: false,
      width: 900,
    });
    await p.send("Page.navigate", {
      url: "http://127.0.0.1:9471/page/" + k,
    });
    await sleep(2200);
    const e = `(()=>{const T=(el)=>{const w=document.createTreeWalker(el,4);let n;while(n=w.nextNode())if(n.data.trim()){const r=document.createRange();r.selectNodeContents(n);return r.getBoundingClientRect()}};const q=(s)=>document.querySelector(s);const R=x=>Math.round(x*10)/10;const o={};const m=q('#menu [data-m]');if(m){const a=m.getBoundingClientRect(),t=T(m),p=m.closest('ul,.rt-BaseMenuContent,.saltMenuPanel,.p-contextual-menu__dropdown').getBoundingClientRect();o.menu={row:R(a.height),left:R(t.left-a.left),fromEdge:R(t.left-p.left),panelTop:R(a.top-p.top),fs:getComputedStyle(m).fontSize}}
for(const n of ['table','dense']){const r=q('#'+n+' [data-r]');if(r){const td=r.children[0],c=getComputedStyle(td);o[n]={row:R(r.getBoundingClientRect().height),pad:c.padding,fs:c.fontSize+'/'+c.lineHeight}}}
const l=q('#field [data-l]'),f=q('#field [data-f]');if(l&&f){const t=T(l),b=l.getBoundingClientRect(),g=f.getBoundingClientRect();o.field={boxGap:R(g.top-b.bottom),inkGap:R(g.top-t.bottom)}}
const t=q('#check [data-t]');if(t){let b=q('#check [data-b]');let right;if(b)right=b.getBoundingClientRect().right;else{const c=getComputedStyle(q('#check label'),'::before');const c2=getComputedStyle(t,'::before');o.checkPseudo=[c.left,c.width,c2.left,c2.width].join(' ');const L=q('#check label').getBoundingClientRect().left;right=L+(parseFloat(c.width)||parseFloat(c2.width))}o.check=R(T(t).left-right)}
const bs=[...document.querySelectorAll('#pair button')];if(bs.length)o.pair=R(bs[1].getBoundingClientRect().left-bs[0].getBoundingClientRect().right);return o})()`;
    const r = await p.send("Runtime.evaluate", {
      expression: e,
      returnByValue: true,
    });
    res[k] =
      r.result.value ?? r.exceptionDetails.exception.description.slice(0, 300);
    const sc = await p.send("Page.captureScreenshot", {
      format: "png",
    });
    fs.writeFileSync(`${T}/${k}.png`, Buffer.from(sc.data, "base64"));
  } catch (e) {
    res[k] = "ERR " + e.message;
  } finally {
    await p.close().catch(() => {});
  }
}
await Promise.all(
  Object.keys(S)
    .filter((k) =>
      [
        "carbon",
        "govuk",
        "uswds",
        "patternfly",
        "primer",
        "vanilla",
        "blueprint",
        "radix",
        "salt",
        "gitlab",
        "slds",
      ].includes(k),
    )
    .map(one),
);
fs.writeFileSync(T + "/inside.json", JSON.stringify(res, null, 1));
for (const k in res) console.log(k, JSON.stringify(res[k]));
srv.close();
process.exit(0);
