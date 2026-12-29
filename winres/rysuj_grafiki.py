"""Rysuje od zera pixel art launchera: wyglad/zaswiaty.png (215x67, w oknie 4x) i winres/ikona.png. Użycie: python3 rysuj_grafiki.py <launcher>"""
import random, sys, math
from PIL import Image, ImageDraw
D=sys.argv[1]; random.seed(11); W,H=215,67
h=lambda s:tuple(int(s[i:i+2],16) for i in (1,3,5))
NIEBO=[h(c) for c in('#1d0a26','#2c0a3b','#3e1550','#5a2380','#7a3f9e','#9b5cb8','#c1679a','#e8885a')]
NOC,FIOL,MIASTO,DALEKO=h('#16061f'),h('#35114a'),h('#2a0d3c'),h('#4f2a7e')
MIETA,CYJAN,POM,ROZ,KSI=h('#83e6bd'),h('#98f0f0'),h('#f08038'),h('#f050c8'),h('#ead8f0')
B=[[0,8,2,10],[12,4,14,6],[3,11,1,9],[15,7,13,5]]
im=Image.new('RGB',(W,H)); P=im.load(); d=ImageDraw.Draw(im)
# niebo: przejście kolorów szachownicą, jak w grach na 16 kolorów
for y in range(H):
    for x in range(W):
        t=max(0,(y-6)/50)*(len(NIEBO)-1); t=min(t,len(NIEBO)-1.001); i=int(t)
        P[x,y]=NIEBO[i+(t-i>(B[y%4][x%4]+.5)/16)]
for _ in range(46):
    x,y=random.randrange(W),random.randrange(26); P[x,y]=random.choice((KSI,CYJAN,h('#aa7bd0')))
# księżyc z kraterami i poświatą
cx,cy,r=174,33,13
for y in range(H):
    for x in range(W):
        q=math.hypot(x-cx,y-cy)
        if q<=r: P[x,y]=KSI if q<r-1.2 and (x-cx)+(y-cy)<8 else h('#c9a6dc')
        elif q<r+6 and (x+y)%2==0 and B[y%4][x%4]<16-(q-r)*2.4: P[x,y]=h('#7a3f9e')
for a,b,c in((169,28,3),(179,36,2),(172,40,1),(181,26,1)): d.ellipse((a-c,b-c,a+c,b+c),fill=h('#c9a6dc'))
# dalekie miasto: krzywe wieże
def wieza(x,w,wy,kol,okna,skos=0,czub=0):
    g=H-9
    d.polygon([(x,g),(x+skos,g-wy),(x+skos+w-1,g-wy),(x+w-1,g)],fill=kol)
    if czub: m=x+skos+w//2; d.polygon([(x+skos-1,g-wy),(m,g-wy-czub),(x+skos+w,g-wy)],fill=kol); d.line((m,g-wy-czub-3,m,g-wy),fill=kol)
    if okna:
        for yy in range(g-wy+3,g-2,4):
            s=round(skos*(g-yy)/wy)
            for xx in range(x+s+2,x+s+w-2,3):
                if random.random()<.6: d.rectangle((xx,yy,xx,yy+1),fill=random.choice(okna))
for x in range(56,212,9): wieza(x,random.randint(6,10),random.randint(9,21),DALEKO,None,random.randint(-2,2),random.choice((0,0,4,6)))
for x,w,wy,s,c in((62,12,19,2,5),(77,9,28,-2,7),(89,14,15,0,0),(105,11,33,3,0),(119,13,21,-2,6),(134,9,14,1,4),(147,12,24,-3,0),(161,10,16,2,5),(192,12,20,-2,6)):
    wieza(x,w,wy,MIASTO,(MIETA,MIETA,CYJAN,ROZ,POM),s,c)
# pomarańczowe krzaki
for x in list(range(50,215,5)):
    r=random.randint(2,4); y=H-8-random.randint(0,1); d.ellipse((x-r,y-r,x+r,y+r),fill=h('#a83a4a')); d.ellipse((x-r,y-r,x+r-2,y+r-2),fill=h('#d85a40')); P[x-1,y-r+1]=h('#ffb060')
# ziemia i bruk
d.rectangle((0,H-7,W,H),fill=NOC)
for y in range(H-6,H,2):
    for x in range((y//2%2)*3,W,6): d.line((x,y,x+3,y),fill=h('#3a1847') if random.random()<.7 else h('#562470'))
# drzewa: krzywe konary
def galaz(x,y,k,dl,g):
    if dl<3 or g<1: return
    for i in range(int(dl)):
        x+=math.cos(k); y-=math.sin(k); k+=random.uniform(-.13,.13); s=max(1,g*(1-i/dl*.35))
        d.rectangle((x-s/2,y-s/2,x+s/2-.5,y+s/2-.5),fill=NOC)
    for z in((-.75,.6) if g>1.6 else (random.choice((-.7,.7)),)): galaz(x,y,k+z+random.uniform(-.25,.25),dl*.66,g*.62)
random.seed(5); galaz(207,H-5,1.75,22,6); random.seed(8); galaz(4,H-5,1.35,15,5)
# latarnia
d.line((148,H-7,148,H-25),fill=NOC,width=1); d.rectangle((146,H-29,150,H-25),fill=NOC); d.rectangle((147,H-28,149,H-26),fill=h('#f0ff70')); d.line((146,H-7,150,H-7),fill=NOC)
# duchy
DUCH=("...#####...","..#######..","...#####...","..ooooooo..",".oo.oo.ooo.",".oo.oo.oooo",".oooooooooo",".oooo..oooo","ooooooooooo","ooooooooooo",".oooooooooo",".oooooooooo","..oooo.ooo.","...oo...oo.")
def duch(x,y,kol,cien,kap,lustro=False):
    for j,w in enumerate(DUCH):
        if lustro: w=w[::-1]
        for i,c in enumerate(w):
            if c=='.' and j in(4,5,7) and 0<i<10 and w[i-1]!='.' : P[x+i,y+j]=NOC
            if c=='.' and j in(4,5,7) and 2<i<8: P[x+i,y+j]=NOC
            if c=='#': P[x+i,y+j]=kap
            if c=='o': P[x+i,y+j]=cien if (i>8 if not lustro else i<2) or j>11 else kol
duch(118,H-23,CYJAN,h('#58b0c8'),h('#b02858')); duch(158,H-21,h('#b8f8d0'),h('#60b890'),POM,True)
im.save(D+'/wyglad/zaswiaty.png')
# ikona: duch z dymkiem PL
I=Image.new('RGB',(32,32),NOC); q=ImageDraw.Draw(I)
for y in range(1,31):
    for x in range(1,31):
        t=y/31*6.9; i=int(t); I.putpixel((x,y),NIEBO[min(7,i+(t-i>(B[y%4][x%4]+.5)/16))])
q.rectangle((9,2,29,14),fill=NOC); q.rectangle((10,3,28,13),fill=KSI); q.polygon([(12,14),(17,14),(11,18)],fill=KSI)
for ox,rows in((13,("1110","1001","1001","1110","1000","1000","1000")),(20,("1000","1000","1000","1000","1000","1000","1111"))):
    for r,row in enumerate(rows):
        for c,v in enumerate(row):
            if v=='1': q.rectangle((ox+c+(c>0)*0,5+r,ox+c,5+r),fill=h('#a01880'))
im2=im; W0=P; P=I.load(); duch(3,16,CYJAN,h('#58b0c8'),h('#b02858'))
I.resize((256,256),0).save(D+'/winres/ikona.png')
