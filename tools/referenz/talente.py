"""Referenzskript (nicht zum direkten Ausführen).
Es zeigt, wie yatta-JSON in die Planer-Dateien übersetzt wurde (talente).
Pfade (/mnt/project-files/planer-neu/…, /tmp/yd, /tmp/mat) und die Zwischenspeicher mit heruntergeladenen
yatta-Antworten an die eigene Umgebung anpassen. Vorher die Antworten von gi.yatta.moe als JSON ablegen.
Nur Daten lesen, keinen fremden Code ausführen.
"""
import json,glob,re,os
P='/mnt/project-files/planer-neu/daten/'
c=json.load(open(P+'charaktere.json'))['chars']
def gk(route):return re.sub(r'[^A-Za-z0-9]','',''.join(x[:1].upper()+x[1:] for x in re.split(r"[\s\-]+",route.replace("'",'').replace('’',''))))
def clean(t):
    t=(t or '').replace('{NON_BREAK_SPACE}','\u00a0');t=re.sub(r'\{LAYOUT_[A-Z]+#([^}]*)\}',r'\1',t);t=re.sub(r'\{M#([^}]*)\}\{F#([^}]*)\}',r'\1',t);t=re.sub(r'\{[MF]#([^}]*)\}',r'\1',t);t=re.sub(r'\{[A-Z_]+\}','',t);t=t.lstrip('#');t=t.replace('\\n','\n')
    t=re.sub(r'<color=[^>]+>(.*?)</color>',r'**\1**',t,flags=re.S);t=re.sub(r'\{LINK#[^}]*\}|\{/LINK\}','',t);t=re.sub(r'<[^>]+>','',t)
    return t.strip()
def fmt(tok,params):
    def one(m):
        n=int(m.group(1))-1;f=m.group(2);v=params[n] if n<len(params) else 0
        if f.endswith('P'):
            d=f[1:-1] if f.startswith('F') else '0';d=int(d or 0);s=('%.'+str(d)+'f')%(v*100);return s.replace('.',',')+' %'
        if f.startswith('F'):return ('%.'+f[1:]+'f')%v
        if f=='I':return str(int(round(v)))
        return str(v)
    return re.sub(r'\{param(\d+):([A-Z0-9]+)\}',one,tok)
n=0;tot=0
for f in glob.glob('/tmp/yd/av/*.json'):
    d=json.load(open(f))['data'];k=gk(d['route'])
    if k not in c:
        cand=[x for x in c if x.lower()==re.sub(r'[^a-z]','',d['route'].lower())]
        if not cand:continue
        k=cand[0]
    if k.startswith('Traveler'):continue
    T=d['talent'];out={'auto':None,'skill':None,'burst':None,'passiv':[],'kons':[]}
    combat=[v for kk,v in sorted(T.items(),key=lambda x:int(x[0])) if v.get('promote')]
    t0=[v for v in combat if v.get('type')==0];t1=[v for v in combat if v.get('type')==1]
    slots=[('auto',t0[0] if t0 else None),('skill',t0[1] if len(t0)>1 else None),('burst',t1[0] if t1 else None)]
    for name,v in slots:
        if not v:continue
        pr=v['promote'];lv=sorted(pr.keys(),key=int)
        labels=[x for x in pr[lv[0]]['description'] if x]
        rows=[]
        for i,lab in enumerate(labels):
            parts=lab.split('|',1)
            if len(parts)<2:continue
            vals=[fmt(pr[l]['description'][i].split('|',1)[1],pr[l]['params']) if i<len(pr[l]['description']) and '|' in pr[l]['description'][i] else '' for l in lv]
            rows.append([clean(parts[0]),[clean(x) for x in vals]])
        out[name]={'name':v['name'],'desc':clean(v.get('description')),'rows':rows}
    for kk,v in sorted(T.items(),key=lambda x:int(x[0])):
        if v.get('type')==2:out['passiv'].append({'name':clean(v['name']),'desc':clean(v.get('description'))})
    for kk,v in sorted((d.get('constellation') or {}).items(),key=lambda x:int(x[0])):
        out['kons'].append({'name':v['name'],'desc':clean(v.get('description'))})
    s=json.dumps(out,ensure_ascii=False,separators=(',',':'));open(P+'talente/'+k+'.json','w').write(s);n+=1;tot+=len(s)
print(n,tot//1024,'KB')
