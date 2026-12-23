# Shopping list for the self-soldered level shifter (alternative)

**English** · [Deutsch](shopping-list-diy.de.md)

The ready-made interface board is recommended, see [shopping list](shopping-list.md). Instructions: [build guide (PDF)](build-guide.en.pdf).

## Network and power

- Waveshare ESP32-S3-ETH
- USB-C power supply 5 V, at least 1 A
- Unshielded network cable (UTP)

## Enclosure

- Surface-mount enclosure, about 150 × 110 × 50 mm or larger
- 3 mm plastic sheet as a carrier, nylon standoffs M2 × 10 mm (8 pieces with screws)
- 3 cable grommets

## Connection to the boiler

- Two-core cable, e.g. J-Y(St)Y 2×2×0.6 or bell wire
- Twin ferrules 0.5 mm², if the BUS terminal is already used by the RC300
- Screw terminal, 2-pin, 5.08 mm pitch

Do not use an ordinary audio cable for the service socket: its third contact carries 12 V.

## Level shifter (receive only)

| Qty | Part |
|---|---|
| 1 | LM393N, DIP-8, with 8-pin IC socket |
| 4 | Diode BAT46 |
| 1 | Diode 1N4148 |
| 2 | Resistor 10 kΩ |
| 2 | Resistor 4.7 kΩ |
| 1 | Resistor 360 Ω |
| 1 | Resistor 47 kΩ |
| 1 | Resistor 100 kΩ |
| 1 | Ceramic capacitor 68 pF |
| 1 | Ceramic capacitor 1 nF |
| 1 | Ceramic capacitor 100 nF |
| 1 | Capacitor 10 µF, ceramic or electrolytic, 16 V or more |
| 1 | Perfboard 5 × 7 cm, 24 × 18 holes, separate solder pads |
| 1 | Pin header 1×3, 2.54 mm |
| 3 | Dupont wires female to female, 20 cm |
| 1 m | Tinned wire 0.6 mm |

Tools: soldering iron, solder, side cutters, multimeter. A 9 V battery for testing.

Component values follow the receiver part of the 3.3 V circuit from https://github.com/slebs/gasheater (docs/lm393/schaltplan.md).
