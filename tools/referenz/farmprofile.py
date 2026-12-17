"""Referenzskript (nicht zum direkten Ausführen).
Es zeigt, wie yatta-JSON in die Planer-Dateien übersetzt wurde (farmprofile).
Pfade (/mnt/project-files/planer-neu/…, /tmp/yd, /tmp/mat) und die Zwischenspeicher mit heruntergeladenen
yatta-Antworten an die eigene Umgebung anpassen. Vorher die Antworten von gi.yatta.moe als JSON ablegen.
Nur Daten lesen, keinen fremden Code ausführen.
"""
import json,glob,re,subprocess,os
P='/mnt/project-files/planer-neu/daten/'
M=json.load(open(P+'materialien.json'));C=json.load(open(P+'charaktere.json'));Wd=json.load(open(P+'waffen.json'))
c=C['chars'];w=Wd.get('weapons',Wd)
id2k={str(v[2]):k for k,v in M['mats'].items() if isinstance(v,list) and len(v)>2}
weekly={k for ch in M['weekly'] for k in ch}
def md(i):
    f='/tmp/mat/%s.json'%i
    if not os.path.exists(f):subprocess.run(['curl','-s','-f','-m','30','-o',f,'https://gi.yatta.moe/api/v2/de/material/'+i])
    return json.load(open(f))['data']
def gk(route):return re.sub(r'[^A-Za-z0-9]','',route.title() if route.islower() else ''.join(x[:1].upper()+x[1:] for x in re.split(r"[\s\-]+",route.replace("'",'').replace('’',''))))
added=[]
def key(i):
    i=str(i)
    if i in id2k:return id2k[i]
    d=md(i);k=gk(d['route']);M['mats'][k]=[d['name'],int(d['rank']),int(i)];id2k[i]=k;added.append(k);return k
def info(i):return md(str(i))
def chain(ids):return [key(x) for x in sorted(ids,key=int)]
def ensure_chain(ch):
    if ch not in M['chains']:M['chains'].append(ch)
stats={'c':0,'w':0,'cmp':[]}
for f in glob.glob('/tmp/yd/av/*.json'):
    d=json.load(open(f))['data'];route=d['route']
    k=gk(route)
    if k not in c:
        alt={'Amber':'Amber','Kamisato Ayaka':'KamisatoAyaka'}
        cand=[x for x in c if x.lower()==re.sub(r'[^a-z]','',route.lower())]
        if not cand:continue
        k=cand[0]
    if k.startswith('Traveler'):continue
    ids=list((d.get('ascension') or {}).keys())
    if not ids:continue
    pr={};gem=[];com=[];book=[]
    for i in ids:
        x=info(i);t=x['type'];r=int(x['rank'])
        if t.startswith('Regionale Besonderheit'):pr['spec']=key(i)
        elif t=='Material für den Figurenaufstieg':gem.append(i)
        elif t=='Material zur Verbesserung von Figuren und Waffen':com.append(i)
        elif t=='Material für Figurentalente':
            if r<5:book.append(i)
        elif t=='Material zur Verbesserung von Figuren':
            kk=key(i)
            if kk in weekly or r==5:pr['weekly']=kk
            else:pr['boss']=kk
    if gem:pr['gem']=chain(gem);ensure_chain(pr['gem'])
    if com:pr['com']=chain(com);ensure_chain(pr['com'])
    if book:pr['book']=chain(book);ensure_chain(pr['book'])
    if len(pr)<6:print('unvollst',k,pr.keys())
    old=c[k].get('prof')
    if old and old!=pr:stats['cmp'].append((k,old,pr))
    c[k]['prof']=pr;stats['c']+=1
for f in glob.glob('/tmp/yd/wp/*.json'):
    d=json.load(open(f))['data'];k=gk(d['route'])
    if k not in w:
        cand=[x for x in w if x.lower()==re.sub(r'[^a-z0-9]','',d['route'].lower())]
        if not cand:continue
        k=cand[0]
    ids=list((d.get('ascension') or {}).keys())
    if not ids:continue
    dom=[];mon=[]
    for i in ids:
        x=info(i);t=x['type']
        if t=='Material zum Aufstieg von Waffen':dom.append(i)
        elif t=='Material zur Verbesserung von Figuren und Waffen':mon.append(i)
    mons={};
    for i in mon:
        x=info(i);mons.setdefault(i,int(x['rank']))
    # split two chains: group consecutive ids
    s=sorted(mon,key=int);groups=[];
    for i in s:
        if groups and int(i)-int(groups[-1][-1])==1:groups[-1].append(i)
        else:groups.append([i])
    groups2=[]
    for g in groups:
        if len(g)==6:groups2+= [g[:3],g[3:]]
        else:groups2.append(g)
    groups=groups2
    if not dom or len(groups)<2:print('waffe unvollst',k,len(dom),groups);continue
    g1,g2=groups[0],groups[1]
    elite,com=(g1,g2) if min(mons[x] for x in g1)>min(mons[x] for x in g2) else (g2,g1)
    pr={'dom':chain(dom),'elite':chain(elite),'com':chain(com)}
    for ch in pr.values():ensure_chain(ch)
    old=w[k].get('prof')
    if old and old!=pr:stats['cmp'].append((k,old,pr))
    w[k]['prof']=pr;stats['w']+=1
json.dump(M,open(P+'materialien.json','w'),ensure_ascii=False,indent=1)
json.dump(C,open(P+'charaktere.json','w'),ensure_ascii=False,indent=1)
json.dump(Wd,open(P+'waffen.json','w'),ensure_ascii=False,indent=1)
print(stats['c'],stats['w'],'added',len(added),added[:15])
for x in stats['cmp'][:6]:print('DIFF',x)
print('ohne prof chars',[k for k,v in c.items() if not v.get('prof')])
print('ohne prof waffen',len([k for k,v in w.items() if not v.get('prof')]),[k for k,v in w.items() if not v.get('prof')][:20])
