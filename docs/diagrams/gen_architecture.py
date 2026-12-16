"""Generates mmd/architecture.svg: layered architecture with fixed layout."""
W = 1500
bands = [  # label, color, [(title, subtitle)]
 ('Клієнт', '#e0f2fe', '#0284c7', [('Браузер', 'Vue 3 SPA · Pinia · Router · Tailwind')]),
 ('Вхід', '#f1f5f9', '#64748b', [('Nginx', 'статика SPA · проксі /api і /uploads')]),
 ('Представлення', '#ecfdf5', '#059669', [('httpapi (chi)', 'REST-контролери · JWT · ролі · валідація')]),
 ('Прикладний рівень', '#ecfdf5', '#059669', [('booking.Facade', 'Facade: Quote, Book, Cancel'), ('service.Account', 'картка лояльності, абонементи'), ('loyalty.Accrual', 'Observer: нарахування балів'), ('notify.Service', 'Observer: сповіщення')]),
 ('Доменна логіка', '#fef9c3', '#ca8a04', [('pricing', 'Strategy + Decorator'), ('booking.State', 'State: стани бронювання'), ('loyalty.Creator', 'Factory Method: картки'), ('payment.Adapter', 'Adapter: платіжний шлюз'), ('events.Bus', 'Observer: шина подій')]),
 ('Дані', '#ecfdf5', '#059669', [('store (pgx)', 'репозиторії · вбудовані SQL-міграції')]),
 ('БД', '#ede9fe', '#7c3aed', [('PostgreSQL 16', '12 таблиць, міграції 001–005')]),
]
BH, GAP, X0, LW = 110, 46, 40, 230
H = 40 + len(bands) * BH + (len(bands) - 1) * GAP + 40
o = [f'<svg xmlns="http://www.w3.org/2000/svg" width="{W}" height="{H}" viewBox="0 0 {W} {H}" font-family="DejaVu Sans, Arial, sans-serif">',
 '<defs><marker id="a" viewBox="0 0 12 12" refX="10" refY="6" markerWidth="10" markerHeight="10" orient="auto"><path d="M1 1 L11 6 L1 11 z" fill="#334155"/></marker></defs>', f'<rect width="{W}" height="{H}" fill="#fff"/>']
for i, (lab, fill, stroke, boxes) in enumerate(bands):
    y = 40 + i * (BH + GAP)
    o.append(f'<rect x="{X0}" y="{y}" width="{W-2*X0}" height="{BH}" rx="10" fill="{fill}" stroke="{stroke}" stroke-width="2"/>')
    o.append(f'<text x="{X0+LW/2}" y="{y+BH/2+6}" text-anchor="middle" font-size="18" font-weight="bold" fill="#334155">{lab}</text>')
    n = len(boxes); area = W - 2*X0 - LW - 30; bw = min(310, (area - (n-1)*20) / n); total = n*bw + (n-1)*20; sx = X0 + LW + 15 + (area - total)/2
    for j, (t, s) in enumerate(boxes):
        bx = sx + j*(bw+20)
        o.append(f'<rect x="{bx}" y="{y+18}" width="{bw}" height="{BH-36}" rx="8" fill="#fff" stroke="{stroke}" stroke-width="1.8"/>')
        o.append(f'<text x="{bx+bw/2}" y="{y+BH/2-2}" text-anchor="middle" font-size="17" font-weight="bold" fill="#0f172a">{t}</text>')
        o.append(f'<text x="{bx+bw/2}" y="{y+BH/2+22}" text-anchor="middle" font-size="12.5" fill="#475569">{s}</text>')
    if i < len(bands) - 1:
        cx = W/2; y1 = y + BH; y2 = y1 + GAP
        o.append(f'<line x1="{cx}" y1="{y1}" x2="{cx}" y2="{y2-2}" stroke="#334155" stroke-width="2.2" marker-end="url(#a)"/>')
labels = {0: 'HTTP · JSON', 2: 'виклики сервісів', 3: 'використовує', 4: 'через репозиторії', 5: 'SQL'}
for i, t in labels.items():
    y = 40 + i*(BH+GAP) + BH + GAP/2 + 5
    o.append(f'<rect x="{W/2+14}" y="{y-15}" width="170" height="22" fill="#fff"/><text x="{W/2+22}" y="{y+1}" font-size="13" font-style="italic" fill="#334155">{t}</text>')
o.append('</svg>')
open('mmd/architecture.svg', 'w').write('\n'.join(o))
