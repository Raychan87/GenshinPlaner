"""Referenzskript (nicht zum direkten Ausführen).
Es zeigt, wie yatta-JSON in die Planer-Dateien übersetzt wurde (herkunft).
Pfade (/mnt/project-files/planer-neu/…, /tmp/yd, /tmp/mat) und die Zwischenspeicher mit heruntergeladenen
yatta-Antworten an die eigene Umgebung anpassen. Vorher die Antworten von gi.yatta.moe als JSON ablegen.
Nur Daten lesen, keinen fremden Code ausführen.
"""
import json,re,os
P='/mnt/project-files/planer-neu/daten/materialien.json'
M=json.load(open(P))
weekly={k for ch in M['weekly'] for k in ch}
TAG={'monday':'Mo','tuesday':'Di','wednesday':'Mi','thursday':'Do','friday':'Fr','saturday':'Sa','sunday':'So'}
def clean(t):
    t=t.replace(' ',' ');t=re.sub(r'^Belohnung für (die|das) Herausforderung(en)?( für| von| des| der)?\s*','',t);return re.sub(r'\s*ab Stufe \d+$','',t)
out={}
for k,v in M['mats'].items():
    f='/tmp/mat/%s.json'%v[2]
    if not os.path.exists(f):continue
    d=json.load(open(f))['data'];t=d['type'].replace(' ',' ')
    src=[s for s in (d.get('source') or []) if 'Platzhalter' not in s['name']]
    drop=[x['name'] for x in ((d.get('additions') or {}).get('droppedBy') or [])]
    dom=[s for s in src if s.get('type')=='domain'];e=None
    if t.startswith('Regionale'):
        reg=re.sub(r'^Regionale\W+Besonderheit\w*\W+aus\W+','',t)
        loc=[re.sub(r'\s+zu finden$','',s['name'].replace('Empfohlen: ','')) for s in src if s['name']!='Zum Sammeln' and 'Kanne' not in s['name']]
        e={'art':'Sammelitem','text':reg+(' – '+loc[0] if loc else '')}
    elif dom:
        s=dom[0];n=s['name'].split(':',1)[-1].strip();days='/'.join(TAG[x] for x in s.get('days',[]) if x!='sunday')
        e={'art':'Domäne','text':n+(' ('+days+', So)' if days else '')}
    elif k in weekly or t=='Verbrauchsgegenstand' or (t=='Material zur Verbesserung von Figuren' and int(d['rank'])==5):
        e={'art':'Gebietssäuberung','text':', '.join(drop[:2]) if (drop and k!='DreamSolvent') else 'alle Wochenbosse'}
    elif t=='Material für den Figurenaufstieg':
        e={'art':'Bossmonster','text':(', '.join(drop[:4])+(' …' if len(drop)>4 else '')) if drop else 'Bossmonster / Umwandeln'}
    elif t=='Material zur Verbesserung von Figuren':
        b=[s['name'] for s in src if s['name'].startswith('Belohnung für die Herausforderung')]
        e={'art':'Bossmonster','text':clean(b[0]) if b else ', '.join(drop[:2])}
    elif t=='Material zur Verbesserung von Figuren und Waffen':
        b=[s['name'] for s in src if s['name'].startswith('Beute von')]
        e={'art':'Monster','text':re.sub(r'\s*ab Stufe \d+$','',re.sub(r'^Beute von ','',b[0])) if b else ', '.join(drop[:3])}
    elif t=='Material zum Aufstieg von Waffen':
        e={'art':'Domäne','text':'Waffen-Domäne'}
    elif src:e={'art':'Sonstiges','text':src[0]['name']}
    if e:out[k]=e
M['herkunft']=out
json.dump(M,open(P,'w'),ensure_ascii=False,indent=1)
from collections import Counter
print(len(out),Counter(e['art'] for e in out.values()))
for k in ['SmallLampGrass','TeachingsOfBallad','LightningPrism','BorealWolfsNostalgia','FirmArrowhead','SpiritLocketOfBoreas','HerosWit']:print(k,out.get(k))
