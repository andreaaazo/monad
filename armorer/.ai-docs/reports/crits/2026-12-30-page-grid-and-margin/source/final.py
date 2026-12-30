# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
import os,re,shutil,subprocess
J=os.environ['CLAUDE_JOB_DIR']+'/tmp/'; R=os.getcwd()+'/'
D=J+'site/final/'; shutil.rmtree(D,ignore_errors=True); os.makedirs(D+'tokens/generated')
shutil.copytree(J+'site/after/fonts',D+'fonts'); shutil.copy(R+'tokens/generated/armorer.css',D+'tokens/generated/')
web=open(R+'docs/web.md').read()
page=re.search(r'```html\n(<!doctype html>.*?)```',web,re.S).group(1)
css=re.search(r'```css\n(\s*\.wide-table .*?)```',web,re.S).group(1)
open(D+'page.html','w').write(page)
old=open(J+'site/after/page.html').read()
# the four probe pages carry over their own body and extra styles on the page of the fixed docs
def carry(name):
    p=open(J+'site/after/'+name+'.html').read()
    base_old=re.search(r'<style>\s*@layer reset \{.*?</style>',old,re.S).group(0); base_new=re.search(r'<style>\s*@layer reset \{.*?</style>',page,re.S).group(0)
    assert p.count(base_old)==1,name; return p.replace(base_old,base_new)
for n in ['long','names','prose','sections','long-table']:
    open(D+n+'.html','w').write(carry(n))
p=carry('long').replace('<table class="wide">','<table>'); i=p.rindex('<h2',0,p.index('<table')); e=p.index('</table>')+8
open(D+'wide.html','w').write((p[:i]+'<div class="wide-table"><div>'+p[i:e]+'</div></div>'+p[e:]).replace('</head>','<style>'+css+'</style></head>'))
open(D+'named.html','w').write(carry('named-fixed'))
print(css)
