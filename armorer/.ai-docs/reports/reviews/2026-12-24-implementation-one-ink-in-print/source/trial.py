# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import pathlib
import re
import shutil
import subprocess
import sys
from concurrent.futures import ThreadPoolExecutor

clean, work = map(pathlib.Path, sys.argv[1:])
CSS, TMPL = "internal/css/css.go", "internal/css/sheet.css.tmpl"
CSST, MAIN = "internal/css/css_test.go", "cmd/generate/main.go"
SHEET, RES = "tokens/medium/sheet.tokens.json", "tokens/armorer.resolver.json"
SCHEMA, BRAND = (
    "tokens/contrast.schema.json",
    "tokens/context/brand.tokens.json",
)

PRINT_T = """  @media print {
    :root
{{- range .Sections }},
    [data-{{ $.Context }}="{{ .Context }}"]
{{- end }} {
{{- range .Printed }}
      {{ .Name }}: {{ .Value }};
{{- end }}
    }
  }

"""
PRINT_L = """  @media print {
    :root,
    [data-place="cave"],
    [data-place="snow"] {
      --a-mark: var(--a-ink);
    }
  }

"""
LAST_T = """    color: var({{ .Ink }});
  }
}
"""
LAST_L = """    color: var(--a-ink);
  }
}
"""


def dedent(text):
    return "".join(
        l[2:] if l.startswith("  ") else l for l in text.splitlines(True)
    )


WIDE_T = (
    PRINT_T[17 : PRINT_T.index("{{- range .Printed")],
    "    :root,\n    [data-{{ .Theme }}],\n    [data-{{ .Context }}] {\n",
)
WIDE_L = (
    '    :root,\n    [data-place="cave"],\n    [data-place="snow"] {\n',
    "    :root,\n    [data-mode],\n    [data-place] {\n",
)
OUT_T = [
    (PRINT_T, ""),
    (LAST_T, LAST_T + "\n" + dedent(PRINT_T).rstrip("\n") + "\n"),
]
OUT_L = [
    (PRINT_L, ""),
    (LAST_L, LAST_L + "\n" + dedent(PRINT_L).rstrip("\n") + "\n"),
]
NARROW = (
    "if !slices.Equal(roles, printed[0]) {",
    "if theme == dark && !slices.Equal(roles, printed[len(printed)-2]) {",
)
SCHEME = ("	return sheet.checkSchemes(base)\n", None)
INFO = """,
      "info": {
        "$description": "Information on a sheet: its icon and its word, in the ink of the text.",
        "$value": "{color.text.primary}"
      }"""
ROOTLESS = (
    'strings.ReplaceAll(strings.TrimSuffix(path, root), ".", "-")',
    'strings.ReplaceAll(path, ".", "-")',
)

FAULTS = {
    "1-css-narrow": {CSS: [NARROW]},
    "1b-css-scheme-on-screen-alone": {
        CSS: [
            (
                "		err = sheet.check(media[medium])\n		if err != nil {\n",
                "		err = sheet.check(media[medium])\n		if err != nil && !(medium == sheet.Paper && errors.Is(err, ErrScheme)) {\n",
            )
        ]
    },
    "1c-css-chroma": {
        CSS: [
            (
                "return token.Color == other.Color",
                "return token.Color.Lightness == other.Color.Lightness && token.Color.Hue == other.Color.Hue",
            )
        ]
    },
    "1d-css-alias": {
        CSS: [
            (
                "sameColor(shown[name], screen[name]) && shown[name].Alias == screen[name].Alias",
                "sameColor(shown[name], screen[name])",
            )
        ]
    },
    "2-tmpl-wide": {TMPL: [WIDE_T]},
    "2L-tmpl-wide-literal": {TMPL: [WIDE_T], CSST: [WIDE_L]},
    "3-tmpl-out-of-layer": {TMPL: OUT_T},
    "3L-tmpl-out-of-layer-literal": {TMPL: OUT_T, CSST: OUT_L},
    "4-main-swap": {
        MAIN: [
            (
                "Default: defaultOf(document, contextName), Screen: defaultOf(document, mediumName)",
                "Default: defaultOf(document, mediumName), Screen: defaultOf(document, contextName)",
            )
        ]
    },
    "4b-main-fallback": {MAIN: [('	return ""\n', "	return name\n")]},
    "5-info-left-out": {SHEET: [(INFO, "")]},
    "5b-order": {
        RES: [
            (
                '''      "$ref": "#/modifiers/context"
    },
    {
      "$ref": "#/modifiers/medium"''',
                '''      "$ref": "#/modifiers/medium"
    },
    {
      "$ref": "#/modifiers/context"''',
            )
        ]
    },
    "6-schema-two-choices": {
        SCHEMA: [
            (
                '"minProperties": 1,',
                '"maxProperties": 2,\n              "minProperties": 1,',
            )
        ]
    },
    "7-test-weaker": {
        CSST: [('mark.Alias = "a.ink.$root"', 'mark.Alias = "a.ink"')]
    },
    "7F-root-kept": {CSS: [ROOTLESS]},
    "7TF-root-kept-test-weaker": {
        CSST: [('mark.Alias = "a.ink.$root"', 'mark.Alias = "a.ink"')],
        CSS: [ROOTLESS],
    },
}

GO = ["mise", "exec", "--", "go"]
SHEET_FILE = "tokens/generated/armorer.css"


def trial(name):
    at = work / name
    shutil.copytree(clean, at)
    for path, edits in FAULTS[name].items():
        text = (at / path).read_text()
        for old, new in edits:
            assert text.count(old) == 1, (name, path, old)
            text = text.replace(old, new)
        (at / path).write_text(text)
    made = subprocess.run(
        [*GO, "run", "./cmd/generate", "tokens", "generated/armorer.css"],
        cwd=at,
        capture_output=True,
        text=True,
    )
    if made.returncode == 0:
        (at / SHEET_FILE).write_text(made.stdout)
    tests = ["./internal/css", "./cmd/generate", "./tokens"]
    done = subprocess.run(
        [*GO, "test", "-count=1", *tests],
        cwd=at,
        capture_output=True,
        text=True,
    )
    failed = sorted(set(re.findall(r"^--- FAIL: (\w+)", done.stdout, re.M)))
    if done.returncode and not failed:
        failed = [(done.stdout + done.stderr)[-200:]]
    shutil.rmtree(at)
    refused = "refused" if made.returncode else "written"
    return f"{name} | {refused} | {', '.join(failed) or 'survived'}"


with ThreadPoolExecutor(6) as pool:
    for line in pool.map(trial, FAULTS):
        print(line, flush=True)
