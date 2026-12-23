"""Generates the plans (SVG) and the printable build guide (HTML) from layout.json."""
import json
import re
from pathlib import Path

import layout

HERE = Path(__file__).parent
D = json.loads((HERE / "layout.json").read_text())
PLACE = {k: tuple(v) for k, v in D["place"].items()}
layout.verify(PLACE, D["wires"])
PINS = layout.pins(PLACE)
COL = {"L1": "#e08e0b", "L2": "#d9608a", "VBUS": "#cc2a2a", "GND": "#454b52", "NA": "#7d48c4", "UREF": "#14877f",
       "PIN3": "#1f6fc9", "PIN2": "#1e9450", "OUT": "#94700a", "3V3": "#f0563a", "RX": "#0596b8"}
LABEL = {"L1": "BUS 1", "L2": "BUS 2", "UREF": "U_REF", "PIN3": "IC Pin 3", "PIN2": "IC Pin 2", "OUT": "IC Pin 1", "RX": "RX_OUT"}
VALUE = {"R1": "10 kΩ", "R2": "360 Ω", "R3": "47 kΩ", "R4": "10 kΩ", "R5": "100 kΩ", "R6": "4.7 kΩ", "R7": "4.7 kΩ",
         "C1": "68 pF", "C2": "10 µF", "C3": "1 nF", "C4": "100 nF", "D1": "BAT46", "D2": "BAT46", "D3": "BAT46",
         "D4": "BAT46", "D5": "1N4148", "U1": "LM393", "J1": "BUS", "J2": "ESP32"}
S = 40


class tr:
    """Picks the English or German text, t("English", "Deutsch")."""

    def __init__(self, lang):
        self.de = lang == "de"

    def __call__(self, en, de):
        return de if self.de else en

    def num(self, s):
        return s.replace(".", ",") if self.de else s


def board(back, tl):
    fx = (lambda x: layout.W + 1 - x) if back else (lambda x: x)
    X, Y = (lambda x: (fx(x) + 0.6) * S), (lambda y: (y + 0.4) * S)
    w, h = (layout.W + 2.2) * S, (layout.H + 1.6) * S
    o = [f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {w:.0f} {h:.0f}" font-family="Arial,Helvetica,sans-serif">',
         f'<rect width="{w:.0f}" height="{h:.0f}" fill="#fff"/>',
         f'<rect x="{0.95*S}" y="{0.75*S}" width="{(layout.W+0.3)*S}" height="{(layout.H+0.3)*S}" rx="8" fill="#faf3e3" stroke="#b9a779" stroke-width="2"/>']
    for x in range(1, layout.W + 1):
        o.append(f'<text x="{X(x)}" y="{0.55*S}" font-size="15" text-anchor="middle" fill="#444">{x}</text>')
        for y in range(1, layout.H + 1):
            o.append(f'<circle cx="{X(x)}" cy="{Y(y)}" r="4" fill="#fff" stroke="#c9b98e"/>')
    for y in range(1, layout.H + 1):
        o.append(f'<text x="{0.5*S}" y="{Y(y)+5}" font-size="15" text-anchor="middle" fill="#444">{y}</text>')
    for net, edges in D["wires"].items():
        for a, b in edges:
            o.append(f'<line x1="{X(a[0])}" y1="{Y(a[1])}" x2="{X(b[0])}" y2="{Y(b[1])}" stroke="{COL[net]}" '
                     f'stroke-width="{13 if back else 7}" stroke-linecap="round" opacity="{1 if back else .22}"/>')
    owner = {p: n for n, ps in layout.NETS.items() for p in ps}
    if not back:
        for name, (x, y, r) in PLACE.items():
            pts = [PINS[p] for p in PINS if p.startswith(name + ".")]
            xs, ys = [X(p[0]) for p in pts], [Y(p[1]) for p in pts]
            a, b, c, d = min(xs), min(ys), max(xs), max(ys)
            cx, cy = (a + c) / 2, (b + d) / 2
            horiz = c - a >= d - b
            if name[0] in "RD":
                o.append(f'<line x1="{xs[0]}" y1="{ys[0]}" x2="{xs[1]}" y2="{ys[1]}" stroke="#777" stroke-width="3"/>')
                l, t = 100, 34
                bw, bh = (l, t) if horiz else (t, l)
                o.append(f'<rect x="{cx-bw/2}" y="{cy-bh/2}" width="{bw}" height="{bh}" rx="7" fill="{"#d6ebf5" if name[0]=="R" else "#f7dcc0"}" stroke="#222" stroke-width="2"/>')
                if name[0] == "D":
                    k = PINS[name + ".K"]
                    kx, ky = X(k[0]), Y(k[1])
                    dx, dy = (kx > cx) - (kx < cx), (ky > cy) - (ky < cy)
                    if horiz:
                        o.append(f'<rect x="{cx+dx*42-6}" y="{cy-17}" width="12" height="34" fill="#111"/>')
                    else:
                        o.append(f'<rect x="{cx-17}" y="{cy+dy*42-6}" width="34" height="12" fill="#111"/>')
            elif name == "C2":
                o.append(f'<circle cx="{cx}" cy="{cy}" r="46" fill="#cfd6e6" stroke="#222" stroke-width="2"/>')
                o.append(f'<text x="{cx-22}" y="{cy-8}" font-size="24" font-weight="700" text-anchor="middle">+</text>')
                o.append(f'<text x="{cx+22}" y="{cy-8}" font-size="24" font-weight="700" text-anchor="middle">−</text>')
            elif name[0] == "C":
                bw, bh = (c - a + 26, 34) if horiz else (34, d - b + 26)
                o.append(f'<rect x="{cx-bw/2}" y="{cy-bh/2}" width="{bw}" height="{bh}" rx="17" fill="#f5cf9a" stroke="#222" stroke-width="2"/>')
            elif name == "U1":
                o.append(f'<rect x="{a+12}" y="{b-22}" width="{c-a-24}" height="{d-b+44}" rx="4" fill="#dcdfe3" stroke="#222" stroke-width="2"/>')
                o.append(f'<path d="M{cx-13} {b-22} a13 13 0 0 0 26 0" fill="#fff" stroke="#222" stroke-width="2"/>')
                o.append(f'<circle cx="{a+26}" cy="{b-4}" r="5" fill="#222"/>')
            elif name == "J1":
                o.append(f'<rect x="{a-44}" y="{b-36}" width="84" height="{d-b+72}" rx="4" fill="#cfe8d2" stroke="#222" stroke-width="2"/>')
            else:
                o.append(f'<rect x="{a-20}" y="{b-20}" width="40" height="{d-b+40}" rx="4" fill="#e4e4e4" stroke="#222" stroke-width="2"/>')
    for p, h_ in PINS.items():
        net = owner.get(p)
        o.append(f'<circle cx="{X(h_[0])}" cy="{Y(h_[1])}" r="{9 if back else 7}" fill="{"#fff" if back else COL.get(net,"#999")}" stroke="{"#111" if back else "#fff"}" stroke-width="2"/>')
    if not back:
        for name in PLACE:
            pts = [PINS[p] for p in PINS if p.startswith(name + ".")]
            cx = sum(X(p[0]) for p in pts) / len(pts)
            cy = sum(Y(p[1]) for p in pts) / len(pts)
            vert = max(p[1] for p in pts) - min(p[1] for p in pts) > max(p[0] for p in pts) - min(p[0] for p in pts)
            t = f"{name} {tl.num(VALUE[name])}"
            halo = 'paint-order="stroke" stroke="#fff" stroke-width="4" stroke-linejoin="round"'
            if name[0] == "R":
                o.append(f'<text x="{cx}" y="{cy+6}" font-size="16" font-weight="700" text-anchor="middle"{f" transform=\"rotate(-90 {cx} {cy})\"" if vert else ""}>{t}</text>')
            elif name[0] == "D" or name in ("C1", "C3", "C4"):
                if vert:
                    lx = -26 if name == "C1" else 26
                    o.append(f'<text x="{cx+lx}" y="{cy}" font-size="16" font-weight="700" text-anchor="{"end" if name == "C1" else "start"}" {halo}><tspan>{name}</tspan><tspan x="{cx+lx}" dy="17">{tl.num(VALUE[name])}</tspan></text>')
                else:
                    o.append(f'<text x="{cx}" y="{cy-22}" font-size="16" font-weight="700" text-anchor="middle" {halo}>{t}</text>')
            elif name == "C2":
                o.append(f'<text x="{cx}" y="{cy+28}" font-size="15" font-weight="700" text-anchor="middle">C2 10 µF</text>')
            elif name == "U1":
                o.append(f'<text x="{cx}" y="{cy}" font-size="17" font-weight="700" text-anchor="middle">U1</text><text x="{cx}" y="{cy+18}" font-size="15" text-anchor="middle">LM393</text>')
                for i in range(1, 9):
                    q = PINS[f"U1.{i}"]
                    o.append(f'<text x="{X(q[0])+(-17 if i<5 else 17)}" y="{Y(q[1])+5}" font-size="13" text-anchor="middle" fill="#333" {halo}>{i}</text>')
            elif name == "J1":
                o.append(f'<text x="{cx}" y="{cy+5}" font-size="15" font-weight="700" text-anchor="middle">J1 BUS</text>')
            elif name == "J2":
                for pin in ("3V3", "GND", "RX"):
                    q = PINS["J2." + pin]
                    o.append(f'<text x="{X(q[0])-24}" y="{Y(q[1])+5}" font-size="14" font-weight="700" text-anchor="end" {halo}>{pin}</text>')
                o.append(f'<text x="{cx}" y="{cy-S*1.6}" font-size="16" font-weight="700" text-anchor="middle" {halo}>J2</text>')
    else:
        for p, h_ in PINS.items():
            t = p.replace("U1.", "IC").replace("J1.", "BUS").replace("J2.", "")
            t = t if p[0] in "UJ" else p.split(".")[0] + ({"A": "A", "K": "K", "+": "+", "-": "−"}.get(p.split(".")[1], ""))
            o.append(f'<text x="{X(h_[0])}" y="{Y(h_[1])-12}" font-size="12.5" font-weight="700" text-anchor="middle" paint-order="stroke" stroke="#fff" stroke-width="3.5">{t}</text>')
    o.append("</svg>")
    return "\n".join(o)


def schematic(tl):
    o = ['<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1260 640" font-family="Arial,Helvetica,sans-serif" fill="none" stroke="#111" stroke-width="2.2">',
         '<rect width="1260" height="640" fill="#fff" stroke="none"/>']
    T = lambda x, y, t, s=17, a="middle", w=400, c="#111": o.append(f'<text x="{x}" y="{y}" font-size="{s}" text-anchor="{a}" font-weight="{w}" fill="{c}" stroke="none">{t}</text>')
    L = lambda *p: o.append('<polyline points="' + " ".join(f"{x},{y}" for x, y in p) + '"/>')
    dot = lambda x, y: o.append(f'<circle cx="{x}" cy="{y}" r="4.5" fill="#111" stroke="none"/>')

    def rh(x, y, n, v):  # horizontal resistor, center x,y, leads +-45
        L((x - 45, y), (x - 26, y)); L((x + 26, y), (x + 45, y))
        o.append(f'<rect x="{x-26}" y="{y-9}" width="52" height="18" fill="#fff"/>'); T(x, y - 16, f"{n}  {v}", 16)

    def rv(x, y, n, v, left=False):
        L((x, y - 45), (x, y - 26)); L((x, y + 26), (x, y + 45))
        o.append(f'<rect x="{x-9}" y="{y-26}" width="18" height="52" fill="#fff"/>')
        T(x + (-16 if left else 16), y - 2, n, 16, "end" if left else "start"); T(x + (-16 if left else 16), y + 17, v, 16, "end" if left else "start")

    def dv(x, y, n):  # vertical diode, cathode up
        L((x, y - 45), (x, y - 13)); L((x, y + 13), (x, y + 45))
        o.append(f'<path d="M{x-14} {y+13} L{x+14} {y+13} L{x} {y-12} Z" fill="#fff"/><path d="M{x-14} {y-13} H{x+14}"/>'); T(x + 20, y + 6, n, 16, "start")

    def ch(x, y, n, v, plus=False):
        L((x - 45, y), (x - 5, y)); L((x + 5, y), (x + 45, y)); L((x - 5, y - 15), (x - 5, y + 15)); L((x + 5, y - 15), (x + 5, y + 15))
        T(x, y - 22, f"{n}  {v}", 16)
        if plus: T(x - 17, y - 5, "+", 17)

    def gnd(x, y):
        L((x, y), (x, y + 12)); L((x - 13, y + 12), (x + 13, y + 12)); L((x - 8, y + 17), (x + 8, y + 17)); L((x - 3, y + 22), (x + 3, y + 22))
    # Input and bridge
    o.append('<rect x="30" y="215" width="56" height="130" fill="#e3f2e5"/>'); T(58, 205, "J1 BUS", 17, w=700)
    T(58, 252, "1", 17); T(58, 322, "2", 17)
    L((86, 246), (270, 246)); L((86, 316), (190, 316)); L((190, 316), (350, 316))
    L((130, 246), (130, 276)); L((130, 316), (130, 286)); L((115, 276), (145, 276)); L((115, 286), (145, 286)); dot(130, 246); dot(130, 316)
    T(152, 287, "C1 68 pF", 15, "start")
    dv(270, 160, "D1"); dv(350, 160, "D3"); dv(270, 420, "D2"); dv(350, 420, "D4")
    L((270, 205), (270, 375)); L((350, 205), (350, 375)); dot(270, 246); dot(350, 316)
    L((270, 115), (270, 80), (430, 80)); L((350, 115), (350, 80)); dot(350, 80)
    L((270, 465), (270, 480), (350, 480), (350, 465)); gnd(310, 480); dot(310, 480)
    T(395, 68, "VBUS", 16, w=700, c=COL["VBUS"]); T(310, 535, tl("D1 to D4: BAT46", "D1 bis D4: BAT46"), 15)
    # Reference
    rv(430, 125, "R1", "10 kΩ"); L((430, 170), (430, 235)); rv(430, 280, "R2", "360 Ω", True); dot(430, 200); T(420, 196, "NA", 16, "end", 700, COL["NA"])
    L((430, 325), (430, 380)); dot(430, 360); T(420, 356, "U_REF", 16, "end", 700, COL["UREF"])
    L((430, 380), (430, 407)); o.append('<path d="M416 407 H444 L430 432 Z" fill="#fff"/><path d="M416 433 H444"/>'); L((430, 433), (430, 480)); gnd(430, 480); T(452, 424, "D5", 16, "start"); T(452, 442, "1N4148", 15, "start")
    # Capacitors and comparator
    L((430, 200), (520, 200)); ch(565, 200, "C2", "10 µF", True); L((610, 200), (850, 200)); dot(480, 200)
    L((480, 200), (480, 290), (520, 290)); ch(565, 290, "C3", "1 nF"); L((610, 290), (850, 290))
    L((430, 360), (650, 360)); L((650, 360), (650, 335)); L((650, 290), (650, 245)); dot(650, 200)
    # R3 from U_REF to pin 3, R4 from U_REF to pin 2
    o.append('<path d="M650 335 V245" stroke="#fff" stroke-width="6"/>')
    L((650, 360), (650, 298)); o.append('<path d="M650 298 A8 8 0 0 1 650 282"/>'); L((650, 282), (650, 270)); rv(650, 245, "", ""); T(666, 243, "R3", 16, "start"); T(666, 262, "47 kΩ", 16, "start")
    L((650, 360), (750, 360)); dot(650, 360); rv(750, 335, "R4", "10 kΩ"); dot(750, 290)
    L((750, 360), (750, 380));
    o.append('<path d="M750 361 V381" stroke="#fff" stroke-width="5"/>')
    L((820, 290), (820, 375)); dot(820, 290); rv(820, 420, "R5", "100 kΩ", True); gnd(820, 465)
    o.append('<path d="M850 160 L850 330 L970 245 Z" fill="#f1f3f5"/>'); T(868, 206, "+", 22, w=700); T(868, 297, "−", 22, w=700); T(896, 251, "U1A", 17, w=700)
    T(838, 192, "3", 14, "end"); T(838, 282, "2", 14, "end"); T(980, 237, "1", 14, "start")
    L((970, 245), (1040, 245)); dot(1040, 245); L((1040, 245), (1040, 205)); rv(1040, 160, "R6", tl.num("4.7 kΩ")); L((1040, 115), (1040, 90)); T(1040, 80, "3V3", 16, w=700, c=COL["3V3"])
    L((1040, 245), (1050, 245)); rh(1095, 245, "", ""); T(1095, 278, "R7  " + tl.num("4.7 kΩ"), 16); L((1140, 245), (1170, 245))
    o.append('<rect x="1170" y="180" width="66" height="150" fill="#e9eef5"/>'); T(1203, 170, "J2 ESP32", 16, w=700)
    T(1203, 212, "3V3", 16); T(1203, 251, "RX", 16, w=700); T(1203, 305, "GND", 16); L((1150, 206), (1170, 206)); T(1146, 212, "3V3", 15, "end", c=COL["3V3"]); L((1170, 299), (1150, 299), (1150, 310)); gnd(1150, 310)
    # Supply
    o.append('<rect x="900" y="420" width="120" height="120" fill="#f1f3f5"/>'); T(960, 470, "U1", 17, w=700); T(960, 490, tl("supply", "Versorgung"), 14)
    T(910, 446, "8", 14, "start"); T(910, 526, "4", 14, "start"); L((900, 440), (870, 440), (870, 425)); T(870, 418, "3V3", 15, c=COL["3V3"]); L((900, 520), (870, 520), (870, 535)); gnd(870, 535)
    L((1020, 450), (1060, 450), (1060, 520)); L((1020, 500), (1060, 500)); dot(1060, 500); gnd(1060, 520); T(1026, 444, "5", 14, "start"); T(1026, 494, "6", 14, "start"); T(1075, 480, tl("unused inputs", "unbenutzte Eingänge"), 14, "start"); T(1075, 497, tl("to GND, pin 7 stays open", "an GND, Pin 7 bleibt frei"), 14, "start")
    L((1150, 555), (1150, 570)); T(1150, 548, "3V3", 15, c=COL["3V3"]); L((1135, 570), (1165, 570)); L((1135, 580), (1165, 580)); L((1150, 580), (1150, 592)); gnd(1150, 592); T(1175, 580, "C4", 15, "start"); T(1175, 597, "100 nF", 15, "start")
    o.append("</svg>")
    return "\n".join(o)


def pin(p, t):
    x, y = PINS[p]
    n, q = p.split(".")
    q = {"A": t("anode", "Anode"), "K": t("cathode/ring", "Kathode/Ring"), "+": t("plus", "Plus"), "-": t("minus", "Minus")}.get(q, q if n in ("U1", "J1", "J2") else "")
    n = {"U1": t("IC pin", "IC Pin"), "J1": t("terminal", "Klemme"), "J2": t("header", "Stift")}.get(n, n)
    return f"{n} {q}".strip() + f" <b>{x}/{y}</b>"


def html(lang):
    t = tr(lang)
    nets = "".join(f'<tr><td><span class="sw" style="background:{COL[n]}"></span>{LABEL.get(n, n)}</td><td>{", ".join(pin(p, t) for p in ps)}</td></tr>' for n, ps in layout.NETS.items())
    parts = ""
    for n in ("D1", "D2", "D3", "D4", "D5", "R1", "R2", "R3", "R4", "R5", "R6", "R7", "U1", "C1", "C3", "C4", "C2", "J1", "J2"):
        either = t("either way round", "Richtung egal")
        hint = {"D": t("ring at the cathode", "Ring an der Kathode"), "R": either}.get(n[0], "")
        hint = {"U1": t("solder the socket, notch up", "Sockel löten, Kerbe oben"), "C1": t("marked 68, ", "Aufdruck 68, ") + either, "C3": t("marked 102, ", "Aufdruck 102, ") + either,
                "C4": t("marked 104, ", "Aufdruck 104, ") + either, "C2": t("stripe = minus", "Streifen = Minus"), "J1": t("cable entry facing left, outwards", "Kabelöffnung nach links außen"),
                "J2": t("pins up", "Stifte nach oben")}.get(n, hint)
        ps = [p for p in PINS if p.startswith(n + ".")]
        if n == "U1":
            where = f'{t("pin", "Pin")} 1 <b>{PINS["U1.1"][0]}/{PINS["U1.1"][1]}</b>, {t("pin", "Pin")} 8 <b>{PINS["U1.8"][0]}/{PINS["U1.8"][1]}</b>'
        else:
            names = {"A": t("anode ", "Anode "), "K": t("ring ", "Ring "), "+": t("plus ", "Plus "), "-": t("minus ", "Minus ")}
            where = ", ".join((names.get(p.split(".")[1], p.split(".")[1] + " " if n[0] == "J" else "")) + "<b>%d/%d</b>" % PINS[p] for p in ps)
        value = t.num(VALUE[n]) if n[0] != "J" else t("Screw terminal, 2-pin", "Schraubklemme 2-polig") if n == "J1" else t("Pin header 1×3", "Stiftleiste 1×3")
        parts += f'<tr><td>☐</td><td><b>{n}</b></td><td>{value}</td><td>{where}</td><td>{hint}</td></tr>'
    fill = {"schematic": schematic(t), "front": board(False, t), "back": board(True, t), "nets": nets, "parts": parts}
    return re.sub(r"\[\[([\w.]+)\]\]", lambda m: fill.get(m[1]) or "%d/%d" % PINS[m[1]], (HERE / f"build_guide.{lang}.html").read_text())


if __name__ == "__main__":
    en = tr("en")
    (HERE / "assembly.svg").write_text(board(False, en))
    (HERE / "solder_side.svg").write_text(board(True, en))
    (HERE / "schematic.svg").write_text(schematic(en))
    # Print these two to PDF with a browser
    for lang in ("en", "de"):
        Path(f"/tmp/build_guide.{lang}.html").write_text(html(lang))
