"""Render the synthetic README walk-through on macOS with Pillow."""
from PIL import Image, ImageDraw, ImageFont
from pathlib import Path

out = Path(__file__).resolve().parents[1] / 'assets/demo.gif'
ink, muted, teal, mint = '#142538', '#526477', '#007865', '#82f6d5'
frames = []
steps = [('Caps Lock + B','Open Safari with Raycast'),
         ('Caps Lock + Tab','Show clickable controls'),
         ('E','Focus the top right'),
         ('S','Click Copy link'),
         ('Caps Lock + S','Return to Slack with Raycast')]
def font(n,b=False):
    return ImageFont.truetype('/System/Library/Fonts/Supplemental/Arial'+(' Bold' if b else '')+'.ttf', n*2)

for step,(key,caption) in enumerate(steps):
    im = Image.new('RGB',(1920,1080),'#102238')
    d = ImageDraw.Draw(im)
    def box(x,y,w,h,r,fill,line=None):
        d.rounded_rectangle((x*2,y*2,(x+w)*2,(y+h)*2),r*2,fill,outline=line,width=2)
    def txt(x,y,s,n=18,color=ink,b=False,anchor='lm'):
        d.text((x*2,y*2),s,font=font(n,b),fill=color,anchor=anchor)
    def badge(x,y,s):
        w=32 if len(s)==1 else 42
        box(x-w//2,y,w,26,6,'#303644','#ffffff')
        txt(x,y+13,s,15,'white',True,'mm')
    txt(42,38,'NavigateEverywhere',20,'white',True)
    for i in range(5): box(763+i*32,35,24,5,2,mint if i<=step else '#40526a')
    box(40,74,880,356,16,'#f1f5fa')
    box(40,121,880,309,16,'white')
    box(40,120,880,24,0,'white')
    for i,c in enumerate(['#ff7269','#fabb43','#32c77a']):box(60+i*20,92,12,12,6,c)
    txt(480,98,'Safari    /    Project notes' if step<4 else 'Slack    /    #design',15,muted,True,'mm')
    if step<4:
        txt(72,155,'Workspace',17,muted,True)
        txt(707,155,'Edit',17,ink,True)
        box(769,134,122,42,10,teal)
        txt(830,155,'Copied!' if step==3 else 'Copy link',17,'white',True,'mm')
        txt(120,238,'Launch checklist',34,ink,True)
        for i,s in enumerate(['Review the landing page','Check mobile layouts','Share the preview with design']):
            y=280+50*i
            box(122,y-9,18,18,5,teal if i<2 else 'white',teal)
            if i<2: d.line([(250,2*y),(259,2*y+8),(275,2*y-9)],fill='white',width=4)
            txt(158,y,s,18,muted if i<2 else ink)
        if step==1:
            for x,y,s in [(115,168,'QA'),(131,292,'AA'),(131,342,'AS'),(131,392,'ZA')]:badge(x,y,s)
        if step in (1,2):
            badge(707,168,'EA' if step==1 else 'A')
            badge(830,177,'ES' if step==1 else 'S')
        if step==3:
            box(584,349,300,50,12,'#d6f9ec')
            txt(734,374,'Link copied to clipboard',18,teal,True,'mm')
    else:
        txt(77,166,'# design',24,ink,True)
        box(78,214,44,44,12,'#dbd4ff')
        txt(100,236,'M',20,'#534490',True,'mm')
        txt(137,226,'Mira',18,ink,True)
        txt(137,255,'Can you send the launch checklist?',19)
        box(78,309,804,88,12,'#f7f9fb','#c2cfdf')
        txt(100,352,'Ready to paste the link…',19,muted)
    box(42,457,253,57,12,mint)
    txt(168,486,key,22,ink,True,'mm')
    txt(323,486,caption,25,'white',True)
    frames.append(im.resize((960,540), Image.Resampling.LANCZOS))
frames[0].save(out,save_all=True,append_images=frames[1:],duration=[1550,2200,1900,1650,1850],loop=0,disposal=2)
