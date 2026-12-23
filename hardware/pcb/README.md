# "EMS bus receiver" board (can be ordered fully assembled)

**English** · [Deutsch](README.de.md)

A finished alternative to the perfboard: 62 × 38 mm, 2 layers, galvanically isolated, read-only.

![Component side](preview.png)

## Ordering from AISLER

1. Upload `ems-bus-receiver.kicad_pcb` to https://aisler.net.
2. Choose "Amazing Assembly", quantity 1. Only the top side is assembled, J1 and J2 are through-hole (THT).
3. Parts are recognized by the `MPN` field. Compare with `bom.csv`: 20 different parts, 31 pieces.
4. Check in the preview: U1, U2, U3 (pin 1) and the cathodes of D2 to D8.
   TP1 to TP5 and the four holes are not assembled.

## Connection

| Terminal/pin | Goes to |
|---|---|
| J1 BUS (2 screws) | BUS terminal on the MC110, either polarity |
| J2 3V3 | 3V3 on the Waveshare board (not 3V3_EN) |
| J2 GND | GND |
| J2 IO16 | IO16 |

The green LED shows the 3.3 V from the ESP32. The bus side is powered from the bus (around 6 mA).
Nothing changes in the firmware.

## First test

Before connecting the boiler: 9 to 12 V power supply or battery to J1, 3V3 and GND from the Waveshare board to J2, IO16 open.
On the bus side, measure against GNDB, **not** against GND.

| Point | Expected |
|---|---|
| VBUS | about 0.5 V below the input voltage |
| 3V3B | 3.2 to 3.4 V |
| UREF | 0.5 to 0.7 V |
| CMP | about 3.3 V |
| J2 IO16 against J2 GND | about 3.3 V |

## Status

- KiCad design rule check without errors, no open connections.
- Circuit simulated with ngspice (`simulation.cir`): test telegram at 15/10 V without bit errors.
- Not manufactured yet and not tested on a boiler.
- The isolation (around 3 mm) decouples extra-low voltages. It is no protection against 230 V.

`generate.py` creates the board again (KiCad 7, routed with Freerouting via `routing.ses`).
