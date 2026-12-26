# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later

import re, sys, glob, os

P = sys.argv[1]
files = {
    "carbon": ["carbon_styles/css/styles.css"],
    "govuk": ["govuk-frontend/dist/govuk/govuk-frontend.min.css"],
    "nhs": ["nhsuk-frontend/dist/nhsuk/nhsuk-frontend.min.css"],
    "uswds": ["uswds_uswds/dist/css/uswds.css"],
    "patternfly": ["patternfly_patternfly/patternfly.css"],
    "primer": ["primer_css/dist/primer.css"]
    + [
        os.path.relpath(f, P)
        for f in glob.glob(P + "/primer_react/dist/**/*.css", recursive=True)
    ],
    "blueprint": ["blueprintjs_core/lib/css/blueprint.css"],
    "radix": ["radix-ui_themes/styles.css"],
    "salt": ["salt-ds_theme/index.css", "salt-ds_core/css/salt-core.css"],
    "gitlab": ["gitlab_ui/dist/index.css", "gitlab_ui/dist/tailwind.css"],
    "slds": ["_x/slds.css"],
    "vanilla": ["_x/vanilla.css"],
    "ui5": [
        os.path.relpath(f, P)
        for f in glob.glob(
            P + "/ui5_webcomponents/dist/css/**/*.css", recursive=True
        )
    ],
    "antd": ["antd/dist/antd.css"],
}


def rules(css):
    css = re.sub(r"/\*.*?\*/", "", css, flags=re.S)
    i = 0
    stack = []
    buf = ""
    out = []
    for ch in css:
        if ch == "{":
            stack.append(buf.strip())
            buf = ""
        elif ch == "}":
            if stack:
                sel = stack.pop()
                if buf.strip():
                    out.append(
                        (
                            " ".join(stack[-1:])
                            if stack and stack[-1].startswith("@")
                            else "",
                            sel,
                            buf.strip(),
                        )
                    )
            buf = ""
        elif ch == ";" and not stack:
            buf = ""
        else:
            buf += ch
    return out


for k, fs in files.items():
    R = []
    for f in fs:
        p = os.path.join(P, f)
        if os.path.exists(p):
            R += rules(open(p, encoding="utf8", errors="replace").read())
    dis = [
        r
        for r in R
        if re.search(r"disabled|aria-disabled|is-disabled", r[1])
        and re.search(r"(border|outline)[^;]*\b(dashed|dotted)\b", r[2])
    ]
    act = [
        r
        for r in R
        if re.search(r":active|pressed|\[active", r[1])
        and (
            re.search(r"\bdouble\b", r[2])
            or len(
                re.findall(
                    r"inset",
                    (re.search(r"box-shadow:([^;]*)", r[2]) or [0, ""])[1],
                )
            )
            > 1
            or re.search(r"outline-offset", r[2])
        )
    ]
    print(
        "==",
        k,
        len(R),
        "rules; disabled+dashed/dotted",
        len(dis),
        "; pressed+double/2 insets/offset outline",
        len(act),
    )
    for r in dis[:8]:
        print(
            "  D",
            r[0][:40],
            "|",
            re.sub(r"\s+", " ", r[1])[:170],
            "|",
            re.search(r"[^;]*(dashed|dotted)[^;]*", r[2])[0].strip()[:90],
        )
    for r in act[:8]:
        print(
            "  P",
            r[0][:40],
            "|",
            re.sub(r"\s+", " ", r[1])[:170],
            "|",
            re.sub(r"\s+", " ", r[2])[:200],
        )
