# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
import re,os,sys
J=os.environ['CLAUDE_JOB_DIR']+'/tmp/site/'
long_='''<h1 class="type-title">Reading the image of a virtual machine after random writes is slower with monados than with ext4</h1>
<p>Each value is the median of the runs that the study kept. A server reads its image in one pass, with the cache of the host emptied before each run, so that the disk and not the memory answers. The whole study, with each run, is in the repository.</p>
<div class="result type-proof"><div class="value"><div class="type-claim-2">+1,234 MiB/s</div></div><div>from a server with two simulated NVMe, for the fast data. Median of 5&nbsp;runs, on the same machine.</div></div>
<div class="result type-proof"><div class="value"><div class="type-claim-3">+1,234&nbsp;MiB/s</div></div><div>from a server with two simulated NVMe, for the fast data. Median of 5&nbsp;runs, on the same machine. The cache of the host is emptied before each run.</div></div>
<div class="result type-proof"><div class="value"><div class="type-claim-4">−7.66&nbsp;s</div></div><div>less wait for the passphrase at boot, in a virtual machine with UEFI. Median of 3&nbsp;boots with monados and 3 with the NixOS default. In both, GRUB is not started: its menu would wait 2&nbsp;seconds more, and no one would type anything.</div></div>
<h2 class="type-heading">Each disk, in one pass</h2>
<table class="wide">
<tr><th class="type-label">Data</th><th class="type-label figures">monados</th><th class="type-label figures">ext4</th><th class="type-label figures">Difference</th><th class="type-label figures">Lowest</th><th class="type-label figures">Highest</th></tr>
<tr><th class="type-label" scope="row">Large file, read</th><td class="type-data">1,204&nbsp;MiB/s</td><td class="type-data">1,310&nbsp;MiB/s</td><td class="type-data">−106&nbsp;MiB/s</td><td class="type-data">1,190</td><td class="type-data">1,226</td></tr>
<tr><th class="type-label" scope="row">Programs, first read</th><td class="type-data">988&nbsp;MiB/s</td><td class="type-data">702&nbsp;MiB/s</td><td class="type-data">+286&nbsp;MiB/s</td><td class="type-data">975</td><td class="type-data">1,003</td></tr>
<tr><th class="type-label" scope="row">Game, written</th><td class="type-data">640&nbsp;MiB/s</td><td class="type-data">655&nbsp;MiB/s</td><td class="type-data">−15&nbsp;MiB/s</td><td class="type-data">631</td><td class="type-data">652</td></tr>
</table>
<pre><code class="type-code">task bench:disks -- --study disks-server --runs 5</code></pre>
'''
names='''<main class="names-page">
<h1 class="type-title">Disk of the server</h1>
<dl>
<div><dt class="type-label">File system</dt><dd>Btrfs, with a checksum on each block of data</dd></div>
<div><dt class="type-label">Encryption of the whole disk</dt><dd>LUKS2, opened at boot by the passphrase alone</dd></div>
<div><dt class="type-label">Copies of the fast data</dt><dd>Two, one on each NVMe. When one fails the server keeps running, and says so at each login until the disk is changed.</dd></div>
<div><dt class="type-label">Last check</dt><dd>2026-12-28, no error</dd></div>
</dl></main>'''
prose='''<h1 class="type-title">How a study is run</h1>
<p>Each value is the median of the runs that the study kept. A server reads its image in one pass, with the cache of the host emptied before each run, so that the disk and not the memory answers. The whole study, with each run, is in the repository.</p>
<p>A run is kept when the machine did nothing else. When two runs differ by more than the rule of the study allows, all of them are thrown away and the study starts again, with the reason written beside it.</p>'''
def sections(p):
    r=re.search(r'(<div class="result.*?)<table>',p,re.S).group(1); h=re.search(r'<h1.*?</h1>',p,re.S).group(0)
    one=lambda c:f'<section data-context="{c}">{h.replace("h1","h2")}{r}</section>'
    return h+r+one('product')+one('brand')
for v in ('before','after'):
    p=open(J+v+'/page.html').read(); head,rest=p.split('<body class="type-body">'); end='</body>\n</html>'
    def w(n,b,css=''):
        open(J+v+'/'+n+'.html','w').write(head.replace('</head>','<style>'+css+'</style></head>')+'<body class="type-body">'+b+end)
    col='var(--claims)' if v=='after' else 'var(--page-names)'
    line=f'h2, body > p {{ margin-inline-start: calc({col} + var(--space-within)); }} body > p {{ max-width: var(--page-measure); margin-block-start: var(--space-next); }} h2 {{ margin-block-start: var(--space-part); }} @media screen and (width < 56rem) {{ h2, body > p {{ margin-inline-start: 0 }} }}'
    w('long',long_,line)
    w('long-table',long_,line+' table.wide { margin-inline-start: 0; }')
    w('names',names,'h1,dl{margin-inline-start:0} dl{margin-block:var(--space-group);display:grid;gap:var(--space-next)} dl>div{display:grid;grid-template-columns:var(--page-names) minmax(0,var(--page-measure));gap:var(--space-within)} dt{text-align:end} dd{margin:0} h1{margin-inline-start:calc(var(--page-names) + var(--space-within))} @media screen and (width < 56rem){dl>div{grid-template-columns:minmax(0,1fr)} dt{text-align:start} h1{margin-inline-start:0}}')
    w('prose',prose,'h1{margin-inline-start:0!important} p{max-width:var(--page-measure);margin-block-start:var(--space-next)}')
    w('sections',sections(p),f'h2{{margin-inline-start:calc({col} + var(--space-within))}} section{{padding-block:var(--space-group)}} @media screen and (width < 56rem){{h2{{margin-inline-start:0}}}}')
