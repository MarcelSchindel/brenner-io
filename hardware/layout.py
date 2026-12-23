"""Perfboard plan with 24 x 18 holes: parts, wiring and an automatic check against the netlist."""
import heapq
import json
import random
import sys
from pathlib import Path

W, H = 24, 18

NETS = {
    "L1": ["J1.1", "C1.1", "D1.A", "D2.K"],
    "L2": ["J1.2", "C1.2", "D3.A", "D4.K"],
    "VBUS": ["D1.K", "D3.K", "R1.1"],
    "GND": ["D2.A", "D4.A", "D5.K", "R5.2", "U1.4", "U1.5", "U1.6", "C4.2", "J2.GND"],
    "NA": ["R1.2", "R2.1", "C2.+", "C3.1"],
    "UREF": ["R2.2", "D5.A", "R3.1", "R4.1"],
    "PIN3": ["C2.-", "R3.2", "U1.3"],
    "PIN2": ["C3.2", "R4.2", "R5.1", "U1.2"],
    "OUT": ["U1.1", "R6.2", "R7.1"],
    "3V3": ["R6.1", "U1.8", "C4.1", "J2.3V3"],
    "RX": ["R7.2", "J2.RX"],
}
UNUSED = ["U1.7"]

# Part: (pin offset at rotation 0)
SHAPES = {
    "J1": {"1": (0, 0), "2": (0, 2)},
    "J2": {"3V3": (0, 0), "GND": (0, 1), "RX": (0, 2)},
    "U1": {"1": (0, 0), "2": (0, 1), "3": (0, 2), "4": (0, 3), "5": (3, 3), "6": (3, 2), "7": (3, 1), "8": (3, 0)},
}
for _d in ("D1", "D2", "D3", "D4", "D5"):
    SHAPES[_d] = {"A": (0, 0), "K": (4, 0)}
for _r in ("R1", "R2", "R3", "R4", "R5", "R6", "R7"):
    SHAPES[_r] = {"1": (0, 0), "2": (4, 0)}
for _c in ("C1", "C3", "C4"):
    SHAPES[_c] = {"1": (0, 0), "2": (2, 0)}
SHAPES["C2"] = {"+": (0, 0), "-": (2, 0)}
FIXED = ("J1", "J2")

START = {
    "J1": (2, 8, 0), "J2": (24, 8, 0), "C1": (5, 8, 1),
    "D1": (7, 3, 0), "D2": (11, 6, 2), "D3": (7, 10, 0), "D4": (11, 13, 2),
    "R1": (13, 3, 0), "R2": (13, 5, 0), "D5": (13, 8, 0), "C2": (14, 11, 0), "C3": (14, 13, 0),
    "R3": (13, 15, 0), "R4": (13, 17, 0), "R5": (19, 17, 0), "U1": (19, 8, 0),
    "R6": (19, 3, 0), "R7": (19, 14, 0), "C4": (19, 6, 0),
}


def rot(p, r):
    x, y = p
    return [(x, y), (-y, x), (-x, -y), (y, -x)][r]


def pins(place):
    out = {}
    for name, (x, y, r) in place.items():
        for pin, off in SHAPES[name].items():
            dx, dy = rot(off, r)
            out[f"{name}.{pin}"] = (x + dx, y + dy)
    return out


def body(name, x, y, r):
    pts = [rot(o, r) for o in SHAPES[name].values()]
    xs, ys = [p[0] + x for p in pts], [p[1] + y for p in pts]
    a, b, c, d = min(xs), min(ys), max(xs), max(ys)
    m = 0.7  # at least one free row of holes between parts
    if name in ("C1", "C3", "C4"):
        m = 0.9
    if name == "C2":
        return ((a + c) / 2 - 1.3, (b + d) / 2 - 1.3, (a + c) / 2 + 1.3, (b + d) / 2 + 1.3)
    if name == "J1":
        return (a - 1.5, b - 1, c + 1.5, d + 1)
    return (a - m, b - m, c + m, d + m)


def crowding(place):
    """How much the parts overlap, 0 means everything fits."""
    boxes, total = [body(n, *p) for n, p in place.items()], 0
    for i, p in enumerate(boxes):
        total += sum(max(0, v) for v in (0.2 - p[0], 0.2 - p[1], p[2] - W - 0.8, p[3] - H - 0.8)) * 3
        for q in boxes[i + 1:]:
            dx, dy = min(p[2], q[2]) - max(p[0], q[0]), min(p[3], q[3]) - max(p[1], q[1])
            if dx > 1e-6 and dy > 1e-6:
                total += min(dx, dy) + 0.3
    return total


def legal(place):
    boxes = [body(n, *p) for n, p in place.items()]
    for a, b, c, d in boxes:
        if a < 0.2 or b < 0.2 or c > W + 0.8 or d > H + 0.8:
            return False
    for i, p in enumerate(boxes):
        for q in boxes[i + 1:]:
            if p[0] < q[2] and q[0] < p[2] and p[1] < q[3] and q[1] < p[3]:
                return False
    return True


def route(place, order):
    pos = pins(place)
    owner = {pos[p]: n for n, ps in NETS.items() for p in ps}
    for p in UNUSED:
        owner[pos[p]] = "-"
    wires, cost, failed = {}, 0, False
    for net in order:
        todo = [pos[p] for p in NETS[net]]
        tree, edges = {todo[0]}, []
        rest = set(todo[1:])
        while rest:
            heap = [(0, 0, t, None, None) for t in tree]
            came, hit = {}, None
            while heap:
                c, _, cur, prev, direc = heapq.heappop(heap)
                if (cur, direc) in came:
                    continue
                came[(cur, direc)] = prev
                if cur in rest:
                    hit = (cur, direc)
                    break
                for d in ((1, 0), (-1, 0), (0, 1), (0, -1)):
                    n = (cur[0] + d[0], cur[1] + d[1])
                    if not (1 <= n[0] <= W and 1 <= n[1] <= H) or owner.get(n, net) != net or n in tree:
                        continue
                    nc = c + 1 + (0.8 if direc not in (None, d) else 0)
                    heapq.heappush(heap, (nc, random.random(), n, (cur, direc), d))
            if hit is None:
                cost += 60 * len(rest)
                failed = True
                break
            k = hit
            while came[k] is not None:
                p = came[k]
                edges.append((p[0], k[0]))
                tree.add(k[0])
                k = p
            rest -= tree
        for t in tree:
            owner[t] = net
        wires[net] = edges
        cost += len(edges)
        dirs = {}
        for a, b in edges:
            for u, v in ((a, b), (b, a)):
                dirs.setdefault(u, []).append((v[0] - u[0], v[1] - u[1]))
        cost += 0.7 * sum(1 for v in dirs.values() if len(v) == 2 and v[0][0] * v[1][0] + v[0][1] * v[1][1] == 0)
    return (None if failed else wires), cost


def verify(place, wires):
    """Independent of the router: nets are connected, no foreign holes touched."""
    assert legal(place), "Bauteile ueberlappen"
    pos = pins(place)
    assert len(set(pos.values())) == len(pos), "Loch doppelt belegt"
    listed = [p for ps in NETS.values() for p in ps] + UNUSED
    assert sorted(listed) == sorted(pos), "Netzliste unvollstaendig"
    used = {}
    for net, ps in NETS.items():
        adj = {}
        for a, b in wires[net]:
            assert abs(a[0] - b[0]) + abs(a[1] - b[1]) == 1
            adj.setdefault(tuple(a), []).append(tuple(b))
            adj.setdefault(tuple(b), []).append(tuple(a))
        seen, stack = set(), [pos[ps[0]]]
        while stack:
            c = stack.pop()
            if c not in seen:
                seen.add(c)
                stack += adj.get(c, [])
        assert all(pos[p] in seen for p in ps), f"{net} not connected"
        for h in set(adj) | seen:
            assert used.setdefault(h, net) == net, f"Short circuit {net}/{used[h]} at {h}"
        for p in listed:
            assert pos[p] not in seen or p in ps, f"{p} wrongly on {net}"
    return True


def optimise(seconds, seed):
    import time
    random.seed(seed)
    order = list(NETS)
    place, best = dict(START), None
    f = Path(__file__).with_name("layout.json")
    if f.exists():  # continue from the last result
        place = {k: tuple(v) for k, v in json.loads(f.read_text())["place"].items()}
        place["J1"], place["J2"] = START["J1"], START["J2"]
    cost = 1e9
    t0 = time.time()
    while time.time() - t0 < seconds:
        temp = 8 * (1 - (time.time() - t0) / seconds) ** 2 + 0.05
        cand, o = dict(place), order[:]
        for _ in range(random.choice((1, 1, 2))):
            if random.random() < 0.15:
                i, j = random.sample(range(len(o)), 2)
                o[i], o[j] = o[j], o[i]
            else:
                n = random.choice([k for k in cand if k not in FIXED])
                x, y, r = cand[n]
                if random.random() < 0.15 and n != "U1":
                    r = (r + random.choice((1, 2, 3))) % 4
                cand[n] = (x + random.randint(-2, 2), y + random.randint(-2, 2), r)
        pp = list(pins(cand).values())
        if len(set(pp)) < len(pp) or not all(1 <= x <= W and 1 <= y <= H for x, y in pp):
            continue
        crowd = crowding(cand)
        w, c = route(cand, o)
        c += 25 * crowd
        if c <= cost or random.random() < pow(2.718, (cost - c) / temp):
            place, order, cost = cand, o, c
            if w and crowd == 0 and legal(cand) and (best is None or c < best[0]):
                best = (c, cand, w)
    return best


if __name__ == "__main__":
    f = Path(__file__).with_name("layout.json")
    if len(sys.argv) > 1:
        res = [r for r in (optimise(float(sys.argv[1]), s) for s in range(int(sys.argv[2]))) if r]
        c, place, wires = min(res, key=lambda r: r[0])
        print("Cost", [round(r[0], 1) for r in res])
        f.write_text(json.dumps({"place": place, "wires": wires}))
    d = json.loads(f.read_text())
    place = {k: tuple(v) for k, v in d["place"].items()}
    verify(place, d["wires"])
    print("Layout checked:", len(place), "parts,", len(NETS), "nets, no short circuits, no wire bridges")
