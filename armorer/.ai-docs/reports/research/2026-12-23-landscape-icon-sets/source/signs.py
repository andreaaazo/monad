# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import os, sys, glob, importlib.util, re

J = os.environ["WORK"] + "/"
H = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, H)
from names import S
from norm import norm

sp = importlib.util.spec_from_file_location(
    "pages", os.path.join(H, "pages.py")
)
p = importlib.util.module_from_spec(sp)
sp.loader.exec_module(p)
V = {
    "lucide": "octagon-alert octagon-x circle-alert circle-x",
    "tabler": "alert-octagon alert-circle circle-x",
    "phosphor": "warning-octagon warning-circle x-circle",
    "iconoir": "warning-circle xmark-circle octagon",
    "heroicons": "exclamation-circle x-circle",
    "remix": "System/spam-2 System/error-warning System/close-circle System/spam",
    "bootstrap": "exclamation-octagon x-octagon exclamation-circle",
    "carbon": "error--outline misuse--outline warning stop-sign warning--alt error",
    "fluent": "error_circle dismiss_circle",
    "octicons": "stop x-circle alert",
    "radix": "exclamation-circled cross-circled",
    "atlassian": "error status-error cross-circle status-information",
    "polaris": "AlertCircle XCircle AlertDiamond AlertOctagon",
    "spectrum2": "AlertDiamond CloseCircle AlertTriangle",
    "cloudscape": "status-negative status-warning status-stopped",
    "codex": "error alert block",
}
b = ""
for s, l in V.items():
    b += f'<div class="r" style="height:72px;gap:28px"><span style="width:130px">{s}</span>'
    for n in l.split():
        f = S[s] % n
        if not os.path.exists(f):
            b += f'<span class="s" style="width:220px">no {n}</span>'
            continue
        t = norm(s, f).replace("#000", "currentColor")
        if "fill=" not in t[: t.index(">")]:
            t = t.replace("<svg ", '<svg fill="currentColor" ', 1)
        b += f'<span class="r" style="width:220px;gap:8px;font-size:14px">{t.replace("<svg ", "<svg width=56 height=56 ", 1)}{n}</span>'
    b += "</div>"
p.w("signs", "light", b)
