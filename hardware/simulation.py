"""Simulates the receiver over time: bus 15 V / 10 V -> RX_OUT, and decodes the result."""
import math

R1, R2, R3, R4, R5 = 10e3, 360.0, 47e3, 10e3, 100e3
C2, C3 = 10e-6, 1e-9
VT, IS = 0.0258 * 1.9, 4.5e-9  # 1N4148


def bridge(v):
    return abs(v) - 0.6  # two BAT46 at around 1 mA


def nodes(vbus, q2, q3):
    """Node voltages for a given capacitor voltage (NA-Pin3, NA-Pin2)."""
    uref = 0.6
    for _ in range(60):
        g = 1 / R1 + 1 / R2 + 1 / R3 + 1 / R4 + 1 / R5
        # NA: current from R1 = R2 + C2 branch + C3 branch
        na = (vbus / R1 + uref / R2 + (uref + q2) / R3 + (uref + q3) / R4 + q3 / R5) / g
        p3, p2 = na - q2, na - q3
        i = (na - uref) / R2 + (p3 - uref) / R3 + (p2 - uref) / R4
        uref = 0.5 * uref + 0.5 * VT * math.log(max(i, 1e-9) / IS + 1)
    return na, uref, p3, p2


def settle(vbus):
    na = uref = p2 = 0.6
    q2 = q3 = 0.0
    for _ in range(200):
        na, uref, p3, p2 = nodes(vbus, q2, q3)
        q2, q3 = na - uref, na - uref * R5 / (R4 + R5)
    return na, uref, q2, q3


def run(high, low, data):
    bit, dt = 1 / 9600, 1e-6
    bits = [1] * 20
    for b in data:
        bits += [0] + [(b >> i) & 1 for i in range(8)] + [1]
    bits += [0] * 11 + [1] * 20  # Break
    _, _, q2, q3 = settle(bridge(high))
    out, margin = [], 9
    for k in range(int(len(bits) * bit / dt)):
        level = bits[min(int(k * dt / bit), len(bits) - 1)]
        na, uref, p3, p2 = nodes(bridge(high if level else low), q2, q3)
        q2 += dt * (p3 - uref) / R3 / C2
        q3 += dt * ((p2 - uref) / R4 + p2 / R5) / C3
        out.append(p3 > p2)
        phase = (k * dt / bit) % 1
        if 0.4 < phase < 0.6:
            margin = min(margin, abs(p3 - p2))
    got, pos = [], 0
    per = bit / dt
    while pos < len(out) and len(got) < len(data):
        if out[pos]:
            pos += 1
            continue
        got.append(sum(out[int(pos + per * (1.5 + i))] << i for i in range(8)))
        pos = int(pos + per * 9.5)
    return got == list(data), margin


if __name__ == "__main__":
    for v in (9, 12, 15):
        na, uref, *_ = settle(bridge(v))
        print(f"Bus {v:2d} V: VBUS {bridge(v):.1f}  NA {na:.2f}  U_REF/Pin 3 {uref:.2f}  Pin 2 {uref*R5/(R4+R5):.2f} V")
    telegram = bytes([0x08, 0x00, 0xE4, 0x00, 0x55, 0xAA, 0x00, 0x00, 0x00, 0xFF, 0xFF, 0x3A])
    for hi, lo in ((15, 10), (15.8, 10.5), (13, 9.5), (-15, -10)):
        ok, m = run(hi, lo, telegram)
        print(f"{hi}/{lo} V: {'telegram correct' if ok else 'ERROR'}, margin at the comparator {m*1000:.0f} mV")
        assert ok
