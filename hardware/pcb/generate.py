"""Generates the board (KiCad) including part numbers. Usage: /usr/bin/python3 generate.py [route|finish]"""
import csv
import re
import sys
from pathlib import Path

import pcbnew
from pcbnew import FromMM, VECTOR2I

HERE = Path(__file__).parent
FP = "/usr/share/kicad/footprints/"
PCB = str(HERE / "ems-bus-receiver.kicad_pcb")
W, H = 62.0, 38.0

R0603 = ("Resistor_SMD", "R_0603_1608Metric")
C0603 = ("Capacitor_SMD", "C_0603_1608Metric")
C1206 = ("Capacitor_SMD", "C_1206_3216Metric")
SOD = ("Diode_SMD", "D_SOD-123")
TP = ("TestPoint", "TestPoint_Pad_D1.5mm")

# Ref: value, part number, manufacturer, footprint, x, y, rotation, {pin: net}
PARTS = {
    "J1": ("EMS BUS", "1715721", "Phoenix Contact", ("TerminalBlock_Phoenix", "TerminalBlock_Phoenix_MKDS-1,5-2-5.08_1x02_P5.08mm_Horizontal"), 5.3, 16.5, 270, {1: "BUS_IN", 2: "BUS2"}),
    "F1": ("100mA PTC", "MF-MSMF010-2", "Bourns", ("Fuse", "Fuse_1812_4532Metric"), 15.5, 9.5, 0, {1: "BUS_IN", 2: "BUS1"}),
    "D1": ("SMBJ18CA", "SMBJ18CA", "Littelfuse", ("Diode_SMD", "D_SMB"), 15.5, 18.5, 90, {1: "BUS2", 2: "BUS1"}),
    "C1": ("68pF", "CC0603JRNPO9BN680", "Yageo", C0603, 20.2, 18.5, 90, {1: "BUS2", 2: "BUS1"}),
    "D2": ("BAT46W", "BAT46W-E3-08", "Vishay", SOD, 23.5, 12.5, 90, {1: "VBUS", 2: "BUS1"}),
    "D3": ("BAT46W", "BAT46W-E3-08", "Vishay", SOD, 26.7, 12.5, 90, {1: "VBUS", 2: "BUS2"}),
    "D4": ("BAT46W", "BAT46W-E3-08", "Vishay", SOD, 23.5, 24.0, 90, {1: "BUS1", 2: "GNDB"}),
    "D5": ("BAT46W", "BAT46W-E3-08", "Vishay", SOD, 26.7, 24.0, 90, {1: "BUS2", 2: "GNDB"}),
    "R1": ("10k", "RC0603FR-0710KL", "Yageo", R0603, 30.5, 10.5, 270, {1: "VBUS", 2: "NA"}),
    "R2": ("360R", "RC0603FR-07360RL", "Yageo", R0603, 30.5, 15.0, 270, {1: "NA", 2: "UREF"}),
    "D6": ("1N4148W", "1N4148W-7-F", "Diodes Inc.", SOD, 30.5, 24.0, 90, {1: "GNDB", 2: "UREF"}),
    "C2": ("10uF 25V", "CL31B106KAHNNNE", "Samsung", C1206, 34.8, 11.5, 0, {1: "NA", 2: "PIN3"}),
    "C3": ("1nF", "CC0603JRNPO9BN102", "Yageo", C0603, 33.6, 14.5, 0, {1: "NA", 2: "PIN2"}),
    "R3": ("47k", "RC0603FR-0747KL", "Yageo", R0603, 33.6, 16.7, 0, {1: "UREF", 2: "PIN3"}),
    "R4": ("10k", "RC0603FR-0710KL", "Yageo", R0603, 33.6, 18.9, 0, {1: "UREF", 2: "PIN2"}),
    "R5": ("100k", "RC0603FR-07100KL", "Yageo", R0603, 33.6, 21.1, 180, {1: "PIN2", 2: "GNDB"}),
    "U1": ("LM393", "LM393DR", "Texas Instruments", ("Package_SO", "SOIC-8_3.9x4.9mm_P1.27mm"), 39.5, 24.5, 0,
           {1: "CMP", 2: "PIN2", 3: "PIN3", 4: "GNDB", 5: "GNDB", 6: "GNDB", 8: "3V3B"}),
    "C5": ("100nF", "CC0603KRX7R9BB104", "Yageo", C0603, 39.5, 20.2, 180, {1: "3V3B", 2: "GNDB"}),
    "R7": ("10k", "RC0603FR-0710KL", "Yageo", R0603, 39.5, 17.8, 0, {1: "CMP", 2: "3V3B"}),
    "D7": ("BAT46W", "BAT46W-E3-08", "Vishay", SOD, 26.7, 5.5, 180, {1: "VSUP", 2: "VBUS"}),
    "R6": ("1k", "RC0603FR-071KL", "Yageo", R0603, 22.3, 5.5, 180, {1: "VSUP", 2: "VIN"}),
    "C4": ("10uF 25V", "CL31B106KAHNNNE", "Samsung", C1206, 32.0, 6.0, 0, {1: "VIN", 2: "GNDB"}),
    "U2": ("TPS70933", "TPS70933DBVR", "Texas Instruments", ("Package_TO_SOT_SMD", "SOT-23-5"), 37.2, 6.0, 0, {1: "VIN", 2: "GNDB", 5: "3V3B"}),
    "C6": ("10uF 25V", "CL31B106KAHNNNE", "Samsung", C1206, 41.8, 6.0, 0, {1: "3V3B", 2: "GNDB"}),
    "U3": ("ISO7710", "ISO7710DR", "Texas Instruments", ("Package_SO", "SOIC-8_3.9x4.9mm_P1.27mm"), 47.5, 15.0, 0,
           {1: "3V3B", 2: "CMP", 3: "3V3B", 4: "GNDB", 5: "GND", 6: "ISO_OUT", 8: "3V3"}),
    "C7": ("100nF", "CC0603KRX7R9BB104", "Yageo", C0603, 42.0, 11.0, 0, {1: "GNDB", 2: "3V3B"}),
    "C8": ("100nF", "CC0603KRX7R9BB104", "Yageo", C0603, 52.6, 10.4, 0, {1: "3V3", 2: "GND"}),
    "R8": ("220R", "RC0603FR-07220RL", "Yageo", R0603, 53.0, 12.9, 0, {1: "ISO_OUT", 2: "RX"}),
    "R9": ("1k", "RC0603FR-071KL", "Yageo", R0603, 53.0, 26.0, 0, {1: "3V3", 2: "LED"}),
    "D8": ("GREEN", "150060GS75000", "Würth Elektronik", ("LED_SMD", "LED_0603_1608Metric"), 57.0, 26.0, 180, {1: "GND", 2: "LED"}),
    "J2": ("ESP32", "61300311121", "Würth Elektronik", ("Connector_PinHeader_2.54mm", "PinHeader_1x03_P2.54mm_Vertical"), 58.2, 15.0, 0, {1: "3V3", 2: "GND", 3: "RX"}),
    "TP1": ("VBUS", "", "", TP, 20.0, 33.0, 0, {1: "VBUS"}),
    "TP2": ("GNDB", "", "", TP, 24.5, 33.0, 0, {1: "GNDB"}),
    "TP3": ("3V3B", "", "", TP, 29.0, 33.0, 0, {1: "3V3B"}),
    "TP4": ("UREF", "", "", TP, 33.5, 33.0, 0, {1: "UREF"}),
    "TP5": ("CMP", "", "", TP, 38.0, 33.0, 0, {1: "CMP"}),
}
GAP = (45.3, 49.7)  # edge of the ground areas at the isolation gap
P = lambda x, y: VECTOR2I(FromMM(x), FromMM(y))


def zone(b, net, x0, y0, x1, y1, layer, keepout=False):
    z = pcbnew.ZONE(b)
    o = z.Outline()
    o.NewOutline()
    for x, y in ((x0, y0), (x1, y0), (x1, y1), (x0, y1)):
        o.Append(FromMM(x), FromMM(y))
    if keepout:
        z.SetIsRuleArea(True)
        ls = pcbnew.LSET()
        ls.AddLayer(pcbnew.F_Cu)
        ls.AddLayer(pcbnew.B_Cu)
        z.SetLayerSet(ls)
        z.SetDoNotAllowCopperPour(True)
        z.SetDoNotAllowTracks(True)
        z.SetDoNotAllowVias(True)
        z.SetDoNotAllowPads(False)
        z.SetDoNotAllowFootprints(False)
        z.SetZoneName("Isolation gap")
    else:
        z.SetLayer(layer)
        z.SetNet(net)
        z.SetLocalClearance(FromMM(0.25))
        z.SetMinThickness(FromMM(0.25))
        z.SetPadConnection(pcbnew.ZONE_CONNECTION_THERMAL)
        z.SetThermalReliefGap(FromMM(0.3))
        z.SetThermalReliefSpokeWidth(FromMM(0.4))
        z.SetIslandRemovalMode(pcbnew.ISLAND_REMOVAL_MODE_ALWAYS)
    b.Add(z)
    return z


def text(b, s, x, y, size=1.0, layer=pcbnew.F_SilkS, angle=0, just=None, bold=False):
    t = pcbnew.PCB_TEXT(b)
    t.SetText(s)
    t.SetPosition(P(x, y))
    t.SetLayer(layer)
    t.SetTextSize(P(size, size))
    t.SetTextThickness(FromMM(size * (0.2 if bold else 0.15)))
    t.SetTextAngleDegrees(angle)
    if layer == pcbnew.B_SilkS:
        t.SetMirrored(True)
    if just is not None:
        t.SetHorizJustify(just)
    b.Add(t)


def place_refs(b):
    """Place the part names so that they touch neither pads nor lines nor other texts."""
    def box(o, m=0.0):
        r = o.GetBoundingBox()
        r.Inflate(FromMM(m))
        return r
    taken = []
    for f in b.GetFootprints():
        taken += [box(p, 0.12) for p in f.Pads()]
        taken += [box(g, 0.08) for g in f.GraphicalItems() if g.GetLayer() == pcbnew.F_SilkS]
    taken += [box(d, 0.1) for d in b.GetDrawings() if d.GetLayer() == pcbnew.F_SilkS]
    for f in sorted(b.GetFootprints(), key=lambda f: f.GetReference()):
        t = f.Reference()
        if not t.IsVisible():
            continue
        t.SetTextSize(P(0.8, 0.8)); t.SetTextThickness(FromMM(0.13)); t.SetKeepUpright(True)
        c = f.GetPosition() if len(list(f.Pads())) != 3 and f.GetReference() != "J1" else f.GetBoundingBox(False, False).GetCenter()
        best = None
        for ang in (0, 90):
            t.SetTextAngleDegrees(ang - f.GetOrientationDegrees() * 0)
            for i in range(-28, 29):
                for j in range(-28, 29):
                    x, y = i * 0.25, j * 0.25
                    d = (x * x + y * y) ** 0.5 + (0.4 if ang else 0)
                    if best and d >= best[0]:
                        continue
                    t.SetPosition(VECTOR2I(c.x + FromMM(x), c.y + FromMM(y)))
                    r = box(t)
                    if any(r.Intersects(q) for q in taken) or r.GetLeft() < FromMM(0.6) or r.GetRight() > FromMM(W - 0.6) or r.GetTop() < FromMM(0.6):
                        continue
                    best = (d, ang, VECTOR2I(t.GetPosition()))
        assert best, f.GetReference()
        t.SetTextAngleDegrees(best[1]); t.SetPosition(best[2])
        taken.append(box(t, 0.1))


def build():
    b = pcbnew.NewBoard(PCB)
    ds = b.GetDesignSettings()
    ds.m_TrackMinWidth = FromMM(0.15)
    ds.m_ViasMinSize = FromMM(0.5)
    ds.m_MinThroughDrill = FromMM(0.3)
    ds.m_MinClearance = FromMM(0.15)
    ds.m_CopperEdgeClearance = FromMM(0.3)
    nc = ds.m_NetSettings.m_DefaultNetClass
    nc.SetClearance(FromMM(0.2)); nc.SetTrackWidth(FromMM(0.3)); nc.SetViaDiameter(FromMM(0.7)); nc.SetViaDrill(FromMM(0.35))
    nets = {}
    for p in PARTS.values():
        for n in p[7].values():
            if n not in nets:
                nets[n] = pcbnew.NETINFO_ITEM(b, n)
                b.Add(nets[n])
    for ref, (val, mpn, maker, (lib, name), x, y, rot, conn) in PARTS.items():
        f = pcbnew.FootprintLoad(FP + lib + ".pretty", name)
        assert f, name
        f.SetFPIDAsString(f"{lib}:{name}")
        f.SetReference(ref); f.SetValue(val)
        b.Add(f)
        f.SetOrientationDegrees(rot)
        f.SetPosition(P(x, y))
        if mpn:
            f.SetProperty("MPN", mpn); f.SetProperty("Manufacturer", maker)
        else:
            f.SetAttributes(pcbnew.FP_EXCLUDE_FROM_BOM | pcbnew.FP_EXCLUDE_FROM_POS_FILES)
        pads = {p.GetNumber() for p in f.Pads()}
        assert {str(k) for k in conn} <= pads, (ref, pads)
        for p in f.Pads():
            if p.GetNumber().isdigit() and int(p.GetNumber()) in conn:
                p.SetNet(nets[conn[int(p.GetNumber())]])
        f.Reference().SetTextSize(P(0.8, 0.8)); f.Reference().SetTextThickness(FromMM(0.13))
        if ref.startswith("TP"):
            f.Reference().SetVisible(False)
    for i, (x, y) in enumerate(((3.6, 3.6), (W - 3.6, 3.6), (3.6, H - 3.6), (W - 3.6, H - 3.6))):
        f = pcbnew.FootprintLoad(FP + "MountingHole.pretty", "MountingHole_3.2mm_M3")
        f.SetFPIDAsString("MountingHole:MountingHole_3.2mm_M3"); f.SetReference(f"H{i+1}"); f.Reference().SetVisible(False); f.Value().SetVisible(False)
        f.SetAttributes(pcbnew.FP_EXCLUDE_FROM_BOM | pcbnew.FP_EXCLUDE_FROM_POS_FILES)
        b.Add(f); f.SetPosition(P(x, y))
    r = 2.0
    for a, c in (((r, 0), (W - r, 0)), ((W, r), (W, H - r)), ((W - r, H), (r, H)), ((0, H - r), (0, r))):
        s = pcbnew.PCB_SHAPE(b); s.SetShape(pcbnew.SHAPE_T_SEGMENT); s.SetStart(P(*a)); s.SetEnd(P(*c)); s.SetLayer(pcbnew.Edge_Cuts); s.SetWidth(FromMM(0.1)); b.Add(s)
    k = r * (1 - 2 ** -0.5)
    for a, m, c in (((0, r), (k, k), (r, 0)), ((W - r, 0), (W - k, k), (W, r)), ((W, H - r), (W - k, H - k), (W - r, H)), ((r, H), (k, H - k), (0, H - r))):
        s = pcbnew.PCB_SHAPE(b); s.SetShape(pcbnew.SHAPE_T_ARC); s.SetArcGeometry(P(*a), P(*m), P(*c)); s.SetLayer(pcbnew.Edge_Cuts); s.SetWidth(FromMM(0.1)); b.Add(s)
    zone(b, None, 46.15, 0, 48.85, H, None, True)
    # Labels
    text(b, "EMS BUS RECEIVER 1.0  read-only", 27, 36.2, 1.2, bold=True)
    text(b, "BUS", 3.4, 11.2, 1.2, bold=True)
    for t, y in (("3V3", 15.0), ("GND", 17.54), ("IO16", 20.08)):
        text(b, t, 55.6, y, 0.9, just=pcbnew.GR_TEXT_H_ALIGN_RIGHT, bold=True)
    text(b, "ESP32", 57.2, 23.2, 1.0, bold=True)
    for n in ("TP1", "TP2", "TP3", "TP4", "TP5"):
        text(b, PARTS[n][0], PARTS[n][4], 30.9, 0.8)
    text(b, "Boiler", 21, 20, 1.6, pcbnew.B_SilkS, bold=True)
    text(b, "15 V bus", 21, 23, 1.2, pcbnew.B_SilkS)
    text(b, "ESP32", 56, 28, 1.3, pcbnew.B_SilkS, bold=True)
    for y in range(1, int(H) - 1, 2):
        if 11 < y < 19:
            continue
        s = pcbnew.PCB_SHAPE(b); s.SetShape(pcbnew.SHAPE_T_SEGMENT); s.SetStart(P(47.5, y)); s.SetEnd(P(47.5, y + 1)); s.SetLayer(pcbnew.F_SilkS); s.SetWidth(FromMM(0.2)); b.Add(s)
    place_refs(b)
    b.GetTitleBlock().SetTitle("EMS bus receiver"); b.GetTitleBlock().SetRevision("1.0"); b.GetTitleBlock().SetDate("2026-12-23")
    b.Save(PCB)
    return b


def import_ses(b, nets, src):
    """Import the tracks of the autorouter (Specctra SES)."""
    tok = iter(re.findall(r'"[^"]*"|[()]|[^\s()"]+', src))

    def parse():
        out = []
        for t in tok:
            if t == "(":
                out.append(parse())
            elif t == ")":
                return out
            else:
                out.append(t.strip('"'))
        return out
    routes = next(x for x in parse()[0] if isinstance(x, list) and x[0] == "routes")
    unit = 1e6 / (float(next(x for x in routes if x[0] == "resolution")[2]) * 1000)  # nm per unit
    at = lambda x, y: VECTOR2I(round(float(x) * unit), round(-float(y) * unit))
    for net in (x for x in next(x for x in routes if x[0] == "network_out")[1:]):
        for item in net[2:]:
            if item[0] == "wire":
                _, layer, width, *xy = item[1]
                w = round(float(width) * unit)
                pts = [at(*xy[i:i + 2]) for i in range(0, len(xy), 2)]
                if net[1].startswith("BUS") and max(p.x for p in pts) < FromMM(18):
                    w = FromMM(0.8)  # wider up to the protection diode
                for p, q in zip(pts, pts[1:]):
                    t = pcbnew.PCB_TRACK(b)
                    t.SetStart(p); t.SetEnd(q); t.SetWidth(w); t.SetNet(nets[net[1]])
                    t.SetLayer(b.GetLayerID(layer)); b.Add(t)
            elif item[0] == "via":
                v = pcbnew.PCB_VIA(b)
                v.SetPosition(at(item[2], item[3])); v.SetWidth(FromMM(0.7)); v.SetDrill(FromMM(0.35)); v.SetNet(nets[net[1]]); b.Add(v)


def finish():
    b = pcbnew.LoadBoard(PCB)
    nets = b.GetNetsByName()
    import_ses(b, nets, (HERE / "routing.ses").read_text())
    for layer in (pcbnew.F_Cu, pcbnew.B_Cu):
        zone(b, nets["GNDB"], 0.5, 0.5, GAP[0], H - 0.5, layer)
        zone(b, nets["GND"], GAP[1], 0.5, W - 0.5, H - 0.5, layer)
    b.BuildConnectivity()
    pcbnew.ZONE_FILLER(b).Fill(b.Zones())
    b.Save(PCB)
    with open(HERE / "bom.csv", "w", newline="", encoding="utf-8") as f:
        w = csv.writer(f)
        w.writerow(["Quantity", "Reference", "Value", "MPN", "Manufacturer", "Footprint"])
        g = {}
        for ref, p in PARTS.items():
            if p[1]:
                g.setdefault(p[1], []).append(ref)
        for mpn, refs in g.items():
            p = PARTS[refs[0]]
            w.writerow([len(refs), " ".join(refs), p[0], mpn, p[2], p[3][1]])


if __name__ == "__main__":
    if sys.argv[1] == "route":
        pcbnew.ExportSpecctraDSN(build(), str(HERE / "x.dsn"))
    else:
        finish()
