"""Robi łatkę dla launchera. usage: paczka.py <wersja> <folder pobierz> [zdanie o nowościach] [--teksty plik.json]"""
import sys,os,json,zipfile,hashlib,difflib
B=os.environ.get('ROBOCZY','.').rstrip('/')+'/'  # folder z rozpakowaną grą (ex/), zmienionymi plikami (out/) i pl.json
a=sys.argv[1:];pl=B+'pl.json'
if '--teksty' in a:i=a.index('--teksty');pl=a[i+1];del a[i:i+2]
wersja,dokad=a[:2];zmiany=a[2] if len(a)>2 else ''
ed=[]
for p in ('logic/credits.js','ui/settings.js'):
    o=open(B+'ex/'+p).read().splitlines(1);n=open(B+'out/'+p).read().splitlines(1);cur=''.join(o)
    for op,i1,i2,j1,j2 in difflib.SequenceMatcher(None,o,n,autojunk=False).get_opcodes():
        if op=='equal':continue
        for k in range(1 if op=='insert' else 0,12):
            s=''.join(o[i1-k:i2]);t=''.join(o[i1-k:i1])+''.join(n[j1:j2])
            if s and cur.count(s)==1:break
        else:raise SystemExit('nie da się wskazać miejsca '+p)
        ed.append(dict(plik=p,stare=s,nowe=t));cur=cur.replace(s,t,1)
    assert cur==''.join(n),p
os.makedirs(dokad,exist_ok=True);z=zipfile.ZipFile(dokad+'/spolszczenie.zip','w',zipfile.ZIP_DEFLATED)
def w(n,b):
    i=zipfile.ZipInfo(n,(2026,12,29,0,0,0));i.compress_type=zipfile.ZIP_DEFLATED;z.writestr(i,b)
w('teksty.json',json.dumps(json.load(open(pl)),ensure_ascii=False,indent=0));w('edycje.json',json.dumps(ed,ensure_ascii=False,indent=0))
for d in('fonts','backgrounds','sprites'):
    for f in sorted(os.listdir(B+'out/'+d)):w('pliki/%s/%s'%(d,f),open(B+'out/%s/%s'%(d,f),'rb').read())
z.close();b=open(dokad+'/spolszczenie.zip','rb').read();j=dict(wersja=wersja,sha256=hashlib.sha256(b).hexdigest(),launcher='1.0')
if zmiany:j['zmiany']=zmiany
json.dump(j,open(dokad+'/wersja.json','w'),ensure_ascii=False);print(wersja,len(b),len(ed),'edycji')
