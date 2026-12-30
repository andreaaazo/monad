# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
import os,re
J=os.environ['CLAUDE_JOB_DIR']+'/tmp/site/'
row='''<section class="named"><h2 class="type-label">What was measured</h2><p>The time goes from the power on to the passphrase of the disk on the screen. The first disk image to start, the initrd, holds no driver for the graphics card.</p></section>
<section class="named"><h2 class="type-label">Where monados is slower</h2><p>By cable, the first name after a silence takes longer, and so does a clock that is one hour wrong.</p></section>
'''
def make(v,col,name):
    p=open(J+v+'/page.html').read()
    css=f'''.named {{ display: grid; grid-template-columns: {col} minmax(0, var(--page-measure)); gap: var(--space-within); margin-block: var(--space-group); }} .named > h2 {{ text-align: end; }} @media screen and (width < 56rem) {{ .named {{ grid-template-columns: minmax(0, var(--page-measure)); }} .named > h2 {{ text-align: start; }} }}'''
    p=p.replace('</head>','<style>'+css+'</style></head>').replace('    <table>',row+'    <table>')
    open(J+v+'/'+name+'.html','w').write(p)
make('before','var(--page-names)','named'); make('after','var(--page-names)','named'); make('after','var(--claims)','named-fixed')
