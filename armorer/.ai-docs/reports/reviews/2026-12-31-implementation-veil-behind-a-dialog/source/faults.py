# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Usage: faults.py list | plain|browser|tests|tests-browser <a folder with a copy of armorer> [0|1]

The folder holds armorer and, beside it, what its tests read of the repository. Makes each fault alone in the
copy, writes the generated files again when a token changed, runs the tests of cmd/generate, docs and tokens,
the likely ones first, and prints those that fail, or PASSES. 0 or 1 takes one half of the faults.
"""

import json, os, subprocess, sys
ENV = dict(os.environ, MISE_TRUSTED_CONFIG_PATHS=os.path.abspath(sys.argv[2]) if len(sys.argv) > 2 else '', GOENV='off', GOFLAGS='-buildvcs=false', GOTOOLCHAIN='local', GOWORK='off')
CAP = ['systemd-run', '--user', '--scope', '-q', '-p', 'MemoryMax=4G', '-p', 'MemorySwapMax=0', 'nice', 'timeout', '120']
L, D, B = 'tokens/theme/light.tokens.json', 'tokens/theme/dark.tokens.json', 'tokens/context/brand.tokens.json'
W, C, G, P = 'docs/web.md', 'CHANGELOG.md', 'cmd/generate/main.go', 'tokens/contrast.json'
T = 'tokens/tokens_test.go'
def at(path, *keys):
    def change(s):
        d = json.loads(s); inner = d
        for k in keys[:-2]: inner = inner[k]
        if keys[-1] is None: del inner[keys[-2]]
        else: inner[keys[-2]] = keys[-1](inner[keys[-2]]) if callable(keys[-1]) else keys[-1]
        return json.dumps(d, indent=2, ensure_ascii=False) + '\n'
    return (path, change)
def text(path, a, b):
    def change(s):
        assert s.count(a) == 1, (path, s.count(a), a)
        return s.replace(a, b)
    return (path, change)
V = ('color', 'surface', 'veil')
F = []
def add(name, *changes, browser=False): F.append((name, changes, browser))
for look, f, a in (('light', L, .79), ('dark', D, .6), ('Brand', B, .55)):
    add(f'{look}: the alpha a hundredth weaker', at(f, *V, '$value', 'alpha', round(a - .01, 2)))
    add(f'{look}: the alpha a hundredth stronger', at(f, *V, '$value', 'alpha', round(a + .01, 2)))
    add(f'{look}: no alpha', at(f, *V, '$value', 'alpha', None))
    add(f'{look}: no veil', at(f, *V, None))
    for i, step in enumerate((.0001, .0001, .01)):
        add(f'{look}: component {i} by its last digit', at(f, *V, '$value', 'components', lambda c, i=i, step=step: [round(x + step, 5) if k == i else x for k, x in enumerate(c)]))
add('light: another description than dark', at(L, *V, '$description', 'Over the page behind a menu, in the colour of the page.'))
add('light: the page alone', at(L, 'color', 'surface', 'page', '$value', '{primitive.neutral.93}'))
add('light: the page and its signed row', at(L, 'color', 'surface', 'page', '$value', '{primitive.neutral.93}'), text(T, '"color.surface.page":               {light: "neutral.96"', '"color.surface.page":               {light: "neutral.93"'))
add('light: 0.78 and its signed row', at(L, *V, '$value', 'alpha', .78), text(T, 'alpha := 0.79', 'alpha := 0.78'))
add('dark: 0.59 and its signed row', at(D, *V, '$value', 'alpha', .59), text(T, 'alpha = 0.6\n', 'alpha = 0.59\n'))
add('the page on the limit: another number', text('docs/colour.md', 'have Lc 30 at the most', 'have Lc 35 at the most'))
add('the page on the limit: no sentence', text('docs/colour.md', 'Behind a dialog the words have Lc 30 at the most, on purpose, those in `color.text.primary` too: nothing', 'On purpose, nothing'))
add('Brand: 0.52 and its signed row', at(B, *V, '$value', 'alpha', .52), text(T, 'alpha = 0.55', 'alpha = 0.52'))
add('another role by hand', at(L, 'color', 'surface', 'raised', '$value', {'colorSpace': 'oklch', 'components': [.99, .0046, 314.65]}))
add('another role with an alpha', at(L, 'color', 'text', 'primary', '$value', {'colorSpace': 'oklch', 'components': [.2, .01, 280], 'alpha': .9}))
def pair(**more):
    return at(P, 'rules', lambda rules: rules + [dict({'use': 'nontext', 'why': 'A trial.'}, **more)])
add('a pair on the veil', pair(token='color.text.primary', on=['color.surface.veil']))
add('a pair of the veil', pair(token='color.surface.veil', on=['color.surface.page']))
rule = '\ndialog:modal::backdrop {\n  background-color: var(--color-surface-veil);\n}\n'
paper = '\n@media print {\n  dialog:modal::backdrop {\n    background-color: transparent;\n  }\n}\n'
for name, new in {
    'no rule': '', 'the page in its place': rule.replace('veil', 'page'), 'every backdrop': rule.replace('dialog:modal::', '::'),
    'every dialog': rule.replace(':modal', ''), 'an open dialog': rule.replace(':modal', '[open]'), 'the dialog itself': rule.replace('::backdrop', ''),
    'another property': rule.replace('background-color', 'color'), 'an opacity more': rule.replace(';\n}', ';\n  opacity: 0.5;\n}'),
    'on the screen alone': '\n@media screen {' + rule + '}\n', 'a role that is not there': rule.replace('veil', 'veils'),
    'black by hand': rule.replace('var(--color-surface-veil)', 'rgb(0 0 0 / 0.55)'), 'important': rule.replace(');', ') !important;')}.items():
    add('the rule: ' + name, text(W, rule, new), browser=True)
for name, new in {
    'no rule': '', 'on the screen too': '\ndialog:modal::backdrop {\n  background-color: transparent;\n}\n', 'in forced colours alone': paper.replace('print', 'print and (forced-colors: active)'),
    'another colour': paper.replace('transparent', 'Canvas'), 'every dialog': paper.replace(':modal', ''), 'in a layer': '\n@layer armorer.paper {' + paper + '}\n'}.items():
    add('the rule on paper: ' + name, text(W, paper, new), browser=True)
add('changelog: no veil', text(C, ', `color.surface.veil`;', ';'))
add('changelog: another name', text(C, '`color.surface.veil`;', '`color.surface.scrim`;'))
add('list: no clause on alpha', text(G, ' A colour with an alpha lets what is behind it\nthrough: the alpha is how much of that it covers, over 0 and under 1.', ''))

X = 'tokens/browser_test.go'
def tests(name, *changes, browser=False): F.append((name, changes, 'tests' if not browser else 'tests-browser'))
tests('the exception in the test of the pairs', text('tokens/contrast_test.go', ' && !isVeil {\n\t\t\t\tt.Errorf("%s in %+v has no pair"', ' {\n\t\t\t\t_ = isVeil\n\t\t\t\tt.Errorf("%s in %+v has no pair"'))
tests('the exception in the test of the colours by hand', text('tokens/chromatic_test.go', '"primitive.brand.") && !isVeil {', '"primitive.brand.") {\n\t\t\t_ = isVeil'))
tests('no selector of the dialog in the closed list', text('tokens/sheet_test.go', ', dialog:modal::backdrop, dialog:modal::backdrop"', '"'))
tests('the names of the properties without the veil', text('tokens/sheet_test.go', 'paths := signedRolePaths()', 'paths := slices.Collect(maps.Keys(signedRoles()))'))
tests('the views without the veil', text('tokens/views_test.go', '\tresolved["color.surface.veil"] = veil\n', ''))
tests('the views with no alpha', text('tokens/views_test.go', '\tveil["alpha"] = shown.signedVeil().Alpha\n', ''))
tests('the list read with no alpha', text('docs/docs_test.go', 'color.Alpha != 1', 'color.Alpha > 1'))
CT = 'tokens/contrast_test.go'
tests('a plain rounding', text(CT, 'contrast.Lc(seen(pair.Token, math.Floor), seen(pair.Ground, math.Ceil))', 'contrast.Lc(seen(pair.Token, math.Round), seen(pair.Ground, math.Round))'), text(CT, 'contrast.Lc(seen(pair.Token, math.Ceil), seen(pair.Ground, math.Floor))', 'contrast.Lc(seen(pair.Token, math.Round), seen(pair.Ground, math.Round))'))
tests('the first rounding alone', text(CT, '\t\t\tmath.Abs(contrast.Lc(seen(pair.Token, math.Ceil), seen(pair.Ground, math.Floor))),\n', ''))
tests('the second rounding alone', text(CT, '\t\t\tmath.Abs(contrast.Lc(seen(pair.Token, math.Floor), seen(pair.Ground, math.Ceil))),\n', ''))
tests('the least for the most in the measure', text(CT, '\t\tmost = max(\n', '\t\tmost = min(\n'))
tests('a page holds itself alone', text(CT, 'if shown.context == "brand" {\n\t\treturn []view{shown}', 'if shown.context != "" {\n\t\treturn []view{shown}'))
tests('a page of Brand holds sections', text(CT, 'if shown.context == "brand" {\n\t\treturn []view{shown}', 'if shown.context == "" {\n\t\treturn []view{shown}'))
tests('a page holds no section of another theme', text(CT, 'return part.medium != shown.medium ||', 'return part.theme != shown.theme || part.medium != shown.medium ||'))
tests('a page holds no section of another context', text(CT, 'return part.medium != shown.medium ||', 'return part.context != shown.context || part.medium != shown.medium ||'))
tests('the weaker veil, light: the signed one', text(CT, '{"light", 0.78, 6}', '{"light", 0.79, 6}'))
tests('the weaker veil, dark: the signed one', text(CT, '{"dark", 0.59, 2}', '{"dark", 0.6, 2}'))
tests('a limit of 29', text('tokens/contrast_test.go', 'return lc <= 30', 'return lc <= 29'))
tests('a limit of 31', text('tokens/contrast_test.go', 'return lc <= 30', 'return lc <= 31'))
tests('a limit that leaves 30 out', text('tokens/contrast_test.go', 'return lc <= 30', 'return lc < 30'))
tests('computed with no alpha', text(X, 'if color.Alpha == 1 {', 'if color.Alpha <= 1 {'), browser=True)
tests('the page of the test with no question', text('tokens/testdata/browser/page.html', '      <dialog>A question</dialog>\n', ''), browser=True)
tests('the question never opened', text('tokens/testdata/browser/page.js', '  question.showModal();\n', ''), text('tokens/testdata/browser/page.js', '  question.close();\n', ''), browser=True)
tests('the question left open', text('tokens/testdata/browser/page.js', '  question.close();\n', ''), browser=True)
tests('the part of the dialog left out of the list', text(X, '\t\t"dialog:modal::backdrop background-color":  "--color-surface-veil",\n', ''), browser=True)
add('the page of colour: the veil is another role', text('docs/colour.md', '`color.surface.veil` does it', '`color.surface.highlight` does it'))
add('the page: show() for showModal()', text(W, '`<dialog>` that `showModal()` opens', '`<dialog>` that `show()` opens'))
add('Brand: another description', at(B, *V, '$description', 'Over the page behind a menu, in the colour of the page.'))
add('the two rules in the other order', text(W, rule + paper, paper + rule), browser=True)
def run(folder, items):
    root = f'{folder}/armorer'; out = []
    def go(*args): return subprocess.run(CAP + list(args), cwd=root, env=ENV, capture_output=True, text=True)
    for name, changes, kind in items:
        browser = kind is True or kind == 'tests-browser'
        kept = {}
        for path, change in changes:
            s = open(f'{root}/{path}').read(); kept.setdefault(path, s); open(f'{root}/{path}', 'w').write(change(s))
        gone = ''
        if any('tokens.json' in p for p in kept):
            made = go('scripts/generate'); gone = made.stdout + made.stderr if made.returncode else ''
        if gone: verdict = 'held by task generate: ' + gone.strip().splitlines()[-1][:170]
        else:
            near = 'TestTokensAre|TestViewsHold|TestSheetHolds|TestEveryWord|TestEveryRole|TestOnlyThe|TestChangelogNames|TestTheRules|TestBrandWrites|TestTheList|TestRunLists|TestSchemas'
            for args in (['-run', near + ('|TestBrowserGives|TestBrowserKeepsTheRules' if browser else '')], [] if browser else ['-skip', 'TestBrowser|TestAClaim|TestClaim']):
                t = go('go', 'test', '-count=1', '-timeout', '100s', *args, './cmd/generate/', './docs/', './tokens/')
                if t.returncode: break
            fails = sorted({l.split()[2].split('/')[0] for l in t.stdout.splitlines() if '--- FAIL' in l})
            verdict = ('held by ' + ', '.join(fails) if fails else 'held, no test named: ' + (t.stdout + t.stderr)[-200:]) if t.returncode else 'PASSES'
        out.append(f'{name} | {verdict}'); print(out[-1], flush=True)
        for path, s in kept.items(): open(f'{root}/{path}', 'w').write(s)
        if any('tokens.json' in p for p in kept): go('scripts/generate')
    return out
want = sys.argv[1]
chosen = [f for f in F if f[2] == {'plain': False, 'browser': True}.get(want, want)]
if want == 'list': [print(f[0]) for f in F]; sys.exit()
if len(sys.argv) > 3: chosen = chosen[int(sys.argv[3])::2]
first = [('unchanged', (), 'browser' in want)]
run(sys.argv[2], first + chosen)
