"""Generates mmd/usecase.svg (UML use case diagram with a fixed, readable layout)."""
W, H = 1600, 960
uc = {  # id: (x, y, text)
 'UC1': (430, 115, 'Переглянути лендінг\nі каталог'), 'UC6': (430, 210, 'Переглянути історію\nбронювань'),
 'UC7': (430, 305, 'Редагувати профіль'), 'UC11': (430, 400, 'Переглянути сповіщення'),
 'UC5': (430, 495, 'Скасувати бронювання'), 'UC3': (430, 620, 'Забронювати:\nдата, година, тариф'),
 'UC8': (430, 735, 'Придбати абонемент\nзалу чи секції'), 'UC9': (430, 850, 'Оновити картку\nлояльності'),
 'UC2': (790, 115, 'Фільтрувати за спортом,\nрівнем, віком'), 'UC10': (790, 515, 'Отримати бонусні бали'),
 'UC4': (790, 795, 'Оплатити карткою'),
 'UC12': (1110, 135, 'Керувати залами, секціями,\nтренерами, тарифами'), 'UC13': (1110, 235, 'Керувати абонементами\nі розкладом'),
 'UC14': (1110, 335, 'Публікувати акції'), 'UC15': (1110, 425, 'Переглядати звіти'),
}
RX, RY = 135, 34
out = [f'<svg xmlns="http://www.w3.org/2000/svg" width="{W}" height="{H}" viewBox="0 0 {W} {H}" font-family="DejaVu Sans, Arial, sans-serif">',
 '<defs><marker id="o" viewBox="0 0 12 12" refX="11" refY="6" markerWidth="11" markerHeight="11" orient="auto"><path d="M1 1 L11 6 L1 11" fill="none" stroke="#334155" stroke-width="1.6"/></marker></defs>',
 f'<rect width="{W}" height="{H}" fill="#fff"/>',
 '<rect x="210" y="20" width="1120" height="920" rx="10" fill="#f8fafc" stroke="#475569" stroke-width="2"/>',
 '<text x="770" y="52" text-anchor="middle" font-size="19" font-weight="bold" fill="#334155">Система SportBook</text>']
def actor(x, y, name, system=False):
    c = '#475569' if system else '#0f766e'
    s = f'<g stroke="{c}" stroke-width="3" fill="none"><circle cx="{x}" cy="{y-48}" r="14"/><path d="M{x} {y-34} V{y+12} M{x-26} {y-18} H{x+26} M{x} {y+12} L{x-20} {y+48} M{x} {y+12} L{x+20} {y+48}"/></g>'
    if system: s += f'<text x="{x}" y="{y-68}" text-anchor="middle" font-size="13" fill="{c}">«система»</text>'
    return s + f'<text x="{x}" y="{y+72}" text-anchor="middle" font-size="17" font-weight="bold" fill="{c}">{name}</text>'
def edge(a, b, label=None, dash=False, arrow=False, ax=None):
    (x1, y1), (x2, y2) = a, b
    s = f'<line x1="{x1}" y1="{y1}" x2="{x2}" y2="{y2}" stroke="#334155" stroke-width="1.6"' + (' stroke-dasharray="7 5"' if dash else '') + (' marker-end="url(#o)"' if arrow else '') + '/>'
    if label:
        mx, my = (x1+x2)/2, (y1+y2)/2
        s += f'<rect x="{mx-38}" y="{my-11}" width="76" height="20" fill="#f8fafc"/><text x="{mx}" y="{my+4}" text-anchor="middle" font-size="13" font-style="italic" fill="#334155">{label}</text>'
    return s
def ell(x1, y1, x2, y2):  # point on the ellipse of target (x2,y2) facing the source
    import math
    dx, dy = x1-x2, y1-y2; t = 1/math.sqrt((dx/RX)**2+(dy/RY)**2); return (x2+dx*t, y2+dy*t)
cl, ad, gw = (90, 520), (1480, 330), (1480, 795)
def trunk(actor_pt, keys, tx, side):
    ys = [uc[k][1] for k in keys]
    out.append(edge(actor_pt, (tx, actor_pt[1])))
    out.append(edge((tx, min(ys + [actor_pt[1]])), (tx, max(ys + [actor_pt[1]]))))
    for k in keys:
        x, y, _ = uc[k]; out.append(edge((tx, y), (x + side * RX, y)))
trunk(cl, ['UC1','UC3','UC5','UC6','UC7','UC8','UC9','UC11'], 250, -1)
trunk(ad, ['UC12','UC13','UC14','UC15'], 1300, 1)
def rel(a, b, lab):
    (xa, ya, _), (xb, yb, _) = uc[a], uc[b]
    out.append(edge(ell(xb, yb, xa, ya), ell(xa, ya, xb, yb), lab, True, True))
rel('UC2', 'UC1', '«extend»'); rel('UC10', 'UC3', '«extend»')
rel('UC3', 'UC4', '«include»'); rel('UC8', 'UC4', '«include»'); rel('UC9', 'UC4', '«include»')
out.append(edge(ell(*gw, 790, 795), gw))
for k, (x, y, t) in uc.items():
    out.append(f'<ellipse cx="{x}" cy="{y}" rx="{RX}" ry="{RY}" fill="#ecfdf5" stroke="#059669" stroke-width="2"/>')
    lines = t.split('\n'); y0 = y - (len(lines)-1)*9 + 5
    for i, l in enumerate(lines): out.append(f'<text x="{x}" y="{y0+i*18}" text-anchor="middle" font-size="15" fill="#064e3b">{l}</text>')
out += [actor(*cl, 'Клієнт'), actor(*ad, 'Адміністратор'), actor(*gw, 'Платіжний шлюз', True), '</svg>']
open('mmd/usecase.svg', 'w').write('\n'.join(out))
